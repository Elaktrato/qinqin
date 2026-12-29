package collocations

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"qinqin/internal/dbx"
	"qinqin/internal/lang"
	"qinqin/internal/pack"
)

// The store of installed collocation packs: the registry collocation_packs and one collocations row per phrase
// (migration 151).

// insertBatch is the rows per INSERT: 9 columns each stays under SQLite's 999-variable default limit.
const insertBatch = 100

// ErrNotFound reports an uninstall of an unknown or already uninstalled collocation pack.
var ErrNotFound = pack.NotFound("collocations: pack not found")

// Result counts an import's phrases.
type Result struct{ Rows int }

// PackInfo is an installed collocation pack with its credits.
type PackInfo struct {
	PackID, Name, Version, Language, License, Attribution, Notice, UpdatedAt string
	// ContentHash fingerprints the pack's rows (a changed re-import changes it).
	ContentHash string
}

// open returns the pack's data file: collocations.tsv.gz (gunzipped) when present, else collocations.tsv.
func open(dir string) (io.ReadCloser, error) {
	f, err := os.Open(filepath.Join(dir, FileGz))
	if err == nil {
		gz, err := gzip.NewReader(f)
		if err != nil {
			f.Close()
			return nil, fmt.Errorf("%s: %w", FileGz, err)
		}
		return struct {
			io.Reader
			io.Closer
		}{io.LimitReader(gz, MaxFileBytes+1), f}, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return os.Open(filepath.Join(dir, File))
}

// CheckPack validates the collocation pack p as Import does (the manifest, then the whole data file, ParseRows) without
// writing: an upload is checked before its licence review. Errors are pack.ErrInvalidPack.
func CheckPack(p pack.Pack) ([]Row, error) {
	m := p.Manifest
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	if m.Type != Type {
		return nil, fmt.Errorf("%w: %q is a %s pack, not a collocation pack", pack.ErrInvalidPack, m.ID, m.Type)
	}
	if m.Format != Format {
		return nil, fmt.Errorf("%w: collocation pack %s: format %q is not %s", pack.ErrInvalidPack, m.ID, m.Format, Format)
	}
	f, err := open(p.Dir)
	if err != nil {
		return nil, fmt.Errorf("%w: collocation pack %s: %v", pack.ErrInvalidPack, m.ID, err)
	}
	defer f.Close()
	rows, err := ParseRows(f)
	if err != nil {
		return nil, fmt.Errorf("%w: collocation pack %s: %v", pack.ErrInvalidPack, m.ID, err)
	}
	return rows, nil
}

// Import installs the collocation pack p (type collocations, format collocations-tsv): the data file is parsed
// completely (ParseRows), then ONE transaction upserts the collocation_packs row (clearing an uninstall) and, when it
// changed, replaces the pack's rows. The language is stored as its primary subtag. A malformed pack is
// pack.ErrInvalidPack and leaves nothing behind.
func Import(ctx context.Context, sqlDB *sql.DB, p pack.Pack) (Result, error) {
	m := p.Manifest
	rows, err := CheckPack(p)
	if err != nil {
		return Result{}, err
	}
	h := sha256.New()
	for _, r := range rows {
		fmt.Fprintf(h, "%s\t%s\t%s\t%s\t%s\n", r.Word, r.Phrase, r.Partner, r.Reading, r.Meaning)
	}
	hash := hex.EncodeToString(h.Sum(nil))
	res := Result{Rows: len(rows)}

	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import collocation pack %s: %w", m.ID, err)
	}
	defer tx.Rollback()
	language := lang.Primary(m.Language)
	_, changed, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "collocation_packs", PackID: m.ID, Stamp: pack.Now(),
		Columns: pack.ManifestColumns(m, pack.Column{Name: "language", Value: language}, pack.Column{Name: "content_hash", Value: hash})})
	if err != nil {
		return Result{}, fmt.Errorf("import collocation pack %s: %w", m.ID, err)
	}
	if !changed {
		return res, nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM collocations WHERE pack_id = ?`, m.ID); err != nil {
		return Result{}, fmt.Errorf("import collocation pack %s: %w", m.ID, err)
	}
	for start := 0; start < len(rows); start += insertBatch {
		end := min(start+insertBatch, len(rows))
		args := make([]any, 0, 9*(end-start))
		for i := start; i < end; i++ {
			r := rows[i]
			args = append(args, m.ID, i, r.Word, Key(r.Word), r.Phrase, r.Partner, Key(r.Partner), r.Reading, r.Meaning)
		}
		q := "INSERT INTO collocations (pack_id, ord, word, word_key, phrase, partner, partner_key, reading, meaning) VALUES " +
			pack.Tuples(end-start, 9)
		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			return Result{}, fmt.Errorf("import collocation pack %s: %w", m.ID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import collocation pack %s: %w", m.ID, err)
	}
	return res, nil
}

// Uninstall soft-deletes the pack with manifest id packID and removes its rows, in one transaction. An unknown or
// already uninstalled pack returns ErrNotFound.
func Uninstall(ctx context.Context, sqlDB *sql.DB, packID string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("uninstall collocation pack %s: %w", packID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()
	res, err := tx.ExecContext(ctx, `
		UPDATE collocation_packs SET deleted_at = ?, updated_at = ? WHERE pack_id = ? AND deleted_at IS NULL`, stamp, stamp, packID)
	if err != nil {
		return fmt.Errorf("uninstall collocation pack %s: %w", packID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM collocations WHERE pack_id = ?`, packID); err != nil {
		return fmt.Errorf("uninstall collocation pack %s: %w", packID, err)
	}
	return tx.Commit()
}

// List returns the installed packs by pack id.
func List(ctx context.Context, sqlDB *sql.DB) ([]PackInfo, error) {
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT pack_id, name, version, language, license, attribution, notice, updated_at, content_hash
		FROM collocation_packs WHERE deleted_at IS NULL ORDER BY pack_id`)
	if err != nil {
		return nil, fmt.Errorf("collocations: list: %w", err)
	}
	defer rows.Close()
	out := []PackInfo{}
	for rows.Next() {
		var p PackInfo
		if err := rows.Scan(&p.PackID, &p.Name, &p.Version, &p.Language, &p.License, &p.Attribution, &p.Notice, &p.UpdatedAt, &p.ContentHash); err != nil {
			return nil, fmt.Errorf("collocations: list: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Found is a word's phrases from one pack, in the pack's order.
type Found struct {
	Rows []Row
	Pack PackInfo
}

// caseMatters holds the languages whose letter case tells words apart, where the Key fallback would show one word's
// phrases on another's page (German: leben / Leben, arm / Arm).
var caseMatters = map[string]bool{"de": true}

// Lookup finds the phrases of word in language (README "How a word's phrases are found"): in the first installed
// pack of the language (by pack id) that lists the word by its exact spelling, else in the first that lists it by its
// Key, except in a language whose letter case tells words apart (German leben and Leben). A word no pack lists has
// none (Rows empty, ok false).
func Lookup(ctx context.Context, sqlDB *sql.DB, language, word string) (Found, bool, error) {
	if word == "" {
		return Found{}, false, nil
	}
	all, err := List(ctx, sqlDB)
	if err != nil {
		return Found{}, false, err
	}
	return LookupIn(ctx, sqlDB, all, language, word)
}

// LookupIn is Lookup among installed packs already listed (List), for a caller that looks up many words.
func LookupIn(ctx context.Context, sqlDB *sql.DB, all []PackInfo, language, word string) (Found, bool, error) {
	if word == "" {
		return Found{}, false, nil
	}
	language = lang.Primary(language)
	var mine []PackInfo
	for _, p := range all {
		if p.Language == language {
			mine = append(mine, p)
		}
	}
	for _, byKey := range []bool{false, true} {
		if byKey && (caseMatters[language] || Key(word) == word) {
			break
		}
		for _, p := range mine {
			col, val := "word", word
			if byKey {
				col, val = "word_key", Key(word)
			}
			rows, err := rowsWhere(ctx, sqlDB, p.PackID, col, val)
			if err != nil {
				return Found{}, false, err
			}
			if len(rows) > 0 {
				return Found{Rows: rows, Pack: p}, true, nil
			}
		}
	}
	return Found{}, false, nil
}

// rowsWhereSQL is rowsWhere's query. ORDER BY +ord, not ord: with plain ord SQLite walks the primary key
// (pack_id, ord) over the whole pack to save the sort, about 50 ms a word on the German pack, so the drill's 500 words
// took half a minute (learner test 2026-12-29: Practice never finished loading). The unary plus makes it use the word
// index and sort the word's few rows.
func rowsWhereSQL(col string) string {
	return `SELECT word, phrase, partner, reading, meaning FROM collocations WHERE pack_id = ? AND ` + col + ` = ? ORDER BY +ord LIMIT ?`
}

// rowsWhere is the pack's rows whose col (word or word_key) is val, in file order, at most MaxWordRows (a word_key
// may join several spellings' lists).
func rowsWhere(ctx context.Context, sqlDB *sql.DB, packID, col, val string) ([]Row, error) {
	if col != "word" && col != "word_key" {
		return nil, fmt.Errorf("collocations: bad column %q", col)
	}
	rows, err := sqlDB.QueryContext(ctx, rowsWhereSQL(col), packID, val, MaxWordRows)
	if err != nil {
		return nil, fmt.Errorf("collocations: lookup: %w", err)
	}
	defer rows.Close()
	var out []Row
	for rows.Next() {
		var r Row
		if err := rows.Scan(&r.Word, &r.Phrase, &r.Partner, &r.Reading, &r.Meaning); err != nil {
			return nil, fmt.Errorf("collocations: lookup: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// DrillPoolSize is how many partners DrillPool keeps: enough for alike wrong choices, small enough that a drill
// request stays cheap on a pack of a million rows.
const DrillPoolSize = 3000

// poolCache keeps each pack's drill pool by its content hash: the pool query reads every row of the pack, and a
// Practice load asks for it once per 500 words.
var poolCache = struct {
	sync.Mutex
	byPack map[string]cachedPool
}{byPack: map[string]cachedPool{}}

type cachedPool struct {
	hash string
	pool *Pool
}

// CachedDrillPool is NewPool(DrillPool(p, DrillPoolSize)), built once per content of the pack and kept in memory (a
// few hundred kilobytes a pack). The pool is shared and read-only.
func CachedDrillPool(ctx context.Context, sqlDB *sql.DB, p PackInfo) (*Pool, error) {
	poolCache.Lock()
	c, ok := poolCache.byPack[p.PackID]
	poolCache.Unlock()
	if ok && c.hash == p.ContentHash {
		return c.pool, nil
	}
	rows, err := DrillPool(ctx, sqlDB, p.PackID, DrillPoolSize)
	if err != nil {
		return nil, err
	}
	pool := NewPool(rows)
	poolCache.Lock()
	poolCache.byPack[p.PackID] = cachedPool{hash: p.ContentHash, pool: pool}
	poolCache.Unlock()
	return pool, nil
}

// DrillPool is the pool a drill's wrong choices come from: one row per distinct partner of the pack (its first row,
// which fixes the side of its word it stands on), the partners most phrases share first, at most limit of them.
func DrillPool(ctx context.Context, sqlDB *sql.DB, packID string, limit int) ([]Row, error) {
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT c.word, c.phrase, c.partner, c.reading, c.meaning
		FROM (SELECT partner, MIN(ord) AS first, COUNT(*) AS n FROM collocations WHERE pack_id = ?
			GROUP BY partner ORDER BY n DESC, partner LIMIT ?) AS g
		JOIN collocations AS c ON c.pack_id = ? AND c.ord = g.first
		ORDER BY g.n DESC, g.partner`, packID, limit, packID)
	if err != nil {
		return nil, fmt.Errorf("collocations: drill pool: %w", err)
	}
	defer rows.Close()
	var out []Row
	for rows.Next() {
		var r Row
		if err := rows.Scan(&r.Word, &r.Phrase, &r.Partner, &r.Reading, &r.Meaning); err != nil {
			return nil, fmt.Errorf("collocations: drill pool: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

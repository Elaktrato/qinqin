package origins

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"qinqin/internal/dbx"
	"qinqin/internal/pack"
)

// The store of installed origins packs (#230): the registry origin_packs and
// one origins row per character (migration 069). An import reads the pack's
// origins.jsonl through Parse; a row holds the record as its canonical line
// (Marshal).

// insertBatch is the rows per INSERT: 3 columns each stays under SQLite's
// 999-variable default limit.
const insertBatch = 300

// ErrNotFound reports an uninstall of an unknown or already uninstalled
// origins pack.
var ErrNotFound = pack.NotFound("origins: pack not found")

// Result counts an import's records.
type Result struct{ Records int }

// PackInfo is an installed origins pack with its credits.
type PackInfo struct {
	PackID, Name, Version, Language, License, Attribution, Notice, UpdatedAt string
}

// Found is a character's record and the pack it comes from.
type Found struct {
	Record
	Pack PackInfo
}

// Import installs the origins pack p (type origins, format origins-jsonl):
// origins.jsonl is parsed completely (Parse), then ONE transaction upserts
// the origin_packs row (clearing an uninstall) and, when it changed,
// replaces the pack's rows. The language is stored as its primary subtag
// (zh-TW -> zh). A malformed pack is pack.ErrInvalidPack and leaves nothing
// behind.
func Import(ctx context.Context, sqlDB *sql.DB, p pack.Pack) (Result, error) {
	m := p.Manifest
	if err := m.Validate(); err != nil {
		return Result{}, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	if m.Type != Type {
		return Result{}, fmt.Errorf("%w: %q is a %s pack, not an origins pack", pack.ErrInvalidPack, m.ID, m.Type)
	}
	if m.Format != Format {
		return Result{}, fmt.Errorf("%w: origins pack %s: format %q is not %s", pack.ErrInvalidPack, m.ID, m.Format, Format)
	}
	f, err := os.Open(filepath.Join(p.Dir, File))
	if err != nil {
		return Result{}, fmt.Errorf("%w: origins pack %s: %v", pack.ErrInvalidPack, m.ID, err)
	}
	recs, err := Parse(f)
	f.Close()
	if err != nil {
		return Result{}, fmt.Errorf("%w: origins pack %s: %v", pack.ErrInvalidPack, m.ID, err)
	}
	lines := make([]string, len(recs))
	h := sha256.New()
	for i, r := range recs {
		b, err := Marshal(r)
		if err != nil {
			return Result{}, fmt.Errorf("%w: origins pack %s: %v", pack.ErrInvalidPack, m.ID, err)
		}
		lines[i] = string(b)
		h.Write(b)
		h.Write([]byte{'\n'})
	}
	hash := hex.EncodeToString(h.Sum(nil))

	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import origins pack %s: %w", m.ID, err)
	}
	defer tx.Rollback()
	language, _, _ := strings.Cut(strings.ToLower(m.Language), "-")
	_, changed, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "origin_packs", PackID: m.ID, Stamp: pack.Now(),
		Columns: pack.ManifestColumns(m, pack.Column{Name: "language", Value: language}, pack.Column{Name: "content_hash", Value: hash})})
	if err != nil {
		return Result{}, fmt.Errorf("import origins pack %s: %w", m.ID, err)
	}
	if !changed {
		return Result{Records: len(recs)}, nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM origins WHERE pack_id = ?`, m.ID); err != nil {
		return Result{}, fmt.Errorf("import origins pack %s: %w", m.ID, err)
	}
	for start := 0; start < len(recs); start += insertBatch {
		end := min(start+insertBatch, len(recs))
		args := make([]any, 0, 3*(end-start))
		for i := start; i < end; i++ {
			args = append(args, m.ID, recs[i].Char, lines[i])
		}
		q := "INSERT INTO origins (pack_id, char, record) VALUES " + pack.Tuples(end-start, 3)
		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			return Result{}, fmt.Errorf("import origins pack %s: %w", m.ID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import origins pack %s: %w", m.ID, err)
	}
	return Result{Records: len(recs)}, nil
}

// Uninstall soft-deletes the pack with manifest id packID and removes its
// rows, in one transaction. An unknown or already uninstalled pack returns
// ErrNotFound.
func Uninstall(ctx context.Context, sqlDB *sql.DB, packID string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("uninstall origins pack %s: %w", packID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()
	res, err := tx.ExecContext(ctx, `
		UPDATE origin_packs SET deleted_at = ?, updated_at = ? WHERE pack_id = ? AND deleted_at IS NULL`, stamp, stamp, packID)
	if err != nil {
		return fmt.Errorf("uninstall origins pack %s: %w", packID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM origins WHERE pack_id = ?`, packID); err != nil {
		return fmt.Errorf("uninstall origins pack %s: %w", packID, err)
	}
	return tx.Commit()
}

// List returns the installed packs by pack id.
func List(ctx context.Context, sqlDB *sql.DB) ([]PackInfo, error) {
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT pack_id, name, version, language, license, attribution, notice, updated_at
		FROM origin_packs WHERE deleted_at IS NULL ORDER BY pack_id`)
	if err != nil {
		return nil, fmt.Errorf("origins: list: %w", err)
	}
	defer rows.Close()
	out := []PackInfo{}
	for rows.Next() {
		var p PackInfo
		if err := rows.Scan(&p.PackID, &p.Name, &p.Version, &p.Language, &p.License, &p.Attribution, &p.Notice, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("origins: list: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Lookup returns the record of each of chars that an installed pack holds,
// by character. When several packs hold one, the packs of language (its
// primary subtag) win over the others, and within each group the lowest
// pack id wins. Characters without a record are absent.
func Lookup(ctx context.Context, sqlDB *sql.DB, language string, chars []string) (map[string]Found, error) {
	out := map[string]Found{}
	if len(chars) == 0 {
		return out, nil
	}
	packs, err := List(ctx, sqlDB)
	if err != nil {
		return nil, err
	}
	if len(packs) == 0 {
		return out, nil
	}
	byID := make(map[string]PackInfo, len(packs))
	for _, p := range packs {
		byID[p.PackID] = p
	}
	primary, _, _ := strings.Cut(strings.ToLower(language), "-")
	args := make([]any, 0, len(chars)+1)
	for _, c := range chars {
		args = append(args, c)
	}
	args = append(args, primary)
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT o.pack_id, o.char, o.record FROM origins o
		JOIN origin_packs p ON p.pack_id = o.pack_id AND p.deleted_at IS NULL
		WHERE o.char IN (`+pack.Placeholders(len(chars))+`)
		ORDER BY o.char, p.language <> ?, o.pack_id`, args...)
	if err != nil {
		return nil, fmt.Errorf("origins: lookup: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var packID, char, line string
		if err := rows.Scan(&packID, &char, &line); err != nil {
			return nil, fmt.Errorf("origins: lookup: %w", err)
		}
		if _, done := out[char]; done {
			continue
		}
		var r Record
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return nil, fmt.Errorf("origins: lookup %s: %w", char, err)
		}
		out[char] = Found{Record: r, Pack: byID[packID]}
	}
	return out, rows.Err()
}

// sections are the Wiktionary language sections of the pack languages.
var sections = map[string]string{"zh": "Chinese", "ja": "Japanese", "ko": "Korean", "vi": "Vietnamese"}

// Section is the Wiktionary section a pack of language links
// (docs/contracts/origins/, contract 74): Chinese for zh, Japanese for ja,
// Korean for ko, Vietnamese for vi, else Translingual.
func Section(language string) string {
	primary, _, _ := strings.Cut(strings.ToLower(language), "-")
	if s, ok := sections[primary]; ok {
		return s
	}
	return "Translingual"
}

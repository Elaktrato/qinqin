package families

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
	"slices"
	"strings"

	"qinqin/internal/dbx"
	"qinqin/internal/lang"
	"qinqin/internal/pack"
)

// The store of installed family packs: the registry family_packs and one
// family_links row per link (migration 150).

// insertBatch is the rows per INSERT: 6 columns each stays under SQLite's
// 999-variable default limit.
const insertBatch = 150

// Walk limits (docs/contracts/families/README.md, "How a word's families
// are found"): how many links up and down a walk follows, how many words a
// family may collect, how many families a word shows, and how many
// spellings and roots a walk starts from or weighs (by name: a real word
// has a few; the caps keep a pack with thousands from costing a query each).
const (
	MaxDepth     = 6
	MaxMembers   = 3000
	MaxRoots     = 3
	MaxSpellings = 64
	MaxRootsRead = 24
)

// ErrNotFound reports an uninstall of an unknown or already uninstalled
// family pack.
var ErrNotFound = pack.NotFound("families: pack not found")

// Result counts an import's links.
type Result struct{ Links int }

// PackInfo is an installed family pack with its credits.
type PackInfo struct {
	PackID, Name, Version, Language, License, Attribution, Notice, UpdatedAt string
}

// open returns the pack's data file: families.tsv.gz (gunzipped) when
// present, else families.tsv.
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

// CheckPack validates the family pack p as Import does (the manifest, then the whole data file, ParseLinks) without
// writing: an upload is checked before its licence review. Errors are pack.ErrInvalidPack.
func CheckPack(p pack.Pack) ([]Link, error) {
	m := p.Manifest
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	if m.Type != Type {
		return nil, fmt.Errorf("%w: %q is a %s pack, not a family pack", pack.ErrInvalidPack, m.ID, m.Type)
	}
	if m.Format != Format {
		return nil, fmt.Errorf("%w: family pack %s: format %q is not %s", pack.ErrInvalidPack, m.ID, m.Format, Format)
	}
	f, err := open(p.Dir)
	if err != nil {
		return nil, fmt.Errorf("%w: family pack %s: %v", pack.ErrInvalidPack, m.ID, err)
	}
	defer f.Close()
	links, err := ParseLinks(f)
	if err != nil {
		return nil, fmt.Errorf("%w: family pack %s: %v", pack.ErrInvalidPack, m.ID, err)
	}
	return links, nil
}

// Import installs the family pack p (type families, format families-tsv):
// the data file is parsed completely (ParseLinks), then ONE transaction
// upserts the family_packs row (clearing an uninstall) and, when it
// changed, replaces the pack's links. The language is stored as its
// primary subtag. A malformed pack is pack.ErrInvalidPack and leaves
// nothing behind.
func Import(ctx context.Context, sqlDB *sql.DB, p pack.Pack) (Result, error) {
	m := p.Manifest
	links, err := CheckPack(p)
	if err != nil {
		return Result{}, err
	}
	h := sha256.New()
	for _, l := range links {
		fmt.Fprintf(h, "%s\t%s\n", l.Word, l.From)
	}
	hash := hex.EncodeToString(h.Sum(nil))
	res := Result{Links: len(links)}

	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import family pack %s: %w", m.ID, err)
	}
	defer tx.Rollback()
	language := lang.Primary(m.Language)
	_, changed, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "family_packs", PackID: m.ID, Stamp: pack.Now(),
		Columns: pack.ManifestColumns(m, pack.Column{Name: "language", Value: language}, pack.Column{Name: "content_hash", Value: hash})})
	if err != nil {
		return Result{}, fmt.Errorf("import family pack %s: %w", m.ID, err)
	}
	if !changed {
		return res, nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM family_links WHERE pack_id = ?`, m.ID); err != nil {
		return Result{}, fmt.Errorf("import family pack %s: %w", m.ID, err)
	}
	for start := 0; start < len(links); start += insertBatch {
		end := min(start+insertBatch, len(links))
		args := make([]any, 0, 6*(end-start))
		for i := start; i < end; i++ {
			l := links[i]
			args = append(args, m.ID, i, l.Word, Key(l.Word), l.From, Key(l.From))
		}
		q := "INSERT INTO family_links (pack_id, ord, word, word_key, parent, parent_key) VALUES " + pack.Tuples(end-start, 6)
		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			return Result{}, fmt.Errorf("import family pack %s: %w", m.ID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import family pack %s: %w", m.ID, err)
	}
	return res, nil
}

// Uninstall soft-deletes the pack with manifest id packID and removes its
// links, in one transaction. An unknown or already uninstalled pack
// returns ErrNotFound.
func Uninstall(ctx context.Context, sqlDB *sql.DB, packID string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("uninstall family pack %s: %w", packID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()
	res, err := tx.ExecContext(ctx, `
		UPDATE family_packs SET deleted_at = ?, updated_at = ? WHERE pack_id = ? AND deleted_at IS NULL`, stamp, stamp, packID)
	if err != nil {
		return fmt.Errorf("uninstall family pack %s: %w", packID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM family_links WHERE pack_id = ?`, packID); err != nil {
		return fmt.Errorf("uninstall family pack %s: %w", packID, err)
	}
	return tx.Commit()
}

// List returns the installed packs by pack id.
func List(ctx context.Context, sqlDB *sql.DB) ([]PackInfo, error) {
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT pack_id, name, version, language, license, attribution, notice, updated_at
		FROM family_packs WHERE deleted_at IS NULL ORDER BY pack_id`)
	if err != nil {
		return nil, fmt.Errorf("families: list: %w", err)
	}
	defer rows.Close()
	out := []PackInfo{}
	for rows.Next() {
		var p PackInfo
		if err := rows.Scan(&p.PackID, &p.Name, &p.Version, &p.Language, &p.License, &p.Attribution, &p.Notice, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("families: list: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Member is one word of a family: the word, the word it is made from on
// the shortest way down from the root, and how many links down it is.
type Member struct {
	Word  string
	From  string
	Depth int
}

// Family is the words made from one root, in no particular order (the
// caller ranks them), the root not among them, and the pack it comes from.
type Family struct {
	Root    string
	Members []Member
	Pack    PackInfo
}

// Lookup finds the families of word in language (README "How a word's
// families are found"): in the first installed pack of the language (by
// pack id) that lists the word, by its exact spelling, else by its Key.
// From the word it walks up the links to every word it comes from that
// comes from nothing (a root); the word itself is the root when it comes
// from nothing. Each root's family is every word reached walking down from
// it, at most MaxDepth links each way and MaxMembers words. A root whose
// family has no word but the one asked for is left out, and at most
// MaxRoots families are kept, the largest first, of the first MaxRootsRead
// roots by name (from at most MaxSpellings spellings). A word no pack lists has
// no families (an empty list).
func Lookup(ctx context.Context, sqlDB *sql.DB, language, word string) ([]Family, error) {
	out := []Family{}
	if word == "" {
		return out, nil
	}
	language = lang.Primary(language)
	all, err := List(ctx, sqlDB)
	if err != nil {
		return nil, err
	}
	for _, p := range all {
		if p.Language != language {
			continue
		}
		spellings, err := spellingsOf(ctx, sqlDB, p.PackID, word)
		if err != nil {
			return nil, err
		}
		if len(spellings) == 0 {
			continue
		}
		roots, err := rootsOf(ctx, sqlDB, p.PackID, spellings)
		if err != nil {
			return nil, err
		}
		for _, r := range roots {
			members, err := membersOf(ctx, sqlDB, p.PackID, r)
			if err != nil {
				return nil, err
			}
			if !hasOther(members, spellings) {
				continue
			}
			out = append(out, Family{Root: r, Members: members, Pack: p})
		}
		slices.SortStableFunc(out, func(a, b Family) int {
			if len(a.Members) != len(b.Members) {
				return len(b.Members) - len(a.Members)
			}
			return strings.Compare(a.Root, b.Root)
		})
		if len(out) > MaxRoots {
			out = out[:MaxRoots]
		}
		return out, nil
	}
	return out, nil
}

// hasOther: the family holds a word that is not one of the spellings asked
// for (a root's own family always holds another word).
func hasOther(members []Member, spellings []string) bool {
	for _, m := range members {
		if !slices.Contains(spellings, m.Word) {
			return true
		}
	}
	return false
}

// spellingsOf is how the pack spells word: the word itself when a link
// names it, else every spelling with its Key, else none.
func spellingsOf(ctx context.Context, sqlDB *sql.DB, packID, word string) ([]string, error) {
	var n int
	if err := sqlDB.QueryRowContext(ctx, `
		SELECT (SELECT COUNT(*) FROM (SELECT 1 FROM family_links WHERE pack_id = ? AND word = ? LIMIT 1))
		     + (SELECT COUNT(*) FROM (SELECT 1 FROM family_links WHERE pack_id = ? AND parent = ? LIMIT 1))`,
		packID, word, packID, word).Scan(&n); err != nil {
		return nil, fmt.Errorf("families: lookup: %w", err)
	}
	if n > 0 {
		return []string{word}, nil
	}
	key := Key(word)
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT word FROM family_links WHERE pack_id = ? AND word_key = ?
		UNION SELECT parent FROM family_links WHERE pack_id = ? AND parent_key = ?
		ORDER BY 1 LIMIT ?`, packID, key, packID, key, MaxSpellings)
	if err != nil {
		return nil, fmt.Errorf("families: lookup: %w", err)
	}
	return scanWords(rows)
}

// rootsOf is the roots above the spellings, by spelling (a spelling that
// comes from nothing is its own root). A walk caught in a loop with no way
// out falls back to the spellings themselves.
func rootsOf(ctx context.Context, sqlDB *sql.DB, packID string, spellings []string) ([]string, error) {
	args := []any{}
	seeds := make([]string, len(spellings))
	for i, s := range spellings {
		seeds[i] = "SELECT ?, 0"
		args = append(args, s)
	}
	args = append(args, packID, MaxDepth, packID, MaxRootsRead)
	rows, err := sqlDB.QueryContext(ctx, `
		WITH RECURSIVE up(w, d) AS (
			`+strings.Join(seeds, " UNION ")+`
			UNION SELECT l.parent, up.d + 1 FROM family_links l JOIN up ON l.pack_id = ? AND l.word = up.w WHERE up.d < ?
		)
		SELECT DISTINCT w FROM up
		WHERE NOT EXISTS (SELECT 1 FROM family_links x WHERE x.pack_id = ? AND x.word = up.w)
		ORDER BY w LIMIT ?`, args...)
	if err != nil {
		return nil, fmt.Errorf("families: roots: %w", err)
	}
	roots, err := scanWords(rows)
	if err != nil {
		return nil, err
	}
	if len(roots) == 0 {
		return spellings, nil
	}
	return roots, nil
}

// membersOf is every word below root, each once at its least depth, with
// the first word (by spelling) it is made from at that depth.
func membersOf(ctx context.Context, sqlDB *sql.DB, packID, root string) ([]Member, error) {
	rows, err := sqlDB.QueryContext(ctx, `
		WITH RECURSIVE down(w, f, d) AS (
			SELECT ?, '', 0
			UNION SELECT l.word, l.parent, down.d + 1 FROM family_links l JOIN down ON l.pack_id = ? AND l.parent = down.w
			WHERE down.d < ?
			LIMIT ?
		)
		SELECT w, f, d FROM down WHERE d > 0 ORDER BY d, w, f`, root, packID, MaxDepth, MaxMembers*4)
	if err != nil {
		return nil, fmt.Errorf("families: members: %w", err)
	}
	defer rows.Close()
	out := []Member{}
	seen := map[string]bool{root: true}
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.Word, &m.From, &m.Depth); err != nil {
			return nil, fmt.Errorf("families: members: %w", err)
		}
		if seen[m.Word] || len(out) == MaxMembers {
			continue
		}
		seen[m.Word] = true
		out = append(out, m)
	}
	return out, rows.Err()
}

func scanWords(rows *sql.Rows) ([]string, error) {
	defer rows.Close()
	var out []string
	for rows.Next() {
		var w string
		if err := rows.Scan(&w); err != nil {
			return nil, fmt.Errorf("families: %w", err)
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

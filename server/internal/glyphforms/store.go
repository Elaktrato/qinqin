package glyphforms

import (
	"context"
	"database/sql"
	"fmt"
	"slices"

	"qinqin/internal/dbx"
	"qinqin/internal/pack"
)

// The store of installed glyph-forms packs (migration 136): the registry
// glyph_form_packs, one glyph_forms row per (character, script) and one
// glyph_form_svgs row per drawing, which several rows may share (马 and 馬
// show the drawing of 馬).

// insertBatch is the rows per INSERT of glyph_forms: 9 columns each stays
// under SQLite's 999-variable default limit.
const insertBatch = 100

// ErrNotFound reports an uninstall of an unknown or already uninstalled pack.
var ErrNotFound = pack.NotFound("glyph-forms: pack not found")

// Result counts an import.
type Result struct{ Forms, Drawings int }

// PackInfo is an installed pack with its credits and counts.
type PackInfo struct {
	PackID, Name, Version, License, Attribution, Notice string
	Forms, Characters                                   int
}

// Form is one historical form of a character as a client shows it.
type Form struct {
	Row
	PackID string
	SVG    string
}

// Import installs the glyph-forms pack p: the files are read and checked
// first (CheckPack), then ONE transaction upserts the registry row (clearing
// an uninstall) and, when it changed, replaces the pack's rows and drawings.
// An identical re-import writes nothing.
func Import(ctx context.Context, sqlDB *sql.DB, p pack.Pack) (Result, error) {
	c, err := CheckPack(p)
	if err != nil {
		return Result{}, err
	}
	m := p.Manifest
	res := Result{Forms: len(c.Rows), Drawings: len(c.SVGs)}
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import glyph-forms pack %s: %w", m.ID, err)
	}
	defer tx.Rollback()
	_, changed, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "glyph_form_packs", PackID: m.ID, Stamp: pack.Now(),
		Columns: pack.ManifestColumns(m, pack.Column{Name: "content_hash", Value: c.Hash()})})
	if err != nil {
		return Result{}, fmt.Errorf("register glyph-forms pack %s: %w", m.ID, err)
	}
	if !changed {
		return res, nil
	}
	if err := deleteRows(ctx, tx, m.ID); err != nil {
		return Result{}, fmt.Errorf("import glyph-forms pack %s: %w", m.ID, err)
	}
	files := make([]string, 0, len(c.SVGs))
	for f := range c.SVGs {
		files = append(files, f)
	}
	slices.Sort(files)
	for _, f := range files {
		if _, err := tx.ExecContext(ctx, `INSERT INTO glyph_form_svgs (pack_id, file, svg) VALUES (?, ?, ?)`, m.ID, f, string(c.SVGs[f])); err != nil {
			return Result{}, fmt.Errorf("import glyph-forms pack %s: %w", m.ID, err)
		}
	}
	for start := 0; start < len(c.Rows); start += insertBatch {
		batch := c.Rows[start:min(start+insertBatch, len(c.Rows))]
		args := make([]any, 0, 9*len(batch))
		for _, r := range batch {
			args = append(args, m.ID, r.Char, r.Script, r.File, r.Of, r.Author, r.License, r.Page, r.Revised)
		}
		q := `INSERT INTO glyph_forms (pack_id, char, script, file, of_char, author, license, page, revised) VALUES ` + pack.Tuples(len(batch), 9)
		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			return Result{}, fmt.Errorf("import glyph-forms pack %s: %w", m.ID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import glyph-forms pack %s: %w", m.ID, err)
	}
	return res, nil
}

func deleteRows(ctx context.Context, tx dbx.Execer, packID string) error {
	for _, q := range []string{`DELETE FROM glyph_forms WHERE pack_id = ?`, `DELETE FROM glyph_form_svgs WHERE pack_id = ?`} {
		if _, err := tx.ExecContext(ctx, q, packID); err != nil {
			return err
		}
	}
	return nil
}

// Uninstall soft-deletes the pack packID and removes its rows and drawings,
// in one transaction. An unknown or already uninstalled pack is ErrNotFound.
func Uninstall(ctx context.Context, sqlDB *sql.DB, packID string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("uninstall glyph-forms pack %s: %w", packID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()
	res, err := tx.ExecContext(ctx, `
		UPDATE glyph_form_packs SET deleted_at = ?, updated_at = ?, content_hash = '' WHERE pack_id = ? AND deleted_at IS NULL`, stamp, stamp, packID)
	if err != nil {
		return fmt.Errorf("uninstall glyph-forms pack %s: %w", packID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := deleteRows(ctx, tx, packID); err != nil {
		return fmt.Errorf("uninstall glyph-forms pack %s: %w", packID, err)
	}
	return tx.Commit()
}

// List returns the installed packs by pack id, never nil.
func List(ctx context.Context, q dbx.Querier) ([]PackInfo, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT p.pack_id, p.name, p.version, p.license, p.attribution, p.notice,
			(SELECT COUNT(*) FROM glyph_forms f WHERE f.pack_id = p.pack_id),
			(SELECT COUNT(DISTINCT f.char) FROM glyph_forms f WHERE f.pack_id = p.pack_id)
		FROM glyph_form_packs p WHERE p.deleted_at IS NULL ORDER BY p.pack_id`)
	if err != nil {
		return nil, fmt.Errorf("glyph-forms: list: %w", err)
	}
	defer rows.Close()
	out := []PackInfo{}
	for rows.Next() {
		var p PackInfo
		if err := rows.Scan(&p.PackID, &p.Name, &p.Version, &p.License, &p.Attribution, &p.Notice, &p.Forms, &p.Characters); err != nil {
			return nil, fmt.Errorf("glyph-forms: list: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// maxChars bounds the characters one Lookup asks for.
const maxChars = 16

// Lookup returns the forms of the first of chars that any installed pack
// has forms for, oldest script first, one per script (the lowest pack id
// wins a script two packs both have), and that character. No forms is a
// nil slice and "".
func Lookup(ctx context.Context, q dbx.Querier, chars []string) ([]Form, string, error) {
	var uniq []string
	for _, c := range chars {
		if c != "" && !slices.Contains(uniq, c) && len(uniq) < maxChars {
			uniq = append(uniq, c)
		}
	}
	if len(uniq) == 0 {
		return nil, "", nil
	}
	args := make([]any, len(uniq))
	for i, c := range uniq {
		args[i] = c
	}
	rows, err := q.QueryContext(ctx, `
		SELECT f.pack_id, f.char, f.script, f.file, f.of_char, f.author, f.license, f.page, f.revised, s.svg
		FROM glyph_forms f
		JOIN glyph_form_packs p ON p.pack_id = f.pack_id AND p.deleted_at IS NULL
		JOIN glyph_form_svgs s ON s.pack_id = f.pack_id AND s.file = f.file
		WHERE f.char IN (`+pack.Placeholders(len(uniq))+`)
		ORDER BY f.pack_id`, args...)
	if err != nil {
		return nil, "", fmt.Errorf("glyph-forms: lookup: %w", err)
	}
	defer rows.Close()
	byChar := map[string][]Form{}
	for rows.Next() {
		var f Form
		if err := rows.Scan(&f.PackID, &f.Char, &f.Script, &f.File, &f.Of, &f.Author, &f.License, &f.Page, &f.Revised, &f.SVG); err != nil {
			return nil, "", fmt.Errorf("glyph-forms: lookup: %w", err)
		}
		// Forms imported before Read cleaned the credit still hold Commons' placeholder.
		f.Author = CleanAuthor(f.Author, f.License)
		if !slices.ContainsFunc(byChar[f.Char], func(o Form) bool { return o.Script == f.Script }) {
			byChar[f.Char] = append(byChar[f.Char], f)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("glyph-forms: lookup: %w", err)
	}
	for _, c := range uniq {
		if forms := byChar[c]; len(forms) > 0 {
			slices.SortStableFunc(forms, func(a, b Form) int {
				return slices.Index(Scripts, a.Script) - slices.Index(Scripts, b.Script)
			})
			return forms, c, nil
		}
	}
	return nil, "", nil
}

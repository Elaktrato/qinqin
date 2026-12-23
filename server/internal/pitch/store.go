package pitch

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
	"qinqin/internal/pack"
)

// The store of installed pitch packs (#182): the registry pitch_packs and
// one pitch_accents row per term and reading (migration 105).

// insertBatch is the rows per INSERT: 6 columns each stays under SQLite's
// 999-variable default limit.
const insertBatch = 150

// ErrNotFound reports an uninstall of an unknown or already uninstalled
// pitch pack.
var ErrNotFound = pack.NotFound("pitch: pack not found")

// Result counts an import's rows and the rows it skipped.
type Result struct{ Rows, Skipped int }

// PackInfo is an installed pitch pack with its credits.
type PackInfo struct {
	PackID, Name, Version, Language, License, Attribution, Notice, UpdatedAt string
}

// open returns the pack's data file: pitch.tsv.gz (gunzipped) when present,
// else pitch.tsv.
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

// Import installs the pitch pack p (type pitch, format pitch-tsv): the data
// file is parsed completely (Parse), then ONE transaction upserts the
// pitch_packs row (clearing an uninstall) and, when it changed, replaces the
// pack's rows. The language is stored as its primary subtag. A malformed
// pack is pack.ErrInvalidPack and leaves nothing behind.
func Import(ctx context.Context, sqlDB *sql.DB, p pack.Pack) (Result, error) {
	m := p.Manifest
	if err := m.Validate(); err != nil {
		return Result{}, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	if m.Type != Type {
		return Result{}, fmt.Errorf("%w: %q is a %s pack, not a pitch pack", pack.ErrInvalidPack, m.ID, m.Type)
	}
	if m.Format != Format {
		return Result{}, fmt.Errorf("%w: pitch pack %s: format %q is not %s", pack.ErrInvalidPack, m.ID, m.Format, Format)
	}
	f, err := open(p.Dir)
	if err != nil {
		return Result{}, fmt.Errorf("%w: pitch pack %s: %v", pack.ErrInvalidPack, m.ID, err)
	}
	rows, skipped, err := Parse(f)
	f.Close()
	if err != nil {
		return Result{}, fmt.Errorf("%w: pitch pack %s: %v", pack.ErrInvalidPack, m.ID, err)
	}
	h := sha256.New()
	for _, r := range rows {
		fmt.Fprintf(h, "%s\t%s\t%s\n", r.Term, r.Reading, r.Accents)
	}
	hash := hex.EncodeToString(h.Sum(nil))
	res := Result{Rows: len(rows), Skipped: len(skipped)}

	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import pitch pack %s: %w", m.ID, err)
	}
	defer tx.Rollback()
	language, _, _ := strings.Cut(strings.ToLower(m.Language), "-")
	_, changed, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "pitch_packs", PackID: m.ID, Stamp: pack.Now(),
		Columns: pack.ManifestColumns(m, pack.Column{Name: "language", Value: language}, pack.Column{Name: "content_hash", Value: hash})})
	if err != nil {
		return Result{}, fmt.Errorf("import pitch pack %s: %w", m.ID, err)
	}
	if !changed {
		return res, nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM pitch_accents WHERE pack_id = ?`, m.ID); err != nil {
		return Result{}, fmt.Errorf("import pitch pack %s: %w", m.ID, err)
	}
	for start := 0; start < len(rows); start += insertBatch {
		end := min(start+insertBatch, len(rows))
		args := make([]any, 0, 6*(end-start))
		for i := start; i < end; i++ {
			r := rows[i]
			args = append(args, m.ID, i, r.Term, r.Reading, r.Key, r.Accents)
		}
		q := "INSERT INTO pitch_accents (pack_id, ord, term, reading, key, accents) VALUES " + pack.Tuples(end-start, 6)
		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			return Result{}, fmt.Errorf("import pitch pack %s: %w", m.ID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import pitch pack %s: %w", m.ID, err)
	}
	return res, nil
}

// Uninstall soft-deletes the pack with manifest id packID and removes its
// rows, in one transaction. An unknown or already uninstalled pack returns
// ErrNotFound.
func Uninstall(ctx context.Context, sqlDB *sql.DB, packID string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("uninstall pitch pack %s: %w", packID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()
	res, err := tx.ExecContext(ctx, `
		UPDATE pitch_packs SET deleted_at = ?, updated_at = ? WHERE pack_id = ? AND deleted_at IS NULL`, stamp, stamp, packID)
	if err != nil {
		return fmt.Errorf("uninstall pitch pack %s: %w", packID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM pitch_accents WHERE pack_id = ?`, packID); err != nil {
		return fmt.Errorf("uninstall pitch pack %s: %w", packID, err)
	}
	return tx.Commit()
}

// List returns the installed packs by pack id.
func List(ctx context.Context, sqlDB *sql.DB) ([]PackInfo, error) {
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT pack_id, name, version, language, license, attribution, notice, updated_at
		FROM pitch_packs WHERE deleted_at IS NULL ORDER BY pack_id`)
	if err != nil {
		return nil, fmt.Errorf("pitch: list: %w", err)
	}
	defer rows.Close()
	out := []PackInfo{}
	for rows.Next() {
		var p PackInfo
		if err := rows.Scan(&p.PackID, &p.Name, &p.Version, &p.Language, &p.License, &p.Attribution, &p.Notice, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("pitch: list: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Word is what the matching rule reads of an entry (README "Which accents
// belong to an entry"): its language, written forms in order, kana readings
// in order (search-only ones already left out) and whether it is usually
// written in kana.
type Word struct {
	Language string
	Forms    []string
	Readings []string
	UK       bool
}

// AccentInfo is one served accent: the accent with its kind and pattern.
type AccentInfo struct {
	Downstep int    `json:"downstep"`
	Kind     string `json:"kind"`
	Pattern  string `json:"pattern"`
	Tag      string `json:"tag,omitempty"`
}

// Reading is the pitch of one reading of a word and the pack it comes from.
type Reading struct {
	Reading string
	Morae   []string
	Accents []AccentInfo
	Pack    PackInfo
}

// stored is one pitch_accents row as Lookup reads it.
type stored struct {
	packID, term, key, accents string
}

// Lookup applies the matching rule to w: for each reading with a match,
// its morae and the accents of the first pack (of w's language, by pack id)
// that has one. Readings without a match are left out.
func Lookup(ctx context.Context, sqlDB *sql.DB, w Word) ([]Reading, error) {
	return LookupIn(ctx, sqlDB, w, nil)
}

// LookupIn is Lookup with the installed packs already listed (List), so a
// caller that looks up many words lists them once; nil lists them here.
func LookupIn(ctx context.Context, sqlDB *sql.DB, w Word, all []PackInfo) ([]Reading, error) {
	out := []Reading{}
	var keys []any
	for _, r := range w.Readings {
		if IsReading(r) {
			keys = append(keys, Key(r))
		}
	}
	if len(keys) == 0 {
		return out, nil
	}
	language, _, _ := strings.Cut(strings.ToLower(w.Language), "-")
	if all == nil {
		var err error
		if all, err = List(ctx, sqlDB); err != nil {
			return nil, err
		}
	}
	var packs []PackInfo
	for _, p := range all {
		if p.Language == language {
			packs = append(packs, p)
		}
	}
	if len(packs) == 0 {
		return out, nil
	}
	args := append([]any{language}, keys...)
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT a.pack_id, a.term, a.key, a.accents FROM pitch_accents a
		JOIN pitch_packs p ON p.pack_id = a.pack_id AND p.deleted_at IS NULL AND p.language = ?
		WHERE a.key IN (`+pack.Placeholders(len(keys))+`)
		ORDER BY a.pack_id, a.ord`, args...)
	if err != nil {
		return nil, fmt.Errorf("pitch: lookup: %w", err)
	}
	var found []stored
	for rows.Next() {
		var s stored
		if err := rows.Scan(&s.packID, &s.term, &s.key, &s.accents); err != nil {
			rows.Close()
			return nil, fmt.Errorf("pitch: lookup: %w", err)
		}
		found = append(found, s)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("pitch: lookup: %w", err)
	}
	kanaOK := len(w.Forms) == 0 || w.UK
	seen := map[string]bool{}
	for _, reading := range w.Readings {
		morae, ok := Morae(reading)
		if !ok || seen[reading] {
			continue
		}
		seen[reading] = true
		key := Key(reading)
		for _, p := range packs {
			accents, err := match(found, p.PackID, key, w.Forms, kanaOK)
			if err != nil {
				return nil, err
			}
			if len(accents) == 0 {
				continue
			}
			r := Reading{Reading: reading, Morae: morae, Pack: p}
			for _, a := range accents {
				pat, kind, ok := Pattern(len(morae), a.Downstep)
				if !ok {
					continue // stored rows fit their own reading; a longer same-key spelling cannot occur
				}
				r.Accents = append(r.Accents, AccentInfo{Downstep: a.Downstep, Kind: kind, Pattern: pat, Tag: a.Tag})
			}
			if len(r.Accents) > 0 {
				out = append(out, r)
			}
			break
		}
	}
	return out, nil
}

// match joins the accents of the pack's rows that match key: rows of the
// forms in form order, then a kana term with the same key when kanaOK.
func match(found []stored, packID, key string, forms []string, kanaOK bool) ([]Accent, error) {
	var out []Accent
	add := func(s stored) error {
		list, err := ParseAccents(s.accents)
		if err != nil {
			return fmt.Errorf("pitch: stored accents %q of %s: %w", s.accents, s.packID, err)
		}
		out = Merge(out, list)
		return nil
	}
	for _, form := range forms {
		for _, s := range found {
			if s.packID == packID && s.key == key && s.term == form {
				if err := add(s); err != nil {
					return nil, err
				}
			}
		}
	}
	if kanaOK {
		for _, s := range found {
			if s.packID == packID && s.key == key && !slices.Contains(forms, s.term) && IsReading(s.term) && Key(s.term) == key {
				if err := add(s); err != nil {
					return nil, err
				}
			}
		}
	}
	return out, nil
}

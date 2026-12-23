package exampacks

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"qinqin/internal/dbx"
	"qinqin/internal/pack"
)

// DataFile is the data file of an exam pack.
const DataFile = "exam.json"

// ErrNotFound reports an unknown or uninstalled exam pack.
var ErrNotFound = pack.NotFound("exam pack not found")

// Result describes an import.
type Result struct {
	Items, Questions int
}

// Hash is the content hash stored with a pack: the hex sha256 of its exam.json bytes.
func Hash(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// CheckPack validates the exam pack p as Import does — the manifest, exam.json and its language against the
// manifest's — without writing. Errors are pack.ErrInvalidPack.
func CheckPack(p pack.Pack) ([]byte, *File, error) {
	m := p.Manifest
	if err := m.Validate(); err != nil {
		return nil, nil, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	if m.Type != pack.TypeExam || m.Format != pack.FormatExamJSON {
		return nil, nil, fmt.Errorf("%w: %q is a %s pack (format %s), not an exam pack", pack.ErrInvalidPack, m.ID, m.Type, m.Format)
	}
	fh, err := os.Open(filepath.Join(p.Dir, DataFile))
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, DataFile, err)
	}
	defer fh.Close()
	raw, err := pack.ReadCapped(fh, MaxFileBytes)
	if errors.Is(err, pack.ErrTooLarge) {
		return nil, nil, fmt.Errorf("%w: %s is larger than 16 MiB", pack.ErrInvalidPack, DataFile)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, DataFile, err)
	}
	f, err := Parse(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, DataFile, err)
	}
	if f.Language != m.Language {
		return nil, nil, fmt.Errorf("%w: %s holds an exam of %q, the manifest states %q", pack.ErrInvalidPack, DataFile, f.Language, m.Language)
	}
	return raw, f, nil
}

// Import installs the exam pack p: one transaction upserts the registry row with the raw exam.json, clearing an
// uninstall; an identical re-import (same bytes and manifest fields) writes nothing. A new version replaces the
// questions; reports keep their own copy of the questions they drew, so an old report reads the same.
func Import(ctx context.Context, sqlDB *sql.DB, p pack.Pack) (Result, error) {
	raw, f, err := CheckPack(p)
	if err != nil {
		return Result{}, err
	}
	m := p.Manifest
	res := Result{Items: len(f.Items)}
	for _, it := range f.Items {
		res.Questions += len(it.QuestionsOf())
	}
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import exam pack %s: %w", m.ID, err)
	}
	defer tx.Rollback()
	_, changed, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "exam_packs", PackID: m.ID, Stamp: pack.Now(),
		Columns: pack.ManifestColumns(m, pack.Column{Name: "language", Value: m.Language},
			pack.Column{Name: "level", Value: f.Level},
			pack.Column{Name: "exam_json", Value: string(raw)}, pack.Column{Name: "content_hash", Value: Hash(raw)})})
	if err != nil {
		return Result{}, fmt.Errorf("register exam pack %s: %w", m.ID, err)
	}
	if !changed {
		return res, nil
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import exam pack %s: %w", m.ID, err)
	}
	return res, nil
}

// Uninstall soft-deletes the exam pack packID (a re-import revives it). Learners' exam reports keep their copies of
// the questions and stay. An unknown or already uninstalled pack is ErrNotFound.
func Uninstall(ctx context.Context, sqlDB *sql.DB, packID string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("uninstall exam pack %s: %w", packID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()
	res, err := tx.ExecContext(ctx, `
		UPDATE exam_packs SET deleted_at = ?, updated_at = ? WHERE pack_id = ? AND deleted_at IS NULL`, stamp, stamp, packID)
	if err != nil {
		return fmt.Errorf("uninstall exam pack %s: %w", packID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

// Pack is one live exam pack with its credits and its parsed exam.
type Pack struct {
	ID          string
	Name        string
	Version     string
	Language    string
	Level       string
	License     string
	Attribution string
	Notice      string
	// Hash is the content hash of its exam.json.
	Hash string
	// File is its parsed exam.json; nil when the stored file does not parse (one a newer qinqin wrote): such a
	// pack offers no exam.
	File *File
}

const packColumns = `pack_id, name, version, language, level, license, attribution, notice, content_hash, exam_json`

func scanPack(scan func(...any) error) (Pack, error) {
	var p Pack
	var raw string
	if err := scan(&p.ID, &p.Name, &p.Version, &p.Language, &p.Level, &p.License, &p.Attribution, &p.Notice, &p.Hash, &raw); err != nil {
		return Pack{}, err
	}
	if f, err := Parse([]byte(raw)); err == nil {
		p.File = f
	}
	return p, nil
}

// List returns the live exam packs by pack id; language "" lists every language.
func List(ctx context.Context, q dbx.Querier, language string) ([]Pack, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+packColumns+`
		FROM exam_packs WHERE deleted_at IS NULL AND (? = '' OR language = ?) ORDER BY pack_id`, language, language)
	if err != nil {
		return nil, fmt.Errorf("exam packs: list: %w", err)
	}
	defer rows.Close()
	out := []Pack{}
	for rows.Next() {
		p, err := scanPack(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("exam packs: list: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("exam packs: list: %w", err)
	}
	return out, nil
}

// Get returns the live exam pack packID; ErrNotFound when it is not installed.
func Get(ctx context.Context, q dbx.Querier, packID string) (Pack, error) {
	p, err := scanPack(q.QueryRowContext(ctx, `SELECT `+packColumns+` FROM exam_packs WHERE pack_id = ? AND deleted_at IS NULL`, packID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return Pack{}, ErrNotFound
	}
	if err != nil {
		return Pack{}, fmt.Errorf("exam packs: %s: %w", packID, err)
	}
	return p, nil
}

package phrasebooks

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"qinqin/internal/dbx"
	"qinqin/internal/pack"
)

// DataFile is the data file of a phrasebook pack.
const DataFile = "phrasebook.json"

// ErrNotFound reports an unknown or uninstalled phrasebook pack.
var ErrNotFound = pack.NotFound("phrasebook not found")

// Result describes an import.
type Result struct {
	Situations, Phrases int
}

// Hash is the content hash stored with a pack: the hex sha256 of its phrasebook.json bytes.
func Hash(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// CheckPack validates the phrasebook pack p as Import does — the manifest, phrasebook.json and its language against
// the manifest's — without writing. Errors are pack.ErrInvalidPack.
func CheckPack(p pack.Pack) ([]byte, *File, error) {
	m := p.Manifest
	if err := m.Validate(); err != nil {
		return nil, nil, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	if m.Type != pack.TypePhrasebook || m.Format != pack.FormatPhrasebookJSON {
		return nil, nil, fmt.Errorf("%w: %q is a %s pack (format %s), not a phrasebook pack", pack.ErrInvalidPack, m.ID, m.Type, m.Format)
	}
	fh, err := os.Open(filepath.Join(p.Dir, DataFile))
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, DataFile, err)
	}
	defer fh.Close()
	raw, err := pack.ReadCapped(fh, MaxFileBytes)
	if errors.Is(err, pack.ErrTooLarge) {
		return nil, nil, fmt.Errorf("%w: %s is larger than 4 MiB", pack.ErrInvalidPack, DataFile)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, DataFile, err)
	}
	f, err := Parse(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, DataFile, err)
	}
	if f.Language != m.Language {
		return nil, nil, fmt.Errorf("%w: %s holds a phrasebook of %q, the manifest states %q", pack.ErrInvalidPack, DataFile, f.Language, m.Language)
	}
	return raw, f, nil
}

// Import installs the phrasebook pack p: one transaction upserts the registry row with the raw phrasebook.json,
// clearing an uninstall; an identical re-import (same bytes and manifest fields) writes nothing.
func Import(ctx context.Context, sqlDB *sql.DB, p pack.Pack) (Result, error) {
	raw, f, err := CheckPack(p)
	if err != nil {
		return Result{}, err
	}
	m := p.Manifest
	res := Result{Situations: len(f.Situations), Phrases: f.Count()}
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import phrasebook %s: %w", m.ID, err)
	}
	defer tx.Rollback()
	_, changed, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "phrasebook_packs", PackID: m.ID, Stamp: pack.Now(),
		Columns: pack.ManifestColumns(m, pack.Column{Name: "language", Value: m.Language},
			pack.Column{Name: "mark", Value: f.Mark}, pack.Column{Name: "translations", Value: strings.Join(f.Translations, ",")},
			pack.Column{Name: "phrase_count", Value: f.Count()},
			pack.Column{Name: "phrasebook_json", Value: string(raw)}, pack.Column{Name: "content_hash", Value: Hash(raw)})})
	if err != nil {
		return Result{}, fmt.Errorf("register phrasebook %s: %w", m.ID, err)
	}
	if !changed {
		return res, nil
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import phrasebook %s: %w", m.ID, err)
	}
	return res, nil
}

// Uninstall soft-deletes the phrasebook pack packID (a re-import revives it). An unknown or already uninstalled pack
// is ErrNotFound.
func Uninstall(ctx context.Context, sqlDB *sql.DB, packID string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("uninstall phrasebook %s: %w", packID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()
	res, err := tx.ExecContext(ctx, `
		UPDATE phrasebook_packs SET deleted_at = ?, updated_at = ? WHERE pack_id = ? AND deleted_at IS NULL`, stamp, stamp, packID)
	if err != nil {
		return fmt.Errorf("uninstall phrasebook %s: %w", packID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

// Pack is one live phrasebook pack with its credits and its parsed phrasebook.
type Pack struct {
	ID          string
	Name        string
	Version     string
	Language    string
	License     string
	Attribution string
	Notice      string
	// Hash is the content hash of its phrasebook.json.
	Hash string
	// Mark, Translations and Phrases are its phrasebook.json's mark, explanation languages and phrase count, as
	// recorded at import.
	Mark         string
	Translations []string
	Phrases      int
	// File is its parsed phrasebook.json; nil when the stored file does not parse (one a newer qinqin wrote).
	File *File
}

const (
	metaColumns = `pack_id, name, version, language, license, attribution, notice, content_hash, mark, translations, phrase_count`
	packColumns = metaColumns + `, phrasebook_json`
)

func scanMeta(scan func(...any) error, more ...any) (Pack, error) {
	var p Pack
	var translations string
	err := scan(append([]any{&p.ID, &p.Name, &p.Version, &p.Language, &p.License, &p.Attribution, &p.Notice, &p.Hash,
		&p.Mark, &translations, &p.Phrases}, more...)...)
	p.Translations = []string{}
	if translations != "" {
		p.Translations = strings.Split(translations, ",")
	}
	return p, err
}

// List returns the live phrasebook packs by pack id, without their phrases (File nil); language "" lists every
// language.
func List(ctx context.Context, q dbx.Querier, language string) ([]Pack, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+metaColumns+`
		FROM phrasebook_packs WHERE deleted_at IS NULL AND (? = '' OR language = ?) ORDER BY pack_id`, language, language)
	if err != nil {
		return nil, fmt.Errorf("phrasebooks: list: %w", err)
	}
	defer rows.Close()
	out := []Pack{}
	for rows.Next() {
		p, err := scanMeta(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("phrasebooks: list: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("phrasebooks: list: %w", err)
	}
	return out, nil
}

// Get returns the live phrasebook pack packID with its parsed phrasebook; ErrNotFound when it is not installed.
func Get(ctx context.Context, q dbx.Querier, packID string) (Pack, error) {
	var raw string
	p, err := scanMeta(q.QueryRowContext(ctx, `SELECT `+packColumns+` FROM phrasebook_packs WHERE pack_id = ? AND deleted_at IS NULL`, packID).
		Scan, &raw)
	if errors.Is(err, sql.ErrNoRows) {
		return Pack{}, ErrNotFound
	}
	if err != nil {
		return Pack{}, fmt.Errorf("phrasebooks: %s: %w", packID, err)
	}
	p.File = parsed.parse(p.ID, p.Hash, raw)
	return p, nil
}

// parsedBooks keeps the parsed phrasebook.json of each pack and content hash (nil when it does not parse), so a
// phrasebook is parsed once however many requests read it. A kept File is shared by every caller and read-only.
type parsedBooks struct {
	mu   sync.Mutex
	byID map[string]*File
}

// maxParsed bounds parsedBooks: a server has a phrasebook per language; past the bound it starts over.
const maxParsed = 64

var parsed parsedBooks

func (p *parsedBooks) parse(packID, hash, raw string) *File {
	key := packID + "\x00" + hash
	p.mu.Lock()
	f, ok := p.byID[key]
	p.mu.Unlock()
	if ok {
		return f
	}
	f, err := Parse([]byte(raw))
	if err != nil {
		f = nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.byID == nil || len(p.byID) >= maxParsed {
		p.byID = map[string]*File{}
	}
	p.byID[key] = f
	return f
}

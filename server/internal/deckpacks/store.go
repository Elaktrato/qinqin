package deckpacks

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
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
)

// DataFile is the data file of a deck pack.
const DataFile = "decks.json"

// ErrNotFound reports an unknown or uninstalled deck pack.
var ErrNotFound = pack.NotFound("deck pack not found")

// Result describes an import.
type Result struct {
	Decks, Entries int
}

// Hash is the content hash stored with a pack: the hex sha256 of its decks.json bytes.
func Hash(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// CheckPack validates the deck pack p as Import does — the manifest, decks.json and its language against the
// manifest's — without writing. Errors are pack.ErrInvalidPack.
func CheckPack(p pack.Pack) ([]byte, *File, error) {
	m := p.Manifest
	if err := m.Validate(); err != nil {
		return nil, nil, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	if m.Type != pack.TypeDecks || m.Format != pack.FormatDecksJSON {
		return nil, nil, fmt.Errorf("%w: %q is a %s pack (format %s), not a deck pack", pack.ErrInvalidPack, m.ID, m.Type, m.Format)
	}
	fh, err := os.Open(filepath.Join(p.Dir, DataFile))
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, DataFile, err)
	}
	defer fh.Close()
	raw, err := pack.ReadCapped(fh, MaxFileBytes)
	if errors.Is(err, pack.ErrTooLarge) {
		return nil, nil, fmt.Errorf("%w: %s is larger than 1 MiB", pack.ErrInvalidPack, DataFile)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, DataFile, err)
	}
	f, err := Parse(raw)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %s: %v", pack.ErrInvalidPack, DataFile, err)
	}
	if f.Language != m.Language {
		return nil, nil, fmt.Errorf("%w: %s holds decks of %q, the manifest states %q", pack.ErrInvalidPack, DataFile, f.Language, m.Language)
	}
	return raw, f, nil
}

// Import installs the deck pack p: one transaction upserts the registry row with the raw decks.json, clearing an
// uninstall; an identical re-import (same bytes and manifest fields) writes nothing. Nothing is resolved here: the
// words are found when a deck is asked for (Resolve).
func Import(ctx context.Context, sqlDB *sql.DB, p pack.Pack) (Result, error) {
	raw, f, err := CheckPack(p)
	if err != nil {
		return Result{}, err
	}
	m := p.Manifest
	res := Result{Decks: len(f.Decks)}
	for _, d := range f.Decks {
		res.Entries += len(d.Entries)
	}
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import deck pack %s: %w", m.ID, err)
	}
	defer tx.Rollback()
	_, changed, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "deck_packs", PackID: m.ID, Stamp: pack.Now(),
		Columns: pack.ManifestColumns(m, pack.Column{Name: "language", Value: m.Language},
			pack.Column{Name: "decks_json", Value: string(raw)}, pack.Column{Name: "content_hash", Value: Hash(raw)})})
	if err != nil {
		return Result{}, fmt.Errorf("register deck pack %s: %w", m.ID, err)
	}
	if !changed {
		return res, nil
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import deck pack %s: %w", m.ID, err)
	}
	return res, nil
}

// Uninstall soft-deletes the deck pack packID (a re-import revives it). Learners' copies of its decks are their own
// decks and stay. An unknown or already uninstalled pack is ErrNotFound.
func Uninstall(ctx context.Context, sqlDB *sql.DB, packID string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("uninstall deck pack %s: %w", packID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()
	res, err := tx.ExecContext(ctx, `
		UPDATE deck_packs SET deleted_at = ?, updated_at = ? WHERE pack_id = ? AND deleted_at IS NULL`, stamp, stamp, packID)
	if err != nil {
		return fmt.Errorf("uninstall deck pack %s: %w", packID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

// Pack is one live deck pack with its credits and its parsed decks.
type Pack struct {
	ID          string
	Name        string
	Version     string
	Language    string
	License     string
	Attribution string
	Notice      string
	// Hash is the content hash of its decks.json.
	Hash string
	// File is its parsed decks.json; nil when the stored file does not parse
	// (one a newer qinqin wrote): such a pack lists no decks.
	File *File
}

const packColumns = `pack_id, name, version, language, license, attribution, notice, content_hash, decks_json`

func scanPack(scan func(...any) error) (Pack, error) {
	var p Pack
	var raw string
	if err := scan(&p.ID, &p.Name, &p.Version, &p.Language, &p.License, &p.Attribution, &p.Notice, &p.Hash, &raw); err != nil {
		return Pack{}, err
	}
	if f, err := Parse([]byte(raw)); err == nil {
		p.File = f
	}
	return p, nil
}

// List returns the live deck packs by pack id; language "" lists every language.
func List(ctx context.Context, q dbx.Querier, language string) ([]Pack, error) {
	rows, err := q.QueryContext(ctx, `SELECT `+packColumns+`
		FROM deck_packs WHERE deleted_at IS NULL AND (? = '' OR language = ?) ORDER BY pack_id`, language, language)
	if err != nil {
		return nil, fmt.Errorf("deck packs: list: %w", err)
	}
	defer rows.Close()
	out := []Pack{}
	for rows.Next() {
		p, err := scanPack(rows.Scan)
		if err != nil {
			return nil, fmt.Errorf("deck packs: list: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("deck packs: list: %w", err)
	}
	return out, nil
}

// Get returns the live deck pack packID; ErrNotFound when it is not installed.
func Get(ctx context.Context, q dbx.Querier, packID string) (Pack, error) {
	p, err := scanPack(q.QueryRowContext(ctx, `SELECT `+packColumns+` FROM deck_packs WHERE pack_id = ? AND deleted_at IS NULL`, packID).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return Pack{}, ErrNotFound
	}
	if err != nil {
		return Pack{}, fmt.Errorf("deck packs: %s: %w", packID, err)
	}
	return p, nil
}

// Resolver finds the word entry a deck entry names; lexicon.Store implements it.
type Resolver interface {
	KeyedWordID(ctx context.Context, language, key string) (int64, error)
	BestWordReadingID(ctx context.Context, language, form, reading string) (int64, error)
}

// Resolve returns the entry ids of each deck of f, in deck order: an entry's key names the live word with that
// entry key (lexicon.Store.KeyedWordID); without a key, or when no live word has it, the form and reading resolve
// as a level list's word does (lexicon.Store.BestWordReadingID). An entry that resolves to nothing is left out, and
// so is one that resolves to a word the deck already holds. Contract: docs/contracts/deck-packs/resolution.json.
func Resolve(ctx context.Context, r Resolver, f *File) ([][]int64, error) {
	type ref struct{ key, form, reading string }
	memo := map[ref]int64{}
	out := make([][]int64, len(f.Decks))
	for i, d := range f.Decks {
		ids := []int64{}
		seen := map[int64]bool{}
		for _, e := range d.Entries {
			k := ref{e.Key, e.Form, e.Reading}
			id, ok := memo[k]
			if !ok {
				var err error
				id, err = resolveOne(ctx, r, f.Language, e)
				if err != nil {
					return nil, err
				}
				memo[k] = id
			}
			if id == 0 || seen[id] {
				continue
			}
			seen[id] = true
			ids = append(ids, id)
		}
		out[i] = ids
	}
	return out, nil
}

// resolveOne is the entry id of e, 0 when nothing resolves.
func resolveOne(ctx context.Context, r Resolver, language string, e Entry) (int64, error) {
	if e.Key != "" {
		id, err := r.KeyedWordID(ctx, language, e.Key)
		if err == nil {
			return id, nil
		}
		if !errors.Is(err, lexicon.ErrNotFound) {
			return 0, err
		}
	}
	id, err := r.BestWordReadingID(ctx, language, e.Form, e.Reading)
	if errors.Is(err, lexicon.ErrNotFound) {
		return 0, nil
	}
	return id, err
}

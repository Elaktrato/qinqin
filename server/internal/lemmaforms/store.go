package lemmaforms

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
	"strings"

	"qinqin/internal/dbx"
	"qinqin/internal/lang"
	"qinqin/internal/pack"
)

// The store of installed form index packs: the registry lemma_form_packs and
// the rows lemma_form_lemmas, lemma_form_tags and lemma_forms (migration
// 142).

// insertBatch is the form rows per INSERT: 7 columns each stays under
// SQLite's 999-variable default limit.
const insertBatch = 140

// ErrNotFound reports an uninstall of an unknown or already uninstalled
// form index pack.
var ErrNotFound = pack.NotFound("lemmaforms: pack not found")

// Result counts an import's rows.
type Result struct{ Forms, Lemmas int }

// PackInfo is an installed form index pack with its credits.
type PackInfo struct {
	PackID, Name, Version, Language, License, Attribution, Notice string
}

// open returns the pack's data file: forms.tsv.gz (gunzipped) when present,
// else forms.tsv.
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
		}{gz, f}, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	return os.Open(filepath.Join(dir, File))
}

// language is the code a pack is stored under: its manifest language,
// lower case, as given (ru).
func language(m pack.Manifest) string { return strings.ToLower(m.Language) }

// CheckPack validates the form index pack p as Import would: its manifest
// and every line of its file (Scan). It returns the file's hash (the hex
// sha256 of its uncompressed bytes) and what Scan counted. The staged upload
// calls it before the licence review.
func CheckPack(p pack.Pack) (string, Stats, error) {
	m := p.Manifest
	if err := m.Validate(); err != nil {
		return "", Stats{}, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	if m.Type != Type || m.Format != Format {
		return "", Stats{}, fmt.Errorf("%w: %q is a %s pack (format %s), not a %s pack", pack.ErrInvalidPack, m.ID, m.Type, m.Format, Type)
	}
	f, err := open(p.Dir)
	if err != nil {
		return "", Stats{}, fmt.Errorf("%w: %s pack %s: %v", pack.ErrInvalidPack, Type, m.ID, err)
	}
	defer f.Close()
	h := sha256.New()
	st, err := Scan(language(m), io.TeeReader(f, h), func(Row) error { return nil })
	if err != nil {
		return "", Stats{}, fmt.Errorf("%w: %s pack %s: %v", pack.ErrInvalidPack, Type, m.ID, err)
	}
	return hex.EncodeToString(h.Sum(nil)), st, nil
}

// Import installs the form index pack p (type lemma-forms, format
// forms-tsv): the file is checked completely first (CheckPack), then ONE
// transaction upserts the registry row (clearing an uninstall) and, when it
// changed, replaces the pack's rows, reading the file a second time; the
// set of languages with a pack is reloaded after the commit (Live). A
// malformed pack is pack.ErrInvalidPack and leaves nothing behind.
func Import(ctx context.Context, sqlDB *sql.DB, p pack.Pack) (Result, error) {
	hash, st, err := CheckPack(p)
	if err != nil {
		return Result{}, err
	}
	m := p.Manifest
	res := Result{Forms: st.Rows, Lemmas: st.Lemmas}
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import %s pack %s: %w", Type, m.ID, err)
	}
	defer tx.Rollback()
	_, changed, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "lemma_form_packs", PackID: m.ID, Stamp: pack.Now(),
		Columns: pack.ManifestColumns(m, pack.Column{Name: "language", Value: language(m)}, pack.Column{Name: "content_hash", Value: hash})})
	if err != nil {
		return Result{}, fmt.Errorf("import %s pack %s: %w", Type, m.ID, err)
	}
	if !changed {
		return res, nil
	}
	if err := deleteRows(ctx, tx, m.ID); err != nil {
		return Result{}, fmt.Errorf("import %s pack %s: %w", Type, m.ID, err)
	}
	if err := insertRows(ctx, tx, p, language(m)); err != nil {
		return Result{}, fmt.Errorf("import %s pack %s: %w", Type, m.ID, err)
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import %s pack %s: %w", Type, m.ID, err)
	}
	reloadAfterCommit(ctx, sqlDB, m.ID)
	return res, nil
}

// insertRows writes the rows of p's file: each (lemma, part of speech) and
// each grammeme list once, every form row once (a repeated line is stored
// once).
func insertRows(ctx context.Context, tx *dbx.Tx, p pack.Pack, language string) error {
	f, err := open(p.Dir)
	if err != nil {
		return err
	}
	defer f.Close()
	insLemma, err := tx.PrepareContext(ctx, `INSERT INTO lemma_form_lemmas (pack_id, lemma, pos) VALUES (?, ?, ?)`)
	if err != nil {
		return err
	}
	defer insLemma.Close()
	insTags, err := tx.PrepareContext(ctx, `INSERT INTO lemma_form_tags (pack_id, tags) VALUES (?, ?)`)
	if err != nil {
		return err
	}
	defer insTags.Close()
	lemmaIDs, tagIDs := map[string]int64{}, map[string]int64{}
	id := func(ids map[string]int64, k string, ins *sql.Stmt, args ...any) (int64, error) {
		if v, ok := ids[k]; ok {
			return v, nil
		}
		r, err := ins.ExecContext(ctx, args...)
		if err != nil {
			return 0, err
		}
		v, err := r.LastInsertId()
		ids[k] = v
		return v, err
	}
	var batch []any
	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		q := "INSERT OR IGNORE INTO lemma_forms (key, lemma_id, tags_id, form, stressed, ord, fold) VALUES " + pack.Tuples(len(batch)/7, 7)
		_, err := tx.ExecContext(ctx, q, batch...)
		batch = batch[:0]
		return err
	}
	line := 0
	_, err = Scan(language, f, func(r Row) error {
		line++
		lid, err := id(lemmaIDs, r.Lemma+"\t"+r.POS, insLemma, p.Manifest.ID, r.Lemma, r.POS)
		if err != nil {
			return err
		}
		tags := strings.Join(r.Tags, ",")
		tid, err := id(tagIDs, tags, insTags, p.Manifest.ID, tags)
		if err != nil {
			return err
		}
		key, form := Key(language, r.Form), ""
		if r.Form != key {
			form = r.Form
		}
		// The fold (migration 143): only in a language that folds diacritics.
		batch = append(batch, key, lid, tid, form, r.Stressed, line, lang.FormFold(language, r.Form))
		if len(batch) == 7*insertBatch {
			return flush()
		}
		return nil
	})
	if err != nil {
		return err
	}
	return flush()
}

// deleteRows removes the rows of pack packID.
func deleteRows(ctx context.Context, tx *dbx.Tx, packID string) error {
	for _, q := range []string{
		`DELETE FROM lemma_forms WHERE lemma_id IN (SELECT id FROM lemma_form_lemmas WHERE pack_id = ?)`,
		`DELETE FROM lemma_form_lemmas WHERE pack_id = ?`,
		`DELETE FROM lemma_form_tags WHERE pack_id = ?`,
	} {
		if _, err := tx.ExecContext(ctx, q, packID); err != nil {
			return err
		}
	}
	return nil
}

// Uninstall soft-deletes the pack packID and removes its rows, in one
// transaction, and reloads the languages with a pack. An unknown or already
// uninstalled pack returns ErrNotFound.
func Uninstall(ctx context.Context, sqlDB *sql.DB, packID string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("uninstall %s pack %s: %w", Type, packID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()
	res, err := tx.ExecContext(ctx, `
		UPDATE lemma_form_packs SET deleted_at = ?, updated_at = ? WHERE pack_id = ? AND deleted_at IS NULL`, stamp, stamp, packID)
	if err != nil {
		return fmt.Errorf("uninstall %s pack %s: %w", Type, packID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if err := deleteRows(ctx, tx, packID); err != nil {
		return fmt.Errorf("uninstall %s pack %s: %w", Type, packID, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("uninstall %s pack %s: %w", Type, packID, err)
	}
	reloadAfterCommit(ctx, sqlDB, packID)
	return nil
}

// List returns the installed packs by pack id.
func List(ctx context.Context, q dbx.Querier) ([]PackInfo, error) {
	rows, err := q.QueryContext(ctx, `SELECT pack_id, name, version, language, license, attribution, notice
		FROM lemma_form_packs WHERE deleted_at IS NULL ORDER BY pack_id`)
	if err != nil {
		return nil, fmt.Errorf("lemmaforms: list: %w", err)
	}
	defer rows.Close()
	out := []PackInfo{}
	for rows.Next() {
		var p PackInfo
		if err := rows.Scan(&p.PackID, &p.Name, &p.Version, &p.Language, &p.License, &p.Attribution, &p.Notice); err != nil {
			return nil, fmt.Errorf("lemmaforms: list: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Form is one stored form of a lemma that a key matched.
type Form struct {
	// Form is the form as written (ещё for the key еще).
	Form string
	// Stressed is the form with its stress marks, "" when the pack gives
	// none.
	Stressed string
	Tags     []string
	// Ord is the form's line in its pack's file.
	Ord int
}

// Lemma is one lemma a key matched, with the forms of it under that key.
type Lemma struct {
	Lemma, POS string
	Forms      []Form
}

// batchKeys is how many keys one IN (...) list binds.
const batchKeys = 500

// ByKeys returns, for each key that has rows in a live pack of language,
// its lemmas: in pack id order, then the order the pack's file first named
// each (lemma, part of speech), at most MaxLemmasPerKey; each with its
// forms under the key in file order. Keys without
// rows are absent.
func ByKeys(ctx context.Context, q dbx.Querier, language string, keys []string) (map[string][]Lemma, error) {
	out := map[string][]Lemma{}
	for start := 0; start < len(keys); start += batchKeys {
		chunk := keys[start:min(start+batchKeys, len(keys))]
		args := make([]any, 0, len(chunk)+1)
		for _, k := range chunk {
			args = append(args, k)
		}
		args = append(args, strings.ToLower(language))
		rows, err := q.QueryContext(ctx, `
			SELECT f.key, f.form, f.stressed, l.lemma, l.pos, t.tags, f.ord FROM lemma_forms f
			CROSS JOIN lemma_form_lemmas l ON l.id = f.lemma_id
			JOIN lemma_form_packs p ON p.pack_id = l.pack_id
			JOIN lemma_form_tags t ON t.id = f.tags_id
			WHERE f.key IN (`+pack.Placeholders(len(chunk))+`) AND p.language = ? AND p.deleted_at IS NULL
			ORDER BY f.key, l.pack_id, l.id, f.ord`, args...)
		if err != nil {
			return nil, fmt.Errorf("lemmaforms: by keys: %w", err)
		}
		for rows.Next() {
			var key, form, stressed, lemma, pos, tags string
			var ord int
			if err := rows.Scan(&key, &form, &stressed, &lemma, &pos, &tags, &ord); err != nil {
				rows.Close()
				return nil, fmt.Errorf("lemmaforms: by keys: %w", err)
			}
			if form == "" {
				form = key
			}
			f := Form{Form: form, Stressed: stressed, Ord: ord}
			if tags != "" {
				f.Tags = strings.Split(tags, ",")
			}
			ls := out[key]
			if n := len(ls); n > 0 && ls[n-1].Lemma == lemma && ls[n-1].POS == pos {
				ls[n-1].Forms = append(ls[n-1].Forms, f)
				continue
			}
			if !containsLemma(ls, lemma, pos) && len(ls) < MaxLemmasPerKey {
				out[key] = append(ls, Lemma{Lemma: lemma, POS: pos, Forms: []Form{f}})
				continue
			}
			for i := range ls {
				if ls[i].Lemma == lemma && ls[i].POS == pos {
					ls[i].Forms = append(ls[i].Forms, f)
				}
			}
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, fmt.Errorf("lemmaforms: by keys: %w", err)
		}
	}
	return out, nil
}

func containsLemma(ls []Lemma, lemma, pos string) bool {
	for _, l := range ls {
		if l.Lemma == lemma && l.POS == pos {
			return true
		}
	}
	return false
}

// MaxOthers bounds Others' answer.
const MaxOthers = 32

// Other is a form of the index that differs from a word only in its marks.
type Other struct {
	Form  string `json:"form"`
	Lemma string `json:"lemma"`
	POS   string `json:"pos"`
	// Tags are the form's grammemes, in the file's order.
	Tags []string `json:"tags"`
}

// Others returns the forms of the live packs of language that differ from
// word only in their accents, tilde or cedilla (lang.FormFold: pode for pôde,
// pratica for prática), never word itself, each (form, lemma, part of speech,
// grammemes) once, in pack id order and then file order, at most MaxOthers. None in a
// language whose profile does not fold diacritics (its rows have no fold).
// The typed-answer check asks it (#741, cards/typed-answers.json).
func Others(ctx context.Context, q dbx.Querier, language, word string) ([]Other, error) {
	fold := lang.FormFold(language, word)
	if fold == "" {
		return []Other{}, nil
	}
	self := Key(language, word)
	rows, err := q.QueryContext(ctx, `
		SELECT f.key, f.form, l.lemma, l.pos, t.tags FROM lemma_forms f
		CROSS JOIN lemma_form_lemmas l ON l.id = f.lemma_id
		JOIN lemma_form_packs p ON p.pack_id = l.pack_id
		JOIN lemma_form_tags t ON t.id = f.tags_id
		WHERE f.fold = ? AND f.fold != '' AND p.language = ? AND p.deleted_at IS NULL
		ORDER BY l.pack_id, f.ord`, fold, strings.ToLower(language))
	if err != nil {
		return nil, fmt.Errorf("lemmaforms: others: %w", err)
	}
	defer rows.Close()
	out := []Other{}
	seen := map[string]bool{}
	for rows.Next() {
		var key, form, lemma, pos, tags string
		if err := rows.Scan(&key, &form, &lemma, &pos, &tags); err != nil {
			return nil, fmt.Errorf("lemmaforms: others: %w", err)
		}
		if form == "" {
			form = key
		}
		o := Other{Form: form, Lemma: lemma, POS: pos, Tags: []string{}}
		if tags != "" {
			o.Tags = strings.Split(tags, ",")
		}
		id := form + "\t" + lemma + "\t" + pos + "\t" + tags
		if key == self || seen[id] {
			continue
		}
		seen[id] = true
		if out = append(out, o); len(out) == MaxOthers {
			break
		}
	}
	return out, rows.Err()
}

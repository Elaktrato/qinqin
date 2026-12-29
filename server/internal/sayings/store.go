package sayings

import (
	"compress/gzip"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/dbx"
	"qinqin/internal/lang"
	"qinqin/internal/pack"
)

// The store of installed saying packs: the registry saying_packs and one
// sayings row per saying (migration 153).

// insertBatch is the rows per INSERT: 14 columns each (980 variables) stays under SQLite's
// 999-variable default limit.
const insertBatch = 70

// Page limits of List.
const (
	DefaultLimit = 30
	MaxLimit     = 100
	MaxQuery     = 100
)

// ErrNotFound reports an uninstall of an unknown or already uninstalled
// saying pack.
var ErrNotFound = pack.NotFound("sayings: pack not found")

// Result counts an import's sayings.
type Result struct{ Sayings int }

// PackInfo is an installed saying pack with its credits.
type PackInfo struct {
	PackID, Name, Version, Language, License, Attribution, Notice, UpdatedAt string
}

// Item is one installed saying with the pack it comes from.
type Item struct {
	Saying
	PackID string
	Ord    int
}

// open returns the pack's data file: sayings.jsonl.gz (gunzipped) when
// present, else sayings.jsonl.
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

// CheckPack validates the saying pack p as Import does (the manifest, then the whole data file, Parse) without
// writing: an upload is checked before its licence review. Errors are pack.ErrInvalidPack.
func CheckPack(p pack.Pack) ([]Saying, error) {
	m := p.Manifest
	if err := m.Validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	if m.Type != Type {
		return nil, fmt.Errorf("%w: %q is a %s pack, not a saying pack", pack.ErrInvalidPack, m.ID, m.Type)
	}
	if m.Format != Format {
		return nil, fmt.Errorf("%w: saying pack %s: format %q is not %s", pack.ErrInvalidPack, m.ID, m.Format, Format)
	}
	f, err := open(p.Dir)
	if err != nil {
		return nil, fmt.Errorf("%w: saying pack %s: %v", pack.ErrInvalidPack, m.ID, err)
	}
	defer f.Close()
	list, err := Parse(f)
	if err != nil {
		return nil, fmt.Errorf("%w: saying pack %s: %v", pack.ErrInvalidPack, m.ID, err)
	}
	return list, nil
}

// Import installs the saying pack p (type sayings, format sayings-jsonl):
// the data file is parsed completely (Parse), then ONE transaction upserts
// the saying_packs row (clearing an uninstall) and, when it changed,
// replaces the pack's sayings. The language is stored as its primary
// subtag. A malformed pack is pack.ErrInvalidPack and leaves nothing behind.
func Import(ctx context.Context, sqlDB *sql.DB, p pack.Pack) (Result, error) {
	m := p.Manifest
	list, err := CheckPack(p)
	if err != nil {
		return Result{}, err
	}
	h := sha256.New()
	// The index version: a change to how words or search are derived bumps
	// it, so installed packs are imported again (2: elided words, wordsOf).
	h.Write([]byte("index:2\n"))
	enc := json.NewEncoder(h)
	for _, s := range list {
		if err := enc.Encode(s); err != nil {
			return Result{}, err
		}
	}
	hash := hex.EncodeToString(h.Sum(nil))
	res := Result{Sayings: len(list)}

	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import saying pack %s: %w", m.ID, err)
	}
	defer tx.Rollback()
	language := lang.Primary(m.Language)
	_, changed, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "saying_packs", PackID: m.ID, Stamp: pack.Now(),
		Columns: pack.ManifestColumns(m, pack.Column{Name: "language", Value: language}, pack.Column{Name: "content_hash", Value: hash})})
	if err != nil {
		return Result{}, fmt.Errorf("import saying pack %s: %w", m.ID, err)
	}
	if !changed {
		return res, nil
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sayings WHERE pack_id = ?`, m.ID); err != nil {
		return Result{}, fmt.Errorf("import saying pack %s: %w", m.ID, err)
	}
	for start := 0; start < len(list); start += insertBatch {
		end := min(start+insertBatch, len(list))
		args := make([]any, 0, 14*(end-start))
		for i := start; i < end; i++ {
			s := list[i]
			variants, _ := json.Marshal(nonNil(s.Variants))
			meanings, _ := json.Marshal(s.Meanings)
			examples, _ := json.Marshal(nonNil(s.Examples))
			args = append(args, m.ID, i, s.Text, string(variants), s.Reading, s.Kind, s.Literal, string(meanings),
				string(examples), s.Origin, boolInt(s.Rude), wordsOf(s, language), searchOf(s),
				strings.ReplaceAll(Fold(s.Reading), " ", ""))
		}
		q := "INSERT INTO sayings (pack_id, ord, text, variants, reading, kind, literal, meanings, examples, origin, rude, words, search, reading_key) VALUES " +
			pack.Tuples(end-start, 14)
		if _, err := tx.ExecContext(ctx, q, args...); err != nil {
			return Result{}, fmt.Errorf("import saying pack %s: %w", m.ID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import saying pack %s: %w", m.ID, err)
	}
	return res, nil
}

// elidingLanguages are the languages whose words wordsOf also splits after
// an elision apostrophe.
var elidingLanguages = map[string]bool{"fr": true, "it": true, "pt": true}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// wordsOf is the words of a saying's spellings, by Key, each between
// spaces: " das kind mit dem bade ausschütten ". Punctuation splits words.
// In a language that elides (French, Italian, Portuguese) a word with an
// apostrophe is also written as its part after each apostrophe that has
// two letters or more, so "l'enclume", "d'occhio" and "d'água" are found
// by enclume, occhio and água, and "jusqu'aujourd'hui" by aujourd'hui.
// English is left alone ("y'all" is no "all").
func wordsOf(s Saying, language string) string {
	elides := elidingLanguages[language]
	var b strings.Builder
	b.WriteString(" ")
	for _, t := range append([]string{s.Text}, s.Variants...) {
		for _, w := range strings.FieldsFunc(Key(t), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.Is(unicode.Mn, r) && r != '\'' && r != '-'
		}) {
			b.WriteString(w + " ")
			for i := 0; elides && i < len(w); i++ {
				if w[i] == '\'' && utf8.RuneCountInString(w[i+1:]) >= 2 {
					b.WriteString(w[i+1:] + " ")
				}
			}
		}
	}
	return b.String()
}

// searchOf is everything a search matches, one field per line: by Key and
// by Fold, so a search typed without tone marks or accents finds it too.
func searchOf(s Saying) string {
	parts := append([]string{s.Text}, s.Variants...)
	parts = append(parts, s.Reading, s.Literal)
	parts = append(parts, s.Meanings...)
	all := strings.Join(parts, "\n")
	return Key(all) + "\n" + Fold(all)
}

// Uninstall soft-deletes the pack with manifest id packID and removes its
// sayings, in one transaction. An unknown or already uninstalled pack
// returns ErrNotFound.
func Uninstall(ctx context.Context, sqlDB *sql.DB, packID string) error {
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return fmt.Errorf("uninstall saying pack %s: %w", packID, err)
	}
	defer tx.Rollback()
	stamp := pack.Now()
	res, err := tx.ExecContext(ctx, `
		UPDATE saying_packs SET deleted_at = ?, updated_at = ? WHERE pack_id = ? AND deleted_at IS NULL`, stamp, stamp, packID)
	if err != nil {
		return fmt.Errorf("uninstall saying pack %s: %w", packID, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM sayings WHERE pack_id = ?`, packID); err != nil {
		return fmt.Errorf("uninstall saying pack %s: %w", packID, err)
	}
	return tx.Commit()
}

// List returns the installed packs by pack id.
func List(ctx context.Context, sqlDB *sql.DB) ([]PackInfo, error) {
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT pack_id, name, version, language, license, attribution, notice, updated_at
		FROM saying_packs WHERE deleted_at IS NULL ORDER BY pack_id`)
	if err != nil {
		return nil, fmt.Errorf("sayings: list: %w", err)
	}
	defer rows.Close()
	out := []PackInfo{}
	for rows.Next() {
		var p PackInfo
		if err := rows.Scan(&p.PackID, &p.Name, &p.Version, &p.Language, &p.License, &p.Attribution, &p.Notice, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("sayings: list: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Query is a page of a language's sayings: those of one kind ("" any),
// matching a search ("" all: Key(Q) found in a spelling, the reading, the
// literal meaning or a meaning), from Offset, at most Limit.
type Query struct {
	Language, Kind, Q string
	Offset, Limit     int
}

// Page is a page of sayings with the count of all that match, and how many
// of the language's sayings (of any kind, matching the search) each kind
// has.
type Page struct {
	Total int
	Kinds map[string]int
	Items []Item
}

// Search lists a language's sayings (README "The list"): the not rude
// first, then by pack id and the pack's order (the most notable first).
func Search(ctx context.Context, sqlDB *sql.DB, q Query) (Page, error) {
	language := lang.Primary(q.Language)
	where := `p.language = ? AND p.deleted_at IS NULL`
	args := []any{language}
	if key := Fold(strings.TrimSpace(q.Q)); key != "" {
		// Folded as typed, or the reading without its spaces (hua she finds huàshétiānzú).
		where += ` AND (instr(s.search, ?) > 0 OR instr(s.reading_key, ?) > 0)`
		args = append(args, key, strings.ReplaceAll(key, " ", ""))
	}
	out := Page{Kinds: map[string]int{}, Items: []Item{}}
	rows, err := sqlDB.QueryContext(ctx, `SELECT s.kind, count(*) FROM sayings s JOIN saying_packs p ON p.pack_id = s.pack_id
		WHERE `+where+` GROUP BY s.kind`, args...)
	if err != nil {
		return Page{}, fmt.Errorf("sayings: search: %w", err)
	}
	for rows.Next() {
		var k string
		var n int
		if err := rows.Scan(&k, &n); err != nil {
			rows.Close()
			return Page{}, fmt.Errorf("sayings: search: %w", err)
		}
		out.Kinds[k] = n
		if q.Kind == "" || q.Kind == k {
			out.Total += n
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return Page{}, fmt.Errorf("sayings: search: %w", err)
	}
	if q.Kind != "" {
		where += ` AND s.kind = ?`
		args = append(args, q.Kind)
	}
	limit := q.Limit
	if limit <= 0 || limit > MaxLimit {
		limit = DefaultLimit
	}
	args = append(args, limit, max(q.Offset, 0))
	items, err := scanItems(sqlDB.QueryContext(ctx, `SELECT `+itemColumns+` FROM sayings s JOIN saying_packs p ON p.pack_id = s.pack_id
		WHERE `+where+` ORDER BY s.rude, s.pack_id, s.ord LIMIT ? OFFSET ?`, args...))
	if err != nil {
		return Page{}, err
	}
	out.Items = items
	return out, nil
}

// Containing is up to limit of a language's sayings that use word (README
// "An entry's sayings"): a word of a Chinese or Japanese saying is any run
// of its characters, so 蛇 finds 画蛇添足 (a Japanese word only with a
// kanji); a Korean word starts a word (말 finds 말이 씨가 된다); elsewhere it
// is a whole word by Key, so Kind finds "das Kind mit dem Bade ausschütten"
// but not "Kindergarten" (in French, Italian and Portuguese also the word
// after an elided l', d': enclume finds "entre le marteau et l'enclume"). The not rude first, then in pack order.
func Containing(ctx context.Context, sqlDB *sql.DB, language, word string, limit int) ([]Item, error) {
	language = lang.Primary(language)
	key := Key(strings.TrimSpace(word))
	if key == "" {
		return []Item{}, nil
	}
	cond, arg := `instr(s.words, ?) > 0`, " "+key+" "
	switch language {
	case "zh":
		cond, arg = `instr(s.text || ' ' || s.variants, ?) > 0`, key
	case "ja":
		// A kana-only headword (の, する) is in too many sayings to say anything: only a word with a kanji is looked for.
		if !strings.ContainsFunc(key, func(r rune) bool { return unicode.Is(unicode.Han, r) }) {
			return []Item{}, nil
		}
		cond, arg = `instr(s.text || ' ' || s.variants, ?) > 0`, key
	case "ko":
		// Korean writes particles and endings onto the word (말이, 말을): the headword starts a word.
		arg = " " + key
	}
	return scanItems(sqlDB.QueryContext(ctx, `SELECT `+itemColumns+` FROM sayings s JOIN saying_packs p ON p.pack_id = s.pack_id
		WHERE p.language = ? AND p.deleted_at IS NULL AND `+cond+` AND s.text != ?
		ORDER BY s.rude, s.pack_id, s.ord LIMIT ?`, language, arg, word, limit))
}

const itemColumns = `s.pack_id, s.ord, s.text, s.variants, s.reading, s.kind, s.literal, s.meanings, s.examples, s.origin, s.rude`

func scanItems(rows *sql.Rows, err error) ([]Item, error) {
	if err != nil {
		return nil, fmt.Errorf("sayings: %w", err)
	}
	defer rows.Close()
	out := []Item{}
	for rows.Next() {
		var (
			it                           Item
			variants, meanings, examples string
			rude                         int
		)
		if err := rows.Scan(&it.PackID, &it.Ord, &it.Text, &variants, &it.Reading, &it.Kind, &it.Literal, &meanings,
			&examples, &it.Origin, &rude); err != nil {
			return nil, fmt.Errorf("sayings: %w", err)
		}
		it.Rude = rude == 1
		if err := errors.Join(json.Unmarshal([]byte(variants), &it.Variants), json.Unmarshal([]byte(meanings), &it.Meanings),
			json.Unmarshal([]byte(examples), &it.Examples)); err != nil {
			return nil, fmt.Errorf("sayings: row %s/%d: %w", it.PackID, it.Ord, err)
		}
		// As parsed: a saying without variants or examples has none (nil).
		if len(it.Variants) == 0 {
			it.Variants = nil
		}
		if len(it.Examples) == 0 {
			it.Examples = nil
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

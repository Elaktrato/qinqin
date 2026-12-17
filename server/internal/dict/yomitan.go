package dict

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"qinqin/internal/dbx"
	"qinqin/internal/freq"
	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/pack"
	"qinqin/internal/yomitan"
)

// maxMediaBytes bounds the pictures one Yomitan dictionary stores.
var maxMediaBytes int64 = 256 << 20

// yomitanReadingType is the reading type a Yomitan headword's reading is
// stored as in language: kana (ja), pinyin (zh), none for the others.
func yomitanReadingType(language string) string {
	switch language {
	case "ja":
		return "kana"
	case "zh":
		return "pinyin"
	}
	return ""
}

// richTerm is the JSON of a term sense's rich column.
type richTerm struct {
	Glosses  [][]yomitan.Node  `json:"glosses,omitempty"`
	TagNotes map[string]string `json:"tagNotes,omitempty"`
}

// richKanji is the JSON of a kanji sense's rich column.
type richKanji struct {
	Info     []yomitan.Info    `json:"info,omitempty"`
	TagNotes map[string]string `json:"tagNotes,omitempty"`
}

// richJSON encodes v, "" when it holds nothing.
func richJSON(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	if string(b) == "{}" {
		return "", nil
	}
	return string(b), nil
}

// yomitanGlossLanguage is the gloss language of a Yomitan dictionary: its
// index.json targetLanguage, normalized (es, pt-br), else en.
func yomitanGlossLanguage(ix yomitan.Index) string {
	if code, ok := lang.ValidCode(ix.TargetLanguage); ok {
		return code
	}
	return pack.DefaultGlossLanguage
}

// importYomitan installs a dictionary of format yomitan
// (docs/contracts/yomitan/README.md): one transaction for the registry row
// (local, with the file's content hash), every term and kanji sense,
// the pictures and the frequency pack of its term_meta rows. An unchanged
// file writes nothing. The banks are streamed from the zip.
func importYomitan(ctx context.Context, sqlDB *sql.DB, p *pack.Pack) (Result, error) {
	m := p.Manifest
	src, err := yomitan.Open(p.Dir)
	if err != nil {
		return Result{}, err
	}
	defer src.Close()
	ix, err := src.ReadIndex()
	if err != nil {
		return Result{}, err
	}
	format := ix.FormatVersion()
	if format < 1 || format > 3 {
		return Result{}, fmt.Errorf("%w: %s: format %d is not a Yomitan format (1, 2 or 3)", pack.ErrInvalidPack, yomitan.IndexFile, format)
	}
	if !src.HasDictionaryBanks() {
		return Result{}, fmt.Errorf("%w: the Yomitan file has no term or kanji banks: a frequency or pitch dictionary is installed as a frequency pack", pack.ErrInvalidPack)
	}
	tags, err := src.ReadTags()
	if err != nil {
		return Result{}, err
	}
	kanjiFreqs, err := src.KanjiFrequencies()
	if err != nil {
		return Result{}, err
	}
	var result Result
	if result.FreqRows, result.Pitch, result.Meta, err = src.MetaCounts(); err != nil {
		return Result{}, err
	}
	manifest, err := json.Marshal(m)
	if err != nil {
		return Result{}, err
	}
	hash, err := src.Fingerprint(string(manifest))
	if err != nil {
		return Result{}, err
	}

	if err := registerLanguage(ctx, sqlDB, m); err != nil {
		return Result{}, err
	}
	tx, err := dbx.BeginWrite(ctx, sqlDB)
	if err != nil {
		return Result{}, fmt.Errorf("import dictionary %s: %w", m.ID, err)
	}
	defer tx.Rollback()
	dictID, changed, err := pack.UpsertRegistry(ctx, tx, pack.Registry{Table: "dictionaries", PackID: m.ID, Stamp: pack.Now(),
		Columns: pack.ManifestColumns(m, pack.Column{Name: "language", Value: m.Language},
			pack.Column{Name: "gloss_language", Value: yomitanGlossLanguage(ix)}, pack.Column{Name: "local", Value: 1}, pack.Column{Name: "content_hash", Value: hash})})
	if err != nil {
		return Result{}, fmt.Errorf("register dictionary %s: %w", m.ID, err)
	}
	if !changed {
		return Result{Unchanged: true}, nil
	}
	store := lexicon.Store{DB: sqlDB}
	if err := store.RetireSensesTx(ctx, tx.Tx, dictID); err != nil {
		return Result{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM dictionary_media WHERE dictionary_id = ?`, dictID); err != nil {
		return Result{}, fmt.Errorf("replace the pictures of %s: %w", m.ID, err)
	}

	// Pictures are stored the first time a kept img names them.
	stored := map[string]bool{}
	var mediaBytes int64
	var mediaErr error
	isImage := func(path string) bool {
		if ok, seen := stored[path]; seen {
			return ok
		}
		data, mime, ok, err := src.Image(path)
		if err == nil && ok && mediaBytes+int64(len(data)) > maxMediaBytes {
			ok = false
		}
		if err == nil && ok {
			_, err = tx.ExecContext(ctx, `INSERT INTO dictionary_media (dictionary_id, path, mime, data) VALUES (?, ?, ?, ?)`,
				dictID, path, mime, data)
			mediaBytes += int64(len(data))
			result.Media++
		}
		if err != nil && mediaErr == nil {
			mediaErr = err
		}
		stored[path] = ok && err == nil
		return stored[path]
	}

	total := src.BankCount()
	done := 0
	progress := func(string) {
		done++
		pack.Progress(ctx, done, total)
	}
	pack.Progress(ctx, 0, total)

	pk := lang.For(m.Language)
	readingType := yomitanReadingType(m.Language)
	heads := map[string]int64{} // expression|reading -> entry id
	nextOrd := map[int64]int{}
	entries := map[int64]bool{}
	addSense := func(id int64, sn lexicon.Sense) error {
		if err := store.AppendSenseTx(ctx, tx.Tx, id, dictID, nextOrd[id], sn); err != nil {
			return err
		}
		nextOrd[id]++
		entries[id] = true
		result.Senses++
		return nil
	}
	err = src.EachTerm(format, tags, isImage, progress, func(t yomitan.Term) error {
		if mediaErr != nil {
			return mediaErr
		}
		id, err := yomitanHeadword(ctx, tx.Tx, store, pk, readingType, m, t, heads)
		if err != nil {
			return err
		}
		rich, err := richJSON(richTerm{Glosses: t.Rich, TagNotes: nonEmpty(t.TagNotes)})
		if err != nil {
			return err
		}
		return addSense(id, lexicon.Sense{POS: t.POS, Tags: t.Tags, Glosses: t.Glosses, Rich: rich})
	})
	if err == nil {
		err = mediaErr
	}
	if err != nil {
		return Result{}, fmt.Errorf("import dictionary %s: %w", m.ID, err)
	}
	err = src.EachKanji(format, tags, kanjiFreqs, progress, func(k yomitan.Kanji) error {
		if len(k.Glosses) == 0 && len(k.Info) == 0 {
			return nil
		}
		id, ok, err := store.EntryIDTx(ctx, tx.Tx, m.Language, "character", k.Character)
		if err != nil {
			return err
		}
		if !ok { // a character no other pack has: local, keyed like the file's words
			e := bareCharacter(m.Language, k.Character)
			e.Key = lexicon.LocalCharacterKey(m.ID, k.Character)
			if id, err = store.PutTx(ctx, tx.Tx, e, 0); err != nil {
				return err
			}
		}
		notes := map[string]string{}
		for _, name := range k.Tags {
			if n := tags[name].Notes; n != "" {
				notes[name] = n
			}
		}
		rich, err := richJSON(richKanji{Info: k.Info, TagNotes: nonEmpty(notes)})
		if err != nil {
			return err
		}
		return addSense(id, lexicon.Sense{Tags: k.Tags, Glosses: k.Glosses, Rich: rich})
	})
	if err != nil {
		return Result{}, fmt.Errorf("import dictionary %s: %w", m.ID, err)
	}
	result.Entries = len(entries)
	if err := lexicon.IndexGlosses(ctx, tx.Tx); err != nil {
		return Result{}, fmt.Errorf("import dictionary %s: %w", m.ID, err)
	}

	fm := m
	fm.Type, fm.Format = pack.TypeFrequency, pack.FormatYomitanFreq
	if _, err := freq.ImportLocalYomitanTx(ctx, tx.Tx, fm, p.Dir); err != nil {
		return Result{}, err
	}
	if err := tx.Commit(); err != nil {
		return Result{}, fmt.Errorf("import dictionary %s: %w", m.ID, err)
	}
	return result, nil
}

func nonEmpty(m map[string]string) map[string]string {
	if len(m) == 0 {
		return nil
	}
	return m
}

// yomitanHeadword returns the entry a term row attaches to: a matching
// word entry, or a new one keyed lexicon.LocalKey
// (docs/contracts/yomitan/README.md, "Headwords").
func yomitanHeadword(ctx context.Context, tx *sql.Tx, store lexicon.Store, pk lang.Pack, readingType string, m pack.Manifest, t yomitan.Term, heads map[string]int64) (int64, error) {
	head := t.Expression + "|" + t.Reading
	if id, ok := heads[head]; ok {
		return id, nil
	}
	kanaOnly := t.Expression == t.Reading
	plain := ""
	if readingType != "" {
		plain = pk.NormalizeReading(readingType, t.Reading)
	}
	id, _, ok, err := store.MatchWordTx(ctx, tx, m.Language, t.Expression, plain, m.ID, kanaOnly)
	if err != nil {
		return 0, err
	}
	if !ok {
		e := &lexicon.Entry{Language: m.Language, Kind: "word", Key: lexicon.LocalKey(m.ID, t.Expression, t.Reading), Attrs: map[string]string{}}
		if !kanaOnly || readingType == "" {
			e.Forms = []lexicon.Form{{Text: t.Expression}}
		}
		if readingType != "" {
			e.Readings = lexiconReadings(pk, []model.Reading{{Type: readingType, Value: t.Reading}}, false)
		}
		if id, err = store.PutTx(ctx, tx, e, 0); err != nil {
			return 0, err
		}
	}
	heads[head] = id
	return id, nil
}

// YomitanCheck is what an import of a Yomitan dictionary would install, as
// CheckYomitan reads it back (#366 part 2, the dry run): the term rows that
// give a sense and the kanji rows that carry a meaning or information.
type YomitanCheck struct {
	Terms int
	Kanji int
}

// CheckYomitan reads the Yomitan dictionary in dir (a staged pack: its
// manifest beside the zip) as importYomitan does — the format, the banks,
// the tags and every term and kanji row parsed — and writes nothing: no
// database row, no picture, no file.
func CheckYomitan(dir string) (YomitanCheck, error) {
	src, err := yomitan.Open(dir)
	if err != nil {
		return YomitanCheck{}, err
	}
	defer src.Close()
	ix, err := src.ReadIndex()
	if err != nil {
		return YomitanCheck{}, err
	}
	format := ix.FormatVersion()
	if format < 1 || format > 3 {
		return YomitanCheck{}, fmt.Errorf("%w: %s: format %d is not a Yomitan format (1, 2 or 3)", pack.ErrInvalidPack, yomitan.IndexFile, format)
	}
	if !src.HasDictionaryBanks() {
		return YomitanCheck{}, fmt.Errorf("%w: the Yomitan file has no term or kanji banks: a frequency or pitch dictionary is installed as a frequency pack", pack.ErrInvalidPack)
	}
	tags, err := src.ReadTags()
	if err != nil {
		return YomitanCheck{}, err
	}
	kanjiFreqs, err := src.KanjiFrequencies()
	if err != nil {
		return YomitanCheck{}, err
	}
	if _, _, _, err := src.MetaCounts(); err != nil {
		return YomitanCheck{}, err
	}
	// A picture counts as the import would keep it; nothing is stored.
	seen := map[string]bool{}
	isImage := func(path string) bool {
		if ok, done := seen[path]; done {
			return ok
		}
		_, _, ok, err := src.Image(path)
		seen[path] = ok && err == nil
		return seen[path]
	}
	var out YomitanCheck
	if err := src.EachTerm(format, tags, isImage, nil, func(yomitan.Term) error { out.Terms++; return nil }); err != nil {
		return YomitanCheck{}, err
	}
	err = src.EachKanji(format, tags, kanjiFreqs, nil, func(k yomitan.Kanji) error {
		if len(k.Glosses) > 0 || len(k.Info) > 0 {
			out.Kanji++
		}
		return nil
	})
	if err != nil {
		return YomitanCheck{}, err
	}
	return out, nil
}

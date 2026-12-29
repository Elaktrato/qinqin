package dict

import (
	"context"
	"database/sql"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/pack"
)

// importJMdictLexicon streams the pack's jmdict.xml into the lexicon: one
// entry per ent_seq (see jmdictLexiconEntry), keeping the glosses in the
// manifest's gloss language.
//
// The English pack owns the entry: its forms, readings, priority and uk
// replace the stored ones. A pack in another language (the same JMdict
// file, its German or Spanish glosses) adds its senses to the same
// entries (keyed by ent_seq); where another dictionary has senses on an
// entry it merges into what is there (putBesideOthers), so installing it
// beside the English pack, in either order, leaves the entries as the
// English pack alone makes them, and alone it owns the entry. An entry with no gloss in
// a non-English language is skipped and counted (Result.Skipped).
func importJMdictLexicon(ctx context.Context, tx *sql.Tx, store lexicon.Store, dictID int64, m pack.Manifest, dir string) (Result, error) {
	code, err := jmdictGlossCode(m.Gloss())
	if err != nil {
		return Result{}, fmt.Errorf("%w: %v", pack.ErrInvalidPack, err)
	}
	f, err := openMaybeGz(filepath.Join(dir, jmdictFile))
	if err != nil {
		return Result{}, fmt.Errorf("%w: read %s of %s: %v", pack.ErrInvalidPack, jmdictFile, dir, err)
	}
	defer f.Close()
	english := code == "eng"
	var result Result
	err = streamJMdict(f, func(x jmdictEntry) error {
		e, err := jmdictLexiconEntry(x, m.Language, code)
		if errors.Is(err, errNoGlosses) && !english {
			result.Skipped++
			return nil
		}
		if err != nil {
			return err
		}
		put := store.PutTx
		if !english {
			put = func(ctx context.Context, tx *sql.Tx, e *lexicon.Entry, dictID int64) (int64, error) {
				return putBesideOthers(ctx, tx, store, e, dictID)
			}
		}
		if _, err := put(ctx, tx, e, dictID); err != nil {
			return err
		}
		result.Entries++
		result.Senses += len(e.Senses)
		return nil
	})
	if err == nil && !english && result.Entries == 0 {
		// JMdict_e (the English-only file) under a Spanish manifest: an
		// empty dictionary would install and show nothing.
		return result, fmt.Errorf("%w: jmdict: no %s glosses: use the full multilingual JMdict.gz", pack.ErrInvalidPack, m.Gloss())
	}
	return result, err
}

// putBesideOthers writes the entry of a non-English JMdict pack: merged
// into the stored entry (putMerged) when another live dictionary — the
// English JMdict — has senses on it, so that dictionary's forms, readings,
// priority and uk stay; otherwise as the entry's owner (PutTx), so a
// re-import from a newer release replaces stale priority and uk and drops
// the forms and readings the release removed.
func putBesideOthers(ctx context.Context, tx *sql.Tx, store lexicon.Store, e *lexicon.Entry, dictID int64) (int64, error) {
	shared, err := otherDictionarySenses(ctx, tx, e.Language, e.Kind, e.Key, dictID)
	if err != nil {
		return 0, fmt.Errorf("senses of %s/%s/%s: %w", e.Language, e.Kind, e.Key, err)
	}
	if shared {
		return putMerged(ctx, tx, store, e, dictID, nil)
	}
	return store.PutTx(ctx, tx, e, dictID)
}

// otherDictionarySenses reports whether a live dictionary other than
// dictID has a live sense on the live entry language/kind/key.
func otherDictionarySenses(ctx context.Context, tx *sql.Tx, language, kind, key string, dictID int64) (bool, error) {
	var found bool
	err := tx.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM entries e
			JOIN senses s ON s.entry_id = e.id AND s.deleted_at IS NULL
			JOIN dictionaries d ON d.id = s.dictionary_id AND d.deleted_at IS NULL
			WHERE e.language = ? AND e.kind = ? AND e.ext_key = ? AND e.deleted_at IS NULL
			  AND s.dictionary_id <> ?)`,
		language, kind, key, dictID).Scan(&found)
	return found, err
}

// errNoGlosses reports a JMdict entry with no gloss in the language kept.
var errNoGlosses = errors.New("no glosses in the gloss language")

// streamJMdict decodes the JMdict document in r one <entry> at a time
// and calls fn for each, so the 200k-entry file never sits in memory.
// Entity references pass through as text exactly as in ParseJMdict.
func streamJMdict(r io.Reader, fn func(jmdictEntry) error) error {
	d := xml.NewDecoder(r)
	d.Strict = false
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("jmdict: parse: %w", err)
		}
		start, ok := tok.(xml.StartElement)
		if !ok || start.Name.Local != "entry" {
			continue
		}
		var x jmdictEntry
		if err := d.DecodeElement(&x, &start); err != nil {
			return fmt.Errorf("jmdict: parse: %w", err)
		}
		if err := fn(x); err != nil {
			return err
		}
	}
}

// jmdictLexiconEntry builds the lexicon entry of one JMdict <entry>: key
// "j:<ent_seq>", kind word, every keb a form and every reb a kana
// reading (with the language pack's derived romaji after them), one
// sense per <sense> with glosses in the JMdict language code glossCode
// ("eng", "spa", ...), its misc tags, its <stagr> readings as reading
// tags and its <dial> dialects as dialect tags; a sense with no gloss in that language is left out. Blank forms
// and readings are dropped; an entry with no reading, or no gloss in that
// language (errNoGlosses), is an error naming its sequence number.
//
// Everything but the senses (forms, readings, priority, uk) is read from
// the whole entry, whatever the gloss language, so every language's pack
// builds the same entry.
//
// A word with no kanji form has an empty Forms list: consumers fall back
// to the first reading as the headword.
//
// A sense without its own <pos> inherits the previous sense's (the JMdict
// DTD: "the part-of-speech of an earlier sense will apply to later
// senses unless there is a new part-of-speech indicated"); in a
// non-English pack only a kept sense's <pos> carries on, and a kept sense
// with none stated before it gets the union of the entry's parts of speech
// (misc tags stay per sense, but the first kept sense takes the entry's
// first sense's uk). Pri is the best score among forms and readings; a uk word's kanji forms follow
// the rK-exempt rule of ParseJMdict (see kanjiFormScore).
func jmdictLexiconEntry(x jmdictEntry, language, glossCode string) (*lexicon.Entry, error) {
	pk := lang.For(language)
	e := &lexicon.Entry{
		Language: language,
		Kind:     "word",
		Key:      "j:" + strconv.Itoa(x.EntSeq),
		Attrs:    map[string]string{},
	}

	var senseUK bool
	var pos []string
	english := glossCode == "eng"
	// The entry's every part of speech, first seen first: what a
	// non-English sense gets when no kept sense before it states one.
	var allPos []string
	for _, s := range x.Senses {
		for _, p := range entityNames(s.Pos) {
			if !slices.Contains(allPos, p) {
				allPos = append(allPos, p)
			}
		}
	}
	for _, s := range x.Senses {
		var glosses []string
		for _, g := range s.Glosses {
			if g.glossIn(glossCode) {
				glosses = append(glosses, strings.TrimSpace(g.Text))
			}
		}
		// A sense with no <pos> has the one of the sense before it. Real
		// JMdict puts the other languages' glosses in senses of their own,
		// after the English ones and without <pos>: in a non-English pack a
		// sense inherits only from a sense kept before it, and with none
		// stated yet it gets every part of speech of the entry, so
		// deinflection still works for an install without the English pack.
		if len(s.Pos) > 0 && (english || len(glosses) > 0) {
			pos = entityNames(s.Pos)
		}
		sensePos := pos
		if !english && pos == nil {
			sensePos = allPos
		}
		// Misc tags, then the sense's reading restrictions (<stagr>) as
		// reading tags (docs/contracts/senses), then its antonyms (<ant>)
		// as antonym tags (#276, the word map), then its dialects (<dial>)
		// as dialect tags (#1041: "dial:ksb", the Kansai label).
		tags := entityNames(s.Misc)
		for _, r := range trimmed(s.Stagr) {
			tags = append(tags, lexicon.TagReading+r)
		}
		for _, a := range trimmed(s.Ant) {
			tags = append(tags, lexicon.TagAntonym+a)
		}
		for _, d := range trimmed(entityNames(s.Dial)) {
			tags = append(tags, lexicon.TagDialect+d)
		}
		for _, t := range tags {
			senseUK = senseUK || t == "uk"
		}
		if len(glosses) == 0 {
			continue
		}
		e.Senses = append(e.Senses, lexicon.Sense{
			POS:     append([]string{}, sensePos...),
			Tags:    tags,
			Glosses: glosses,
			Xrefs:   trimmed(s.Xref),
		})
	}
	if len(e.Senses) == 0 {
		return nil, fmt.Errorf("jmdict: entry %d carries no %s glosses: %w", x.EntSeq, glossCode, errNoGlosses)
	}
	// Usually kana is read from the first sense (lexicon.Entry.DisplayForm,
	// the lookup's "usually kana" tag). Real JMdict states it on the
	// English first sense, and the other languages' senses carry no misc:
	// in a non-English pack the first kept sense takes the entry's first
	// sense's uk, so the word shows in kana whichever pack is installed.
	if !english && len(x.Senses) > 0 && slices.Contains(entityNames(x.Senses[0].Misc), "uk") &&
		!slices.Contains(e.Senses[0].Tags, "uk") {
		e.Senses[0].Tags = append(e.Senses[0].Tags, "uk")
	}
	e.UK = senseUK

	kanaScore := 0
	var kana []model.Reading
	var readingMeta []lexicon.Reading
	for _, re := range x.REles {
		reb := strings.TrimSpace(re.Reb)
		if reb == "" {
			continue
		}
		pri := formScore(re.Pri, re.Inf)
		kanaScore = max(kanaScore, pri)
		kana = append(kana, model.Reading{Type: "kana", Value: reb})
		readingMeta = append(readingMeta, lexicon.Reading{
			Type: "kana", Value: reb, Plain: pk.NormalizeReading("kana", reb),
			Flags: entityNames(re.Inf), Pri: pri,
		})
	}
	if len(kana) == 0 {
		return nil, fmt.Errorf("jmdict: entry %d carries no reading", x.EntSeq)
	}
	e.Readings = readingMeta
	seen := map[string]bool{}
	for _, r := range pk.DeriveReadings(kana)[len(kana):] {
		if r.Type != "romaji" || seen[r.Value] {
			continue
		}
		seen[r.Value] = true
		e.Readings = append(e.Readings, lexicon.Reading{
			Type: "romaji", Value: r.Value, Plain: pk.NormalizeReading("romaji", r.Value),
		})
	}

	e.Pri = kanaScore
	for _, k := range x.KEles {
		keb := strings.TrimSpace(k.KEb)
		if keb == "" {
			continue
		}
		pri := kanjiFormScore(k, e.UK, kanaScore)
		e.Pri = max(e.Pri, pri)
		e.Forms = append(e.Forms, lexicon.Form{Text: keb, Flags: entityNames(k.Inf), Pri: pri})
	}
	return e, nil
}

// entityNames returns the names of the entity references in l ("&uk;"
// -> "uk"), never nil.
func entityNames(l []string) []string {
	out := make([]string, 0, len(l))
	for _, s := range l {
		out = append(out, entityName(s))
	}
	return out
}

// trimmed returns the non-blank values of l, trimmed, never nil.
func trimmed(l []string) []string {
	out := make([]string, 0, len(l))
	for _, s := range l {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

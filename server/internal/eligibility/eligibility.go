// Package eligibility answers, per dictionary entry, which companion cards
// (docs/contracts/cards/) a study session can make of it: a word salad
// (sentence), a writing card, a tone card, a reverse card, a cloze card and a
// listening card (#135) and a dictation card (#229).
// They are the rules a card applies when it is shown, decided before the
// session is planned, so a count never promises a card the session then
// drops (#288; docs/contracts/cards/eligibility.json).
package eligibility

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/grammar"
	"qinqin/internal/lang"
	"qinqin/internal/lexicon"
	"qinqin/internal/model"
	"qinqin/internal/overlay"
	"qinqin/internal/segment"
	"qinqin/internal/sentences"
	"qinqin/internal/strokes"
)

// The kinds this package answers, in the card kind order
// (vocab, sentence, writing, tone, reverse, cloze, read, listening, dictation, speaking).
const (
	Sentence  = "sentence"
	Writing   = "writing"
	Tone      = "tone"
	Reverse   = "reverse"
	Cloze     = "cloze"
	Listening = "listening"
	Dictation = "dictation"
	Speaking  = "speaking"
)

// ClozeCandidates is how many of an entry's non-blank sentences a cloze card
// ever considers (docs/contracts/cards/cloze.json).
const ClozeCandidates = 8

// Entry is what the rules read of an entry, as the viewer sees it: the
// written form and readings after the viewer's own patch, the dictionary
// forms, the number of glosses, the sentences the viewer may see (the
// viewer's own, then pack sentences) in server order, and which characters of
// the written form have stroke data.
type Entry struct {
	ID                      int64
	Language, Kind, Written string
	Forms                   []string
	Readings                []model.Reading
	Glosses                 int
	Sentences               []string
	Strokes                 map[string]bool
}

// SegmentFunc segments a text in a language (the server's segmenter, the
// one POST /api/segment uses). Nil: the language cannot be segmented.
type SegmentFunc func(ctx context.Context, language, text string) ([]segment.Match, error)

// Kinds returns the companion kinds e can make, in kind order. seg nil means
// the language cannot be segmented: no cloze, since the card segments its
// sentence when shown.
func Kinds(ctx context.Context, e Entry, seg SegmentFunc) ([]string, error) {
	kinds := []string{}
	var usable []string
	for _, s := range e.Sentences {
		if strings.TrimFunc(s, jsSpace) != "" {
			usable = append(usable, s)
		}
	}
	if len(usable) > 0 {
		kinds = append(kinds, Sentence)
	}
	// A character without glosses gets no writing card: a reading-only
	// prompt matches many homophones.
	if !(e.Kind == "character" && e.Glosses == 0) && writable(e.Written, e.Strokes) {
		kinds = append(kinds, Writing)
	}
	if lang.ProfileOf(e.Language).Tones && hasCleanPinyin(e.Readings) {
		kinds = append(kinds, Tone)
	}
	if e.Kind == "word" && e.Glosses > 0 {
		kinds = append(kinds, Reverse)
	}
	if seg != nil {
		word := sentences.Word{ID: e.ID, Language: e.Language, Written: e.Written, Forms: e.Forms}
		for i, text := range usable {
			if i == ClozeCandidates {
				break
			}
			matches, err := seg(ctx, e.Language, text)
			if err != nil {
				return nil, fmt.Errorf("eligibility of entry %d: %w", e.ID, err)
			}
			if sentences.ContainsWord(text, word, matches) {
				kinds = append(kinds, Cloze)
				break
			}
		}
	}
	// Listening (#135) is graded on the meaning: a word with a gloss, as
	// for reverse. Whether the device can sound it is the client's call.
	if e.Kind == "word" && e.Glosses > 0 {
		kinds = append(kinds, Listening)
		// Dictation (#229) shows the meaning on its front to tell
		// homophones apart, so it needs a gloss too; the sound is the
		// client's call, as for listening.
		kinds = append(kinds, Dictation)
		// Speaking (#136) shows the meaning once the word is said; the
		// model sound and the microphone are the client's call.
		kinds = append(kinds, Speaking)
	}
	return kinds, nil
}

// writable reports whether a Han character of written has stroke data.
func writable(written string, strokes map[string]bool) bool {
	for _, r := range written {
		if unicode.Is(unicode.Han, r) && strokes[string(r)] {
			return true
		}
	}
	return false
}

// hanChars are the distinct Han characters of written.
func hanChars(written string, into map[string]bool) {
	for _, r := range written {
		if unicode.Is(unicode.Han, r) {
			into[string(r)] = true
		}
	}
}

// jsSpace is white space as the web client trims and splits it (JavaScript's
// \s: the Unicode space separators, the ASCII controls \t to \r and U+FEFF;
// not U+0085, which Go's unicode.IsSpace would add).
func jsSpace(r rune) bool {
	return unicode.In(r, unicode.Z) || r >= '\t' && r <= '\r' || r == '\uFEFF'
}

// separators split pinyin into syllables: white space and apostrophes.
var separators = regexp.MustCompile("[\\p{Z}\\t\\n\\v\\f\\r\\x{FEFF}'’ʼ`]+")

// toneMarks are the combining tone marks (NFD) of tones 1 to 4.
var toneMarks = map[rune]bool{'̄': true, '́': true, '̌': true, '̀': true}

// hasCleanPinyin reports whether one pinyin reading parses as clean toned
// pinyin: syllables made of letters only once the tone marks are taken off
// (tone numbers and punctuation are not clean); a lone neutral "r" is erhua
// and joins the syllable before it (web: exercises/tones.ts cleanReadings).
func hasCleanPinyin(readings []model.Reading) bool {
	for _, r := range readings {
		if r.Type == "pinyin" && cleanPinyin(r.Value) {
			return true
		}
	}
	return false
}

func cleanPinyin(value string) bool {
	var syllables []string
	for _, token := range separators.Split(strings.ToLower(value), -1) {
		var plain strings.Builder
		marked := false
		for _, r := range norm.NFD.String(token) {
			if toneMarks[r] {
				marked = true
				continue
			}
			plain.WriteRune(r)
		}
		p := strings.ReplaceAll(norm.NFC.String(plain.String()), "v", "ü")
		if p == "" {
			continue
		}
		if len(syllables) > 0 && p == "r" && !marked {
			syllables[len(syllables)-1] += "r"
			continue
		}
		syllables = append(syllables, p)
	}
	if len(syllables) == 0 {
		return false
	}
	for _, s := range syllables {
		for _, r := range s {
			if !unicode.IsLetter(r) {
				return false
			}
		}
	}
	return true
}

// grammarKeyWord reports whether entry id is named by a key word among
// words (the key words of the viewer's learned grammar points): its written
// form or one of its forms is such a word, and the word names this entry
// (grammar.KeyWordEntry), not another word spelt the same.
func grammarKeyWord(ctx context.Context, sqlDB *sql.DB, language string, id int64, words map[string]bool, written string, forms []string) (bool, error) {
	if len(words) == 0 {
		return false, nil
	}
	for _, f := range append([]string{written}, forms...) {
		if !words[f] {
			continue
		}
		named, ok, err := grammar.KeyWordEntry(ctx, sqlDB, language, f)
		if err != nil {
			return false, fmt.Errorf("eligibility: %w", err)
		}
		if ok && named == id {
			return true, nil
		}
	}
	return false, nil
}

// Segmenter returns the SegmentFunc of a language, nil when it cannot be
// segmented.
type Segmenter func(language string) SegmentFunc

// ForEntries answers the kinds of every entry in ids for viewerID: the
// viewer's patch of the written form and readings applies, the viewer's own
// sentences count, nobody else's. An id that names no live entry answers an
// empty list. A key word of a grammar point the viewer has learned
// (grammar.LearnedWords: its headword or one of its forms) makes no word
// salad and no cloze card: the point's review drills it.
func ForEntries(ctx context.Context, sqlDB *sql.DB, segmenter Segmenter, viewerID int64, ids []int64) (map[int64][]string, error) {
	out := make(map[int64][]string, len(ids))
	for _, id := range ids {
		out[id] = []string{}
	}
	es, err := lexicon.Store{DB: sqlDB}.GetMany(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("eligibility: %w", err)
	}
	found := make([]int64, 0, len(es))
	for _, e := range es {
		found = append(found, e.ID)
	}
	texts, err := sentences.TextsForEntries(ctx, sqlDB, found, viewerID)
	if err != nil {
		return nil, fmt.Errorf("eligibility: %w", err)
	}
	learned := map[string]map[string]bool{}
	if viewerID > 0 && len(es) > 0 {
		if learned, err = grammar.LearnedWords(ctx, sqlDB, viewerID); err != nil {
			return nil, fmt.Errorf("eligibility: %w", err)
		}
	}
	bases := make([]model.EntryBase, len(es))
	chars := map[string]bool{}
	for i, e := range es {
		base := model.EntryBase{ID: e.ID, Language: e.Language, Kind: e.Kind, Written: e.Headword()}
		for _, r := range e.Readings {
			base.Readings = append(base.Readings, model.Reading{Type: r.Type, Value: r.Value, Plain: r.Plain, Ord: r.Ord})
		}
		if err := overlay.Apply(ctx, sqlDB, viewerID, &base); err != nil {
			return nil, fmt.Errorf("eligibility: %w", err)
		}
		bases[i] = base
		hanChars(base.Written, chars)
	}
	list := make([]string, 0, len(chars))
	for c := range chars {
		list = append(list, c)
	}
	slices.Sort(list)
	have, err := strokes.Has(ctx, sqlDB, list)
	if err != nil {
		return nil, fmt.Errorf("eligibility: %w", err)
	}
	for i, e := range es {
		base := bases[i]
		entry := Entry{ID: e.ID, Language: e.Language, Kind: e.Kind, Written: base.Written, Readings: base.Readings, Sentences: texts[e.ID], Strokes: have}
		for _, f := range e.Forms {
			entry.Forms = append(entry.Forms, f.Text)
		}
		for _, s := range e.Senses {
			entry.Glosses += len(s.Glosses)
		}
		kinds, err := Kinds(ctx, entry, segmenter(e.Language))
		if err != nil {
			return nil, err
		}
		keyWord, err := grammarKeyWord(ctx, sqlDB, e.Language, e.ID, learned[e.Language], e.Headword(), entry.Forms)
		if err != nil {
			return nil, err
		}
		if keyWord {
			kinds = slices.DeleteFunc(kinds, func(k string) bool { return k == Sentence || k == Cloze })
		}
		out[e.ID] = kinds
	}
	return out, nil
}

package main

// Entries that are a form of another word (#743, the ≈ B1 findings of the pt-levels review): English Wiktionary keeps
// pages for many inflected forms that also have a sense of their own (vamos "let's", pais "parents", estou "hello" on
// the phone, velha "old woman", é the letter), and pt-words keeps them as words. A listed form's count must go to its
// real word (ir, pai, estar, velho, ser), not make a word of its own that the Top decks and the ≈ B1 fill would take.
// Such an entry stays in the dictionary; it only takes no count (word.noCount), and the form counts for the other
// words it is a form of. The rules (markFormEntries), each about the entry's headword h:
//
//   - with --glosses, every English sense of the entry is a form or a variant: an inflection ("third-person plural
//     preterite indicative of ir", "plural of rei"), a misspelling, an eye-dialect, pronunciation, nonstandard,
//     text-messaging, obsolete, archaic or dated form or spelling (far, "obsolete form of fazer"), or a letter's name
//     (é, ele); "alternative form of" alone is not enough (cobarde, the pt-PT word, is one of covarde);
//   - with --glosses, a sense says the entry is the plural or the feminine of a taught word Y (pais "plural of pai",
//     velha "female equivalent of velho", muita "feminine singular of muito"): h counts for Y;
//   - a verb with no table of its own whose headword is a form of another verb (vamos, dá, tem);
//   - an interjection, pronoun, determiner or article with no form of its own whose headword is a form of another
//     word (é and estou of ser and estar, boa of bom, os of o, todos of todo);
//   - a noun whose headword is a form of an adjective, determiner, pronoun or article (clara of claro, nova of novo).
//
// A preposition, a conjunction, an adverb and a noun whose headword is a verb's form or a noun's plural keep their
// count (para, caso, casa, férias): the counts cannot tell those apart, and the teachers' lines can.

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxGlossesFile bounds the glosses pack's glosses.json.
const maxGlossesFile = 1 << 30

// Reasons an entry takes no count, for the report.
const (
	reasonGloss     = "every sense a form or a variant"
	reasonPluralOf  = "the plural or feminine of a word"
	reasonVerbForm  = "a verb form with no table"
	reasonFormWord  = "an interjection, pronoun or determiner that is a form"
	reasonAdjective = "a noun that is an adjective's form"
)

var (
	// labelsRe is the labels in brackets in front of a gloss: "(Brazil, informal) ".
	labelsRe = regexp.MustCompile(`^(\([^)]*\)\s*)+`)
	// formSenseRe is a sense that is only a form or a variant of another word.
	formSenseRe = regexp.MustCompile(`(?i)^(` +
		`(first|second|third)(/(first|second|third))*-person\b.*\b(indicative|subjunctive|imperative|infinitive|conditional|preterite|pluperfect|imperfect|future)\b` +
		`|((masculine|feminine) )?(singular|plural) of\b|(masculine|feminine) of\b|(short |long )?(past|present) participle of\b|gerund of\b|inflection of\b` +
		`|((obsolete|archaic|dated|nonstandard|eye dialect|pronunciation|apocopic|superseded)\s+)+(form|spelling)\s+of\b` +
		`|(deliberate )?misspelling of\b|misconstruction of\b` +
		`|the name of the latin(-| )script letter\b)`)
	// textSpellingRe is "alternative spelling of" under a text-messaging or Internet label (e, "alternative
	// spelling of é").
	textSpellingRe = regexp.MustCompile(`(?i)^\((?:[^)]*\b)?(text messaging|internet slang)\b[^)]*\)\s*.*\balternative spelling of\b`)
	// pluralOfRe names the word a form entry is the plural or the feminine of.
	pluralOfRe = regexp.MustCompile(`(?i)^((masculine|feminine) )?(plural|singular|feminine|masculine|female equivalent) of ([\p{L}-]+)`)
	// rudeRe is a label in front of a sense that marks a rude word.
	rudeRe = regexp.MustCompile(`(?i)\b(vulgar|offensive|derogatory|slur|obscene|pejorative)\b`)
)

// glossLine is an entry of a glosses pack's glosses.json: its key and its senses, each a list of glosses.
type glossLine struct {
	Key    string     `json:"key"`
	Senses [][]string `json:"senses"`
}

// addGlosses reads the English meanings of pt-words' entries (enwiktionary-pt-en's glosses.json, as portuguesepacks
// build writes it): they say which entries are a form of another word, and which are rude.
func (ix *index) addGlosses(dir string) error {
	path := filepath.Join(dir, "glosses.json")
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	var g struct{ Entries []glossLine }
	if err := json.NewDecoder(io.LimitReader(f, maxGlossesFile)).Decode(&g); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if ix.senses == nil {
		ix.senses = map[int][]string{}
	}
	for _, e := range g.Entries {
		i, ok := ix.byKey[e.Key]
		if !ok {
			continue
		}
		for _, s := range e.Senses {
			if len(s) > 0 && utf8.ValidString(s[0]) {
				ix.senses[i] = append(ix.senses[i], strings.TrimSpace(s[0]))
			}
		}
	}
	return nil
}

// formSense reports whether a sense only says that the entry is a form or a variant of another word.
func formSense(s string) bool {
	return textSpellingRe.MatchString(s) || formSenseRe.MatchString(strings.TrimSpace(labelsRe.ReplaceAllString(s, "")))
}

// othersOf is the taught lower-case words of other entries that the headword of the word at i is a form of (not
// their headword).
func (ix *index) othersOf(i int) []int {
	h := formKey(ix.words[i].written)
	var out []int
	for _, j := range ix.forms[h] {
		if w := ix.words[j]; j != i && !ix.isHead(j, h) && w.taught() && w.isLower() {
			out = append(out, j)
		}
	}
	return out
}

// pluralTarget is the taught lower-case word a sense names as the entry's singular or masculine ("plural of pai").
func (ix *index) pluralTarget(i int) (int, bool) {
	for _, s := range ix.senses[i] {
		m := pluralOfRe.FindStringSubmatch(strings.TrimSpace(labelsRe.ReplaceAllString(s, "")))
		if m == nil {
			continue
		}
		for _, j := range ix.byWritten[formKey(m[4])] {
			if w := ix.words[j]; j != i && w.written == m[4] && w.taught() && w.isLower() {
				return j, true
			}
		}
	}
	return 0, false
}

var (
	formWordPOS = []string{"interjection", "pronoun", "determiner", "article"}
	adjPOS      = []string{"adjective", "determiner", "pronoun", "article", "numeral"}
)

// markFormEntries sets noCount on the entries that are a form of another word (the rules at the top of the file).
// It runs after the forms are read (addWords, addForms) and the glosses (addGlosses), before rank.
func (ix *index) markFormEntries() {
	reasons := make([]string, len(ix.words))
	for i, w := range ix.words {
		if !w.isLower() {
			continue
		}
		others := ix.othersOf(i)
		hasPOS := func(pos []string) bool {
			return slices.ContainsFunc(others, func(j int) bool { return slices.Contains(pos, ix.words[j].pos) })
		}
		ss := ix.senses[i]
		switch {
		case len(ss) > 0 && !slices.ContainsFunc(ss, func(s string) bool { return !formSense(s) }):
			reasons[i] = reasonGloss
		case w.pos == "verb" && ix.formless(i) && hasPOS([]string{"verb"}):
			reasons[i] = reasonVerbForm
		case slices.Contains(formWordPOS, w.pos) && ix.formless(i) && len(others) > 0:
			reasons[i] = reasonFormWord
		case w.pos == "noun" && hasPOS(adjPOS):
			reasons[i] = reasonAdjective
		}
		if reasons[i] != "" {
			continue
		}
		if j, ok := ix.pluralTarget(i); ok {
			reasons[i] = reasonPluralOf
			ix.add(w.written, j)
		}
	}
	for i, r := range reasons {
		ix.words[i].noCount = r
	}
}

// formEntryCounts is how many entries take no count, by reason, for the report.
func (ix *index) formEntryCounts() string {
	n := map[string]int{}
	total := 0
	for _, w := range ix.words {
		if w.noCount != "" {
			n[w.noCount]++
			total++
		}
	}
	parts := []string{}
	for _, r := range slices.Sorted(maps.Keys(n)) {
		parts = append(parts, fmt.Sprintf("%s %d", r, n[r]))
	}
	return fmt.Sprintf("%d (%s)", total, strings.Join(parts, ", "))
}

// noteFormEntries records, for the report, the entries a listed form is the headword of that take no count.
func (ix *index) noteFormEntries(form string, n int64, st *freqStats) {
	if len(st.formEntries) >= 80 {
		return
	}
	for _, i := range ix.forms[form] {
		if w := ix.words[i]; w.noCount != "" && ix.isHead(i, form) {
			st.formEntries = append(st.formEntries, fmt.Sprintf("%s %d", w.key, n))
		}
	}
}

// nameForms maps the lower-case form of each name the stoplist names (a capitalised headword: Jack) to its line: the
// list writes every word in lower case, so that form's count is the name's, and no lower-case word written alike
// (jack, the plug) takes it.
func (s stoplist) nameForms() map[string]string {
	out := map[string]string{}
	for e := range s.words {
		if r, _ := utf8.DecodeRuneInString(e); unicode.IsUpper(r) && !strings.Contains(e, "|") {
			out[strings.ToLower(e)] = e
		}
	}
	return out
}

// rude reports whether a taught word written so has a first sense labelled rude (vulgar, offensive, derogatory, a
// slur): the level fill never takes it, and only a placement line gives it a level (owner, 2026-12-21: rude words stay
// in the dictionary, labelled, never first).
func (ix *index) rude(written string) bool {
	for _, i := range ix.byWritten[formKey(written)] {
		w := ix.words[i]
		if w.written != written || !w.taught() || len(ix.senses[i]) == 0 {
			continue
		}
		if l := labelsRe.FindString(ix.senses[i][0]); l != "" && rudeRe.MatchString(l) {
			return true
		}
	}
	return false
}

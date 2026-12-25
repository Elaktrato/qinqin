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
//   - a verb with no table of its own whose headword is a form of another verb (vamos, dá, tem);
//   - an interjection whose headword is a form of another word and the headword of no other counted entry (é and
//     estou of ser and estar; not ajuda!, a use of the noun ajuda, nor ótimo!);
//   - a pronoun, determiner or article with no form of its own whose headword is a form of another one (os of the
//     article o, todos of todo; not nada, a form of the verb nadar);
//   - with --glosses, an inflected contraction: a sense names the contraction it is the feminine or the plural of
//     (daquelas, dessas, da: "feminine plural of daquele"), whatever their counts, as os is the article o's (round 4);
//   - a hyphenated headword that pt-lemma's clitic rules read as a taught verb's form with clitic pronouns (amo-te,
//     chamo-me, ajudá-lo; round 4): the listed form counts for the verb, as the clitic forms no entry has do;
//   - with --glosses, in rank once the evidence is known (markFormsOf): a sense says the entry is the plural or the
//     feminine of a taught word Y (pais "plural of pai", muita "feminine singular of muito", velha "female
//     equivalent of" the adjective velho; a female noun such as amiga is a word of its own), h is made a form of Y,
//     and Y has at least half h's listed count as evidence (not música beside the rarer músico).
//
// A preposition, a conjunction, an adverb and a noun whose headword is a verb's or an adjective's form keep their
// count (para, caso, casa, férias; clara, the egg white, of claro; vista of visto): the counts cannot tell casa from
// clara, so stoplist.tsv names the noun entries that take an adjective's or a verb's count (#743).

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
	reasonGloss    = "gloss"       // every sense a form or a variant
	reasonPluralOf = "plural-of"   // the plural or feminine of a word (markFormsOf)
	reasonVerbForm = "verb-form"   // a verb form with no table
	reasonFormWord = "form-word"   // an interjection, pronoun, determiner or article that is a form
	reasonContr    = "contraction" // an inflected contraction (daquelas of daquele)
	reasonClitic   = "clitic"      // a verb with a clitic pronoun (amo-te of amar)
	reasonShort    = "short-form"  // an Italian joined or short form (farlo, far: finalaccent.go)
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
	// apocopeRe is a sense that calls the entry a short form before the noun (muy, gran, primer, algún, mi).
	apocopeRe = regexp.MustCompile(`(?i)^apocopic form of\b`)
	// textSpellingRe is "alternative spelling of" under a text-messaging or Internet label (e, "alternative
	// spelling of é").
	textSpellingRe = regexp.MustCompile(`(?i)^\((?:[^)]*\b)?(text messaging|internet slang)\b[^)]*\)\s*.*\balternative spelling of\b`)
	// pluralOfRe names the word a form entry is the plural or the feminine of.
	pluralOfRe = regexp.MustCompile(`(?i)^((masculine|feminine) )?(plural|singular|feminine|masculine|female equivalent) of ([\p{L}-]+)`)
	// rudeRe is a label in front of a sense that marks a rude word; mildRe one that softens it ("sometimes
	// offensive").
	rudeRe = regexp.MustCompile(`(?i)\b(vulgar|offensive|slur|obscene)\b`)
	mildRe = regexp.MustCompile(`(?i)\b(sometimes|possibly|often|mildly|rarely)\s+(vulgar|offensive)\b`)
	// contractionOfRe names the masculine singular an inflected contraction's sense gives after its parts
	// ("contraction of de + aquelas, …: feminine plural of daquele").
	contractionOfRe = regexp.MustCompile(`(?i)[:;]\s*((masculine|feminine) )?(singular|plural|feminine|masculine) of ([\p{L}-]+)`)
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
	bare := strings.TrimSpace(labelsRe.ReplaceAllString(s, ""))
	if lg.apocopesAreWords && apocopeRe.MatchString(bare) {
		return false
	}
	return textSpellingRe.MatchString(s) || formSenseRe.MatchString(bare)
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

// hasSibling reports whether another entry written as the word at i takes a count (reasons: the other rules').
func (ix *index) hasSibling(i int, reasons []string) bool {
	w := ix.words[i]
	return slices.ContainsFunc(ix.byWritten[formKey(w.written)], func(j int) bool {
		return j != i && ix.words[j].written == w.written && reasons[j] == ""
	})
}

// hasPOS reports whether one of the words ws has one of the parts of speech pos.
func (ix *index) hasPOS(ws []int, pos ...string) bool {
	return slices.ContainsFunc(ws, func(j int) bool { return slices.Contains(pos, ix.words[j].pos) })
}

// pluralTarget is the taught lower-case word a sense names as the entry's singular or masculine ("plural of pai").
func (ix *index) pluralTarget(i int) (int, bool) {
	for _, s := range ix.senses[i] {
		m := pluralOfRe.FindStringSubmatch(strings.TrimSpace(labelsRe.ReplaceAllString(s, "")))
		if m == nil {
			continue
		}
		for _, j := range ix.byWritten[formKey(m[4])] {
			w := ix.words[j]
			// A female noun is a word of its own (amiga); an adjective's is its form (velha).
			if strings.EqualFold(m[3], "female equivalent") && w.pos != "adjective" {
				continue
			}
			if j != i && w.written == m[4] && w.taught() && w.isLower() {
				return j, true
			}
		}
	}
	return 0, false
}

// contractionTarget is the taught contraction a sense calls the entry at i an inflection of (daquele for daquelas),
// or -1.
func (ix *index) contractionTarget(i int) int {
	for _, s := range ix.senses[i] {
		m := contractionOfRe.FindStringSubmatch(s)
		if m == nil {
			continue
		}
		for _, j := range ix.byWritten[formKey(m[4])] {
			if w := ix.words[j]; j != i && w.written == m[4] && w.pos == "contraction" && w.taught() && w.isLower() {
				return j
			}
		}
	}
	return -1
}

// cliticVerb reports whether pt-lemma's clitic rules read the headword of the entry at i as a form of another,
// taught verb with clitic pronouns (amo-te: amo, a form of amar).
func (ix *index) cliticVerb(i int) bool {
	for _, h := range cliticHosts(ix.rules, formKey(ix.words[i].written)) {
		if slices.ContainsFunc(ix.forms[h], func(j int) bool {
			w := ix.words[j]
			return j != i && w.pos == "verb" && w.taught() && w.isLower()
		}) {
			return true
		}
	}
	return false
}

// formWordPOS: the parts of speech of the closed classes a form word belongs to (os, todos).
var formWordPOS = []string{"pronoun", "determiner", "article"}

// markFormEntries sets noCount on the entries that are a form of another word (the rules at the top of the file).
// It runs after the forms are read (addWords, addForms) and the glosses (addGlosses), before rank.
func (ix *index) markFormEntries() {
	reasons := make([]string, len(ix.words))
	ix.formOf = map[int]int{}
	for i, w := range ix.words {
		if !w.isLower() {
			continue
		}
		others := ix.othersOf(i)
		ss := ix.senses[i]
		if ws := ix.shortFormOf(i); len(ws) > 0 { // Italian farlo, far, po' (finalaccent.go)
			reasons[i] = reasonShort
			for _, j := range ws {
				ix.add(w.written, j)
			}
			continue
		}
		switch {
		case len(ss) > 0 && !slices.ContainsFunc(ss, func(s string) bool { return !formSense(s) }):
			reasons[i] = reasonGloss
		case w.pos == "contraction" && ix.contractionTarget(i) >= 0:
			reasons[i] = reasonContr
			ix.add(w.written, ix.contractionTarget(i))
		case strings.Contains(w.written, "-") && ix.cliticVerb(i):
			reasons[i] = reasonClitic
		case w.pos == "verb" && ix.formless(i) && ix.hasPOS(others, "verb"):
			reasons[i] = reasonVerbForm
		case slices.Contains(formWordPOS, w.pos) && ix.formless(i) && ix.hasPOS(others, formWordPOS...):
			reasons[i] = reasonFormWord
		case w.pos != "interjection":
			if j, ok := ix.pluralTarget(i); ok {
				ix.formOf[i] = j
				ix.add(w.written, j)
			}
		}
	}
	// An interjection last: it is a use of its own headword's word when another entry written so takes a count.
	for i, w := range ix.words {
		if w.isLower() && w.pos == "interjection" && reasons[i] == "" && len(ix.othersOf(i)) > 0 && !ix.hasSibling(i, reasons) {
			reasons[i] = reasonFormWord
		}
	}
	ix.hidden = map[string]bool{}
	for i, r := range reasons {
		ix.words[i].noCount = r
	}
	for f, ws := range ix.forms {
		if slices.ContainsFunc(ws, func(i int) bool { return reasons[i] != "" }) {
			ix.hidden[f] = true
		}
	}
}

// markFormsOf marks the entries a sense calls the plural or the feminine of a word Y (formOf) when Y has at least
// half the entry's headword's listed count (headCount) as evidence, and returns them with that count, for the report.
func (ix *index) markFormsOf(evidence map[int]int64, headCount map[string]int64) []string {
	var out []string
	for _, i := range slices.Sorted(maps.Keys(ix.formOf)) {
		j, w := ix.formOf[i], ix.words[i]
		if n := headCount[formKey(w.written)]; w.noCount == "" && n > 0 && 2*evidence[j] >= n {
			ix.words[i].noCount = reasonPluralOf
			out = append(out, fmt.Sprintf("%s (%s) %d", w.key, ix.words[j].written, n))
		}
	}
	return out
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
			st.formEntries = append(st.formEntries, fmt.Sprintf("%s (%s) %d", w.key, w.noCount, n))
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

// rude reports whether the card of a written form leads with a rude sense, or every taught entry written so (with
// meanings) has a first sense labelled vulgar, offensive or a slur (merda, queca; not esquisito, "strange", beside the
// derogatory noun "weirdo", nor anão, "sometimes offensive"): the level fill never takes it, and only a placement line
// gives it a level (owner, 2026-12-21: rude words stay in the dictionary, labelled, never first). The card shows the
// first entry with meanings, Brazilian or not: puto's is the adjective "(Brazil, vulgar) furious" (round 4).
func (ix *index) rude(written string) bool {
	n, first := 0, true
	for _, i := range ix.byWritten[formKey(written)] {
		w := ix.words[i]
		if w.written != written || len(ix.senses[i]) == 0 {
			continue
		}
		r := rudeSense(ix.senses[i][0])
		if first && r {
			return true
		}
		first = false
		if !w.taught() {
			continue
		}
		if !r {
			return false
		}
		n++
	}
	return n > 0
}

// rudeSense reports whether a sense's labels mark it vulgar, offensive or a slur, and not only sometimes so.
func rudeSense(s string) bool {
	l := labelsRe.FindString(s)
	return rudeRe.MatchString(l) && !mildRe.MatchString(l)
}

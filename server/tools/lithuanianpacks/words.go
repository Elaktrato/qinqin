package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"

	"qinqin/internal/lang"
	"qinqin/tools/internal/packkit"
)

// lemma is one Lithuanian entry of lt-words, with its meanings in each language.
type lemma struct {
	word, pos, key string
	etym           int
	stressed       string            // the headword with its accent marks, "" when the source gives none
	gender         string            // m, f, n or common; "" when unknown
	tables         map[string]string // declension, conjugation, comparison (JSON)
	cells          []cell            // the tables' forms with their grammemes, for lt-forms
	en, de         []string          // the glosses, coarse ones last, labelled
	fromDE         bool              // German Wiktionary's entry (English Wiktionary has none)
}

// formPage is a page of an inflected form: the form, the word it is a form of, and the form's tags.
type formPage struct {
	form, target, targetPos string
	tags                    []string
}

// wordStats counts the build of lt-words.
type wordStats struct {
	formPages, altPages, lemmas, noGloss, notWord, stressed, unstressed, mismatch int
	declensions, conjugations, comparisons, genders, participles                  int
	deJoined, deNew, deFormPages, deNoGloss                                       int
	coarse, derivedWords                                                          int
}

type lexicon struct {
	lemmas    []*lemma
	byWord    map[string][]*lemma
	formPages []formPage
	st        wordStats
}

func newLexicon() *lexicon { return &lexicon{byWord: map[string][]*lemma{}} }

func (lx *lexicon) push(l *lemma) {
	lx.lemmas = append(lx.lemmas, l)
	lx.byWord[l.word] = append(lx.byWord[l.word], l)
}

// find is the first entry of a word and part of speech, nil when there is none.
func (lx *lexicon) find(word, pos string) *lemma {
	for _, l := range lx.byWord[word] {
		if l.pos == pos {
			return l
		}
	}
	return nil
}

// entryPos is an entry's part of speech: the extract's, except that a page whose head template is a verb's
// (lt-verb) is a verb whatever its heading says (šalti, "to be cold", headed Noun on English Wiktionary).
func entryPos(e kEntry) string {
	for _, t := range e.HeadTemplates {
		if t.Name == "lt-verb" {
			return "verb"
		}
	}
	return posName(e.Pos)
}

// derivationTags are the tags of a form-of sense that name a word of its own rather than an inflected form: a
// diminutive (berniukas of bernas), an augmentative, a verbal noun (švietimas of šviesti), a reflexive verb (rinktis of
// rinkti), a causative (grąžinti of grįžti), an attributive adjective (naminis of namas), a compound (šitas of šis).
var derivationTags = []string{"diminutive", "augmentative", "noun-from-verb", "reflexive", "causative", "attributive", "compound"}

// isDerivedWord reports whether a form-of sense of a page with part of speech pos names a word of its own rather than
// an inflected form: it names no case, number, person, tense or gender, and a derivation (derivationTags); or the page
// is a noun's and the sense names only a gender (aktorė, gydytoja: the feminine of aktorius, gydytojas). Such a sense is
// the word's meaning ("diminutive of bernas; lad"), and its page an entry with its own tables. A form of an adjective
// that names only a gender (gera: neuter of geras; lietuviška: feminine and neuter) or nothing at all (antri,
// pirmasis: "inflection of pirmas") is a form, not a word.
func isDerivedWord(s kSense, pos, edition string) bool {
	if len(s.FormOf) == 0 || len(s.AltOf) > 0 || len(s.Glosses) == 0 {
		return false
	}
	tags := s.Tags
	if edition == "de" {
		tags = append(slices.Clone(tags), dePerson(s.Glosses[0])...)
	}
	grams := pageGrams(tags)
	gender := slices.ContainsFunc(grams, func(g string) bool { return g == "masc" || g == "femn" || g == "neut" })
	if pos == "noun" {
		grams = slices.DeleteFunc(grams, func(g string) bool { return g == "masc" || g == "femn" || g == "neut" })
	}
	if len(grams) > 0 {
		return false
	}
	return (pos == "noun" && gender) || slices.ContainsFunc(tags, func(t string) bool { return slices.Contains(derivationTags, t) })
}

// isFormSense reports whether a sense only points at another word: an inflected form or another spelling.
func isFormSense(s kSense) bool {
	return len(s.FormOf) > 0 || len(s.AltOf) > 0 || hasTag(s.Tags, "form-of") || hasTag(s.Tags, "alt-of")
}

// addEnglish reads one entry of English Wiktionary's extract: a lemma with its meanings and tables, or the form
// pages of an inflected form.
func (lx *lexicon) addEnglish(e kEntry) {
	lx.add(e, "en")
}

// addGerman reads one entry of German Wiktionary's extract: its meanings join English Wiktionary's entry of the
// word and part of speech, or make an entry of their own.
func (lx *lexicon) addGerman(e kEntry) {
	lx.add(e, "de")
}

func (lx *lexicon) add(e kEntry, edition string) {
	word := plain(e.Word)
	pos := entryPos(e)
	if !isWord(word) {
		lx.st.notWord++
		return
	}
	var glosses []string
	var coarse []string
	pages := 0
	for _, s := range e.Senses {
		if isFormSense(s) && isDerivedWord(s, pos, edition) {
			lx.st.derivedWords++
		} else if isFormSense(s) {
			for _, f := range s.FormOf {
				if t := plain(f.Word); isWord(t) && t != word {
					tags := s.Tags
					if edition == "de" && len(s.Glosses) > 0 {
						tags = append(slices.Clone(tags), dePerson(s.Glosses[0])...)
					}
					lx.formPages = append(lx.formPages, formPage{form: word, target: t, targetPos: pos, tags: tags})
					pages++
				}
			}
			if len(s.AltOf) > 0 {
				lx.st.altPages++
			}
			continue
		}
		g, rough, ok := gloss(s, edition)
		if !ok {
			continue
		}
		if rough {
			coarse = append(coarse, g)
			lx.st.coarse++
		} else {
			glosses = append(glosses, g)
		}
	}
	if pages > 0 {
		if edition == "de" {
			lx.st.deFormPages++
		} else {
			lx.st.formPages++
		}
	}
	glosses = append(glosses, coarse...)
	if edition == "de" && lx.find(word, pos) == nil {
		glosses = slices.DeleteFunc(glosses, func(g string) bool { return deCaseForm.MatchString(g) && !strings.Contains(g, "Nominativ") })
	}
	if len(glosses) == 0 {
		if pages == 0 {
			if edition == "de" {
				lx.st.deNoGloss++
			} else {
				lx.st.noGloss++
			}
		}
		return
	}
	if edition == "de" {
		if l := lx.find(word, pos); l != nil {
			l.de = append(l.de, glosses...)
			lx.st.deJoined++
			return
		}
		lx.st.deNew++
	}
	l := &lemma{word: word, pos: pos, etym: int(e.EtymologyNumber), fromDE: edition == "de"}
	if edition == "de" {
		l.de = glosses
	} else {
		l.en = glosses
	}
	l.stressed = headStress(e, word)
	switch {
	case l.stressed != "":
		lx.st.stressed++
	case hasAccent(e):
		lx.st.mismatch++
	default:
		lx.st.unstressed++
	}
	l.gender = headGender(e)
	if l.gender != "" {
		lx.st.genders++
	}
	if edition == "en" {
		l.tables, l.cells = tablesOf(e, pos, &lx.st)
	}
	lx.push(l)
	lx.st.lemmas++
}

// headStress is the entry's headword with its accent marks (the canonical form, else the head template's head),
// "" when neither has a mark or it is not the headword with marks.
func headStress(e kEntry, word string) string {
	var cands []string
	for _, f := range e.Forms {
		if hasTag(f.Tags, "canonical") {
			cands = append(cands, f.Form)
		}
	}
	for _, t := range e.HeadTemplates {
		if h := t.arg("head"); h != "" {
			cands = append(cands, h)
		}
	}
	for _, c := range cands {
		a := accented(c)
		if a != word && plain(a) == word && lang.StripReading("lt", a) == word {
			return a
		}
	}
	return ""
}

// hasAccent reports whether the entry's canonical form or head has an accent mark that did not fit its headword.
func hasAccent(e kEntry) bool {
	for _, f := range e.Forms {
		if hasTag(f.Tags, "canonical") && plain(f.Form) != accented(f.Form) {
			return true
		}
	}
	return false
}

// headGender is a noun's gender from its head template (g: m, f, n; two genders: common) or its canonical form's
// tags (English Wiktionary), or its entry tags (German Wiktionary).
func headGender(e kEntry) string {
	var gs []string
	addG := func(g string) {
		g = strings.TrimSpace(g)
		switch {
		case strings.HasPrefix(g, "m"):
			g = "m"
		case strings.HasPrefix(g, "f"):
			g = "f"
		case strings.HasPrefix(g, "n"):
			g = "n"
		default:
			return
		}
		if !slices.Contains(gs, g) {
			gs = append(gs, g)
		}
	}
	if e.Pos != "noun" {
		return ""
	}
	for _, t := range e.HeadTemplates {
		for _, k := range []string{"g", "g2"} {
			for _, g := range strings.Split(t.arg(k), ",") {
				addG(g)
			}
		}
	}
	if len(gs) == 0 {
		for _, f := range e.Forms {
			if hasTag(f.Tags, "canonical") {
				for _, t := range f.Tags {
					addG(map[string]string{"masculine": "m", "feminine": "f", "neuter": "n"}[t])
				}
			}
		}
		for _, t := range e.Tags {
			addG(map[string]string{"masculine": "m", "feminine": "f", "neuter": "n"}[t])
		}
	}
	switch len(gs) {
	case 0:
		return ""
	case 1:
		return gs[0]
	}
	return "common"
}

// coarseTags are the tags of a sense written after a lemma's other senses, labelled (#799): swear words, slurs,
// vulgar meanings. Slang is labelled but stays in its place.
var coarseTags = []string{"vulgar", "obscene", "derogatory", "pejorative", "offensive", "slur"}

// deLabels are the German words put in front of a German Wiktionary sense with such a tag.
var deLabels = map[string]string{"vulgar": "vulgär", "obscene": "obszön", "derogatory": "abwertend", "pejorative": "abwertend",
	"offensive": "beleidigend", "slur": "diskriminierend", "slang": "Slang"}

// deCaseForm is a German Wiktionary gloss that only names a pronoun's case form ("Personalpronomen 2. Person Singular
// Dativ", "Dativ Singular des Pronomens aš"): such a page with no English entry beside it is a form of the pronoun
// (lt-forms has it from the table), no word of its own (tau: tu); joined to an English entry (jūsų, jų), it is that
// word's German meaning. A gloss naming a nominative names the pronoun itself (jos, judu) and is kept.
var deCaseForm = regexp.MustCompile(`^(\[\d+\]\s*)?(Personalpronomen\b.*\b(Genitiv|Dativ|Akkusativ|Instrumental|Lokativ|Vokativ)\b|.*\b(Genitiv|Dativ|Akkusativ|Instrumental|Lokativ|Vokativ)\b.*\bdes (Personal)?[Pp]ronomens\b)`)

// dePerson is what a German Wiktionary form page names only in its gloss ("negierter Indikativ Präsens 1. Person
// Singular", "2. Person Singular Imperativ …"): person, number, tense, negation, as English Wiktionary's tags.
func dePerson(g string) []string {
	var out []string
	if m := dePersonRe.FindStringSubmatch(g); m != nil {
		out = append(out, map[string]string{"1": "first-person", "2": "second-person", "3": "third-person"}[m[1]])
	}
	for _, w := range deGlossWords {
		if w.re.MatchString(g) {
			out = append(out, w.tag)
		}
	}
	return out
}

var dePersonRe = regexp.MustCompile(`\b([123])\. Person\b`)

var deGlossWords = []struct {
	re  *regexp.Regexp
	tag string
}{
	{regexp.MustCompile(`(?i)\bnegiert`), "negative"},
	{regexp.MustCompile(`\bPräsens\b`), "present"},
	{regexp.MustCompile(`\b(Imperfekt|Präteritum)\b`), "past"},
	{regexp.MustCompile(`\bWiederholung\b`), "frequentative"}, // "Imperfekt der Wiederholung"
	{regexp.MustCompile(`\bFutur\b`), "future"},
	{regexp.MustCompile(`\b(Konditional|Konjunktiv)\b`), "conditional"},
	{regexp.MustCompile(`\bSingular\b`), "singular"},
	{regexp.MustCompile(`\bPlural\b`), "plural"},
}

// maxGlossRunes is the longest gloss kept; longer ones are left out (not cut).
const maxGlossRunes = 300

// gloss is a sense's gloss: English Wiktionary's last gloss (a sub-sense's own), with the leading label of its raw
// gloss when the sense is coarse or slang; German Wiktionary's gloss with its German label in front. rough is true
// for a coarse sense.
func gloss(s kSense, edition string) (g string, rough, ok bool) {
	if len(s.Glosses) == 0 {
		return "", false, false
	}
	g = packkit.CleanText(s.Glosses[len(s.Glosses)-1])
	if edition == "de" && strings.HasSuffix(g, ":") {
		return "", false, false
	}
	var labels []string
	for _, t := range append(slices.Clone(coarseTags), "slang") {
		if hasTag(s.Tags, t) {
			labels = append(labels, t)
			if t != "slang" {
				rough = true
			}
		}
	}
	if len(labels) > 0 {
		if edition == "en" {
			if len(s.RawGlosses) > 0 && strings.HasPrefix(s.RawGlosses[len(s.RawGlosses)-1], "(") {
				g = packkit.CleanText(s.RawGlosses[len(s.RawGlosses)-1])
			} else {
				g = "(" + strings.Join(labels, ", ") + ") " + g
			}
		} else {
			var words []string
			for _, l := range labels {
				if w := deLabels[l]; !slices.Contains(words, w) {
					words = append(words, w)
				}
			}
			g = "(" + strings.Join(words, ", ") + ") " + g
		}
	}
	if g == "" || len([]rune(g)) > maxGlossRunes {
		return "", false, false
	}
	return g, rough, true
}

// finish orders homographs by etymology and gives every entry its key: "<word>|<part of speech>", "|2" for the
// second of one word and part of speech.
func (lx *lexicon) finish() {
	slices.SortStableFunc(lx.lemmas, func(a, b *lemma) int {
		return cmp.Or(cmp.Compare(a.word, b.word), cmp.Compare(a.pos, b.pos), cmp.Compare(a.etym, b.etym))
	})
	seen := map[string]int{}
	for _, l := range lx.lemmas {
		k := l.word + "|" + l.pos
		seen[k]++
		l.key = k
		if n := seen[k]; n > 1 {
			l.key = fmt.Sprintf("%s|%d", k, n)
		}
	}
}

// dictLine is one line of lt-words' dictionary.json (format json): the written form, the entry key, the part of
// speech, the accented spelling as a reading of type stress, and the attrs: grammar and the tables.
type dictLine struct {
	Written  string            `json:"written"`
	Key      string            `json:"key"`
	Kind     string            `json:"kind"`
	POS      []string          `json:"pos"`
	Readings []dictReading     `json:"readings,omitempty"`
	Attrs    map[string]string `json:"attrs,omitempty"`
}

type dictReading struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// grammar is the entry attr grammar (docs/contracts/inflection/grammar.json): part of speech and gender.
type grammar struct {
	POS    string `json:"pos"`
	Gender string `json:"gender,omitempty"`
}

func grammarPos(pos string) string {
	switch pos {
	case "noun", "verb", "adjective":
		return pos
	}
	return "other"
}

// dictionary makes lt-words' lines, one per entry, in order.
func dictionary(lx *lexicon) []dictLine {
	out := make([]dictLine, 0, len(lx.lemmas))
	for _, l := range lx.lemmas {
		attrs := map[string]string{}
		for k, v := range l.tables {
			attrs[k] = v
		}
		g, _ := json.Marshal(grammar{POS: grammarPos(l.pos), Gender: l.gender})
		attrs["grammar"] = string(g)
		var rs []dictReading
		if l.stressed != "" {
			rs = []dictReading{{Type: lang.ReadingStress, Value: norm.NFC.String(l.stressed)}}
		}
		out = append(out, dictLine{Written: l.word, Key: l.key, Kind: "word", POS: []string{l.pos}, Readings: rs, Attrs: attrs})
	}
	return out
}

// glossLine is one line of a meaning pack (format glosses-json).
type glossLine = packkit.GlossLine

// maxSenses is the most senses one line keeps.
const maxSenses = 32

// meanings makes a meaning pack's lines in one language: an entry's senses, one gloss each, in order.
func meanings(lx *lexicon, gloss string) (lines []glossLine, senses int) {
	for _, l := range lx.lemmas {
		src := l.en
		if gloss == "de" {
			src = l.de
		}
		var ss [][]string
		for _, g := range src {
			if len(ss) == maxSenses {
				break
			}
			if !slices.ContainsFunc(ss, func(x []string) bool { return x[0] == g }) {
				ss = append(ss, []string{g})
			}
		}
		if len(ss) == 0 {
			continue
		}
		senses += len(ss)
		lines = append(lines, glossLine{Word: l.word, Key: l.key, Senses: ss})
	}
	return lines, senses
}

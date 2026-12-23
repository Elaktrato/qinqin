package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"qinqin/internal/lemma"
)

// Dictionary limits, as the wiktionary tool's.
const (
	maxGlossBytes = 500
	maxWordBytes  = 200
)

// dictLine is one line of a format "json" dictionary.json
// (server/internal/dict/import.go): the importer merges lines of the same
// written form and kind, each line one sense.
type dictLine struct {
	Written  string            `json:"written"`
	Kind     string            `json:"kind"`
	Readings []dictReading     `json:"readings,omitempty"`
	Glosses  []string          `json:"glosses"`
	Attrs    map[string]string `json:"attrs,omitempty"` // the lemma's tables (tables.go), on its first line only
}

type dictReading struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// Reading types: the article line of a noun ("das Haus, die Häuser") and
// its IPA. The app shows a type it has no label for as its value alone.
const (
	readingArticle = "article"
	readingIPA     = "ipa"
)

// readings is a lemma's readings: its article line (nouns), then its IPA.
func (l *headword) readings() []dictReading {
	var rs []dictReading
	if a := l.articleLine(); a != "" {
		rs = append(rs, dictReading{readingArticle, a})
	}
	if l.ipa != "" {
		rs = append(rs, dictReading{readingIPA, l.ipa})
	}
	return rs
}

// articleLine is "das Haus, die Häuser" ("der/die See, die Seen" for two
// genders); "" for a word that is not a noun with a known gender.
func (l *headword) articleLine() string {
	if len(l.genders) == 0 {
		return ""
	}
	s := strings.Join(l.genders, "/") + " " + l.word
	if l.plural != "" {
		s += ", die " + l.plural
	}
	return s
}

// senseOrder sorts sense keys: numbers in order ("2" before "10", "2a"
// after "2"), a part of speech prefix ("2:") after the first part, the
// empty key (translations given for no sense) last.
func senseOrder(a, b string) int {
	if (a == "") != (b == "") {
		if a == "" {
			return 1
		}
		return -1
	}
	pa, na, sa := splitKey(a)
	pb, nb, sb := splitKey(b)
	return cmp.Or(cmp.Compare(pa, pb), cmp.Compare(na, nb), cmp.Compare(sa, sb))
}

func splitKey(k string) (part, n int, rest string) {
	if i := strings.IndexByte(k, ':'); i >= 0 {
		part, _ = strconv.Atoi(k[:i])
		k = k[i+1:]
	}
	j := 0
	for j < len(k) && k[j] >= '0' && k[j] <= '9' {
		j++
	}
	n, _ = strconv.Atoi(k[:j])
	return part, n, k[j:]
}

// glossLines groups a lemma's translations into senses: one gloss list per
// group of sense indexes, in sense order, identical lists merged.
func (l *headword) glossLines() [][]string {
	groups := slices.Clone(l.trans)
	slices.SortStableFunc(groups, func(a, b hrSense) int { return senseOrder(a.keys[0], b.keys[0]) })
	// A word some meaning without a register note translates gets none
	// (Apfel: jabuka is the fruit and, colloquially, the tree).
	plain := map[string]bool{}
	for _, g := range groups {
		if l.groupNote(g.keys) == "" {
			for _, w := range g.words {
				plain[w] = true
			}
		}
	}
	var out, bare [][]string
	for _, g := range groups {
		if len(g.words) == 0 || slices.ContainsFunc(bare, func(o []string) bool { return slices.Equal(o, g.words) }) {
			continue
		}
		words := g.words
		if note := l.groupNote(g.keys); note != "" {
			words = make([]string, len(g.words))
			for i, w := range g.words {
				if words[i] = w; !plain[w] {
					words[i] = withNote(w, note)
				}
			}
		}
		bare = append(bare, g.words)
		out = append(out, words)
	}
	return out
}

// formTemplates are the Croatian glosses of a form line: the form's kind,
// the lemma in „…“ and the lemma's first meaning.
var formTemplates = map[string]string{
	kindParticiple:  "particip perfekta glagola „%s“",
	kindPast:        "preterit glagola „%s“",
	kindPresent:     "prezent glagola „%s“",
	kindSubjunctive: "konjunktiv II glagola „%s“",
	kindPlural:      "množina imenice „%s“",
	kindComparative: "komparativ pridjeva „%s“",
	kindSuperlative: "superlativ pridjeva „%s“",
}

// formGloss is the gloss of a form line: "preterit glagola „gehen“ – ići".
func formGloss(kind, lemmaWord, meaning string) string {
	g := fmt.Sprintf(formTemplates[kind], lemmaWord)
	if meaning != "" {
		g += " – " + meaning
	}
	return g
}

// irregularForms are the forms of l that need a line of their own: the
// rule table does not lead from them back to l, and they are not
// headwords themselves.
func (lx *lexicon) irregularForms(l *headword, rules *lemma.Table) []formOf {
	var out []formOf
	for _, f := range l.forms {
		if _, ok := lx.lemmas[f.form]; ok {
			continue
		}
		if rules != nil && slices.ContainsFunc(rules.Deinflect(f.form), func(c lemma.Candidate) bool { return c.Form == l.word }) {
			continue
		}
		out = append(out, f)
	}
	return out
}

// formLines are the lines of a lemma's irregular forms, glossed with its
// first meaning.
func formLines(word string, forms []formOf, meaning string) []dictLine {
	out := make([]dictLine, 0, len(forms))
	for _, f := range forms {
		out = append(out, dictLine{Written: f.form, Kind: "word", Glosses: []string{formGloss(f.kind, word, meaning)}})
	}
	return out
}

// dictStats counts what the dictionary pack holds.
type dictStats struct {
	entries, senses, glosses, formLines, tables int
}

// dictionaryLines is the dictionary of every translated lemma, in the
// extract's order, then the form lines.
func (lx *lexicon) dictionaryLines(rules *lemma.Table) ([]dictLine, dictStats) {
	var lines, forms []dictLine
	var st dictStats
	for _, w := range lx.order {
		l := lx.lemmas[w]
		gl := l.glossLines()
		if len(gl) == 0 {
			continue
		}
		st.entries++
		rs := l.readings()
		attrs := l.tableAttrs()
		if attrs != nil {
			st.tables++
		}
		for i, g := range gl {
			line := dictLine{Written: l.word, Kind: "word", Readings: rs, Glosses: g}
			if i == 0 {
				line.Attrs = attrs
			}
			lines = append(lines, line)
			st.senses++
			st.glosses += len(g)
		}
		forms = append(forms, formLines(l.word, lx.irregularForms(l, rules), gl[0][0])...)
	}
	st.formLines = len(forms)
	return append(lines, forms...), st
}

package main

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// The inflection tables of a lemma, written as entry attrs of its
// dictionary line (docs/contracts/inflection/tables.json): each
// attr value is a JSON object, and the app draws it as a table.
const (
	attrDeclension  = "declension"
	attrConjugation = "conjugation"
	attrComparison  = "comparison"
)

// maxAttrBytes bounds one table attr; a larger table is left out.
const maxAttrBytes = 8 << 10

// Cases and numbers of a noun's declension, in table order.
var (
	tableCases   = []string{"nominative", "genitive", "dative", "accusative"}
	tableNumbers = []string{"singular", "plural"}
	nounTags     = append(slices.Clone(tableCases), tableNumbers...)
)

// Tenses of a verb's conjugation table and the persons of each, in order.
var (
	tableTenses  = []string{"present", "past", "perfect", "subjunctive-ii"}
	tablePersons = []string{"1s", "2s", "3s", "1p", "2p", "3p"}
)

// inflection collects the table cells of one extract entry (one part of
// speech of a word): homographs with another paradigm (separable and
// inseparable umfahren, der and die Kiefer) are separate entries, and their
// cells never mix.
type inflection struct {
	declension  map[string][]string // "<case>/<number>" → "das Haus", in order
	conjugation map[string][]string // "<tense>/<person>" → "gehe"
	overview    []string            // the overview's person-less present forms as given (ich, du, er; duplicates kept)
	imperative  map[string][]string // "2s", "2p"
	participle  []string
	auxiliary   []string
	comparative []string
	superlative []string
}

func appendNew(xs []string, x string) []string {
	if x == "" || slices.Contains(xs, x) {
		return xs
	}
	return append(xs, x)
}

func addCell(m *map[string][]string, key, form string) {
	if *m == nil {
		*m = map[string][]string{}
	}
	(*m)[key] = appendNew((*m)[key], form)
}

// personOf is the table person of a form's tags ("1s" … "3p"), "" when
// the tags name no person and number.
func personOf(tags []string) string {
	p := ""
	switch {
	case slices.Contains(tags, "first-person"):
		p = "1"
	case slices.Contains(tags, "second-person"):
		p = "2"
	case slices.Contains(tags, "third-person"):
		p = "3"
	default:
		return ""
	}
	switch {
	case slices.Contains(tags, "singular"):
		return p + "s"
	case slices.Contains(tags, "plural"):
		return p + "p"
	}
	return ""
}

// finiteTags are the only tags a tabled finite form may carry: a form
// with any other tag (passive, Konjunktiv I, pluperfect, future, a
// subordinate-clause row, an infinitive or participle) is not tabled.
var finiteTags = []string{"first-person", "second-person", "third-person", "singular", "plural", "present", "past", "perfect",
	"active", "indicative", "subjunctive-ii"}

// passiveTags mark a passive form, never tabled.
var passiveTags = []string{"passive", "processual-passive", "statal-passive"}

func onlyTags(tags, allowed []string) bool {
	for _, t := range tags {
		if !slices.Contains(allowed, t) {
			return false
		}
	}
	return true
}

// tenseOf is the table tense of a finite active form: the indicative
// present, past (Präteritum) and perfect, and the simple Konjunktiv II.
// "" for any other form (see finiteTags; the compound Konjunktiv II).
func tenseOf(tags []string) string {
	has := func(t string) bool { return slices.Contains(tags, t) }
	if !onlyTags(tags, finiteTags) {
		return ""
	}
	if has("subjunctive-ii") {
		if has("perfect") {
			return ""
		}
		return "subjunctive-ii"
	}
	switch {
	case has("perfect"):
		return "perfect"
	case has("past"):
		return "past"
	case has("present"):
		return "present"
	}
	return ""
}

// addForm files one form of an extract entry into the tables. form is the
// cleaned form text, article its article (nouns).
func (in *inflection) addForm(pos, form, article string, tags []string) {
	if form == "" {
		return
	}
	has := func(t string) bool { return slices.Contains(tags, t) }
	switch pos {
	case "noun":
		// Only plain case and number cells: an adjectival noun's strong, weak and mixed
		// columns (der Angestellte, ein Angestellter) and alternative spellings are not tabled.
		if !onlyTags(tags, nounTags) {
			return
		}
		for _, c := range tableCases {
			for _, n := range tableNumbers {
				if has(c) && has(n) {
					cell := form
					if article != "" {
						cell = article + " " + form
					}
					addCell(&in.declension, c+"/"+n, cell)
				}
			}
		}
	case "verb":
		switch {
		case has("auxiliary"):
			in.auxiliary = appendNew(in.auxiliary, form)
		case slices.ContainsFunc(tags, func(t string) bool { return slices.Contains(passiveTags, t) }):
			return
		case has("participle-2"):
			in.participle = appendNew(in.participle, form)
		case has("imperative"):
			if has("perfect") {
				return // sei gegangen!
			}
			// Only the du and ihr forms: a row of another person (gehen wir!, gehen Sie!) is not tabled.
			p := personOf(tags)
			switch {
			case p == "2s" || p == "" && has("singular"):
				addCell(&in.imperative, "2s", form)
			case p == "2p" || p == "" && has("plural"):
				addCell(&in.imperative, "2p", form)
			}
		default:
			t := tenseOf(tags)
			if t == "" {
				return
			}
			if p := personOf(tags); p != "" {
				addCell(&in.conjugation, t+"/"+p, withoutPronoun(form, p))
			} else if t == "present" && len(tags) == 1 {
				// As given, duplicates kept: du and er share a form in liest, kann, weiß.
				in.overview = append(in.overview, form)
			}
		}
	case "adj":
		switch {
		case !plainComparison(form):
			// The predicative rows (er ist besser, sie sind am besten) repeat the form.
		case has("comparative") && !hasCase(tags):
			in.comparative = appendNew(in.comparative, form)
		case has("superlative") && !hasCase(tags):
			in.superlative = appendNew(in.superlative, form)
		}
	}
}

// pronouns are the subject pronouns the full table writes before a form
// ("ich gehe", "er/sie/es geht"); the app shows its own, so they are cut.
var pronouns = map[string][]string{
	"1s": {"ich "}, "2s": {"du "}, "3s": {"er/sie/es ", "er/sie/man ", "er ", "sie ", "es ", "man "},
	"1p": {"wir "}, "2p": {"ihr "}, "3p": {"sie/Sie ", "sie "},
}

// withoutPronoun is form without its person's leading pronoun.
func withoutPronoun(form, person string) string {
	for _, p := range pronouns[person] {
		if rest, ok := strings.CutPrefix(form, p); ok && rest != "" {
			return rest
		}
	}
	return form
}

// plainComparison reports whether a comparison form is the form itself
// (besser, am besten), not a sentence row.
func plainComparison(form string) bool {
	return !strings.Contains(form, " ") || strings.HasPrefix(form, "am ") && strings.Count(form, " ") == 1
}

func hasCase(tags []string) bool {
	return slices.ContainsFunc(tableCases, func(c string) bool { return slices.Contains(tags, c) })
}

// declensionTable is the JSON of a noun's declension, "" when the extract
// gives no full singular or plural column.
func (in *inflection) declensionTable() string {
	t := map[string]map[string][]string{}
	for _, n := range tableNumbers {
		col := map[string][]string{}
		for _, c := range tableCases {
			if forms := in.declension[c+"/"+n]; len(forms) > 0 {
				col[c] = forms
			}
		}
		if len(col) == len(tableCases) {
			t[n] = col
		}
	}
	if len(t) == 0 {
		return ""
	}
	return encodeTable(t)
}

// conjugationTable is the JSON of a verb's conjugation: the tenses with
// all six persons, else the overview's ich, du, er present; then the
// imperative, the participle and the auxiliary. "" when it holds nothing.
func (in *inflection) conjugationTable() string {
	t := map[string]any{}
	for _, tense := range tableTenses {
		col := map[string][]string{}
		for _, p := range tablePersons {
			if forms := in.conjugation[tense+"/"+p]; len(forms) > 0 {
				col[p] = forms
			}
		}
		if len(col) == len(tablePersons) {
			t[tense] = col
		}
	}
	if _, ok := t["present"]; !ok {
		// An overview whose present names the persons: ich, du and er/sie/es alone.
		sg := map[string][]string{}
		for _, p := range tablePersons[:3] {
			if forms := in.conjugation["present/"+p]; len(forms) > 0 {
				sg[p] = forms
			}
		}
		if len(sg) == 3 {
			t["present"] = sg
		}
	}
	if _, ok := t["present"]; !ok && len(in.overview) == 3 {
		// Only an overview of exactly ich, du, er: one with a variant (du heißt, heißest) is not placed.
		o := in.overview
		t["present"] = map[string][]string{"1s": {o[0]}, "2s": {o[1]}, "3s": {o[2]}}
	}
	if len(in.imperative) > 0 {
		t["imperative"] = in.imperative
	}
	if len(in.participle) > 0 {
		t["participle"] = in.participle
	}
	if len(in.auxiliary) > 0 {
		t["auxiliary"] = in.auxiliary
	}
	if len(t) == 0 {
		return ""
	}
	return encodeTable(t)
}

// comparisonTable is the JSON of an adjective's comparative and
// superlative, "" when the extract gives neither.
func (in *inflection) comparisonTable() string {
	t := map[string][]string{}
	if len(in.comparative) > 0 {
		t["comparative"] = in.comparative
	}
	if len(in.superlative) > 0 {
		t["superlative"] = in.superlative
	}
	if len(t) == 0 {
		return ""
	}
	return encodeTable(t)
}

// encodeTable is v as compact JSON (map keys sorted), "" when it is
// larger than maxAttrBytes.
func encodeTable(v any) string {
	b, err := json.Marshal(v)
	if err != nil || len(b) > maxAttrBytes {
		return ""
	}
	return string(b)
}

// addTables keeps the tables of one extract entry of l: a table kind the
// lemma already has from an earlier entry (its first part of speech or
// paradigm) is not replaced.
func (l *headword) addTables(in *inflection) {
	for k, v := range map[string]string{
		attrDeclension:  in.declensionTable(),
		attrConjugation: in.conjugationTable(),
		attrComparison:  in.comparisonTable(),
	} {
		if v == "" {
			continue
		}
		if l.tables == nil {
			l.tables = map[string]string{}
		}
		if _, have := l.tables[k]; !have {
			l.tables[k] = v
		}
	}
}

// tableAttrs are the attrs of a lemma: its declension, conjugation and
// comparison, each from the first extract entry that gives it; nil when none.
func (l *headword) tableAttrs() map[string]string { return l.tables }

// tableReport shows the tables of a few common lemmas and how many lemmas
// have each table, for the build report.
func tableReport(lx *lexicon, sample []string) string {
	var decl, conj, comp, full int
	for _, l := range lx.lemmas {
		a := l.tableAttrs()
		if a[attrDeclension] != "" {
			decl++
		}
		if c := a[attrConjugation]; c != "" {
			conj++
			if strings.Contains(c, `"past"`) {
				full++
			}
		}
		if a[attrComparison] != "" {
			comp++
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "\n### Inflection tables\n\n- %d declensions, %d conjugations (%d with the past tense), %d comparisons over all lemmas\n\n", decl, conj, full, comp)
	for _, w := range sample {
		if l := lx.lemmas[w]; l != nil {
			for _, k := range []string{attrDeclension, attrConjugation, attrComparison} {
				if v := l.tableAttrs()[k]; v != "" {
					fmt.Fprintf(&b, "- %s %s: `%s`\n", w, k, v)
				}
			}
		}
	}
	return b.String()
}

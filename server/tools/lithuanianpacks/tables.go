package main

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
)

// cell is one form of an entry's tables, accented as the source writes it, with its grammemes (the form index's,
// lemmaforms' names: nomn, gent, datv, accs, ablt, loc2, voct; sing, plur; masc, femn; pres, past, freq, futr,
// cond, impr; 1per, 2per, 3per).
type cell struct {
	form string
	tags []string
	// col and row place a declension form in its table (only while the table is read).
	col, row string
}

// The cases of a Lithuanian declension, the source's tag and the table's row (docs/contracts/inflection/).
var cases = []struct{ tag, row, gram string }{
	{"nominative", "nominative", "nomn"}, {"genitive", "genitive", "gent"}, {"dative", "dative", "datv"},
	{"accusative", "accusative", "accs"}, {"instrumental", "instrumental", "ablt"}, {"locative", "locative", "loc2"},
	{"vocative", "vocative", "voct"},
}

// declensionTags are the only tags a declension form may carry; a form with another (comparative, definite,
// participle) belongs to no table this tool writes.
var declensionTags = []string{"nominative", "genitive", "dative", "accusative", "instrumental", "locative", "vocative",
	"singular", "plural", "masculine", "feminine", "neuter", "positive"}

// tablesOf is an entry's tables as attrs (declension, conjugation, comparison) and their forms with grammemes. A
// verb's conjugation comes from the lt-conj template's 35 forms in their fixed order, its participles and gerunds
// from its conjugation forms (participles.go: indexed, not written as a table); an adjective's declension from
// its template's positions (adjectives.go); another declension from the forms'
// tags (never a verb's: its forms with case tags are its participles'); a comparison from the forms tagged only
// comparative or superlative.
func tablesOf(e kEntry, pos string, st *wordStats) (map[string]string, []cell) {
	out := map[string]string{}
	var cells []cell
	if pos == "verb" {
		conj, cs := conjugation(e)
		if conj != nil {
			out["conjugation"] = marshalTable(conj)
			cells = append(cells, cs...)
			st.conjugations++
		}
		if ps := participles(e, strings.HasSuffix(plain(e.Word), "s"), cs); len(ps) > 0 {
			cells = append(cells, ps...)
			st.participles++
		}
	} else if decl, cs, ok := adjectiveDeclension(e); ok {
		if decl != nil {
			out["declension"] = marshalTable(decl)
			st.declensions++
		}
		cells = append(cells, cs...)
	} else if decl, cs := declension(e, pos); decl != nil {
		out["declension"] = marshalTable(decl)
		cells = append(cells, cs...)
		st.declensions++
	}
	if comp, cs := comparison(e); comp != nil {
		out["comparison"] = marshalTable(comp)
		cells = append(cells, cs...)
		st.comparisons++
	}
	if len(out) == 0 {
		return nil, cells
	}
	return out, cells
}

func marshalTable(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err) // maps of strings always marshal
	}
	return string(b)
}

// appendForm adds a cleaned form to a cell list once.
func appendForm(list []string, f string) []string {
	if f = accented(f); isWord(f) && !slices.Contains(list, f) {
		list = append(list, f)
	}
	return list
}

// declension reads the case forms: a noun's columns singular and plural; an adjective's (or a pronoun's with
// genders) masculine, feminine, masculine-plural and feminine-plural. A column is written only with all seven cases
// (the vocative may be missing: a word without one keeps six).
//
// A personal pronoun's table (one without genders; šis, tas keep theirs) holds its whole paradigm (aš: aš, manęs … and mes, mūsų …; English Wiktionary gives the
// dual mudu the same table): only the columns whose nominative is the pronoun itself are kept, and only their forms
// are indexed.
func declension(e kEntry, pos string) (map[string]map[string][]string, []cell) {
	cols := map[string]map[string][]string{}
	var cells []cell
	gendered := false
	for _, f := range e.Forms {
		if hasTag(f.Tags, "masculine") && caseOf(f.Tags) != "" && !hasTag(f.Tags, "canonical") {
			gendered = true
			break
		}
	}
	for _, f := range e.Forms {
		if hasTag(f.Tags, "canonical") || f.Source == "conjugation" || slices.ContainsFunc(f.Tags, func(t string) bool { return !slices.Contains(declensionTags, t) }) {
			continue
		}
		c := caseOf(f.Tags)
		if c == "" {
			continue
		}
		number := "singular"
		if hasTag(f.Tags, "plural") {
			number = "plural"
		} else if !hasTag(f.Tags, "singular") {
			continue
		}
		col := number
		gram := []string{}
		if gendered {
			switch {
			case hasTag(f.Tags, "masculine"):
				col = "masculine"
				gram = append(gram, "masc")
			case hasTag(f.Tags, "feminine"):
				col = "feminine"
				gram = append(gram, "femn")
			default:
				continue
			}
			if number == "plural" {
				col += "-plural"
			}
		}
		if cols[col] == nil {
			cols[col] = map[string][]string{}
		}
		form := accented(f.Form)
		if !isWord(form) || slices.ContainsFunc(cells, func(x cell) bool { return x.form == form && x.col == col && x.row == c }) {
			continue
		}
		gram = append([]string{caseGram(c)}, append(gram, map[string]string{"singular": "sing", "plural": "plur"}[number])...)
		cells = append(cells, cell{form: form, tags: gram, col: col, row: c})
		// An adjective's table holds its first (indefinite) form; the source lists the definite (pronominal)
		// form after it with the same tags (geras: gerà, geróji). The form index keeps both.
		if !gendered || len(cols[col][c]) == 0 {
			cols[col][c] = append(cols[col][c], form)
		}
	}
	for k, col := range cols {
		n := 0
		for _, cs := range cases {
			if len(col[cs.row]) > 0 {
				n++
			}
		}
		if n < 6 || (n == 6 && len(col["vocative"]) > 0) {
			delete(cols, k)
		}
	}
	if pos == "pronoun" && !gendered {
		word := plain(e.Word)
		for k, col := range cols {
			if !slices.ContainsFunc(col["nominative"], func(f string) bool { return plain(f) == word }) {
				delete(cols, k)
			}
		}
		cells = slices.DeleteFunc(cells, func(c cell) bool { return cols[c.col] == nil })
	}
	if len(cols) == 0 {
		return nil, nil
	}
	// The cells of a column dropped for a missing case still index their forms.
	return cols, cells
}

func caseOf(tags []string) string {
	for _, c := range cases {
		if hasTag(tags, c.tag) {
			return c.row
		}
	}
	return ""
}

func caseGram(row string) string {
	for _, c := range cases {
		if c.row == row {
			return c.gram
		}
	}
	return ""
}

// The tenses of the lt-conj template's 35 forms: six persons each for the present, past, past frequentative,
// future and conditional, then five of the imperative (2s, 3s, 1p, 2p, 3p; the 3s is the te- form).
var conjTenses = []struct{ tense, gram string }{
	{"present", "pres"}, {"past", "past"}, {"past-frequentative", "freq"}, {"future", "futr"}, {"conditional", "cond"},
}

var persons = []struct{ slot, per, num string }{
	{"1s", "1per", "sing"}, {"2s", "2per", "sing"}, {"3s", "3per", "sing"},
	{"1p", "1per", "plur"}, {"2p", "2per", "plur"}, {"3p", "3per", "plur"},
}

// conjugation reads the lt-conj template: a tense only with all six persons; the imperative with the persons given.
func conjugation(e kEntry) (map[string]any, []cell) {
	var t *kTemplate
	for i := range e.InflectionTemplates {
		if e.InflectionTemplates[i].Name == "lt-conj" {
			t = &e.InflectionTemplates[i]
			break
		}
	}
	if t == nil {
		t = conjugationForms(e)
	}
	if t == nil {
		return nil, nil
	}
	forms := func(n int) []string {
		var out []string
		for _, f := range strings.Split(t.arg(strconv.Itoa(n)), "\n") {
			out = appendForm(out, strings.TrimSpace(f))
		}
		return out
	}
	out := map[string]any{}
	var cells []cell
	for ti, tn := range conjTenses {
		slots := map[string][]string{}
		var cs []cell
		for pi, p := range persons {
			fs := forms(ti*6 + pi + 1)
			if len(fs) == 0 {
				break
			}
			slots[p.slot] = fs
			for _, f := range fs {
				cs = append(cs, cell{form: f, tags: []string{tn.gram, p.per, p.num}})
			}
		}
		if len(slots) == 6 {
			out[tn.tense] = slots
			cells = append(cells, cs...)
		}
	}
	imp := map[string][]string{}
	for i, p := range persons[1:] {
		if fs := forms(31 + i); len(fs) > 0 {
			imp[p.slot] = fs
			for _, f := range fs {
				cells = append(cells, cell{form: f, tags: []string{"impr", p.per, p.num}})
			}
		}
	}
	if len(imp) > 0 {
		out["imperative"] = imp
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, cells
}

// comparison reads the forms tagged only comparative or superlative (an adverb's labiau, labiausiai).
func comparison(e kEntry) (map[string][]string, []cell) {
	out := map[string][]string{}
	var cells []cell
	for _, f := range e.Forms {
		if len(f.Tags) != 1 {
			continue
		}
		k := f.Tags[0]
		if k != "comparative" && k != "superlative" {
			continue
		}
		before := len(out[k])
		out[k] = appendForm(out[k], f.Form)
		if len(out[k]) > before {
			cells = append(cells, cell{form: out[k][len(out[k])-1], tags: []string{map[string]string{"comparative": "COMP", "superlative": "Supr"}[k]}})
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, cells
}

// conjugationForms is the conjugation of a verb whose page writes its table by hand (būti, pūsti): the extract lists
// its 36 cells in the lt-conj order, with the imperative's 1st person singular (a dash) before the other five; they
// are returned as an lt-conj template. nil unless there are exactly 36 (rišti's table misses one, so its cells cannot
// be placed).
func conjugationForms(e kEntry) *kTemplate {
	var fs []string
	for _, f := range e.Forms {
		if f.Source == "conjugation" && hasTag(f.Tags, "error-unrecognized-form") {
			fs = append(fs, f.Form)
		}
	}
	if len(fs) != 36 {
		return nil
	}
	fs = slices.Delete(fs, 30, 31)
	t := &kTemplate{Name: "lt-conj", Args: map[string]any{}}
	for i, f := range fs {
		t.Args[strconv.Itoa(i+1)] = f
	}
	return t
}

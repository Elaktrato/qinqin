package main

import (
	"encoding/json"
	"strings"
)

// The inflection tables and the grammar of a word, kept as entry attrs of
// ru-words (docs/contracts/inflection/: tables.json for declension,
// conjugation and comparison, grammar.json for grammar). Every attr is a
// JSON object in a string; keys are sorted (Go's JSON), forms in the
// export's order.

// The six cases, in table order, and the export's column suffixes.
var cases = []struct{ name, suffix string }{
	{"nominative", "nom"}, {"genitive", "gen"}, {"dative", "dat"},
	{"accusative", "acc"}, {"instrumental", "inst"}, {"prepositional", "prep"},
}

// The columns of an adjective's declension (and of a verb's past tense):
// the three genders of the singular and the plural.
var genderColumns = []struct{ name, suffix string }{
	{"masculine", "m"}, {"feminine", "f"}, {"neuter", "n"}, {"plural", "pl"},
}

// The persons of a present or future tense and the export's columns.
var persons = []struct{ name, column string }{
	{"1s", "presfut_sg1"}, {"2s", "presfut_sg2"}, {"3s", "presfut_sg3"},
	{"1p", "presfut_pl1"}, {"2p", "presfut_pl2"}, {"3p", "presfut_pl3"},
}

// tableStats counts the tables and the forms left out.
type tableStats struct {
	declensions, conjugations, comparisons int
	rareForms                              int // forms the export marks with * (rare or doubtful), left out
	badForms                               int // forms that are not Russian letters (notes, Latin look-alikes), left out
	badExamples                            []string
	partialColumns                         int // columns or tenses left out because a cell is empty
}

// forms reads one cell: forms separated by commas, semicolons or slashes, each
// cleaned (cleanForm) and converted to U+0301 stress marks; rare (*) and
// malformed forms are left out and counted.
func forms(cell string, ts *tableStats, ss *stressStats) []string {
	var out []string
	for _, part := range strings.FieldsFunc(cell, func(r rune) bool { return r == ',' || r == ';' || r == '/' }) {
		part = strings.TrimSpace(part)
		if part == "" || part == "—" || part == "-" {
			continue
		}
		if strings.HasPrefix(part, "*") {
			ts.rareForms++
			continue
		}
		clean, ok := cleanForm(part)
		if !ok {
			ts.badForms++
			if len(ts.badExamples) < 20 {
				ts.badExamples = append(ts.badExamples, part)
			}
			continue
		}
		f := stressed(clean, ss)
		if !contains(out, f) {
			out = append(out, f)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// column reads the six cases of one column (prefix + case suffix, or case
// suffix + suffix for the adjective's columns); nil unless every case has a
// form.
func column(r row, name func(c string) string, ts *tableStats, ss *stressStats) map[string][]string {
	col := map[string][]string{}
	for _, c := range cases {
		f := forms(r.get(name(c.suffix)), ts, ss)
		if len(f) == 0 {
			continue
		}
		col[c.name] = f
	}
	switch len(col) {
	case len(cases):
		return col
	case 0:
		return nil
	}
	ts.partialColumns++
	return nil
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err) // maps of strings always marshal
	}
	return string(b)
}

// nounDeclension: the singular and plural columns (sg_nom … pl_prep), each
// only when all six cases have a form; "" without either. An indeclinable
// noun has none.
func nounDeclension(r row, ts *tableStats, ss *stressStats) string {
	if r.get("indeclinable") == "1" {
		return ""
	}
	d := map[string]map[string][]string{}
	if c := column(r, func(s string) string { return "sg_" + s }, ts, ss); c != nil {
		d["singular"] = c
	}
	if c := column(r, func(s string) string { return "pl_" + s }, ts, ss); c != nil {
		d["plural"] = c
	}
	if len(d) == 0 {
		return ""
	}
	ts.declensions++
	return encode(d)
}

// adjectiveDeclension: the masculine, feminine, neuter and plural columns
// (decl_m_nom …), each only when all six cases have a form, and each
// column's short form (short_m …) as its row "short", also when the column
// has no cases. The masculine and plural accusative give the inanimate
// form, then the animate one, as the export does.
func adjectiveDeclension(r row, ts *tableStats, ss *stressStats) string {
	d := map[string]map[string][]string{}
	for _, g := range genderColumns {
		c := column(r, func(s string) string { return "decl_" + g.suffix + "_" + s }, ts, ss)
		if short := forms(r.get("short_"+g.suffix), ts, ss); len(short) > 0 {
			if c == nil {
				c = map[string][]string{}
			}
			c["short"] = short
		}
		if c != nil {
			d[g.name] = c
		}
	}
	if len(d) == 0 {
		return ""
	}
	ts.declensions++
	return encode(d)
}

// comparison: an adjective's comparative and superlative forms.
func comparison(r row, ts *tableStats, ss *stressStats) string {
	m := map[string][]string{}
	if f := forms(r.get("comparative"), ts, ss); len(f) > 0 {
		m["comparative"] = f
	}
	if f := forms(r.get("superlative"), ts, ss); len(f) > 0 {
		m["superlative"] = f
	}
	if len(m) == 0 {
		return ""
	}
	ts.comparisons++
	return encode(m)
}

// conjugation: a verb's present (an imperfective or two-aspect verb) or
// simple future (a perfective verb) by person, only with all six persons;
// its past by gender and number (masculine, feminine, neuter, plural), only
// with all four; its imperative (2s, 2p).
func conjugation(r row, aspect string, ts *tableStats, ss *stressStats) string {
	c := map[string]map[string][]string{}
	tense := map[string][]string{}
	for _, p := range persons {
		if f := forms(r.get(p.column), ts, ss); len(f) > 0 {
			tense[p.name] = f
		}
	}
	switch {
	case len(tense) == len(persons) && aspect == "perfective":
		c["future"] = tense
	case len(tense) == len(persons):
		c["present"] = tense
	case len(tense) > 0:
		ts.partialColumns++
	}
	past := map[string][]string{}
	for _, g := range genderColumns {
		if f := forms(r.get("past_"+g.suffix), ts, ss); len(f) > 0 {
			past[g.name] = f
		}
	}
	switch {
	case len(past) == len(genderColumns):
		c["past"] = past
	case len(past) > 0:
		ts.partialColumns++
	}
	imp := map[string][]string{}
	if f := forms(r.get("imperative_sg"), ts, ss); len(f) > 0 {
		imp["2s"] = f
	}
	if f := forms(r.get("imperative_pl"), ts, ss); len(f) > 0 {
		imp["2p"] = f
	}
	if len(imp) > 0 {
		c["imperative"] = imp
	}
	if len(c) == 0 {
		return ""
	}
	ts.conjugations++
	return encode(c)
}

// grammar is the grammar attr of a word (docs/contracts/inflection/grammar.json).
type grammar struct {
	POS            string   `json:"pos"`
	Gender         string   `json:"gender,omitempty"`
	Animate        *bool    `json:"animate,omitempty"`
	Indeclinable   bool     `json:"indeclinable,omitempty"`
	Number         string   `json:"number,omitempty"`
	Aspect         string   `json:"aspect,omitempty"`
	AspectPartners []string `json:"aspectPartners,omitempty"`
	GenderPartners []string `json:"genderPartners,omitempty"`
}

// The export's values and the attr's.
var (
	genders = map[string]string{"m": "m", "f": "f", "n": "n", "both": "common"}
	aspects = map[string]string{"imperfective": "imperfective", "perfective": "perfective", "both": "biaspectual"}
)

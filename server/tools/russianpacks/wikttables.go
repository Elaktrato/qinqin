package main

import (
	"slices"
	"strings"
)

// The grammar and tables of a Wiktionary lemma, in ru-words' shapes
// (tables.go, docs/contracts/inflection/). Wiktionary's forms carry English
// tags in both editions (nominative, singular, first-person, past, short-form,
// …); a form is a table cell when its tags name exactly one cell. Only
// single-word forms are tabled (the imperfective future бу́ду говори́ть and
// the analytic comparative бо́лее … are not), and no participle, as for
// ru-words.

// wiktGrammar reads a lemma's grammar and tables.
func wiktGrammar(e kEntry, pos string, ss *stressStats) (grammar, map[string]string) {
	g := grammar{POS: pos}
	// The entry's tags and the canonical forms' (English Wiktionary puts
	// gender, animacy and aspect on the canonical form).
	tags := slices.Clone(e.Tags)
	for _, f := range e.Forms {
		if slices.Contains(f.Tags, "canonical") {
			tags = append(tags, f.Tags...)
		}
	}
	has := func(t string) bool { return slices.Contains(tags, t) }
	tables := map[string]string{}
	var ts tableStats
	cells := tableForms(e, ss)
	switch pos {
	case posNoun:
		m, f, n := has("masculine"), has("feminine"), has("neuter")
		switch {
		case m && f && !n:
			g.Gender = "common"
		case m && !f && !n:
			g.Gender = "m"
		case f && !m && !n:
			g.Gender = "f"
		case n && !m && !f:
			g.Gender = "n"
		}
		switch a, i := has("animate"), has("inanimate"); {
		case a && !i:
			t := true
			g.Animate = &t
		case i && !a:
			f := false
			g.Animate = &f
		}
		g.Indeclinable = has("indeclinable")
		switch {
		case has("plural-only"):
			g.Number = "plural-only"
		case has("singular-only"):
			g.Number = "singular-only"
		}
		if !g.Indeclinable {
			d := map[string]map[string][]string{}
			for _, num := range []string{"singular", "plural"} {
				if c := wiktColumn(cells, []string{num}, nil, &ts); c != nil {
					d[num] = c
				}
			}
			if len(d) > 0 {
				tables["declension"] = encode(d)
			}
			if g.Animate == nil {
				g.Animate = animacy(d)
			}
		}
	case posVerb:
		switch p, i := has("perfective"), has("imperfective"); {
		case p && i:
			g.Aspect = "biaspectual"
		case p:
			g.Aspect = "perfective"
		case i:
			g.Aspect = "imperfective"
		}
		g.AspectPartners = aspectPartners(e, g.Aspect, ss)
		if c := wiktConjugation(cells, g.Aspect); c != "" {
			tables["conjugation"] = c
		}
	case posAdjective:
		d := map[string]map[string][]string{}
		for _, col := range genderColumns {
			var c map[string][]string
			if col.name == "plural" {
				c = wiktColumn(cells, []string{"plural"}, nil, &ts)
			} else {
				c = wiktColumn(cells, []string{col.name}, []string{"plural"}, &ts)
			}
			if short := cellForms(cells, []string{"short-form", col.name}, otherColumns(col.name)); len(short) > 0 {
				if c == nil {
					c = map[string][]string{}
				}
				c["short"] = short
			}
			if c != nil {
				d[col.name] = c
			}
		}
		if len(d) > 0 {
			tables["declension"] = encode(d)
		}
		cmp := map[string][]string{}
		for _, k := range []string{"comparative", "superlative"} {
			if f := cellForms(cells, []string{k}, nil); len(f) > 0 {
				cmp[k] = f
			}
		}
		if len(cmp) > 0 {
			tables["comparison"] = encode(cmp)
		}
	}
	return g, tables
}

// otherColumns: the tags of the other columns (a short form of one column
// carries none of them).
func otherColumns(col string) []string {
	var out []string
	for _, c := range genderColumns {
		if c.name != col {
			out = append(out, c.name)
		}
	}
	return out
}

// cell is one single-word form of a table with its tags.
type cell struct {
	form string
	tags []string
}

// notCell are tags that keep a form out of every table.
var notCell = []string{"canonical", "romanization", "table-tags", "inflection-template", "class", "participle", "adverbial", "passive", "rare", "obsolete", "archaic", "dated"}

// tableForms: the lemma's forms that may be table cells, converted.
func tableForms(e kEntry, ss *stressStats) []cell {
	var out []cell
	for _, f := range e.Forms {
		if len(f.Tags) == 0 || slices.ContainsFunc(f.Tags, func(t string) bool { return slices.Contains(notCell, t) }) {
			continue
		}
		s, ok := wiktForm(f.Form, ss)
		if !ok || strings.Contains(s, " ") {
			continue
		}
		out = append(out, cell{s, f.Tags})
	}
	return out
}

// cellForms: the forms whose tags hold every tag of want and none of
// without, in the extract's order, each once. An accusative's inanimate
// form comes before its animate one, as the export writes them.
func cellForms(cells []cell, want, without []string) []string {
	var inanimate, other []string
	for _, c := range cells {
		if !containsAll(c.tags, want) || slices.ContainsFunc(without, func(t string) bool { return slices.Contains(c.tags, t) }) {
			continue
		}
		if slices.Contains(c.tags, "animate") {
			if !contains(other, c.form) {
				other = append(other, c.form)
			}
			continue
		}
		if !contains(inanimate, c.form) {
			inanimate = append(inanimate, c.form)
		}
	}
	for _, f := range other {
		if !contains(inanimate, f) {
			inanimate = append(inanimate, f)
		}
	}
	return inanimate
}

func containsAll(have, want []string) bool {
	for _, w := range want {
		if !slices.Contains(have, w) {
			return false
		}
	}
	return true
}

// wiktColumn: the six cases of one column, only when every case has a form
// (as tables.go's column).
func wiktColumn(cells []cell, want, without []string, ts *tableStats) map[string][]string {
	col := map[string][]string{}
	for _, c := range cases {
		without := append(slices.Clone(without), "short-form", "comparative", "superlative")
		if f := cellForms(cells, append(slices.Clone(want), c.name), without); len(f) > 0 {
			if c.name == "instrumental" {
				f = withoutLongInstrumental(f)
			}
			col[c.name] = f
		}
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

// animacy reads a noun's animacy from its own table when Wiktionary gives no
// tag (D20): the accusative plural is the genitive (animate) or the
// nominative (inanimate); without a plural, a masculine singular's the same.
// nil when the table does not tell.
func animacy(d map[string]map[string][]string) *bool {
	for _, num := range []string{"plural", "singular"} {
		c := d[num]
		if c == nil {
			continue
		}
		acc, nom, gen := c["accusative"], c["nominative"], c["genitive"]
		if len(acc) != 1 || slices.Equal(nom, gen) {
			continue
		}
		switch {
		case slices.Equal(acc, gen):
			t := true
			return &t
		case slices.Equal(acc, nom) && (num == "plural" || !strings.HasSuffix(plain(nom[0]), "а") && !strings.HasSuffix(plain(nom[0]), "я")):
			f := false
			return &f
		}
	}
	return nil
}

// withoutLongInstrumental leaves out the poetic instrumental in -ою/-ею
// where the cell has the -ой/-ей form (D23: the tables of one pack alike).
func withoutLongInstrumental(forms []string) []string {
	short := slices.ContainsFunc(forms, func(f string) bool {
		p := plain(f)
		return strings.HasSuffix(p, "ой") || strings.HasSuffix(p, "ей") || strings.HasSuffix(p, "ёй")
	})
	if !short {
		return forms
	}
	var out []string
	for _, f := range forms {
		if p := plain(f); !strings.HasSuffix(p, "ою") && !strings.HasSuffix(p, "ею") && !strings.HasSuffix(p, "ёю") {
			out = append(out, f)
		}
	}
	return out
}

// The person tags of a present or future tense.
var personTags = []struct {
	name string
	tags []string
}{
	{"1s", []string{"first-person", "singular"}}, {"2s", []string{"second-person", "singular"}}, {"3s", []string{"third-person", "singular"}},
	{"1p", []string{"first-person", "plural"}}, {"2p", []string{"second-person", "plural"}}, {"3p", []string{"third-person", "plural"}},
}

// wiktConjugation: the present (imperfective, biaspectual) or the simple
// future (perfective) by person with all six persons, the past by gender
// and number with all four, the imperative.
func wiktConjugation(cells []cell, aspect string) string {
	c := map[string]map[string][]string{}
	tense, name := "present", "present"
	if aspect == "perfective" {
		tense, name = "future", "future"
	}
	t := map[string][]string{}
	for _, p := range personTags {
		if f := cellForms(cells, append([]string{tense}, p.tags...), []string{"imperative"}); len(f) > 0 {
			t[p.name] = f
		}
	}
	if len(t) == len(personTags) {
		c[name] = t
	}
	past := map[string][]string{}
	for _, col := range genderColumns {
		want, without := []string{"past", col.name}, []string{"plural"}
		if col.name == "plural" {
			want, without = []string{"past", "plural"}, nil
		}
		if f := cellForms(cells, want, without); len(f) > 0 {
			past[col.name] = f
		}
	}
	if len(past) == len(genderColumns) {
		c["past"] = past
	}
	imp := map[string][]string{}
	if f := cellForms(cells, []string{"imperative", "singular"}, nil); len(f) > 0 {
		imp["2s"] = f
	}
	if f := cellForms(cells, []string{"imperative", "plural"}, nil); len(f) > 0 {
		imp["2p"] = f
	}
	if len(imp) > 0 {
		c["imperative"] = imp
	}
	if len(c) == 0 {
		return ""
	}
	return encode(c)
}

// aspectPartners: the head's forms tagged with the other aspect alone
// (English Wiktionary's "perfective сказа́ть" after an imperfective verb).
func aspectPartners(e kEntry, aspect string, ss *stressStats) []string {
	other := map[string]string{"imperfective": "perfective", "perfective": "imperfective"}[aspect]
	if other == "" {
		return nil
	}
	var out []string
	for _, f := range e.Forms {
		if f.Source != "" || len(f.Tags) != 1 || f.Tags[0] != other {
			continue
		}
		if s, ok := wiktForm(f.Form, ss); ok && !strings.Contains(s, " ") && !contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}

package main

import (
	"strconv"
	"strings"
)

// An adjective's declension templates give its forms by position, which tells the degrees and the definite
// (pronominal) forms apart; kaikki.org's tags do not (gerèsnis, the comparative, is tagged only masculine nominative
// singular). Each block lists, case by case (nominative … vocative), the masculine singular, masculine plural,
// feminine singular and feminine plural: 28 forms with the vocative, 24 without (the comparative and superlative).
type adjBlock struct {
	start, cases int    // the first argument and how many cases (7 or 6)
	degree       string // "", COMP or Supr
	definite     bool
}

// adjTemplates are the templates' blocks by name (lt-decl-adj and lt-decl-adj-po: positive, comparative,
// superlative, then the same three definite; lt-decl-adj-2: the positive; lt-decl-adj-nocomp: positive, the neuter, then definite).
var adjTemplates = map[string][]adjBlock{
	"lt-decl-adj": {{1, 7, "", false}, {29, 6, "COMP", false}, {53, 6, "Supr", false},
		{77, 7, "", true}, {105, 6, "COMP", true}, {129, 6, "Supr", true}},
	"lt-decl-adj-po":     {{1, 7, "", false}, {29, 6, "COMP", false}, {53, 6, "Supr", false}, {77, 7, "", true}, {105, 6, "COMP", true}, {129, 6, "Supr", true}},
	"lt-decl-adj-2":      {{1, 7, "", false}},
	"lt-decl-adj-nocomp": {{1, 7, "", false}, {30, 7, "", true}}, // 29: the neuter
}

// adjColumns are a block's four columns in argument order, with their grammemes.
var adjColumns = []struct{ col, gender, number string }{
	{"masculine", "masc", "sing"}, {"masculine-plural", "masc", "plur"},
	{"feminine", "femn", "sing"}, {"feminine-plural", "femn", "plur"},
}

// adjectiveDeclension reads an adjective's template: its table is the positive (indefinite) block, a column written
// only with all its cases; its cells index every block, the comparative and superlative with COMP and Supr. ok is
// false when the entry has no such template (the tags are read instead).
func adjectiveDeclension(e kEntry) (table map[string]map[string][]string, cells []cell, ok bool) {
	for _, t := range e.InflectionTemplates {
		blocks, known := adjTemplates[t.Name]
		if !known {
			continue
		}
		table = map[string]map[string][]string{}
		for bi, b := range blocks {
			for ci := 0; ci < b.cases; ci++ {
				for k, c := range adjColumns {
					arg := t.arg(strconv.Itoa(b.start + ci*4 + k))
					var forms []string
					for _, f := range strings.Split(arg, "\n") {
						forms = appendForm(forms, strings.TrimSpace(f))
					}
					tags := []string{}
					if b.degree != "" {
						tags = append(tags, b.degree)
					}
					tags = append(tags, cases[ci].gram, c.gender, c.number)
					for _, f := range forms {
						cells = append(cells, cell{form: f, tags: tags})
					}
					if bi == 0 && len(forms) > 0 {
						if table[c.col] == nil {
							table[c.col] = map[string][]string{}
						}
						table[c.col][cases[ci].row] = forms
					}
				}
			}
		}
		for k, col := range table {
			if len(col) < 6 || (len(col) == 6 && len(col["vocative"]) > 0) {
				delete(table, k)
			}
		}
		if len(table) == 0 {
			table = nil
		}
		return table, cells, true
	}
	return nil, nil, false
}

package main

import (
	"fmt"
	"os"
	"slices"
	"strings"

	"qinqin/internal/lemma"
)

// The clitic split (#741; P5a.1, P5a.2): a listed form written with hyphens that is no word of pt-words is a verb
// with clitic pronouns after it (enclisis: deixa-me, fazê-lo, sentemo-nos) or inside its future or conditional
// (mesoclisis: dar-lhe-ei, far-se-ia). Its count goes to the verb form the pt-lemma pack's rules take it back to
// (plugins/data/pt-lemma/rules.json, docs/contracts/lemma/README.md "Portuguese clitics"): the rules the Reader and
// the lookups use, so a form counts for the verb a learner is shown. A quarter of the list's lines (2% of its running
// words, deixa-me alone 52,829) are such forms.

// readRules reads the pt-lemma rule table; none for no path (Spanish: es-forms indexes the forms with pronouns).
func readRules(path string) (*lemma.Table, error) {
	if path == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	tb, err := lemma.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if tb.Language != lg.code {
		return nil, fmt.Errorf("%s: a rule table of %q, not of %s", path, tb.Language, lg.name)
	}
	return tb, nil
}

// cliticHosts returns the verb forms the rules take a hyphenated form back to, in the rules' order (the likelier
// first), each once: the candidates of a class of the dictionary (a verb), not of an intermediate form. Nil for a
// form without a hyphen or no rule reads (bem-vindo).
func cliticHosts(tb *lemma.Table, form string) []string {
	if tb == nil || !strings.Contains(form, "-") {
		return nil
	}
	var out []string
	for _, c := range tb.Deinflect(form) {
		cl := tb.Classes[c.Class]
		if !cl.Any && len(cl.Tags) == 0 && len(cl.Prefixes) == 0 {
			continue
		}
		if !slices.Contains(out, c.Form) {
			out = append(out, c.Form)
		}
	}
	return out
}

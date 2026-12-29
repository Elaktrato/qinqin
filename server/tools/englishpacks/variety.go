package main

import (
	"slices"
	"strings"
)

// usOnly: every sense is labelled for North America and none for Britain (sidewalk, apartment's "flat" sense alone is
// not enough: the word has others). A region beside "formal" names the register there, not a word only America
// uses: "(generally formal in US, Canada)" good evening and good afternoon are everyday British greetings. Wiktionary
// tags those senses only "Canada" and keeps "formal in US" in the gloss's label, so the label is read too.
func usOnly(ss []enSense) bool {
	for _, s := range ss {
		if !hasAny(s.tags, usTags) || hasAny(s.tags, ukTags) || slices.Contains(s.tags, "formal") || formalLabel(s.gloss) {
			return false
		}
	}
	return len(ss) > 0
}

// formalLabel: the gloss opens with a label in brackets that names a formal register ("(generally formal in US,
// Canada) Used as a greeting ...").
func formalLabel(gloss string) bool {
	if !strings.HasPrefix(gloss, "(") {
		return false
	}
	label, _, ok := strings.Cut(gloss[1:], ")")
	if !ok {
		return false
	}
	// A whole word: "informal" (howdy, math) is no register that Britain shares.
	words := strings.FieldsFunc(label, func(r rune) bool { return r == ' ' || r == ',' || r == ';' })
	return slices.Contains(words, "formal")
}

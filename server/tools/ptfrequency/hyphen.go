package main

import "strings"

// The hyphen split (French): a listed form written with hyphens that is no word of fr-words is a verb with its
// subject or object pronouns after it (est-ce, avez-vous, laisse-moi, dis-lui, a-t-il, va-t'en) or another run of
// words joined by hyphens. Each piece counts for its own words, as the Reader reads them (lookup's hyphen pieces):
// the verb for the verb, the pronoun for the pronoun, each whatever the other's evidence (listedForm.pieces); the t that joins a-t-il is no word and takes no count. A form
// with a piece that is no word (jean-claude) counts for nothing.

// hyphenPieces returns the words of every piece of a hyphenated form, each once, or nil when the language has no
// hyphen split, the form has no hyphen or a piece is no word.
func (ix *index) hyphenPieces(form string, sp spellings) []int {
	if !lg.hyphenPieces || !strings.Contains(form, "-") {
		return nil
	}
	var out []int
	seen := map[int]bool{}
	for _, p := range strings.Split(form, "-") {
		if p == "t" || p == "t'" {
			continue
		}
		ws, _ := ix.resolve(p, sp)
		if len(ws) == 0 {
			return nil
		}
		for _, w := range ws {
			if !seen[w] {
				seen[w] = true
				out = append(out, w)
			}
		}
	}
	return out
}

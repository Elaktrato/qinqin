package main

import (
	"slices"
	"strings"
)

// The hyphen split (French): a listed form written with hyphens that is no word of fr-words is a verb with its
// subject or object pronouns after it (est-ce, avez-vous, laisse-moi, dis-lui, mange-t-il, va-t'en) or another run of
// words joined by hyphens. Each piece counts for its own words, as the Reader reads them (lookup's hyphen pieces):
// the verb for the verb, the pronoun for the pronoun. The evidence rule holds within a piece (excuse-moi counts for
// excuser, not for the noun excuse beside it), not across pieces (listedForm.groups). When a pronoun follows the
// first piece, that piece counts for its verbs when it has any, whatever spellings.tsv says of the piece alone
// (aide-moi is aider's, though a lone aide is the noun's), and the pronouns after it for their pronouns (dis-le: le the
// pronoun, not the article). The t that joins mange-t-il is no word and takes no count (the t' of va-t'en is te, a
// word). A form with a piece that is no word (jean-claude) counts for nothing.

// hyphenGroups returns the words of each piece of a hyphenated form, or nil when the language has no hyphen split,
// the form has no hyphen or a piece is no word.
func (ix *index) hyphenGroups(form string, sp spellings) [][]int {
	if !lg.hyphenPieces || !strings.Contains(form, "-") {
		return nil
	}
	var pieces []string
	for _, p := range strings.Split(form, "-") {
		if p != "t" {
			pieces = append(pieces, p)
		}
	}
	// A verb and the pronouns after it: the pronoun comes right after the verb (garde-à-vous is no verb's).
	verbPronoun := len(pieces) > 1 && hyphenPronouns[pieces[1]]
	isPronoun := func(i int) bool { return ix.words[i].pos == "pronoun" }
	var out [][]int
	for n, p := range pieces {
		ws, _ := ix.resolve(p, sp)
		switch {
		case n == 0 && verbPronoun:
			if all, _ := ix.resolve(p, spellings{}); slices.ContainsFunc(all, ix.isVerb) {
				ws = slices.DeleteFunc(all, func(i int) bool { return !ix.isVerb(i) })
			}
		case n > 0 && verbPronoun && hyphenPronouns[p] && slices.ContainsFunc(ws, isPronoun):
			ws = slices.DeleteFunc(ws, func(i int) bool { return !isPronoun(i) }) // dis-le: the pronoun, not the article
		}
		if len(ws) == 0 {
			return nil
		}
		out = append(out, ws)
	}
	return out
}

// hyphenPieces returns the words of every piece of a hyphenated form, each once (hyphenGroups).
func (ix *index) hyphenPieces(form string, sp spellings) []int {
	var out []int
	for _, g := range ix.hyphenGroups(form, sp) {
		for _, w := range g {
			if !slices.Contains(out, w) {
				out = append(out, w)
			}
		}
	}
	return out
}

// hyphenPronouns are the pronouns a hyphen joins to a verb before them (avez-vous, laisse-moi, va-t'en); a first piece
// takes its verbs only before one of them (nuit-là is the night's, not nuire's).
var hyphenPronouns = map[string]bool{
	"je": true, "tu": true, "il": true, "elle": true, "on": true, "nous": true, "vous": true, "ils": true, "elles": true,
	"le": true, "la": true, "les": true, "lui": true, "leur": true, "moi": true, "toi": true, "y": true, "en": true,
	"ce": true, "te": true, "t'": true, "m'": true,
}

func (ix *index) isVerb(i int) bool { return ix.words[i].pos == "verb" }

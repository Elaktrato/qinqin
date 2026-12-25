package main

import (
	"slices"
	"strings"
	"testing"
)

// TestFrenchPieces: an elided word keeps its apostrophe (l', qu'), an elided word and the next that are one headword
// together stay one word (aujourd'hui, quelqu'un), a hyphenated word that is no headword is read by its pieces without
// the t between a verb and its pronoun (dit-il, a-t-il, va-t'en), and a hyphenated headword stays whole (peut-être).
func TestFrenchPieces(t *testing.T) {
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, language: "fr"}
	for _, w := range []string{"aujourd'hui", "quelqu'un", "peut-être", "l'", "homme", "il", "dit", "a", "va", "en"} {
		words.headwords[strings.ToLower(w)] = []formRow{{form: w, lemma: w, pos: "noun"}}
	}
	read := func(s string) []string {
		var out []string
		for _, w := range joinPieces(splitWords(s, frenchLang), frenchLang, words) {
			out = append(out, w.text)
		}
		return out
	}
	for text, want := range map[string][]string{
		"L'homme qu'il voit.":           {"L'", "homme", "qu'", "il", "voit"},
		"Aujourd'hui, quelqu'un vient.": {"Aujourd'hui", "quelqu'un", "vient"},
		"« Oui », dit-il.":              {"Oui", "dit", "il"},
		"Y a-t-il du pain ?":            {"Y", "a", "il", "du", "pain"},
		"Va-t'en !":                     {"Va", "en"},
		"C'est peut-être vrai.":         {"C'", "est", "peut-être", "vrai"},
	} {
		if got := read(text); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
	// The first piece keeps the start of the sentence: Dit-il… starts it, il does not.
	toks := joinPieces(splitWords("Dit-il vrai ?", frenchLang), frenchLang, words)
	if !toks[0].start || !toks[0].initial || toks[1].start || toks[1].initial {
		t.Errorf("Dit-il: start/initial %v %v / %v %v", toks[0].start, toks[0].initial, toks[1].start, toks[1].initial)
	}
	// Italian has no pieces: dell'acqua and a hyphenated word pass unchanged.
	if got := joinPieces(splitWords("dell'acqua e-mail", italianLang), italianLang, words); len(got) != 3 {
		t.Errorf("Italian: %+v", got)
	}
}

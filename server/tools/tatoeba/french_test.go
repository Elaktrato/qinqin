package main

import (
	"slices"
	"strings"
	"testing"
)

// TestFrenchPieces: an elided word keeps its apostrophe (l', qu'), an elided word and the next that are one headword
// together stay one word (aujourd'hui, quelqu'un), a hyphenated word that is no headword is read by its pieces without
// the t between a verb and its pronoun (dit-il, a-t-il, va-t'en), and a hyphenated headword (peut-être) or a form of
// one (grands-mères) stays whole.
func TestFrenchPieces(t *testing.T) {
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, language: "fr"}
	words.joined = map[string]bool{"grands-mères": true}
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
		"Mes grands-mères dansent.":     {"Mes", "grands-mères", "dansent"},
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

// TestFrenchTexts: every edit that makes the French ATTRIBUTION.md out of the Italian one still matches, and neither
// the attribution nor the notice speaks of Italian.
func TestFrenchTexts(t *testing.T) {
	for i := 0; i < len(frAttributionEdits); i += 2 {
		if !strings.Contains(itAttributionText, frAttributionEdits[i]) {
			t.Errorf("the Italian attribution no longer has %q", frAttributionEdits[i])
		}
	}
	notice := frNotice(FiledPack{PackID: "fr-sentences-tatoeba-en", Translation: "eng"}, "2026-12-25", 5)
	for _, text := range []string{frAttributionText, notice} {
		for _, bad := range []string{"Italian", "skip-it", "dell'", "it-words"} {
			if strings.Contains(text, bad) {
				t.Errorf("French text has %q", bad)
			}
		}
	}
}

package main

import (
	"slices"
	"strings"
	"testing"
)

// TestFrenchPieces: an elided word keeps its apostrophe (l', qu'), an elided word and the next that are one headword
// together stay one word (aujourd'hui, quelqu'un), a hyphenated word that is no headword is read by its pieces without
// the t between a verb and its pronoun (dit-il, mange-t-il; va-t'en keeps t', the pronoun), and a hyphenated headword (peut-être) or a form of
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
		"Va-t'en !":                     {"Va", "t'", "en"},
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

// TestFrenchLinks: the French rules file the auxiliaries under the verb, not under the regional pronoun a, the noun a,
// the adjective est (eastern) or the noun été (summer) written alike (preferLemmas), and a form of a standard word
// and of another spelling of it under the standard word (standardFirst: connais is connaître's, not connaitre's); une is the article's, monde the noun's, minutes
// minute's (a noun before a verb), parents the noun's, the infinitive dire the verb's
// (verbHeadwordFirst), saurais savoir's, not the rare saurer's (rareLemmas), and laisse before -moi the verb's
// (verbFirst).
func TestFrenchLinks(t *testing.T) {
	rr, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, language: "fr"}
	add := func(written, pos, variety, spelling string) {
		words.byLemma[written+"\t"+pos] = append(words.byLemma[written+"\t"+pos], entryWord{key: written + "|" + pos, written: written, pos: pos, variety: variety, spelling: spelling})
		words.headwords[strings.ToLower(written)] = append(words.headwords[strings.ToLower(written)], formRow{form: written, lemma: written, pos: pos})
	}
	add("avoir", "verb", "", "")
	add("a", "pronoun", "regional", "elle")
	add("a", "noun", "", "")
	add("être", "verb", "", "")
	add("est", "adjective", "", "")
	add("été", "noun", "", "")
	add("connaître", "verb", "", "")
	add("connaitre", "verb", "", "connaître")
	add("tu", "pronoun", "", "")
	add("il", "pronoun", "", "")
	add("un", "article", "", "")
	add("une", "noun", "", "")
	add("monde", "noun", "", "")
	add("monde", "adjective", "", "")
	add("minute", "noun", "", "")
	add("minuter", "verb", "", "")
	add("parent", "noun", "", "")
	add("parent", "adjective", "", "")
	add("dire", "verb", "", "")
	add("dire", "noun", "", "")
	add("savoir", "verb", "", "")
	add("saurer", "verb", "", "")
	add("laisser", "verb", "", "")
	add("laisse", "noun", "", "")
	add("moi", "pronoun", "", "")
	forms := &formIndex{byKey: map[string][]formRow{
		"a":       {{form: "a", lemma: "avoir", pos: "verb"}},
		"est":     {{form: "est", lemma: "être", pos: "verb"}},
		"été":     {{form: "été", lemma: "être", pos: "verb"}},
		"connais": {{form: "connais", lemma: "connaître", pos: "verb"}, {form: "connais", lemma: "connaitre", pos: "verb"}},
		"une":     {{form: "une", lemma: "un", pos: "article"}},
		"saurais": {{form: "saurais", lemma: "savoir", pos: "verb"}, {form: "saurais", lemma: "saurer", pos: "verb"}},
		"laisse":  {{form: "laisse", lemma: "laisser", pos: "verb"}},
		"minutes": {{form: "minutes", lemma: "minute", pos: "noun"}, {form: "minutes", lemma: "minuter", pos: "verb"}},
		"parents": {{form: "parents", lemma: "parent", pos: "noun"}, {form: "parents", lemma: "parent", pos: "adjective"}},
	}}
	l := &wordLinker{forms: forms, words: words, names: newNameCounts(), rules: rr.French, skip: map[string]bool{}, headwords: true, held: map[string]bool{}}
	for text, want := range map[string][]string{
		"Il a été là.":    {"il|pronoun", "avoir|verb", "être|verb"},
		"Il est connu.":   {"il|pronoun", "être|verb"},
		"Tu connais Ana.": {"tu|pronoun", "connaître|verb"},
		"Une monde.":      {"un|article", "monde|noun"},
		"Tu minutes.":     {"tu|pronoun", "minute|noun"},
		"Il parents.":     {"il|pronoun", "parent|noun"},
		"Il dire.":        {"il|pronoun", "dire|verb"},
		"Tu saurais.":     {"tu|pronoun", "savoir|verb"},
		"Laisse-moi.":     {"laisser|verb", "moi|pronoun"},
	} {
		toks := joinPieces(splitWords(text, frenchLang), frenchLang, words)
		for i, w := range want {
			if got, _, _ := l.link(toks, i); got.key != w {
				t.Errorf("%q word %d (%s): %q, want %q", text, i, toks[i].text, got.key, w)
			}
		}
	}
}

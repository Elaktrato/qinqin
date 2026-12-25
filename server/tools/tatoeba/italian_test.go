package main

import (
	"io"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const itFixture = "testdata/italian"

// buildItFixture is an italian run over the hand-made fixture files (the it-words and it-forms of the romancepacks
// golden sample) with the shipped rules.json.
func buildItFixture(t *testing.T) filedConfig {
	t.Helper()
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	f := func(name string) string { return filepath.Join(itFixture, name) }
	c := filedConfig{
		Rules:     r,
		Sentences: []string{f("ita_sentences_detailed.tsv"), f("eng_sentences_detailed.tsv"), f("deu_sentences_detailed.tsv")},
		CC0:       []string{f("sentences_CC0.tsv")}, Links: []string{f("links.tsv")}, Tags: f("tags.tsv"),
		UserLanguages: f("user_languages.tsv"), Reviews: f("users_sentences.tsv"),
		Forms: []string{f("it-forms")}, Words: []string{f("it-words")}, Skip: "skip-it.tsv",
		LicencePage: f("downloads.html"), ExportDate: "2026-12-25", Version: "tatoeba@2026-12-25+qinqin@fixture",
		OutDir: t.TempDir(), ReportDir: t.TempDir(), Log: io.Discard,
	}
	if err := buildItalian(c); err != nil {
		t.Fatalf("buildItalian: %v", err)
	}
	return c
}

// TestItalianElision: an elided word keeps its apostrophe (dell', l', c'; the typographic ’ read as '), a truncated
// word of the list keeps a final one (po'), and an apostrophe after any other word is dropped (a closing quote).
func TestItalianElision(t *testing.T) {
	words := func(s string) []string {
		var out []string
		for _, w := range splitWords(s, italianLang) {
			out = append(out, w.text)
		}
		return out
	}
	for text, want := range map[string][]string{
		"C'è dell'acqua.":    {"C'", "è", "dell'", "acqua"},
		"L’uomo parla.":      {"L'", "uomo", "parla"},
		"Parlo un po'.":      {"Parlo", "un", "po'"},
		"Ha detto 'ciao'.":   {"Ha", "detto", "ciao"},
		"Be' sì, va bene.":   {"Be'", "sì", "va", "bene"},
		"Ha detto 'Lui va'.": {"Ha", "detto", "Lui", "va"},
	} {
		if got := words(text); !slices.Equal(got, want) {
			t.Errorf("%q: %q, want %q", text, got, want)
		}
	}
	// Without the rule (Spanish) an apostrophe splits words and is dropped.
	if got := splitWords("l'uomo", spanishLang); len(got) != 2 || got[0].text != "l" {
		t.Errorf("Spanish l'uomo: %+v", got)
	}
}

// TestItalianFiling: forms lead to their words through it-forms, a word spelled like a headword is a form of it, an
// elided word is filed under its own entry (l', dell', c'), and a sentence with a word the index does not know (un)
// is filed nowhere; the German pack holds only the sentences with a German translation.
func TestItalianFiling(t *testing.T) {
	c := buildItFixture(t)
	en := ruGroups(t, filepath.Join(c.OutDir, "it-sentences-tatoeba-en"))
	for key, id := range map[string]int64{
		"l'|article": 9600001, "uomo|noun": 9600001, "parlare|verb": 9600001, "c'|pronoun": 9600002, "dell'|contraction": 9600002,
		"acqua|noun": 9600002, "casa|noun": 9600003, "bello|adjective": 9600003, "essere|verb": 9600003, "amico|noun": 9600005,
		"andare|verb": 9600005, "bistecca|noun": 9600007,
	} {
		if !slices.Contains(en[key], id) {
			t.Errorf("%s: sentences %v, want %d among them", key, en[key], id)
		}
	}
	// babbo is a noun and an adjective: preferPos files it under the adjective, as Spanish does for such words.
	if !slices.Contains(en["babbo|adjective"], 9600006) {
		t.Errorf("babbo: %v / %v, want 9600006 under the adjective (preferPos)", en["babbo|adjective"], en["babbo|noun"])
	}
	if !slices.Contains(en["l'|article"], 9600005) {
		t.Errorf("L’amico (typographic apostrophe) not filed under l': %v", en["l'|article"])
	}
	for key, ids := range en {
		if slices.Contains(ids, 9600004) {
			t.Errorf("Parlo un po' (un is no word of it-words) filed under %s", key)
		}
	}
	de := ruGroups(t, filepath.Join(c.OutDir, "it-sentences-tatoeba-de"))
	if !slices.Contains(de["casa|noun"], 9600003) || slices.Contains(de["amico|noun"], 9600005) {
		t.Errorf("German pack: casa %v, amico %v; want only the sentences with a German translation", de["casa|noun"], de["amico|noun"])
	}
}

// TestItalianCapitalNotAbbreviation: a word with a capital at the start of a sentence (Ti, So, also after !) is the
// word it spells, never an abbreviation in capitals spelled alike (TI, SO), and a name is no abbreviation either (Meg,
// MEG); a word written in capitals (TV, TI) is still filed under one.
func TestItalianCapitalNotAbbreviation(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, language: "it"}
	for _, e := range [][2]string{{"tu", "pronoun"}, {"TI", "name"}, {"sapere", "verb"}, {"SO", "noun"}, {"TV", "noun"}, {"odiare", "verb"}, {"MEG", "name"}, {"parlare", "verb"}, {"guardare", "verb"}} {
		words.byLemma[e[0]+"\t"+e[1]] = []entryWord{{key: e[0] + "|" + e[1], written: e[0], pos: e[1]}}
		words.headwords[strings.ToLower(e[0])] = append(words.headwords[strings.ToLower(e[0])], formRow{form: e[0], lemma: e[0], pos: e[1]})
	}
	forms := &formIndex{byKey: map[string][]formRow{
		"ti": {{form: "ti", lemma: "tu", pos: "pronoun"}},
		"so": {{form: "so", lemma: "sapere", pos: "verb"}},
	}}
	l := &wordLinker{forms: forms, words: words, names: newNameCounts(), rules: r.Italian, headwords: true}
	for _, tc := range []struct{ text, word, want string }{
		{"Ti odio.", "Ti", "tu|pronoun"},
		{"So tutto.", "So", "sapere|verb"},
		{"Vattene! Ti odio!", "Ti", "tu|pronoun"},
		{"Guardo la TV.", "TV", "TV|noun"},
		{"Vedi TI?", "TI", "TI|name"},
	} {
		toks := splitWords(tc.text, italianLang)
		i := slices.IndexFunc(toks, func(w wordToken) bool { return w.text == tc.word })
		w, how, _ := l.link(toks, i)
		if how != linkFiled || w.key != tc.want {
			t.Errorf("%s (%s) = %q, %v; want %s", tc.text, tc.word, w.key, how, tc.want)
		}
	}
	// A name not written in capitals (Meg, inside a sentence) is no abbreviation: filed nowhere, not under MEG.
	toks := splitWords("Oggi Meg parla.", italianLang)
	if w, how, _ := l.link(toks, 1); how != linkName {
		t.Errorf("Oggi Meg parla. (Meg) = %q, %v; want a name filed nowhere", w.key, how)
	}
}

package main

import (
	"slices"
	"strings"
	"testing"

	"qinqin/internal/lemmaforms"
)

// TestPreferLemmas: a form of several lemmas goes to the one the rules
// name (том: тот, not том "volume"), a form with one reading is filed as
// before, and without a preference the lemma spelled like the word wins
// (#842, REVIEW-ru.md round 4).
func TestPreferLemmas(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	if r.Russian.PreferLemmas["том"] != "тот" || r.Russian.PreferLemmas["настоящее"] != "настоящий" {
		t.Fatalf("rules.json preferLemmas = %v", r.Russian.PreferLemmas)
	}
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, language: "ru"}
	for _, e := range [][2]string{{"том", "noun"}, {"тот", "other"}, {"настоящее", "noun"}, {"настоящий", "adjective"}, {"дом", "noun"}, {"дома", "other"}} {
		words.byLemma[e[0]+"\t"+e[1]] = []entryWord{{key: e[0] + "|" + e[1], written: e[0], pos: e[1]}}
	}
	key := func(w string) string { return lemmaforms.Key("ru", w) }
	forms := &formIndex{byKey: map[string][]formRow{
		key("том"):       {{form: "том", lemma: "том", pos: "noun"}, {form: "том", lemma: "тот", pos: "other"}},
		key("тома"):      {{form: "тома", lemma: "том", pos: "noun"}},
		key("настоящее"): {{form: "настоящее", lemma: "настоящее", pos: "noun"}, {form: "настоящее", lemma: "настоящий", pos: "adjective"}},
		key("дома"):      {{form: "дома", lemma: "дом", pos: "noun"}, {form: "дома", lemma: "дома", pos: "other"}},
	}}
	l := &wordLinker{forms: forms, words: words, names: newNameCounts(), rules: r.Russian}
	for _, tc := range []struct{ text, word, want string }{
		{"Вопрос в том, кто он.", "том", "тот|other"},
		{"Где второй тома?", "тома", "том|noun"},
		{"Это настоящее имя.", "настоящее", "настоящий|adjective"},
		{"Я дома.", "дома", "дома|other"},
	} {
		toks := splitWords(tc.text, russianLang)
		i := slices.IndexFunc(toks, func(w wordToken) bool { return strings.EqualFold(w.text, tc.word) })
		w, how, _ := l.link(toks, i)
		if how != linkFiled || w.key != tc.want {
			t.Errorf("%s (%s) = %q, %v; want %s", tc.text, tc.word, w.key, how, tc.want)
		}
	}
}

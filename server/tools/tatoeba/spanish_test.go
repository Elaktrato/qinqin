package main

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const esFixture = "testdata/spanish"

// esFixtureConfig is a spanish run over the hand-made fixture files (the es-words and es-forms of the spanishpacks
// golden sample) with the shipped rules.json.
func esFixtureConfig(t *testing.T) filedConfig {
	t.Helper()
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	f := func(name string) string { return filepath.Join(esFixture, name) }
	return filedConfig{
		Rules:     r,
		Sentences: []string{f("spa_sentences_detailed.tsv"), f("eng_sentences_detailed.tsv"), f("deu_sentences_detailed.tsv")},
		CC0:       []string{f("sentences_CC0.tsv")}, Links: []string{f("links.tsv")}, Tags: f("tags.tsv"),
		UserLanguages: f("user_languages.tsv"), Reviews: f("users_sentences.tsv"),
		Forms: []string{f("es-forms")}, Words: []string{f("es-words")}, Skip: "skip-es.tsv",
		LicencePage: f("downloads.html"), ExportDate: "2026-12-23", Version: "tatoeba@2026-12-23+qinqin@fixture",
		OutDir: t.TempDir(), ReportDir: t.TempDir(), Log: io.Discard,
	}
}

// TestSpanishVarietyFilter: a sentence with a Latin American word (es-words' variety LatAm) or tagged Latin American
// Spanish is dropped from both packs and listed in variety-es.tsv; a sentence tagged Spanish of Spain and the neutral
// ones are filed, the verb with its pronouns joined under its verb, and a lemma with two entries of its part of speech
// under the first (firstHomograph) (#207, plan S4).
func TestSpanishVarietyFilter(t *testing.T) {
	c := esFixtureConfig(t)
	if err := buildSpanish(c); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(c.ReportDir, "variety-es.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n")[1:] {
		cols := strings.Split(line, "\t")
		got[cols[0]] = cols[1]
	}
	want := map[string]string{"9800006": markLatAmWord, "9800007": markLatAmTag}
	for id, m := range want {
		if got[id] != m {
			t.Errorf("sentence %s: marker %q, want %q", id, got[id], m)
		}
	}
	for id, m := range got {
		if _, ok := want[id]; !ok {
			t.Errorf("sentence %s dropped as %q; it is Spanish of Spain or neutral", id, m)
		}
	}
	for _, pack := range []string{"es-sentences-tatoeba-en", "es-sentences-tatoeba-de"} {
		groups := ruGroups(t, filepath.Join(c.OutDir, pack))
		for key, ids := range map[string][]int64{"hablar|verb": {9800001}, "dar|verb": {9800003}, "ordenador|noun": {9800005}, "feliz|adjective": {9800008}, "capital|noun": {9800009}} {
			if !sameIDs(groups[key], ids) {
				t.Errorf("%s: %s = %v, want %v", pack, key, groups[key], ids)
			}
		}
		for key, ids := range groups {
			for _, id := range ids {
				if id == 9800006 || id == 9800007 {
					t.Errorf("%s: dropped sentence %d is filed under %s", pack, id, key)
				}
			}
		}
	}
	rep, err := os.ReadFile(filepath.Join(c.ReportDir, "report-es.txt"))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"kept, tagged Spanish of Spain: 1", markLatAmTag + ": 1", markLatAmWord + ": 1", "mexican spanish (1)"} {
		if !strings.Contains(string(rep), s) {
			t.Errorf("report-es.txt lacks %q:\n%s", s, rep)
		}
	}
	attr, err := os.ReadFile(filepath.Join(c.OutDir, "es-sentences-tatoeba-en", "ATTRIBUTION.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(attr), "Spanish example sentences with English translations") {
		t.Errorf("ATTRIBUTION.md:\n%s", attr)
	}
}

// sameIDs: the same ids in the same order.
func sameIDs(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestSpanishRulesCheck: the spanish section may not use the Portuguese-only markers, and needs valid context rules.
func TestSpanishRulesCheck(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	es := *r.Spanish
	v := *es.Variety
	v.Proclisis = []string{"me"}
	es.Variety = &v
	if err := es.checkSpanish(); err == nil || !strings.Contains(err.Error(), "Portuguese only") {
		t.Errorf("a proclisis marker: %v", err)
	}
	es = *r.Spanish
	es.Context = nil
	if err := es.checkSpanish(); err == nil {
		t.Error("the context rules are required")
	}
	es = *r.Spanish
	es.Context = &ContextRules{VerbAfter: map[string]string{"yo": "first"}}
	if err := es.checkSpanish(); err == nil {
		t.Error("a verbAfter value that is not a person")
	}
	es = *r.Spanish
	es.PreferReadings = map[string]string{"Son": "verb"}
	if err := es.check("spanish"); err == nil {
		t.Error("a preferReadings word with a capital")
	}
}

// TestSpanishContext: son, era, trabajo and the other verb forms spelled like another word are told by the word
// before them (Portuguese's context rule), and preferReadings decides when nothing tells; lo, la, los and las are
// told by the word after them; a noun spelled like an adjective is the noun (sentence round 1, REVIEW-es.md).
func TestSpanishContext(t *testing.T) {
	r, err := loadRules("rules.json")
	if err != nil {
		t.Fatal(err)
	}
	words := &wordIndex{byLemma: map[string][]entryWord{}, headwords: map[string][]formRow{}, nominal: map[string]nominal{}, language: "es"}
	for _, e := range [][3]string{
		{"son", "noun", "m"}, {"ser", "verb", ""}, {"trabajo", "noun", "m"}, {"trabajar", "verb", ""}, {"casa", "noun", "f"},
		{"casar", "verb", ""}, {"la", "article", ""}, {"la", "pronoun", ""}, {"la", "noun", "m"}, {"el", "article", ""},
		{"los", "pronoun", ""}, {"ver", "verb", ""}, {"padre", "noun", "m"}, {"padre", "adjective", ""}, {"más", "adverb", ""},
		{"más", "conjunction", ""}, {"ido", "adjective", ""}, {"ir", "verb", ""}, {"libro", "noun", "m"},
		{"dicho", "noun", "m"}, {"dicho", "adjective", ""}, {"decir", "verb", ""}, {"lo", "pronoun", ""}, {"bueno", "adjective", ""},
	} {
		k := e[0] + "\t" + e[1]
		words.byLemma[k] = []entryWord{{key: e[0] + "|" + e[1], written: e[0], pos: e[1]}}
		words.headwords[e[0]] = append(words.headwords[e[0]], formRow{form: e[0], lemma: e[0], pos: e[1]})
		if e[2] != "" {
			words.nominal[k] = nominal{gender: e[2]}
		}
	}
	forms := &formIndex{byKey: map[string][]formRow{
		"son":     {{form: "son", lemma: "ser", pos: "verb", tags: "VERB,pres,3per,plur"}},
		"trabajo": {{form: "trabajo", lemma: "trabajar", pos: "verb", tags: "VERB,pres,1per,sing"}},
		"casa":    {{form: "casa", lemma: "casar", pos: "verb", tags: "VERB,pres,3per,sing"}},
		"veo":     {{form: "veo", lemma: "ver", pos: "verb", tags: "VERB,pres,1per,sing"}},
		"los":     {{form: "los", lemma: "el", pos: "article", tags: "masc,plur"}},
		"libros":  {{form: "libros", lemma: "libro", pos: "noun", tags: "NOUN,plur"}},
		"ido":     {{form: "ido", lemma: "ir", pos: "verb", tags: "PCP,masc,sing"}},
		"dicho":   {{form: "dicho", lemma: "decir", pos: "verb", tags: "PCP,masc,sing"}},
	}}
	l := &wordLinker{forms: forms, words: words, names: newNameCounts(), rules: r.Spanish, headwords: true,
		context: newContextLinker(r.Spanish.Context, words)}
	for _, tc := range []struct {
		text, word, want, why string
	}{
		{"Ellos son altos.", "son", "ser|verb", "ellos: third person plural"},
		{"Son las tres.", "son", "ser|verb", "nothing tells: preferReadings names the verb"},
		{"El son cubano.", "son", "son|noun", "el: masculine singular, like son"},
		{"Yo trabajo mucho.", "trabajo", "trabajar|verb", "yo: first person singular"},
		{"Mi trabajo es duro.", "trabajo", "trabajo|noun", "mi: a singular noun"},
		{"Hoy trabajo.", "trabajo", "", "nothing tells and no preferred reading"},
		{"No la casa.", "casa", "", "la after no is the pronoun"},
		{"La veo.", "la", "la|pronoun", "veo can only be a verb"},
		{"La casa.", "la", "la|article", "casa can be both: preferReadings names the article"},
		{"Los libros.", "los", "el|article", "libros cannot be a verb"},
		{"Los veo.", "los", "los|pronoun", "veo can only be a verb"},
		{"He ido.", "ido", "ir|verb", "a form of haber before it"},
		{"Su padre.", "padre", "padre|noun", "su: a singular noun; and nouns before adjectives"},
		{"Quiero más.", "más", "más|adverb", "preferReadings: the adverb"},
		{"Es un dicho.", "dicho", "", "un rules out the participle preferReadings names; noun and adjective both fit"},
		{"Dicho y hecho.", "dicho", "decir|verb", "nothing tells: preferReadings names the verb"},
		{"Lo bueno.", "lo", "", "lo has only its pronoun reading here and bueno is no verb"},
	} {
		toks := splitWords(tc.text, spanishLang)
		i := slices.IndexFunc(toks, func(w wordToken) bool { return strings.EqualFold(w.text, tc.word) })
		w, how, _ := l.link(toks, i)
		got := ""
		if how == linkFiled {
			got = w.key
		}
		if got != tc.want {
			t.Errorf("%s (%s): %q, want %q (%s)", tc.text, tc.word, got, tc.want, tc.why)
		}
	}
}

// TestPreferPOS: of several readings the one whose part of speech comes first wins, unless two share it.
func TestPreferPOS(t *testing.T) {
	order := []string{"conjunction", "preposition", "verb", "noun"}
	id := func(s string) string { return strings.SplitN(s, " ", 2)[1] }
	got := preferPOS([]string{"de noun", "de preposition"}, order, id)
	if len(got) != 1 || got[0] != "de preposition" {
		t.Errorf("de: %v", got)
	}
	if got := preferPOS([]string{"ir verb", "ser verb"}, order, id); len(got) != 2 {
		t.Errorf("fue: two verbs stay ambiguous: %v", got)
	}
	if got := preferPOS([]string{"x interjection", "y numeral"}, order, id); len(got) != 2 {
		t.Errorf("no listed part of speech: %v", got)
	}
}

// TestNoticeArticle: a pack's texts name its translation language with the right article ("an English
// translation", "a German translation"), as the Spanish notice writes it.
func TestNoticeArticle(t *testing.T) {
	for name, want := range map[string]string{"English": "an English", "German": "a German"} {
		if got := withArticle(name); got != want {
			t.Errorf("withArticle(%q) = %q, want %q", name, got, want)
		}
	}
	for gloss, want := range map[string]string{"": "with an English translation", "de": "with a German translation"} {
		if n := esNotice(FiledPack{GlossLanguage: gloss}, "2026-12-23", 5); !strings.Contains(n, want) {
			t.Errorf("notice (%q) lacks %q:\n%s", gloss, want, n)
		}
	}
}

package main

import (
	"io"
	"os"
	"path/filepath"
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

// TestSpanishRulesCheck: the spanish section may not use the Portuguese-only markers or context rules.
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
	es.Context = &ContextRules{}
	if err := es.checkSpanish(); err == nil {
		t.Error("context rules are Portuguese only")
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

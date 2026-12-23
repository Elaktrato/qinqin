package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// contractCases are the cases of a docs/contracts/inflection fixture that name a pt-words key (ptKey): the attrs this
// tool writes for that entry of the sample.
func contractCases(t *testing.T, file string) map[string]map[string]string {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/inflection/" + file)
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Cases []struct {
			PtKey string            `json:"ptKey"`
			Attrs map[string]string `json:"attrs"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &fx); err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]string{}
	for _, c := range fx.Cases {
		if c.PtKey != "" {
			out[c.PtKey] = c.Attrs
		}
	}
	return out
}

// TestTablesMatchTheContract: the tables (tables.json) and the grammar (grammar.json) the contract's Portuguese
// cases give are what the build writes for those words of the sample.
func TestTablesMatchTheContract(t *testing.T) {
	out, _ := buildSample(t, sampleOverrides)
	got := map[string]map[string]string{}
	for _, l := range readEntries[dictLine](t, filepath.Join(out, idWords, "dictionary.json")) {
		got[l.Key] = l.Attrs
	}
	tables := contractCases(t, "tables.json")
	if len(tables) < 4 {
		t.Fatalf("tables.json has %d Portuguese cases, want 4 or more", len(tables))
	}
	for k, want := range tables {
		have := maps.Clone(got[k])
		for _, a := range []string{"grammar", "variety", "spelling"} {
			delete(have, a)
		}
		if !maps.Equal(have, want) {
			t.Errorf("tables of %s:\n got %v\nwant %v", k, have, want)
		}
	}
	grammars := contractCases(t, "grammar.json")
	if len(grammars) < 5 {
		t.Fatalf("grammar.json has %d Portuguese cases, want 5 or more", len(grammars))
	}
	for k, want := range grammars {
		if have := got[k]["grammar"]; have != want["grammar"] {
			t.Errorf("grammar of %s:\n got %s\nwant %s", k, have, want["grammar"])
		}
	}
}

func TestTenseOf(t *testing.T) {
	for _, c := range []struct {
		tags []string
		form string
		want string
	}{
		{[]string{"first-person", "singular", "present", "indicative"}, "falo", tensePresent},
		{[]string{"first-person", "plural", "preterite", "indicative"}, "falámos", tensePreterite},
		{[]string{"third-person", "singular", "imperfect", "indicative"}, "falava", tenseImperfect},
		{[]string{"third-person", "singular", "pluperfect", "indicative"}, "falara", tensePluperfect},
		{[]string{"third-person", "singular", "future", "indicative"}, "falará", tenseFuture},
		{[]string{"third-person", "singular", "conditional"}, "falaria", tenseConditional},
		{[]string{"third-person", "singular", "present", "subjunctive"}, "fale", tensePresentSubjunctive},
		{[]string{"third-person", "singular", "imperfect", "subjunctive"}, "falasse", tenseImperfectSubjunctive},
		{[]string{"third-person", "singular", "future", "subjunctive"}, "falar", tenseFutureSubjunctive},
		{[]string{"second-person", "singular", "infinitive", "personal"}, "falares", tensePersonalInfinitive},
		{[]string{"infinitive"}, "falar", ""},
		{[]string{"second-person", "singular", "imperative", "affirmative"}, "fala", slotImperative},
		{[]string{"second-person", "singular", "imperative"}, "não fales", slotNegativeImperative},
		{[]string{"gerund"}, "falando", "gerund"},
		{[]string{"participle", "past", "masculine", "singular"}, "falado", "participle"},
		{[]string{"perfect", "subjunctive"}, "tenha falado", ""},
	} {
		if got := tenseOf(c.tags, c.form); got != c.want {
			t.Errorf("tenseOf(%v, %s) = %q, want %q", c.tags, c.form, got, c.want)
		}
	}
}

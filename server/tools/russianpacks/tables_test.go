package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"testing"
)

// contractCases are the cases of a docs/contracts/inflection fixture that
// name a ru-words key: the attrs this tool writes for that entry of the
// sample.
func contractCases(t *testing.T, file string) map[string]map[string]string {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/inflection/" + file)
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Cases []struct {
			Key   string            `json:"key"`
			Attrs map[string]string `json:"attrs"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(b, &fx); err != nil {
		t.Fatal(err)
	}
	out := map[string]map[string]string{}
	for _, c := range fx.Cases {
		if c.Key != "" {
			out[c.Key] = c.Attrs
		}
	}
	return out
}

// TestTablesMatchTheContract: the tables (tables.json) and the grammar
// (grammar.json) the contract's Russian cases give are what the build writes
// for those words of the sample.
func TestTablesMatchTheContract(t *testing.T) {
	out, _ := buildSample(t, "")
	got := map[string]map[string]string{}
	for _, l := range readEntries[dictLine](t, filepath.Join(out, idWords, "dictionary.json")) {
		got[l.Key] = l.Attrs
	}
	tables := contractCases(t, "tables.json")
	if len(tables) < 4 {
		t.Fatalf("tables.json has %d Russian cases, want 4 or more", len(tables))
	}
	for k, want := range tables {
		have := maps.Clone(got[k])
		delete(have, "grammar")
		if !maps.Equal(have, want) {
			t.Errorf("tables of %s:\n got %v\nwant %v", k, have, want)
		}
	}
	grammars := contractCases(t, "grammar.json")
	if len(grammars) < 4 {
		t.Fatalf("grammar.json has %d cases with a key, want 4 or more", len(grammars))
	}
	for k, want := range grammars {
		if have := got[k]["grammar"]; have != want["grammar"] {
			t.Errorf("grammar of %s:\n got %s\nwant %s", k, have, want["grammar"])
		}
	}
}

package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"qinqin/internal/seedchoice"
)

// writePortuguesePacks writes two small European Portuguese json dictionaries
// (#735): one with English meanings and one with German ones, each one
// language pair.
func writePortuguesePacks(t *testing.T, root string) {
	t.Helper()
	for _, p := range []struct{ id, gloss, meaning string }{
		{"pt-test", "", "coffee"},
		{"pt-test-de", `,"glossLanguage":"de"`, "Kaffee"},
	} {
		dir := filepath.Join(root, p.id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		manifest := `{"id":"` + p.id + `","name":"Portuguese test","version":"1","type":"dictionary","language":"pt"` + p.gloss +
			`,"license":"CC0-1.0","attribution":"test","format":"json"}`
		dict := `{"entries":[{"written":"café","kind":"word","glosses":["` + p.meaning + `"]}]}`
		if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "dictionary.json"), []byte(dict), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestFirstSeederOffersPortugueseWithGermanMeanings (#735): Setup lists
// Portuguese when a Portuguese dictionary is bundled, with German as a meaning
// language of it, and installs the German pack only when German meanings are
// picked.
func TestFirstSeederOffersPortugueseWithGermanMeanings(t *testing.T) {
	ctx := context.Background()
	root := autoSeedRoot(t)
	writePortuguesePacks(t, root)
	sqlDB, dir := openTestDB(t)
	offer := (&firstSeeder{db: sqlDB, dataDir: dir, roots: []string{root}, on: true}).mustOffer(t)
	var codes []string
	for _, l := range offer.Languages {
		codes = append(codes, l.Code)
	}
	if !reflect.DeepEqual(codes, []string{"ja", "pt", "zh"}) {
		t.Errorf("languages %v, want ja, pt, zh", codes)
	}
	var de []string
	for _, m := range offer.Meanings {
		if m.Code == "de" {
			de = m.Languages
		}
	}
	if !reflect.DeepEqual(de, []string{"pt"}) {
		t.Errorf("German meanings for %v, want pt (%+v)", de, offer.Meanings)
	}

	for _, c := range []struct {
		choice seedchoice.Choice
		german bool
	}{
		{seedchoice.Choice{Languages: []string{"pt"}}, false},
		{seedchoice.Choice{Languages: []string{"pt"}, Meanings: []string{"de"}}, true},
	} {
		sqlDB, dir := openTestDB(t)
		if err := autoSeed(ctx, sqlDB, dir, []string{root}, autoSeedConfig{On: true}, func(string, ...any) {}); err != nil {
			t.Fatal(err)
		}
		f := &firstSeeder{db: sqlDB, dataDir: dir, roots: []string{root}, on: true}
		if err := f.Run(ctx, c.choice, func(int, int) {}); err != nil {
			t.Fatal(err)
		}
		ids := installedIDs(t, sqlDB)
		if !ids["pt-test"] || ids["pt-test-de"] != c.german || ids["zh-mini"] {
			t.Errorf("%v installed %v, want pt-test, German %v", c.choice, ids, c.german)
		}
	}
}

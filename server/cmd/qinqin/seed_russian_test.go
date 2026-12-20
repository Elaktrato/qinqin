package main

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"qinqin/internal/seedchoice"
)

// writeRussianPacks writes two small Russian json dictionaries (#709): one
// with English meanings and one with German ones, each one language pair.
func writeRussianPacks(t *testing.T, root string) {
	t.Helper()
	for _, p := range []struct{ id, gloss, meaning string }{
		{"ru-test", "", "milk"},
		{"ru-test-de", `,"glossLanguage":"de"`, "Milch"},
	} {
		dir := filepath.Join(root, p.id)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		manifest := `{"id":"` + p.id + `","name":"Russian test","version":"1","type":"dictionary","language":"ru"` + p.gloss +
			`,"license":"CC0-1.0","attribution":"test","format":"json"}`
		dict := `{"entries":[{"written":"молоко","kind":"word","readings":[{"type":"stress","value":"молоко́"}],"glosses":["` + p.meaning + `"]}]}`
		if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "dictionary.json"), []byte(dict), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestFirstSeederOffersRussianWithGermanMeanings (#709): Setup lists Russian
// when a Russian dictionary is bundled, with German as a meaning language of
// it, and installs the German pack only when German meanings are picked.
func TestFirstSeederOffersRussianWithGermanMeanings(t *testing.T) {
	ctx := context.Background()
	root := autoSeedRoot(t)
	writeRussianPacks(t, root)
	sqlDB, dir := openTestDB(t)
	offer := (&firstSeeder{db: sqlDB, dataDir: dir, roots: []string{root}, on: true}).mustOffer(t)
	var codes []string
	for _, l := range offer.Languages {
		codes = append(codes, l.Code)
	}
	if !reflect.DeepEqual(codes, []string{"ja", "ru", "zh"}) {
		t.Errorf("languages %v, want ja, ru, zh", codes)
	}
	var de []string
	for _, m := range offer.Meanings {
		if m.Code == "de" {
			de = m.Languages
		}
	}
	if !reflect.DeepEqual(de, []string{"ru"}) {
		t.Errorf("German meanings for %v, want ru (%+v)", de, offer.Meanings)
	}

	for _, c := range []struct {
		choice seedchoice.Choice
		german bool
	}{
		{seedchoice.Choice{Languages: []string{"ru"}}, false},
		{seedchoice.Choice{Languages: []string{"ru"}, Meanings: []string{"de"}}, true},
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
		if !ids["ru-test"] || ids["ru-test-de"] != c.german || ids["zh-mini"] {
			t.Errorf("%v installed %v, want ru-test, German %v", c.choice, ids, c.german)
		}
	}
}

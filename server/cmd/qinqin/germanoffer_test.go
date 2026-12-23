package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// writeGermanPack writes a json dictionary pack of German with meanings in
// gloss, as server/tools/germanpacks writes them.
func writeGermanPack(t *testing.T, root, id, gloss string) {
	t.Helper()
	dir := filepath.Join(root, id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"manifest.json": `{"id":"` + id + `","name":"` + id + `","version":"2026-12-22","type":"dictionary","language":"de",` +
			`"glossLanguage":"` + gloss + `","license":"CC BY-SA 4.0","attribution":"Wiktionary","format":"json"}`,
		"dictionary.json": `{"entries":[{"written":"Haus","kind":"word","readings":[{"type":"article","value":"das Haus, die Häuser"}],"glosses":["house"]}]}`,
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// German is offered in Setup and under Packs → Languages once its English
// dictionary (enwiktionary-de-en) is here, with Croatian meanings as an
// extra; the Croatian dictionary alone offers nothing.
func TestGermanOfferedWithItsEnglishDictionary(t *testing.T) {
	ctx := context.Background()
	sqlDB, dir := openTestDB(t)
	root := autoSeedRoot(t)
	writeGermanPack(t, root, "dewiktionary-hr", "hr")
	f := &firstSeeder{db: sqlDB, dataDir: dir, roots: []string{root}, on: true}
	if _, ok := bundledByCode(t, f)["de"]; ok {
		t.Fatal("German offered with only a Croatian dictionary")
	}

	root2 := autoSeedRoot(t)
	writeGermanPack(t, root2, "dewiktionary-hr", "hr")
	writeGermanPack(t, root2, "enwiktionary-de-en", "en")
	f = &firstSeeder{db: sqlDB, dataDir: dir, roots: []string{root2}, on: true}
	if de, ok := bundledByCode(t, f)["de"]; !ok || de.Packs != 1 || len(de.Meanings) != 1 || de.Meanings[0].Code != "hr" {
		t.Errorf("Packs → Languages: German %+v, %v; want offered, Croatian meanings an extra", de, ok)
	}
	offer, err := f.Offer(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, l := range offer.Languages {
		found = found || l.Code == "de"
	}
	if !found {
		t.Errorf("Setup offers %+v, want German", offer.Languages)
	}
}

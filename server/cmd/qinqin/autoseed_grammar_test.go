package main

import (
	"path/filepath"
	"testing"

	"qinqin/internal/seedchoice"
)

// TestBundledPacksKeepEveryGrammarPackOfALanguage (#766): a grammar pack's
// explanation language does not narrow seeding: a Russian server without
// German meanings still gets ru-grammar-de, and a German one without Croatian
// meanings de-grammar-hr (and de-grammar-en, which translates it).
func TestBundledPacksKeepEveryGrammarPackOfALanguage(t *testing.T) {
	root := filepath.Join("..", "..", "..", "plugins", "data")
	for language, want := range map[string][]string{
		"ru": {"ru-grammar", "ru-grammar-de"},
		"pt": {"pt-grammar", "pt-grammar-de", "pt-grammar-hr", "pt-grammar-es", "pt-grammar-fr", "pt-grammar-it"},
		"ko": {"ko-grammar", "ko-grammar-de"},
		"es": {"es-grammar", "es-grammar-de", "es-grammar-hr", "es-grammar-fr", "es-grammar-it", "es-grammar-pt"},
		"ms": {"ms-grammar"},
		"lt": {"lt-grammar"},
		"en": {"en-grammar-de", "en-grammar-hr"},
		"it": {"it-grammar", "it-grammar-de", "it-grammar-hr", "it-grammar-es", "it-grammar-fr", "it-grammar-pt"},
		"fr": {"fr-grammar", "fr-grammar-de", "fr-grammar-hr", "fr-grammar-es", "fr-grammar-it", "fr-grammar-pt"},
		"de": {"de-grammar-hr", "de-grammar-en"},
	} {
		found, err := bundledPacks([]string{root}, seedchoice.Choice{Languages: []string{language}}, "", nil)
		if err != nil {
			t.Fatal(err)
		}
		ids := map[string]bool{}
		for _, p := range found {
			ids[p.pack.Manifest.ID] = true
		}
		for _, id := range want {
			if !ids[id] {
				t.Errorf("choice %s without meanings: %s not seeded", language, id)
			}
		}
	}
}

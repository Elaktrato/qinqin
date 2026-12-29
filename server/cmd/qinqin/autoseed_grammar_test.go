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
		"zh": {"zh-grammar", "zh-grammar-de", "zh-grammar-hr", "zh-grammar-ja", "zh-grammar-ko"},
		"ja": {"ja-grammar", "ja-grammar-de", "ja-grammar-hr", "ja-grammar-zh", "ja-grammar-ko"},
		"ru": {"ru-grammar", "ru-grammar-de"},
		"pt": {"pt-grammar", "pt-grammar-de", "pt-grammar-hr"},
		"ko": {"ko-grammar", "ko-grammar-de", "ko-grammar-hr", "ko-grammar-ja", "ko-grammar-zh"},
		"es": {"es-grammar", "es-grammar-de", "es-grammar-hr"},
		"ms": {"ms-grammar"},
		"lt": {"lt-grammar"},
		"en": {"en-grammar-de", "en-grammar-hr"},
		"it": {"it-grammar", "it-grammar-de", "it-grammar-hr"},
		"fr": {"fr-grammar", "fr-grammar-de", "fr-grammar-hr"},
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

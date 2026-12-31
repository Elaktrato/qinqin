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
		"zh": {"zh-grammar", "zh-grammar-de", "zh-grammar-hr", "zh-grammar-ja", "zh-grammar-ko", "zh-grammar-es", "zh-grammar-ru"},
		"ja": {"ja-grammar", "ja-grammar-de", "ja-grammar-hr", "ja-grammar-zh", "ja-grammar-ko", "ja-grammar-es", "ja-grammar-ru"},
		"ru": {"ru-grammar", "ru-grammar-de", "ru-grammar-hr", "ru-grammar-zh", "ru-grammar-lt", "ru-grammar-es", "ru-grammar-fr", "ru-grammar-it", "ru-grammar-pt"},
		"pt": {"pt-grammar", "pt-grammar-de", "pt-grammar-hr", "pt-grammar-es", "pt-grammar-fr", "pt-grammar-it", "pt-grammar-ru", "pt-grammar-zh", "pt-grammar-ja", "pt-grammar-ko"},
		"ko": {"ko-grammar", "ko-grammar-de", "ko-grammar-hr", "ko-grammar-ja", "ko-grammar-zh", "ko-grammar-es", "ko-grammar-ms", "ko-grammar-lt", "ko-grammar-pt", "ko-grammar-it", "ko-grammar-fr", "ko-grammar-ru"},
		"es": {"es-grammar", "es-grammar-de", "es-grammar-hr", "es-grammar-fr", "es-grammar-it", "es-grammar-pt", "es-grammar-ru", "es-grammar-zh", "es-grammar-ja", "es-grammar-ko"},
		"ms": {"ms-grammar", "ms-grammar-de", "ms-grammar-hr", "ms-grammar-zh", "ms-grammar-es", "ms-grammar-fr", "ms-grammar-it", "ms-grammar-pt"},
		"lt": {"lt-grammar", "lt-grammar-de", "lt-grammar-hr", "lt-grammar-es", "lt-grammar-fr", "lt-grammar-it", "lt-grammar-pt"},
		"en": {"en-grammar-de", "en-grammar-hr", "en-grammar-es", "en-grammar-zh", "en-grammar-ja", "en-grammar-ko", "en-grammar-pt", "en-grammar-ru", "en-grammar-fr", "en-grammar-it"},
		"it": {"it-grammar", "it-grammar-de", "it-grammar-hr", "it-grammar-es", "it-grammar-fr", "it-grammar-pt", "it-grammar-ru", "it-grammar-zh", "it-grammar-ja", "it-grammar-ko"},
		"fr": {"fr-grammar", "fr-grammar-de", "fr-grammar-hr", "fr-grammar-es", "fr-grammar-it", "fr-grammar-pt", "fr-grammar-ru", "fr-grammar-zh", "fr-grammar-ja", "fr-grammar-ko"},
		"de": {"de-grammar-hr", "de-grammar-en", "de-grammar-ru", "de-grammar-es", "de-grammar-it", "de-grammar-fr", "de-grammar-pt", "de-grammar-zh", "de-grammar-ja", "de-grammar-ko"},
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

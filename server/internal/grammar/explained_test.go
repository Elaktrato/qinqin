package grammar_test

import (
	"os"
	"path/filepath"
	"testing"
)

// TestBundledRomanceGrammarTwins checks every committed pack that explains the lessons of es-grammar, pt-grammar,
// fr-grammar or it-grammar in one more interface language (es-grammar-hr ...; authored/twin.json,
// scripts/grammar-twins.mjs) by the rules of checkBundledGrammarPair, against the English pack it translates.
func TestBundledRomanceGrammarTwins(t *testing.T) {
	root := filepath.Join("..", "..", "..", "plugins", "data")
	rules := map[string]struct {
		minSounds int
		notIPA    string
	}{"es": {10, "chqvyzñç"}, "pt": {10, "chqyç"}, "fr": {10, "cghqrx"}, "it": {9, "chqxy"}}
	seen := 0
	for study, r := range rules {
		dirs, err := filepath.Glob(filepath.Join(root, study+"-grammar-*"))
		if err != nil {
			t.Fatal(err)
		}
		for _, dir := range dirs {
			id := filepath.Base(dir)
			if id == study+"-grammar-de" {
				continue
			}
			if _, err := os.Stat(filepath.Join(dir, "authored", "twin.json")); err != nil {
				t.Errorf("%s: no authored/twin.json", id)
				continue
			}
			seen++
			t.Run(id, func(t *testing.T) {
				checkBundledGrammarPair(t, study, study+"-grammar", id, "sounds,a1,a2,b1", r.minSounds, r.notIPA)
				checkSameExamples(t, study+"-grammar", id)
			})
		}
	}
	if seen < 4 {
		t.Errorf("found %d twins, want the Croatian ones at least", seen)
	}
}

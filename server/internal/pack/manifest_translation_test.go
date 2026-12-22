package pack_test

import (
	"strings"
	"testing"

	"qinqin/internal/pack"
)

// TestManifestGrammarExplanationLanguage: a grammar pack names the language
// of its explanations (glossLanguage) and the pack whose lessons it
// explains (translationOf, #766); no other type states translationOf.
func TestManifestGrammarExplanationLanguage(t *testing.T) {
	grammar := fixtureManifest
	grammar.ID, grammar.Type, grammar.Format = "ru-grammar-de", pack.TypeGrammar, "json"
	grammar.GlossLanguage, grammar.TranslationOf = "de", "ru-grammar"
	if err := grammar.Validate(); err != nil {
		t.Fatalf("grammar pack with glossLanguage de and translationOf: Validate = %v, want nil", err)
	}
	alone := grammar
	alone.TranslationOf = ""
	alone.GlossLanguage = "hr"
	if err := alone.Validate(); err != nil {
		t.Errorf("grammar pack with glossLanguage hr: Validate = %v, want nil", err)
	}
	// A grammar pack's explanation language does not narrow seeding; a
	// sentences pack's translations do.
	if got := grammar.ChoiceGloss(); got != "" {
		t.Errorf("grammar ChoiceGloss = %q, want empty", got)
	}
	sentences := fixtureManifest
	sentences.Type, sentences.Format, sentences.GlossLanguage = pack.TypeSentences, "json", "de"
	if got := sentences.ChoiceGloss(); got != "de" {
		t.Errorf("sentences ChoiceGloss = %q, want de", got)
	}
	for name, mutate := range map[string]func(*pack.Manifest){
		"not a pack id":     func(m *pack.Manifest) { m.TranslationOf = "ru grammar" },
		"itself":            func(m *pack.Manifest) { m.TranslationOf = m.ID },
		"no glossLanguage":  func(m *pack.Manifest) { m.GlossLanguage = "" },
		"another pack type": func(m *pack.Manifest) { m.Type = pack.TypeSentences },
	} {
		m := grammar
		mutate(&m)
		if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "translationOf") {
			t.Errorf("%s: Validate = %v, want a translationOf error", name, err)
		}
	}
}

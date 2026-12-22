package pack_test

import (
	"testing"

	"qinqin/internal/pack"
)

// rudeLabels (#799) is a dictionary's word only.
func TestManifestRudeLabelsIsForDictionaries(t *testing.T) {
	m := pack.Manifest{ID: "x", Name: "X", Version: "1", Type: pack.TypeDictionary, Language: "pt",
		License: "CC BY-SA 4.0", Attribution: "A", Format: pack.FormatGlossesJSON, RudeLabels: true}
	if err := m.Validate(); err != nil {
		t.Fatalf("dictionary with rudeLabels: %v", err)
	}
	m.Type, m.Format = pack.TypeFrequency, "freq-csv"
	if err := m.Validate(); err == nil {
		t.Error("a frequency pack with rudeLabels validates")
	}
}

package pack_test

import (
	"strings"
	"testing"
)

func TestManifestLanguageMustBeAValidCode(t *testing.T) {
	for _, ok := range []string{"es", "pt-br", "zh-hant-tw"} {
		m := fixtureManifest
		m.Language = ok
		if err := m.Validate(); err != nil {
			t.Errorf("language %q: Validate = %v, want nil", ok, err)
		}
	}
	for _, bad := range []string{"Hello!", "pt_br", "spanish", "e", "es-"} {
		m := fixtureManifest
		m.Language = bad
		if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "language") {
			t.Errorf("language %q: Validate = %v, want a language error", bad, err)
		}
	}
}

func TestManifestGlossLanguage(t *testing.T) {
	m := fixtureManifest
	if got := m.Gloss(); got != "en" {
		t.Errorf("Gloss() without glossLanguage = %q, want en", got)
	}
	m.GlossLanguage = " ES "
	m.Normalize()
	if m.GlossLanguage != "es" || m.Gloss() != "es" {
		t.Errorf("normalised glossLanguage = %q (Gloss %q), want es", m.GlossLanguage, m.Gloss())
	}
	if err := m.Validate(); err != nil {
		t.Errorf("dictionary with glossLanguage es: Validate = %v, want nil", err)
	}
	for _, bad := range []string{"spanish", "pt_br"} {
		m := fixtureManifest
		m.GlossLanguage = bad
		if err := m.Validate(); err == nil || !strings.Contains(err.Error(), "glossLanguage") {
			t.Errorf("glossLanguage %q: Validate = %v, want a glossLanguage error", bad, err)
		}
	}
	other := fixtureManifest
	other.Type = "sentences"
	other.Format = "json"
	other.GlossLanguage = "de"
	if err := other.Validate(); err == nil || !strings.Contains(err.Error(), "glossLanguage") {
		t.Errorf("sentences pack with glossLanguage: Validate = %v, want a glossLanguage error", err)
	}
}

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
	// A sentences pack names the language of its translations (#720: one
	// language pair per pack, ru-sentences-tatoeba-de states de).
	sentences := fixtureManifest
	sentences.Type = "sentences"
	sentences.Format = "json"
	sentences.GlossLanguage = "de"
	if err := sentences.Validate(); err != nil {
		t.Errorf("sentences pack with glossLanguage de: Validate = %v, want nil", err)
	}
	sentences.GlossLanguage = "German"
	if err := sentences.Validate(); err == nil || !strings.Contains(err.Error(), "glossLanguage") {
		t.Errorf("sentences pack with glossLanguage German: Validate = %v, want a glossLanguage error", err)
	}
	other := fixtureManifest
	other.Type = "levels"
	other.Format = "json"
	other.GlossLanguage = "de"
	if err := other.Validate(); err == nil || !strings.Contains(err.Error(), "glossLanguage") {
		t.Errorf("levels pack with glossLanguage: Validate = %v, want a glossLanguage error", err)
	}
	// Only the formats that honour it take another language than en.
	for format, ok := range map[string]bool{"jmdict": true, "cedict": true, "json": true, "glosses-json": true, "kanjidic2": false, "unihan": false, "yomitan": false} {
		for _, gloss := range []string{"de", "en"} {
			m := fixtureManifest
			m.Format, m.GlossLanguage = format, gloss
			err := m.Validate()
			if want := ok || gloss == "en"; (err == nil) != want {
				t.Errorf("%s dictionary with glossLanguage %s: Validate = %v, want ok %v", format, gloss, err, want)
			}
			if err != nil && !strings.Contains(err.Error(), "glossLanguage") {
				t.Errorf("%s dictionary with glossLanguage %s: %v, want a glossLanguage error", format, gloss, err)
			}
		}
	}
}

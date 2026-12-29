package phrasebooks_test

import (
	"context"
	"testing"
	"unicode"

	"qinqin/internal/dbtest"
	"qinqin/internal/pack"
	"qinqin/internal/phrasebooks"
)

// bundled are the committed phrasebooks with the explanation languages of their travel course.
var bundled = map[string][]string{
	"ja": {"en"}, "zh": {"en"}, "lt": {"en"}, "ms": {"en"},
	"es": {"en", "de"}, "ko": {"en", "de"}, "pt": {"en", "de"}, "ru": {"en", "de"},
	"de": {"en", "hr"},
	"fr": {"en", "de"}, "it": {"en", "de"}, "en": {"en", "de", "hr"},
}

// Every committed phrasebook imports and covers every situation, with phrases to say and phrases to hear in each;
// Japanese and Chinese phrases carry a reading, Russian ones the stressed spelling of their text, the others none.
func TestBundledPhrasebooks(t *testing.T) {
	ctx := context.Background()
	sqlDB := dbtest.Open(t)
	for lang, translations := range bundled {
		id := lang + "-phrasebook"
		p, err := pack.LoadPack("../../../plugins/data/" + id)
		if err != nil {
			t.Fatal(err)
		}
		if p.Manifest.License != "CC-BY-SA-4.0" {
			t.Errorf("%s: licence %q, want CC-BY-SA-4.0", id, p.Manifest.License)
		}
		r, err := phrasebooks.Import(ctx, sqlDB, p)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		if r.Situations != len(phrasebooks.Situations) {
			t.Errorf("%s: %d situations, want all %d", id, r.Situations, len(phrasebooks.Situations))
		}
		got, err := phrasebooks.Get(ctx, sqlDB, id)
		if err != nil || got.File == nil {
			t.Fatalf("%s: Get = %+v, %v", id, got, err)
		}
		if len(got.File.Translations) != len(translations) || got.File.Translations[len(translations)-1] != translations[len(translations)-1] {
			t.Errorf("%s: translations %v, want %v", id, got.File.Translations, translations)
		}
		for _, s := range got.File.Situations {
			say, hear := 0, 0
			for _, ph := range s.Phrases {
				if ph.Hear {
					hear++
				} else {
					say++
				}
				checkReading(t, lang, s.ID, ph)
			}
			if say < 10 || hear < 2 {
				t.Errorf("%s %s: %d phrases to say and %d to hear, want at least 10 and 2", id, s.ID, say, hear)
			}
		}
	}
}

func checkReading(t *testing.T, lang, situation string, ph phrasebooks.Phrase) {
	t.Helper()
	switch lang {
	case "ja", "zh":
		if ph.Reading == "" {
			t.Errorf("%s %s %q: no reading", lang, situation, ph.Text)
		}
	case "ru":
		plain := []rune{}
		for _, r := range ph.Reading {
			if r != '\u0301' {
				plain = append(plain, r)
			}
		}
		if string(plain) != ph.Text {
			t.Errorf("ru %s %q: reading %q is not the text with stress marks", situation, ph.Text, ph.Reading)
		}
	default:
		if ph.Reading != "" {
			t.Errorf("%s %s %q: reading %q, want none", lang, situation, ph.Text, ph.Reading)
		}
	}
	for _, r := range ph.Text {
		if unicode.IsControl(r) {
			t.Errorf("%s %s %q: control character", lang, situation, ph.Text)
		}
	}
}

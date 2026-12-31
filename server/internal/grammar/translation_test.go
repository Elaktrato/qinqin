package grammar_test

import (
	"os"
	"path/filepath"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/grammar"
	"qinqin/internal/pack"
)

// TestBundledGrammarTranslations (#766): every committed grammar pack that
// names translationOf explains the lessons of that committed pack of the same
// language in another language: it has every lesson of the source, each at the
// same level (a workspace sees only one pack of the group, and a run is
// recorded under the source's point, so the ids must match). The explanation
// languages the Grammar page chooses between are
// the manifests' glossLanguage.
func TestBundledGrammarTranslations(t *testing.T) {
	root := filepath.Join("..", "..", "..", "plugins", "data")
	dirs, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	load := func(id string) (pack.Pack, grammar.Data) {
		pk, err := pack.LoadPack(filepath.Join(root, id))
		if err != nil {
			t.Fatal(err)
		}
		data, err := grammar.ReadData(filepath.Join(root, id))
		if err != nil {
			t.Fatal(err)
		}
		return pk, data
	}
	want := map[string][2]string{
		"ru-grammar-de": {"de", "ru-grammar"},
		"pt-grammar-de": {"de", "pt-grammar"},
		"ko-grammar-de": {"de", "ko-grammar"},
		"ko-grammar-hr": {"hr", "ko-grammar"},
		"ko-grammar-ja": {"ja", "ko-grammar"},
		"ko-grammar-zh": {"zh", "ko-grammar"},
		"ko-grammar-es": {"es", "ko-grammar"},
		"ko-grammar-ms": {"ms", "ko-grammar"},
		"ko-grammar-lt": {"lt", "ko-grammar"},
		"ko-grammar-pt": {"pt", "ko-grammar"},
		"ko-grammar-it": {"it", "ko-grammar"},
		"ko-grammar-fr": {"fr", "ko-grammar"},
		"ko-grammar-ru": {"ru", "ko-grammar"},
		"zh-grammar-de": {"de", "zh-grammar"},
		"zh-grammar-hr": {"hr", "zh-grammar"},
		"zh-grammar-ja": {"ja", "zh-grammar"},
		"zh-grammar-ko": {"ko", "zh-grammar"},
		"zh-grammar-es": {"es", "zh-grammar"},
		"zh-grammar-ru": {"ru", "zh-grammar"},
		"ja-grammar-de": {"de", "ja-grammar"},
		"ja-grammar-hr": {"hr", "ja-grammar"},
		"ja-grammar-zh": {"zh", "ja-grammar"},
		"ja-grammar-ko": {"ko", "ja-grammar"},
		"ja-grammar-es": {"es", "ja-grammar"},
		"ja-grammar-ru": {"ru", "ja-grammar"},
		"de-grammar-hr": {"hr", ""},
		"de-grammar-en": {"en", "de-grammar-hr"},
		"ru-grammar":    {"en", ""},
		"pt-grammar":    {"en", ""},
		"ko-grammar":    {"en", ""},
		"es-grammar-de": {"de", "es-grammar"},
		"es-grammar":    {"en", ""},
		"ms-grammar":    {"en", ""},
		"lt-grammar":    {"en", ""},
		"en-grammar-de": {"de", ""},
		"en-grammar-hr": {"hr", "en-grammar-de"},
		"ru-grammar-hr": {"hr", "ru-grammar"},
		"lt-grammar-de": {"de", "lt-grammar"},
		"lt-grammar-hr": {"hr", "lt-grammar"},
		"lt-grammar-es": {"es", "lt-grammar"},
		"lt-grammar-fr": {"fr", "lt-grammar"},
		"lt-grammar-it": {"it", "lt-grammar"},
		"lt-grammar-pt": {"pt", "lt-grammar"},
		"ms-grammar-de": {"de", "ms-grammar"},
		"ms-grammar-hr": {"hr", "ms-grammar"},
		"de-grammar-ru": {"ru", "de-grammar-hr"},
		"de-grammar-es": {"es", "de-grammar-hr"},
		"de-grammar-it": {"it", "de-grammar-hr"},
		"en-grammar-es": {"es", "en-grammar-de"},
		"en-grammar-zh": {"zh", "en-grammar-de"},
		"en-grammar-ja": {"ja", "en-grammar-de"},
		"ru-grammar-zh": {"zh", "ru-grammar"},
		"ru-grammar-lt": {"lt", "ru-grammar"},
		"ru-grammar-es": {"es", "ru-grammar"},
		"ru-grammar-fr": {"fr", "ru-grammar"},
		"ru-grammar-it": {"it", "ru-grammar"},
		"ru-grammar-pt": {"pt", "ru-grammar"},
		"ms-grammar-zh": {"zh", "ms-grammar"},
		"ms-grammar-es": {"es", "ms-grammar"},
		"ms-grammar-fr": {"fr", "ms-grammar"},
		"ms-grammar-it": {"it", "ms-grammar"},
		"ms-grammar-pt": {"pt", "ms-grammar"},
		"en-grammar-ko": {"ko", "en-grammar-de"},
		"de-grammar-fr": {"fr", "de-grammar-hr"},
		"en-grammar-pt": {"pt", "en-grammar-de"},
		"de-grammar-pt": {"pt", "de-grammar-hr"},
		"de-grammar-zh": {"zh", "de-grammar-hr"},
		"en-grammar-ru": {"ru", "en-grammar-de"},
		"en-grammar-fr": {"fr", "en-grammar-de"},
		"en-grammar-it": {"it", "en-grammar-de"},
		"de-grammar-ja": {"ja", "de-grammar-hr"},
		"de-grammar-ko": {"ko", "de-grammar-hr"},
		"it-grammar":    {"en", ""},
		"it-grammar-de": {"de", "it-grammar"},
		"fr-grammar":    {"en", ""},
		"fr-grammar-de": {"de", "fr-grammar"},
		"es-grammar-hr": {"hr", "es-grammar"},
		"es-grammar-fr": {"fr", "es-grammar"},
		"es-grammar-it": {"it", "es-grammar"},
		"es-grammar-pt": {"pt", "es-grammar"},
		"es-grammar-ja": {"ja", "es-grammar"},
		"es-grammar-ko": {"ko", "es-grammar"},
		"es-grammar-zh": {"zh", "es-grammar"},
		"es-grammar-ru": {"ru", "es-grammar"},
		"pt-grammar-hr": {"hr", "pt-grammar"},
		"pt-grammar-es": {"es", "pt-grammar"},
		"pt-grammar-fr": {"fr", "pt-grammar"},
		"pt-grammar-it": {"it", "pt-grammar"},
		"pt-grammar-ja": {"ja", "pt-grammar"},
		"pt-grammar-ko": {"ko", "pt-grammar"},
		"pt-grammar-zh": {"zh", "pt-grammar"},
		"pt-grammar-ru": {"ru", "pt-grammar"},
		"fr-grammar-hr": {"hr", "fr-grammar"},
		"fr-grammar-es": {"es", "fr-grammar"},
		"fr-grammar-it": {"it", "fr-grammar"},
		"fr-grammar-pt": {"pt", "fr-grammar"},
		"fr-grammar-ja": {"ja", "fr-grammar"},
		"fr-grammar-ko": {"ko", "fr-grammar"},
		"fr-grammar-zh": {"zh", "fr-grammar"},
		"fr-grammar-ru": {"ru", "fr-grammar"},
		"it-grammar-hr": {"hr", "it-grammar"},
		"it-grammar-es": {"es", "it-grammar"},
		"it-grammar-fr": {"fr", "it-grammar"},
		"it-grammar-pt": {"pt", "it-grammar"},
		"it-grammar-ja": {"ja", "it-grammar"},
		"it-grammar-ko": {"ko", "it-grammar"},
		"it-grammar-zh": {"zh", "it-grammar"},
		"it-grammar-ru": {"ru", "it-grammar"},
		"zh-grammar":    {"en", ""},
		"ja-grammar":    {"en", ""},
	}
	seen := 0
	for _, d := range dirs {
		pk, err := pack.LoadPack(filepath.Join(root, d.Name()))
		if err != nil || pk.Manifest.Type != pack.TypeGrammar {
			continue
		}
		m := pk.Manifest
		if w, ok := want[m.ID]; ok {
			seen++
			if m.Gloss() != w[0] || m.TranslationOf != w[1] {
				t.Errorf("%s: glossLanguage %q, translationOf %q; want %q, %q", m.ID, m.Gloss(), m.TranslationOf, w[0], w[1])
			}
		}
		if m.TranslationOf == "" {
			continue
		}
		src, srcData := load(m.TranslationOf)
		_, data := load(m.ID)
		if src.Manifest.Type != pack.TypeGrammar || src.Manifest.Language != m.Language || src.Manifest.Gloss() == m.Gloss() || src.Manifest.TranslationOf != "" {
			t.Errorf("%s: translationOf %s is not a grammar pack of its own in %s in another explanation language", m.ID, m.TranslationOf, m.Language)
			continue
		}
		levels := map[string]string{}
		for _, l := range srcData.Lessons {
			levels[l.ID] = l.Level
		}
		for _, l := range data.Lessons {
			if lv, ok := levels[l.ID]; !ok || lv != l.Level {
				t.Errorf("%s: lesson %s (%s) is not a lesson of %s at that level", m.ID, l.ID, l.Level, m.TranslationOf)
			}
		}
		// A workspace sees one pack of the group, so a lesson the translation lacks would vanish for it.
		if len(data.Lessons) != len(srcData.Lessons) {
			t.Errorf("%s has %d lessons, %s %d: a translation has every lesson of its source", m.ID, len(data.Lessons), m.TranslationOf, len(srcData.Lessons))
		}
	}
	if seen != len(want) {
		t.Errorf("found %d of the %d expected grammar packs", seen, len(want))
	}

	// The listing carries both; with only the translation installed, a lesson
	// of the source (a point names it) opens in the translation.
	sqlDB := dbtest.Open(t)
	onlyDE, _ := load("ru-grammar-de")
	if _, err := grammar.Import(t.Context(), sqlDB, onlyDE); err != nil {
		t.Fatal(err)
	}
	_, deData := load("ru-grammar-de")
	first := deData.Lessons[0].ID
	view, err := grammar.LessonByID(t.Context(), sqlDB, "ru-grammar", first)
	if err != nil || view.Pack.PackID != "ru-grammar-de" || view.Lesson.ID != first {
		t.Fatalf("LessonByID(ru-grammar, %s) with only ru-grammar-de = %s %s, %v", first, view.Pack.PackID, view.Lesson.ID, err)
	}
	if _, err := grammar.LessonByID(t.Context(), sqlDB, "ru-grammar", "no-such-lesson"); err != grammar.ErrNotFound {
		t.Errorf("an unknown lesson = %v, want ErrNotFound", err)
	}
	for _, id := range []string{"ru-grammar", "ru-grammar-de"} {
		pk, _ := load(id)
		if _, err := grammar.Import(t.Context(), sqlDB, pk); err != nil {
			t.Fatal(err)
		}
	}
	packs, err := grammar.ListPacks(t.Context(), sqlDB, "ru")
	if err != nil || len(packs) != 2 {
		t.Fatalf("ListPacks = %d packs, %v", len(packs), err)
	}
	if p := packs[0]; p.PackID != "ru-grammar" || p.GlossLanguage != "en" || p.TranslationOf != "" {
		t.Errorf("packs[0] = %s %q %q", p.PackID, p.GlossLanguage, p.TranslationOf)
	}
	if p := packs[1]; p.PackID != "ru-grammar-de" || p.GlossLanguage != "de" || p.TranslationOf != "ru-grammar" {
		t.Errorf("packs[1] = %s %q %q", p.PackID, p.GlossLanguage, p.TranslationOf)
	}
}

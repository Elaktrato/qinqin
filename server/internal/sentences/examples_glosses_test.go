package sentences_test

import (
	"slices"
	"testing"

	"qinqin/internal/lexicon"
	"qinqin/internal/sentences"
)

// An AI example request is never given a folded slang or vulgar gloss (#345).
func TestExampleRequestLeavesFoldedGlossesOut(t *testing.T) {
	e := lexicon.Entry{Language: "zh", Kind: "character", Key: "鸡", Forms: []lexicon.Form{{Text: "鸡"}}, Senses: []lexicon.Sense{
		{Glosses: []string{"fowl", "chicken", "(slang) prostitute"}},
	}}
	r := sentences.RequestFor(e, nil, "HSK 1", true, "en")
	if !slices.Equal(r.Glosses, []string{"fowl", "chicken"}) {
		t.Errorf("glosses %q", r.Glosses)
	}
}

// #373, #503: a short sense folds nothing and keeps its place in the stored
// order: an AI example request is given the dictionary's meaning, then the
// short one, slang left out.
func TestExampleRequestKeepsTheShortSenseInItsPlace(t *testing.T) {
	e := lexicon.Entry{Language: "ja", Kind: "word", Key: "j:1", Forms: []lexicon.Form{{Text: "会う"}}, Senses: []lexicon.Sense{
		{Glosses: []string{"to encounter", "(slang) to date"}},
		{Tags: []string{lexicon.TagShort}, Glosses: []string{"to meet"}},
	}}
	r := sentences.RequestFor(e, nil, "N5", true, "en")
	if !slices.Equal(r.Glosses, []string{"to encounter", "to meet"}) {
		t.Errorf("glosses %q", r.Glosses)
	}
}

// An AI example or translation request is given the glosses of the caller's
// gloss language first, then English, whatever dictionary was installed
// first (docs/contracts/senses, "Server lists").
func TestExampleRequestPrefersTheGlossLanguage(t *testing.T) {
	e := lexicon.Entry{Language: "ja", Kind: "word", Key: "j:1", Forms: []lexicon.Form{{Text: "会う"}}, Senses: []lexicon.Sense{
		{DictionaryID: 1, GlossLanguage: "es", Glosses: []string{"encontrarse"}},
		{DictionaryID: 2, Glosses: []string{"to meet"}},
	}}
	if r := sentences.RequestFor(e, nil, "N5", true, "en"); !slices.Equal(r.Glosses, []string{"to meet", "encontrarse"}) {
		t.Errorf("en: glosses %q", r.Glosses)
	}
	if r := sentences.RequestFor(e, nil, "N5", true, "es"); !slices.Equal(r.Glosses, []string{"encontrarse", "to meet"}) {
		t.Errorf("es: glosses %q", r.Glosses)
	}
	if r := sentences.TranslateRequestFor(e, "駅で会う", "en-GB"); !slices.Equal(r.Glosses, []string{"to meet", "encontrarse"}) {
		t.Errorf("translation en-GB: glosses %q", r.Glosses)
	}
}

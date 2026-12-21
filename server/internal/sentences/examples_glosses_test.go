package sentences_test

import (
	"slices"
	"testing"

	"qinqin/internal/lexicon"
	"qinqin/internal/sentences"
)

// An AI example request is never given a folded vulgar gloss (#345).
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
// short one, a vulgar gloss left out (slang would keep its place, #789).
func TestExampleRequestKeepsTheShortSenseInItsPlace(t *testing.T) {
	e := lexicon.Entry{Language: "ja", Kind: "word", Key: "j:1", Forms: []lexicon.Form{{Text: "会う"}}, Senses: []lexicon.Sense{
		{Glosses: []string{"to encounter", "(vulgar) to hook up"}},
		{Tags: []string{lexicon.TagShort}, Glosses: []string{"to meet"}},
	}}
	r := sentences.RequestFor(e, nil, "N5", true, "en")
	if !slices.Equal(r.Glosses, []string{"to encounter", "to meet"}) {
		t.Errorf("glosses %q", r.Glosses)
	}
}

// An AI example or translation request is given the English glosses first,
// as its prompt asks for English: the handlers pass "en" whatever the
// caller's gloss language (Spanish here), even when the Spanish dictionary
// was installed first (docs/contracts/senses, "Server lists"). The parameter
// itself still ranks the language it names first.
func TestExampleRequestPrefersTheGlossLanguage(t *testing.T) {
	e := lexicon.Entry{Language: "ja", Kind: "word", Key: "j:1", Forms: []lexicon.Form{{Text: "会う"}}, Senses: []lexicon.Sense{
		{DictionaryID: 1, GlossLanguage: "es", Glosses: []string{"encontrarse"}},
		{DictionaryID: 2, Glosses: []string{"to meet"}},
	}}
	if r := sentences.RequestFor(e, nil, "N5", true, "en"); !slices.Equal(r.Glosses, []string{"to meet", "encontrarse"}) {
		t.Errorf("examples, es caller: glosses %q", r.Glosses)
	}
	if r := sentences.TranslateRequestFor(e, "駅で会う", "en"); !slices.Equal(r.Glosses, []string{"to meet", "encontrarse"}) {
		t.Errorf("translation, es caller: glosses %q", r.Glosses)
	}
	if r := sentences.RequestFor(e, nil, "N5", true, "es"); !slices.Equal(r.Glosses, []string{"encontrarse", "to meet"}) {
		t.Errorf("es parameter: glosses %q", r.Glosses)
	}
}

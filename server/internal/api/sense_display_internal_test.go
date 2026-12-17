package api

import (
	"reflect"
	"testing"

	"qinqin/internal/lexicon"
)

// 鸡 as CC-CEDICT imports it (one sense per line) under dictionary 1, and a
// second dictionary that glosses it too.
var jiSenses = []lexicon.Sense{
	{DictionaryID: 1, Glosses: []string{"(slang) prostitute"}},
	{DictionaryID: 1, Glosses: []string{"fowl", "chicken"}},
	{DictionaryID: 2, Glosses: []string{"(vulgar) whore"}},
	{DictionaryID: 3, Glosses: []string{"hen"}},
}

// The one gloss a list shows follows the sense display rule (#345,
// docs/contracts/senses): never a folded slang or vulgar line.
func TestListGlossesFollowTheSenseDisplayRule(t *testing.T) {
	e := lexicon.Entry{Senses: jiSenses}
	if g := firstGloss(e, "en"); g != "fowl" {
		t.Errorf("firstGloss = %q, want fowl", g)
	}
	if g := firstEntryGloss(e, "en"); g != "fowl" {
		t.Errorf("firstEntryGloss = %q, want fowl", g)
	}
	want := []searchGloss{{DictionaryID: 1, Gloss: "fowl", GlossLanguage: "en"}, {DictionaryID: 3, Gloss: "hen", GlossLanguage: "en"}}
	if got := firstGlosses(e, "en"); !reflect.DeepEqual(got, want) {
		t.Errorf("firstGlosses = %+v, want %+v", got, want)
	}
	only := lexicon.Entry{Senses: []lexicon.Sense{{DictionaryID: 1, Glosses: []string{"penis (vulgar)"}}}}
	if g := firstGloss(only, "en"); g != "penis (vulgar)" {
		t.Errorf("an entry with only a vulgar sense shows it: %q", g)
	}
	if got := firstGlosses(only, "en"); len(got) != 1 || got[0].Gloss != "penis (vulgar)" {
		t.Errorf("firstGlosses of a vulgar-only entry = %+v", got)
	}
	if got := firstGlosses(lexicon.Entry{}, "en"); got == nil || len(got) != 0 {
		t.Errorf("firstGlosses of no senses = %#v", got)
	}
}

// #373: a short sense is the one gloss of a list; search hits keep the first
// gloss of every dictionary, in the stored dictionary order (#503: a short
// dictionary no longer comes first).
func TestListGlossesWithAShortSense(t *testing.T) {
	e := lexicon.Entry{Senses: []lexicon.Sense{
		{DictionaryID: 1, Glosses: []string{"to encounter", "to meet"}},
		{DictionaryID: 1, Glosses: []string{"(slang) to date"}},
		{DictionaryID: 2, Tags: []string{lexicon.TagShort}, Glosses: []string{"to meet"}},
	}}
	if g := firstGloss(e, "en"); g != "to meet" {
		t.Errorf("firstGloss = %q, want the short one", g)
	}
	want := []searchGloss{{DictionaryID: 1, Gloss: "to encounter", GlossLanguage: "en"}, {DictionaryID: 2, Gloss: "to meet", GlossLanguage: "en"}}
	if got := firstGlosses(e, "en"); !reflect.DeepEqual(got, want) {
		t.Errorf("firstGlosses = %+v, want %+v", got, want)
	}
}

// A server list picks the gloss of the caller's interface language first,
// then English, whatever the dictionary ids: a Spanish JMdict installed
// before the English one answers neither an English nor a German reader.
func TestListGlossesPreferTheGlossLanguage(t *testing.T) {
	e := lexicon.Entry{Senses: []lexicon.Sense{
		{DictionaryID: 1, GlossLanguage: "es", Glosses: []string{"escuela"}},
		{DictionaryID: 2, GlossLanguage: "de", Glosses: []string{"Schule"}},
		{DictionaryID: 3, GlossLanguage: "en", Glosses: []string{"school"}},
		{DictionaryID: 4, GlossLanguage: "fr", Glosses: []string{"école"}},
	}}
	for _, c := range []struct {
		lang, gloss string
		ids         []int64
	}{
		{"en", "school", []int64{3, 1, 2, 4}},
		{"es", "escuela", []int64{1, 3, 2, 4}},
		{"de", "Schule", []int64{2, 3, 1, 4}},
		{"zh-Hans", "school", []int64{3, 1, 2, 4}},
	} {
		if g := firstGloss(e, c.lang); g != c.gloss {
			t.Errorf("firstGloss(%s) = %q, want %q", c.lang, g, c.gloss)
		}
		if g := firstEntryGloss(e, c.lang); g != c.gloss {
			t.Errorf("firstEntryGloss(%s) = %q, want %q", c.lang, g, c.gloss)
		}
		// Every dictionary keeps its gloss (no cap): the client's own order
		// finds the one it puts first.
		var ids []int64
		for _, g := range firstGlosses(e, c.lang) {
			ids = append(ids, g.DictionaryID)
		}
		if !reflect.DeepEqual(ids, c.ids) {
			t.Errorf("firstGlosses(%s) dictionaries = %v, want %v", c.lang, ids, c.ids)
		}
	}
}

package lexicon_test

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"

	"qinqin/internal/lexicon"
)

// senseDisplayFixture is docs/contracts/senses/display.json.
type senseDisplayFixture struct {
	Rule             string   `json:"rule"`
	ExplicitWords    map[string]struct {
		Always []string `json:"always"`
		Topic  []string `json:"topic"`
	} `json:"explicitWords"`
	VulgarCharacters []string `json:"vulgarCharacters"`
	LabelWords       struct {
		Slur        []string `json:"slur"`
		Vulg        []string `json:"vulg"`
		Derog       []string `json:"derog"`
		NotLabels   []string `json:"notLabels"`
		Qualifiers  []string `json:"qualifiers"`
		Negations   []string `json:"negations"`
		Diminutives []string `json:"diminutives"`
		Euphemisms  []string `json:"euphemisms"`
	} `json:"labelWords"`
	GlossMarks []struct {
		Gloss         string   `json:"gloss"`
		Tags          []string `json:"tags"`
		GlossLanguage string   `json:"glossLanguage"`
		Mark          *string  `json:"mark"`
	} `json:"glossMarks"`
	MinorPrefixes []string `json:"minorPrefixes"`
	MinorTags     []string `json:"minorTags"`
	Cases         []struct {
		Name   string `json:"name"`
		Pinned string `json:"pinned"`
		Senses []struct {
			DictionaryID  int64    `json:"dictionaryId"`
			GlossLanguage string   `json:"glossLanguage"`
			Tags          []string `json:"tags"`
			Glosses       []string `json:"glosses"`
		} `json:"senses"`
		Units []struct {
			Sense   int      `json:"sense"`
			Class   string   `json:"class"`
			Mark    *string  `json:"mark"`
			Folded  bool     `json:"folded"`
			Glosses []string `json:"glosses"`
		} `json:"units"`
		Gloss string `json:"gloss"`
	} `json:"cases"`
}

func readSenseDisplayFixture(t *testing.T) senseDisplayFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/senses/display.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx senseDisplayFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if fx.Rule != "senses/display" || len(fx.Cases) < 15 {
		t.Fatalf("fixture %q with %d cases", fx.Rule, len(fx.Cases))
	}
	return fx
}

func TestDisplaySensesFixture(t *testing.T) {
	fx := readSenseDisplayFixture(t)
	for _, c := range fx.Cases {
		senses := make([]lexicon.Sense, len(c.Senses))
		for i, s := range c.Senses {
			senses[i] = lexicon.Sense{DictionaryID: s.DictionaryID, GlossLanguage: s.GlossLanguage, Tags: s.Tags, Glosses: s.Glosses}
		}
		got := lexicon.DisplaySenses(senses, c.Pinned)
		want := make([]lexicon.SenseUnit, len(c.Units))
		for i, u := range c.Units {
			want[i] = lexicon.SenseUnit{Sense: u.Sense, Class: u.Class, Folded: u.Folded, Glosses: u.Glosses}
			if u.Mark != nil {
				want[i].Mark = *u.Mark
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s:\n got %+v\nwant %+v", c.Name, got, want)
		}
		if g := lexicon.DisplayGloss(senses, c.Pinned); g != c.Gloss {
			t.Errorf("%s: DisplayGloss = %q, want %q", c.Name, g, c.Gloss)
		}
	}
}

// The fixture's lists are the implementation's lists.
func TestDisplaySensesLists(t *testing.T) {
	fx := readSenseDisplayFixture(t)
	if len(fx.ExplicitWords) != len(lexicon.ExplicitWords) {
		t.Errorf("explicit words: fixture languages %v, code %v", fx.ExplicitWords, lexicon.ExplicitWords)
	}
	for lang, l := range fx.ExplicitWords {
		code := lexicon.ExplicitWords[lang]
		if !slices.Equal(l.Always, code.Always) || !slices.Equal(l.Topic, code.Topic) {
			t.Errorf("explicit words %s: fixture %v, code %+v", lang, l, code)
		}
	}
	if !slices.Equal(fx.VulgarCharacters, lexicon.VulgarCharacters) {
		t.Errorf("vulgar characters: fixture %v, code %v", fx.VulgarCharacters, lexicon.VulgarCharacters)
	}
	for _, l := range []struct {
		name          string
		fixture, code []string
	}{
		{"slur", fx.LabelWords.Slur, lexicon.SlurLabelWords},
		{"vulg", fx.LabelWords.Vulg, lexicon.VulgarLabelWords},
		{"derog", fx.LabelWords.Derog, lexicon.DerogatoryLabelWords},
		{"notLabels", fx.LabelWords.NotLabels, lexicon.NotLabelWords},
		{"qualifiers", fx.LabelWords.Qualifiers, lexicon.QualifierWords},
		{"negations", fx.LabelWords.Negations, lexicon.NegationWords},
		{"diminutives", fx.LabelWords.Diminutives, lexicon.DiminutiveWords},
		{"euphemisms", fx.LabelWords.Euphemisms, lexicon.EuphemismWords},
	} {
		if !slices.Equal(l.fixture, l.code) {
			t.Errorf("label words %s: fixture %v, code %v", l.name, l.fixture, l.code)
		}
	}
	if !slices.Equal(fx.MinorPrefixes, lexicon.MinorPrefixes) {
		t.Errorf("minor prefixes: fixture %v, code %v", fx.MinorPrefixes, lexicon.MinorPrefixes)
	}
	if !slices.Equal(fx.MinorTags, lexicon.MinorTags) {
		t.Errorf("minor tags: fixture %v, code %v", fx.MinorTags, lexicon.MinorTags)
	}
}

// The label audit (#789): every kind of label note of the shipped CC-CEDICT
// and of the Wiktionary meaning packs, with the rude mark it gives.
func TestGlossMarksFixture(t *testing.T) {
	fx := readSenseDisplayFixture(t)
	if len(fx.GlossMarks) < 50 {
		t.Fatalf("%d gloss marks", len(fx.GlossMarks))
	}
	for _, c := range fx.GlossMarks {
		want := ""
		if c.Mark != nil {
			want = *c.Mark
		}
		if got := lexicon.GlossRudeMark(lexicon.Sense{Tags: c.Tags, GlossLanguage: c.GlossLanguage, Glosses: []string{c.Gloss}}, c.Gloss); got != want {
			t.Errorf("%q %v %s: mark %q, want %q", c.Gloss, c.Tags, c.GlossLanguage, got, want)
		}
	}
}

// The sense of a unit indexes the input, so a caller reaches its dictionary.
func TestDisplaySensesKeepDictionaries(t *testing.T) {
	senses := []lexicon.Sense{
		{DictionaryID: 1, Glosses: []string{"(slang) prostitute"}},
		{DictionaryID: 2, Glosses: []string{"chicken"}},
	}
	units := lexicon.DisplaySenses(senses, "")
	if len(units) != 2 || senses[units[0].Sense].DictionaryID != 2 || !units[1].Folded {
		t.Fatalf("units %+v", units)
	}
}

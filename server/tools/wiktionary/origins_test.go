package main

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"qinqin/internal/origins"
)

// convertFixture is docs/contracts/origins/convert.json.
type convertFixture struct {
	Section struct {
		Lang     string `json:"lang"`
		LangCode string `json:"langCode"`
	} `json:"section"`
	Cases []struct {
		Name      string          `json:"name"`
		Entry     json.RawMessage `json:"entry"`
		Record    *origins.Record `json:"record"`
		Skip      string          `json:"skip"`
		Truncated bool            `json:"truncated"`
	} `json:"cases"`
}

func loadConvert(t *testing.T) convertFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/origins/convert.json")
	if err != nil {
		t.Fatal(err)
	}
	var f convertFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Cases) == 0 {
		t.Fatal("no cases")
	}
	return f
}

func TestExtractOriginFollowsTheContract(t *testing.T) {
	f := loadConvert(t)
	for _, c := range f.Cases {
		e, err := decodeEntry(c.Entry)
		if err != nil {
			t.Fatalf("%s: %v", c.Name, err)
		}
		got := extractOrigin(e, f.Section.LangCode)
		if c.Record == nil {
			if got.skip == "" {
				t.Errorf("%s: extracted %+v, want a skip", c.Name, got.rec)
			} else if c.Skip != "" && got.skip != c.Skip {
				t.Errorf("%s: skip %q, want %q", c.Name, got.skip, c.Skip)
			}
			continue
		}
		if got.skip != "" {
			t.Errorf("%s: skipped (%s)", c.Name, got.skip)
			continue
		}
		if !reflect.DeepEqual(got.rec, *c.Record) {
			t.Errorf("%s:\n got %+v\nwant %+v", c.Name, got.rec, *c.Record)
		}
		if got.truncated != c.Truncated {
			t.Errorf("%s: truncated %v, want %v", c.Name, got.truncated, c.Truncated)
		}
		if err := got.rec.Validate(); err != nil {
			t.Errorf("%s: %v", c.Name, err)
		}
	}
}

func TestExtractOriginEdges(t *testing.T) {
	base := kEntry{Word: "日", LangCode: "zh", Pos: "character"}
	// Control and bidi characters are removed and whitespace runs collapsed.
	e := base
	e.EtymologyText = "Pictogram (象形)\u202e –\t\tthe  sun."
	if got := extractOrigin(e, "zh"); got.rec.Text != "Pictogram (象形) – the sun." {
		t.Errorf("cleaned text %q", got.rec.Text)
	}
	// A text over the cap with no sentence end that fits is skipped.
	e = base
	e.EtymologyText = "Pictogram " + strings.Repeat("x", origins.MaxTextBytes)
	if got := extractOrigin(e, "zh"); got.skip != skipTooLong {
		t.Errorf("long text: %+v", got)
	}
	// An overlong gloss is dropped, the component kept.
	e = kEntry{Word: "好", LangCode: "zh", EtymologyText: "Ideogrammic compound (會意 / 会意): 女 + 子.",
		EtymologyTemplates: []kTemplate{{Name: "Han compound", Args: map[string]string{"1": "女", "2": "子", "t1": strings.Repeat("w", origins.MaxGlossBytes+1)},
			Expansion: "Ideogrammic compound (會意 / 会意): 女 + 子"}}}
	got := extractOrigin(e, "zh")
	if len(got.rec.Components) != 2 || got.rec.Components[0].Gloss != "" {
		t.Errorf("long gloss: %+v", got.rec.Components)
	}
	// More than MaxComponents parts: no breakdown.
	args := map[string]string{}
	var parts []string
	for i := range origins.MaxComponents + 1 {
		args[itoa(i+1)] = "木"
		parts = append(parts, "木")
	}
	exp := "Ideogrammic compound (會意 / 会意): " + strings.Join(parts, " + ")
	e = kEntry{Word: "森", LangCode: "zh", EtymologyText: exp + ".", EtymologyTemplates: []kTemplate{{Name: "Han compound", Args: args, Expansion: exp}}}
	if got := extractOrigin(e, "zh"); got.rec.Components != nil || !got.droppedComponents {
		t.Errorf("many parts: %+v", got)
	}
	// Template names of an entry without a glyph origin are reported.
	e = base
	e.EtymologyText = "From Old Chinese."
	e.EtymologyTemplates = []kTemplate{{Name: "och-l"}, {Name: "Han etym"}}
	if got := extractOrigin(e, "zh"); got.skip != skipNoGlyph || !reflect.DeepEqual(got.templates, []string{"och-l", "Han etym"}) {
		t.Errorf("no glyph origin: %+v", got)
	}
}

func itoa(i int) string {
	b, _ := json.Marshal(i)
	return string(b)
}

func TestDecodeEntryIsTolerant(t *testing.T) {
	// Non-string template arguments are left out; unknown fields ignored.
	e, err := decodeEntry([]byte(`{"word":"日","lang_code":"zh","surprise":[1],"etymology_templates":[{"name":"liushu","args":{"1":"pic","n":3},"expansion":"Pictogram (象形)"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if e.EtymologyTemplates[0].Args["1"] != "pic" || len(e.EtymologyTemplates[0].Args) != 1 {
		t.Errorf("args %v", e.EtymologyTemplates[0].Args)
	}
	if _, err := decodeEntry([]byte(`{"word": 3}`)); err == nil {
		t.Error("a word that is not a string decoded")
	}
}

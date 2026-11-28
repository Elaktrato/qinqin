package lexicon_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/lexicon"
)

// displayFixture is docs/contracts/frequency/display-form.json.
type displayFixture struct {
	Rule  string `json:"rule"`
	Joyo  string `json:"joyo"`
	Cases []struct {
		Name  string `json:"name"`
		Forms []struct {
			Text  string   `json:"text"`
			Flags []string `json:"flags"`
		} `json:"forms"`
		Readings []struct {
			Type  string   `json:"type"`
			Value string   `json:"value"`
			Flags []string `json:"flags"`
		} `json:"readings"`
		Senses []struct {
			Tags []string `json:"tags"`
		} `json:"senses"`
		ListForm string `json:"listForm"`
		Expected string `json:"expected"`
	} `json:"cases"`
}

func TestDisplayFormFixture(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/frequency/display-form.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx displayFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if fx.Rule != "frequency/display-form" || len(fx.Cases) < 20 {
		t.Fatalf("fixture %q with %d cases", fx.Rule, len(fx.Cases))
	}
	for _, c := range fx.Cases {
		var e lexicon.Entry
		for _, f := range c.Forms {
			e.Forms = append(e.Forms, lexicon.Form{Text: f.Text, Flags: f.Flags})
		}
		for _, r := range c.Readings {
			e.Readings = append(e.Readings, lexicon.Reading{Type: r.Type, Value: r.Value, Flags: r.Flags})
		}
		for _, s := range c.Senses {
			e.Senses = append(e.Senses, lexicon.Sense{Tags: s.Tags})
		}
		if got := e.DisplayForm(c.ListForm); got != c.Expected {
			t.Errorf("%s: DisplayForm(%q) = %q, want %q", c.Name, c.ListForm, got, c.Expected)
		}
		if c.ListForm == "" {
			if got := e.Headword(); got != c.Expected {
				t.Errorf("%s: Headword() = %q, want %q", c.Name, got, c.Expected)
			}
		}
	}
}

// TestJoyoKanji: the jōyō list of the display form rule (#350) is the
// fixture's, and the bundled joyo-grades pack's 2,136 kanji (KANJIDIC2's
// grades 1–6 and 8) plus the table's four allowed forms 叱 填 剥 頬.
func TestJoyoKanji(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/frequency/display-form.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx displayFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if lexicon.JoyoKanji() != fx.Joyo {
		t.Fatalf("lexicon.JoyoKanji differs from the fixture's joyo")
	}
	raw, err = os.ReadFile("../../../plugins/data/joyo-grades/levels.json")
	if err != nil {
		t.Fatal(err)
	}
	var pack struct {
		Levels []struct {
			Entries []string `json:"entries"`
		} `json:"levels"`
	}
	if err := json.Unmarshal(raw, &pack); err != nil {
		t.Fatal(err)
	}
	want := map[rune]bool{'叱': true, '填': true, '剥': true, '頬': true}
	for _, l := range pack.Levels {
		for _, e := range l.Entries {
			for _, r := range e {
				want[r] = true
			}
		}
	}
	got := map[rune]bool{}
	for _, r := range lexicon.JoyoKanji() {
		got[r] = true
	}
	if len(got) != 2140 || len(want) != 2140 {
		t.Fatalf("jōyō list %d, pack plus allowed forms %d; want 2,140", len(got), len(want))
	}
	for r := range want {
		if !got[r] || !lexicon.Joyo(r) {
			t.Errorf("%c of joyo-grades is missing", r)
		}
	}
}

// TestDisplayFormFirstSenseOfAnInstalledDictionary: "the first sense" is
// the first live sense by (dictionary id, ord, id) among the senses of
// installed dictionaries, as Get loads them.
func TestDisplayFormFirstSenseOfAnInstalledDictionary(t *testing.T) {
	st := newStore(t)
	plainDict := addDictionary(t, st, "a-plain")
	ukDict := addDictionary(t, st, "b-uk")
	e := &lexicon.Entry{Language: "ja", Kind: "word", Key: "j:1",
		Forms:    []lexicon.Form{{Text: "犬"}},
		Readings: []lexicon.Reading{{Type: "kana", Value: "いぬ", Plain: "いぬ"}},
		Senses:   []lexicon.Sense{{Glosses: []string{"dog"}}}}
	id := mustPut(t, st, e, plainDict)
	e.Senses = []lexicon.Sense{{Tags: []string{"uk"}, Glosses: []string{"snoop"}}}
	mustPut(t, st, e, ukDict)

	got, err := st.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if w := got.Headword(); w != "犬" {
		t.Errorf("with both dictionaries: %q, want 犬 (the lower dictionary id's sense is first)", w)
	}
	if _, err := st.DB.Exec(`UPDATE dictionaries SET deleted_at = '2026-02-01T00:00:00Z' WHERE id = ?`, plainDict); err != nil {
		t.Fatal(err)
	}
	if got, err = st.Get(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if w := got.Headword(); w != "いぬ" {
		t.Errorf("after uninstalling the first dictionary: %q, want いぬ", w)
	}
}

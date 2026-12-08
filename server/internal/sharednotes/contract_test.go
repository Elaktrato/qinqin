package sharednotes_test

import (
	"encoding/json"
	"os"
	"testing"

	"qinqin/internal/sharednotes"
)

// TestRulesMatchTheContract: docs/contracts/shared-notes/ limits, text and
// language cases are the store's.
func TestRulesMatchTheContract(t *testing.T) {
	read := func(name string, v any) {
		b, err := os.ReadFile("../../../docs/contracts/shared-notes/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(b, v); err != nil {
			t.Fatal(err)
		}
	}
	var api struct {
		Limits struct {
			MaxChars, MaxPerEntry, MaxList, MaxLanguage, MaxForWords int
		} `json:"limits"`
	}
	read("api.json", &api)
	if l := api.Limits; l.MaxChars != sharednotes.MaxChars || l.MaxPerEntry != sharednotes.MaxPerEntry || l.MaxList != sharednotes.MaxList || l.MaxLanguage != sharednotes.MaxLanguage || l.MaxForWords != sharednotes.MaxForWords {
		t.Errorf("limits %+v differ from the store's", l)
	}
	var rules struct {
		Text []struct {
			In   string  `json:"in"`
			Want *string `json:"want"`
		} `json:"text"`
		Language []struct {
			In string `json:"in"`
			OK bool   `json:"ok"`
		} `json:"language"`
	}
	read("rules.json", &rules)
	for _, c := range rules.Text {
		got, err := sharednotes.CleanText(c.In)
		if c.Want == nil {
			if err == nil {
				t.Errorf("CleanText(%q) = %q, want refused", c.In, got)
			}
		} else if err != nil || got != *c.Want {
			t.Errorf("CleanText(%q) = %q, %v, want %q", c.In, got, err, *c.Want)
		}
	}
	for _, c := range rules.Language {
		if sharednotes.ValidLanguage(c.In) != c.OK {
			t.Errorf("ValidLanguage(%q) != %v", c.In, c.OK)
		}
	}
}

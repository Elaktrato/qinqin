package themes

import (
	"encoding/json"
	"os"
	"testing"
)

// TestParseChoiceFollowsTheAppearanceContract replays the theme members of
// docs/contracts/themes/appearance.json's parse cases (#319).
func TestParseChoiceFollowsTheAppearanceContract(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/themes/appearance.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Parse []struct {
			Name   string          `json:"name"`
			Value  json.RawMessage `json:"value"`
			Expect struct {
				Mode  string `json:"mode"`
				Light struct {
					Theme  string  `json:"theme"`
					Accent *string `json:"accent"`
				} `json:"light"`
				Dark struct {
					Theme  string  `json:"theme"`
					Accent *string `json:"accent"`
				} `json:"dark"`
			} `json:"expect"`
		} `json:"parse"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if len(f.Parse) < 10 {
		t.Fatalf("only %d parse cases", len(f.Parse))
	}
	deref := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	for _, c := range f.Parse {
		raw := c.Value
		if string(raw) == "null" {
			raw = nil
		}
		want := ThemeChoice{Mode: c.Expect.Mode,
			Light: SlotChoice{Theme: c.Expect.Light.Theme, Accent: deref(c.Expect.Light.Accent)},
			Dark:  SlotChoice{Theme: c.Expect.Dark.Theme, Accent: deref(c.Expect.Dark.Accent)}}
		if got := ParseChoice(raw); got != want {
			t.Errorf("%s: got %+v, want %+v", c.Name, got, want)
		}
	}
}

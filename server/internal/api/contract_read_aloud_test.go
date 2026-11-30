package api_test

import (
	"encoding/json"
	"math"
	"os"
	"testing"
)

// docs/contracts/reader/read-aloud.json (#232): the server has no read-aloud code (the setting travels in the
// workspace settings, pinned by the merge case of settings/workspace-settings.json), so this pins the fixture's
// own numbers: the shadowing turn rule as the owner set it (1.5x, clamped), and the speed steps within what the
// Android shell's QinqinSpeech accepts (SpeechLangs.rate keeps 0.5..2.0).
func TestContractReadAloud(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/reader/read-aloud.json")
	if err != nil {
		t.Fatal(err)
	}
	var file struct {
		Rule         string `json:"rule"`
		MaxUtterance int    `json:"maxUtterance"`
		Split        []struct {
			Name   string  `json:"name"`
			Expect [][]any `json:"expect"`
		} `json:"split"`
		Shadow struct {
			Factor float64 `json:"factor"`
			MinMs  float64 `json:"minMs"`
			MaxMs  float64 `json:"maxMs"`
			Cases  []struct {
				SpokenMs float64 `json:"spokenMs"`
				Expect   float64 `json:"expect"`
			} `json:"cases"`
		} `json:"shadow"`
		Settings struct {
			Key         string    `json:"key"`
			Rates       []float64 `json:"rates"`
			DefaultRate float64   `json:"defaultRate"`
		} `json:"settings"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	if file.Rule != "reader/read-aloud" || file.Settings.Key != "readAloud" {
		t.Fatalf("rule %q, key %q", file.Rule, file.Settings.Key)
	}
	if file.Shadow.Factor != 1.5 {
		t.Errorf("shadow factor %v, the owner's 1.5", file.Shadow.Factor)
	}
	for _, c := range file.Shadow.Cases {
		want := math.Min(file.Shadow.MaxMs, math.Max(file.Shadow.MinMs, math.Round(file.Shadow.Factor*c.SpokenMs)))
		if c.Expect != want {
			t.Errorf("shadow(%v) = %v in the fixture, the rule gives %v", c.SpokenMs, c.Expect, want)
		}
	}
	found := false
	for i, r := range file.Settings.Rates {
		if r < 0.5 || r > 2.0 {
			t.Errorf("rate %v outside the shell's 0.5..2.0", r)
		}
		if i > 0 && r <= file.Settings.Rates[i-1] {
			t.Errorf("rates not ascending at %v", r)
		}
		found = found || r == file.Settings.DefaultRate
	}
	if !found {
		t.Errorf("default rate %v is not a step", file.Settings.DefaultRate)
	}
	// The shell cuts what it is asked to say at 3000 UTF-16 units (SpeechLangs.MAX_TEXT); an utterance stays far below.
	if file.MaxUtterance <= 0 || file.MaxUtterance*2 > 3000 {
		t.Errorf("maxUtterance %d does not fit the shell's 3000 units", file.MaxUtterance)
	}
	for _, c := range file.Split {
		for _, u := range c.Expect {
			if len(u) != 3 {
				t.Fatalf("%s: utterance %v is not [start, end, text]", c.Name, u)
			}
			start, end := u[0].(float64), u[1].(float64)
			if start < 0 || end <= start || int(end-start) > file.MaxUtterance {
				t.Errorf("%s: utterance %v", c.Name, u)
			}
		}
	}
}

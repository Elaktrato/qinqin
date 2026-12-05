package stages

import (
	"encoding/json"
	"math"
	"os"
	"reflect"
	"testing"
)

type fixture struct {
	Version int              `json:"version"`
	Rule    string           `json:"rule"`
	Order   []Stage          `json:"order"`
	Tokens  map[Stage]string `json:"tokens"`
	Words   struct {
		MatureStabilityDays   float64 `json:"matureStabilityDays"`
		MasteredStabilityDays float64 `json:"masteredStabilityDays"`
		Cases                 []struct {
			Name     string `json:"name"`
			Card     bool   `json:"card"`
			Schedule *struct {
				State     int     `json:"state"`
				Stability float64 `json:"stability"`
			} `json:"schedule"`
			Expect Stage `json:"expect"`
		} `json:"cases"`
	} `json:"words"`
	Characters struct {
		From             map[Stage]float64 `json:"from"`
		MasteryThreshold float64           `json:"masteryThreshold"`
		Cases            []struct {
			Score  float64 `json:"score"`
			Expect Stage   `json:"expect"`
		} `json:"cases"`
	} `json:"characters"`
	MatureOrBeyond map[Stage]bool `json:"matureOrBeyond"`
	Grammar        struct {
		Cases []struct {
			Name      string `json:"name"`
			Practised bool   `json:"practised"`
			Schedule  *struct {
				State     int     `json:"state"`
				Stability float64 `json:"stability"`
			} `json:"schedule"`
			Expect Stage `json:"expect"`
		} `json:"cases"`
	} `json:"grammar"`
	Scripts struct {
		KnownBox int `json:"knownBox"`
		Cases    []struct {
			Box    *int  `json:"box"`
			Expect Stage `json:"expect"`
		} `json:"cases"`
	} `json:"scripts"`
}

func load(t *testing.T) fixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/stages/stages.json")
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	if f.Version != 2 || f.Rule != "stages/stages" {
		t.Fatalf("fixture %d %q", f.Version, f.Rule)
	}
	return f
}

func TestStagesContract(t *testing.T) {
	f := load(t)
	if !reflect.DeepEqual(f.Order, Order) {
		t.Errorf("order %v, want %v", Order, f.Order)
	}
	for _, s := range Order {
		if Token(s) != f.Tokens[s] {
			t.Errorf("token %s = %s, want %s", s, Token(s), f.Tokens[s])
		}
		if MatureOrBeyond(s) != f.MatureOrBeyond[s] {
			t.Errorf("MatureOrBeyond(%s) = %v", s, MatureOrBeyond(s))
		}
	}
	if f.Words.MatureStabilityDays != MatureStabilityDays || f.Words.MasteredStabilityDays != MasteredStabilityDays {
		t.Errorf("word thresholds %v %v", f.Words.MatureStabilityDays, f.Words.MasteredStabilityDays)
	}
	if len(f.Words.Cases) < 8 {
		t.Fatalf("only %d word cases", len(f.Words.Cases))
	}
	for _, c := range f.Words.Cases {
		got := None
		if c.Card {
			if c.Schedule == nil {
				got = Word(false, 0, 0)
			} else {
				got = Word(true, c.Schedule.State, c.Schedule.Stability)
			}
		}
		if got != c.Expect {
			t.Errorf("%s: %s, want %s", c.Name, got, c.Expect)
		}
	}
	if !reflect.DeepEqual(f.Characters.From, CharFrom) || f.Characters.MasteryThreshold != MasteryThreshold {
		t.Errorf("character bands %v %v", f.Characters.From, f.Characters.MasteryThreshold)
	}
	for _, c := range f.Characters.Cases {
		if got := Char(c.Score); got != c.Expect {
			t.Errorf("score %v: %s, want %s", c.Score, got, c.Expect)
		}
	}
}

func TestCharOutsideTheRange(t *testing.T) {
	for score, want := range map[float64]Stage{-5: None, math.NaN(): None, 140: Mastered, 0.5: None} {
		if got := Char(score); got != want {
			t.Errorf("Char(%v) = %s, want %s", score, got, want)
		}
	}
}

func TestGrammarAndScriptStages(t *testing.T) {
	f := load(t)
	if len(f.Grammar.Cases) == 0 || len(f.Scripts.Cases) == 0 {
		t.Fatal("fixture has no grammar or script cases")
	}
	for _, c := range f.Grammar.Cases {
		learned := c.Schedule != nil
		state, stability := 0, 0.0
		if learned {
			state, stability = c.Schedule.State, c.Schedule.Stability
		}
		if got := Grammar(c.Practised, learned, state, stability); got != c.Expect {
			t.Errorf("grammar %s: %s, want %s", c.Name, got, c.Expect)
		}
	}
	if ScriptKnownBox != f.Scripts.KnownBox {
		t.Errorf("ScriptKnownBox %d, want %d", ScriptKnownBox, f.Scripts.KnownBox)
	}
	for _, c := range f.Scripts.Cases {
		seen, box := c.Box != nil, 0
		if seen {
			box = *c.Box
		}
		if got := Script(seen, box); got != c.Expect {
			t.Errorf("script box %v: %s, want %s", c.Box, got, c.Expect)
		}
	}
}

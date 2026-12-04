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
	if f.Version != 1 || f.Rule != "stages/stages" {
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

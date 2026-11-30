package lexicon

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

// docs/contracts/aids/word-map.json, `compounds` (#276): which characters a
// word map looks for, how many words each keeps and their order. The web
// decodes the `map` part (apps/web/src/lib/aids/wordMap.test.ts).
func TestCompoundsContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/aids/word-map.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx struct {
		Rule      string `json:"rule"`
		Compounds struct {
			MaxChars  int `json:"maxChars"`
			MaxTotal  int `json:"maxTotal"`
			MinLength int `json:"minLength"`
			MaxLength int `json:"maxLength"`
			Chars     []struct {
				Name    string   `json:"name"`
				Written string   `json:"written"`
				Expect  []string `json:"expect"`
			} `json:"chars"`
			PerChar []struct {
				Chars  int `json:"chars"`
				Expect int `json:"expect"`
			} `json:"perChar"`
			Rank []struct {
				Name   string `json:"name"`
				Groups [][]struct {
					ID    int64  `json:"id"`
					Text  string `json:"text"`
					Pri   int    `json:"pri"`
					Level *int   `json:"level"`
				} `json:"groups"`
				Expect [][]int64 `json:"expect"`
			} `json:"rank"`
		} `json:"compounds"`
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	c := fx.Compounds
	if fx.Rule != "aids/word-map" || c.MaxChars != maxCompoundChars || c.MaxTotal != maxCompounds ||
		c.MinLength != minCompoundLength || c.MaxLength != maxCompoundLength || len(c.Rank) == 0 {
		t.Fatalf("fixture: %+v", c)
	}
	for _, k := range c.Chars {
		if got := CompoundChars(k.Written); !reflect.DeepEqual(got, k.Expect) && !(len(got) == 0 && len(k.Expect) == 0) {
			t.Errorf("chars %s: %v, want %v", k.Name, got, k.Expect)
		}
	}
	for _, k := range c.PerChar {
		if got := CompoundsPerChar(k.Chars); got != k.Expect {
			t.Errorf("perChar(%d) = %d, want %d", k.Chars, got, k.Expect)
		}
	}
	for _, k := range c.Rank {
		groups := make([][]CompoundCandidate, len(k.Groups))
		for i, g := range k.Groups {
			for _, x := range g {
				level := -1
				if x.Level != nil {
					level = *x.Level
				}
				groups[i] = append(groups[i], CompoundCandidate{ID: x.ID, Text: x.Text, Pri: x.Pri, Level: level})
			}
		}
		picked := RankCompounds(groups, CompoundsPerChar(len(groups)))
		got := make([][]int64, len(picked))
		for i, g := range picked {
			got[i] = []int64{}
			for _, x := range g {
				got[i] = append(got[i], x.ID)
			}
		}
		if !reflect.DeepEqual(got, k.Expect) {
			t.Errorf("rank %s: %v, want %v", k.Name, got, k.Expect)
		}
	}
}

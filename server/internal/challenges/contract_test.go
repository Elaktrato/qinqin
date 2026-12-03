package challenges_test

import (
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"testing"

	"qinqin/internal/challenges"
)

// The contract fixture docs/contracts/challenges/kinds.json: its kinds are
// the store's, and its longest-run and ranking cases hold.
func TestKindsFixture(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/challenges/kinds.json")
	must(t, err)
	var f struct {
		Kinds      []challenges.KindSpec `json:"kinds"`
		LongestRun struct {
			Cases []struct {
				From, To string
				Days     []string
				Expect   int
			} `json:"cases"`
		} `json:"longestRun"`
		Rank struct {
			Cases []struct {
				Rows []struct {
					Kind, Language string
					Target, Amount int
				} `json:"rows"`
				Expect []int `json:"expect"`
			} `json:"cases"`
		} `json:"rank"`
	}
	must(t, json.Unmarshal(b, &f))
	if !reflect.DeepEqual(f.Kinds, challenges.Kinds) {
		t.Errorf("kinds.json %v, server %v", f.Kinds, challenges.Kinds)
	}
	for _, c := range f.LongestRun.Cases {
		days := map[string]bool{}
		for _, d := range c.Days {
			days[d] = true
		}
		if got := challenges.LongestRun(days, date(t, c.From), date(t, c.To)); got != c.Expect {
			t.Errorf("longest run %s..%s = %d, want %d", c.From, c.To, got, c.Expect)
		}
	}
	for _, c := range f.Rank.Cases {
		var rows []challenges.RankRow
		for _, r := range c.Rows {
			rows = append(rows, challenges.RankRow{Kind: r.Kind, Language: r.Language, Target: r.Target, Amount: r.Amount})
		}
		if got := challenges.Rank(rows); fmt.Sprint(got) != fmt.Sprint(c.Expect) {
			t.Errorf("ranks %v, want %v", got, c.Expect)
		}
	}
	if len(f.Rank.Cases) == 0 || len(f.LongestRun.Cases) == 0 {
		t.Error("no cases")
	}
}

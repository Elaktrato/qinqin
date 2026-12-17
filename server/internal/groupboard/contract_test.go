package groupboard_test

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"

	"qinqin/internal/groupboard"
	"qinqin/internal/studyday"
)

// The contract fixture docs/contracts/group-board/api.json: its measures and
// weeks are the package's, and its range and ranking cases hold.
func TestContractFixture(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/group-board/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Measures []string `json:"measures"`
		Weeks    []string `json:"weeks"`
		Ranges   struct {
			Cases []struct {
				Name, Today   string
				Current, Last [2]string
			} `json:"cases"`
		} `json:"ranges"`
		Rank struct {
			Cases []struct {
				Name   string
				Rows   [][3]int  `json:"rows"`
				Expect [][3]*int `json:"expect"`
			} `json:"cases"`
		} `json:"rank"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.Measures, groupboard.Measures) {
		t.Errorf("measures %v, package %v", f.Measures, groupboard.Measures)
	}
	if !slices.Equal(f.Weeks, []string{groupboard.WeekCurrent, groupboard.WeekLast}) {
		t.Errorf("weeks %v", f.Weeks)
	}
	for _, c := range f.Ranges.Cases {
		today, err := studyday.ParseDate(c.Today)
		if err != nil {
			t.Fatal(err)
		}
		for week, want := range map[string][2]string{groupboard.WeekCurrent: c.Current, groupboard.WeekLast: c.Last} {
			from, to, err := groupboard.Range(week, today)
			if err != nil || from.String() != want[0] || to.String() != want[1] {
				t.Errorf("%s %s: %s..%s (%v), want %v", c.Name, week, from, to, err, want)
			}
		}
	}
	if _, _, err := groupboard.Range("next", studyday.Date{}); err == nil {
		t.Error("an unknown week has a range")
	}
	show := func(p *int) string {
		if p == nil {
			return "null"
		}
		return fmt.Sprint(*p)
	}
	for _, c := range f.Rank.Cases {
		rows := make([]groupboard.Numbers, len(c.Rows))
		for i, r := range c.Rows {
			rows[i] = groupboard.Numbers{DaysActive: r[0], Reviews: r[1], StudyMinutes: r[2]}
		}
		got := groupboard.Rank(rows)
		for i, want := range c.Expect {
			g := [3]string{show(got[i].Days), show(got[i].Reviews), show(got[i].Minutes)}
			w := [3]string{show(want[0]), show(want[1]), show(want[2])}
			if g != w {
				t.Errorf("%s row %d: %v, want %v", c.Name, i, g, w)
			}
		}
	}
	if len(f.Ranges.Cases) == 0 || len(f.Rank.Cases) == 0 {
		t.Error("no cases")
	}
}

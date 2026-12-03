package activityfeed_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"qinqin/internal/activityfeed"
)

// TestKindsAndLimitsMatchTheContract: docs/contracts/activity-feed/api.json
// names the same kinds and limits as the package.
func TestKindsAndLimitsMatchTheContract(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/activity-feed/api.json")
	must(t, err)
	var f struct {
		Kinds  []string `json:"kinds"`
		Limits struct {
			WindowDays, MinStreak, MaxItems, MaxItemID int
		} `json:"limits"`
		Visible struct {
			Cases []struct {
				Kinds  activityfeed.KindSet `json:"kinds"`
				Items  []string             `json:"items"`
				Expect []string             `json:"expect"`
			} `json:"cases"`
		} `json:"visible"`
	}
	must(t, json.Unmarshal(b, &f))
	if !slices.Equal(f.Kinds, activityfeed.Kinds) {
		t.Errorf("kinds %v, want %v", f.Kinds, activityfeed.Kinds)
	}
	l := f.Limits
	if l.WindowDays != activityfeed.WindowDays || l.MinStreak != activityfeed.MinStreak || l.MaxItems != activityfeed.MaxItems || l.MaxItemID != activityfeed.MaxItemID {
		t.Errorf("limits %+v", l)
	}
	for _, c := range f.Visible.Cases {
		got := []string{}
		for _, k := range c.Items {
			if c.Kinds.On(k) {
				got = append(got, k)
			}
		}
		if !slices.Equal(got, c.Expect) {
			t.Errorf("visible %+v: %v, want %v", c.Kinds, got, c.Expect)
		}
	}
}

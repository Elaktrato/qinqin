package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"testing"
)

// TestActivityAnswersMatchTheContract: live answers of the sharing, feed,
// preview and reaction routes have exactly the shapes of
// docs/contracts/activity-feed/api.json.
func TestActivityAnswersMatchTheContract(t *testing.T) {
	e := newGroupEnv(t)
	item := e.seenMilestone(e.benID, "streak:30")
	e.shareActivity(e.ben, map[string]bool{"streak": true}, e.group)
	b, err := os.ReadFile("../../../docs/contracts/activity-feed/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	compare := func(name, live string, first bool) {
		t.Helper()
		var f struct {
			Answer any `json:"answer"`
		}
		if err := json.Unmarshal(raw[name], &f); err != nil {
			t.Fatal(name, err)
		}
		want := f.Answer
		if first { // one item: the fixture's first item's shape
			m := want.(map[string]any)
			m["items"] = m["items"].([]any)[:1]
		}
		var v any
		json.Unmarshal([]byte(live), &v)
		var a, w []string
		shapeOf("", v, &a)
		shapeOf("", want, &w)
		sort.Strings(a)
		sort.Strings(w)
		a, w = slices.Compact(a), slices.Compact(w)
		if !slices.Equal(a, w) {
			t.Errorf("%s: live shape\n %v\ncontract shape\n %v", name, a, w)
		}
	}
	compare("sharing", e.want("GET", "/api/activity/sharing", e.ben, nil, 200), false)
	compare("feed", e.want("GET", "/api/groups/"+e.group+"/activity", e.ann, nil, 200), true)
	compare("preview", e.want("GET", "/api/groups/"+e.group+"/activity/preview", e.ben, nil, 200), true)
	compare("reaction", e.want("PUT", "/api/groups/"+e.group+"/activity/reaction", e.ann, map[string]any{"userId": e.benID, "item": item, "reacted": true}, 200), false)
}

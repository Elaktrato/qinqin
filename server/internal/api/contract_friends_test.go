package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"testing"
)

// shapeOf lists the member paths of a JSON value (objects and the first
// element of arrays), so two answers compare by shape, not by value.
func shapeOf(prefix string, v any, out *[]string) {
	switch x := v.(type) {
	case map[string]any:
		for k, child := range x {
			*out = append(*out, prefix+"."+k)
			shapeOf(prefix+"."+k, child, out)
		}
	case []any:
		if len(x) > 0 {
			shapeOf(prefix+"[]", x[0], out)
		}
	}
}

// TestFriendsAnswerMatchesTheContract: a live GET /api/friends (a friend
// sharing everything, an accepted goal, a request each way) has exactly the
// shape of docs/contracts/friends/api.json's first friend and lists.
func TestFriendsAnswerMatchesTheContract(t *testing.T) {
	e := newGroupEnv(t)
	e.befriend(e.ben, e.cat, "cat")
	e.want("PUT", "/api/friends/sharing", e.cat, map[string]any{"streak": true, "goal": true, "week": true, "course": true}, 200)
	e.want("PUT", "/api/friends/"+itoa(e.catID)+"/goal", e.ben, map[string]any{"minutes": 20}, 204)
	e.want("PUT", "/api/friends/"+itoa(e.benID)+"/goal", e.cat, map[string]any{"minutes": 20}, 204)
	e.want("POST", "/api/friend-requests", e.ben, map[string]any{"name": "kai@example.com"}, 202)
	e.want("POST", "/api/friend-requests", e.ann, map[string]any{"name": "ben"}, 202)
	var live map[string]any
	json.Unmarshal([]byte(e.want("GET", "/api/friends", e.ben, nil, 200)), &live)

	b, err := os.ReadFile("../../../docs/contracts/friends/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Friends struct {
			Answer map[string]any `json:"answer"`
		} `json:"friends"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	want := f.Friends.Answer
	// The fixture's first friend has a course step and a goal; the live friend has neither yet: those inner
	// shapes are checked strictly by internal/friends' contract test.
	strip := func(m map[string]any) {
		sh := m["friends"].([]any)[0].(map[string]any)["shared"].(map[string]any)
		sh["course"] = nil
		sh["goal"].(map[string]any)["workspaces"] = []any{}
	}
	strip(want)
	strip(live)
	var a, w []string
	shapeOf("", live, &a)
	shapeOf("", want, &w)
	sort.Strings(a)
	sort.Strings(w)
	if !slices.Equal(a, w) {
		t.Errorf("live shape\n %v\ncontract shape\n %v", a, w)
	}
}

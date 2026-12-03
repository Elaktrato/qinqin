package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"testing"
)

// TestChallengeAnswersMatchTheContract: live answers of GET /api/challenges
// and GET /api/challenges/{id} (a joined challenge with a total, seen by its
// participant) have exactly the shapes of docs/contracts/challenges/api.json.
func TestChallengeAnswersMatchTheContract(t *testing.T) {
	e := newGroupEnv(t)
	start, end := challengeDays(-1, 1)
	id := e.createChallenge(e.ann, map[string]any{"name": "Sprint", "start": start, "end": end, "total": map[string]any{"kind": "reviews", "amount": 50}, "ranking": true}, 201)
	e.joinChallenge(e.ben, id, 10)
	e.joinChallenge(e.ann, id, 10)
	var list, detail map[string]any
	json.Unmarshal([]byte(e.want("GET", "/api/challenges", e.ben, nil, 200)), &list)
	json.Unmarshal([]byte(e.want("GET", "/api/challenges/"+itoa(id), e.ben, nil, 200)), &detail)

	b, err := os.ReadFile("../../../docs/contracts/challenges/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		List   struct{ Answer map[string]any } `json:"list"`
		Detail struct{ Answer map[string]any } `json:"detail"`
		Limits struct {
			Budgets map[string]int `json:"budgets"`
		} `json:"limits"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	for name, pair := range map[string][2]map[string]any{"list": {list, f.List.Answer}, "detail": {detail, f.Detail.Answer}} {
		var a, w []string
		shapeOf("", pair[0], &a)
		shapeOf("", pair[1], &w)
		sort.Strings(a)
		sort.Strings(w)
		if !slices.Equal(a, w) {
			t.Errorf("%s: live shape\n %v\ncontract shape\n %v", name, a, w)
		}
	}
	if f.Limits.Budgets["challenge"] != 20 {
		t.Errorf("budget %v", f.Limits.Budgets)
	}
}

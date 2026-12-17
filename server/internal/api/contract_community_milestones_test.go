package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"testing"
)

// TestCommunityMilestonesMatchTheContract: a live GET /api/milestones/community
// has the shape of docs/contracts/milestones/community.json's answer, needs a
// session, and follows the social permission.
func TestCommunityMilestonesMatchTheContract(t *testing.T) {
	e := newGroupEnv(t)
	e.want("GET", "/api/milestones/community", "", nil, 401)
	e.befriend(e.ben, e.cat, "cat")
	var live map[string]any
	if err := json.Unmarshal([]byte(e.want("GET", "/api/milestones/community", e.ben, nil, 200)), &live); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile("../../../docs/contracts/milestones/community.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Answer map[string]any `json:"answer"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	var a, w []string
	shapeOf("", live, &a)
	shapeOf("", f.Answer, &w)
	sort.Strings(a)
	sort.Strings(w)
	if !slices.Equal(a, w) {
		t.Errorf("live shape\n %v\ncontract shape\n %v", a, w)
	}
	in := live["instants"].(map[string]any)
	if friends, _ := in["friends-made"].([]any); len(friends) != 1 {
		t.Errorf("ben's friends %v", in["friends-made"])
	}
	// social denied by another group of ben's: 403.
	var g struct {
		Group struct {
			ID int64 `json:"id"`
		} `json:"group"`
	}
	if err := json.Unmarshal([]byte(e.want("POST", "/api/admin/groups", e.root, map[string]any{"name": "Kids"}, 201)), &g); err != nil {
		t.Fatal(err)
	}
	kids := itoa(g.Group.ID)
	e.want("PUT", "/api/admin/groups/"+kids+"/members/"+itoa(e.benID), e.root, map[string]any{"role": "member"}, 201)
	e.want("PUT", "/api/admin/groups/"+kids+"/permissions", e.root, map[string]any{"values": map[string]string{"social": "deny"}}, 200)
	e.want("GET", "/api/milestones/community", e.ben, nil, 403)
}

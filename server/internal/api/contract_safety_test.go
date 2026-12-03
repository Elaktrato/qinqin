package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/safety"
)

// docs/contracts/safety/safety.json against a real server (#329): each
// answer has exactly the fixture's fields, nested; rules.json's budgets
// are the server's.

func readSafetyFixture(t *testing.T, name string) map[string]any {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/safety/" + name)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// shape lists the field paths of a JSON value (the first element of each
// array stands for all).
func safetyShape(prefix string, v any, out map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			p := prefix + "." + k
			out[p] = true
			safetyShape(p, val, out)
		}
	case []any:
		if len(x) > 0 {
			safetyShape(prefix+"[]", x[0], out)
		}
	}
}

func safetySameShape(t *testing.T, name, got string, want any) {
	t.Helper()
	var g any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("%s: %v in %s", name, err, got)
	}
	gs, ws := map[string]bool{}, map[string]bool{}
	safetyShape("", g, gs)
	safetyShape("", want, ws)
	// null objects (group, resolution) have no inner fields to compare
	for p := range ws {
		if !gs[p] && !strings.Contains(p, ".group.") {
			t.Errorf("%s: the server's answer lacks %s: %s", name, p, got)
		}
	}
	for p := range gs {
		if !ws[p] {
			t.Errorf("%s: the server's answer has %s, which the fixture lacks", name, p)
		}
	}
}

func TestSafetyAnswersFixture(t *testing.T) {
	f := readSafetyFixture(t, "safety.json")
	e := newGroupEnv(t)
	e.want("PUT", "/api/admin/groups/"+e.group+"/members/"+itoa(e.catID), e.root, map[string]any{"role": "member"}, 201)
	e.want("POST", "/api/safety/blocks", e.ben, map[string]any{"userId": e.annID}, 204)
	safetySameShape(t, "blocks", e.want("GET", "/api/safety/blocks", e.ben, nil, 200), f["blocks"])
	req := f["reportRequest"].(map[string]any)
	req["target"] = map[string]any{"kind": "user", "id": e.benID}
	req["groupId"] = json.Number(e.group)
	if got := e.want("POST", "/api/safety/reports", e.ann, req, 202); strings.TrimSpace(got) != "{}" {
		t.Errorf("report answer %s", got)
	}
	safetySameShape(t, "serverQueue", e.want("GET", "/api/admin/reports", e.root, nil, 200), f["serverQueue"])
	group := e.want("GET", "/api/groups/"+e.group+"/reports", e.ann, nil, 200)
	safetySameShape(t, "groupQueue", group, f["groupQueue"])
	var q struct {
		Reports []struct{ ID int64 } `json:"reports"`
	}
	json.Unmarshal([]byte(group), &q)
	safetySameShape(t, "actionAnswer", e.want("POST", "/api/groups/"+e.group+"/reports/"+itoa(q.Reports[0].ID)+"/actions", e.ann, f["actionRequest"], 200), f["actionAnswer"])
	safetySameShape(t, "warnings", e.want("GET", "/api/safety/warnings", e.ben, nil, 200), f["warnings"])
}

func TestSafetyRulesFixtureBudgets(t *testing.T) {
	f := readSafetyFixture(t, "rules.json")
	want := []string{}
	pol := api.DefaultAuthPolicy().Named
	for action, perDay := range f["throttles"].(map[string]any) {
		name := "social-" + action
		want = append(want, name)
		if b := pol[name]; b.Burst != int(perDay.(float64)) {
			t.Errorf("%s: burst %d, rules.json %v a day", name, b.Burst, perDay)
		}
	}
	sort.Strings(want)
	if got := api.SocialThrottles(); !slices.Equal(got, want) {
		t.Errorf("throttles %v, rules.json %v", got, want)
	}
}

// rules.json "kinds" are the target kinds the server, with every feature
// linked in, accepts in a report: user and each registered content kind.
func TestSafetyRulesFixtureKinds(t *testing.T) {
	f := readSafetyFixture(t, "rules.json")
	want := []string{}
	for _, k := range f["kinds"].([]any) {
		want = append(want, k.(string))
	}
	if got := safety.Kinds(); !slices.Equal(got, want) {
		t.Errorf("the server's report kinds %v, rules.json %v", got, want)
	}
}

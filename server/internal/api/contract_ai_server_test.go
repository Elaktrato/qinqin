package api_test

import (
	"encoding/json"
	"os"
	"strconv"
	"testing"
)

// The live answers of admin-provided AI have exactly the keys of
// docs/contracts/ai-server/api.json (#342).
func TestAIServerAnswersMatchTheContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/ai-server/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var all map[string]json.RawMessage
	if err := json.Unmarshal(raw, &all); err != nil {
		t.Fatal(err)
	}
	fx := map[string]map[string]any{}
	for _, k := range []string{"status", "server", "putServer", "deleteServer", "budgets", "setBudget", "refused"} {
		var v map[string]any
		if err := json.Unmarshal(all[k], &v); err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		fx[k] = v
	}
	e := newServerAIEnv(t)
	live := func(method, path, token string, body any, status int) any {
		t.Helper()
		var v any
		if err := json.Unmarshal([]byte(e.want(t, method, path, token, body, status)), &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	sameShape(t, "server.none", fx["server"]["none"], live("GET", "/api/admin/ai/server", e.token, nil, 200))
	e.storeServerKey(t, "openai")
	e.allow(t, "aiServerKey", "allow")
	if r, b := e.bobReview(t); r.StatusCode != 200 { // stamps last_used_at and spends
		t.Fatalf("review: %d %s", r.StatusCode, b)
	}
	sameShape(t, "server", fx["server"]["answer"], live("GET", "/api/admin/ai/server", e.token, nil, 200))
	sameShape(t, "status", fx["status"]["answer"], live("GET", "/api/ai/status", e.bob, nil, 200))
	sameShape(t, "setBudget", fx["setBudget"]["answer"], live("PUT", "/api/admin/ai/budgets/groups/"+e.classID, e.token, fx["setBudget"]["body"], 200))
	live("PUT", "/api/admin/ai/budgets/users/"+strconv.FormatInt(e.bobID, 10), e.token, map[string]any{"limits": map[string]any{"calls": 1}}, 200)
	live("PUT", "/api/admin/ai/budgets/server", e.token, map[string]any{"limits": map[string]any{"calls": 100}}, 200)
	live("PUT", "/api/admin/ai/budgets/total", e.token, map[string]any{"limits": map[string]any{"tokens": 2000000}}, 200)
	sameShape(t, "budgets", fx["budgets"]["answer"], live("GET", "/api/admin/ai/budgets", e.token, nil, 200))
	r, b := e.bobReview(t)
	var refused any
	_ = json.Unmarshal([]byte(b), &refused)
	if r.StatusCode != int(fx["refused"]["status"].(float64)) {
		t.Errorf("refused: %d %s", r.StatusCode, b)
	}
	sameShape(t, "refused", fx["refused"]["answer"], refused)
}

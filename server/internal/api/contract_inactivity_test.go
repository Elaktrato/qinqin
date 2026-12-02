package api_test

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"
)

// inactivityKeyShape lists the object keys of v recursively (arrays by their first
// element), so a live answer and the fixture can be compared by shape.
func inactivityKeyShape(prefix string, v any, out map[string]bool) {
	switch x := v.(type) {
	case map[string]any:
		for k, e := range x {
			out[prefix+"."+k] = true
			inactivityKeyShape(prefix+"."+k, e, out)
		}
	case []any:
		if len(x) > 0 {
			inactivityKeyShape(prefix+"[]", x[0], out)
		}
	}
}

func sameInactivityShape(t *testing.T, name, live string, fixture any) {
	t.Helper()
	var got any
	if err := json.Unmarshal([]byte(live), &got); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	a, b := map[string]bool{}, map[string]bool{}
	inactivityKeyShape("", got, a)
	inactivityKeyShape("", fixture, b)
	var missing, extra []string
	for k := range b {
		if !a[k] {
			missing = append(missing, k)
		}
	}
	for k := range a {
		if !b[k] {
			extra = append(extra, k)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	if len(missing)+len(extra) > 0 {
		t.Errorf("%s: missing %v, not in the fixture %v", name, missing, extra)
	}
}

// docs/contracts/inactivity/inactivity.json: the live answers have the
// fixture's shapes (every list filled on both sides).
func TestInactivityAnswersContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/inactivity/inactivity.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx map[string]any
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	e := newGroupEnv(t)
	e.want("PUT", "/api/admin/users/"+itoa(e.catID)+"/inactivity-exempt", e.root, map[string]any{"exempt": true}, 200)
	draft := map[string]any{"enabled": true, "warnMonths": 11, "disableMonths": 0, "deleteMonths": 12, "exemptTokenHolders": true, "exemptGroups": []any{json.Number(e.group)}}
	saved := e.want("PUT", "/api/admin/inactivity", e.root, with(draft, "currentPassword", "Secret-pass-1-root"), 200)
	sameInactivityShape(t, "save answer", saved, fx["get"])
	sameInactivityShape(t, "get", e.want("GET", "/api/admin/inactivity", e.root, nil, 200), fx["get"])
	// The preview: unmark cat so the accounts list is not empty.
	sameInactivityShape(t, "exempt", e.want("PUT", "/api/admin/users/"+itoa(e.catID)+"/inactivity-exempt", e.root, map[string]any{"exempt": false}, 200), fx["exempt"])
	sameInactivityShape(t, "preview", e.want("POST", "/api/admin/inactivity/preview", e.root, draft, 200), fx["preview"])
	sameInactivityShape(t, "error", e.want("POST", "/api/admin/inactivity/preview", e.root, with(draft, "deleteMonths", 3), 422), fx["error"])
	// The save body is what the route reads (strict decoding refuses others).
	body, _ := json.Marshal(fx["save"])
	var save map[string]any
	json.Unmarshal(body, &save)
	save["currentPassword"] = "Secret-pass-1-root"
	delete(save, "code")
	save["exemptGroups"] = []any{}
	if got := e.want("PUT", "/api/admin/inactivity", e.root, save, 200); !strings.Contains(got, `"enabled":true`) {
		t.Errorf("the fixture's save body: %s", got)
	}
}

package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
)

// TestSharedEntryAnswerMatchesTheContract: a live GET /api/journal/shared/{id}
// (an accepted correction with a reply, a comment) and the list and share
// answers have exactly the shapes of docs/contracts/journal-sharing/api.json.
func TestSharedEntryAnswerMatchesTheContract(t *testing.T) {
	e := newGroupEnv(t)
	ws := e.writeEntry(e.ann)
	e.befriend(e.ann, e.cat, "cat")
	id := e.shareEntry(e.ann, ws, []int64{e.catID}, []string{e.group}, 200).Share.ID
	path := "/api/journal/shared/" + itoa(id)
	v := e.sharedEntry(e.ben, id)
	e.want("POST", path+"/corrections", e.ben, map[string]any{"start": 4, "end": 8, "textHash": v.TextHash, "correction": "bin", "explanation": "gehen takes sein", "kind": "mistake"}, 201)
	e.want("POST", path+"/comments", e.ben, map[string]any{"text": "Schön geschrieben!"}, 201)
	c := e.sharedEntry(e.ann, id).Corrections[0].ID
	e.want("PUT", path+"/corrections/"+itoa(c), e.ann, map[string]any{"status": "accepted"}, 200)
	e.want("POST", path+"/comments", e.ann, map[string]any{"text": "Danke!", "replyTo": c}, 201)

	b, err := os.ReadFile("../../../docs/contracts/journal-sharing/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	f := map[string]map[string]any{}
	for _, k := range []string{"entry", "share", "notices", "list", "push"} {
		var m map[string]any
		if err := json.Unmarshal(raw[k], &m); err != nil {
			t.Fatal(k, err)
		}
		f[k] = m
	}
	same := func(name, livePath, token string) {
		t.Helper()
		var live any
		json.Unmarshal([]byte(e.want("GET", livePath, token, nil, 200)), &live)
		var a, w []string
		shapeOf("", live, &a)
		shapeOf("", f[name]["answer"], &w)
		sort.Strings(a)
		sort.Strings(w)
		if !slices.Equal(a, w) {
			t.Errorf("%s: live shape\n %v\ncontract shape\n %v", name, a, w)
		}
	}
	same("entry", path, e.ben)
	same("share", "/api/journal/entries/e1/share?workspace="+ws, e.ann)
	same("notices", "/api/journal/shared/notices", e.ann)
	// The list: ben sees ann's share; ann's own list is the same shape.
	var list map[string][]any
	json.Unmarshal([]byte(e.want("GET", "/api/journal/shared", e.ben, nil, 200)), &list)
	var mine map[string][]any
	json.Unmarshal([]byte(e.want("GET", "/api/journal/shared", e.ann, nil, 200)), &mine)
	live := map[string]any{"withMe": list["withMe"], "mine": mine["mine"]}
	var a, w []string
	shapeOf("", live, &a)
	shapeOf("", f["list"]["answer"], &w)
	sort.Strings(a)
	sort.Strings(w)
	if !slices.Equal(a, w) {
		t.Errorf("list: live\n %v\ncontract\n %v", a, w)
	}
	if !strings.Contains(f["push"]["payload"].(map[string]any)["route"].(string), "/shared-journal") {
		t.Error("push route")
	}
}

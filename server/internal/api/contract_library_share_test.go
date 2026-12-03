package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"testing"
)

// TestSharedLibraryAnswersMatchTheContract: live answers of the share, the
// shared list (with a copy) and the group highlights have exactly the shapes
// of docs/contracts/library-sharing/api.json.
func TestSharedLibraryAnswersMatchTheContract(t *testing.T) {
	e := newGroupEnv(t)
	book := e.importBook(e.ann, "猴子")
	e.shareBook(e.ann, book.ID, []map[string]any{{"id": shareAtoi(t, e.group), "highlights": true}}, 200)
	cp := e.openShared(e.ben, book.ID, 201)
	e.want("POST", "/api/library/books/"+itoa(cp.ID)+"/highlights", e.ben,
		map[string]any{"chapter": 0, "paragraph": 0, "start": 0, "end": 3, "text": "花果山", "color": "green", "note": "山"}, 201)
	e.want("PUT", "/api/library/books/"+itoa(cp.ID)+"/shared-highlights", e.ben, map[string]any{"show": true}, 200)

	b, err := os.ReadFile("../../../docs/contracts/library-sharing/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	f := map[string]map[string]any{}
	for _, k := range []string{"share", "list", "highlights"} {
		var m map[string]any
		if err := json.Unmarshal(raw[k], &m); err != nil {
			t.Fatal(k, err)
		}
		f[k] = m
	}
	compare := func(name string, live any) {
		t.Helper()
		var a, w []string
		shapeOf("", live, &a)
		shapeOf("", f[name]["answer"], &w)
		sort.Strings(a)
		sort.Strings(w)
		if !slices.Equal(a, w) {
			t.Errorf("%s: live shape\n %v\ncontract shape\n %v", name, a, w)
		}
	}
	get := func(path, token string) any {
		var v any
		json.Unmarshal([]byte(e.want("GET", path, token, nil, 200)), &v)
		return v
	}
	compare("share", get("/api/library/books/"+itoa(book.ID)+"/share", e.ann))
	compare("highlights", get("/api/library/books/"+itoa(book.ID)+"/shared-highlights", e.ann))
	ben := get("/api/library/shared", e.ben).(map[string]any)
	ann := get("/api/library/shared", e.ann).(map[string]any)
	compare("list", map[string]any{"withMe": ben["withMe"], "mine": ann["mine"]})
}

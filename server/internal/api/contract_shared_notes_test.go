package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"testing"
)

// TestSharedNoteAnswersMatchTheContract: live answers of the list, publish
// and vote have exactly the shapes of docs/contracts/shared-notes/api.json.
func TestSharedNoteAnswersMatchTheContract(t *testing.T) {
	e := newGroupEnv(t)
	e.publishNote(e.ben, map[string]any{"text": "named", "language": "en", "anonymous": false}, 201)
	body := e.want("POST", "/api/entries/"+e.noteEntry()+"/shared-notes", e.ann,
		map[string]any{"text": "anon", "language": "de", "groupId": shareAtoi(t, e.group), "anonymous": true}, 201)
	b, err := os.ReadFile("../../../docs/contracts/shared-notes/api.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	f := map[string]map[string]any{}
	for _, k := range []string{"list", "publish", "publishAllGroups", "vote", "forWords"} {
		var m map[string]any
		if err := json.Unmarshal(raw[k], &m); err != nil {
			t.Fatal(k, err)
		}
		f[k] = m
	}
	compare := func(name, live string) {
		t.Helper()
		var v any
		json.Unmarshal([]byte(live), &v)
		var a, w []string
		shapeOf("", v, &a)
		shapeOf("", f[name]["answer"], &w)
		sort.Strings(a)
		sort.Strings(w)
		a, w = slices.Compact(a), slices.Compact(w)
		if !slices.Equal(a, w) {
			t.Errorf("%s: live shape\n %v\ncontract shape\n %v", name, a, w)
		}
	}
	compare("publish", body)
	compare("publishAllGroups", e.want("POST", "/api/entries/"+e.noteEntry()+"/shared-notes", e.ann,
		map[string]any{"text": "groups", "language": "en", "allGroups": true, "anonymous": false}, 201))
	e.want("POST", "/api/entries/"+e.noteEntry()+"/shared-notes", e.ann,
		map[string]any{"text": "both", "language": "en", "allGroups": true, "groupId": shareAtoi(t, e.group), "anonymous": false}, 400)
	// cat sees ben's named server-wide note: the fixture's first note.
	notes := e.sharedNotes(e.cat)
	compare("list", e.want("GET", "/api/entries/7001/shared-notes", e.cat, nil, 200))
	compare("vote", e.want("PUT", "/api/shared-notes/"+itoa(notes[0].ID)+"/vote", e.cat, map[string]any{"voted": true}, 200))
	// #364 part 2: cat studies the word; ben's note is among the notes on her words.
	ws := e.libraryWorkspace(e.cat)
	if _, err := e.db.Exec(`INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, written, created_at, version, updated_at, modified_at)
		VALUES (?, ?, 'c1', 'vocab', 7001, '好', 't', 1, 't', 't')`, e.catID, ws); err != nil {
		t.Fatal(err)
	}
	compare("forWords", e.want("GET", "/api/shared-notes?workspace="+itoa(ws), e.cat, nil, 200))
}

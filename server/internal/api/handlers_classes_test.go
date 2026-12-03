package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
)

// seedAssignments (#187): bob's class grpB has an assignment of his deck
// shdB with the marker in its note; alice is not in grpB.
func (w *authzWorld) seedAssignments(t *testing.T) {
	t.Helper()
	var id int64
	if err := w.db.QueryRow(`INSERT INTO class_assignments (group_id, user_id, kind, target, note, created_at, updated_at)
		VALUES (?, ?, 'deck', ?, ?, 't', 't') RETURNING id`, w.ids["grpB"], w.bobID, w.ids["shdB"], authzMarker).Scan(&id); err != nil {
		t.Fatal(err)
	}
	w.set("asgB", id)
}

type classEnv struct {
	*testing.T
	url, root, tea, ann, ben, cat string
	teaID, annID, benID, catID    int64
	class, deck                   int64
	db                            *sql.DB
}

// newClassEnv: class 3B with tea (group admin), ann and ben (members); cat
// in no group; a published deck for everyone.
func newClassEnv(t *testing.T) *classEnv {
	ts, sqlDB := newLooseServer(t)
	e := &classEnv{T: t, url: ts.URL, db: sqlDB}
	e.root = registerUser(t, ts.URL, "root", "")
	e.tea, e.ann, e.ben, e.cat = registerUser(t, ts.URL, "tea", e.root), registerUser(t, ts.URL, "ann", e.root),
		registerUser(t, ts.URL, "ben", e.root), registerUser(t, ts.URL, "cat", e.root)
	e.teaID, e.annID, e.benID, e.catID = userID(t, sqlDB, "tea"), userID(t, sqlDB, "ann"), userID(t, sqlDB, "ben"), userID(t, sqlDB, "cat")
	g := &groups.Store{DB: sqlDB}
	class, err := g.Create(context.Background(), userID(t, sqlDB, "root"), "Class 3B", "")
	if err != nil {
		t.Fatal(err)
	}
	e.class = class.ID
	for u, role := range map[int64]string{e.teaID: groups.RoleGroupAdmin, e.annID: groups.RoleMember, e.benID: groups.RoleMember} {
		if _, _, err := g.SetMember(context.Background(), userID(t, sqlDB, "root"), e.class, u, role); err != nil {
			t.Fatal(err)
		}
	}
	dbtest.Workspace(t, sqlDB, e.teaID, "zh")
	e.deck = seedSharedDeck(t, sqlDB, e.teaID, nil, "Animals")
	return e
}

func (e *classEnv) path(rest string) string {
	return "/api/groups/" + strconv.FormatInt(e.class, 10) + "/assignments" + rest
}

func (e *classEnv) call(method, path, token string, body any, status int) string {
	e.Helper()
	r := doJSON(e.T, method, e.url, path, token, body)
	b := readAll(e.T, r)
	if r.StatusCode != status {
		e.Errorf("%s %s = %d %s, want %d", method, path, r.StatusCode, b, status)
	}
	return b
}

type assignmentAnswer struct {
	ID           int64   `json:"id"`
	Title        string  `json:"title"`
	Available    bool    `json:"available"`
	Done         *string `json:"done"`
	DoneCount    *int    `json:"doneCount"`
	StudentCount *int    `json:"studentCount"`
	GroupName    string  `json:"groupName"`
}

func TestClassesAnonymousIs401(t *testing.T) {
	e := newClassEnv(t)
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, e.path("")}, {http.MethodPost, e.path("")}, {http.MethodPatch, e.path("/1")}, {http.MethodDelete, e.path("/1")},
		{http.MethodPut, e.path("/1/done")}, {http.MethodGet, e.path("/progress")}, {http.MethodGet, "/api/assignments"},
	} {
		e.call(c.method, c.path, "", map[string]any{}, http.StatusUnauthorized)
	}
}

func TestClassesFlowAndPrivacy(t *testing.T) {
	e := newClassEnv(t)
	deck := strconv.FormatInt(e.deck, 10)
	var created struct{ Assignment assignmentAnswer }
	json.Unmarshal([]byte(e.call(http.MethodPost, e.path(""), e.tea, map[string]any{"kind": "deck", "target": deck, "note": "Learn them", "dueDate": "2026-12-20"}, 201)), &created)
	a := created.Assignment
	if a.Title != "Animals" || !a.Available {
		t.Fatalf("created %+v", a)
	}
	id := strconv.FormatInt(a.ID, 10)
	e.call(http.MethodPost, e.path(""), e.tea, map[string]any{"kind": "deck", "target": deck}, 409)
	e.call(http.MethodPost, e.path(""), e.tea, map[string]any{"kind": "deck", "target": "999"}, 422)
	e.call(http.MethodPost, e.path(""), e.tea, map[string]any{"kind": "deck", "target": deck, "extra": 1}, 400)
	// A student may not assign, edit, delete or see the progress; cat is in no class.
	e.call(http.MethodPost, e.path(""), e.ann, map[string]any{"kind": "deck", "target": deck}, 403)
	e.call(http.MethodPatch, e.path("/"+id), e.ann, map[string]any{"note": "x"}, 403)
	e.call(http.MethodDelete, e.path("/"+id), e.ann, nil, 403)
	e.call(http.MethodGet, e.path("/progress"), e.ann, nil, 403)
	for _, c := range []struct{ method, path string }{{http.MethodGet, e.path("")}, {http.MethodPut, e.path("/" + id + "/done")}, {http.MethodGet, e.path("/progress")}} {
		e.call(c.method, c.path, e.cat, map[string]any{"done": true}, 404)
	}
	if b := e.call(http.MethodGet, "/api/assignments", e.cat, nil, 200); strings.Contains(b, "Animals") {
		t.Errorf("cat's assigned list: %s", b)
	}
	// ann marks it done; she sees her own done, never counts.
	var marked struct{ Assignment assignmentAnswer }
	json.Unmarshal([]byte(e.call(http.MethodPut, e.path("/"+id+"/done"), e.ann, map[string]any{"done": true}, 200)), &marked)
	if marked.Assignment.Done == nil || *marked.Assignment.Done != "marked" {
		t.Errorf("marked = %+v", marked.Assignment)
	}
	e.call(http.MethodPut, e.path("/"+id+"/done"), e.ann, map[string]any{}, 422)
	var list struct{ Assignments []assignmentAnswer }
	json.Unmarshal([]byte(e.call(http.MethodGet, e.path(""), e.ann, nil, 200)), &list)
	if len(list.Assignments) != 1 || list.Assignments[0].DoneCount != nil || list.Assignments[0].StudentCount != nil {
		t.Errorf("ann's list %+v", list.Assignments)
	}
	var mine struct{ Assignments []assignmentAnswer }
	json.Unmarshal([]byte(e.call(http.MethodGet, "/api/assignments", e.ann, nil, 200)), &mine)
	if len(mine.Assignments) != 1 || mine.Assignments[0].GroupName != "Class 3B" {
		t.Errorf("ann's assigned %+v", mine.Assignments)
	}
	// The teacher sees 1 of 2 and who; the progress answer holds ids and counts only.
	json.Unmarshal([]byte(e.call(http.MethodGet, e.path(""), e.tea, nil, 200)), &list)
	if a := list.Assignments[0]; a.DoneCount == nil || *a.DoneCount != 1 || *a.StudentCount != 2 {
		t.Errorf("teacher's list %+v", a)
	}
	prog := e.call(http.MethodGet, e.path("/progress"), e.tea, nil, 200)
	var p struct {
		Students []map[string]json.RawMessage
	}
	json.Unmarshal([]byte(prog), &p)
	if len(p.Students) != 2 || string(p.Students[0]["done"]) != "["+id+"]" || string(p.Students[1]["done"]) != "[]" {
		t.Errorf("progress %s", prog)
	}
	for _, s := range p.Students {
		if len(s) != 4 {
			t.Errorf("a student row holds more than id, username, done, doneCount: %v", s)
		}
	}
	// Edit and delete.
	b := e.call(http.MethodPatch, e.path("/"+id), e.tea, map[string]any{"dueDate": nil, "note": "Chapter 2"}, 200)
	if !strings.Contains(b, `"dueDate":null`) || !strings.Contains(b, "Chapter 2") {
		t.Errorf("patch %s", b)
	}
	e.call(http.MethodPatch, e.path("/"+id), e.tea, map[string]any{"dueDate": "tomorrow"}, 422)
	e.call(http.MethodDelete, e.path("/"+id), e.tea, nil, 204)
	e.call(http.MethodDelete, e.path("/"+id), e.tea, nil, 404)
}

// A block between a student and the teacher neither hides the class nor
// leaks it: the class is group content, membership the consent (ruling);
// leaving ends it.
func TestClassesAcrossABlock(t *testing.T) {
	e := newClassEnv(t)
	e.call(http.MethodPost, e.path(""), e.tea, map[string]any{"kind": "deck", "target": strconv.FormatInt(e.deck, 10)}, 201)
	e.call(http.MethodPost, "/api/safety/blocks", e.ann, map[string]any{"userId": e.teaID}, 204)
	if b := e.call(http.MethodGet, "/api/assignments", e.ann, nil, 200); !strings.Contains(b, "Class 3B") || strings.Contains(b, `"tea"`) {
		t.Errorf("ann's assigned list across the block: %s", b)
	}
	if b := e.call(http.MethodGet, e.path("/progress"), e.tea, nil, 200); !strings.Contains(b, `"ann"`) || strings.Contains(b, "block") {
		t.Errorf("progress across the block: %s", b)
	}
	e.call(http.MethodPost, "/api/groups/"+strconv.FormatInt(e.class, 10)+"/leave", e.ann, nil, 204)
	if b := e.call(http.MethodGet, "/api/assignments", e.ann, nil, 200); strings.Contains(b, "Class 3B") {
		t.Errorf("after leaving: %s", b)
	}
	if b := e.call(http.MethodGet, e.path("/progress"), e.tea, nil, 200); strings.Contains(b, `"ann"`) {
		t.Errorf("progress after ann left: %s", b)
	}
}

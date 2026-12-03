package api_test

import (
	"encoding/json"
	"strings"
	"testing"
)

// Shared mnemonics and notes (#332, docs/contracts/shared-notes/).
// groupEnv: ann leads Class 3B, ben is a member, cat is in no group.

var sharedNoteRoutes = []struct{ method, path string }{
	{"GET", "/api/entries/1/shared-notes"}, {"POST", "/api/entries/1/shared-notes"},
	{"PUT", "/api/shared-notes/1"}, {"DELETE", "/api/shared-notes/1"}, {"PUT", "/api/shared-notes/1/vote"},
}

type sharedNoteDTO struct {
	ID        int64  `json:"id"`
	Text      string `json:"text"`
	Language  string `json:"language"`
	Anonymous bool   `json:"anonymous"`
	Author    *struct {
		Username string `json:"username"`
	} `json:"author"`
	Group *struct {
		ID int64 `json:"id"`
	} `json:"group"`
	Mine   bool `json:"mine"`
	Votes  int  `json:"votes"`
	Voted  bool `json:"voted"`
	Hidden bool `json:"hidden"`
}

// noteEntry is a dictionary entry of the test server (made once).
func (e *groupEnv) noteEntry() string {
	e.t.Helper()
	if _, err := e.db.Exec(`INSERT OR IGNORE INTO entries (id, language, kind, ext_key, attrs, updated_at) VALUES (7001, 'zh', 'word', '好', '{}', '2026-01-01T00:00:00Z')`); err != nil {
		e.t.Fatal(err)
	}
	return "7001"
}

func (e *groupEnv) publishNote(token string, body map[string]any, status int) sharedNoteDTO {
	e.t.Helper()
	var n sharedNoteDTO
	got := e.want("POST", "/api/entries/"+e.noteEntry()+"/shared-notes", token, body, status)
	if status == 201 {
		if err := json.Unmarshal([]byte(got), &n); err != nil {
			e.t.Fatal(err)
		}
	}
	return n
}

func (e *groupEnv) sharedNotes(token string) []sharedNoteDTO {
	e.t.Helper()
	var out struct {
		Notes []sharedNoteDTO `json:"notes"`
	}
	if err := json.Unmarshal([]byte(e.want("GET", "/api/entries/"+e.noteEntry()+"/shared-notes", token, nil, 200)), &out); err != nil {
		e.t.Fatal(err)
	}
	return out.Notes
}

func noteTexts(l []sharedNoteDTO) string {
	out := []string{}
	for _, n := range l {
		out = append(out, n.Text)
	}
	return strings.Join(out, ",")
}

func TestSharedNoteRoutesNeedASession(t *testing.T) {
	e := newGroupEnv(t)
	for _, rt := range sharedNoteRoutes {
		e.want(rt.method, rt.path, "", nil, 401)
	}
}

func TestSharedNotesPerScopeAndAnonymous(t *testing.T) {
	e := newGroupEnv(t)
	e.publishNote(e.ben, map[string]any{"text": "server note", "language": "en", "anonymous": false}, 201)
	anon := e.publishNote(e.ben, map[string]any{"text": "class secret", "language": "de", "groupId": shareAtoi(t, e.group), "anonymous": true}, 201)
	if !anon.Mine || anon.Author == nil || anon.Group == nil {
		t.Errorf("the author's own view %+v", anon)
	}
	// ann (in the class) sees both, the anonymous one without its author.
	l := e.sharedNotes(e.ann)
	if noteTexts(l) != "class secret,server note" {
		t.Fatalf("ann sees %q", noteTexts(l))
	}
	if l[0].Author != nil || l[0].Mine || !l[0].Anonymous || l[1].Author == nil || l[1].Author.Username != "ben" {
		t.Errorf("ann's view %+v", l)
	}
	raw := e.want("GET", "/api/entries/7001/shared-notes", e.ann, nil, 200)
	if strings.Contains(raw, `"ben"`) && strings.Count(raw, `"ben"`) != 1 {
		t.Errorf("the anonymous note names its author: %s", raw)
	}
	// cat (not in the class) sees the server note only.
	if got := noteTexts(e.sharedNotes(e.cat)); got != "server note" {
		t.Errorf("cat sees %q", got)
	}
	// cat may not publish to a group she is not in; bad bodies.
	e.publishNote(e.cat, map[string]any{"text": "x", "language": "en", "groupId": shareAtoi(t, e.group), "anonymous": false}, 404)
	e.publishNote(e.cat, map[string]any{"text": " ", "language": "en", "anonymous": false}, 422)
	e.publishNote(e.cat, map[string]any{"text": "x", "language": "English", "anonymous": false}, 422)
	e.publishNote(e.cat, map[string]any{"text": "x", "language": "en", "extra": 1}, 400)
	e.want("POST", "/api/entries/999999/shared-notes", e.cat, map[string]any{"text": "x", "language": "en"}, 404)
	e.want("GET", "/api/entries/999999/shared-notes", e.cat, nil, 404)
}

func TestSharedNotesEditWithdrawVoteTwoUsers(t *testing.T) {
	e := newGroupEnv(t)
	n := e.publishNote(e.ben, map[string]any{"text": "mine", "language": "en", "anonymous": false}, 201)
	id := itoa(n.ID)
	// Another user cannot edit or withdraw it (404 like an unknown id).
	e.want("PUT", "/api/shared-notes/"+id, e.cat, map[string]any{"text": "x", "language": "en", "anonymous": false}, 404)
	e.want("DELETE", "/api/shared-notes/"+id, e.cat, nil, 404)
	e.want("PUT", "/api/shared-notes/"+id, e.ben, map[string]any{"text": "edited", "language": "ja", "anonymous": true}, 200)
	// Votes: one per user, visible counts, not on one's own.
	if got := e.want("PUT", "/api/shared-notes/"+id+"/vote", e.cat, map[string]any{"voted": true}, 200); !strings.Contains(got, `"votes":1`) || !strings.Contains(got, `"voted":true`) {
		t.Errorf("vote %s", got)
	}
	e.want("PUT", "/api/shared-notes/"+id+"/vote", e.cat, map[string]any{"voted": true}, 200)
	e.want("PUT", "/api/shared-notes/"+id+"/vote", e.ben, map[string]any{"voted": true}, 422)
	if l := e.sharedNotes(e.ann); len(l) != 1 || l[0].Text != "edited" || l[0].Votes != 1 || l[0].Voted || l[0].Author != nil {
		t.Errorf("ann's view after the edit %+v", l)
	}
	e.want("PUT", "/api/shared-notes/999999/vote", e.cat, map[string]any{"voted": true}, 404)
	e.want("DELETE", "/api/shared-notes/"+id, e.ben, nil, 204)
	if l := e.sharedNotes(e.cat); len(l) != 0 {
		t.Errorf("a withdrawn note is listed %+v", l)
	}
}

func TestSharedNotesAnonymousReportsGoToServerAdmins(t *testing.T) {
	e := newGroupEnv(t)
	anon := e.publishNote(e.ben, map[string]any{"text": "anon", "language": "en", "groupId": shareAtoi(t, e.group), "anonymous": true}, 201)
	named := e.publishNote(e.ben, map[string]any{"text": "named", "language": "en", "groupId": shareAtoi(t, e.group), "anonymous": false}, 201)
	for _, n := range []sharedNoteDTO{anon, named} {
		e.want("POST", "/api/safety/reports", e.ann, map[string]any{"target": map[string]any{"kind": "note", "id": n.ID}, "reason": "spam"}, 202)
	}
	// The group admin's queue holds only the named note's report.
	got := e.want("GET", "/api/groups/"+e.group+"/reports", e.ann, nil, 200)
	if strings.Count(got, `"kind":"note"`) != 1 || !strings.Contains(got, `"kind":"note","id":`+itoa(named.ID)) {
		t.Errorf("group reports %s", got)
	}
	all := e.want("GET", "/api/admin/reports?status=open", e.root, nil, 200)
	if strings.Count(all, `"kind":"note"`) != 2 {
		t.Errorf("server admin reports %s", all)
	}
}

func TestSharedNotesNeedTheShareNotesPermission(t *testing.T) {
	e := newGroupEnv(t)
	e.publishNote(e.ben, map[string]any{"text": "ben's", "language": "en", "anonymous": false}, 201)
	e.want("PUT", "/api/admin/groups/"+e.group+"/permissions", e.root, map[string]any{"values": map[string]string{"shareNotes": "deny"}}, 200)
	e.want("GET", "/api/entries/7001/shared-notes", e.ben, nil, 403)
	// cat (allowed) no longer sees the note of ben (denied): out of reach.
	if l := e.sharedNotes(e.cat); len(l) != 0 {
		t.Errorf("a denied author's note is listed %+v", l)
	}
}

func init() {
	notes := map[*groupEnv]int64{}
	// ann has blocked ben; annNote is a server-wide note of ann's.
	annNote := func(t *testing.T, e *groupEnv) int64 {
		if id, ok := notes[e]; ok {
			return id
		}
		n := e.publishNote(e.ann, map[string]any{"text": "ann's mnemonic", "language": "en", "anonymous": true}, 201)
		notes[e] = n.ID
		return n.ID
	}
	blockProbes["GET /api/entries/{id}/shared-notes"] = func(t *testing.T, e *groupEnv) {
		id := annNote(t, e)
		// Other probes share this env and may add ben's own notes: only ann's must be absent.
		for _, n := range e.sharedNotes(e.ben) {
			if n.ID == id {
				t.Errorf("ann's anonymous note listed for ben across the block: %+v", n)
			}
		}
	}
	blockProbes["POST /api/entries/{id}/shared-notes"] = func(t *testing.T, e *groupEnv) {
		// Publishing reaches nobody: ben's new note never shows to ann.
		e.publishNote(e.ben, map[string]any{"text": "ben's new note", "language": "en", "anonymous": false}, 201)
		if got := noteTexts(e.sharedNotes(e.ann)); strings.Contains(got, "ben's new note") {
			t.Errorf("ben's note listed for ann across the block: %q", got)
		}
	}
	blockProbes["PUT /api/shared-notes/{id}/vote"] = func(t *testing.T, e *groupEnv) {
		e.want("PUT", "/api/shared-notes/"+itoa(annNote(t, e))+"/vote", e.ben, map[string]any{"voted": true}, 404)
	}
}

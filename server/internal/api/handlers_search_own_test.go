package api_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
	"qinqin/internal/realdict"
	"qinqin/internal/search"
)

type ownEnv struct {
	url, alice, bob string
	wsA, wsB, wsJa  int64
}

func newOwnEnv(t *testing.T) ownEnv {
	t.Helper()
	sqlDB := dbtest.Open(t)
	realdict.Import(t, sqlDB, "ja", "食べる")
	ts := newTestServer(sqlDB, api.New(sqlDB, t.TempDir(), nil))
	t.Cleanup(ts.Close)
	admin := registerUser(t, ts.URL, "root", "")
	e := ownEnv{url: ts.URL, alice: registerUser(t, ts.URL, "alice", admin), bob: registerUser(t, ts.URL, "bob", admin)}
	e.wsA = createWorkspace(t, ts.URL, e.alice, "zh", "A")
	e.wsJa = createWorkspace(t, ts.URL, e.alice, "ja", "J")
	e.wsB = createWorkspace(t, ts.URL, e.bob, "zh", "B")
	return e
}

func (e ownEnv) search(t *testing.T, token string, ws int64, q string, extra string) (int, search.Answer) {
	t.Helper()
	path := "/api/search/own?workspace=" + strconv.FormatInt(ws, 10) + "&q=" + url.QueryEscape(q) + extra
	r := doJSON(t, http.MethodGet, e.url, path, token, nil)
	var a search.Answer
	if r.StatusCode == 200 {
		decodeJSON(t, r, &a)
	}
	return r.StatusCode, a
}

func (e ownEnv) putEntry(t *testing.T, token string, ws int64, id, title, text string) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"date": "2026-11-30", "title": title, "text": text, "source": "typed"})
	if r := doRaw(t, http.MethodPut, e.url, "/api/journal/entries/"+id+"?workspace="+strconv.FormatInt(ws, 10), token, string(body)); r.StatusCode != 200 {
		t.Fatalf("put entry: %d", r.StatusCode)
	}
}

func TestSearchOwnRefusals(t *testing.T) {
	e := newOwnEnv(t)
	if st, _ := e.search(t, "", e.wsA, "学习", ""); st != 401 {
		t.Errorf("no session: %d", st)
	}
	if r := doJSON(t, http.MethodGet, e.url, "/api/search/own?workspace=x&q=a", e.alice, nil); r.StatusCode != 400 {
		t.Errorf("a bad workspace: %d", r.StatusCode)
	}
	if st, _ := e.search(t, e.bob, e.wsA, "学习", ""); st != 404 {
		t.Errorf("bob in alice's workspace: %d, want 404", st)
	}
	for name, c := range map[string]struct{ q, extra string }{
		"empty query": {"  ", ""},
		"long query":  {strings.Repeat("字", search.QueryMax+1), ""},
		"bad source":  {"学习", "&source=cards"},
		"zero limit":  {"学习", "&limit=0"},
		"large limit": {"学习", "&limit=" + strconv.Itoa(search.PageMax+1)},
		"bad offset":  {"学习", "&offset=-1"},
	} {
		if st, _ := e.search(t, e.alice, e.wsA, c.q, c.extra); st != 400 {
			t.Errorf("%s: %d, want 400", name, st)
		}
	}
}

func TestSearchOwnFindsOnlyTheCallersContent(t *testing.T) {
	e := newOwnEnv(t)
	e.putEntry(t, e.alice, e.wsA, "e1", "周末", "今天我和朋友一起学习中文。")
	e.putEntry(t, e.bob, e.wsB, "e1", "", "我也学习中文。")
	if r := doRaw(t, http.MethodPut, e.url, "/api/rows/note:1201?workspace="+strconv.FormatInt(e.wsA, 10), e.alice,
		`{"version":1,"entryId":1201,"text":"学习 = to study"}`); r.StatusCode != 200 {
		t.Fatalf("put note: %d", r.StatusCode)
	}
	st, a := e.search(t, e.alice, e.wsA, "学习", "")
	if st != 200 || a.Counts != (search.Counts{Journal: 1, Note: 1}) || a.Total != 2 || len(a.Results) != 2 {
		t.Fatalf("alice: %d %+v", st, a)
	}
	j := a.Results[0]
	if j.Source != "journal" || j.Title != "周末" || j.Subtitle != "2026-11-30" || j.Snippet != "今天我和朋友一起学习中文。" ||
		len(j.Highlights) != 1 || j.Highlights[0] != [2]int{8, 10} || j.Link.Kind != "journal" || j.Link.JournalID != "e1" {
		t.Errorf("journal result %+v", j)
	}
	if n := a.Results[1]; n.Source != "note" || n.Link.Kind != "entry" || n.Link.EntryID != 1201 {
		t.Errorf("note result %+v", n)
	}
	// The filter keeps the counts and pages one source.
	if _, a := e.search(t, e.alice, e.wsA, "学习", "&source=note"); a.Total != 1 || len(a.Results) != 1 || a.Counts.Journal != 1 {
		t.Errorf("source=note: %+v", a)
	}
	if _, a := e.search(t, e.alice, e.wsA, "学习", "&limit=1&offset=1"); len(a.Results) != 1 || a.Results[0].Source != "note" {
		t.Errorf("page 2: %+v", a)
	}
	// Bob finds his own entry only.
	if _, a := e.search(t, e.bob, e.wsB, "学习", ""); a.Total != 1 || a.Results[0].Snippet != "我也学习中文。" {
		t.Errorf("bob: %+v", a)
	}
	// Deleted content is gone at once.
	if r := doRaw(t, http.MethodDelete, e.url, "/api/journal/entries/e1?workspace="+strconv.FormatInt(e.wsA, 10), e.alice, ""); r.StatusCode != 204 && r.StatusCode != 200 {
		t.Fatalf("delete entry: %d", r.StatusCode)
	}
	if r := doRaw(t, http.MethodDelete, e.url, "/api/rows/note:1201?workspace="+strconv.FormatInt(e.wsA, 10), e.alice, ""); r.StatusCode >= 300 {
		t.Fatalf("delete note: %d", r.StatusCode)
	}
	if _, a := e.search(t, e.alice, e.wsA, "学习", ""); a.Total != 0 || len(a.Results) != 0 {
		t.Errorf("after the deletes: %+v", a)
	}
}

func TestSearchOwnKanaFindsTheKanjiSpelling(t *testing.T) {
	e := newOwnEnv(t)
	e.putEntry(t, e.alice, e.wsJa, "j1", "", "昨日はラーメンを食べた。")
	st, a := e.search(t, e.alice, e.wsJa, "たべる", "")
	if st != 200 || a.Total != 1 || len(a.Expanded) == 0 || a.Expanded[0].Written != "食べる" {
		t.Fatalf("たべる: %d %+v", st, a)
	}
	if r := a.Results[0]; r.Snippet != "昨日はラーメンを食べた。" || len(r.Highlights) != 1 || r.Highlights[0] != [2]int{8, 10} {
		t.Errorf("result %+v (食べ marked)", r)
	}
}

func TestSearchOwnNotesPushedBySync(t *testing.T) {
	e := newOwnEnv(t)
	ws := strconv.FormatInt(e.wsA, 10)
	body := `{"rows":[{"key":"note:77","workspaceId":` + ws + `,"data":{"version":1,"entryId":77,"text":"同步的笔记"},"updatedAt":"2026-11-30T09:00:00Z"}]}`
	if r := doRaw(t, http.MethodPost, e.url, "/api/sync/push", e.alice, body); r.StatusCode != 200 {
		t.Fatalf("push: %d", r.StatusCode)
	}
	if _, a := e.search(t, e.alice, e.wsA, "同步", ""); a.Counts.Note != 1 {
		t.Errorf("a note pushed by sync: %+v", a)
	}
}

// A restore drops the index and queues the restored content again: after it,
// the restored journal entry and book are found and what was written after
// the backup is not; the book is found at its paragraph.
func TestSearchOwnAfterARestore(t *testing.T) {
	e := newBackupEnv(t)
	alice := registerUser(t, e.ts.URL, "alice", "")
	wsA := createWorkspace(t, e.ts.URL, alice, "zh", "")
	o := ownEnv{url: e.ts.URL}
	o.putEntry(t, alice, wsA, "kept", "", "备份以前的日记")
	if r := importText(t, e.ts.URL, alice, map[string]string{"workspace": ws(wsA), "kind": "paste"}, "paste.txt",
		[]byte("第一章 出发\n他走了。\n我们一起去书店。")); r.StatusCode != 201 {
		t.Fatalf("import: %d", r.StatusCode)
	}
	if _, a := o.search(t, alice, wsA, "书店", ""); a.Counts.Book != 1 {
		t.Fatalf("before the backup: %+v", a)
	}
	archive := e.export(t, alice)
	o.putEntry(t, alice, wsA, "later", "", "备份以后的日记")
	code, rt, eb := e.upload(t, alice, archive)
	if code != 202 {
		t.Fatalf("upload = %d %+v", code, eb)
	}
	e.wait(t)
	if c, eb := e.apply(t, alice, rt, map[string]any{"confirm": "alice", "password": "Secret-pass-1-alice"}); c != 202 {
		t.Fatalf("apply = %d %+v", c, eb)
	}
	e.wait(t)
	var newWS int64
	e.db.QueryRow(`SELECT w.id FROM workspaces w JOIN users u ON u.id = w.user_id WHERE u.username = 'alice'`).Scan(&newWS)
	_, a := o.search(t, alice, newWS, "日记", "")
	if a.Counts.Journal != 1 || len(a.Results) != 1 || a.Results[0].Ref != "kept" {
		t.Errorf("journal after the restore: %+v", a)
	}
	_, a = o.search(t, alice, newWS, "书店", "")
	if a.Counts.Book != 1 || len(a.Results) != 1 || a.Results[0].Link.Kind != "book" || a.Results[0].Link.Paragraph == nil ||
		*a.Results[0].Link.Paragraph != 1 || a.Results[0].Link.Start != 5 {
		t.Errorf("book after the restore: %+v", a)
	}
}

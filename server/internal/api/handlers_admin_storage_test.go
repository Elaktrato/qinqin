package api_test

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
)

type storageEnv struct {
	ts         *httptest.Server
	db         *sql.DB
	dir        string
	done       chan struct{}
	owner      string // admin token
	alice, bob string
	aliceID    int64
	bobID      int64
}

func newStorageEnv(t *testing.T) storageEnv {
	t.Helper()
	e := storageEnv{dir: t.TempDir(), db: dbtest.Open(t), done: make(chan struct{}, 8)}
	e.ts = newTestServer(e.db, api.New(e.db, e.dir, nil, api.WithStorageDone(e.done)))
	t.Cleanup(e.ts.Close)
	e.owner = registerUser(t, e.ts.URL, "owner", "")
	e.alice = registerUser(t, e.ts.URL, "alice", e.owner)
	e.bob = registerUser(t, e.ts.URL, "bobby", e.owner)
	e.aliceID, e.bobID = userID(t, e.db, "alice"), userID(t, e.db, "bobby")
	return e
}

func (e storageEnv) file(t *testing.T, rel string, size int) {
	t.Helper()
	p := filepath.Join(e.dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(strings.Repeat("q", size)), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (e storageEnv) clip(t *testing.T, uid int64, key string, size int) {
	t.Helper()
	if _, err := e.db.Exec(`INSERT INTO ai_speech_clips (user_id, key, provider, model, voice, lang, media_type, ext, bytes, created_at, used_at)
		VALUES (?, ?, 'openai', 'm', 'v', 'zh', 'audio/mpeg', 'mp3', ?, 't', 't')`, uid, key, size); err != nil {
		t.Fatal(err)
	}
	e.file(t, "ai-speech/"+itoa(uid)+"/"+key+".mp3", size)
}

func (e storageEnv) waitScan(t *testing.T) {
	t.Helper()
	select {
	case <-e.done:
	case <-time.After(30 * time.Second):
		t.Fatal("the storage scan did not finish")
	}
}

type storageAnswer struct {
	FreshSeconds int `json:"freshSeconds"`
	Scan         struct {
		Running  bool `json:"running"`
		Failed   bool `json:"failed"`
		Progress *struct {
			Phase string `json:"phase"`
		} `json:"progress"`
	} `json:"scan"`
	Report *struct {
		ComputedAt string `json:"computedAt"`
		Stale      bool   `json:"stale"`
		TotalBytes int64  `json:"totalBytes"`
		Categories []struct {
			ID    string `json:"id"`
			Bytes int64  `json:"bytes"`
			Files int64  `json:"files"`
		} `json:"categories"`
		Users     []storageUserBody `json:"users"`
		UserCount int               `json:"userCount"`
		Largest   []struct {
			Category string `json:"category"`
			UserID   int64  `json:"userId"`
			Username string `json:"username"`
			Bytes    int64  `json:"bytes"`
		} `json:"largest"`
	} `json:"report"`
}

type storageUserBody struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Books    struct {
		Bytes int64 `json:"bytes"`
		Files int64 `json:"files"`
	} `json:"books"`
	AIAudio struct {
		Bytes int64 `json:"bytes"`
	} `json:"aiAudio"`
	Total int64 `json:"totalBytes"`
}

func (e storageEnv) get(t *testing.T) (storageAnswer, string) {
	t.Helper()
	resp := doJSON(t, "GET", e.ts.URL, "/api/admin/storage", e.owner, nil)
	if resp.StatusCode != 200 {
		t.Fatalf("GET storage = %d", resp.StatusCode)
	}
	raw, _ := io.ReadAll(resp.Body)
	var a storageAnswer
	if err := json.Unmarshal(raw, &a); err != nil {
		t.Fatal(err)
	}
	return a, string(raw)
}

var storageRoutes = []struct{ method, path string }{
	{"GET", "/api/admin/storage"},
	{"POST", "/api/admin/storage/refresh"},
	{"GET", "/api/admin/storage/users"},
	{"DELETE", "/api/admin/storage/users/1/ai-audio"},
	{"POST", "/api/admin/storage/backups/prune"},
	{"GET", "/api/admin/storage/quotas"},
	{"PUT", "/api/admin/storage/quotas/server"},
	{"PUT", "/api/admin/storage/quotas/groups/1"},
	{"PUT", "/api/admin/storage/quotas/users/1"},
	{"GET", "/api/admin/storage/files"},
	{"GET", "/api/admin/storage/orphans"},
	{"POST", "/api/admin/storage/orphans/remove"},
}

func TestStorageRoutesAreForAdminsOnly(t *testing.T) {
	e := newStorageEnv(t)
	e.file(t, "backups/pre-restore/"+itoa(e.aliceID)+"/20260101-000000.000.zip", 10)
	e.file(t, "backups/pre-restore/"+itoa(e.aliceID)+"/20260102-000000.000.zip", 10)
	e.clip(t, e.aliceID, strings.Repeat("a", 64), 10)
	for _, rt := range storageRoutes {
		if r := doJSON(t, rt.method, e.ts.URL, rt.path, "", nil); r.StatusCode != 401 {
			t.Errorf("anonymous %s %s = %d, want 401", rt.method, rt.path, r.StatusCode)
		}
		for _, tok := range []string{e.alice, e.bob} {
			if r := doJSON(t, rt.method, e.ts.URL, rt.path, tok, nil); r.StatusCode != 403 {
				t.Errorf("user %s %s = %d, want 403", rt.method, rt.path, r.StatusCode)
			}
		}
	}
	// nothing ran or went for a non-admin
	if _, err := os.Stat(filepath.Join(e.dir, "backups/pre-restore", itoa(e.aliceID), "20260101-000000.000.zip")); err != nil {
		t.Errorf("a refused prune removed a file: %v", err)
	}
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM ai_speech_clips`).Scan(&n)
	if n != 1 {
		t.Errorf("a refused clear removed clips: %d left", n)
	}
	select {
	case <-e.done:
		t.Error("a refused request started a scan")
	default:
	}
}

func TestStorageReportIsComputedOnRequestAndCached(t *testing.T) {
	e := newStorageEnv(t)
	e.file(t, "books/"+itoa(e.aliceID)+"/1.json", 300)
	e.file(t, "books/"+itoa(e.aliceID)+"/1.segments.json", 100)
	e.file(t, "journal/"+itoa(e.bobID)+"/01SECRETPHOTO.jpg", 700)
	e.clip(t, e.aliceID, strings.Repeat("b", 64), 50)

	first, _ := e.get(t)
	if first.Report != nil || !first.Scan.Running || first.FreshSeconds != 600 {
		t.Fatalf("first answer = %+v, want a running scan and no report", first)
	}
	e.waitScan(t)
	a, raw := e.get(t)
	if a.Report == nil || a.Scan.Running || a.Report.Stale {
		t.Fatalf("second answer = %s", raw)
	}
	cats := map[string]int64{}
	for _, c := range a.Report.Categories {
		cats[c.ID] = c.Bytes
	}
	if cats["books"] != 400 || cats["journalPhotos"] != 700 || cats["aiAudio"] != 50 {
		t.Errorf("categories = %+v", a.Report.Categories)
	}
	if a.Report.UserCount != 3 || len(a.Report.Users) != 3 || a.Report.Users[0].Username == "" {
		t.Errorf("users = %+v (%d)", a.Report.Users, a.Report.UserCount)
	}
	if len(a.Report.Largest) == 0 || a.Report.Largest[0].Username != "bobby" || a.Report.Largest[0].Bytes != 700 || a.Report.Largest[0].Category != "journalPhotos" {
		t.Errorf("largest = %+v", a.Report.Largest)
	}
	for _, secret := range []string{"01SECRETPHOTO", "segments", ".json", ".jpg", strings.Repeat("b", 64)} {
		if strings.Contains(raw, secret) {
			t.Errorf("the answer names %q", secret)
		}
	}
	// A fresh report starts no new scan.
	if again, _ := e.get(t); again.Scan.Running {
		t.Error("a fresh report started a scan")
	}
	// Refresh starts one at once.
	resp := doJSON(t, "POST", e.ts.URL, "/api/admin/storage/refresh", e.owner, nil)
	var ref storageAnswer
	decodeJSON(t, resp, &ref)
	if resp.StatusCode != 202 || !ref.Scan.Running || ref.Scan.Progress == nil {
		t.Errorf("refresh = %d %+v", resp.StatusCode, ref.Scan)
	}
	e.waitScan(t)
}

func TestStorageUsersArePagedAndOwnTheirFiles(t *testing.T) {
	e := newStorageEnv(t)
	e.file(t, "books/"+itoa(e.aliceID)+"/1.json", 5000)
	e.file(t, "books/"+itoa(e.bobID)+"/7.json", 30)
	empty := doJSON(t, "GET", e.ts.URL, "/api/admin/storage/users", e.owner, nil)
	var none struct {
		Total int               `json:"total"`
		Users []storageUserBody `json:"users"`
	}
	decodeJSON(t, empty, &none)
	if none.Total != 0 || none.Users == nil || len(none.Users) != 0 {
		t.Errorf("users before a scan = %+v", none)
	}
	e.get(t)
	e.waitScan(t)
	var page struct {
		ComputedAt string            `json:"computedAt"`
		Total      int               `json:"total"`
		Users      []storageUserBody `json:"users"`
	}
	decodeJSON(t, doJSON(t, "GET", e.ts.URL, "/api/admin/storage/users?offset=0&limit=1", e.owner, nil), &page)
	if page.Total != 3 || len(page.Users) != 1 || page.Users[0].Username != "alice" || page.Users[0].Books.Bytes != 5000 || page.ComputedAt == "" {
		t.Fatalf("page 1 = %+v", page)
	}
	decodeJSON(t, doJSON(t, "GET", e.ts.URL, "/api/admin/storage/users?offset=1&limit=50", e.owner, nil), &page)
	if len(page.Users) != 2 {
		t.Fatalf("page 2 = %+v", page)
	}
	for _, u := range page.Users {
		if u.Username == "bobby" && u.Books.Bytes != 30 {
			t.Errorf("bobby's books = %+v (alice's counted for him?)", u.Books)
		}
		if u.Username == "alice" {
			t.Error("alice is on two pages")
		}
	}
	decodeJSON(t, doJSON(t, "GET", e.ts.URL, "/api/admin/storage/users?offset=99", e.owner, nil), &page)
	if len(page.Users) != 0 {
		t.Errorf("past the end = %+v", page.Users)
	}
	for _, bad := range []string{"offset=-1", "offset=x", "limit=0", "limit=201", "limit=x"} {
		if r := doJSON(t, "GET", e.ts.URL, "/api/admin/storage/users?"+bad, e.owner, nil); r.StatusCode != 400 {
			t.Errorf("?%s = %d, want 400", bad, r.StatusCode)
		}
	}
}

func TestAdminClearsOneUsersAIAudio(t *testing.T) {
	e := newStorageEnv(t)
	e.clip(t, e.aliceID, strings.Repeat("c", 64), 40)
	e.clip(t, e.aliceID, strings.Repeat("d", 64), 60)
	e.clip(t, e.bobID, strings.Repeat("e", 64), 70)
	e.get(t)
	e.waitScan(t)

	resp := doJSON(t, "DELETE", e.ts.URL, "/api/admin/storage/users/"+itoa(e.aliceID)+"/ai-audio", e.owner, ownerReauth)
	var got struct {
		Clips int   `json:"clips"`
		Bytes int64 `json:"bytes"`
	}
	decodeJSON(t, resp, &got)
	if resp.StatusCode != 200 || got.Clips != 2 || got.Bytes != 100 {
		t.Fatalf("clear = %d %+v", resp.StatusCode, got)
	}
	var alice, bob int
	e.db.QueryRow(`SELECT COUNT(*) FROM ai_speech_clips WHERE user_id = ?`, e.aliceID).Scan(&alice)
	e.db.QueryRow(`SELECT COUNT(*) FROM ai_speech_clips WHERE user_id = ?`, e.bobID).Scan(&bob)
	if alice != 0 || bob != 1 {
		t.Errorf("clips left: alice %d, bobby %d", alice, bob)
	}
	if _, err := os.Stat(filepath.Join(e.dir, "ai-speech", itoa(e.aliceID))); !os.IsNotExist(err) {
		t.Errorf("alice's clip folder: %v", err)
	}
	if _, err := os.Stat(filepath.Join(e.dir, "ai-speech", itoa(e.bobID), strings.Repeat("e", 64)+".mp3")); err != nil {
		t.Errorf("bobby's clip: %v", err)
	}
	var detail string
	if err := e.db.QueryRow(`SELECT detail FROM auth_audit WHERE action = 'ai_audio_cleared' AND target_id = ?`, e.aliceID).Scan(&detail); err != nil || detail != `{"bytes":100,"count":2}` {
		t.Errorf("audit = %q, %v", detail, err)
	}
	// The report is stale now: the next GET measures again.
	if a, _ := e.get(t); !a.Scan.Running || a.Report == nil || !a.Report.Stale {
		t.Errorf("after the clear: running %v, report %v", a.Scan.Running, a.Report)
	}
	e.waitScan(t)
	for _, id := range []string{"999999", "x"} {
		if r := doJSON(t, "DELETE", e.ts.URL, "/api/admin/storage/users/"+id+"/ai-audio", e.owner, ownerReauth); r.StatusCode != 404 {
			t.Errorf("unknown user %s = %d, want 404", id, r.StatusCode)
		}
	}
}

func TestPruneKeepsEachUsersNewestSafetyExport(t *testing.T) {
	e := newStorageEnv(t)
	a, b := "backups/pre-restore/"+itoa(e.aliceID)+"/", "backups/pre-restore/"+itoa(e.bobID)+"/"
	e.file(t, a+"20260101-000000.000.zip", 100)
	e.file(t, a+"20260102-000000.000.zip", 200)
	e.file(t, a+"20260103-000000.000.zip", 300)
	e.file(t, b+"20260101-000000.000.zip", 50)
	resp := doJSON(t, "POST", e.ts.URL, "/api/admin/storage/backups/prune", e.owner, ownerReauth)
	var got struct {
		Files int   `json:"files"`
		Bytes int64 `json:"bytes"`
	}
	decodeJSON(t, resp, &got)
	if resp.StatusCode != 200 || got.Files != 2 || got.Bytes != 300 {
		t.Fatalf("prune = %d %+v", resp.StatusCode, got)
	}
	for rel, want := range map[string]bool{a + "20260101-000000.000.zip": false, a + "20260102-000000.000.zip": false,
		a + "20260103-000000.000.zip": true, b + "20260101-000000.000.zip": true} {
		_, err := os.Stat(filepath.Join(e.dir, rel))
		if (err == nil) != want {
			t.Errorf("%s kept = %v, want %v", rel, err == nil, want)
		}
	}
	var detail string
	if err := e.db.QueryRow(`SELECT detail FROM auth_audit WHERE action = 'safety_exports_pruned'`).Scan(&detail); err != nil || detail != `{"bytes":300,"count":2}` {
		t.Errorf("audit = %q, %v", detail, err)
	}
	// The user still downloads the newest.
	var ticket struct {
		URL string `json:"url"`
	}
	decodeJSON(t, doJSON(t, "POST", e.ts.URL, "/api/account/restore/safety-export", e.alice, nil), &ticket)
	if r := doJSON(t, "GET", e.ts.URL, ticket.URL, "", nil); r.StatusCode != 200 {
		t.Errorf("download of the newest = %d", r.StatusCode)
	}
}

// shape is a JSON value's key structure: objects by their sorted keys,
// arrays by their first element, every scalar (and null) alike.
func shape(v any) string {
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		out := "{"
		for _, k := range keys {
			out += k + ":" + shape(x[k]) + ","
		}
		return out + "}"
	case []any:
		if len(x) == 0 {
			return "[]"
		}
		return "[" + shape(x[0]) + "]"
	}
	return "_"
}

// The live answers have exactly the keys of docs/contracts/storage/storage.json.
func TestStorageAnswersMatchTheContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/storage/storage.json")
	if err != nil {
		t.Fatal(err)
	}
	var c map[string]any
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	fixture := func(path ...string) any {
		var v any = c
		for _, p := range path {
			v = v.(map[string]any)[p]
		}
		return v
	}
	live := func(resp *http.Response) any {
		var v any
		decodeJSON(t, resp, &v)
		return v
	}
	same := func(name string, got, want any) {
		t.Helper()
		if shape(got) != shape(want) {
			t.Errorf("%s:\n live    %s\n fixture %s", name, shape(got), shape(want))
		}
	}
	e := newStorageEnv(t)
	e.file(t, "books/"+itoa(e.aliceID)+"/1.json", 300)
	e.file(t, "journal/999/01X.jpg", 60)
	e.file(t, "packs/levels/old-levels/1/levels.json", 30)
	e.clip(t, e.bobID, strings.Repeat("f", 64), 50)
	if _, err := e.db.Exec(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, language) VALUES ('d', 'D', '1', 'x', 'x', 't', 'zh')`); err != nil {
		t.Fatal(err)
	}
	// The users page before any scan: asked first, because GET /api/admin/storage starts the scan and a fast
	// scan would otherwise already list users.
	same("usersPage.beforeAScan", live(doJSON(t, "GET", e.ts.URL, "/api/admin/storage/users", e.owner, nil)), fixture("usersPage", "beforeAScan"))
	same("running", live(doJSON(t, "GET", e.ts.URL, "/api/admin/storage", e.owner, nil)), fixture("running"))
	e.waitScan(t)
	same("answer", live(doJSON(t, "GET", e.ts.URL, "/api/admin/storage", e.owner, nil)), fixture("answer"))
	same("usersPage.answer", live(doJSON(t, "GET", e.ts.URL, "/api/admin/storage/users?offset=0&limit=50", e.owner, nil)), fixture("usersPage", "answer"))
	resp := doJSON(t, "POST", e.ts.URL, "/api/admin/storage/refresh", e.owner, nil)
	if resp.StatusCode != int(fixture("refresh", "status").(float64)) {
		t.Errorf("refresh = %d", resp.StatusCode)
	}
	same("refresh", live(resp), fixture("refresh", "answer"))
	e.waitScan(t)
	same("clearAIAudio", live(doJSON(t, "DELETE", e.ts.URL, "/api/admin/storage/users/"+itoa(e.bobID)+"/ai-audio", e.owner, ownerReauth)), fixture("clearAIAudio", "answer"))
	same("pruneBackups", live(doJSON(t, "POST", e.ts.URL, "/api/admin/storage/backups/prune", e.owner, ownerReauth)), fixture("pruneBackups", "answer"))
}

package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"sync"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
	"qinqin/internal/lang"
)

// fakeLanguagePacks offers ja (with German meanings) and zh; ja's three packs
// are installed. Install waits for release when it is set.
type fakeLanguagePacks struct {
	mu        sync.Mutex
	installed map[string]int
	meanings  map[string]int
	installs  [][]string
	removed   []string
	release   chan struct{}
	started   chan struct{}
	sticky    bool // a removal leaves the packs installed (each re-authenticated try removes them again)
}

func newFakeLanguagePacks() *fakeLanguagePacks {
	return &fakeLanguagePacks{installed: map[string]int{"ja": 3}, meanings: map[string]int{}}
}

func (f *fakeLanguagePacks) Bundled(context.Context) ([]api.BundledLanguage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return []api.BundledLanguage{
		{Code: "ja", Packs: 3, Installed: f.installed["ja"], Bytes: 300,
			Meanings: []api.BundledMeaning{{Code: "de", Packs: 1, Installed: f.meanings["ja"], Bytes: 10}}},
		{Code: "zh", Packs: 2, Installed: f.installed["zh"], Bytes: 200},
	}, nil
}

func (f *fakeLanguagePacks) Install(_ context.Context, code string, meanings []string, progress func(done, total int)) (int, error) {
	f.mu.Lock()
	f.installs = append(f.installs, append([]string{code}, meanings...))
	release, started := f.release, f.started
	f.mu.Unlock()
	progress(1, 2)
	if started != nil {
		close(started)
	}
	if release != nil {
		<-release
	}
	progress(2, 2)
	f.mu.Lock()
	defer f.mu.Unlock()
	f.installed[code] = map[string]int{"ja": 3, "zh": 2}[code]
	if len(meanings) > 0 {
		f.meanings[code] = 1
	}
	return 2, nil
}

func (f *fakeLanguagePacks) Remove(_ context.Context, code string, removed func(typ, packID string)) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := f.installed[code]
	for i := 0; i < n; i++ {
		removed("dictionary", code+"-pack")
	}
	f.removed = append(f.removed, code)
	if f.sticky {
		return n, nil
	}
	f.installed[code] = 0
	f.meanings[code] = 0
	return n, nil
}

type languagePacksBody struct {
	Languages []struct {
		api.BundledLanguage
		Workspaces int `json:"workspaces"`
		Cards      int `json:"cards"`
	} `json:"languages"`
	Running *struct {
		Language    string `json:"language"`
		Done, Total int
	} `json:"running"`
	Failed string `json:"failed"`
}

func readLanguagePacks(t *testing.T, r *http.Response) languagePacksBody {
	t.Helper()
	defer r.Body.Close()
	var b languagePacksBody
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestLanguagePacksInstallAndRemoveOneLanguage(t *testing.T) {
	lang.Register(lang.Ja{})
	sqlDB := dbtest.Open(t)
	f := newFakeLanguagePacks()
	done := make(chan struct{}, 4)
	ts := newTestServer(sqlDB, api.New(sqlDB, t.TempDir(), nil, api.WithLanguagePacks(f), api.WithFirstSeedDone(func() { done <- struct{}{} })))
	t.Cleanup(ts.Close)
	admin := registerUser(t, ts.URL, "admin", "")
	learner := registerUser(t, ts.URL, "learner", admin)
	r := doJSON(t, "POST", ts.URL, "/api/workspaces", learner, map[string]any{"language": "ja", "name": "Japanese"})
	var ws struct {
		ID int64 `json:"id"`
	}
	decodeJSON(t, r, &ws)
	if r.StatusCode != http.StatusCreated {
		t.Fatalf("workspace = %d", r.StatusCode)
	}
	if _, err := sqlDB.Exec(`INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, written, created_at, version, updated_at, modified_at)
		SELECT user_id, id, 'c1', 'vocab', 1, '猫', 't', 1, 't', 't' FROM workspaces WHERE id = ?`, ws.ID); err != nil {
		t.Fatal(err)
	}

	if r := doJSON(t, "GET", ts.URL, "/api/admin/language-packs", learner, nil); r.StatusCode != http.StatusForbidden {
		t.Errorf("a learner read the list: %d", r.StatusCode)
	}
	got := readLanguagePacks(t, doJSON(t, "GET", ts.URL, "/api/admin/language-packs", admin, nil))
	if len(got.Languages) != 2 || got.Languages[0].Code != "ja" || got.Languages[0].Workspaces != 1 || got.Languages[0].Cards != 1 ||
		got.Languages[0].Installed != 3 || got.Running != nil || got.Failed != "" {
		t.Fatalf("GET = %+v", got)
	}

	for body, want := range map[string]int{`{"meanings":["es"]}`: 400, `{"meanings":[],"x":1}`: 400} {
		if r := doJSON(t, "POST", ts.URL, "/api/admin/language-packs/zh", admin, json.RawMessage(body)); r.StatusCode != want {
			t.Errorf("POST %s = %d, want %d", body, r.StatusCode, want)
		}
	}
	if r := doJSON(t, "POST", ts.URL, "/api/admin/language-packs/ko", admin, map[string]any{"meanings": []string{}}); r.StatusCode != http.StatusNotFound {
		t.Errorf("POST ko = %d, want 404", r.StatusCode)
	}
	f.mu.Lock()
	f.release, f.started = make(chan struct{}), make(chan struct{})
	started := f.started
	f.mu.Unlock()
	r = doJSON(t, "POST", ts.URL, "/api/admin/language-packs/ja", admin, map[string]any{"meanings": []string{"de", "en", "de"}})
	if r.StatusCode != http.StatusAccepted {
		t.Fatalf("POST ja = %d", r.StatusCode)
	}
	r.Body.Close()
	<-started
	if got = readLanguagePacks(t, doJSON(t, "GET", ts.URL, "/api/admin/language-packs", admin, nil)); got.Running == nil || got.Running.Language != "ja" {
		t.Errorf("while installing: %+v", got.Running)
	}
	if r := doJSON(t, "POST", ts.URL, "/api/admin/language-packs/zh", admin, map[string]any{"meanings": []string{}}); r.StatusCode != http.StatusConflict {
		t.Errorf("second install = %d, want 409", r.StatusCode)
	}
	if r := doJSON(t, "DELETE", ts.URL, "/api/admin/language-packs/ja", admin, proofOf("admin")); r.StatusCode != http.StatusConflict {
		t.Errorf("remove while installing = %d, want 409", r.StatusCode)
	}
	f.mu.Lock()
	close(f.release)
	f.release, f.started = nil, nil
	f.mu.Unlock()
	<-done
	if !slices.EqualFunc(f.installs, [][]string{{"ja", "de"}}, slices.Equal) {
		t.Errorf("installs %v", f.installs)
	}
	if got = readLanguagePacks(t, doJSON(t, "GET", ts.URL, "/api/admin/language-packs", admin, nil)); got.Running != nil || got.Languages[0].Meanings[0].Installed != 1 {
		t.Errorf("after the install: %+v", got)
	}

	// Removing asks for the password, keeps the learner's workspace and cards.
	if r := doJSON(t, "DELETE", ts.URL, "/api/admin/language-packs/ja", admin, map[string]any{}); r.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("remove without the password = %d, want 422", r.StatusCode)
	}
	r = doJSON(t, "DELETE", ts.URL, "/api/admin/language-packs/ja", admin, proofOf("admin"))
	if r.StatusCode != http.StatusOK {
		t.Fatalf("remove = %d", r.StatusCode)
	}
	got = readLanguagePacks(t, r)
	if got.Running != nil {
		t.Errorf("the removal's answer still shows %+v running", got.Running)
	}
	if got.Languages[0].Installed != 0 || got.Languages[0].Workspaces != 1 || got.Languages[0].Cards != 1 {
		t.Errorf("after the removal: %+v", got.Languages[0])
	}
	var audited int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'pack_uninstalled'`).Scan(&audited); err != nil || audited != 3 {
		t.Errorf("audited %d removals, %v; want 3", audited, err)
	}
	if r := doJSON(t, "DELETE", ts.URL, "/api/admin/language-packs/ja", admin, proofOf("admin")); r.StatusCode != http.StatusNotFound {
		t.Errorf("remove again = %d, want 404", r.StatusCode)
	}
}

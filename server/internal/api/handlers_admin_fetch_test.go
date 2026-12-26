package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"qinqin/internal/fetchpack"
	"qinqin/internal/pack"
	"qinqin/internal/secretbox"
	"qinqin/internal/speech"
	"qinqin/internal/speech/engine"
)

const fetchContractPath = "../../../docs/contracts/speech/fetch.json"

// namedAnswer is one named answer of fetch.json.
type namedAnswer struct {
	Name   string          `json:"name"`
	Answer json.RawMessage `json:"answer"`
}

// fetchContract is the part of fetch.json these tests compare with.
type fetchContract struct {
	Available struct {
		Answers []namedAnswer `json:"answers"`
	} `json:"available"`
	Start struct {
		Cases []struct {
			Name   string          `json:"name"`
			Body   json.RawMessage `json:"body"`
			ID     string          `json:"id"`
			Status int             `json:"status"`
			Answer json.RawMessage `json:"answer"`
			Error  string          `json:"error"`
		} `json:"cases"`
	} `json:"start"`
	Progress struct {
		States []string `json:"states"`
	} `json:"progress"`
	Speech struct {
		Answers []namedAnswer `json:"answers"`
		Put     []struct {
			Name   string          `json:"name"`
			Body   json.RawMessage `json:"body"`
			Status int             `json:"status"`
			Error  string          `json:"error"`
		} `json:"put"`
	} `json:"speech"`
}

func readFetchContract(t *testing.T) fetchContract {
	t.Helper()
	raw, err := os.ReadFile(fetchContractPath)
	if err != nil {
		t.Fatal(err)
	}
	var c fetchContract
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

// contractAnswer is the named answer of a list.
func contractAnswer(t *testing.T, list []namedAnswer, name string) json.RawMessage {
	t.Helper()
	for _, a := range list {
		if a.Name == name {
			return a.Answer
		}
	}
	t.Fatalf("no contract answer %q", name)
	return nil
}

// sameJSON reports whether a and b are the same JSON value.
func sameJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	var va, vb any
	if err := json.Unmarshal(a, &va); err != nil {
		t.Fatalf("not JSON: %s", a)
	}
	if err := json.Unmarshal(b, &vb); err != nil {
		t.Fatalf("not JSON: %s", b)
	}
	return reflect.DeepEqual(va, vb)
}

// fetchServer is a gate server whose pack fetches go to f; nothing reaches
// the network.
func fetchServer(t *testing.T, f packFetcher, opts ...Option) (*server, http.Handler, gateActors, chan string) {
	t.Helper()
	done := make(chan string, 4)
	opts = append([]Option{func(s *server) {
		s.fetchArea.fetcher = f
		s.test.fetchDone = done
	}}, opts...)
	s, h, _, a, _ := newGateServerFresh(t, opts...)
	return s, h, a, done
}

// call sends method path with body ("" none) as token.
func call(t *testing.T, h http.Handler, method, path, token, body string) (int, []byte) {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.RemoteAddr = "192.0.2.30:1234"
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w.Code, w.Body.Bytes()
}

func errorCode(b []byte) string {
	var e struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(b, &e)
	return e.Error
}

// waitFetch waits for the fetch job of id to end.
func waitFetch(t *testing.T, done chan string, id string) {
	t.Helper()
	select {
	case got := <-done:
		if got != id {
			t.Fatalf("the fetch of %s ended, want %s", got, id)
		}
	case <-time.After(10 * time.Second):
		t.Fatalf("the fetch of %s did not end", id)
	}
}

// stepFetcher reports each progress step, then waits for the test to let
// it go on; it ends by writing a tiny pack of the recipe, unless err is set
// (then it leaves a partial file in out and returns err). It never touches
// the network.
type stepFetcher struct {
	reached chan fetchpack.Progress
	next    chan struct{}
	err     error

	mu    sync.Mutex
	calls int
	ctx   context.Context
}

func newStepFetcher() *stepFetcher {
	return &stepFetcher{reached: make(chan fetchpack.Progress), next: make(chan struct{})}
}

func (f *stepFetcher) Fetch(ctx context.Context, r fetchpack.Recipe, out string, progress func(fetchpack.Progress)) error {
	f.mu.Lock()
	f.calls++
	f.ctx = ctx
	f.mu.Unlock()
	total := r.Bytes()
	step := func(p fetchpack.Progress) error {
		progress(p)
		select {
		case f.reached <- p:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case <-f.next:
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, "partial.tmp"), []byte("half"), 0o644); err != nil {
		return err
	}
	if err := step(fetchpack.Progress{State: fetchpack.StateFetching, Total: total}); err != nil {
		return err
	}
	if err := step(fetchpack.Progress{State: fetchpack.StateFetching, Done: total / 2, Total: total}); err != nil {
		return err
	}
	if f.err != nil {
		return f.err
	}
	if err := step(fetchpack.Progress{State: fetchpack.StateVerifying, Done: total, Total: total}); err != nil {
		return err
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := writeTinySpeechPack(out, r); err != nil {
		return err
	}
	progress(fetchpack.Progress{State: fetchpack.StateDone, Done: total, Total: total})
	return nil
}

// cancelled reports whether the last fetch's context ended.
func (f *stepFetcher) cancelled() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ctx != nil && f.ctx.Err() != nil
}

func (f *stepFetcher) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

// writeTinySpeechPack writes the files of r with small bodies and the
// manifest that pins them, as a fetch would after every check passed.
func writeTinySpeechPack(dir string, r fetchpack.Recipe) error {
	m := pack.Manifest{ID: r.ID, Name: r.Name, Version: r.Version, Type: r.Type, Language: r.Language,
		License: r.License, Attribution: r.Attribution, Format: pack.FormatKokoroONNX}
	add := func(name, role, voice string) error {
		body := []byte("tiny " + name)
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, body, 0o644); err != nil {
			return err
		}
		sum := sha256.Sum256(body)
		m.Files = append(m.Files, pack.File{Name: name, Role: role, Voice: voice, Bytes: int64(len(body)), SHA256: hex.EncodeToString(sum[:])})
		return nil
	}
	for _, f := range r.Files {
		if err := add(f.Name, f.Role, f.Voice); err != nil {
			return err
		}
	}
	for _, a := range r.Archives {
		for _, mb := range a.Members {
			if err := add(mb.Name, mb.Role, ""); err != nil {
				return err
			}
		}
	}
	if err := add("LICENSE", pack.RoleLicence, ""); err != nil {
		return err
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "manifest.json"), raw, 0o644)
}

// fetchStages lists the fetch stages left under <data>/packs.
func fetchStages(t *testing.T, s *server) []string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(s.dataDir, "packs", fetchStagePrefix+"*"))
	return m
}

// Every route of the area is an administrator's session only: anonymous
// and signed-in non-administrators get 403 forbidden, an administrator's
// access token 403 token_not_allowed (fetch.json, note).
func TestAdminFetchRoutesAreAdminSessionsOnly(t *testing.T) {
	f := newStepFetcher()
	s, h, a, _ := fetchServer(t, f)
	tok := newTokenActors(t, s.db)
	for _, rt := range s.fetchArea.routes() {
		if rt.access != accAdmin || rt.token.scope != tokNone {
			t.Errorf("%s: access %s, token %+v; want admin, no tokens", rt.pattern, rt.access, rt.token)
		}
		method, path, _ := strings.Cut(rt.pattern, " ")
		path = strings.ReplaceAll(path, "{id}", "kokoro-zh")
		body := ""
		if method != http.MethodGet {
			body = `{"license":"Apache-2.0","enabled":true}`
		}
		for who, token := range map[string]string{"anonymous": "", "non-admin": a.user, "admin token": tok.adminPatW} {
			want := "forbidden"
			if who == "admin token" {
				want = "token_not_allowed"
			}
			if status, b := call(t, h, method, path, token, body); status != http.StatusForbidden || errorCode(b) != want {
				t.Errorf("%s as %s = %d %s, want 403 %s", rt.pattern, who, status, b, want)
			}
		}
	}
	if f.callCount() != 0 {
		t.Errorf("a refused caller started a fetch")
	}
}

// The list is the contract's: both recipes, their download sizes, nothing
// installed, idle.
func TestAvailableListsTheRecipes(t *testing.T) {
	c := readFetchContract(t)
	_, h, a, _ := fetchServer(t, newStepFetcher())
	status, b := call(t, h, http.MethodGet, "/api/admin/packs/available", a.admin, "")
	if status != http.StatusOK || !sameJSON(t, b, contractAnswer(t, c.Available.Answers, "nothing installed yet")) {
		t.Errorf("GET available = %d %s, want the contract's answer", status, b)
	}
}

// QINQIN_PACK_FETCH=off: an empty list, and every start 403
// pack_fetch_disabled before anything else is looked at.
func TestFetchingSwitchedOff(t *testing.T) {
	c := readFetchContract(t)
	f := newStepFetcher()
	_, h, a, _ := fetchServer(t, f, WithPackFetch(false))
	status, b := call(t, h, http.MethodGet, "/api/admin/packs/available", a.admin, "")
	if status != http.StatusOK || !sameJSON(t, b, contractAnswer(t, c.Available.Answers, "fetching switched off")) {
		t.Errorf("GET available = %d %s, want the contract's answer", status, b)
	}
	for _, body := range []string{`{"license":"Apache-2.0"}`, `{"license":"other"}`, `{`} {
		status, b := call(t, h, http.MethodPost, "/api/admin/packs/available/kokoro-zh", a.admin, body)
		if status != http.StatusForbidden || errorCode(b) != "pack_fetch_disabled" {
			t.Errorf("POST %s with fetching off = %d %s, want 403 pack_fetch_disabled", body, status, b)
		}
	}
	if f.callCount() != 0 {
		t.Errorf("a fetch started while fetching is off")
	}
}

// The contract's refusals: another licence string (409), an id without a
// recipe (404), an unknown member (400), and no licence at all (400).
func TestStartFetchRefusals(t *testing.T) {
	c := readFetchContract(t)
	f := newStepFetcher()
	_, h, a, _ := fetchServer(t, f)
	for _, tc := range c.Start.Cases {
		if tc.Status == http.StatusAccepted || tc.Error == "fetch_busy" || tc.Error == "pack_fetch_disabled" {
			continue // TestFetchProgressThroughTheStates, TestOneFetchAtATime, TestFetchingSwitchedOff
		}
		status, b := call(t, h, http.MethodPost, "/api/admin/packs/available/"+tc.ID, a.admin, string(tc.Body))
		if status != tc.Status || errorCode(b) != tc.Error {
			t.Errorf("%s: %d %s, want %d %s", tc.Name, status, b, tc.Status, tc.Error)
		}
	}
	if status, b := call(t, h, http.MethodPost, "/api/admin/packs/available/kokoro-zh", a.admin, `{}`); status != http.StatusBadRequest {
		t.Errorf("no licence: %d %s, want 400", status, b)
	}
	if status, _ := call(t, h, http.MethodGet, "/api/admin/packs/available/kokoro-es", a.admin, ""); status != http.StatusNotFound {
		t.Errorf("progress of an id without a recipe: %d, want 404", status)
	}
	if f.callCount() != 0 {
		t.Errorf("a refused start fetched")
	}
}

// A fetch answers 202 at once and runs in the background; its progress goes
// fetching → verifying → installing → done, and the pack is installed.
func TestFetchProgressThroughTheStates(t *testing.T) {
	c := readFetchContract(t)
	f := newStepFetcher()
	s, h, a, done := fetchServer(t, f)
	progress := func() fetchProgress {
		t.Helper()
		status, b := call(t, h, http.MethodGet, "/api/admin/packs/available/kokoro-zh", a.admin, "")
		var p fetchProgress
		if status != http.StatusOK || json.Unmarshal(b, &p) != nil {
			t.Fatalf("GET progress = %d %s", status, b)
		}
		return p
	}
	if p := progress(); p != (fetchProgress{State: fetchpack.StateIdle}) {
		t.Errorf("before any fetch: %+v, want idle 0/0", p)
	}
	var starts json.RawMessage
	for _, tc := range c.Start.Cases {
		if tc.Name == "starts" {
			starts = tc.Answer
		}
	}
	status, b := call(t, h, http.MethodPost, "/api/admin/packs/available/kokoro-zh", a.admin, `{"license":"Apache-2.0"}`)
	if status != http.StatusAccepted || !sameJSON(t, b, starts) {
		t.Fatalf("POST = %d %s, want 202 %s", status, b, starts)
	}
	r, _ := fetchpack.Find("kokoro-zh")
	total := r.Bytes()
	seen := map[string]bool{}
	for _, want := range []fetchProgress{
		{State: fetchpack.StateFetching, Total: total},
		{State: fetchpack.StateFetching, Done: total / 2, Total: total},
		{State: fetchpack.StateVerifying, Done: total, Total: total},
	} {
		<-f.reached
		if p := progress(); p != want {
			t.Errorf("progress = %+v, want %+v", p, want)
		}
		seen[want.State] = true
		if want.State == fetchpack.StateVerifying {
			// Hold the pack mutex: the install waits for it, so it shows.
			s.dictArea.packMu.Lock()
		}
		f.next <- struct{}{}
	}
	deadline := time.Now().Add(5 * time.Second)
	for progress().State != fetchpack.StateInstalling {
		if time.Now().After(deadline) {
			t.Fatalf("never installing: %+v", progress())
		}
		time.Sleep(5 * time.Millisecond)
	}
	seen[fetchpack.StateInstalling] = true
	if p := progress(); p.Done != total || p.Total != total {
		t.Errorf("installing: %+v", p)
	}
	s.dictArea.packMu.Unlock()
	waitFetch(t, done, "kokoro-zh")
	if p := progress(); p != (fetchProgress{State: fetchpack.StateDone, Done: total, Total: total}) {
		t.Errorf("after the install: %+v, want done", p)
	}
	seen[fetchpack.StateDone] = true
	for _, st := range c.Progress.States {
		if !seen[st] && st != fetchpack.StateIdle && st != fetchpack.StateFailed {
			t.Errorf("the state %s was never shown", st)
		}
	}
	var version string
	if err := s.db.QueryRow(`SELECT version FROM speech_packs WHERE pack_id = 'kokoro-zh' AND deleted_at IS NULL`).Scan(&version); err != nil || version != r.Version {
		t.Errorf("installed version %q %v, want %s", version, err, r.Version)
	}
	if _, err := os.Stat(filepath.Join(s.dataDir, "packs", "speech", "kokoro-zh", r.Version, "zf_001.bin")); err != nil {
		t.Errorf("the pack's files: %v", err)
	}
	if st := fetchStages(t, s); len(st) != 0 {
		t.Errorf("stages left: %v", st)
	}
	// The install is audited for the administrator who started the fetch (#583).
	var actor, detail string
	if err := s.db.QueryRow(`SELECT actor_name, detail FROM auth_audit WHERE action = 'pack_installed'`).Scan(&actor, &detail); err != nil ||
		actor != "gate-admin" || detail != `{"kind":"speech","packId":"kokoro-zh"}` {
		t.Errorf("pack_installed = %q %s %v, want gate-admin and the speech pack", actor, detail, err)
	}
	_, b = call(t, h, http.MethodGet, "/api/admin/packs/available", a.admin, "")
	var list struct {
		Packs []availableBody `json:"packs"`
	}
	_ = json.Unmarshal(b, &list)
	for _, p := range list.Packs {
		if p.ID == "kokoro-zh" && (!p.Installed || p.FilesMissing || p.State != fetchpack.StateDone) {
			t.Errorf("kokoro-zh on the list after the install: %+v", p)
		}
		if p.ID == "kokoro-ja" && (p.Installed || p.State != fetchpack.StateIdle) {
			t.Errorf("kokoro-ja on the list: %+v", p)
		}
	}
	if s.maint.inFlight.Load() != 0 {
		t.Errorf("writes in flight after the fetch: %d", s.maint.inFlight.Load())
	}
}

// One fetch at a time: a second start is 409 fetch_busy whatever its id.
// DELETE cancels the running one: 204 once its stage is gone, and its
// state is idle; DELETE with none running is 204 too.
func TestOneFetchAtATimeAndCancel(t *testing.T) {
	f := newStepFetcher()
	s, h, a, done := fetchServer(t, f)
	if status, b := call(t, h, http.MethodPost, "/api/admin/packs/available/kokoro-zh", a.admin, `{"license":"Apache-2.0"}`); status != http.StatusAccepted {
		t.Fatalf("first start = %d %s", status, b)
	}
	<-f.reached
	for _, tc := range []struct{ id, licence string }{{"kokoro-ja", "Apache-2.0 AND BSD-3-Clause"}, {"kokoro-zh", "Apache-2.0"}} {
		status, b := call(t, h, http.MethodPost, "/api/admin/packs/available/"+tc.id, a.admin, `{"license":"`+tc.licence+`"}`)
		if status != http.StatusConflict || errorCode(b) != "fetch_busy" {
			t.Errorf("a second start (%s) = %d %s, want 409 fetch_busy", tc.id, status, b)
		}
	}
	// The stage sweeper leaves the running fetch's stage alone, however old,
	// and removes a stale one a crash left.
	stages := fetchStages(t, s)
	if len(stages) != 1 {
		t.Fatalf("stages while fetching: %v", stages)
	}
	stale := filepath.Join(s.dataDir, "packs", fetchStagePrefix+"crashed")
	if err := os.Mkdir(stale, 0o755); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-2 * time.Hour)
	for _, d := range []string{stages[0], stale} {
		if err := os.Chtimes(d, old, old); err != nil {
			t.Fatal(err)
		}
	}
	s.sweepStages(filepath.Join(s.dataDir, "packs"))
	if _, err := os.Stat(stages[0]); err != nil {
		t.Errorf("the sweeper removed the running fetch's stage: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("the sweeper kept a stale fetch stage: %v", err)
	}
	// Cancelling another id leaves the running fetch alone.
	if status, _ := call(t, h, http.MethodDelete, "/api/admin/packs/available/kokoro-ja", a.admin, ""); status != http.StatusNoContent {
		t.Errorf("DELETE of an id not fetching = %d, want 204", status)
	}
	if f.cancelled() {
		t.Errorf("DELETE of another id cancelled the fetch")
	}
	if status, _ := call(t, h, http.MethodDelete, "/api/admin/packs/available/kokoro-zh", a.admin, ""); status != http.StatusNoContent {
		t.Errorf("DELETE = %d, want 204", status)
	}
	waitFetch(t, done, "kokoro-zh")
	if !f.cancelled() {
		t.Errorf("DELETE did not cancel the fetch")
	}
	if st := fetchStages(t, s); len(st) != 0 {
		t.Errorf("stages left after the cancel: %v", st)
	}
	status, b := call(t, h, http.MethodGet, "/api/admin/packs/available/kokoro-zh", a.admin, "")
	if status != http.StatusOK || !sameJSON(t, b, []byte(`{"state":"idle","done":0,"total":0}`)) {
		t.Errorf("after the cancel: %d %s, want idle", status, b)
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM speech_packs`).Scan(&n); err != nil || n != 0 {
		t.Errorf("speech packs after a cancel: %d %v", n, err)
	}
	// Free again: a new fetch starts.
	if status, b := call(t, h, http.MethodPost, "/api/admin/packs/available/kokoro-ja", a.admin, `{"license":"Apache-2.0 AND BSD-3-Clause"}`); status != http.StatusAccepted {
		t.Errorf("a start after the cancel = %d %s", status, b)
	}
	<-f.reached
	call(t, h, http.MethodDelete, "/api/admin/packs/available/kokoro-ja", a.admin, "")
	waitFetch(t, done, "kokoro-ja")
}

// A download, size or hash failure is failed pack_fetch_failed with the
// bytes so far; nothing is installed and nothing is left behind.
func TestFailedFetchLeavesNothing(t *testing.T) {
	f := newStepFetcher()
	f.err = errors.Join(fetchpack.ErrFailed, errors.New("model_quantized.onnx: SHA-256 mismatch"))
	s, h, a, done := fetchServer(t, f)
	if status, b := call(t, h, http.MethodPost, "/api/admin/packs/available/kokoro-zh", a.admin, `{"license":"Apache-2.0"}`); status != http.StatusAccepted {
		t.Fatalf("start = %d %s", status, b)
	}
	r, _ := fetchpack.Find("kokoro-zh")
	for range 2 {
		<-f.reached
		f.next <- struct{}{}
	}
	waitFetch(t, done, "kokoro-zh")
	status, b := call(t, h, http.MethodGet, "/api/admin/packs/available/kokoro-zh", a.admin, "")
	var p fetchProgress
	_ = json.Unmarshal(b, &p)
	if status != http.StatusOK || p != (fetchProgress{State: fetchpack.StateFailed, Done: r.Bytes() / 2, Total: r.Bytes(), Error: "pack_fetch_failed"}) {
		t.Errorf("after a failure: %d %s", status, b)
	}
	if bytes.Contains(b, []byte("SHA-256")) || bytes.Contains(b, []byte(s.dataDir)) {
		t.Errorf("the progress tells the cause: %s", b)
	}
	if st := fetchStages(t, s); len(st) != 0 {
		t.Errorf("stages left after a failure: %v", st)
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM speech_packs`).Scan(&n); err != nil || n != 0 {
		t.Errorf("speech packs after a failure: %d %v", n, err)
	}
}

// fakeEngine is a detected engine whose processes are named.
type fakeEngine struct {
	st      engine.Status
	running map[string]bool
}

func (e fakeEngine) Status() engine.Status    { return e.st }
func (e fakeEngine) Running(lang string) bool { return e.running[lang] }

// fakeCache is a clip cache of a fixed size.
type fakeCache struct {
	bytes   int64
	cleared int
}

func (c *fakeCache) Bytes(context.Context) (int64, error) { return c.bytes, nil }
func (c *fakeCache) Clear(context.Context) error          { c.cleared++; c.bytes = 0; return nil }

// Server admin → Speech answers the contract's shape: a running engine with
// ja installed, and a build without the engine. PUT sets the switch.
func TestSpeechAdmin(t *testing.T) {
	c := readFetchContract(t)
	eng := fakeEngine{st: engine.Status{Available: true, Protocol: 2, ORTVersion: "1.30.0", JPreprocess: "0.17.0", Espeak: "1.52.0"}, running: map[string]bool{"ja": true}}
	cache := &fakeCache{bytes: 7340032}
	s, h, a, _ := fetchServer(t, newStepFetcher(), WithSpeechEngine(eng), WithSpeechCache(cache), WithSecrets(secretbox.NewSealer(make([]byte, 32)), nil))
	if _, err := s.db.Exec(`INSERT INTO speech_packs (pack_id, language, name, version, license, attribution, created_at, updated_at)
		VALUES ('kokoro-ja', 'ja', 'Kokoro Japanese voice', '1.0-1939ad2a', 'Apache-2.0 AND BSD-3-Clause', 'x', 't', 't')`); err != nil {
		t.Fatal(err)
	}
	status, b := call(t, h, http.MethodGet, "/api/admin/speech", a.admin, "")
	if status != http.StatusOK || !sameJSON(t, b, contractAnswer(t, c.Speech.Answers, "running")) {
		t.Errorf("GET speech = %d %s, want the contract's running answer", status, b)
	}
	for _, tc := range c.Speech.Put {
		status, b := call(t, h, http.MethodPut, "/api/admin/speech", a.admin, string(tc.Body))
		if status != tc.Status || (tc.Error != "" && errorCode(b) != tc.Error) {
			t.Errorf("PUT %s: %d %s, want %d %s", tc.Name, status, b, tc.Status, tc.Error)
		}
		if status == http.StatusOK {
			var got speechAdminBody
			if err := json.Unmarshal(b, &got); err != nil || got.Enabled {
				t.Errorf("PUT %s answered %s, want the GET shape with enabled false", tc.Name, b)
			}
		}
	}
	if status, _ := call(t, h, http.MethodPut, "/api/admin/speech", a.admin, `{}`); status != http.StatusBadRequest {
		t.Errorf("PUT without enabled = %d, want 400", status)
	}
	_, b = call(t, h, http.MethodGet, "/api/admin/speech", a.admin, "")
	var got speechAdminBody
	if json.Unmarshal(b, &got) != nil || got.Enabled {
		t.Errorf("after switching off: %s", b)
	}
	if status, _ := call(t, h, http.MethodPut, "/api/admin/speech", a.admin, `{"enabled":true}`); status != http.StatusOK {
		t.Errorf("switching on = %d", status)
	}
	// Each switch is audited as a settings change (#583): the contract's PUT cases, then the switch back on.
	rows, err := s.db.Query(`SELECT actor_name, detail FROM auth_audit WHERE action = 'settings_changed' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	var audited []string
	for rows.Next() {
		var actor, detail string
		if err := rows.Scan(&actor, &detail); err != nil {
			t.Fatal(err)
		}
		audited = append(audited, actor+" "+detail)
	}
	rows.Close()
	if n := len(audited); n < 2 || audited[n-1] != `gate-admin {"enabled":true,"field":"speech"}` || audited[n-2] != `gate-admin {"enabled":false,"field":"speech"}` {
		t.Errorf("speech audit rows = %v, want the switch off and on by gate-admin", audited)
	}
	// Switching on what is on changes nothing and writes no row.
	call(t, h, http.MethodPut, "/api/admin/speech", a.admin, `{"enabled":true}`)
	var after int
	s.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'settings_changed'`).Scan(&after)
	if after != len(audited) {
		t.Errorf("an unchanged switch wrote a row: %d rows, want %d", after, len(audited))
	}
	if status, _ := call(t, h, http.MethodDelete, "/api/admin/speech/cache", a.admin, ""); status != http.StatusNoContent || cache.cleared != 1 {
		t.Errorf("DELETE cache = %d, cleared %d times", status, cache.cleared)
	}

	// A build without the engine, no secret, nothing installed, an empty cache.
	_, h2, a2, _ := fetchServer(t, newStepFetcher(), WithSecrets(secretbox.NewSealer(make([]byte, 32)), nil))
	status, b = call(t, h2, http.MethodGet, "/api/admin/speech", a2.admin, "")
	if status != http.StatusOK || !sameJSON(t, b, contractAnswer(t, c.Speech.Answers, "a build without the engine")) {
		t.Errorf("GET speech without an engine = %d %s, want the contract's answer", status, b)
	}
	_, h3, a3, _ := fetchServer(t, newStepFetcher())
	_, b = call(t, h3, http.MethodGet, "/api/admin/speech", a3.admin, "")
	if json.Unmarshal(b, &got) != nil || got.Secret != "missing" {
		t.Errorf("without QINQIN_SECRET: %s, want secret missing", b)
	}
	_, h4, a4, _ := fetchServer(t, newStepFetcher(), WithSpeechEngine(fakeEngine{st: engine.Status{Code: engine.ReasonProtocol, Protocol: 1}}))
	_, b = call(t, h4, http.MethodGet, "/api/admin/speech", a4.admin, "")
	if json.Unmarshal(b, &got) != nil || got.Engine.Available || got.Engine.Reason != "protocol" || got.Languages[0].Engine || got.Languages[0].Process != "idle" {
		t.Errorf("an engine of another protocol: %s", b)
	}
}

// Without the speech service's cache, the clip rows and files are the
// cache: their size is reported, and emptying it removes both.
func TestClearSpeechCacheRemovesRowsAndFiles(t *testing.T) {
	s, h, a, _ := fetchServer(t, newStepFetcher())
	sum := strings.Repeat("ab", 32)
	for i, key := range []string{strings.Repeat("0a", 32), strings.Repeat("1b", 32)} {
		if _, err := s.db.Exec(`INSERT INTO speech_clips (key, bytes, seconds, model_sha, voice_sha, created_at, used_at) VALUES (?, ?, 1, ?, ?, 't', 't')`,
			key, 1000*(i+1), sum, sum); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(s.dataDir, speech.CacheDir, key[:2], key+".wav")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("RIFF"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cacheBytes := func() int64 {
		_, b := call(t, h, http.MethodGet, "/api/admin/speech", a.admin, "")
		var got speechAdminBody
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatalf("GET speech: %s", b)
		}
		return got.CacheBytes
	}
	if n := cacheBytes(); n != 3000 {
		t.Errorf("cacheBytes = %d, want 3000", n)
	}
	if status, b := call(t, h, http.MethodDelete, "/api/admin/speech/cache", a.admin, ""); status != http.StatusNoContent {
		t.Fatalf("DELETE cache = %d %s", status, b)
	}
	if n := cacheBytes(); n != 0 {
		t.Errorf("cacheBytes after emptying = %d", n)
	}
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM speech_clips`).Scan(&n); err != nil || n != 0 {
		t.Errorf("clip rows left: %d %v", n, err)
	}
	if _, err := os.Stat(filepath.Join(s.dataDir, speech.CacheDir)); !os.IsNotExist(err) {
		t.Errorf("clip files left: %v", err)
	}
	// An empty cache empties again.
	if status, _ := call(t, h, http.MethodDelete, "/api/admin/speech/cache", a.admin, ""); status != http.StatusNoContent {
		t.Errorf("emptying an empty cache = %d", status)
	}
}

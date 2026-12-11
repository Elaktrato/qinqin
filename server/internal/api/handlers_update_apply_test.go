package api_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
	"qinqin/internal/update"
)

// applySecret stands in for a webhook id; it must never leave the server.
const applySecret = "0f1e2d3c-webhook-secret"

type fakeDeployer struct {
	mu     sync.Mutex
	srv    *httptest.Server
	status int
	hits   int
}

func newFakeDeployer(t *testing.T) *fakeDeployer {
	t.Helper()
	f := &fakeDeployer{status: http.StatusNoContent}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.hits++
		st := f.status
		f.mu.Unlock()
		w.WriteHeader(st)
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fakeDeployer) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.hits
}

type fakeReseeder struct {
	mu   sync.Mutex
	due  []string
	runs int
}

func (f *fakeReseeder) Due(context.Context) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.due...), nil
}

func (f *fakeReseeder) Run(context.Context) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.runs++
	n := len(f.due)
	f.due = nil
	return n, nil
}

type applyEnv struct {
	ts         *httptest.Server
	db         *sql.DB
	admin, bob string
	deployer   *fakeDeployer
	seeder     *fakeReseeder
	data       string
}

// updateSettingsOf maps a provider environment, by variable name, to the
// settings config.Load reads from it.
func updateSettingsOf(m map[string]string) update.ProviderSettings {
	return update.ProviderSettings{
		Provider: m["QINQIN_UPDATE_PROVIDER"], URL: m["QINQIN_UPDATE_URL"], URLFile: m["QINQIN_UPDATE_URL_FILE"],
		Token: m["QINQIN_UPDATE_PROVIDER_TOKEN"], TokenFile: m["QINQIN_UPDATE_PROVIDER_TOKEN_FILE"],
		AgentDir: m["QINQIN_UPDATE_AGENT_DIR"], AllowPrivate: m["QINQIN_UPDATE_ALLOW_PRIVATE"],
	}
}

// newApplyEnv runs version 0.6.0 with the release check on (0.7.0 out) and
// the given provider environment; env values may use {deployer} for the fake
// provider's URL.
func newApplyEnv(t *testing.T, image string, env map[string]string, opts ...api.Option) *applyEnv {
	t.Helper()
	var hits int
	gh := fakeReleases(t, &hits)
	e := &applyEnv{db: dbtest.Open(t), deployer: newFakeDeployer(t), seeder: &fakeReseeder{}, data: t.TempDir()}
	for k, v := range env {
		env[k] = strings.ReplaceAll(v, "{deployer}", e.deployer.srv.URL)
	}
	cfg := update.NewProviderConfig(updateSettingsOf(env), os.ReadFile, e.data)
	if cfg.Kind != update.KindManual && cfg.Problem != "" {
		t.Fatalf("provider problem %q", cfg.Problem)
	}
	all := append([]api.Option{
		api.WithBuild(api.Build{Version: "0.6.0"}),
		api.WithUpdateChecker(update.NewChecker(update.Config{BaseURL: gh.URL})),
		api.WithUpdateProvider(update.NewProvider(cfg), update.ParseImage(image)),
		api.WithReseeder(e.seeder),
	}, opts...)
	e.ts = newTestServer(e.db, api.New(e.db, e.data, nil, all...))
	t.Cleanup(e.ts.Close)
	e.admin = registerUser(t, e.ts.URL, "admin", "")
	e.bob = registerUser(t, e.ts.URL, "bob", e.admin)
	if _, err := e.db.Exec(`UPDATE update_settings SET enabled = 1`); err != nil {
		t.Fatal(err)
	}
	if st, _ := getMap(t, e.ts, "GET", "/api/admin/update", e.admin, nil); st != 200 {
		t.Fatalf("release check: %d", st)
	}
	return e
}

func portainerEnv() map[string]string {
	return map[string]string{"QINQIN_UPDATE_PROVIDER": "portainer", "QINQIN_UPDATE_URL": "{deployer}/api/stacks/webhooks/" + applySecret, "QINQIN_UPDATE_ALLOW_PRIVATE": "1"}
}

func (e *applyEnv) backupNow(t *testing.T, db bool) {
	t.Helper()
	detail := `{"count":1,"db":true}`
	if !db {
		detail = `{"count":1,"db":false}`
	}
	if _, err := e.db.Exec(`INSERT INTO auth_audit (at, action, actor_name, detail) VALUES (?, 'server_backup_created', 'x', ?)`,
		time.Now().UTC().Format(time.RFC3339), detail); err != nil {
		t.Fatal(err)
	}
}

func rawBody(t *testing.T, ts *httptest.Server, method, path, token string, body any) (int, string) {
	t.Helper()
	resp := doJSON(t, method, ts.URL, path, token, body)
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func applyBody(extra map[string]any) map[string]any {
	b := map[string]any{"target": "0.7.0", "confirm": true, "currentPassword": "Secret-pass-1-admin"}
	for k, v := range extra {
		b[k] = v
	}
	return b
}

func TestUpdateApplyRoutesNeedAnAdmin(t *testing.T) {
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:latest", portainerEnv())
	for _, c := range [][2]string{{"GET", "/api/admin/update/apply"}, {"POST", "/api/admin/update/apply"},
		{"POST", "/api/admin/update/provider/test"}, {"POST", "/api/admin/update/seed"}} {
		if st, _ := getMap(t, e.ts, c[0], c[1], "", applyBody(nil)); st != http.StatusUnauthorized {
			t.Errorf("%s %s anonymous = %d, want 401", c[0], c[1], st)
		}
		if st, _ := getMap(t, e.ts, c[0], c[1], e.bob, applyBody(nil)); st != http.StatusForbidden {
			t.Errorf("%s %s as a user = %d, want 403", c[0], c[1], st)
		}
	}
	if e.deployer.count() != 0 || e.seeder.runs != 0 {
		t.Errorf("a refused caller reached the provider (%d) or the seed (%d)", e.deployer.count(), e.seeder.runs)
	}
}

func TestUpdateApplyManualByDefault(t *testing.T) {
	e := newApplyEnv(t, "", map[string]string{})
	st, m := getMap(t, e.ts, "GET", "/api/admin/update/apply", e.admin, nil)
	p, _ := m["provider"].(map[string]any)
	if st != 200 || p["kind"] != "manual" || p["configured"] != false || m["blocked"] != "no_provider" {
		t.Fatalf("manual = %d %v", st, m)
	}
	if tg, _ := m["target"].(map[string]any); tg["version"] != "0.7.0" || tg["tag"] != "v0.7.0" {
		t.Errorf("target %v", m["target"])
	}
	if im, _ := m["image"].(map[string]any); im["pinning"] != "unknown" {
		t.Errorf("image %v", m["image"])
	}
	st, m = getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil))
	if st != 409 || m["error"] != "update_unavailable" || m["reason"] != "no_provider" {
		t.Errorf("apply without a provider = %d %v", st, m)
	}
	if st, m := getMap(t, e.ts, "POST", "/api/admin/update/provider/test", e.admin, nil); st != 409 || m["reason"] != "no_provider" {
		t.Errorf("test without a provider = %d %v", st, m)
	}
}

func TestUpdateApplyThroughPortainer(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:latest", portainerEnv())

	st, body := rawBody(t, e.ts, "GET", "/api/admin/update/apply", e.admin, nil)
	if st != 200 || strings.Contains(body, applySecret) || strings.Contains(body, e.deployer.srv.URL) {
		t.Fatalf("GET = %d, holds a secret: %s", st, body)
	}
	var v map[string]any
	json.Unmarshal([]byte(body), &v)
	if p, _ := v["provider"].(map[string]any); p["kind"] != "portainer" || p["configured"] != true || v["blocked"] != "" {
		t.Fatalf("GET = %v", v)
	}
	if b, _ := v["backup"].(map[string]any); b["lastAt"] != nil || b["fresh"] != false || b["maxAgeSeconds"] != float64(3600) {
		t.Errorf("backup = %v", v["backup"])
	}

	for _, c := range []struct {
		name   string
		body   map[string]any
		status int
		code   string
		reason string
	}{
		{"no confirm", applyBody(map[string]any{"confirm": false}), 422, "confirm_required", ""},
		{"another target", applyBody(map[string]any{"target": "0.6.5"}), 409, "update_unavailable", "target_changed"},
		{"no backup", applyBody(nil), 409, "backup_required", ""},
		{"skip without password", applyBody(map[string]any{"skipBackup": true, "currentPassword": ""}), 422, "password_required", ""},
		{"skip with a wrong password", applyBody(map[string]any{"skipBackup": true, "currentPassword": "nope"}), 403, "wrong_password", ""},
	} {
		st, m := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, c.body)
		if st != c.status || m["error"] != c.code || (c.reason != "" && m["reason"] != c.reason) {
			t.Errorf("%s = %d %v", c.name, st, m)
		}
	}
	// A backup without the database does not count.
	e.backupNow(t, false)
	if st, m := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil)); st != 409 || m["error"] != "backup_required" {
		t.Errorf("packs-only backup = %d %v", st, m)
	}
	if e.deployer.count() != 0 {
		t.Fatalf("the provider was called before the checks passed")
	}
	e.backupNow(t, true)
	st, m := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil))
	a, _ := m["attempt"].(map[string]any)
	if st != 202 || a["state"] != "sent" || a["provider"] != "portainer" || a["from"] != "0.6.0" || a["target"] != "0.7.0" ||
		a["backupAt"] == nil || a["backupSkipped"] != false || a["actor"] != "admin" || m["waitSeconds"] != float64(600) {
		t.Fatalf("apply = %d %v", st, m)
	}
	if e.deployer.count() != 1 {
		t.Errorf("provider calls = %d", e.deployer.count())
	}
	// One at a time.
	if st, m := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil)); st != 409 || m["error"] != "update_running" {
		t.Errorf("second apply = %d %v", st, m)
	}
	st, body = rawBody(t, e.ts, "GET", "/api/admin/update/apply", e.admin, nil)
	json.Unmarshal([]byte(body), &v)
	if st != 200 || v["running"] == nil || v["blocked"] != "update_running" || strings.Contains(body, applySecret) {
		t.Errorf("GET while running = %d %s", st, body)
	}
	if strings.Contains(logs.String(), applySecret) || strings.Contains(logs.String(), e.deployer.srv.URL) {
		t.Errorf("the log holds the provider's address:\n%s", logs.String())
	}
	var audited int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'update_requested' AND detail LIKE '%"provider":"portainer"%'`).Scan(&audited)
	if audited != 1 {
		t.Errorf("update_requested audits = %d", audited)
	}

	// The new version starts on the same database: the attempt completes.
	h := api.New(e.db, e.data, nil, api.WithBuild(api.Build{Version: "0.7.0"}))
	ts2 := httptest.NewServer(h)
	t.Cleanup(ts2.Close)
	_, m = getMap(t, ts2, "GET", "/api/admin/update/apply", e.admin, nil)
	list, _ := m["attempts"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["state"] != "completed" || list[0].(map[string]any)["resultVersion"] != "0.7.0" || m["running"] != nil {
		t.Errorf("after the restart = %v", m)
	}
}

func TestUpdateApplySkippedBackupIsLogged(t *testing.T) {
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:latest", portainerEnv())
	st, m := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(map[string]any{"skipBackup": true}))
	a, _ := m["attempt"].(map[string]any)
	if st != 202 || a["backupSkipped"] != true || a["backupAt"] != nil {
		t.Fatalf("apply = %d %v", st, m)
	}
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'update_requested' AND detail LIKE '%"backupSkipped":true%'`).Scan(&n)
	if n != 1 {
		t.Errorf("skipped backup not audited")
	}
}

func TestUpdateApplyProviderRefuses(t *testing.T) {
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:latest", portainerEnv())
	e.deployer.status = http.StatusUnauthorized
	e.backupNow(t, true)
	st, body := rawBody(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil))
	var m map[string]any
	json.Unmarshal([]byte(body), &m)
	if st != 502 || m["error"] != "provider_failed" || m["reason"] != "unauthorized" || strings.Contains(body, applySecret) {
		t.Fatalf("refused = %d %s", st, body)
	}
	_, m = getMap(t, e.ts, "GET", "/api/admin/update/apply", e.admin, nil)
	list, _ := m["attempts"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["state"] != "rejected" || list[0].(map[string]any)["error"] != "unauthorized" || m["blocked"] != "" {
		t.Errorf("log = %v", m)
	}
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'update_failed' AND detail = '{"reason":"unauthorized"}'`).Scan(&n)
	if n != 1 {
		t.Errorf("update_failed audits = %d", n)
	}
}

// An accepted update whose "sent" state cannot be recorded still answers
// 202 (the provider has the request), and the failure is logged (#408).
func TestUpdateApplyMarkSentFailureIsLogged(t *testing.T) {
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:latest", portainerEnv())
	e.backupNow(t, true)
	if _, err := e.db.Exec(`CREATE TRIGGER boom BEFORE UPDATE OF state ON update_attempts WHEN NEW.state = 'sent' BEGIN SELECT RAISE(ABORT, 'attempts down'); END`); err != nil {
		t.Fatal(err)
	}
	st, m := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil))
	a, _ := m["attempt"].(map[string]any)
	if st != 202 || a["state"] != "requested" {
		t.Fatalf("apply = %d %v", st, m)
	}
	if !strings.Contains(logs.String(), "as sent") || !strings.Contains(logs.String(), "attempts down") {
		t.Errorf("the failed record was not logged:\n%s", logs.String())
	}
	if strings.Contains(logs.String(), applySecret) {
		t.Errorf("the log holds the provider's address:\n%s", logs.String())
	}
}

func TestUpdateApplyPinnedTag(t *testing.T) {
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:v0.6.0", portainerEnv())
	e.backupNow(t, true)
	if st, m := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil)); st != 409 || m["reason"] != "image_pinned" {
		t.Errorf("pinned with portainer = %d %v", st, m)
	}
	if _, m := getMap(t, e.ts, "GET", "/api/admin/update/apply", e.admin, nil); m["blocked"] != "image_pinned" {
		t.Errorf("GET blocked = %v", m["blocked"])
	}
}

func TestUpdateApplyThroughTheAgent(t *testing.T) {
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:v0.6.0", map[string]string{"QINQIN_UPDATE_PROVIDER": "agent"})
	e.backupNow(t, true)
	st, m := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil))
	if st != 202 {
		t.Fatalf("agent apply = %d %v", st, m)
	}
	b, err := os.ReadFile(filepath.Join(e.data, "updates", "request.json"))
	if err != nil {
		t.Fatal(err)
	}
	var req struct {
		Tag, Nonce string
	}
	json.Unmarshal(b, &req)
	if req.Tag != "v0.7.0" || len(req.Nonce) != 32 {
		t.Fatalf("request %s", b)
	}
	// The agent's status for this request reaches the page; another nonce does not.
	os.WriteFile(filepath.Join(e.data, "updates", "status.json"), []byte(`{"nonce":"`+req.Nonce+`","state":"running","at":"2026-12-01T10:00:00Z","message":"pulling"}`), 0o600)
	_, m = getMap(t, e.ts, "GET", "/api/admin/update/apply", e.admin, nil)
	if ag, _ := m["agent"].(map[string]any); ag["state"] != "running" || ag["message"] != "pulling" {
		t.Errorf("agent status = %v", m["agent"])
	}
	os.WriteFile(filepath.Join(e.data, "updates", "status.json"), []byte(`{"nonce":"other","state":"done","at":"2026-12-01T10:00:00Z"}`), 0o600)
	if _, m = getMap(t, e.ts, "GET", "/api/admin/update/apply", e.admin, nil); m["agent"] != nil {
		t.Errorf("a stale agent status = %v", m["agent"])
	}
	if st, m := getMap(t, e.ts, "POST", "/api/admin/update/provider/test", e.admin, nil); st != 200 || m["ok"] != true {
		t.Errorf("agent test = %d %v", st, m)
	}
}

func TestUpdateProviderTest(t *testing.T) {
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:latest", portainerEnv())
	st, m := getMap(t, e.ts, "POST", "/api/admin/update/provider/test", e.admin, nil)
	if st != 200 || m["ok"] != true || e.deployer.count() != 0 {
		t.Fatalf("test = %d %v (requests %d: the test must not trigger)", st, m, e.deployer.count())
	}
	e.deployer.srv.Close()
	st, body := rawBody(t, e.ts, "POST", "/api/admin/update/provider/test", e.admin, nil)
	if st != 200 || !strings.Contains(body, `"reason":"unreachable"`) || strings.Contains(body, applySecret) {
		t.Errorf("closed = %d %s", st, body)
	}
}

func TestUpdateApplyNeedsTheReleaseCheck(t *testing.T) {
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:latest", portainerEnv())
	e.db.Exec(`UPDATE update_settings SET enabled = 0`)
	if st, m := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil)); st != 409 || m["reason"] != "check_disabled" {
		t.Errorf("check off = %d %v", st, m)
	}
}

func TestUpdateRunSeed(t *testing.T) {
	e := newApplyEnv(t, "", map[string]string{})
	if st, m := getMap(t, e.ts, "POST", "/api/admin/update/seed", e.admin, nil); st != 409 || m["error"] != "nothing_to_seed" {
		t.Errorf("nothing due = %d %v", st, m)
	}
	e.seeder.due = []string{"hsk-mini"}
	_, m := getMap(t, e.ts, "GET", "/api/admin/update/apply", e.admin, nil)
	if sd, _ := m["seed"].(map[string]any); sd["available"] != true || len(sd["due"].([]any)) != 1 {
		t.Fatalf("seed = %v", m["seed"])
	}
	if st, _ := getMap(t, e.ts, "POST", "/api/admin/update/seed", e.admin, nil); st != 202 {
		t.Fatalf("run seed = %d", st)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		_, m = getMap(t, e.ts, "GET", "/api/admin/update/apply", e.admin, nil)
		sd, _ := m["seed"].(map[string]any)
		if sd["running"] == false && sd["lastRunAt"] != nil {
			if sd["lastCount"] != float64(1) || sd["failed"] != false || len(sd["due"].([]any)) != 0 {
				t.Errorf("after the seed = %v", sd)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("the seed did not finish: %v", sd)
		}
		time.Sleep(10 * time.Millisecond)
	}
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'packs_reseeded' AND detail = '{"count":1}'`).Scan(&n)
	if n != 1 {
		t.Errorf("packs_reseeded audits = %d", n)
	}
}

func applyKeys(m map[string]any) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// The answer of GET /api/admin/update/apply has the fixture's shape
// (docs/contracts/updates/apply.json).
func TestUpdateApplyAnswerMatchesTheContract(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/updates/apply.json")
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Blocked []string       `json:"blocked"`
		Answer  map[string]any `json:"answer"`
		Applied map[string]any `json:"applied"`
		Limits  struct {
			BackupMaxAgeSeconds float64 `json:"backupMaxAgeSeconds"`
		} `json:"limits"`
	}
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	if c.Limits.BackupMaxAgeSeconds != api.BackupMaxAge.Seconds() {
		t.Errorf("backup age: contract %v, server %v", c.Limits.BackupMaxAgeSeconds, api.BackupMaxAge)
	}
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:latest", portainerEnv())
	e.backupNow(t, true)
	e.seeder.due = []string{"hsk-mini"}
	_, got := getMap(t, e.ts, "GET", "/api/admin/update/apply", e.admin, nil)
	if !slices.Equal(applyKeys(got), applyKeys(c.Answer)) {
		t.Errorf("keys %v, contract %v", applyKeys(got), applyKeys(c.Answer))
	}
	for _, k := range []string{"provider", "image", "target", "backup", "seed"} {
		g, _ := got[k].(map[string]any)
		w, _ := c.Answer[k].(map[string]any)
		if !slices.Equal(applyKeys(g), applyKeys(w)) {
			t.Errorf("%s keys %v, contract %v", k, applyKeys(g), applyKeys(w))
		}
	}
	if !slices.Contains(c.Blocked, "update_running") || !slices.Contains(c.Blocked, "image_pinned") {
		t.Errorf("blocked %v", c.Blocked)
	}
	_, applied := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil))
	if !slices.Equal(applyKeys(applied), applyKeys(c.Applied)) {
		t.Errorf("applied keys %v, contract %v", applyKeys(applied), applyKeys(c.Applied))
	}
	ga, _ := applied["attempt"].(map[string]any)
	wa, _ := c.Applied["attempt"].(map[string]any)
	if !slices.Equal(applyKeys(ga), applyKeys(wa)) {
		t.Errorf("attempt keys %v, contract %v", applyKeys(ga), applyKeys(wa))
	}
}

// A successful off-site backup (#233) holds the database too: it satisfies
// the backup gate like a downloaded server backup.
func TestUpdateBackupGateCountsAnOffsiteBackup(t *testing.T) {
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:latest", portainerEnv())
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := e.db.Exec(`INSERT INTO offsite_backup_runs (kind, trigger, target, status, object, bytes, started_at, finished_at)
		VALUES ('backup', 'schedule', 's3', 'ok', 'x', 1, ?, ?), ('restore_test', 'manual', 's3', 'ok', 'x', 1, ?, ?)`, now, now, now, now); err != nil {
		t.Fatal(err)
	}
	_, v := getMap(t, e.ts, "GET", "/api/admin/update/apply", e.admin, nil)
	if b, _ := v["backup"].(map[string]any); b["lastAt"] != now || b["fresh"] != true {
		t.Fatalf("backup = %v", v["backup"])
	}
}

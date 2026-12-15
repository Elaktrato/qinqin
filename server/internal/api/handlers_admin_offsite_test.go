package api_test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
	"qinqin/internal/offsite"
	"qinqin/internal/secretbox"
)

type offsiteEnv struct {
	ts           *httptest.Server
	db           *sql.DB
	dir, nas     string
	runner       *offsite.Runner
	owner, alice string
}

func newOffsiteEnv(t *testing.T) offsiteEnv {
	t.Helper()
	t.Cleanup(offsite.SetWorkFactorForTest(10))
	e := offsiteEnv{dir: t.TempDir(), nas: t.TempDir(), db: dbtest.Open(t)}
	sealer := secretbox.NewSealer(bytes.Repeat([]byte{3}, 32))
	e.runner = &offsite.Runner{DB: e.db, DataDir: e.dir, Done: make(chan int64, 8), Logf: func(string, ...any) {},
		Store: &offsite.Store{DB: e.db, Current: sealer, LocalDir: e.nas}}
	e.ts = newTestServer(e.db, api.New(e.db, e.dir, nil, api.WithSecrets(sealer, nil), api.WithOffsite(e.runner)))
	t.Cleanup(e.ts.Close)
	e.owner = registerUser(t, e.ts.URL, "owner", "")
	e.alice = registerUser(t, e.ts.URL, "alice", e.owner)
	return e
}

func (e offsiteEnv) wait(t *testing.T) {
	t.Helper()
	select {
	case <-e.runner.Done:
	case <-time.After(30 * time.Second):
		t.Fatal("the off-site job did not finish")
	}
}

type offsiteAnswer struct {
	Settings struct {
		Enabled bool   `json:"enabled"`
		Target  string `json:"target"`
		Secret  string `json:"secret"`
		Keep    int    `json:"keep"`
		Key     *struct {
			ID string `json:"id"`
		} `json:"key"`
	} `json:"settings"`
	Environment struct {
		SecretAvailable bool `json:"secretAvailable"`
		LocalDir        bool `json:"localDir"`
	} `json:"environment"`
	Status struct {
		LastSuccess     *offsite.RunRecord `json:"lastSuccess"`
		LastFailure     *offsite.RunRecord `json:"lastFailure"`
		LastRestoreTest *offsite.RunRecord `json:"lastRestoreTest"`
		NextRunAt       *string            `json:"nextRunAt"`
		PausedByRestore bool               `json:"pausedByRestore"`
	} `json:"status"`
	Runs []offsite.RunRecord `json:"runs"`
}

func offsiteBody(t *testing.T, r *http.Response) []byte {
	t.Helper()
	b, err := io.ReadAll(r.Body)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func (e offsiteEnv) get(t *testing.T) (offsiteAnswer, string) {
	t.Helper()
	r := doJSON(t, "GET", e.ts.URL, "/api/admin/offsite-backup", e.owner, nil)
	raw := offsiteBody(t, r)
	if r.StatusCode != 200 {
		t.Fatalf("GET = %d %s", r.StatusCode, raw)
	}
	if r.Header.Get("Cache-Control") != "no-store" {
		t.Error("the answer may be cached")
	}
	var a offsiteAnswer
	if err := json.Unmarshal(raw, &a); err != nil {
		t.Fatal(err)
	}
	return a, string(raw)
}

func errCode(t *testing.T, r *http.Response) (int, map[string]any) {
	t.Helper()
	var b map[string]any
	json.Unmarshal(offsiteBody(t, r), &b)
	return r.StatusCode, b
}

var offsiteRoutes = []struct{ method, path string }{
	{"GET", "/api/admin/offsite-backup"},
	{"PUT", "/api/admin/offsite-backup"},
	{"POST", "/api/admin/offsite-backup/key"},
	{"POST", "/api/admin/offsite-backup/run"},
	{"POST", "/api/admin/offsite-backup/restore-test"},
}

func TestOffsiteRoutesAreForAdminsOnly(t *testing.T) {
	e := newOffsiteEnv(t)
	body := map[string]any{"passphrase": "a long enough passphrase"}
	for _, rt := range offsiteRoutes {
		if r := doJSON(t, rt.method, e.ts.URL, rt.path, "", body); r.StatusCode != 401 {
			t.Errorf("anonymous %s %s = %d, want 401", rt.method, rt.path, r.StatusCode)
		}
		if r := doJSON(t, rt.method, e.ts.URL, rt.path, e.alice, body); r.StatusCode != 403 {
			t.Errorf("user %s %s = %d, want 403", rt.method, rt.path, r.StatusCode)
		}
	}
	var n int
	e.db.QueryRow(`SELECT (SELECT COUNT(*) FROM offsite_backup_settings) + (SELECT COUNT(*) FROM offsite_backup_runs)`).Scan(&n)
	if n != 0 {
		t.Fatalf("a refused request wrote %d rows", n)
	}
}

func TestOffsiteSetupRunAndRestoreTest(t *testing.T) {
	e := newOffsiteEnv(t)
	const pass = "correct horse battery staple"
	a, _ := e.get(t)
	if a.Settings.Target != "s3" || a.Settings.Keep != 7 || a.Settings.Key != nil || !a.Environment.LocalDir || !a.Environment.SecretAvailable {
		t.Fatalf("defaults = %+v", a)
	}
	// Not ready yet.
	if st, b := errCode(t, doJSON(t, "POST", e.ts.URL, "/api/admin/offsite-backup/run", e.owner, nil)); st != 409 || b["error"] != "offsite_not_ready" || b["reason"] != "not_configured" {
		t.Fatalf("run before setup = %d %v", st, b)
	}
	// The key: a short passphrase, then the admin's password.
	if st, b := errCode(t, doJSON(t, "POST", e.ts.URL, "/api/admin/offsite-backup/key", e.owner, map[string]any{"passphrase": "short", "currentPassword": "Secret-pass-1-owner"})); st != 422 || b["error"] != "passphrase_invalid" {
		t.Fatalf("short passphrase = %d %v", st, b)
	}
	if st, b := errCode(t, doJSON(t, "POST", e.ts.URL, "/api/admin/offsite-backup/key", e.owner, map[string]any{"passphrase": pass})); st != 422 || b["error"] != "password_required" {
		t.Fatalf("no password = %d %v", st, b)
	}
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/offsite-backup/key", e.owner, map[string]any{"passphrase": pass, "currentPassword": "Secret-pass-1-owner"})
	raw := string(offsiteBody(t, r))
	if r.StatusCode != 200 || strings.Contains(raw, pass) || strings.Contains(raw, "AGE-SECRET") || strings.Contains(raw, "age1") {
		t.Fatalf("key = %d %s", r.StatusCode, raw)
	}
	// Settings: a bad field is answered before the password is checked.
	settings := map[string]any{"enabled": true, "target": "local", "frequency": "daily", "time": "03:00", "timeZone": "UTC", "keep": 3}
	bad := map[string]any{"enabled": true, "target": "s3", "s3": map[string]any{"endpoint": "https://s3.example.com", "region": "eu-central-1", "bucket": "Bad_Bucket", "accessKeyId": "AK"},
		"secret": "s3-secret", "frequency": "daily", "time": "03:00", "timeZone": "UTC", "keep": 3}
	if st, b := errCode(t, doJSON(t, "PUT", e.ts.URL, "/api/admin/offsite-backup", e.owner, bad)); st != 422 || b["error"] != "invalid_offsite_setting" || b["field"] != "bucket" {
		t.Fatalf("bad bucket = %d %v", st, b)
	}
	if st, b := errCode(t, doJSON(t, "PUT", e.ts.URL, "/api/admin/offsite-backup", e.owner, settings)); st != 422 || b["error"] != "password_required" {
		t.Fatalf("no password = %d %v", st, b)
	}
	settings["currentPassword"] = "wrong password!"
	if st, b := errCode(t, doJSON(t, "PUT", e.ts.URL, "/api/admin/offsite-backup", e.owner, settings)); st != 403 || b["error"] != "wrong_password" {
		t.Fatalf("wrong password = %d %v", st, b)
	}
	settings["currentPassword"] = "Secret-pass-1-owner"
	if st, b := errCode(t, doJSON(t, "PUT", e.ts.URL, "/api/admin/offsite-backup", e.owner, settings)); st != 200 {
		t.Fatalf("save = %d %v", st, b)
	}
	a, _ = e.get(t)
	if !a.Settings.Enabled || a.Settings.Target != "local" || a.Status.NextRunAt == nil {
		t.Fatalf("after save = %+v", a)
	}
	// Run now.
	r = doJSON(t, "POST", e.ts.URL, "/api/admin/offsite-backup/run", e.owner, nil)
	if r.StatusCode != 202 {
		t.Fatalf("run = %d %s", r.StatusCode, offsiteBody(t, r))
	}
	e.wait(t)
	a, _ = e.get(t)
	if a.Status.LastSuccess == nil || a.Status.LastSuccess.Trigger != "manual" || !strings.HasPrefix(a.Status.LastSuccess.Object, "qinqin-backup-") {
		t.Fatalf("after run = %+v", a.Status)
	}
	if _, err := os.Stat(filepath.Join(e.nas, a.Status.LastSuccess.Object)); err != nil {
		t.Fatalf("the backup is not in the directory: %v", err)
	}
	// A second run within the minute is limited.
	if st, b := errCode(t, doJSON(t, "POST", e.ts.URL, "/api/admin/offsite-backup/run", e.owner, nil)); st != 429 || b["error"] != "rate_limited" {
		t.Fatalf("second run = %d %v", st, b)
	}
	// The restore test with the passphrase.
	if r := doJSON(t, "POST", e.ts.URL, "/api/admin/offsite-backup/restore-test", e.owner, map[string]any{"passphrase": pass}); r.StatusCode != 202 {
		t.Fatalf("restore test = %d %s", r.StatusCode, offsiteBody(t, r))
	}
	e.wait(t)
	a, rawAnswer := e.get(t)
	if a.Status.LastRestoreTest == nil || a.Status.LastRestoreTest.Status != "ok" || a.Status.LastRestoreTest.Object != a.Status.LastSuccess.Object {
		t.Fatalf("restore test = %+v", a.Status.LastRestoreTest)
	}
	if strings.Contains(rawAnswer, pass) || strings.Contains(rawAnswer, e.nas) {
		t.Fatal("the answer names the passphrase or the directory")
	}
	// Audited without detail that could hold a secret.
	for _, action := range []string{"offsite_backup_key_created", "offsite_backup_configured", "offsite_backup_started", "offsite_backup_restore_tested"} {
		var detail string
		if err := e.db.QueryRow(`SELECT detail FROM auth_audit WHERE action = ?`, action).Scan(&detail); err != nil {
			t.Errorf("no audit row %s: %v", action, err)
		}
		if strings.Contains(detail, pass) {
			t.Errorf("%s detail holds the passphrase", action)
		}
	}
	// The passphrase is stored nowhere.
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM offsite_backup_settings WHERE instr(CAST(key_wrapped AS TEXT), ?) > 0 OR instr(key_recipient, ?) > 0`, pass, pass).Scan(&n)
	if n != 0 {
		t.Fatal("the passphrase is in the database")
	}
}

func TestOffsiteCredentialIsNeverAnswered(t *testing.T) {
	e := newOffsiteEnv(t)
	s3 := map[string]any{"enabled": false, "target": "s3", "s3": map[string]any{"endpoint": "https://s3.example.com", "region": "eu-central-1", "bucket": "bkt", "accessKeyId": "AKIDEXAMPLE"},
		"secret": "very-secret-key", "frequency": "weekly", "weekday": 1, "time": "04:30", "timeZone": "Europe/Berlin", "keep": 7, "currentPassword": "Secret-pass-1-owner"}
	r := doJSON(t, "PUT", e.ts.URL, "/api/admin/offsite-backup", e.owner, s3)
	raw := string(offsiteBody(t, r))
	if r.StatusCode != 200 || strings.Contains(raw, "very-secret-key") || !strings.Contains(raw, `"secret":"set"`) {
		t.Fatalf("save = %d %s", r.StatusCode, raw)
	}
	// Turning on without a key is refused.
	s3["enabled"] = true
	delete(s3, "secret")
	if st, b := errCode(t, doJSON(t, "PUT", e.ts.URL, "/api/admin/offsite-backup", e.owner, s3)); st != 409 || b["error"] != "key_required" {
		t.Fatalf("enable without a key = %d %v", st, b)
	}
	// Another endpoint without the secret again.
	s3["enabled"] = false
	s3["s3"].(map[string]any)["endpoint"] = "https://elsewhere.example.com"
	if st, b := errCode(t, doJSON(t, "PUT", e.ts.URL, "/api/admin/offsite-backup", e.owner, s3)); st != 422 || b["error"] != "secret_reentry_required" {
		t.Fatalf("move without the secret = %d %v", st, b)
	}
	_, all := e.get(t)
	if strings.Contains(all, "very-secret-key") {
		t.Fatal("GET answered the secret")
	}
}

// TestOffsitePausedByRestore (#579): a server running from a backup's copy
// (the snapshot set the flag and turned the schedule off) says so, has no
// next run, and saving the settings with the schedule on clears it.
func TestOffsitePausedByRestore(t *testing.T) {
	e := newOffsiteEnv(t)
	doJSON(t, "POST", e.ts.URL, "/api/admin/offsite-backup/key", e.owner, map[string]any{"passphrase": "a passphrase for the test", "currentPassword": "Secret-pass-1-owner"})
	if a, _ := e.get(t); a.Status.PausedByRestore {
		t.Fatal("paused without a restore")
	}
	if _, err := e.db.Exec(`UPDATE offsite_backup_settings SET target = 'local', enabled = 0, paused_by_restore = 1`); err != nil {
		t.Fatal(err)
	}
	if a, _ := e.get(t); !a.Status.PausedByRestore || a.Status.NextRunAt != nil || a.Settings.Enabled {
		t.Fatalf("restored copy: %+v", a.Status)
	}
	r := doJSON(t, "PUT", e.ts.URL, "/api/admin/offsite-backup", e.owner, map[string]any{"enabled": true, "target": "local", "frequency": "daily", "time": "03:00",
		"timeZone": "UTC", "keep": 7, "currentPassword": "Secret-pass-1-owner"})
	if r.StatusCode != 200 {
		t.Fatalf("PUT = %d", r.StatusCode)
	}
	r.Body.Close()
	if a, _ := e.get(t); a.Status.PausedByRestore || a.Status.NextRunAt == nil {
		t.Fatalf("after saving: %+v", a.Status)
	}
}

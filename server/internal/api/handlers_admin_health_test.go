package api_test

import (
	"context"
	"database/sql"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"qinqin/internal/api"
	"qinqin/internal/datapkg"
	"qinqin/internal/dbtest"
	"qinqin/internal/doctor"
)

// offlineDial refuses every connection: the health tests touch no network.
func offlineDial(context.Context, string, string) (net.Conn, error) {
	return nil, errors.New("no network in tests")
}

type healthEnv struct {
	ts           *httptest.Server
	db           *sql.DB
	dir          string
	done         chan string
	owner, alice string
}

func newHealthEnv(t *testing.T) healthEnv {
	t.Helper()
	e := healthEnv{dir: t.TempDir(), db: dbtest.Open(t), done: make(chan string, 8)}
	e.ts = newTestServer(e.db, api.New(e.db, e.dir, nil, api.WithHealthDone(e.done), api.WithHealthDial(offlineDial), api.WithPackRoots([]string{t.TempDir()})))
	t.Cleanup(e.ts.Close)
	e.owner = registerUser(t, e.ts.URL, "owner", "")
	e.alice = registerUser(t, e.ts.URL, "alice", e.owner)
	return e
}

type healthAnswer struct {
	Report    doctor.Report `json:"report"`
	Repairing []string      `json:"repairing"`
}

func (e healthEnv) get(t *testing.T, header map[string]string) healthAnswer {
	t.Helper()
	req, _ := http.NewRequest("GET", e.ts.URL+"/api/admin/health", nil)
	req.Header.Set("Authorization", "Bearer "+e.owner)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Fatalf("GET /api/admin/health = %d", resp.StatusCode)
	}
	var a healthAnswer
	decodeJSON(t, resp, &a)
	return a
}

func healthCode(r doctor.Report, check string) string {
	for _, f := range r.Findings {
		if f.Check == check {
			return f.Code
		}
	}
	return ""
}

func TestHealthRoutesAreForAdminsOnly(t *testing.T) {
	e := newHealthEnv(t)
	routes := []struct {
		method, path string
		body         any
	}{
		{"GET", "/api/admin/health", nil},
		{"POST", "/api/admin/health/repair", map[string]string{"repair": "checkpoint"}},
	}
	for _, rt := range routes {
		if r := doJSON(t, rt.method, e.ts.URL, rt.path, "", rt.body); r.StatusCode != 401 {
			t.Errorf("anonymous %s %s = %d, want 401", rt.method, rt.path, r.StatusCode)
		}
		if r := doJSON(t, rt.method, e.ts.URL, rt.path, e.alice, rt.body); r.StatusCode != 403 {
			t.Errorf("user %s %s = %d, want 403", rt.method, rt.path, r.StatusCode)
		}
	}
	var n int
	e.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'health_repair'`).Scan(&n)
	if n != 0 {
		t.Errorf("a refused repair ran: %d audit rows", n)
	}
}

func TestHealthReportSeesTheRequest(t *testing.T) {
	e := newHealthEnv(t)
	a := e.get(t, nil)
	if a.Report.Mode != doctor.Quick || len(a.Report.Findings) < len(doctor.Checks) || a.Repairing == nil {
		t.Fatalf("answer %+v", a)
	}
	if got := healthCode(a.Report, doctor.CheckProxy); got != "ok" {
		t.Errorf("proxy: %s", got)
	}
	if got := healthCode(a.Report, doctor.CheckSeedPins); got != "skipped" {
		t.Errorf("pins in quick mode: %s", got)
	}
	if got := healthCode(a.Report, doctor.CheckPostQuantum); got != "noPublicUrl" {
		t.Errorf("post-quantum without a public address: %s", got)
	}
	if _, err := e.db.Exec(`INSERT INTO smtp_settings (id, host, port, tls_mode, from_address, public_url, updated_at)
		VALUES (1, 'smtp.example.org', 587, 'starttls', 'qq@example.org', 'https://qq.example.org', 't')`); err != nil {
		t.Fatal(err)
	}
	// The test server's peer is loopback, a trusted proxy: its forwarded
	// headers are the origin.
	a = e.get(t, map[string]string{"X-Forwarded-Proto": "https", "X-Forwarded-Host": "qq.example.org", "X-Forwarded-For": "203.0.113.9"})
	if got := healthCode(a.Report, doctor.CheckPublicURL); got != "ok" {
		t.Errorf("public URL through the proxy: %s", got)
	}
	if got := healthCode(a.Report, doctor.CheckPostQuantum); got != "unreachable" {
		t.Errorf("post-quantum with the https public address (the test dial refuses): %s", got)
	}
	for _, f := range a.Report.Findings {
		if f.Check == doctor.CheckPostQuantum && f.Level != doctor.Warning {
			t.Errorf("a failed handshake with the public address is a warning, not %s", f.Level)
		}
	}
	a = e.get(t, nil)
	if got := healthCode(a.Report, doctor.CheckPublicURL); got != "mismatch" {
		t.Errorf("public URL reached directly: %s", got)
	}
}

func TestHealthRepairs(t *testing.T) {
	e := newHealthEnv(t)
	if r := doJSON(t, "POST", e.ts.URL, "/api/admin/health/repair", e.owner, map[string]string{"repair": "dropEverything"}); r.StatusCode != 400 {
		t.Errorf("unknown repair = %d", r.StatusCode)
	}
	r := doJSON(t, "POST", e.ts.URL, "/api/admin/health/repair", e.owner, map[string]string{"repair": doctor.RepairCheckpoint})
	if r.StatusCode != 200 {
		t.Fatalf("checkpoint = %d", r.StatusCode)
	}
	r = doJSON(t, "POST", e.ts.URL, "/api/admin/health/repair", e.owner, map[string]string{"repair": doctor.RepairReindexSearch})
	if r.StatusCode != 202 {
		t.Fatalf("reindex = %d", r.StatusCode)
	}
	select {
	case got := <-e.done:
		if got != doctor.RepairReindexSearch {
			t.Errorf("finished %s", got)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the reindex did not finish")
	}
	if a := e.get(t, nil); len(a.Repairing) != 0 {
		t.Errorf("still repairing %v", a.Repairing)
	}
	rows, err := e.db.Query(`SELECT json_extract(detail, '$.scope') FROM auth_audit WHERE action = 'health_repair' AND actor_id = ? ORDER BY id`, userID(t, e.db, "owner"))
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var scopes []string
	for rows.Next() {
		var s string
		rows.Scan(&s)
		scopes = append(scopes, s)
	}
	if !slices.Equal(scopes, []string{doctor.RepairCheckpoint, doctor.RepairReindexSearch}) {
		t.Errorf("audited %v", scopes)
	}
}

// The health checks read the configuration serve hands the API
// (WithDoctorSettings, #420), not the environment: without settings the
// secret is missing, with a malformed one it is invalid.
func TestHealthReadsTheHandedSettings(t *testing.T) {
	if got := healthCode(newHealthEnv(t).get(t, nil).Report, doctor.CheckSecret); got != "missing" {
		t.Errorf("no settings: secret %s, want missing", got)
	}
	db := dbtest.Open(t)
	ts := newTestServer(db, api.New(db, t.TempDir(), nil, api.WithHealthDial(offlineDial), api.WithPackRoots([]string{t.TempDir()}),
		api.WithDoctorSettings(doctor.Settings{Secret: "not-32-bytes"})))
	t.Cleanup(ts.Close)
	e := healthEnv{ts: ts, db: db, owner: registerUser(t, ts.URL, "owner", "")}
	if got := healthCode(e.get(t, nil).Report, doctor.CheckSecret); got != "invalid" {
		t.Errorf("a malformed secret: %s, want invalid", got)
	}
}

// dashboardHealth is the dashboard's health counts: nil when no quick run of the last five minutes is kept (then
// healthRecent is false and the counts are zeros).
func dashboardHealth(t *testing.T, base string, owner string) *doctor.Summary {
	t.Helper()
	r := doJSON(t, "GET", base, "/api/admin/dashboard", owner, nil)
	var out struct {
		Health doctor.Summary `json:"health"`
		Recent bool           `json:"healthRecent"`
	}
	if r.StatusCode != 200 {
		t.Fatalf("dashboard = %d", r.StatusCode)
	}
	decodeJSON(t, r, &out)
	if !out.Recent {
		if out.Health != (doctor.Summary{}) {
			t.Errorf("no recent run, but counts %+v", out.Health)
		}
		return nil
	}
	return &out.Health
}

// runHealth runs the Health route (fast: without the slow checks) and answers its report and pending checks.
func runHealth(t *testing.T, base string, owner string, fast bool) (doctor.Report, []string) {
	t.Helper()
	path := "/api/admin/health"
	if fast {
		path += "?fast=1"
	}
	r := doJSON(t, "GET", base, path, owner, nil)
	var out struct {
		Report  doctor.Report `json:"report"`
		Pending []string      `json:"pending"`
	}
	if r.StatusCode != 200 {
		t.Fatalf("health = %d", r.StatusCode)
	}
	decodeJSON(t, r, &out)
	return out.Report, out.Pending
}

// The dashboard never runs the checks: it shows the counts of a quick run of the last five minutes (the Health
// page's), else zeros with healthRecent false, and the page asks the Health route. A fast run keeps no counts.
func TestDashboardReusesRecentHealthCounts(t *testing.T) {
	db := dbtest.Open(t)
	var mu sync.Mutex
	now := time.Now()
	clock := func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	ts := newTestServer(db, api.New(db, t.TempDir(), nil, api.WithClock(clock), api.WithHealthDial(offlineDial), api.WithPackRoots([]string{t.TempDir()})))
	t.Cleanup(ts.Close)
	owner := registerUser(t, ts.URL, "owner", "")
	if got := dashboardHealth(t, ts.URL, owner); got != nil {
		t.Fatalf("before any run: %+v, want none recent", got)
	}
	rep, pending := runHealth(t, ts.URL, owner, false)
	if len(pending) != 0 {
		t.Errorf("a full run left %v pending", pending)
	}
	first := rep.Summary
	if got := dashboardHealth(t, ts.URL, owner); got == nil || *got != first {
		t.Fatalf("after the Health page: %+v, want %+v", got, first)
	}
	// A public address the request does not reach the server by: one more warning for the checks.
	if _, err := db.Exec(`INSERT INTO smtp_settings (id, host, port, tls_mode, from_address, public_url, updated_at)
		VALUES (1, 'smtp.example.org', 587, 'starttls', 'qq@example.org', 'https://qq.example.org', 't')`); err != nil {
		t.Fatal(err)
	}
	if got := dashboardHealth(t, ts.URL, owner); got == nil || *got != first {
		t.Errorf("within five minutes: %+v, want the kept %+v", got, first)
	}
	mu.Lock()
	now = now.Add(5 * time.Minute)
	mu.Unlock()
	if got := dashboardHealth(t, ts.URL, owner); got != nil {
		t.Errorf("after five minutes: %+v, want none recent", got)
	}
	rep, _ = runHealth(t, ts.URL, owner, false)
	if rep.Summary == first {
		t.Fatalf("the checks did not see the change: %+v", rep.Summary)
	}
	later := rep.Summary
	// A fast run leaves the slow checks out, names them, and keeps no counts.
	if _, err := db.Exec(`DELETE FROM smtp_settings`); err != nil {
		t.Fatal(err)
	}
	fast, pending := runHealth(t, ts.URL, owner, true)
	if !slices.Equal(pending, doctor.SlowChecks) {
		t.Errorf("fast pending %v, want %v", pending, doctor.SlowChecks)
	}
	for _, f := range fast.Findings {
		if slices.Contains(doctor.SlowChecks, f.Check) {
			t.Errorf("a fast run reported the slow check %s", f.Check)
		}
	}
	if got := dashboardHealth(t, ts.URL, owner); got == nil || *got != later {
		t.Errorf("after a fast run: %+v, want the kept %+v", got, later)
	}
}

// A pack change (the package builder's kick) ends the reuse: while the builder has work, and after it, the dashboard
// shows no counts.
func TestDashboardHealthCountsFollowPackChanges(t *testing.T) {
	db := dbtest.Open(t)
	b := datapkg.NewBuilder(datapkg.Registry{DB: db, Dir: filepath.Join(t.TempDir(), "packages")}, t.Logf)
	ts := newTestServer(db, api.New(db, t.TempDir(), nil, api.WithPackages(b), api.WithHealthDial(offlineDial), api.WithPackRoots([]string{t.TempDir()})))
	t.Cleanup(ts.Close)
	owner := registerUser(t, ts.URL, "owner", "")
	rep, _ := runHealth(t, ts.URL, owner, false)
	if got := dashboardHealth(t, ts.URL, owner); got == nil || *got != rep.Summary {
		t.Fatalf("no pack changed: %+v, want the kept %+v", got, rep.Summary)
	}
	// The builder is not running here, so the kicked reconcile stays queued: the builder is busy.
	b.KickReconcile()
	if got := dashboardHealth(t, ts.URL, owner); got != nil {
		t.Errorf("after a pack change: %+v, want none recent", got)
	}
}

// healthRun asks the full Health route (fresh adds ?fresh=1) and returns the report and slowCheckedAt.
func healthRun(t *testing.T, base, owner string, fresh bool) (doctor.Report, string) {
	t.Helper()
	path := "/api/admin/health"
	if fresh {
		path += "?fresh=1"
	}
	r := doJSON(t, "GET", base, path, owner, nil)
	if r.StatusCode != 200 {
		t.Fatalf("health = %d", r.StatusCode)
	}
	var out struct {
		Report        doctor.Report `json:"report"`
		Pending       []string      `json:"pending"`
		SlowCheckedAt string        `json:"slowCheckedAt"`
	}
	decodeJSON(t, r, &out)
	if len(out.Pending) != 0 {
		t.Errorf("a full answer left %v pending", out.Pending)
	}
	return out.Report, out.SlowCheckedAt
}

// The slow checks' findings of a full run are shown again for a day (with the time they ran), the other checks run
// at every visit; fresh=1, a repair or a day's age runs them again (#1050).
func TestHealthKeepsTheSlowChecksForADay(t *testing.T) {
	db := dbtest.Open(t)
	var mu sync.Mutex
	now := time.Date(2026, 12, 29, 8, 0, 0, 0, time.UTC)
	clock := func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	advance := func(d time.Duration) { mu.Lock(); now = now.Add(d); mu.Unlock() }
	ts := newTestServer(db, api.New(db, t.TempDir(), nil, api.WithClock(clock), api.WithHealthDial(offlineDial), api.WithPackRoots([]string{t.TempDir()})))
	t.Cleanup(ts.Close)
	owner := registerUser(t, ts.URL, "owner", "")

	first, at := healthRun(t, ts.URL, owner, false)
	if at != "2026-12-29T08:00:00Z" {
		t.Errorf("first run: slowCheckedAt %q, want now", at)
	}
	if healthCode(first, doctor.CheckDBIntegrity) != "ok" || healthCode(first, doctor.CheckDBForeignKeys) != "ok" {
		t.Fatalf("first run: %+v", first.Findings)
	}
	// A dangling row: the foreign key check would find it, but the kept findings are shown for a day.
	// (qinqin keeps foreign keys declarative: SQLite does not enforce them.)
	if _, err := db.Exec(`INSERT INTO grammar_lessons (pack_id, lesson_id, level_id, ord, title, summary, content_json, updated_at)
		VALUES (9999, 'x', 'a', 0, 't', 's', '{}', 't')`); err != nil {
		t.Fatal(err)
	}
	// And a fast check's change (a public address the request does not reach): seen at once.
	if _, err := db.Exec(`INSERT INTO smtp_settings (id, host, port, tls_mode, from_address, public_url, updated_at)
		VALUES (1, 'smtp.example.org', 587, 'starttls', 'qq@example.org', 'https://qq.example.org', 't')`); err != nil {
		t.Fatal(err)
	}
	advance(3 * time.Hour)
	kept, at := healthRun(t, ts.URL, owner, false)
	if at != "2026-12-29T08:00:00Z" {
		t.Errorf("within the day: slowCheckedAt %q, want the first run's", at)
	}
	if healthCode(kept, doctor.CheckDBForeignKeys) != "ok" {
		t.Errorf("within the day: foreign keys %q, want the kept ok", healthCode(kept, doctor.CheckDBForeignKeys))
	}
	if healthCode(kept, doctor.CheckPublicURL) == healthCode(first, doctor.CheckPublicURL) {
		t.Errorf("within the day: the public URL check did not run again (%q)", healthCode(kept, doctor.CheckPublicURL))
	}
	// The findings keep check order and the summary counts them.
	order := map[string]int{}
	for i, c := range doctor.Checks {
		order[c] = i
	}
	for i, f := range kept.Findings {
		if i > 0 && order[kept.Findings[i-1].Check] > order[f.Check] {
			t.Errorf("finding %d (%s) out of check order", i, f.Check)
		}
	}
	total := kept.Summary.OK + kept.Summary.Warning + kept.Summary.Problem
	if total != len(kept.Findings) {
		t.Errorf("summary %+v counts %d findings, report has %d", kept.Summary, total, len(kept.Findings))
	}
	if got := dashboardHealth(t, ts.URL, owner); got == nil || *got != kept.Summary {
		t.Errorf("dashboard after a kept run: %+v, want %+v", got, kept.Summary)
	}

	fresh, at := healthRun(t, ts.URL, owner, true)
	if at != "2026-12-29T11:00:00Z" || healthCode(fresh, doctor.CheckDBForeignKeys) != "violations" {
		t.Errorf("fresh=1: slowCheckedAt %q, foreign keys %q, want now and violations", at, healthCode(fresh, doctor.CheckDBForeignKeys))
	}
	// That run is kept in turn.
	advance(time.Hour)
	if r, at := healthRun(t, ts.URL, owner, false); at != "2026-12-29T11:00:00Z" || healthCode(r, doctor.CheckDBForeignKeys) != "violations" {
		t.Errorf("after fresh: slowCheckedAt %q, foreign keys %q", at, healthCode(r, doctor.CheckDBForeignKeys))
	}
	// A day later the slow checks run again.
	if _, err := db.Exec(`DELETE FROM grammar_lessons WHERE pack_id = 9999`); err != nil {
		t.Fatal(err)
	}
	advance(24 * time.Hour)
	if r, at := healthRun(t, ts.URL, owner, false); at != "2026-12-30T12:00:00Z" || healthCode(r, doctor.CheckDBForeignKeys) != "ok" {
		t.Errorf("a day later: slowCheckedAt %q, foreign keys %q, want now and ok", at, healthCode(r, doctor.CheckDBForeignKeys))
	}
	// A repair drops the kept findings.
	if r := doJSON(t, "POST", ts.URL, "/api/admin/health/repair", owner, map[string]string{"repair": doctor.RepairCheckpoint}); r.StatusCode != 200 {
		t.Fatalf("checkpoint = %d", r.StatusCode)
	}
	advance(time.Minute)
	if _, at := healthRun(t, ts.URL, owner, false); at != "2026-12-30T12:01:00Z" {
		t.Errorf("after a repair: slowCheckedAt %q, want now", at)
	}
}

// The background pass runs the slow checks when none are kept or the kept ones would expire before its next look,
// and the page then shows them without running them (#1050).
func TestHealthRefreshesTheSlowChecksInTheBackground(t *testing.T) {
	db := dbtest.Open(t)
	var mu sync.Mutex
	now := time.Date(2026, 12, 29, 8, 0, 0, 0, time.UTC)
	clock := func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	advance := func(d time.Duration) { mu.Lock(); now = now.Add(d); mu.Unlock() }
	h, refresh := api.NewWithHealthRefreshForTest(db, t.TempDir(), api.WithClock(clock), api.WithHealthDial(offlineDial), api.WithPackRoots([]string{t.TempDir()}))
	ts := newTestServer(db, h)
	t.Cleanup(ts.Close)
	owner := registerUser(t, ts.URL, "owner", "")

	if !refresh(time.Hour) {
		t.Fatal("nothing kept: the pass did not run the slow checks")
	}
	advance(10 * time.Minute)
	if rep, at := healthRun(t, ts.URL, owner, false); at != "2026-12-29T08:00:00Z" || healthCode(rep, doctor.CheckDBIntegrity) != "ok" {
		t.Errorf("after the pass: slowCheckedAt %q, integrity %q, want the pass's run", at, healthCode(rep, doctor.CheckDBIntegrity))
	}
	advance(20 * time.Hour)
	if refresh(time.Hour) {
		t.Error("kept 20 hours: the pass ran again")
	}
	advance(2 * time.Hour)
	if !refresh(time.Hour) {
		t.Error("kept 22 hours: the pass did not run before they expire")
	}
	if _, at := healthRun(t, ts.URL, owner, false); at != "2026-12-30T06:10:00Z" {
		t.Errorf("after the second pass: slowCheckedAt %q", at)
	}
}

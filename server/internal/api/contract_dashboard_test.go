package api_test

import (
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"qinqin/internal/dashboard"
)

// docs/contracts/dashboard/dashboard.json (#338): the field list of every
// part is the privacy rule; a live answer has exactly those keys.
type dashboardFixture struct {
	Route  string              `json:"route"`
	Days   []int               `json:"days"`
	Fields map[string][]string `json:"fields"`
	Answer json.RawMessage     `json:"answer"`
}

func readDashboardFixture(t *testing.T) dashboardFixture {
	t.Helper()
	b, err := os.ReadFile("../../../docs/contracts/dashboard/dashboard.json")
	if err != nil {
		t.Fatal(err)
	}
	var f dashboardFixture
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

// dashboardParts checks the keys of every part of an answer against the
// field lists (null parts are skipped).
func dashboardParts(t *testing.T, what string, raw json.RawMessage, fields map[string][]string) {
	t.Helper()
	check := func(part string, v json.RawMessage) {
		t.Helper()
		if string(v) == "null" || len(v) == 0 {
			return
		}
		if k := overviewKeys(t, v); !slices.Equal(k, fields[part]) {
			t.Errorf("%s %s keys %v, fields %v", what, part, k, fields[part])
		}
	}
	check("answer", raw)
	for _, p := range []string{"users", "storage", "health", "jobs", "sinceStart", "queues"} {
		check(p, overviewField(t, raw, p))
	}
	jobs := overviewField(t, raw, "jobs")
	check("offsite", overviewField(t, jobs, "offsite"))
	check("update", overviewField(t, jobs, "update"))
	if s := overviewField(t, raw, "storage"); string(s) != "null" {
		check("storageCategory", firstOf(t, s, "categories"))
	}
	check("usageDay", firstOf(t, raw, "usage"))
	if a := overviewField(t, raw, "adminActions"); string(a) != "[]" {
		check("adminAction", firstOf(t, raw, "adminActions"))
	}
}

func TestDashboardFixture(t *testing.T) {
	f := readDashboardFixture(t)
	if f.Route != "GET /api/admin/dashboard" || !slices.Equal(f.Days, []int{dashboard.DefaultDays, dashboard.LongDays}) {
		t.Errorf("route %q days %v", f.Route, f.Days)
	}
	dashboardParts(t, "fixture", f.Answer, f.Fields)
}

func TestDashboardRoute(t *testing.T) {
	ts, sqlDB := newLooseServer(t)
	e := &groupEnv{url: ts.URL, t: t}
	root := registerUser(t, ts.URL, "root", "")
	ann := registerUser(t, ts.URL, "ann", root)
	// Anonymous 401, not an administrator 403, a bad window 400.
	if got := e.want("GET", "/api/admin/dashboard", "", nil, 401); !strings.Contains(got, `"unauthorized"`) {
		t.Errorf("anonymous: %s", got)
	}
	e.want("GET", "/api/admin/dashboard", ann, nil, 403)
	e.want("GET", "/api/admin/dashboard?days=7", root, nil, 400)

	now := time.Now().UTC()
	at := now.Add(-time.Hour).Format(time.RFC3339)
	annID := userID(t, sqlDB, "ann")
	for _, q := range []string{
		`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES ('d1', ` + itoa(annID) + `, 1, 'd', '` + at + `', 'review', '{"cardId":"SECRET-338"}', '` + at + `')`,
		`INSERT INTO offsite_backup_runs (kind, trigger, target, status, error, object, started_at, finished_at) VALUES ('backup', 'manual', 's3', 'ok', '', 'SECRET-338', '` + at + `', '` + at + `')`,
		`INSERT INTO update_attempts (requested_at, provider, from_version, target_version, state) VALUES ('` + at + `', 'agent', '0.9.0', '0.10.0', 'completed')`,
	} {
		if _, err := sqlDB.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	// A full health run first, so the answer carries its counts (else health is null) and their keys are checked.
	readAll(t, doJSON(t, "GET", ts.URL, "/api/admin/health", root, nil))
	r := doJSON(t, "GET", ts.URL, "/api/admin/dashboard?days=90", root, nil)
	body := readAll(t, r)
	if r.StatusCode != 200 || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("status %d cache %q: %s", r.StatusCode, r.Header.Get("Cache-Control"), body)
	}
	for _, private := range []string{"SECRET-338", `"ann"`, `"root"`} {
		if strings.Contains(body, private) {
			t.Errorf("the answer carries %s: %s", private, body)
		}
	}
	dashboardParts(t, "live", json.RawMessage(body), readDashboardFixture(t).Fields)
	if strings.Contains(body, `"health":null`) {
		t.Errorf("the dashboard after a health run has no counts: %s", body)
	}
	var out struct {
		Days  int `json:"days"`
		Users struct {
			Total, Admins, Active7 int
		} `json:"users"`
		Usage []struct {
			Reviews int `json:"reviews"`
		} `json:"usage"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	if out.Days != 90 || len(out.Usage) != 90 || out.Users.Total != 2 || out.Users.Admins != 1 || out.Users.Active7 != 1 {
		t.Errorf("answer %+v", out)
	}
}

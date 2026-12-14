package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"qinqin/internal/api"
)

// #380: applying an update switches maintenance on before the provider is
// asked, and the new version ends it once it runs.
func TestUpdateApplySwitchesMaintenanceOnAndOff(t *testing.T) {
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:latest", portainerEnv())
	e.backupNow(t, true)
	st, m := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil))
	a, _ := m["attempt"].(map[string]any)
	if st != 202 || a["maintenance"] != "on" {
		t.Fatalf("apply = %d %v", st, m)
	}
	_, pub := getMap(t, e.ts, "GET", "/api/maintenance", "", nil)
	if pub["active"] != true || pub["message"] != "Updating to version 0.7.0. Changes are paused for a few minutes." {
		t.Fatalf("maintenance during the update = %v", pub)
	}
	// Learners' writes are refused while the update runs.
	if st, m := getMap(t, e.ts, "PUT", "/api/me/interface-language", e.bob, map[string]any{"language": "de"}); st != http.StatusServiceUnavailable || m["error"] != "maintenance" {
		t.Errorf("a learner's write = %d %v", st, m)
	}

	ts2 := httptest.NewServer(api.New(e.db, e.data, nil, api.WithBuild(api.Build{Version: "0.7.0"})))
	t.Cleanup(ts2.Close)
	_, m = getMap(t, ts2, "GET", "/api/admin/update/apply", e.admin, nil)
	list, _ := m["attempts"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["state"] != "completed" || list[0].(map[string]any)["maintenance"] != "ended" {
		t.Fatalf("after the restart = %v", m)
	}
	if _, pub := getMap(t, ts2, "GET", "/api/maintenance", "", nil); pub["active"] != false {
		t.Errorf("maintenance after the update = %v", pub)
	}
}

// A provider that refuses leaves nothing updated: maintenance ends at once.
func TestUpdateApplyRefusedEndsMaintenance(t *testing.T) {
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:latest", portainerEnv())
	e.deployer.status = http.StatusUnauthorized
	e.backupNow(t, true)
	if st, _ := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil)); st != http.StatusBadGateway {
		t.Fatalf("apply = %d", st)
	}
	if _, pub := getMap(t, e.ts, "GET", "/api/maintenance", "", nil); pub["active"] != false {
		t.Errorf("maintenance after a refusal = %v", pub)
	}
}

// Maintenance the administrator switched on before the update stays theirs:
// the update neither changes its message nor ends it.
func TestUpdateApplyKeepsTheAdministratorsMaintenance(t *testing.T) {
	e := newApplyEnv(t, "ghcr.io/elaktrato/qinqin:latest", portainerEnv())
	e.backupNow(t, true)
	if st, m := getMap(t, e.ts, "PUT", "/api/admin/maintenance", e.admin, map[string]any{"active": true, "message": "Moving house"}); st != 200 {
		t.Fatalf("maintenance on = %d %v", st, m)
	}
	st, m := getMap(t, e.ts, "POST", "/api/admin/update/apply", e.admin, applyBody(nil))
	if a, _ := m["attempt"].(map[string]any); st != 202 || a["maintenance"] != "" {
		t.Fatalf("apply = %d %v", st, m)
	}
	ts2 := httptest.NewServer(api.New(e.db, e.data, nil, api.WithBuild(api.Build{Version: "0.7.0"})))
	t.Cleanup(ts2.Close)
	getMap(t, ts2, "GET", "/api/admin/update/apply", e.admin, nil)
	if _, pub := getMap(t, ts2, "GET", "/api/maintenance", "", nil); pub["active"] != true || pub["message"] != "Moving house" {
		t.Errorf("maintenance after the update = %v", pub)
	}
}

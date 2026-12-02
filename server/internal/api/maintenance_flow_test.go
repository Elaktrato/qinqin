package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Maintenance mode over HTTP (#340, docs/contracts/maintenance/): writes
// answer 503 maintenance and store nothing, reads go on, an administrator
// keeps signing in and using the admin pages, and the review a client
// queued is accepted once maintenance ends.

type maintenanceBody struct {
	Active   bool    `json:"active"`
	Message  string  `json:"message"`
	Until    *string `json:"until"`
	Since    *string `json:"since"`
	Forced   bool    `json:"forced"`
	InFlight *int64  `json:"writesInFlight"`
}

func setMaintenance(t *testing.T, tsURL, admin string, body map[string]any) maintenanceBody {
	t.Helper()
	resp := doJSON(t, http.MethodPut, tsURL, "/api/admin/maintenance", admin, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT maintenance %v = %d", body, resp.StatusCode)
	}
	var got maintenanceBody
	decodeJSON(t, resp, &got)
	return got
}

func maintLogin(t *testing.T, tsURL, username string) (int, []byte) {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"username": username, "password": "Secret-pass-1-" + username})
	resp, err := http.Post(tsURL+"/api/auth/login", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var buf bytes.Buffer
	buf.ReadFrom(resp.Body)
	return resp.StatusCode, buf.Bytes()
}

func TestMaintenanceRefusesWritesKeepsReadsAndAdmins(t *testing.T) {
	ts, sqlDB := newServer(t)
	admin := registerUser(t, ts.URL, "owner", "")
	learner := registerUser(t, ts.URL, "learner", admin)
	createWorkspace(t, ts.URL, admin, "zh", "Chinese") // an administrator's workspace sets the language up
	ws := createWorkspace(t, ts.URL, learner, "zh", "Chinese")

	// Off: the public status says so.
	var pub maintenanceBody
	decodeJSON(t, doJSON(t, http.MethodGet, ts.URL, "/api/maintenance", "", nil), &pub)
	if pub.Active || pub.Message != "" || pub.Until != nil {
		t.Fatalf("fresh status = %+v", pub)
	}

	until := time.Now().Add(2 * time.Hour).UTC().Truncate(time.Second).Format(time.RFC3339)
	got := setMaintenance(t, ts.URL, admin, map[string]any{"active": true, "message": "Updating to v0.10.0.", "until": until})
	if !got.Active || got.Message != "Updating to v0.10.0." || got.Until == nil || *got.Until != until || got.Since == nil || got.Forced || got.InFlight == nil {
		t.Fatalf("PUT answer = %+v", got)
	}
	decodeJSON(t, doJSON(t, http.MethodGet, ts.URL, "/api/maintenance", "", nil), &pub)
	if !pub.Active || pub.Message != "Updating to v0.10.0." || pub.Until == nil || pub.Since != nil {
		t.Fatalf("public status = %+v (since is the admin's only)", pub)
	}

	// A review sent during maintenance: 503 maintenance with Retry-After,
	// and nothing stored.
	review := map[string]any{"events": []map[string]any{{"id": eventID(1), "workspaceId": ws, "device": "web",
		"ts": "2026-12-02T09:00:00Z", "type": "lookup", "payload": map[string]string{"query": "马"}}}}
	resp := doJSON(t, http.MethodPost, ts.URL, "/api/events/batch", learner, review)
	var refused struct {
		Error       string          `json:"error"`
		Message     string          `json:"message"`
		Maintenance maintenanceBody `json:"maintenance"`
	}
	decodeJSON(t, resp, &refused)
	if resp.StatusCode != http.StatusServiceUnavailable || refused.Error != "maintenance" || refused.Message == "" ||
		!refused.Maintenance.Active || refused.Maintenance.Message != "Updating to v0.10.0." {
		t.Fatalf("batch during maintenance = %d %+v", resp.StatusCode, refused)
	}
	if ra, err := strconv.Atoi(resp.Header.Get("Retry-After")); err != nil || ra < 7000 || ra > 7200 {
		t.Fatalf("Retry-After = %q; want about two hours", resp.Header.Get("Retry-After"))
	}
	count := func() int {
		var n int
		if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM study_events WHERE workspace_id = ?`, ws).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := count(); n != 0 {
		t.Fatalf("%d events stored during maintenance", n)
	}
	// Other writes, an administrator's included.
	if r := doJSON(t, http.MethodPost, ts.URL, "/api/workspaces", learner, map[string]string{"language": "ja", "name": "Japanese"}); r.StatusCode != 503 {
		t.Errorf("create workspace = %d, want 503", r.StatusCode)
	}
	if r := doJSON(t, http.MethodPatch, ts.URL, "/api/admin/settings/auth", admin, map[string]any{"registration": "invite"}); r.StatusCode != 503 {
		t.Errorf("admin settings = %d, want 503", r.StatusCode)
	}

	// Reads go on.
	for _, path := range []string{"/api/workspaces", "/api/auth/me", "/api/admin/settings/auth"} {
		token := learner
		if strings.HasPrefix(path, "/api/admin") {
			token = admin
		}
		if r := doJSON(t, http.MethodGet, ts.URL, path, token, nil); r.StatusCode != 200 {
			t.Errorf("GET %s = %d, want 200", path, r.StatusCode)
		}
	}
	if r := doJSON(t, http.MethodPost, ts.URL, "/api/segment", learner, map[string]any{"text": "我是学生", "language": "zh"}); r.StatusCode == 503 {
		t.Errorf("segment (a read) = 503")
	}

	// Sign-in: the admin yes, the learner no (no session is created).
	if st, body := maintLogin(t, ts.URL, "owner"); st != 200 {
		t.Fatalf("admin sign-in = %d %s", st, body)
	}
	var sessions int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.username = 'learner'`).Scan(&sessions)
	st, body := maintLogin(t, ts.URL, "learner")
	if st != 503 || !strings.Contains(string(body), `"error":"maintenance"`) {
		t.Fatalf("learner sign-in = %d %s; want 503 maintenance", st, body)
	}
	var after int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM sessions s JOIN users u ON u.id = s.user_id WHERE u.username = 'learner'`).Scan(&after)
	if after != sessions {
		t.Fatalf("a refused sign-in made a session (%d -> %d)", sessions, after)
	}
	// A wrong password is still just wrong (no maintenance hint before the password).
	b, _ := json.Marshal(map[string]string{"username": "learner", "password": "nope-nope-nope"})
	r, err := http.Post(ts.URL+"/api/auth/login", "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 401 {
		t.Fatalf("wrong password = %d; want 401", r.StatusCode)
	}

	// The learner's session still reads, and sign-out is allowed.
	if r := doJSON(t, http.MethodGet, ts.URL, "/api/workspaces", learner, nil); r.StatusCode != 200 {
		t.Fatalf("read with the existing session = %d", r.StatusCode)
	}

	// The end: the queued review is accepted as it was, nothing lost.
	got = setMaintenance(t, ts.URL, admin, map[string]any{"active": false})
	if got.Active || got.Message != "" || got.Until != nil {
		t.Fatalf("after off = %+v", got)
	}
	if r := doJSON(t, http.MethodPost, ts.URL, "/api/events/batch", learner, review); r.StatusCode != 200 {
		t.Fatalf("batch after maintenance = %d", r.StatusCode)
	}
	if n := count(); n != 1 {
		t.Fatalf("%d events after the flush, want 1", n)
	}
	if st, _ := maintLogin(t, ts.URL, "learner"); st != 200 {
		t.Fatalf("learner sign-in after maintenance = %d", st)
	}

	// Audited.
	var actions string
	sqlDB.QueryRow(`SELECT group_concat(action, ',') FROM (SELECT action FROM auth_audit WHERE action LIKE 'maintenance_%' ORDER BY id)`).Scan(&actions)
	if actions != "maintenance_started,maintenance_ended" {
		t.Fatalf("audit = %q", actions)
	}
}

func TestMaintenanceAdminRoutes(t *testing.T) {
	ts, _ := newServer(t)
	admin := registerUser(t, ts.URL, "owner", "")
	learner := registerUser(t, ts.URL, "learner", admin)
	for _, m := range []string{http.MethodGet, http.MethodPut} {
		// accAdmin: anonymous and signed-in non-admins both get 403.
		if r := doJSON(t, m, ts.URL, "/api/admin/maintenance", "", map[string]any{"active": true}); r.StatusCode != 403 {
			t.Errorf("%s anonymous = %d, want 403", m, r.StatusCode)
		}
		if r := doJSON(t, m, ts.URL, "/api/admin/maintenance", learner, map[string]any{"active": true}); r.StatusCode != 403 {
			t.Errorf("%s as a learner = %d, want 403", m, r.StatusCode)
		}
	}
	for _, bad := range []struct {
		body map[string]any
		want int
	}{
		{map[string]any{}, 400},
		{map[string]any{"active": true, "until": "tomorrow"}, 400},
		{map[string]any{"active": true, "unknown": 1}, 400},
		{map[string]any{"active": true, "message": strings.Repeat("a", 501)}, 422},
		{map[string]any{"active": true, "until": "2020-01-01T00:00:00Z"}, 422},
	} {
		if r := doJSON(t, http.MethodPut, ts.URL, "/api/admin/maintenance", admin, bad.body); r.StatusCode != bad.want {
			t.Errorf("PUT %v = %d, want %d", bad.body, r.StatusCode, bad.want)
		}
	}
	var got maintenanceBody
	decodeJSON(t, doJSON(t, http.MethodGet, ts.URL, "/api/admin/maintenance", admin, nil), &got)
	if got.Active {
		t.Fatalf("a refused PUT switched it on: %+v", got)
	}
	// During maintenance the admin pages still answer, and the switch works.
	setMaintenance(t, ts.URL, admin, map[string]any{"active": true})
	if r := doJSON(t, http.MethodGet, ts.URL, "/api/admin/users", admin, nil); r.StatusCode != 200 {
		t.Errorf("admin users during maintenance = %d", r.StatusCode)
	}
	got = setMaintenance(t, ts.URL, admin, map[string]any{"active": true, "message": "Back soon."})
	if got.Message != "Back soon." {
		t.Fatalf("update = %+v", got)
	}
	// Signing out never waits.
	if r := doJSON(t, http.MethodPost, ts.URL, "/api/auth/logout", learner, nil); r.StatusCode == 503 {
		t.Errorf("logout during maintenance = 503")
	}
}

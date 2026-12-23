package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"qinqin/internal/auth"
	"qinqin/internal/problemreports"
)

type problemReportFixture struct {
	Accepted []struct {
		Name   string          `json:"name"`
		Body   json.RawMessage `json:"body"`
		Stored struct {
			Summary     string          `json:"summary"`
			Details     string          `json:"details"`
			Diagnostics json.RawMessage `json:"diagnostics"`
		} `json:"stored"`
	} `json:"accepted"`
	Refused []struct {
		Name   string          `json:"name"`
		Status int             `json:"status"`
		Body   json.RawMessage `json:"body"`
	} `json:"refused"`
}

func problemReportCall(t *testing.T, h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, path, nil)
	} else {
		r = httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	r.RemoteAddr = "192.0.2.20:1"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatalf("decode %s: %v", a, err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatalf("decode %s: %v", b, err)
	}
	ja, _ := json.Marshal(x)
	jb, _ := json.Marshal(y)
	return string(ja) == string(jb)
}

// POST /api/problem-reports (docs/contracts/problem-reports/reports.json): each accepted body is stored as the
// fixture says (texts trimmed, messages scrubbed again, times in UTC), each refused one answers its status and stores
// nothing; the author lists their own reports; refused bodies do not count against the hourly limit.
func TestProblemReportsContract(t *testing.T) {
	_, h, a, _ := newGateServer(t)
	raw, err := os.ReadFile("../../../docs/contracts/problem-reports/reports.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx problemReportFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Accepted) == 0 || len(fx.Refused) == 0 {
		t.Fatal("empty fixture")
	}
	for _, c := range fx.Refused {
		if w := problemReportCall(t, h, http.MethodPost, "/api/problem-reports", a.user, string(c.Body)); w.Code != c.Status {
			t.Errorf("%s: %d %s, want %d", c.Name, w.Code, w.Body, c.Status)
		}
	}
	if w := problemReportCall(t, h, http.MethodPost, "/api/problem-reports", "", string(fx.Accepted[0].Body)); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d, want 401", w.Code)
	}
	for _, c := range fx.Accepted {
		w := problemReportCall(t, h, http.MethodPost, "/api/problem-reports", a.user, string(c.Body))
		if w.Code != http.StatusCreated {
			t.Fatalf("%s: %d %s", c.Name, w.Code, w.Body)
		}
		var got struct {
			Report struct {
				ID     int64  `json:"id"`
				Status string `json:"status"`
			} `json:"report"`
		}
		json.Unmarshal(w.Body.Bytes(), &got)
		if got.Report.Status != "new" {
			t.Errorf("%s: status %q", c.Name, got.Report.Status)
		}
		w = problemReportCall(t, h, http.MethodGet, "/api/admin/problem-reports?status=all&limit=1", a.admin, "")
		var inbox struct {
			Reports []struct {
				Report struct {
					ID          int64           `json:"id"`
					Summary     string          `json:"summary"`
					Details     string          `json:"details"`
					Diagnostics json.RawMessage `json:"diagnostics"`
				} `json:"report"`
				Reporter *struct{ Name string } `json:"reporter"`
			} `json:"reports"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &inbox); err != nil || len(inbox.Reports) != 1 {
			t.Fatalf("%s: inbox %d %s", c.Name, w.Code, w.Body)
		}
		r := inbox.Reports[0]
		if r.Report.ID != got.Report.ID || r.Report.Summary != c.Stored.Summary || r.Report.Details != c.Stored.Details {
			t.Errorf("%s: stored %+v, want %+v", c.Name, r.Report, c.Stored)
		}
		if !jsonEqual(t, r.Report.Diagnostics, c.Stored.Diagnostics) {
			t.Errorf("%s: diagnostics %s, want %s", c.Name, r.Report.Diagnostics, c.Stored.Diagnostics)
		}
		if r.Reporter == nil || r.Reporter.Name != "gate-user" {
			t.Errorf("%s: reporter %+v", c.Name, r.Reporter)
		}
	}
	w := problemReportCall(t, h, http.MethodGet, "/api/problem-reports", a.user, "")
	var mine struct {
		Reports []map[string]any `json:"reports"`
	}
	if json.Unmarshal(w.Body.Bytes(), &mine); len(mine.Reports) != len(fx.Accepted) {
		t.Fatalf("own list: %s", w.Body)
	}
	if _, ok := mine.Reports[0]["details"]; ok {
		t.Error("the own list carries the details")
	}
	// Five an hour: the refused bodies above did not count.
	body := string(fx.Accepted[1].Body)
	for i := len(fx.Accepted); i < 5; i++ {
		if w := problemReportCall(t, h, http.MethodPost, "/api/problem-reports", a.user, body); w.Code != http.StatusCreated {
			t.Fatalf("report %d: %d %s", i+1, w.Code, w.Body)
		}
	}
	w = problemReportCall(t, h, http.MethodPost, "/api/problem-reports", a.user, body)
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" {
		t.Errorf("sixth report: %d %s", w.Code, w.Body)
	}
}

// The inbox's statuses, the export, the reader keys: a key lists the reports without the reporter and with email
// addresses replaced, marks one filed with its issue, and stops working once revoked; a wrong key is 401
// reader_key_invalid and no session or access token opens the reader routes.
func TestProblemReportsInboxAndReaderKeys(t *testing.T) {
	_, h, a, sqlDB := newGateServer(t)
	if _, err := sqlDB.Exec(`UPDATE users SET hash = ? WHERE username = 'gate-admin'`, auth.Hash("gate-admin-password")); err != nil {
		t.Fatal(err)
	}
	body := `{"kind":"bug","summary":"Mail me at someone@example.org","details":"It broke.","diagnostics":null}`
	w := problemReportCall(t, h, http.MethodPost, "/api/problem-reports", a.user, body)
	if w.Code != http.StatusCreated {
		t.Fatalf("submit: %d %s", w.Code, w.Body)
	}
	var created struct{ Report struct{ ID int64 } }
	json.Unmarshal(w.Body.Bytes(), &created)
	id := created.Report.ID
	path := "/api/admin/problem-reports/" + itoa(id)

	if w := problemReportCall(t, h, http.MethodGet, "/api/admin/problem-reports", a.user, ""); w.Code != http.StatusForbidden {
		t.Errorf("a member's inbox: %d", w.Code)
	}
	if w := problemReportCall(t, h, http.MethodGet, "/api/admin/problem-reports?status=bogus", a.admin, ""); w.Code != http.StatusBadRequest {
		t.Errorf("unknown filter: %d", w.Code)
	}
	if w := problemReportCall(t, h, http.MethodPatch, path, a.admin, `{"status":"seen","note":"looking"}`); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"seen"`) {
		t.Fatalf("mark seen: %d %s", w.Code, w.Body)
	}
	if w := problemReportCall(t, h, http.MethodPatch, path, a.admin, `{"issueUrl":"javascript:alert(1)"}`); w.Code != http.StatusUnprocessableEntity {
		t.Errorf("a script address: %d %s", w.Code, w.Body)
	}
	w = problemReportCall(t, h, http.MethodGet, "/api/admin/problem-reports/export?status=open", a.admin, "")
	if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), "text/markdown") ||
		!strings.Contains(w.Body.String(), "<email>") || strings.Contains(w.Body.String(), "someone@example.org") ||
		strings.Contains(w.Body.String(), "gate-user") {
		t.Errorf("export: %d %q\n%s", w.Code, w.Header().Get("Content-Type"), w.Body)
	}

	// A key outlives sessions: making one re-authenticates the administrator.
	if w := problemReportCall(t, h, http.MethodPost, "/api/admin/problem-reports/keys", a.admin, `{"name":"my AI"}`); w.Code != http.StatusUnprocessableEntity ||
		!strings.Contains(w.Body.String(), "password_required") {
		t.Fatalf("a key without the password: %d %s", w.Code, w.Body)
	}
	w = problemReportCall(t, h, http.MethodPost, "/api/admin/problem-reports/keys", a.admin, `{"name":"my AI","currentPassword":"gate-admin-password"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("make a key: %d %s", w.Code, w.Body)
	}
	var made struct {
		Key  string `json:"key"`
		Info struct {
			ID   int64  `json:"id"`
			Hint string `json:"hint"`
		} `json:"info"`
	}
	json.Unmarshal(w.Body.Bytes(), &made)
	if !strings.HasPrefix(made.Key, "qq_prk_") || made.Info.Hint == "" {
		t.Fatalf("key %+v", made)
	}
	if w := problemReportCall(t, h, http.MethodGet, "/api/admin/problem-reports/keys", a.admin, ""); strings.Contains(w.Body.String(), made.Key) {
		t.Error("the key list holds the key")
	}

	for name, tok := range map[string]string{"none": "", "a session": a.admin, "a wrong key": "qq_prk_" + strings.Repeat("0", 64)} {
		if w := problemReportCall(t, h, http.MethodGet, "/api/problem-reports/reader", tok, ""); w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), "reader_key_invalid") {
			t.Errorf("reader with %s: %d %s", name, w.Code, w.Body)
		}
	}
	w = problemReportCall(t, h, http.MethodGet, "/api/problem-reports/reader?status=open", made.Key, "")
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), "someone@example.org") || strings.Contains(w.Body.String(), "gate-user") ||
		strings.Contains(w.Body.String(), "reporter") || !strings.Contains(w.Body.String(), "It broke.") {
		t.Errorf("reader list: %d %s", w.Code, w.Body)
	}
	w = problemReportCall(t, h, http.MethodPatch, "/api/problem-reports/reader/"+itoa(id), made.Key,
		`{"status":"filed","issueUrl":"https://github.com/Elaktrato/qinqin/issues/1"}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"status":"filed"`) {
		t.Fatalf("reader marks filed: %d %s", w.Code, w.Body)
	}
	w = problemReportCall(t, h, http.MethodGet, "/api/problem-reports", a.user, "")
	if !strings.Contains(w.Body.String(), `"issueUrl":"https://github.com/Elaktrato/qinqin/issues/1"`) {
		t.Errorf("the author does not see the issue: %s", w.Body)
	}
	w = problemReportCall(t, h, http.MethodGet, "/api/admin/audit", a.admin, "")
	if !strings.Contains(w.Body.String(), "problem_report_updated") || !strings.Contains(w.Body.String(), "problem_report_key_created") {
		t.Errorf("audit: %s", w.Body)
	}

	if w := problemReportCall(t, h, http.MethodDelete, "/api/admin/problem-reports/keys/"+itoa(made.Info.ID), a.admin, ""); w.Code != http.StatusNoContent {
		t.Fatalf("revoke: %d %s", w.Code, w.Body)
	}
	if w := problemReportCall(t, h, http.MethodGet, "/api/problem-reports/reader", made.Key, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("a revoked key: %d", w.Code)
	}
	if w := problemReportCall(t, h, http.MethodDelete, path, a.admin, ""); w.Code != http.StatusNoContent {
		t.Errorf("delete: %d %s", w.Code, w.Body)
	}
	if w := problemReportCall(t, h, http.MethodDelete, path, a.admin, ""); w.Code != http.StatusNotFound {
		t.Errorf("delete again: %d %s", w.Code, w.Body)
	}
}

// Signing everyone out ends the reader keys too, like the access tokens.
func TestSignOutEveryoneEndsReaderKeys(t *testing.T) {
	_, h, _, sqlDB := newGateServer(t)
	var adminID int64
	if err := sqlDB.QueryRow(`SELECT id FROM users WHERE username = 'gate-admin'`).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	key, _, err := (&problemreports.Store{DB: sqlDB}).CreateKey(context.Background(), adminID, "my AI")
	if err != nil {
		t.Fatal(err)
	}
	if w := problemReportCall(t, h, http.MethodGet, "/api/problem-reports/reader", key, ""); w.Code != http.StatusOK {
		t.Fatalf("before: %d %s", w.Code, w.Body)
	}
	if _, err := auth.RevokeAllExcept(context.Background(), sqlDB, adminID, 0); err != nil {
		t.Fatal(err)
	}
	if w := problemReportCall(t, h, http.MethodGet, "/api/problem-reports/reader", key, ""); w.Code != http.StatusUnauthorized {
		t.Errorf("after signing everyone out: %d %s", w.Code, w.Body)
	}
}

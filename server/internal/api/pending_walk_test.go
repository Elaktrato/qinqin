package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
)

// A waiting sign-up (#321) reaches no route: the route walk of #323 with the
// one thing a person in the queue holds, their username, password and
// address. Every public route is called with them in the body (no route may
// hand out a token or start a session, reset or challenge for them), every
// other route also with the password as a bearer (each answers a gate code),
// and afterwards sign-in still says the account waits.
func TestAWaitingSignUpReachesNoRoute(t *testing.T) {
	sqlDB := dbtest.Open(t)
	p := DefaultAuthPolicy()
	p.Client.Burst = 100000
	p.Named["signup"] = p.Client
	s := newServer(sqlDB, t.TempDir(), nil, WithAuthPolicy(p))
	h := s.handler()
	if _, err := sqlDB.Exec(`INSERT INTO users (username, hash, admin, updated_at, created_at) VALUES ('root', 'x', 1, 't', 't')`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`UPDATE auth_settings SET registration = 'approval', email_policy = 'optional'`); err != nil {
		t.Fatal(err)
	}
	const name, password, email = "waiter", "Waiting-password-1", "waiter@example.org"
	creds := map[string]any{"username": name, "password": password, "email": email}
	// Every route reads only the members it declares (#411), so the walk
	// sends the waiting sign-up's credentials in each shape a route takes.
	shapes := []map[string]any{creds, {"username": name, "password": password}, {"login": name},
		{"newPassword": password, "currentPassword": password}}
	call := func(pattern, bearer string, body any) (int, string) {
		method, path, _ := strings.Cut(pattern, " ")
		path = pathVar.ReplaceAllString(path, "1")
		b, _ := json.Marshal(body)
		r := httptest.NewRequest(method, path, strings.NewReader(string(b)))
		r.Header.Set("Content-Type", "application/json")
		r.RemoteAddr = "192.0.2.44:1234"
		if bearer != "" {
			r.Header.Set("Authorization", "Bearer "+bearer)
		}
		w := httptest.NewRecorder()
		func() {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("%s panicked: %v", pattern, p)
				}
			}()
			h.ServeHTTP(w, r)
		}()
		return w.Code, w.Body.String()
	}
	if st, body := call("POST /api/auth/register", "", creds); st != http.StatusAccepted || strings.TrimSpace(body) != `{"status":"pending"}` {
		t.Fatalf("sign-up = %d %s", st, body)
	}
	counts := func() string {
		var out []string
		for _, table := range []string{"users", "sessions", "access_tokens", "password_resets", "auth_challenges", "passkeys", "workspaces"} {
			var n string
			if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil {
				t.Fatalf("count %s: %v", table, err)
			}
			out = append(out, table+"="+n)
		}
		return strings.Join(out, " ")
	}
	before := counts()
	token := regexp.MustCompile(`"token"\s*:\s*"[^"]+"`)
	routes := s.routes()
	if len(routes) < 100 {
		t.Fatalf("routes() has %d entries", len(routes))
	}
	for _, rt := range routes {
		if rt.access == accPublic {
			for _, shape := range shapes {
				st, body := call(rt.pattern, "", shape)
				if token.MatchString(body) {
					t.Errorf("%s handed a token to a waiting sign-up: %d %s", rt.pattern, st, body)
				}
			}
			continue
		}
		for _, bearer := range []string{"", password} {
			st, body := call(rt.pattern, bearer, creds)
			var e struct {
				Error string `json:"error"`
			}
			_ = json.Unmarshal([]byte(body), &e)
			if !isGateCode(e.Error) {
				t.Errorf("%s [%s] with bearer %v = %d %q: a waiting sign-up got past the gate", rt.pattern, rt.access, bearer != "", st, e.Error)
			}
		}
	}
	if after := counts(); after != before {
		t.Errorf("the walk changed the credential tables:\nbefore %s\nafter  %s", before, after)
	}
	if st, body := call("POST /api/auth/login", "", shapes[1]); st != http.StatusForbidden || !strings.Contains(body, "account_pending") {
		t.Errorf("sign-in after the walk = %d %s", st, body)
	}
}

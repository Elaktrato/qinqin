package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"qinqin/internal/auth"
)

// Retire on first use (#377 follow-up, owner 2026-12-07,
// docs/superpowers/plans/2026-12-07-377-cookie-move-race.md): a move whose
// answer never reaches the app (a reload, a dropped connection) leaves its
// bearer working, and the next move succeeds.

// legacyBearer signs alice in without cookie mode and returns her bearer token.
func (w *cookieWorld) legacyBearer(t *testing.T) string {
	t.Helper()
	rec := w.call("POST", "/api/auth/login", `{"username":"alice","password":"Secret-pass-1-alice"}`, nil)
	var body struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if rec.Code != 200 || len(body.Token) != 64 {
		t.Fatalf("bearer login = %d %s", rec.Code, rec.Body)
	}
	return body.Token
}

func asBearer(tok string) func(r *http.Request) {
	return func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+tok) }
}

// move moves the bearer session to the cookie and returns the answer.
func (w *cookieWorld) move(tok string) *httptest.ResponseRecorder {
	return w.call("POST", "/api/auth/session/cookie", "{}", func(r *http.Request) {
		asBearer(tok)(r)
		r.Header.Set(csrfHeader, "-")
	})
}

// movedCookie reads the cookie and key of a move's answer.
func movedCookie(t *testing.T, rec *httptest.ResponseRecorder) (*http.Cookie, string) {
	t.Helper()
	if rec.Code != 200 {
		t.Fatalf("move = %d %s", rec.Code, rec.Body)
	}
	var body struct {
		Session string `json:"session"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	cs := rec.Result().Cookies()
	if len(cs) != 1 || len(cs[0].Value) != auth.SessionHalf || len(body.Session) != auth.SessionHalf {
		t.Fatalf("move answer: cookies %v body %s", cs, rec.Body)
	}
	return cs[0], body.Session
}

func TestLostMoveAnswerKeepsTheBearer(t *testing.T) {
	w := newCookieWorld(t)
	old := w.legacyBearer(t)
	// The first move commits, but its answer is lost: the app keeps its bearer.
	c1, k1 := movedCookie(t, w.move(old))
	if rec := w.call("GET", "/api/auth/me", "", asBearer(old)); rec.Code != 200 {
		t.Fatalf("the bearer after a lost move answer = %d, want 200", rec.Code)
	}
	// The next start moves again with the same bearer: a fresh token, the undelivered one dies.
	c2, k2 := movedCookie(t, w.move(old))
	if c2.Value == c1.Value || k2 == k1 {
		t.Fatal("the repeated move must issue a fresh cookie and key")
	}
	if rec := w.call("GET", "/api/auth/me", "", withCookie(c1, k1)); rec.Code != 401 {
		t.Errorf("the undelivered first cookie = %d, want 401", rec.Code)
	}
	if rec := w.call("GET", "/api/auth/me", "", asBearer(old)); rec.Code != 200 {
		t.Errorf("the bearer before the new cookie's first use = %d, want 200", rec.Code)
	}
	var n int
	if err := w.s.db.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&n); err != nil || n != 1 {
		t.Errorf("sessions = %d %v, want the one row", n, err)
	}
	// The new cookie's first request retires the old bearer.
	if rec := w.call("GET", "/api/auth/me", "", withCookie(c2, k2)); rec.Code != 200 {
		t.Fatalf("the new cookie = %d", rec.Code)
	}
	if rec := w.call("GET", "/api/auth/me", "", asBearer(old)); rec.Code != 401 {
		t.Errorf("the old bearer after the cookie's first use = %d, want 401", rec.Code)
	}
	if rec := w.move(old); rec.Code != 401 {
		t.Errorf("a move with the retired bearer = %d, want 401", rec.Code)
	}
	if rec := w.call("GET", "/api/auth/me", "", withCookie(c2, k2)); rec.Code != 200 {
		t.Errorf("the cookie after the refused move = %d", rec.Code)
	}
}

func TestPendingOldTokenEndsWithTheSession(t *testing.T) {
	sessionID := func(t *testing.T, w *cookieWorld) string {
		var id int64
		if err := w.s.db.QueryRow(`SELECT MAX(id) FROM sessions`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return itoa(id)
	}
	cases := []struct {
		name string
		end  func(t *testing.T, w *cookieWorld, old string, c *http.Cookie, key string)
	}{
		{"sign-out with the old bearer", func(t *testing.T, w *cookieWorld, old string, _ *http.Cookie, _ string) {
			if rec := w.call("POST", "/api/auth/logout", "{}", asBearer(old)); rec.Code != 204 {
				t.Fatalf("logout = %d %s", rec.Code, rec.Body)
			}
		}},
		{"revoking the session with the old bearer", func(t *testing.T, w *cookieWorld, old string, _ *http.Cookie, _ string) {
			if rec := w.call("DELETE", "/api/account/sessions/"+sessionID(t, w), "", asBearer(old)); rec.Code >= 300 {
				t.Fatalf("revoke = %d %s", rec.Code, rec.Body)
			}
		}},
		{"revoking the session from another one", func(t *testing.T, w *cookieWorld, _ string, _ *http.Cookie, _ string) {
			id := sessionID(t, w)
			c, key := w.loginCookie(t, nil)
			if rec := w.call("DELETE", "/api/account/sessions/"+id, "", withCookie(c, key)); rec.Code >= 300 {
				t.Fatalf("revoke = %d %s", rec.Code, rec.Body)
			}
		}},
		{"signing out everywhere else from another session", func(t *testing.T, w *cookieWorld, _ string, _ *http.Cookie, _ string) {
			c, key := w.loginCookie(t, nil)
			if rec := w.call("POST", "/api/account/sessions/revoke", `{"scope":"others"}`, withCookie(c, key)); rec.Code >= 300 {
				t.Fatalf("revoke others = %d %s", rec.Code, rec.Body)
			}
		}},
		{"a password change with the old bearer", func(t *testing.T, w *cookieWorld, old string, _ *http.Cookie, _ string) {
			body := `{"currentPassword":"Secret-pass-1-alice","newPassword":"Another-pass-2-alice"}`
			if rec := w.call("POST", "/api/account/password", body, asBearer(old)); rec.Code != 200 {
				t.Fatalf("password = %d %s", rec.Code, rec.Body)
			}
		}},
		{"a password change from another session that keeps the others", func(t *testing.T, w *cookieWorld, _ string, _ *http.Cookie, _ string) {
			c, key := w.loginCookie(t, nil)
			body := `{"currentPassword":"Secret-pass-1-alice","newPassword":"Another-pass-2-alice","signOutOthers":false}`
			if rec := w.call("POST", "/api/account/password", body, withCookie(c, key)); rec.Code != 200 {
				t.Fatalf("password = %d %s", rec.Code, rec.Body)
			}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := newCookieWorld(t)
			old := w.legacyBearer(t)
			c, key := movedCookie(t, w.move(old)) // the answer is lost
			if rec := w.call("GET", "/api/auth/me", "", asBearer(old)); rec.Code != 200 {
				t.Fatalf("precondition: the pending bearer = %d", rec.Code)
			}
			tc.end(t, w, old, c, key)
			if rec := w.call("GET", "/api/auth/me", "", asBearer(old)); rec.Code != 401 {
				t.Errorf("the pending old bearer after %s = %d, want 401", tc.name, rec.Code)
			}
			if rec := w.move(old); rec.Code != 401 {
				t.Errorf("a move after %s = %d, want 401", tc.name, rec.Code)
			}
		})
	}
}

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

// malformedRequest is gateRequest with a malformed request: every path
// wildcard "x" (no id parses) and, for writes, a body that is not JSON.
func malformedRequest(t *testing.T, h http.Handler, pattern, token string) (status int, code string) {
	t.Helper()
	method, path, _ := strings.Cut(pattern, " ")
	path = pathVar.ReplaceAllString(path, "x")
	body := ""
	if method != http.MethodGet && method != http.MethodHead {
		body = "{"
	}
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.RemoteAddr = "192.0.2.12:1234"
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	var e struct {
		Error string `json:"error"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &e)
	return w.Code, e.Error
}

// TestMalformedRequestsMeetTheGateFirst pins the order of the checks (#417):
// on every route that needs a session, a caller the route's access refuses
// gets that refusal even when the path and the body are malformed — the
// access check runs before any parse or decode, as the walk's well-formed
// request sees it.
func TestMalformedRequestsMeetTheGateFirst(t *testing.T) {
	s, h, fresh, _, _ := newGateServerFresh(t)
	const pc, enr = "password_change_required", "mfa_enrollment_required"
	for _, rt := range s.routes() {
		if rt.access == accPublic {
			continue
		}
		a := fresh()
		check := func(who, token string, wantStatus int, wantCode string) {
			t.Helper()
			if status, code := malformedRequest(t, h, rt.pattern, token); status != wantStatus || code != wantCode {
				t.Errorf("%s [%s] malformed as %s = %d %q, want %d %q", rt.pattern, rt.access, who, status, code, wantStatus, wantCode)
			}
		}
		switch rt.access {
		case accUser, accGroupAdmin:
			check("anon", a.anon, 401, "unauthorized")
			check("pwc", a.pwc, 403, pc)
			check("enr", a.enr, 403, enr)
			check("pwcAdmin", a.pwcAdmin, 403, pc)
		case accAdmin:
			check("anon", a.anon, 403, "forbidden")
			check("user", a.user, 403, "forbidden")
			check("pwc", a.pwc, 403, pc)
			check("enrAdmin", a.enrAdmin, 403, enr)
		case accAdminSignedIn:
			check("anon", a.anon, 401, "unauthorized")
			check("user", a.user, 403, "forbidden")
			check("pwcAdmin", a.pwcAdmin, 403, pc)
			check("enr", a.enr, 403, enr)
		case accSession:
			check("anon", a.anon, 401, "unauthorized")
			if !slices.Contains(rt.allow, restrictionPasswordChange) {
				check("pwc", a.pwc, 403, pc)
			}
			if !slices.Contains(rt.allow, restrictionMFAEnrollment) {
				check("enr", a.enr, 403, enr)
			}
		}
	}
}

package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"qinqin/internal/auth"
	"qinqin/internal/ratelimit"
)

// TestRouteWalkSessionCookie (#377, docs/contracts/auth/session-cookie.json)
// drives every route of the table, every method, as every kind of session,
// once with its bearer token and once with its session cookie:
//
//   - the cookie with its key in X-Qinqin-Csrf answers exactly as the bearer
//     token does (the same gate decision: status and code);
//   - the cookie without its key, with another session's key, with the cookie
//     or the whole token as the key, or from another site (Sec-Fetch-Site) answers exactly
//     as no credential at all: a forged request never acts as the session's
//     user, on reads and on every state-changing request alike.
func TestRouteWalkSessionCookie(t *testing.T) {
	p := DefaultAuthPolicy()
	p.Client.Burst, p.Account.Burst, p.Pair.Free = 1<<20, 1<<20, 1<<20
	named := map[string]ratelimit.BucketPolicy{}
	for k, b := range p.Named {
		b.Burst = 1 << 20
		named[k] = b
	}
	p.Named = named
	s, h, fresh, _, _ := newGateServerFresh(t, WithAuthPolicy(p))
	routes := s.routes()
	if len(routes) < 80 {
		t.Fatalf("routes() has %d entries", len(routes))
	}
	type answer struct {
		status int
		code   string
	}
	do := func(pattern string, prep func(r *http.Request)) answer {
		method, path, _ := strings.Cut(pattern, " ")
		path = pathVar.ReplaceAllString(path, "1")
		body := "{}"
		if method == http.MethodGet || method == http.MethodHead {
			body = ""
		}
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.RemoteAddr = "192.0.2.10:1234"
		prep(r)
		w := httptest.NewRecorder()
		func() {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("%s panicked: %v", pattern, p)
				}
			}()
			h.ServeHTTP(w, r)
		}()
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &e)
		return answer{w.Code, e.Error}
	}
	bearer := func(tok string) func(r *http.Request) {
		return func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+tok) }
	}
	cookie := func(tok, key string, extra ...string) func(r *http.Request) {
		return func(r *http.Request) {
			r.AddCookie(&http.Cookie{Name: "qinqin_session", Value: tok[:auth.SessionHalf]})
			if key != "" {
				r.Header.Set(csrfHeader, key)
			}
			for i := 0; i+1 < len(extra); i += 2 {
				r.Header.Set(extra[i], extra[i+1])
			}
		}
	}
	unsafe, through := 0, 0
	for _, rt := range routes {
		method, _, _ := strings.Cut(rt.pattern, " ")
		if method != http.MethodGet && method != http.MethodHead {
			unsafe++
		}
		anon := do(rt.pattern, func(*http.Request) {})
		a, b := fresh(), fresh()
		for _, who := range []struct {
			name        string
			viaBearer   string
			viaCookie   string
			someoneElse string
		}{
			{"user", a.user, b.user, b.admin},
			{"admin", a.admin, b.admin, b.user},
			{"pwc", a.pwc, b.pwc, b.user},
			{"enr", a.enr, b.enr, b.user},
		} {
			want := do(rt.pattern, bearer(who.viaBearer))
			_, key := auth.SplitSession(who.viaCookie)
			_, othersKey := auth.SplitSession(who.someoneElse)
			// The forged forms first: they must leave the session alive for the real one.
			for form, prep := range map[string]func(r *http.Request){
				"no key":         cookie(who.viaCookie, ""),
				"another's key":  cookie(who.viaCookie, othersKey),
				"cookie as key":  cookie(who.viaCookie, who.viaCookie[:auth.SessionHalf]),
				"token as key":   cookie(who.viaCookie, who.viaCookie),
				"cross-site":     cookie(who.viaCookie, key, "Sec-Fetch-Site", "cross-site"),
				"same-site":      cookie(who.viaCookie, key, "Sec-Fetch-Site", "same-site"),
				"dash signed-in": cookie(who.viaCookie, "-"),
			} {
				if got := do(rt.pattern, prep); got != anon {
					t.Errorf("%s as %s, cookie with %s = %d %q, want the anonymous answer %d %q",
						rt.pattern, who.name, form, got.status, got.code, anon.status, anon.code)
				}
			}
			// The gate decision must match; past the gate the handler may answer differently the second time
			// (the bearer call already deleted object 1).
			got := do(rt.pattern, cookie(who.viaCookie, key))
			if gateOf(got.status, got.code) != gateOf(want.status, want.code) {
				t.Errorf("%s as %s: cookie with its key = %d %q, bearer = %d %q", rt.pattern, who.name, got.status, got.code, want.status, want.code)
			}
			if gateOf(got.status, got.code) == "through" {
				through++
			}
		}
	}
	if unsafe < 100 || through < 400 {
		t.Fatalf("only %d state-changing routes walked, %d cookie requests let through", unsafe, through)
	}
}

// gateOf is the access decision an answer shows: the gate's code, or "through".
func gateOf(status int, code string) string {
	if status == http.StatusUnauthorized || isGateCode(code) {
		return code
	}
	return "through"
}

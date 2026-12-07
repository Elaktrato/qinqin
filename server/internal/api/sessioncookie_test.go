package api

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
)

// The web app's session cookie (#377, docs/contracts/auth/session-cookie.json).

type cookieWorld struct {
	s  *server
	h  http.Handler
	id int64
}

func newCookieWorld(t *testing.T, opts ...Option) *cookieWorld {
	t.Helper()
	sqlDB := dbtest.Open(t)
	s := newServer(sqlDB, t.TempDir(), nil, opts...)
	u, err := auth.CreateUser(context.Background(), sqlDB, "alice", "Secret-pass-1-alice", false)
	if err != nil {
		t.Fatal(err)
	}
	return &cookieWorld{s: s, h: s.handler(), id: u.ID}
}

// call runs one request; prep adjusts it before it is served.
func (w *cookieWorld) call(method, path, body string, prep func(r *http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.RemoteAddr = "192.0.2.10:1234"
	if prep != nil {
		prep(r)
	}
	rec := httptest.NewRecorder()
	w.h.ServeHTTP(rec, r)
	return rec
}

// loginCookie signs alice in in cookie mode and returns the cookie and the key.
func (w *cookieWorld) loginCookie(t *testing.T, prep func(r *http.Request)) (*http.Cookie, string) {
	t.Helper()
	rec := w.call("POST", "/api/auth/login", `{"username":"alice","password":"Secret-pass-1-alice"}`, func(r *http.Request) {
		r.Header.Set(csrfHeader, "-")
		if prep != nil {
			prep(r)
		}
	})
	if rec.Code != 200 {
		t.Fatalf("login = %d %s", rec.Code, rec.Body)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if _, has := body["token"]; has {
		t.Fatalf("a cookie-mode sign-in must not answer the token: %v", body)
	}
	key, _ := body["session"].(string)
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("cookies = %v", rec.Header().Values("Set-Cookie"))
	}
	if len(cookies[0].Value) != auth.SessionHalf || len(key) != auth.SessionHalf {
		t.Fatalf("cookie %d / key %d characters, want two halves of the token", len(cookies[0].Value), len(key))
	}
	return cookies[0], key
}

func withCookie(c *http.Cookie, key string) func(r *http.Request) {
	return func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: c.Name, Value: c.Value})
		if key != "" {
			r.Header.Set(csrfHeader, key)
		}
	}
}

func TestCookieModeSignInSetsAStrictHttpOnlyCookie(t *testing.T) {
	w := newCookieWorld(t)
	c, key := w.loginCookie(t, nil)
	if c.Name != "qinqin_session" || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.Secure {
		t.Errorf("plain-http cookie = %+v", c)
	}
	if want := int(auth.SessionMaxAge.Seconds()); c.MaxAge < want-60 || c.MaxAge > want {
		t.Errorf("Max-Age = %d, want the session's absolute lifetime %d", c.MaxAge, want)
	}
	// The cookie with its key is the session.
	if rec := w.call("GET", "/api/auth/me", "", withCookie(c, key)); rec.Code != 200 {
		t.Fatalf("me with cookie and key = %d %s", rec.Code, rec.Body)
	}
	// Neither half is a credential on its own (another service on the same host sees the cookie, a page script the
	// key); both together are the session token.
	bearer := func(tok string) func(r *http.Request) {
		return func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+tok) }
	}
	for name, tok := range map[string]string{"cookie": c.Value, "key": key, "key+cookie": key + c.Value} {
		if rec := w.call("GET", "/api/auth/me", "", bearer(tok)); rec.Code != 401 {
			t.Errorf("%s as a bearer = %d, want 401", name, rec.Code)
		}
	}
	if rec := w.call("GET", "/api/auth/me", "", bearer(c.Value+key)); rec.Code != 200 {
		t.Errorf("cookie+key as a bearer = %d", rec.Code)
	}
}

func TestCookieAnswersArePrivate(t *testing.T) {
	w := newCookieWorld(t)
	c, key := w.loginCookie(t, nil)
	rec := w.call("GET", "/api/auth/me", "", withCookie(c, key))
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "private") && !strings.Contains(cc, "no-store") {
		t.Errorf("Cache-Control %q: a shared cache must not keep a cookie-authenticated answer", cc)
	}
	vary := strings.Join(rec.Header().Values("Vary"), ",")
	if !strings.Contains(vary, "Cookie") || !strings.Contains(vary, csrfHeader) {
		t.Errorf("Vary %q", vary)
	}
	// A handler's no-cache becomes private too; public, private or no-store stay as they are.
	for in, want := range map[string]string{"no-cache": "private, no-cache", "no-store": "no-store", "public, max-age=60": "public, max-age=60", "private, max-age=5": "private, max-age=5"} {
		rec := httptest.NewRecorder()
		wr := &cookieWriter{ResponseWriter: rec, s: w.s, r: httptest.NewRequest("GET", "/", nil)}
		rec.Header().Set("Cache-Control", in)
		wr.WriteHeader(200)
		if got := rec.Header().Get("Cache-Control"); got != want {
			t.Errorf("Cache-Control %q became %q, want %q", in, got, want)
		}
	}
	// The writer passes Flush on.
	var cw http.ResponseWriter = &cookieWriter{ResponseWriter: httptest.NewRecorder(), r: httptest.NewRequest("GET", "/", nil)}
	if _, ok := cw.(http.Flusher); !ok {
		t.Error("cookieWriter must pass Flush on (streamed backups)")
	}
}

func TestSameOriginSignInIsAlwaysCookieMode(t *testing.T) {
	w := newCookieWorld(t)
	// A page script cannot drop Sec-Fetch-Site: a same-origin sign-in never gets a token in its body, header or not.
	rec := w.call("POST", "/api/auth/login", `{"username":"alice","password":"Secret-pass-1-alice"}`, func(r *http.Request) {
		r.Header.Set("Sec-Fetch-Site", "same-origin")
	})
	if rec.Code != 200 || strings.Contains(rec.Body.String(), `"token"`) || !strings.Contains(rec.Body.String(), `"session"`) || len(rec.Result().Cookies()) != 1 {
		t.Errorf("same-origin sign-in = %d %s %v", rec.Code, rec.Body, rec.Header().Values("Set-Cookie"))
	}
}

func TestSignInWithoutTheHeaderStillAnswersABearerToken(t *testing.T) {
	w := newCookieWorld(t)
	rec := w.call("POST", "/api/auth/login", `{"username":"alice","password":"Secret-pass-1-alice"}`, nil)
	if rec.Code != 200 {
		t.Fatalf("login = %d", rec.Code)
	}
	if got := rec.Header().Values("Set-Cookie"); len(got) != 0 {
		t.Errorf("a bearer sign-in set cookies: %v", got)
	}
	var body struct {
		Token   string  `json:"token"`
		Session *string `json:"session"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	if len(body.Token) != 64 || body.Session != nil {
		t.Fatalf("body = %s", rec.Body)
	}
	if rec := w.call("GET", "/api/auth/me", "", func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+body.Token) }); rec.Code != 200 {
		t.Errorf("bearer me = %d", rec.Code)
	}
}

func TestCookieIsSecureWhenTheSiteIsHTTPS(t *testing.T) {
	check := func(name string, w *cookieWorld, prep func(r *http.Request)) {
		t.Helper()
		c, key := w.loginCookie(t, prep)
		if c.Name != "__Host-qinqin_session" || !c.Secure || c.Path != "/" || c.Domain != "" {
			t.Errorf("%s: cookie %+v", name, c)
		}
		if rec := w.call("GET", "/api/auth/me", "", withCookie(c, key)); rec.Code != 200 {
			t.Errorf("%s: me = %d", name, rec.Code)
		}
	}
	pub := newCookieWorld(t, WithPublicURL("https://qinqin.example.org"))
	check("public url", pub, func(r *http.Request) { r.Host = "qinqin.example.org" })
	check("https origin", newCookieWorld(t), func(r *http.Request) { r.Header.Set("Origin", "https://qinqin.example.org") })
	check("tls", newCookieWorld(t), func(r *http.Request) { r.TLS = &tls.ConnectionState{} })
	check("trusted proxy", newCookieWorld(t), func(r *http.Request) {
		r.RemoteAddr = "127.0.0.1:5555"
		r.Header.Set("X-Forwarded-Proto", "https")
	})
	// An untrusted peer's forwarded scheme is not believed.
	w := newCookieWorld(t, WithTrustedProxies(nil))
	c, _ := w.loginCookie(t, func(r *http.Request) {
		r.RemoteAddr = "203.0.113.9:5555"
		r.Header.Set("X-Forwarded-Proto", "https")
	})
	if c.Secure {
		t.Errorf("untrusted proxy: %+v", c)
	}
	// An https public URL, the site reached over plain http on a LAN address (the Android shell at home): a Secure
	// cookie would be dropped there, and signing in would never stick.
	for name, prep := range map[string]func(r *http.Request){
		"lan host": func(r *http.Request) { r.Host = "192.168.1.10:8080" },
		"lan origin": func(r *http.Request) {
			r.Host = "192.168.1.10:8080"
			r.Header.Set("Origin", "http://192.168.1.10:8080")
		},
	} {
		c, key := pub.loginCookie(t, prep)
		if c.Secure || c.Name != "qinqin_session" {
			t.Errorf("%s: public https, request over http: %+v", name, c)
		}
		if rec := pub.call("GET", "/api/auth/me", "", func(r *http.Request) { prep(r); withCookie(c, key)(r) }); rec.Code != 200 {
			t.Errorf("%s: me = %d", name, rec.Code)
		}
	}
}

func TestCookieWithoutItsKeyIsAnonymous(t *testing.T) {
	w := newCookieWorld(t)
	c, key := w.loginCookie(t, nil)
	other, otherKey := w.loginCookie(t, nil)
	cases := map[string]func(r *http.Request){
		"no key":             withCookie(c, ""),
		"empty key":          func(r *http.Request) { withCookie(c, "")(r); r.Header.Set(csrfHeader, "") },
		"dash":               func(r *http.Request) { withCookie(c, "")(r); r.Header.Set(csrfHeader, "-") },
		"another key":        withCookie(c, otherKey),
		"the cookie as key":  withCookie(c, c.Value),
		"the token as key":   withCookie(c, c.Value+key),
		"cross-site":         func(r *http.Request) { withCookie(c, key)(r); r.Header.Set("Sec-Fetch-Site", "cross-site") },
		"same-site":          func(r *http.Request) { withCookie(c, key)(r); r.Header.Set("Sec-Fetch-Site", "same-site") },
		"bearer header wins": func(r *http.Request) { withCookie(c, key)(r); r.Header.Set("Authorization", "Bearer x") },
	}
	for name, prep := range cases {
		if rec := w.call("GET", "/api/auth/me", "", prep); rec.Code != 401 {
			t.Errorf("%s: me = %d, want 401", name, rec.Code)
		}
		if rec := w.call("POST", "/api/auth/logout", "{}", prep); rec.Code != 401 {
			t.Errorf("%s: logout = %d, want 401", name, rec.Code)
		}
	}
	for _, site := range []string{"same-origin", "none"} {
		if rec := w.call("GET", "/api/auth/me", "", func(r *http.Request) { withCookie(c, key)(r); r.Header.Set("Sec-Fetch-Site", site) }); rec.Code != 200 {
			t.Errorf("Sec-Fetch-Site %s: %d", site, rec.Code)
		}
	}
	// Two session cookies (an old one next to a new one): the one the key names is used.
	both := func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: "qinqin_session", Value: c.Value})
		r.AddCookie(&http.Cookie{Name: "__Host-qinqin_session", Value: other.Value})
		r.Header.Set(csrfHeader, otherKey)
	}
	if rec := w.call("GET", "/api/auth/me", "", both); rec.Code != 200 {
		t.Errorf("two cookies = %d", rec.Code)
	}
	// A cookie planted by another service on the host (its own session's half) next to the real one: the real one.
	planted := func(r *http.Request) {
		r.AddCookie(&http.Cookie{Name: "qinqin_session", Value: other.Value})
		r.AddCookie(&http.Cookie{Name: "qinqin_session", Value: c.Value})
		r.Header.Set(csrfHeader, key)
	}
	if rec := w.call("GET", "/api/auth/me", "", planted); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"alice"`) {
		t.Errorf("planted cookie first = %d", rec.Code)
	}
	// Many planted cookies (longer paths go first in the header) never crowd out the __Host- one.
	crowd := func(r *http.Request) {
		for i := 0; i < 40; i++ {
			r.AddCookie(&http.Cookie{Name: "qinqin_session", Value: strings.Repeat(string("0123456789abcdef"[i%16]), 32)})
		}
		r.AddCookie(&http.Cookie{Name: "__Host-qinqin_session", Value: c.Value})
		r.Header.Set(csrfHeader, key)
	}
	if rec := w.call("GET", "/api/auth/me", "", crowd); rec.Code != 200 {
		t.Errorf("crowded __Host- cookie = %d", rec.Code)
	}
	// None of the refused requests ended the session.
	if rec := w.call("GET", "/api/auth/me", "", withCookie(c, key)); rec.Code != 200 {
		t.Errorf("after refusals me = %d", rec.Code)
	}
}

// cleared reports whether rec clears both session cookie names.
func cleared(rec *httptest.ResponseRecorder) bool {
	n := 0
	for _, c := range rec.Result().Cookies() {
		if (c.Name == "qinqin_session" || c.Name == "__Host-qinqin_session") && c.MaxAge < 0 && c.Value == "" && c.HttpOnly && c.Path == "/" {
			n++
		}
	}
	return n == 2
}

func TestLogoutAndRevocationClearTheCookie(t *testing.T) {
	w := newCookieWorld(t)
	c, key := w.loginCookie(t, nil)
	rec := w.call("POST", "/api/auth/logout", "{}", withCookie(c, key))
	if rec.Code != 204 || !cleared(rec) {
		t.Fatalf("logout = %d, Set-Cookie %v", rec.Code, rec.Header().Values("Set-Cookie"))
	}
	// A 401 never clears the cookie: a dead pair cannot tell a stale key (another tab signed in anew, setting a new
	// cookie) from a dead cookie, and a cookie without its key is nothing.
	rec = w.call("GET", "/api/auth/me", "", withCookie(c, key))
	if rec.Code != 401 || len(rec.Header().Values("Set-Cookie")) != 0 {
		t.Errorf("dead cookie me = %d, Set-Cookie %v", rec.Code, rec.Header().Values("Set-Cookie"))
	}
	c2, _ := w.loginCookie(t, nil)
	rec = w.call("GET", "/api/auth/me", "", withCookie(c2, ""))
	if rec.Code != 401 || len(rec.Header().Values("Set-Cookie")) != 0 {
		t.Errorf("keyless 401 = %d, Set-Cookie %v", rec.Code, rec.Header().Values("Set-Cookie"))
	}

	// Revoking the current session from the session list clears it in the same answer.
	c3, key3 := w.loginCookie(t, nil)
	var sid int64
	if err := w.s.db.QueryRow(`SELECT MAX(id) FROM sessions`).Scan(&sid); err != nil {
		t.Fatal(err)
	}
	rec = w.call("DELETE", "/api/account/sessions/"+itoa(sid), "", withCookie(c3, key3))
	if rec.Code >= 300 || !cleared(rec) {
		t.Errorf("revoke current = %d, Set-Cookie %v", rec.Code, rec.Header().Values("Set-Cookie"))
	}
	// Revoking another session keeps this one's cookie.
	c4, key4 := w.loginCookie(t, nil)
	rec = w.call("DELETE", "/api/account/sessions/"+itoa(sid-1), "", withCookie(c4, key4)) // c2's session
	if rec.Code >= 300 || len(rec.Header().Values("Set-Cookie")) != 0 {
		t.Errorf("revoke other = %d, Set-Cookie %v", rec.Code, rec.Header().Values("Set-Cookie"))
	}
	// Signing out everywhere else keeps it too.
	rec = w.call("POST", "/api/account/sessions/revoke", `{"scope":"others"}`, withCookie(c4, key4))
	if rec.Code >= 300 || len(rec.Header().Values("Set-Cookie")) != 0 {
		t.Errorf("revoke others = %d, Set-Cookie %v", rec.Code, rec.Header().Values("Set-Cookie"))
	}
	if rec := w.call("GET", "/api/auth/me", "", withCookie(c4, key4)); rec.Code != 200 {
		t.Errorf("after revoking others me = %d", rec.Code)
	}
	// Signing out everywhere, this session included, clears it.
	rec = w.call("POST", "/api/account/sessions/revoke", `{"scope":"all"}`, withCookie(c4, key4))
	if rec.Code >= 300 || !cleared(rec) {
		t.Errorf("revoke all = %d, Set-Cookie %v", rec.Code, rec.Header().Values("Set-Cookie"))
	}
}

func TestSigningInAgainOverADeadCookieKeepsTheNewCookie(t *testing.T) {
	w := newCookieWorld(t)
	c, key := w.loginCookie(t, nil)
	if rec := w.call("POST", "/api/auth/logout", "{}", withCookie(c, key)); rec.Code != 204 {
		t.Fatal(rec.Code)
	}
	// The old (dead) cookie and its key come along with a new cookie-mode sign-in.
	rec := w.call("POST", "/api/auth/login", `{"username":"alice","password":"Secret-pass-1-alice"}`, withCookie(c, key))
	if rec.Code != 200 {
		t.Fatalf("login = %d", rec.Code)
	}
	set := rec.Header().Values("Set-Cookie")
	if len(set) != 1 || strings.Contains(set[0], "Max-Age=0") {
		t.Fatalf("a sign-in's new cookie must be the only Set-Cookie: %v", set)
	}
}

func TestBearerSessionMovesToTheCookie(t *testing.T) {
	w := newCookieWorld(t)
	rec := w.call("POST", "/api/auth/login", `{"username":"alice","password":"Secret-pass-1-alice"}`, nil)
	var body struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	old := body.Token
	bearer := func(tok string) func(r *http.Request) {
		return func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+tok) }
	}
	// Without the header there is nothing to move to.
	if rec := w.call("POST", "/api/auth/session/cookie", "{}", bearer(old)); rec.Code != 400 {
		t.Errorf("no header = %d, want 400", rec.Code)
	}
	if rec := w.call("POST", "/api/auth/session/cookie", "{}", func(r *http.Request) { r.Header.Set(csrfHeader, "-") }); rec.Code != 401 {
		t.Errorf("anonymous = %d, want 401", rec.Code)
	}
	rec = w.call("POST", "/api/auth/session/cookie", "{}", func(r *http.Request) { bearer(old)(r); r.Header.Set(csrfHeader, "-") })
	if rec.Code != 200 {
		t.Fatalf("move = %d %s", rec.Code, rec.Body)
	}
	var moved map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &moved)
	if len(moved) != 1 {
		t.Errorf("body = %v, want only session", moved)
	}
	cs := rec.Result().Cookies()
	if len(cs) != 1 || cs[0].Value+moved["session"].(string) == old || len(cs[0].Value) != auth.SessionHalf || !cs[0].HttpOnly {
		t.Fatalf("cookie %v body %v", cs, moved)
	}
	// The old bearer works until the cookie's first use (retire on first use: a lost answer must not sign out),
	// then never again.
	if rec := w.call("GET", "/api/auth/me", "", bearer(old)); rec.Code != 200 {
		t.Errorf("the old bearer before the cookie's first use = %d, want 200", rec.Code)
	}
	if rec := w.call("GET", "/api/auth/me", "", withCookie(cs[0], moved["session"].(string))); rec.Code != 200 {
		t.Errorf("the cookie = %d", rec.Code)
	}
	if rec := w.call("GET", "/api/auth/me", "", bearer(old)); rec.Code != 401 {
		t.Errorf("the old bearer still works after the cookie's first use: %d", rec.Code)
	}
	// The retired token cannot move again (a copied token): 401.
	if rec := w.call("POST", "/api/auth/session/cookie", "{}", func(r *http.Request) { bearer(old)(r); r.Header.Set(csrfHeader, "-") }); rec.Code != 401 {
		t.Errorf("second move = %d, want 401", rec.Code)
	}
	// A cookie session has nothing to move.
	if rec := w.call("POST", "/api/auth/session/cookie", "{}", withCookie(cs[0], moved["session"].(string))); rec.Code != 400 {
		t.Errorf("cookie move = %d, want 400", rec.Code)
	}
}

func TestMovedSessionKeepsItsLifetimeAndRestriction(t *testing.T) {
	w := newCookieWorld(t)
	// An enrolment session created 300 days ago.
	tok, err := auth.NewSession(context.Background(), w.s.db, w.id, auth.LoginOptions{Level: auth.LevelEnroll})
	if err != nil {
		t.Fatal(err)
	}
	created := time.Now().UTC().Add(-300 * 24 * time.Hour).Format(time.RFC3339)
	if _, err := w.s.db.Exec(`UPDATE sessions SET created_at = ?`, created); err != nil {
		t.Fatal(err)
	}
	rec := w.call("POST", "/api/auth/session/cookie", "{}", func(r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+tok)
		r.Header.Set(csrfHeader, "-")
	})
	if rec.Code != 200 {
		t.Fatalf("move = %d %s", rec.Code, rec.Body)
	}
	c := rec.Result().Cookies()[0]
	if want := 65 * 24 * 3600; c.MaxAge < want-120 || c.MaxAge > want+120 {
		t.Errorf("Max-Age %d, want the 65 days left", c.MaxAge)
	}
	var key struct {
		Session string `json:"session"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &key)
	me := w.call("GET", "/api/auth/me", "", withCookie(c, key.Session))
	if me.Code != 200 || !strings.Contains(me.Body.String(), `"restriction":"mfa_enrollment"`) {
		t.Errorf("me = %d %s", me.Code, me.Body)
	}
}

func TestAccessTokensCannotMoveToACookie(t *testing.T) {
	w := newCookieWorld(t)
	rec := w.call("POST", "/api/auth/session/cookie", "{}", func(r *http.Request) {
		r.Header.Set("Authorization", "Bearer "+auth.TokenPrefix+strings.Repeat("a", 40))
		r.Header.Set(csrfHeader, "-")
	})
	if rec.Code != 403 || !strings.Contains(rec.Body.String(), "token_not_allowed") {
		t.Errorf("access token move = %d %s", rec.Code, rec.Body)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

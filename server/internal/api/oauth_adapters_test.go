package api_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/auth"
)

// ── A fake GitHub, Discord and X for the OAuth adapters (#343) ─────────
//
// One server plays all three: an authorization endpoint the test reads, a
// token endpoint (PKCE checked; GitHub answers form-encoded as it does),
// the user API of each and their token revocation. The identity of a code
// is the user API's answer, set by the test.

type fakeAccount struct {
	id       any // GitHub sends a number, Discord and X a string
	username string
	email    string // "" sends none
	verified bool
}

type oauthCode struct {
	kind, challenge, redirect, scope string
	acct                             fakeAccount
}

type fakeOAuth struct {
	t        *testing.T
	ts       *httptest.Server
	clientID string
	secret   string
	mu       sync.Mutex
	codes    map[string]oauthCode
	tokens   map[string]oauthCode
	revoked  []string
	// emailsStatus makes GitHub's /user/emails answer it (404: no user:email).
	emailsStatus int
	// noXEmail leaves confirmed_email out (no confirmed address at X).
	noXEmail bool
	// lastXFields is the user.fields X was asked for.
	lastXFields string
}

func newFakeOAuth(t *testing.T) *fakeOAuth {
	t.Helper()
	f := &fakeOAuth{t: t, clientID: "qinqin-oauth", secret: "oauth-client-secret", codes: map[string]oauthCode{}, tokens: map[string]oauthCode{}}
	mux := http.NewServeMux()
	for _, kind := range []string{auth.KindGitHub, auth.KindDiscord, auth.KindX} {
		mux.HandleFunc("POST /"+kind+"/token", func(w http.ResponseWriter, r *http.Request) { f.token(w, r, kind) })
	}
	mux.HandleFunc("GET /github/api/user", func(w http.ResponseWriter, r *http.Request) {
		c, ok := f.bearer(r, auth.KindGitHub)
		if !ok || r.Header.Get("User-Agent") == "" {
			w.WriteHeader(401)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"id": c.acct.id, "login": c.acct.username})
	})
	mux.HandleFunc("GET /github/api/user/emails", func(w http.ResponseWriter, r *http.Request) {
		c, ok := f.bearer(r, auth.KindGitHub)
		if !ok || r.URL.Query().Get("per_page") != "100" {
			w.WriteHeader(401)
			return
		}
		if f.emailsStatus != 0 {
			w.WriteHeader(f.emailsStatus)
			return
		}
		list := []map[string]any{{"email": "old@other.example", "primary": false, "verified": true}}
		if c.acct.email != "" {
			list = append(list, map[string]any{"email": c.acct.email, "primary": true, "verified": c.acct.verified})
		}
		json.NewEncoder(w).Encode(list)
	})
	mux.HandleFunc("DELETE /github/api/applications/{client}/token", func(w http.ResponseWriter, r *http.Request) {
		user, pass, _ := r.BasicAuth()
		var body struct {
			AccessToken string `json:"access_token"`
		}
		json.NewDecoder(r.Body).Decode(&body)
		if r.PathValue("client") != f.clientID || user != f.clientID || pass != f.secret {
			w.WriteHeader(404)
			return
		}
		f.revoke(body.AccessToken)
		w.WriteHeader(204)
	})
	mux.HandleFunc("GET /discord/api/users/@me", func(w http.ResponseWriter, r *http.Request) {
		c, ok := f.bearer(r, auth.KindDiscord)
		if !ok {
			w.WriteHeader(401)
			return
		}
		out := map[string]any{"id": c.acct.id, "username": c.acct.username, "verified": c.acct.verified}
		if c.acct.email != "" {
			out["email"] = c.acct.email
		}
		json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("GET /x/api/2/users/me", func(w http.ResponseWriter, r *http.Request) {
		c, ok := f.bearer(r, auth.KindX)
		if !ok {
			w.WriteHeader(401)
			return
		}
		f.mu.Lock()
		f.lastXFields = r.URL.Query().Get("user.fields")
		f.mu.Unlock()
		data := map[string]any{"id": c.acct.id, "username": c.acct.username, "name": "Display"}
		if c.acct.email != "" && !f.noXEmail && strings.Contains(r.URL.Query().Get("user.fields"), "confirmed_email") {
			data["confirmed_email"] = c.acct.email
		}
		json.NewEncoder(w).Encode(map[string]any{"data": data})
	})
	for _, kind := range []string{auth.KindDiscord, auth.KindX} {
		mux.HandleFunc("POST /"+kind+"/revoke", func(w http.ResponseWriter, r *http.Request) {
			r.ParseForm()
			if !f.clientOK(r, kind) {
				w.WriteHeader(401)
				return
			}
			f.revoke(r.PostForm.Get("token"))
		})
	}
	f.ts = httptest.NewServer(mux)
	t.Cleanup(f.ts.Close)
	return f
}

func (f *fakeOAuth) endpoints() map[string]api.OAuthEndpoints {
	m := map[string]api.OAuthEndpoints{}
	for _, kind := range []string{auth.KindGitHub, auth.KindDiscord, auth.KindX} {
		m[kind] = api.OAuthEndpoints{Auth: f.ts.URL + "/" + kind + "/authorize", Token: f.ts.URL + "/" + kind + "/token",
			API: f.ts.URL + "/" + kind + "/api", Revoke: f.ts.URL + "/" + kind + "/revoke"}
	}
	return m
}

// clientOK checks the client the way each provider takes it: GitHub in the
// body, Discord and X by Basic auth; a public client (f.secret "") by
// client_id in the body and no Authorization header.
func (f *fakeOAuth) clientOK(r *http.Request, kind string) bool {
	user, pass, basic := r.BasicAuth()
	switch {
	case f.secret == "":
		return !basic && r.Header.Get("Authorization") == "" && r.PostForm.Get("client_id") == f.clientID && !r.PostForm.Has("client_secret")
	case kind == auth.KindGitHub:
		return !basic && r.PostForm.Get("client_id") == f.clientID && r.PostForm.Get("client_secret") == f.secret
	}
	user, _ = url.QueryUnescape(user)
	pass, _ = url.QueryUnescape(pass)
	return basic && user == f.clientID && pass == f.secret && !r.PostForm.Has("client_secret")
}

func (f *fakeOAuth) token(w http.ResponseWriter, r *http.Request, kind string) {
	r.ParseForm()
	if !f.clientOK(r, kind) {
		w.WriteHeader(401)
		json.NewEncoder(w).Encode(map[string]any{"error": "invalid_client"})
		return
	}
	f.mu.Lock()
	c, ok := f.codes[r.PostForm.Get("code")]
	delete(f.codes, r.PostForm.Get("code"))
	f.mu.Unlock()
	sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
	if !ok || c.kind != kind || base64.RawURLEncoding.EncodeToString(sum[:]) != c.challenge || r.PostForm.Get("redirect_uri") != c.redirect {
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]any{"error": "invalid_grant"})
		return
	}
	tok := "at-" + auth.NewOpaqueToken()
	f.mu.Lock()
	f.tokens[tok] = c
	f.mu.Unlock()
	if kind == auth.KindGitHub {
		w.Header().Set("Content-Type", "application/x-www-form-urlencoded")
		io.WriteString(w, url.Values{"access_token": {tok}, "scope": {"user:email"}, "token_type": {"bearer"}}.Encode())
		return
	}
	out := map[string]any{"access_token": tok, "token_type": "bearer", "expires_in": 7200}
	if strings.Contains(c.scope, "offline.access") {
		rt := "rt-" + auth.NewOpaqueToken()
		f.mu.Lock()
		f.tokens[rt] = c
		f.mu.Unlock()
		out["refresh_token"] = rt
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(out)
}

func (f *fakeOAuth) bearer(r *http.Request, kind string) (oauthCode, bool) {
	tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	f.mu.Lock()
	defer f.mu.Unlock()
	c, found := f.tokens[tok]
	return c, ok && found && c.kind == kind
}

func (f *fakeOAuth) revoke(tok string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, ok := f.tokens[tok]; ok {
		delete(f.tokens, tok)
		f.revoked = append(f.revoked, tok)
	}
}

func (f *fakeOAuth) liveTokens() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.tokens)
}

// authorize checks the authorization request qinqin made and mints a code
// for acct.
func (f *fakeOAuth) authorize(kind, authURL string, acct fakeAccount) (q url.Values, state, code string) {
	f.t.Helper()
	u, err := url.Parse(authURL)
	if err != nil || !strings.HasPrefix(authURL, f.ts.URL+"/"+kind+"/authorize?") {
		f.t.Fatalf("authorization URL %q", authURL)
	}
	q = u.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" || q.Get("state") == "" ||
		q.Get("response_type") != "code" || q.Get("client_id") != f.clientID || q.Get("redirect_uri") != oidcPublic+"/api/auth/oidc/callback" {
		f.t.Fatalf("authorization request lacks PKCE, state or the exact redirect URI: %v", q)
	}
	if q.Has("nonce") || strings.Contains(q.Get("scope"), "openid") {
		f.t.Fatalf("an OAuth adapter asked for OpenID Connect: %v", q)
	}
	code = auth.NewOpaqueToken()
	f.mu.Lock()
	f.codes[code] = oauthCode{kind: kind, challenge: q.Get("code_challenge"), redirect: q.Get("redirect_uri"), scope: q.Get("scope"), acct: acct}
	f.mu.Unlock()
	return q, q.Get("state"), code
}

type oauthEnv struct {
	*oidcEnv
	fake *fakeOAuth
	kind string
}

func newOAuthEnv(t *testing.T, kind string, extra map[string]any) *oauthEnv {
	t.Helper()
	fake := newFakeOAuth(t)
	if _, ok := extra["clientSecret"]; ok {
		fake.secret = "" // a public client: the case sends no secret
		delete(extra, "clientSecret")
	}
	e := &oauthEnv{oidcEnv: newOIDCEnv(t, api.WithOAuthEndpoints(fake.endpoints())), fake: fake, kind: kind}
	body := map[string]any{"slug": kind + "-in", "name": kind, "kind": kind, "issuer": "", "clientId": fake.clientID}
	body["clientSecret"] = nil // a public client (addProvider's default is the OIDC fake's)
	if fake.secret != "" {
		body["clientSecret"] = fake.secret
	}
	for k, v := range extra {
		body[k] = v
	}
	e.addProvider(t, body)
	return e
}

func (e *oauthEnv) slug() string { return e.kind + "-in" }

// run goes from a start answer through the fake provider to the handoff.
func (e *oauthEnv) run(t *testing.T, s started, acct fakeAccount) (q url.Values, dest string, frag url.Values) {
	t.Helper()
	q, state, code := e.fake.authorize(e.kind, s.URL, acct)
	dest, frag = e.callback(t, "state="+url.QueryEscape(state)+"&code="+url.QueryEscape(code))
	return q, dest, frag
}

func (e *oauthEnv) signIn(t *testing.T, acct fakeAccount) (*http.Response, map[string]any) {
	t.Helper()
	s := e.start(t, "/api/auth/oidc/"+e.slug()+"/start", "", nil)
	_, dest, frag := e.run(t, s, acct)
	if dest != oidcPublic+"/login" || frag.Get("oidc") == "" {
		t.Fatalf("callback went to %s %v", dest, frag)
	}
	return e.complete(t, "", frag.Get("oidc"), s.Binding)
}

func (e *oauthEnv) link(t *testing.T, token, user string, acct fakeAccount) url.Values {
	t.Helper()
	s := e.start(t, "/api/account/oidc/"+e.slug()+"/link", token, map[string]any{"password": "Secret-pass-1-" + user})
	q, dest, frag := e.run(t, s, acct)
	if dest != oidcPublic+"/settings?tab=account" {
		t.Fatalf("link went to %s", dest)
	}
	r, out := e.complete(t, token, frag.Get("oidc"), s.Binding)
	if r.StatusCode != 200 || out["status"] != "linked" {
		t.Fatalf("link = %d %v", r.StatusCode, out)
	}
	return q
}

func TestOAuthAdaptersLinkAndSignIn(t *testing.T) {
	cases := []struct {
		kind, scopes string
		acct         fakeAccount
		wantScope    string
	}{
		{auth.KindGitHub, "", fakeAccount{id: 583231, username: "octo", email: "octo@example.org", verified: true}, "user:email"},
		{auth.KindDiscord, "", fakeAccount{id: "80351110224678912", username: "nelly", email: "nelly@example.org", verified: true}, "identify email"},
		{auth.KindX, "users.email", fakeAccount{id: "2244994945", username: "xdev", email: "x@example.org", verified: true}, "users.read tweet.read users.email"},
	}
	for _, c := range cases {
		t.Run(c.kind, func(t *testing.T) {
			e := newOAuthEnv(t, c.kind, map[string]any{"scopes": c.scopes})
			alice := registerUser(t, e.url, "alice", e.owner)
			q := e.link(t, alice, "alice", c.acct)
			if q.Get("scope") != c.wantScope {
				t.Fatalf("scope = %q, want %q", q.Get("scope"), c.wantScope)
			}
			var list struct {
				Links []struct {
					Slug  string  `json:"slug"`
					Email *string `json:"email"`
				} `json:"links"`
			}
			decodeJSON(t, doJSON(t, "GET", e.url, "/api/account/oidc", alice, nil), &list)
			if len(list.Links) != 1 || list.Links[0].Email == nil || *list.Links[0].Email != c.acct.email {
				t.Fatalf("links = %+v", list.Links)
			}
			r, out := e.signIn(t, c.acct)
			if r.StatusCode != 200 || out["status"] != "ok" {
				t.Fatalf("sign-in = %d %v", r.StatusCode, out)
			}
			var me struct {
				Username string `json:"username"`
			}
			decodeJSON(t, doJSON(t, "GET", e.url, "/api/auth/me", out["token"].(string), nil), &me)
			if me.Username != "alice" {
				t.Fatalf("signed in as %q", me.Username)
			}
			// Each access token was revoked right after reading the identity.
			if n := e.fake.liveTokens(); n != 0 || len(e.fake.revoked) != 2 {
				t.Fatalf("live tokens %d, revoked %d", n, len(e.fake.revoked))
			}
			var subject, issuer, kind string
			e.db.QueryRow(`SELECT l.subject, p.issuer, p.kind FROM oidc_links l JOIN oidc_providers p ON p.id = l.provider_id`).Scan(&subject, &issuer, &kind)
			if subject != fmt.Sprint(c.acct.id) || issuer != auth.OAuthKinds[c.kind].Issuer || kind != c.kind {
				t.Fatalf("link subject %q issuer %q kind %q", subject, issuer, kind)
			}
			if n := e.count(t, `SELECT COUNT(*) FROM auth_audit WHERE action IN ('oidc_linked', 'oidc_sign_in')`); n != 2 {
				t.Fatalf("audit rows = %d", n)
			}
		})
	}
}

func TestOAuthAdaptersSignUpWithMissingOrUnverifiedEmail(t *testing.T) {
	cases := []struct {
		name, kind   string
		acct         fakeAccount
		emailsStatus int
		extra        map[string]any
		noXEmail     bool
	}{
		{"github without user:email", auth.KindGitHub, fakeAccount{id: 1, username: "nomail", email: "hidden@example.org", verified: true}, 404, nil, false},
		{"github unverified", auth.KindGitHub, fakeAccount{id: 2, username: "unver", email: "u@example.org"}, 0, nil, false},
		{"discord unverified", auth.KindDiscord, fakeAccount{id: "3", username: "dis", email: "d@example.org"}, 0, nil, false},
		{"discord without email", auth.KindDiscord, fakeAccount{id: "4", username: "dis2"}, 0, nil, false},
		{"x without users.email", auth.KindX, fakeAccount{id: "5", username: "xx", email: "x@example.org", verified: true}, 0, nil, false},
		{"x without a confirmed address", auth.KindX, fakeAccount{id: "6", username: "xy", email: "x@example.org", verified: true}, 0,
			map[string]any{"scopes": "users.email"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			extra := map[string]any{"allowSignup": true}
			for k, v := range c.extra {
				extra[k] = v
			}
			e := newOAuthEnv(t, c.kind, extra)
			e.fake.emailsStatus = c.emailsStatus
			e.fake.noXEmail = c.noXEmail
			e.registration(t, "open")
			r, out := e.signIn(t, c.acct)
			if r.StatusCode != 200 || out["status"] != "ok" {
				t.Fatalf("sign-up = %d %v", r.StatusCode, out)
			}
			var email string
			var verified int
			if err := e.db.QueryRow(`SELECT COALESCE(u.email, ''), u.email_verified_at IS NOT NULL FROM users u JOIN oidc_links l ON l.user_id = u.id`).Scan(&email, &verified); err != nil {
				t.Fatal(err)
			}
			if verified != 0 {
				t.Fatalf("a provider sign-up proved the address %q", email)
			}
			var linkEmail string
			e.db.QueryRow(`SELECT COALESCE(email, '') FROM oidc_links`).Scan(&linkEmail)
			if c.emailsStatus != 0 || c.noXEmail || c.kind == auth.KindX {
				if linkEmail != "" {
					t.Fatalf("the provider sent no address, yet the link shows %q", linkEmail)
				}
			}
			if c.kind == auth.KindX && c.extra == nil && e.fake.lastXFields != "" {
				t.Fatalf("X was asked for user.fields=%q without users.email", e.fake.lastXFields)
			}
		})
	}
}

func TestOAuthAdapterVerifiedEmailOfAnAccountIsNeverMerged(t *testing.T) {
	for _, c := range []struct {
		kind       string
		ids        [2]any
		extra      map[string]any
		unverified bool // the provider can send the address unverified (X sends only confirmed ones)
	}{
		{auth.KindGitHub, [2]any{9, 10}, nil, true},
		{auth.KindDiscord, [2]any{"9", "10"}, nil, true},
		{auth.KindX, [2]any{"9", "10"}, map[string]any{"scopes": "users.email"}, false},
	} {
		t.Run(c.kind, func(t *testing.T) {
			extra := map[string]any{"allowSignup": true}
			for k, v := range c.extra {
				extra[k] = v
			}
			e := newOAuthEnv(t, c.kind, extra)
			e.registration(t, "open")
			registerUser(t, e.url, "alice", e.owner)
			if _, err := e.db.Exec(`UPDATE users SET email = 'alice@example.org', email_norm = 'alice@example.org', email_verified_at = '2026-01-01T00:00:00Z' WHERE username = 'alice'`); err != nil {
				t.Fatal(err)
			}
			r, out := e.signIn(t, fakeAccount{id: c.ids[0], username: "mallory", email: "alice@example.org", verified: true})
			if r.StatusCode != 409 || out["error"] != "provider_account_exists" {
				t.Fatalf("sign-up with a taken verified address = %d %v", r.StatusCode, out)
			}
			if n := e.count(t, `SELECT COUNT(*) FROM oidc_links`); n != 0 {
				t.Fatalf("links = %d", n)
			}
			if !c.unverified {
				return
			}
			// The same address unverified at the provider says nothing about
			// alice: a new account, never a link to hers.
			r, out = e.signIn(t, fakeAccount{id: c.ids[1], username: "mallory", email: "alice@example.org"})
			if r.StatusCode != 200 || out["status"] != "ok" {
				t.Fatalf("sign-up with an unverified address = %d %v", r.StatusCode, out)
			}
			if n := e.count(t, `SELECT COUNT(*) FROM oidc_links l JOIN users u ON u.id = l.user_id WHERE u.username = 'alice'`); n != 0 {
				t.Fatal("an unverified address linked an existing account")
			}
		})
	}
}

func TestOAuthAdapterRefusals(t *testing.T) {
	e := newOAuthEnv(t, auth.KindGitHub, map[string]any{"allowSignup": true})
	e.registration(t, "open")

	// A code minted for another flow's PKCE challenge fails the exchange.
	s := e.start(t, "/api/auth/oidc/"+e.slug()+"/start", "", nil)
	other := e.start(t, "/api/auth/oidc/"+e.slug()+"/start", "", nil)
	_, _, code := e.fake.authorize(e.kind, other.URL, fakeAccount{id: 7, username: "x"})
	q, _ := url.Parse(s.URL)
	if dest, frag := e.callback(t, "state="+url.QueryEscape(q.Query().Get("state"))+"&code="+url.QueryEscape(code)); dest != oidcPublic+"/login" || frag.Get("oidc-error") != "token_invalid" {
		t.Fatalf("wrong verifier went to %s %v", dest, frag)
	}

	// An identity without a numeric id is refused, and its token revoked.
	s = e.start(t, "/api/auth/oidc/"+e.slug()+"/start", "", nil)
	if _, _, frag := e.run(t, s, fakeAccount{id: "not-a-number", username: "x"}); frag.Get("oidc-error") != "token_invalid" {
		t.Fatalf("a bad id = %v", frag)
	}
	if e.fake.liveTokens() != 0 {
		t.Fatal("the token of a refused sign-in was not revoked")
	}

	// A failing /user/emails (not a missing scope) fails the sign-in instead of dropping the address.
	e.fake.emailsStatus = 500
	s = e.start(t, "/api/auth/oidc/"+e.slug()+"/start", "", nil)
	if _, _, frag := e.run(t, s, fakeAccount{id: 8, username: "x", email: "x@example.org", verified: true}); frag.Get("oidc-error") != "token_invalid" {
		t.Fatalf("an emails outage = %v", frag)
	}
	e.fake.emailsStatus = 0

	// The provider's refusal is reported as cancelled.
	s = e.start(t, "/api/auth/oidc/"+e.slug()+"/start", "", nil)
	state := func(u string) string { p, _ := url.Parse(u); return p.Query().Get("state") }(s.URL)
	if _, frag := e.callback(t, "state="+state+"&error=access_denied"); frag.Get("oidc-error") != "cancelled" {
		t.Fatalf("access_denied = %v", frag)
	}
}

func TestOAuthAdapterConfirmationAsksTheProviderAgain(t *testing.T) {
	for _, c := range []struct {
		kind, prompt string
		id           any
	}{{auth.KindGitHub, "select_account", 42}, {auth.KindDiscord, "consent", "42"}, {auth.KindX, "", "42"}} {
		t.Run(c.kind, func(t *testing.T) {
			e := newOAuthEnv(t, c.kind, nil)
			alice := registerUser(t, e.url, "alice", e.owner)
			acct := fakeAccount{id: c.id, username: "alice-at"}
			e.link(t, alice, "alice", acct)
			s := e.start(t, "/api/account/oidc/"+e.slug()+"/confirm", alice, nil)
			q, _, frag := e.run(t, s, acct)
			if q.Get("prompt") != c.prompt || q.Has("max_age") || q.Has("nonce") {
				t.Fatalf("confirmation request = %v", q)
			}
			r, out := e.complete(t, alice, frag.Get("oidc"), s.Binding)
			if r.StatusCode != 200 || out["status"] != "confirmed" {
				t.Fatalf("confirm = %d %v", r.StatusCode, out)
			}
			// Another account at the provider cannot confirm for alice.
			s = e.start(t, "/api/account/oidc/"+e.slug()+"/confirm", alice, nil)
			other := fakeAccount{id: "43", username: "mallory"}
			if c.kind == auth.KindGitHub {
				other.id = 43
			}
			_, _, frag = e.run(t, s, other)
			if r, out := e.complete(t, alice, frag.Get("oidc"), s.Binding); r.StatusCode != 403 || out["error"] != "oidc_wrong_account" {
				t.Fatalf("confirm with another account = %d %v", r.StatusCode, out)
			}
		})
	}
}

func TestOAuthAdapterPublicClients(t *testing.T) {
	for _, kind := range []string{auth.KindDiscord, auth.KindX} {
		t.Run(kind, func(t *testing.T) {
			e := newOAuthEnv(t, kind, map[string]any{"clientSecret": nil})
			alice := registerUser(t, e.url, "alice", e.owner)
			e.link(t, alice, "alice", fakeAccount{id: "5", username: "pub"})
			if r, out := e.signIn(t, fakeAccount{id: "5", username: "pub"}); r.StatusCode != 200 || out["status"] != "ok" {
				t.Fatalf("public client sign-in = %d %v", r.StatusCode, out)
			}
			if n := e.fake.liveTokens(); n != 0 || len(e.fake.revoked) != 2 {
				t.Fatalf("live tokens %d, revoked %d", n, len(e.fake.revoked))
			}
		})
	}
}

func TestOAuthAdapterRevokesARefreshTokenToo(t *testing.T) {
	e := newOAuthEnv(t, auth.KindX, map[string]any{"scopes": "offline.access"})
	alice := registerUser(t, e.url, "alice", e.owner)
	e.link(t, alice, "alice", fakeAccount{id: "77", username: "a"})
	if n := e.fake.liveTokens(); n != 0 || len(e.fake.revoked) != 2 {
		t.Fatalf("live tokens %d, revoked %d", n, len(e.fake.revoked))
	}
}

func TestOAuthAdapterAdminRules(t *testing.T) {
	e := newOAuthEnv(t, auth.KindX, nil)
	post := func(body map[string]any) (*http.Response, map[string]any) {
		body["currentPassword"] = "Secret-pass-1-owner"
		r := doJSON(t, "POST", e.url, "/api/admin/oidc/providers", e.owner, body)
		var out map[string]any
		json.Unmarshal([]byte(readBody(t, r.Body)), &out)
		return r, out
	}
	base := func(extra map[string]any) map[string]any {
		b := map[string]any{"slug": "gh2", "name": "GitHub", "kind": "github", "clientId": "id", "clientSecret": "s", "enabled": true}
		for k, v := range extra {
			b[k] = v
		}
		return b
	}
	for name, extra := range map[string]map[string]any{
		"unknown kind":   {"kind": "apple"},
		"another issuer": {"issuer": "https://evil.example"},
		"a groups claim": {"groupsClaim": "groups"},
		"group rules":    {"groupRules": []map[string]any{{"value": "x", "admin": true}}},
	} {
		if r, out := post(base(extra)); r.StatusCode != 422 || out["error"] != "invalid_provider" {
			t.Fatalf("%s = %d %v", name, r.StatusCode, out)
		}
	}
	// The kind's issuer may be given; the kind's own scopes are dropped from the extra ones.
	if r, out := post(base(map[string]any{"issuer": "https://github.com", "scopes": "user:email read:org"})); r.StatusCode != 201 {
		t.Fatalf("create = %d %v", r.StatusCode, out)
	}
	var scopes string
	e.db.QueryRow(`SELECT scopes FROM oidc_providers WHERE slug = 'gh2'`).Scan(&scopes)
	if scopes != "read:org" {
		t.Fatalf("extra scopes = %q", scopes)
	}
	// GitHub has no public clients.
	noSecret := base(map[string]any{"slug": "gh3"})
	delete(noSecret, "clientSecret")
	if r, out := post(noSecret); r.StatusCode != 422 || out["field"] != "clientSecret" {
		t.Fatalf("github without a secret = %d %v", r.StatusCode, out)
	}
	var ghID int64
	e.db.QueryRow(`SELECT id FROM oidc_providers WHERE slug = 'gh2'`).Scan(&ghID)
	r := doJSON(t, "PUT", e.url, "/api/admin/oidc/providers/"+itoa(ghID), e.owner, map[string]any{"clientSecret": "", "currentPassword": "Secret-pass-1-owner"})
	var out map[string]any
	json.Unmarshal([]byte(readBody(t, r.Body)), &out)
	if r.StatusCode != 422 || out["field"] != "clientSecret" {
		t.Fatalf("removing GitHub's secret = %d %v", r.StatusCode, out)
	}
	var kind string
	e.db.QueryRow(`SELECT json_extract(detail, '$.kind') FROM auth_audit WHERE action = 'oidc_provider_created' ORDER BY id DESC LIMIT 1`).Scan(&kind)
	if kind != "github" {
		t.Fatalf("audit kind = %q", kind)
	}
	// The kind never changes.
	r = doJSON(t, "PUT", e.url, "/api/admin/oidc/providers/"+itoa(e.providerID), e.owner, map[string]any{"kind": "github"})
	out = map[string]any{}
	json.Unmarshal([]byte(readBody(t, r.Body)), &out)
	if r.StatusCode != 422 || out["field"] != "kind" {
		t.Fatalf("kind change = %d %v", r.StatusCode, out)
	}
	r = doJSON(t, "PUT", e.url, "/api/admin/oidc/providers/"+itoa(e.providerID), e.owner, map[string]any{"groupsClaim": "groups", "currentPassword": "Secret-pass-1-owner"})
	if r.StatusCode != 422 {
		t.Fatalf("groups claim on an adapter = %d", r.StatusCode)
	}
}

// A provider trusted for two-step sign-in still needs the account's own
// second step for a confirmation through an adapter: GitHub, Discord and X
// make nobody sign in again (#343).
func TestOAuthAdapterConfirmationNeverStandsForTheSecondStep(t *testing.T) {
	e := newOAuthEnv(t, auth.KindGitHub, map[string]any{"trustMfa": true})
	acct := fakeAccount{id: 99, username: "owner-gh"}
	e.link(t, e.owner, "owner", acct)
	var ownerID int64
	e.db.QueryRow(`SELECT id FROM users WHERE username = 'owner'`).Scan(&ownerID)
	if _, err := e.db.Exec(`INSERT INTO passkeys (user_id, credential_id, public_key, sign_count, name, created_at)
		VALUES (?, x'0102030405060708090a0b0c0d0e0f10', x'02', 0, 'key', 't')`, ownerID); err != nil {
		t.Fatal(err)
	}
	codes, err := auth.NewRecoveryCodes(context.Background(), e.db, ownerID)
	if err != nil {
		t.Fatal(err)
	}
	confirm := func() string {
		t.Helper()
		s := e.start(t, "/api/account/oidc/"+e.slug()+"/confirm", e.owner, nil)
		_, _, frag := e.run(t, s, acct)
		r, conf := e.complete(t, e.owner, frag.Get("oidc"), s.Binding)
		if r.StatusCode != 200 || conf["status"] != "confirmed" {
			t.Fatalf("confirm = %d %v", r.StatusCode, conf)
		}
		return conf["confirmation"].(string)
	}
	registerUser(t, e.url, "carol", e.owner)
	var carol string
	e.db.QueryRow(`SELECT id FROM users WHERE username = 'carol'`).Scan(&carol)
	revoke := "/api/admin/users/" + carol + "/sessions/revoke"
	if r, code := pkStatus(t, doJSON(t, "POST", e.url, revoke, e.owner, map[string]any{"providerConfirmation": confirm()})); r != 403 || code != "code_invalid" {
		t.Fatalf("a trusted adapter without the code = %d %s", r, code)
	}
	if r := doJSON(t, "POST", e.url, revoke, e.owner, map[string]any{"providerConfirmation": confirm(), "code": codes[0]}); r.StatusCode != 200 {
		t.Fatalf("adapter + recovery code = %d %s", r.StatusCode, readBody(t, r.Body))
	}
}

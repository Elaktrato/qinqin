package api_test

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"qinqin/internal/api"
	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/netguard"
)

// ── A small OpenID provider for tests ───────────────────────────────────
//
// It serves discovery, its keys and the token endpoint. The test plays the
// browser: it reads the authorization URL qinqin made and "signs in" by
// minting a code for it (fakeIdP.authorize), with the claims and tweaks the
// case needs. The ID token is an RS256 JWT signed here.

type idpTweak struct {
	iss, aud     string // override iss / aud
	nonce        *string
	expired      bool
	wrongKey     bool
	noIDToken    bool
	azp          string
	extraAud     string
	authTime     *int64
	omitAuthTime bool
}

type idpCode struct {
	challenge, nonce, redirect string
	claims                     map[string]any
	tweak                      idpTweak
}

type fakeIdP struct {
	t        *testing.T
	ts       *httptest.Server
	key      *rsa.PrivateKey
	other    *rsa.PrivateKey
	clientID string
	secret   string
	mu       sync.Mutex
	codes    map[string]idpCode
	// discovery knobs
	issuerOverride string
	tokenEndpoint  string
}

func newFakeIdP(t *testing.T) *fakeIdP {
	t.Helper()
	k1, _ := rsa.GenerateKey(rand.Reader, 2048)
	k2, _ := rsa.GenerateKey(rand.Reader, 2048)
	f := &fakeIdP{t: t, key: k1, other: k2, clientID: "qinqin-app", secret: "idp-client-secret-xyz", codes: map[string]idpCode{}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		iss := f.ts.URL
		if f.issuerOverride != "" {
			iss = f.issuerOverride
		}
		tokenEP := f.ts.URL + "/token"
		if f.tokenEndpoint != "" {
			tokenEP = f.tokenEndpoint
		}
		json.NewEncoder(w).Encode(map[string]any{
			"issuer": iss, "authorization_endpoint": f.ts.URL + "/authorize", "token_endpoint": tokenEP,
			"jwks_uri": f.ts.URL + "/jwks", "id_token_signing_alg_values_supported": []string{"RS256"},
			"code_challenge_methods_supported": []string{"S256"}, "response_types_supported": []string{"code"},
		})
	})
	mux.HandleFunc("GET /jwks", func(w http.ResponseWriter, r *http.Request) {
		pub := f.key.PublicKey
		json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]any{{
			"kty": "RSA", "kid": "k1", "use": "sig", "alg": "RS256",
			"n": base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
		}}})
	})
	mux.HandleFunc("POST /token", f.token)
	f.ts = httptest.NewServer(mux)
	t.Cleanup(f.ts.Close)
	return f
}

func jb64(v any) string {
	b, _ := json.Marshal(v)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (f *fakeIdP) sign(claims map[string]any, key *rsa.PrivateKey) string {
	head := jb64(map[string]any{"alg": "RS256", "kid": "k1", "typ": "JWT"}) + "." + jb64(claims)
	sum := sha256.Sum256([]byte(head))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		f.t.Fatal(err)
	}
	return head + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func (f *fakeIdP) token(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	user, pass, ok := r.BasicAuth()
	if !ok {
		user, pass = r.PostForm.Get("client_id"), r.PostForm.Get("client_secret")
	} else {
		user, _ = url.QueryUnescape(user)
		pass, _ = url.QueryUnescape(pass)
	}
	if user != f.clientID || pass != f.secret {
		w.WriteHeader(401)
		json.NewEncoder(w).Encode(map[string]any{"error": "invalid_client"})
		return
	}
	f.mu.Lock()
	c, ok := f.codes[r.PostForm.Get("code")]
	delete(f.codes, r.PostForm.Get("code"))
	f.mu.Unlock()
	sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
	if !ok || base64.RawURLEncoding.EncodeToString(sum[:]) != c.challenge || r.PostForm.Get("redirect_uri") != c.redirect {
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]any{"error": "invalid_grant"})
		return
	}
	now := time.Now()
	claims := map[string]any{"iss": f.ts.URL, "aud": f.clientID, "exp": now.Add(5 * time.Minute).Unix(), "iat": now.Unix(), "nonce": c.nonce,
		"auth_time": now.Unix()}
	for k, v := range c.claims {
		claims[k] = v
	}
	tw := c.tweak
	if tw.iss != "" {
		claims["iss"] = tw.iss
	}
	if tw.aud != "" {
		claims["aud"] = tw.aud
	}
	if tw.extraAud != "" {
		claims["aud"] = []string{f.clientID, tw.extraAud}
	}
	if tw.azp != "" {
		claims["azp"] = tw.azp
	}
	if tw.nonce != nil {
		claims["nonce"] = *tw.nonce
	}
	if tw.expired {
		claims["exp"] = now.Add(-10 * time.Minute).Unix()
		claims["iat"] = now.Add(-20 * time.Minute).Unix()
	}
	if tw.authTime != nil {
		claims["auth_time"] = *tw.authTime
	}
	if tw.omitAuthTime {
		delete(claims, "auth_time")
	}
	key := f.key
	if tw.wrongKey {
		key = f.other
	}
	body := map[string]any{"access_token": "at-not-stored", "token_type": "Bearer", "expires_in": 300, "refresh_token": "rt-not-stored"}
	if !tw.noIDToken {
		body["id_token"] = f.sign(claims, key)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(body)
}

// authorize plays the provider's sign-in page for an authorization URL and
// returns the state and a code.
func (f *fakeIdP) authorize(authURL string, claims map[string]any, tw idpTweak) (state, code string) {
	f.t.Helper()
	u, err := url.Parse(authURL)
	if err != nil || !strings.HasPrefix(authURL, f.ts.URL+"/authorize?") {
		f.t.Fatalf("authorization URL %q", authURL)
	}
	q := u.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" || q.Get("nonce") == "" || q.Get("state") == "" ||
		q.Get("response_type") != "code" || q.Get("client_id") != f.clientID || !strings.Contains(q.Get("scope"), "openid") {
		f.t.Fatalf("authorization request lacks PKCE, nonce or state: %v", q)
	}
	code = auth.NewOpaqueToken()
	f.mu.Lock()
	f.codes[code] = idpCode{challenge: q.Get("code_challenge"), nonce: q.Get("nonce"), redirect: q.Get("redirect_uri"), claims: claims, tweak: tw}
	f.mu.Unlock()
	return q.Get("state"), code
}

// ── qinqin side ─────────────────────────────────────────────────────────

const oidcPublic = "https://qinqin.example.org"

type oidcEnv struct {
	url, owner string
	db         *sql.DB
	idp        *fakeIdP
	providerID int64
}

func newOIDCEnv(t *testing.T, opts ...api.Option) *oidcEnv {
	t.Helper()
	sqlDB := dbtest.Open(t)
	pol := api.DefaultAuthPolicy()
	pol.Client.Burst = 5000
	all := append([]api.Option{api.WithPublicURL(oidcPublic), api.WithAuthPolicy(pol), api.WithSecrets(testSealer(), nil),
		api.WithOIDCPolicy(netguard.GuardPolicy{AllowPrivate: true})}, opts...)
	ts := newTestServer(sqlDB, api.New(sqlDB, t.TempDir(), nil, all...))
	t.Cleanup(ts.Close)
	e := &oidcEnv{url: ts.URL, db: sqlDB, idp: newFakeIdP(t)}
	e.owner = registerUser(t, ts.URL, "owner", "")
	return e
}

// addProvider configures the fake provider through the admin API.
func (e *oidcEnv) addProvider(t *testing.T, extra map[string]any) {
	t.Helper()
	body := map[string]any{"slug": "kc", "name": "Keycloak", "issuer": e.idp.ts.URL, "clientId": e.idp.clientID,
		"clientSecret": e.idp.secret, "enabled": true, "currentPassword": "Secret-pass-1-owner"}
	for k, v := range extra {
		body[k] = v
	}
	r := doJSON(t, "POST", e.url, "/api/admin/oidc/providers", e.owner, body)
	if r.StatusCode != 201 {
		t.Fatalf("create provider = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	var out struct {
		Providers []struct {
			ID int64 `json:"id"`
		} `json:"providers"`
	}
	decodeJSON(t, r, &out)
	e.providerID = out.Providers[len(out.Providers)-1].ID
}

func (e *oidcEnv) setProvider(t *testing.T, patch map[string]any) {
	t.Helper()
	patch["currentPassword"] = "Secret-pass-1-owner"
	r := doJSON(t, "PUT", e.url, "/api/admin/oidc/providers/"+itoa(e.providerID), e.owner, patch)
	if r.StatusCode != 200 {
		t.Fatalf("update provider = %d %s", r.StatusCode, readBody(t, r.Body))
	}
}

func (e *oidcEnv) registration(t *testing.T, mode string) {
	t.Helper()
	r := doJSON(t, "PATCH", e.url, "/api/admin/settings/auth", e.owner, map[string]any{"registration": mode, "currentPassword": "Secret-pass-1-owner"})
	if r.StatusCode != 200 {
		t.Fatalf("registration %s = %d %s", mode, r.StatusCode, readBody(t, r.Body))
	}
}

type started struct {
	URL     string `json:"url"`
	Binding string `json:"binding"`
}

func (e *oidcEnv) start(t *testing.T, path, token string, body map[string]any) started {
	t.Helper()
	if body == nil {
		body = map[string]any{}
	}
	r := doJSON(t, "POST", e.url, path, token, body)
	if r.StatusCode != 200 {
		t.Fatalf("%s = %d %s", path, r.StatusCode, readBody(t, r.Body))
	}
	var s started
	decodeJSON(t, r, &s)
	if s.URL == "" || s.Binding == "" || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("start answer %+v", s)
	}
	return s
}

var noFollow = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

// callback calls the redirect URI like the browser and returns the
// Location: the destination and its fragment values.
func (e *oidcEnv) callback(t *testing.T, query string) (dest string, frag url.Values) {
	t.Helper()
	r, err := noFollow.Get(e.url + "/api/auth/oidc/callback?" + query)
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusSeeOther || r.Header.Get("Cache-Control") != "no-store" || r.Header.Get("Referrer-Policy") != "no-referrer" {
		t.Fatalf("callback = %d %v", r.StatusCode, r.Header)
	}
	loc := r.Header.Get("Location")
	dest, f, _ := strings.Cut(loc, "#")
	frag, _ = url.ParseQuery(f)
	return dest, frag
}

// run goes from start to the handoff.
func (e *oidcEnv) run(t *testing.T, s started, claims map[string]any, tw idpTweak) (dest string, frag url.Values) {
	t.Helper()
	state, code := e.idp.authorize(s.URL, claims, tw)
	return e.callback(t, "state="+url.QueryEscape(state)+"&code="+url.QueryEscape(code))
}

func (e *oidcEnv) complete(t *testing.T, token, handoff, binding string) (*http.Response, map[string]any) {
	t.Helper()
	r := doJSON(t, "POST", e.url, "/api/auth/oidc/complete", token, map[string]any{"handoff": handoff, "binding": binding})
	var out map[string]any
	json.Unmarshal([]byte(readBody(t, r.Body)), &out)
	return r, out
}

// signIn runs a whole provider sign-in for subject.
func (e *oidcEnv) signIn(t *testing.T, claims map[string]any, body map[string]any) (*http.Response, map[string]any) {
	t.Helper()
	s := e.start(t, "/api/auth/oidc/kc/start", "", body)
	dest, frag := e.run(t, s, claims, idpTweak{})
	if dest != oidcPublic+"/login" || frag.Get("oidc") == "" {
		t.Fatalf("callback went to %s %v", dest, frag)
	}
	return e.complete(t, "", frag.Get("oidc"), s.Binding)
}

// link links the provider subject to the account of token (password proof).
func (e *oidcEnv) link(t *testing.T, token, user string, claims map[string]any) {
	t.Helper()
	s := e.start(t, "/api/account/oidc/kc/link", token, map[string]any{"password": "Secret-pass-1-" + user})
	dest, frag := e.run(t, s, claims, idpTweak{})
	if dest != oidcPublic+"/settings?tab=account" {
		t.Fatalf("link went to %s", dest)
	}
	r, out := e.complete(t, token, frag.Get("oidc"), s.Binding)
	if r.StatusCode != 200 || out["status"] != "linked" {
		t.Fatalf("link = %d %v", r.StatusCode, out)
	}
}

func (e *oidcEnv) count(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := e.db.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func sub(s string) map[string]any { return map[string]any{"sub": s} }

// ── Success paths ───────────────────────────────────────────────────────

func TestOIDCLinkThenSignInWithTheProvider(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, nil)
	alice := registerUser(t, e.url, "alice", e.owner)

	// The sign-in page lists the provider.
	var opts struct {
		Providers []map[string]string `json:"providers"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/auth/options", "", nil), &opts)
	if len(opts.Providers) != 1 || opts.Providers[0]["slug"] != "kc" || opts.Providers[0]["name"] != "Keycloak" {
		t.Fatalf("options providers = %v", opts.Providers)
	}

	e.link(t, alice, "alice", map[string]any{"sub": "alice-at-kc", "email": "alice@corp.example"})
	var list struct {
		Links []struct {
			Slug  string  `json:"slug"`
			Email *string `json:"email"`
		} `json:"links"`
		HasPassword bool `json:"hasPassword"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/account/oidc", alice, nil), &list)
	if len(list.Links) != 1 || list.Links[0].Slug != "kc" || list.Links[0].Email == nil || !list.HasPassword {
		t.Fatalf("links = %+v", list)
	}

	r, out := e.signIn(t, sub("alice-at-kc"), nil)
	if r.StatusCode != 200 || out["status"] != "ok" || out["token"] == "" {
		t.Fatalf("sign-in = %d %v", r.StatusCode, out)
	}
	var me struct {
		Username string `json:"username"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/auth/me", out["token"].(string), nil), &me)
	if me.Username != "alice" {
		t.Fatalf("signed in as %q", me.Username)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM auth_audit WHERE action IN ('oidc_linked', 'oidc_sign_in', 'oidc_provider_created')`); n != 3 {
		t.Fatalf("audit rows = %d", n)
	}
	// Nothing of the provider's tokens is stored anywhere.
	var dump strings.Builder
	rows, _ := e.db.Query(`SELECT subject || ' ' || COALESCE(email, '') FROM oidc_links`)
	for rows.Next() {
		var s string
		rows.Scan(&s)
		dump.WriteString(s)
	}
	rows.Close()
	if strings.Contains(dump.String(), "not-stored") {
		t.Fatal("a provider token was stored")
	}
	var secret []byte
	e.db.QueryRow(`SELECT secret_ct FROM oidc_providers`).Scan(&secret)
	if strings.Contains(string(secret), e.idp.secret) {
		t.Fatal("the client secret is stored in plain text")
	}
}

func TestOIDCSignUpFollowsTheRegistrationModeAndTheProviderSwitch(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, nil)
	claims := map[string]any{"sub": "new-1", "preferred_username": "Neo Person", "email": "neo@corp.example", "email_verified": false}

	// Closed (the default): no account.
	if r, out := e.signIn(t, claims, nil); r.StatusCode != 403 || out["error"] != "oidc_not_linked" {
		t.Fatalf("closed = %d %v", r.StatusCode, out)
	}
	// Open, but the provider does not allow sign-ups.
	e.registration(t, "open")
	if r, out := e.signIn(t, claims, nil); r.StatusCode != 403 || out["error"] != "oidc_not_linked" {
		t.Fatalf("open without the provider switch = %d %v", r.StatusCode, out)
	}
	e.setProvider(t, map[string]any{"allowSignup": true})
	r, out := e.signIn(t, claims, nil)
	if r.StatusCode != 200 || out["status"] != "ok" {
		t.Fatalf("open sign-up = %d %v", r.StatusCode, out)
	}
	tok := out["token"].(string)
	var me struct {
		Username      string  `json:"username"`
		Email         *string `json:"email"`
		EmailVerified bool    `json:"emailVerified"`
		HasPassword   bool    `json:"hasPassword"`
		NeedsCurrent  bool    `json:"needsCurrentPassword"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/auth/me", tok, nil), &me)
	if me.Username != "neoperson" || me.HasPassword || me.NeedsCurrent || me.EmailVerified {
		t.Fatalf("new account = %+v", me)
	}
	// The same subject signs in to the same account next time.
	if r, out := e.signIn(t, claims, nil); r.StatusCode != 200 || e.count(t, `SELECT COUNT(*) FROM users`) != 2 {
		t.Fatalf("second sign-in = %d %v", r.StatusCode, out)
	}
	// A taken username gets a number.
	if r, _ := e.signIn(t, map[string]any{"sub": "new-2", "preferred_username": "neoperson"}, nil); r.StatusCode != 200 ||
		e.count(t, `SELECT COUNT(*) FROM users WHERE username = 'neoperson2'`) != 1 {
		t.Fatal("numbered username")
	}

	// Invite only: no invite, no account; with one, an account and the use spent.
	e.registration(t, "invite")
	if r, out := e.signIn(t, sub("new-3"), nil); r.StatusCode != 403 || out["error"] != "oidc_not_linked" {
		t.Fatalf("invite mode without invite = %d %v", r.StatusCode, out)
	}
	var inv struct {
		Token string `json:"token"`
	}
	decodeJSON(t, doJSON(t, "POST", e.url, "/api/admin/invites", e.owner, map[string]any{"maxUses": 1}), &inv)
	if r, out := e.signIn(t, sub("new-3"), map[string]any{"invite": inv.Token}); r.StatusCode != 200 {
		t.Fatalf("with invite = %d %v", r.StatusCode, out)
	}
	if r := doJSON(t, "POST", e.url, "/api/auth/oidc/kc/start", "", map[string]any{"invite": inv.Token}); r.StatusCode != 403 {
		t.Fatalf("a spent invite at start = %d", r.StatusCode)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM auth_audit WHERE action = 'oidc_user_created'`); n != 3 {
		t.Fatalf("created audit rows = %d", n)
	}
}

func TestOIDCSecondStepUnlessTheProviderIsTrusted(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, nil)
	alice := registerUser(t, e.url, "alice", e.owner)
	e.link(t, alice, "alice", sub("alice-kc"))
	var uid int64
	e.db.QueryRow(`SELECT id FROM users WHERE username = 'alice'`).Scan(&uid)
	m := &auth.MFA{DB: e.db, Current: testSealer()}
	secret, _, err := m.BeginTOTP(context.Background(), uid, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	code, _ := auth.TOTPCode(secret, time.Now())
	if _, err := m.ConfirmTOTP(context.Background(), uid, code, time.Now()); err != nil {
		t.Fatal(err)
	}
	r, out := e.signIn(t, sub("alice-kc"), nil)
	if r.StatusCode != 200 || out["status"] != "mfa_required" || out["token"] != nil {
		t.Fatalf("untrusted provider = %d %v", r.StatusCode, out)
	}
	for _, m := range out["methods"].([]any) {
		if m == "email" {
			t.Fatal("an emailed code must not follow a provider sign-in")
		}
	}
	e.setProvider(t, map[string]any{"trustMfa": true})
	if r, out := e.signIn(t, sub("alice-kc"), nil); r.StatusCode != 200 || out["status"] != "ok" {
		t.Fatalf("trusted provider = %d %v", r.StatusCode, out)
	}
}

func TestOIDCProviderAccountSetsAPasswordAndKeepsOneMethod(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, map[string]any{"allowSignup": true})
	e.registration(t, "open")
	_, out := e.signIn(t, sub("carol-kc"), nil)
	carol := out["token"].(string)
	var list struct {
		Links []struct {
			ID int64 `json:"id"`
		} `json:"links"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/account/oidc", carol, nil), &list)
	linkPath := "/api/account/oidc/links/" + itoa(list.Links[0].ID)
	if r := doJSON(t, "DELETE", e.url, linkPath, carol, map[string]any{}); r.StatusCode != 409 {
		t.Fatalf("unlink the only method = %d", r.StatusCode)
	}
	// Setting a password needs a provider confirmation.
	pw := map[string]any{"newPassword": "Carol-new-pass-1!"}
	if r, _ := pkStatus(t, doJSON(t, "POST", e.url, "/api/account/password", carol, pw)); r != 403 {
		t.Fatalf("set password without confirmation = %d", r)
	}
	s := e.start(t, "/api/account/oidc/kc/confirm", carol, nil)
	if u, _ := url.Parse(s.URL); u.Query().Get("prompt") != "login" || u.Query().Get("max_age") != "0" {
		t.Fatalf("a confirmation must ask for a fresh sign-in: %s", s.URL)
	}
	_, frag := e.run(t, s, sub("carol-kc"), idpTweak{})
	r, conf := e.complete(t, carol, frag.Get("oidc"), s.Binding)
	if r.StatusCode != 200 || conf["status"] != "confirmed" {
		t.Fatalf("confirm = %d %v", r.StatusCode, conf)
	}
	pw["providerConfirmation"] = conf["confirmation"]
	if r := doJSON(t, "POST", e.url, "/api/account/password", carol, pw); r.StatusCode != 200 {
		t.Fatalf("set password = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	// The confirmation was spent.
	if r, code := pkStatus(t, doJSON(t, "POST", e.url, "/api/account/password", carol, pw)); r != 403 || code != "current_password_required" {
		t.Fatalf("a second use = %d %s", r, code)
	}
	if r := doJSON(t, "DELETE", e.url, linkPath, carol, map[string]any{"password": "Carol-new-pass-1!"}); r.StatusCode != 204 {
		t.Fatalf("unlink with a password left = %d %s", r.StatusCode, readBody(t, r.Body))
	}
}

// ── Refusals ────────────────────────────────────────────────────────────

func TestOIDCRefusesBadTokens(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, map[string]any{"allowSignup": true})
	e.registration(t, "open")
	wrong := "someone-elses-nonce"
	cases := []struct {
		name string
		tw   idpTweak
	}{
		{"wrong nonce", idpTweak{nonce: &wrong}},
		{"missing nonce", idpTweak{nonce: new(string)}},
		{"wrong issuer", idpTweak{iss: "https://evil.example.org"}},
		{"wrong audience", idpTweak{aud: "another-client"}},
		{"another audience without azp", idpTweak{extraAud: "another-client"}},
		{"azp of another client", idpTweak{azp: "another-client"}},
		{"bad signature", idpTweak{wrongKey: true}},
		{"expired", idpTweak{expired: true}},
		{"no ID token", idpTweak{noIDToken: true}},
	}
	for _, c := range cases {
		s := e.start(t, "/api/auth/oidc/kc/start", "", nil)
		dest, frag := e.run(t, s, sub("mallory"), c.tw)
		if dest != oidcPublic+"/login" || frag.Get("oidc-error") != "token_invalid" || frag.Get("oidc") != "" {
			t.Errorf("%s: %s %v", c.name, dest, frag)
		}
	}
	if n := e.count(t, `SELECT COUNT(*) FROM users WHERE username = 'mallory'`) + e.count(t, `SELECT COUNT(*) FROM oidc_links`); n != 0 {
		t.Fatalf("a refused token made %d rows", n)
	}

	// A wrong PKCE verifier: the code is bound to another flow's challenge.
	s1 := e.start(t, "/api/auth/oidc/kc/start", "", nil)
	s2 := e.start(t, "/api/auth/oidc/kc/start", "", nil)
	_, code1 := e.idp.authorize(s1.URL, sub("mallory"), idpTweak{})
	state2, _ := e.idp.authorize(s2.URL, sub("mallory"), idpTweak{})
	if _, frag := e.callback(t, "state="+url.QueryEscape(state2)+"&code="+url.QueryEscape(code1)); frag.Get("oidc-error") != "token_invalid" {
		t.Fatalf("a code of another flow: %v", frag)
	}

	// Bad state: unknown, or missing.
	for _, q := range []string{"state=forged&code=x", "code=x", ""} {
		if dest, frag := e.callback(t, q); dest != oidcPublic+"/login" || frag.Get("oidc-error") != "flow_expired" {
			t.Errorf("state %q: %s %v", q, dest, frag)
		}
	}
	// The provider says no.
	s := e.start(t, "/api/auth/oidc/kc/start", "", nil)
	state, _ := e.idp.authorize(s.URL, nil, idpTweak{})
	if _, frag := e.callback(t, "state="+url.QueryEscape(state)+"&error=access_denied"); frag.Get("oidc-error") != "cancelled" {
		t.Fatalf("access denied: %v", frag)
	}
}

func TestOIDCReplaysAreRefused(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, nil)
	alice := registerUser(t, e.url, "alice", e.owner)
	e.link(t, alice, "alice", sub("alice-kc"))

	s := e.start(t, "/api/auth/oidc/kc/start", "", nil)
	state, code := e.idp.authorize(s.URL, sub("alice-kc"), idpTweak{})
	q := "state=" + url.QueryEscape(state) + "&code=" + url.QueryEscape(code)
	_, frag := e.callback(t, q)
	handoff := frag.Get("oidc")
	if handoff == "" {
		t.Fatalf("first callback: %v", frag)
	}
	// The same callback again: the state was spent.
	if _, again := e.callback(t, q); again.Get("oidc-error") != "flow_expired" {
		t.Fatalf("replayed callback: %v", again)
	}
	// Without the binding secret (another browser, a stolen fragment) the
	// handoff is useless, and it is gone afterwards.
	if r, out := e.complete(t, "", handoff, "a-guess"); r.StatusCode != 409 || out["error"] != "oidc_handoff_invalid" {
		t.Fatalf("wrong binding = %d %v", r.StatusCode, out)
	}
	if r, _ := e.complete(t, "", handoff, s.Binding); r.StatusCode != 409 {
		t.Fatalf("a handoff after a wrong binding = %d", r.StatusCode)
	}
	// A good completion works once.
	s = e.start(t, "/api/auth/oidc/kc/start", "", nil)
	_, frag = e.run(t, s, sub("alice-kc"), idpTweak{})
	if r, _ := e.complete(t, "", frag.Get("oidc"), s.Binding); r.StatusCode != 200 {
		t.Fatalf("complete = %d", r.StatusCode)
	}
	if r, _ := e.complete(t, "", frag.Get("oidc"), s.Binding); r.StatusCode != 409 {
		t.Fatalf("replayed handoff = %d", r.StatusCode)
	}
}

func TestOIDCEmailMatchNeverTakesOverAnAccount(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, map[string]any{"allowSignup": true})
	alice := registerUser(t, e.url, "alice", e.owner)
	// alice's address is verified.
	e.db.Exec(`UPDATE users SET email = 'alice@corp.example', email_norm = 'alice@corp.example', email_verified_at = 't' WHERE username = 'alice'`)
	_ = alice
	attacker := map[string]any{"sub": "attacker", "email": "Alice@corp.example", "email_verified": true}

	// Registration closed: told nothing beyond "not linked" (#330 review: the
	// mailbox case is told only where a new account could be made), and never
	// signed in as alice.
	if r, out := e.signIn(t, attacker, nil); r.StatusCode != 403 || out["error"] != "oidc_not_linked" || out["token"] != nil {
		t.Fatalf("closed: verified email match = %d %v", r.StatusCode, out)
	}
	e.registration(t, "open")
	if r, out := e.signIn(t, attacker, nil); r.StatusCode != 409 || out["error"] != "provider_account_exists" || out["token"] != nil {
		t.Fatalf("open: verified email match = %d %v", r.StatusCode, out)
	}
	if n := e.count(t, `SELECT COUNT(*) FROM oidc_links`); n != 0 {
		t.Fatalf("an email match made %d links", n)
	}
	// Unverified at the provider: a new, separate account (never alice's).
	unverified := map[string]any{"sub": "attacker", "email": "alice@corp.example", "email_verified": false, "preferred_username": "alice"}
	r, out := e.signIn(t, unverified, nil)
	if r.StatusCode != 200 {
		t.Fatalf("unverified = %d %v", r.StatusCode, out)
	}
	var me struct {
		ID            int64  `json:"id"`
		Username      string `json:"username"`
		EmailVerified bool   `json:"emailVerified"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/auth/me", out["token"].(string), nil), &me)
	var aliceID int64
	e.db.QueryRow(`SELECT id FROM users WHERE username = 'alice'`).Scan(&aliceID)
	if me.ID == aliceID || me.Username == "alice" || me.EmailVerified {
		t.Fatalf("the provider account took over alice: %+v", me)
	}
	if e.count(t, `SELECT COUNT(*) FROM oidc_links WHERE user_id = ?`, aliceID) != 0 {
		t.Fatal("alice got a link")
	}
}

func TestOIDCLinkAndConfirmAreBoundToTheirSessionAndAccount(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, nil)
	alice := registerUser(t, e.url, "alice", e.owner)
	bob := registerUser(t, e.url, "bob", e.owner)
	alice2 := login(t, e.url, "alice")

	// Linking needs re-authentication.
	if r, code := pkStatus(t, doJSON(t, "POST", e.url, "/api/account/oidc/kc/link", alice, map[string]any{})); r != 403 || code != "current_password_required" {
		t.Fatalf("link without password = %d %s", r, code)
	}
	if r, code := pkStatus(t, doJSON(t, "POST", e.url, "/api/account/oidc/kc/link", alice, map[string]any{"password": "Wrong-pass-1-xyz"})); r != 403 || code != "wrong_password" {
		t.Fatalf("link with a wrong password = %d %s", r, code)
	}
	// A link flow begun in one session cannot be finished by another
	// session or another user, even with the binding.
	s := e.start(t, "/api/account/oidc/kc/link", alice, map[string]any{"password": "Secret-pass-1-alice"})
	_, frag := e.run(t, s, sub("alice-kc"), idpTweak{})
	if r, _ := e.complete(t, bob, frag.Get("oidc"), s.Binding); r.StatusCode != 409 {
		t.Fatalf("bob finishing alice's link = %d", r.StatusCode)
	}
	s = e.start(t, "/api/account/oidc/kc/link", alice, map[string]any{"password": "Secret-pass-1-alice"})
	_, frag = e.run(t, s, sub("alice-kc"), idpTweak{})
	if r, _ := e.complete(t, alice2, frag.Get("oidc"), s.Binding); r.StatusCode != 409 {
		t.Fatalf("another session finishing the link = %d", r.StatusCode)
	}
	s = e.start(t, "/api/account/oidc/kc/link", alice, map[string]any{"password": "Secret-pass-1-alice"})
	_, frag = e.run(t, s, sub("alice-kc"), idpTweak{})
	if r, _ := e.complete(t, "", frag.Get("oidc"), s.Binding); r.StatusCode != 401 {
		t.Fatalf("anonymous finishing the link = %d", r.StatusCode)
	}
	e.link(t, alice, "alice", sub("alice-kc"))
	// The same provider account cannot go to bob as well.
	s = e.start(t, "/api/account/oidc/kc/link", bob, map[string]any{"password": "Secret-pass-1-bob"})
	_, frag = e.run(t, s, sub("alice-kc"), idpTweak{})
	if r, out := e.complete(t, bob, frag.Get("oidc"), s.Binding); r.StatusCode != 409 || out["error"] != "oidc_subject_taken" {
		t.Fatalf("a taken subject = %d %v", r.StatusCode, out)
	}
	// Confirming with another provider account than the linked one fails.
	s = e.start(t, "/api/account/oidc/kc/confirm", alice, nil)
	_, frag = e.run(t, s, sub("someone-else"), idpTweak{})
	if r, out := e.complete(t, alice, frag.Get("oidc"), s.Binding); r.StatusCode != 403 || out["error"] != "oidc_wrong_account" {
		t.Fatalf("wrong account confirmation = %d %v", r.StatusCode, out)
	}
	// A confirmation without a fresh auth_time, or with an old one, fails.
	old := time.Now().Add(-time.Hour).Unix()
	for _, tw := range []idpTweak{{omitAuthTime: true}, {authTime: &old}} {
		s = e.start(t, "/api/account/oidc/kc/confirm", alice, nil)
		if _, frag := e.run(t, s, sub("alice-kc"), tw); frag.Get("oidc-error") != "token_invalid" {
			t.Fatalf("stale confirmation %+v: %v", tw, frag)
		}
	}
	// bob cannot confirm with a provider he has not linked.
	if r, code := pkStatus(t, doJSON(t, "POST", e.url, "/api/account/oidc/kc/confirm", bob, map[string]any{})); r != 403 || code != "oidc_not_linked" {
		t.Fatalf("confirm unlinked = %d %s", r, code)
	}
	// A confirmation is this session's only.
	s = e.start(t, "/api/account/oidc/kc/confirm", alice, nil)
	_, frag = e.run(t, s, sub("alice-kc"), idpTweak{})
	_, conf := e.complete(t, alice, frag.Get("oidc"), s.Binding)
	var list struct {
		Links []struct {
			ID int64 `json:"id"`
		} `json:"links"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/account/oidc", alice, nil), &list)
	path := "/api/account/oidc/links/" + itoa(list.Links[0].ID)
	if r, code := pkStatus(t, doJSON(t, "DELETE", e.url, path, alice2, map[string]any{"providerConfirmation": conf["confirmation"]})); r != 403 || code != "confirmation_invalid" {
		t.Fatalf("another session's confirmation = %d %s", r, code)
	}
	// bob cannot see or remove alice's link.
	if r := doJSON(t, "DELETE", e.url, path, bob, map[string]any{"password": "Secret-pass-1-bob"}); r.StatusCode != 404 {
		t.Fatalf("bob unlinking alice = %d", r.StatusCode)
	}
	var bobList struct {
		Links []any `json:"links"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/account/oidc", bob, nil), &bobList)
	if len(bobList.Links) != 0 {
		t.Fatalf("bob sees %v", bobList.Links)
	}
}

func TestOIDCRoutesNeedTheRightCaller(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, nil)
	alice := registerUser(t, e.url, "alice", e.owner)
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/account/oidc"}, {"POST", "/api/account/oidc/kc/link"}, {"POST", "/api/account/oidc/kc/confirm"},
		{"DELETE", "/api/account/oidc/links/1"},
	} {
		if r := doJSON(t, c.method, e.url, c.path, "", map[string]any{}); r.StatusCode != 401 {
			t.Errorf("%s %s anonymous = %d", c.method, c.path, r.StatusCode)
		}
	}
	for _, c := range []struct{ method, path string }{
		{"GET", "/api/admin/oidc/providers"}, {"POST", "/api/admin/oidc/providers"},
		{"PUT", "/api/admin/oidc/providers/1"}, {"DELETE", "/api/admin/oidc/providers/1"},
	} {
		for _, tok := range []string{"", alice} {
			if r := doJSON(t, c.method, e.url, c.path, tok, map[string]any{}); r.StatusCode != 403 {
				t.Errorf("%s %s by signed-in=%v = %d", c.method, c.path, tok != "", r.StatusCode)
			}
		}
	}
	if r := doJSON(t, "POST", e.url, "/api/auth/oidc/nope/start", "", map[string]any{}); r.StatusCode != 404 {
		t.Fatalf("unknown provider = %d", r.StatusCode)
	}
	e.setProvider(t, map[string]any{"enabled": false})
	if r := doJSON(t, "POST", e.url, "/api/auth/oidc/kc/start", "", map[string]any{}); r.StatusCode != 404 {
		t.Fatalf("disabled provider = %d", r.StatusCode)
	}
}

func TestOIDCAdminRulesAndHTTPSOnlyDiscovery(t *testing.T) {
	e := newOIDCEnv(t)
	base := map[string]any{"slug": "kc", "name": "Keycloak", "issuer": e.idp.ts.URL, "clientId": e.idp.clientID, "clientSecret": e.idp.secret, "enabled": true}
	post := func(extra map[string]any) (int, string, map[string]any) {
		body := map[string]any{}
		for k, v := range base {
			body[k] = v
		}
		for k, v := range extra {
			body[k] = v
		}
		r := doJSON(t, "POST", e.url, "/api/admin/oidc/providers", e.owner, body)
		raw := readBody(t, r.Body)
		var out map[string]any
		json.Unmarshal([]byte(raw), &out)
		code, _ := out["error"].(string)
		return r.StatusCode, code, out
	}
	if st, code, _ := post(nil); st != 422 || code != "password_required" {
		t.Fatalf("create without re-authentication = %d %s", st, code)
	}
	pw := map[string]any{"currentPassword": "Secret-pass-1-owner"}
	with := func(m map[string]any) map[string]any {
		for k, v := range pw {
			m[k] = v
		}
		return m
	}
	if st, code, _ := post(with(map[string]any{"issuer": "http://id.example.org"})); st != 422 || code != "invalid_provider" {
		t.Fatalf("plain http issuer = %d %s", st, code)
	}
	e.idp.issuerOverride = "https://other.example.org"
	if st, code, out := post(with(map[string]any{})); st != 422 || code != "provider_discovery_failed" || out["reason"] != "issuer_mismatch" {
		t.Fatalf("issuer mismatch = %d %s %v", st, code, out)
	}
	e.idp.issuerOverride = ""
	e.idp.tokenEndpoint = "http://token.example.org/token"
	if st, code, _ := post(with(map[string]any{})); st != 422 || code != "provider_discovery_failed" {
		t.Fatalf("plain http token endpoint = %d %s", st, code)
	}
	e.idp.tokenEndpoint = ""
	// A private address needs QINQIN_OIDC_ALLOW_PRIVATE: a server without it
	// cannot reach the loopback provider.
	strict := newOIDCEnv(t, api.WithOIDCPolicy(netguard.GuardPolicy{}))
	body := with(map[string]any{"slug": "kc", "name": "K", "issuer": strict.idp.ts.URL, "clientId": "c", "enabled": true})
	r := doJSON(t, "POST", strict.url, "/api/admin/oidc/providers", strict.owner, body)
	if st, code := pkStatus(t, r); st != 422 || code != "provider_discovery_failed" {
		t.Fatalf("private provider without the switch = %d %s", st, code)
	}

	st, _, out := post(with(map[string]any{}))
	if st != 201 {
		t.Fatalf("create = %d %v", st, out)
	}
	raw, _ := json.Marshal(out)
	if strings.Contains(string(raw), e.idp.secret) || !strings.Contains(string(raw), `"secret":"set"`) ||
		out["callbackUrl"] != oidcPublic+"/api/auth/oidc/callback" {
		t.Fatalf("admin list = %s", raw)
	}
	e.providerID = int64(out["providers"].([]any)[0].(map[string]any)["id"].(float64))
	path := "/api/admin/oidc/providers/" + itoa(e.providerID)
	// Renaming needs no re-authentication; trusting the provider's two-step does.
	if r := doJSON(t, "PUT", e.url, path, e.owner, map[string]any{"name": "Corp SSO"}); r.StatusCode != 200 {
		t.Fatalf("rename = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	if st, code := pkStatus(t, doJSON(t, "PUT", e.url, path, e.owner, map[string]any{"trustMfa": true})); st != 422 || code != "password_required" {
		t.Fatalf("trustMfa without re-authentication = %d %s", st, code)
	}
	if st, code := pkStatus(t, doJSON(t, "PUT", e.url, path, e.owner, map[string]any{"issuer": "https://elsewhere.example.org"})); st != 422 || code != "invalid_provider" {
		t.Fatalf("issuer change = %d %s", st, code)
	}
	// A provider with links cannot be deleted.
	alice := registerUser(t, e.url, "alice", e.owner)
	e.link(t, alice, "alice", sub("alice-kc"))
	if st, code := pkStatus(t, doJSON(t, "DELETE", e.url, path, e.owner, pw)); st != 409 || code != "provider_has_links" {
		t.Fatalf("delete with links = %d %s", st, code)
	}
}

func TestOIDCNeedsThePublicHTTPSAddress(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ts := newTestServer(sqlDB, api.New(sqlDB, t.TempDir(), nil, api.WithSecrets(testSealer(), nil), api.WithOIDCPolicy(netguard.GuardPolicy{AllowPrivate: true})))
	t.Cleanup(ts.Close)
	owner := registerUser(t, ts.URL, "owner", "")
	idp := newFakeIdP(t)
	r := doJSON(t, "POST", ts.URL, "/api/admin/oidc/providers", owner, map[string]any{"slug": "kc", "name": "K", "issuer": idp.ts.URL,
		"clientId": "c", "enabled": true, "currentPassword": "Secret-pass-1-owner"})
	if r.StatusCode != 201 {
		t.Fatalf("create = %d", r.StatusCode)
	}
	var out map[string]any
	decodeJSON(t, r, &out)
	if out["available"] != false || out["reason"] != "no_public_url" {
		t.Fatalf("admin list = %v", out)
	}
	var opts struct {
		Providers []any `json:"providers"`
	}
	decodeJSON(t, doJSON(t, "GET", ts.URL, "/api/auth/options", "", nil), &opts)
	if len(opts.Providers) != 0 {
		t.Fatalf("providers offered without a public address: %v", opts.Providers)
	}
	if st, code := pkStatus(t, doJSON(t, "POST", ts.URL, "/api/auth/oidc/kc/start", "", map[string]any{})); st != 409 || code != "oidc_unavailable" {
		t.Fatalf("start = %d %s", st, code)
	}
}

func TestOIDCStartIsRateLimitedAndTheAppReturnUsesTheScheme(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, nil)
	alice := registerUser(t, e.url, "alice", e.owner)
	e.link(t, alice, "alice", sub("alice-kc"))
	s := e.start(t, "/api/auth/oidc/kc/start", "", map[string]any{"return": "app"})
	dest, frag := e.run(t, s, sub("alice-kc"), idpTweak{})
	if dest != "qinqin://oidc" || frag.Get("oidc") == "" {
		t.Fatalf("app return went to %s %v", dest, frag)
	}
	if r, _ := e.complete(t, "", frag.Get("oidc"), s.Binding); r.StatusCode != 200 {
		t.Fatalf("app completion = %d", r.StatusCode)
	}
	limited := false
	for i := 0; i < 40 && !limited; i++ {
		r := doJSON(t, "POST", e.url, "/api/auth/oidc/kc/start", "", map[string]any{})
		limited = r.StatusCode == 429
		r.Body.Close()
	}
	if !limited {
		t.Fatal("start is not rate limited")
	}
}

// #316's bulk "require a password change" skips an account without a
// password (plan Ruling): it is signed out instead, never flagged, and both
// the preview and the answer count it.
func TestBulkPasswordChangeSkipsAndSignsOutAProviderOnlyAccount(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, map[string]any{"allowSignup": true})
	e.registration(t, "open")
	alice := registerUser(t, e.url, "alice", e.owner)
	_, out := e.signIn(t, sub("carol-kc"), nil)
	carol := out["token"].(string)

	var prev struct {
		Users        int64 `json:"users"`
		Passwordless int64 `json:"passwordless"`
	}
	decodeJSON(t, doJSON(t, "POST", e.url, "/api/admin/users/bulk/preview", e.owner, map[string]any{"scope": map[string]any{"all": true}}), &prev)
	if prev.Users != 3 || prev.Passwordless != 1 {
		t.Fatalf("preview = %+v", prev)
	}
	r := doJSON(t, "POST", e.url, "/api/admin/users/bulk", e.owner, map[string]any{"scope": map[string]any{"all": true},
		"requirePasswordChange": true, "currentPassword": "Secret-pass-1-owner"})
	var res struct {
		SkippedPasswordless int64 `json:"skippedPasswordless"`
	}
	if r.StatusCode != 200 {
		t.Fatalf("bulk = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	decodeJSON(t, r, &res)
	if res.SkippedPasswordless != 1 {
		t.Fatalf("skippedPasswordless = %d", res.SkippedPasswordless)
	}
	flagged := func(name string) bool {
		var n int
		e.db.QueryRow(`SELECT must_change_password FROM users WHERE username = ?`, name).Scan(&n)
		return n == 1
	}
	if !flagged("alice") {
		t.Fatal("alice must be flagged")
	}
	var carolName string
	e.db.QueryRow(`SELECT username FROM users WHERE hash = ''`).Scan(&carolName)
	if flagged(carolName) {
		t.Fatal("a provider-only account must not be flagged")
	}
	for _, tok := range []string{alice, carol} {
		if r := doJSON(t, "GET", e.url, "/api/auth/me", tok, nil); r.StatusCode != 401 {
			t.Fatalf("a session survived the bulk action: %d", r.StatusCode)
		}
	}
	// The next provider sign-in is a full session, not a forced change.
	if r, out := e.signIn(t, sub("carol-kc"), nil); r.StatusCode != 200 || out["status"] != "ok" {
		t.Fatalf("carol after the bulk action = %d %v", r.StatusCode, out)
	}
}

// #330 accounts review: whether an address has an account is told (409
// provider_account_exists) only when the sign-in could otherwise make a new
// account; where sign-up is closed to it, the answer is the same
// oidc_not_linked as for any other unlinked provider account.
func TestOIDCAccountExistsIsToldOnlyWhereSignUpIsPossible(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, nil)
	registerUser(t, e.url, "alice", e.owner)
	e.db.Exec(`UPDATE users SET email = 'alice@corp.example', email_norm = 'alice@corp.example', email_verified_at = 't' WHERE username = 'alice'`)
	vouched := map[string]any{"sub": "probe", "email": "alice@corp.example", "email_verified": true}
	unknown := map[string]any{"sub": "probe2", "email": "nobody@corp.example", "email_verified": true}
	same := func(label string) {
		t.Helper()
		r1, o1 := e.signIn(t, vouched, nil)
		r2, o2 := e.signIn(t, unknown, nil)
		if r1.StatusCode != 403 || o1["error"] != "oidc_not_linked" || r2.StatusCode != r1.StatusCode || o2["error"] != o1["error"] {
			t.Errorf("%s: taken address = %d %v, free address = %d %v; want both 403 oidc_not_linked", label, r1.StatusCode, o1, r2.StatusCode, o2)
		}
	}
	same("closed")
	e.registration(t, "open")
	same("open, provider without sign-ups")
	e.setProvider(t, map[string]any{"allowSignup": true})
	e.registration(t, "invite")
	same("invite only, no invite")
	// Approval mode queues a provider sign-up (#379), so it is told there.
	for _, mode := range []string{"approval", "open"} {
		e.registration(t, mode)
		if r, out := e.signIn(t, vouched, nil); r.StatusCode != 409 || out["error"] != "provider_account_exists" {
			t.Errorf("%s with sign-ups = %d %v, want 409 provider_account_exists", mode, r.StatusCode, out)
		}
	}
}

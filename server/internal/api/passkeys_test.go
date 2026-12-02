package api_test

import (
	"bytes"
	"time"

	"encoding/json"
	"net/http"
	"qinqin/internal/ratelimit"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
)

const (
	pkRPID   = "qinqin.example.org"
	pkOrigin = "https://qinqin.example.org"
)

func newPasskeyEnv(t *testing.T, opts ...api.Option) (string, string) {
	t.Helper()
	sqlDB := dbtest.Open(t)
	pol := api.DefaultAuthPolicy()
	pol.Client.Burst = 5000
	all := append([]api.Option{api.WithPublicURL(pkOrigin), api.WithAuthPolicy(pol)}, opts...)
	ts := newTestServer(sqlDB, api.New(sqlDB, t.TempDir(), nil, all...))
	t.Cleanup(ts.Close)
	return ts.URL, registerUser(t, ts.URL, "owner", "")
}

type beginResp struct {
	Ceremony  string          `json:"ceremony"`
	PublicKey json.RawMessage `json:"publicKey"`
	ExpiresAt string          `json:"expiresAt"`
}

func begin(t *testing.T, url, path, token string, body any) beginResp {
	t.Helper()
	if body == nil {
		body = map[string]any{}
	}
	r := doJSON(t, "POST", url, path, token, body)
	var b beginResp
	if r.StatusCode != 200 {
		t.Fatalf("%s = %d %s", path, r.StatusCode, readBody(t, r.Body))
	}
	decodeJSON(t, r, &b)
	if b.Ceremony == "" || len(b.PublicKey) == 0 || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("%s: %+v", path, b)
	}
	return b
}

func pkStatus(t *testing.T, r *http.Response) (int, string) {
	t.Helper()
	var eb errBody
	body := readBody(t, r.Body)
	json.Unmarshal([]byte(body), &eb)
	return r.StatusCode, eb.Error
}

// registerPasskey runs a whole registration with the password and returns the
// response body.
func registerPasskey(t *testing.T, url, token, user string, k *softKey, extra map[string]any) map[string]any {
	t.Helper()
	body := map[string]any{"name": "Laptop", "password": "Secret-pass-1-" + user}
	for key, v := range extra {
		body[key] = v
	}
	b := begin(t, url, "/api/account/passkeys/register/begin", token, body)
	r := doJSON(t, "POST", url, "/api/account/passkeys/register/finish", token, map[string]any{"ceremony": b.Ceremony, "credential": k.create(t, b.PublicKey)})
	var out map[string]any
	if r.StatusCode != 201 {
		t.Fatalf("register finish = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	decodeJSON(t, r, &out)
	return out
}

func passkeyLogin(t *testing.T, url string, k *softKey) (*http.Response, map[string]any) {
	t.Helper()
	b := begin(t, url, "/api/auth/passkey/begin", "", nil)
	r := doJSON(t, "POST", url, "/api/auth/passkey/finish", "", map[string]any{"ceremony": b.Ceremony, "credential": k.get(t, b.PublicKey)})
	var out map[string]any
	if r.StatusCode == 200 {
		decodeJSON(t, r, &out)
	}
	return r, out
}

func TestPasskeyRegisterSignInSecondStepAndRemove(t *testing.T) {
	url, owner := newPasskeyEnv(t)
	alice := registerUser(t, url, "alice", owner)
	k := newSoftKey(t, pkRPID, pkOrigin)

	// The options require a discoverable credential, user verification and no attestation.
	b := begin(t, url, "/api/account/passkeys/register/begin", alice, map[string]any{"name": "Laptop", "password": "Secret-pass-1-alice"})
	opts := string(b.PublicKey)
	for _, want := range []string{`"residentKey":"required"`, `"userVerification":"required"`, `"id":"qinqin.example.org"`} {
		if !strings.Contains(opts, want) {
			t.Errorf("creation options lack %s: %s", want, opts)
		}
	}
	if strings.Contains(opts, `"attestation":"direct"`) || strings.Contains(opts, "alice\"") && strings.Contains(opts, `"id":"alice"`) {
		t.Errorf("options: %s", opts)
	}
	r := doJSON(t, "POST", url, "/api/account/passkeys/register/finish", alice, map[string]any{"ceremony": b.Ceremony, "credential": k.create(t, b.PublicKey)})
	var reg struct {
		Passkey struct {
			ID       int64  `json:"id"`
			Name     string `json:"name"`
			BackedUp bool   `json:"backedUp"`
		} `json:"passkey"`
		RecoveryCodes []string `json:"recoveryCodes"`
	}
	decodeJSON(t, r, &reg)
	if r.StatusCode != 201 || reg.Passkey.Name != "Laptop" || !reg.Passkey.BackedUp || len(reg.RecoveryCodes) != 10 {
		t.Fatalf("finish = %d %+v", r.StatusCode, reg)
	}
	if len(k.handle) != 32 {
		t.Fatalf("the user handle must be 32 random bytes, got %d", len(k.handle))
	}
	// The ceremony is single use.
	r = doJSON(t, "POST", url, "/api/account/passkeys/register/finish", alice, map[string]any{"ceremony": b.Ceremony, "credential": k.create(t, b.PublicKey)})
	if code, e := pkStatus(t, r); code != 409 || e != "passkey_expired" {
		t.Fatalf("replayed registration = %d %s", code, e)
	}

	// The list carries no credential id or key.
	list := readBody(t, doJSON(t, "GET", url, "/api/account/passkeys", alice, nil).Body)
	if !strings.Contains(list, `"name":"Laptop"`) || !strings.Contains(list, `"rpId":"qinqin.example.org"`) || strings.Contains(list, b64.EncodeToString(k.credID)) {
		t.Fatalf("list = %s", list)
	}

	// A passkey alone signs in (two factors): a working session.
	r, out := passkeyLogin(t, url, k)
	if r.StatusCode != 200 || out["status"] != "ok" || out["token"] == "" {
		t.Fatalf("passkey sign-in = %d %v", r.StatusCode, out)
	}
	if me := doJSON(t, "GET", url, "/api/auth/me", out["token"].(string), nil); me.StatusCode != 200 {
		t.Fatalf("me with the passkey session = %d", me.StatusCode)
	}
	me := readBody(t, doJSON(t, "GET", url, "/api/auth/me", alice, nil).Body)
	if !strings.Contains(me, `"passkeys":1`) || !strings.Contains(me, `"recoveryCodesLeft":10`) {
		t.Fatalf("me = %s", me)
	}

	// The password now asks for a second step; the passkey answers it.
	r = doJSON(t, "POST", url, "/api/auth/login", "", map[string]any{"username": "alice", "password": "Secret-pass-1-alice"})
	var mfa struct {
		Status    string   `json:"status"`
		Challenge string   `json:"challenge"`
		Methods   []string `json:"methods"`
	}
	decodeJSON(t, r, &mfa)
	if mfa.Status != "mfa_required" || strings.Join(mfa.Methods, ",") != "passkey,recovery" {
		t.Fatalf("password sign-in = %+v", mfa)
	}
	b = begin(t, url, "/api/auth/login/mfa/passkey/begin", "", map[string]any{"challenge": mfa.Challenge})
	if !strings.Contains(string(b.PublicKey), b64.EncodeToString(k.credID)) {
		t.Fatalf("the second step lists the user's passkeys: %s", b.PublicKey)
	}
	r = doJSON(t, "POST", url, "/api/auth/login/mfa/passkey/finish", "", map[string]any{"challenge": mfa.Challenge, "ceremony": b.Ceremony, "credential": k.get(t, b.PublicKey)})
	var done map[string]any
	decodeJSON(t, r, &done)
	if r.StatusCode != 200 || done["status"] != "ok" || done["token"] == "" {
		t.Fatalf("second step = %d %v", r.StatusCode, done)
	}

	// Rename, then remove with the password and a recovery code.
	id := strconv.FormatInt(reg.Passkey.ID, 10)
	if r := doJSON(t, "PATCH", url, "/api/account/passkeys/"+id, alice, map[string]any{"name": "Work key"}); r.StatusCode != 204 {
		t.Fatalf("rename = %d", r.StatusCode)
	}
	r = doJSON(t, "DELETE", url, "/api/account/passkeys/"+id, alice, map[string]any{"password": "Secret-pass-1-alice"})
	if code, e := pkStatus(t, r); code != 403 || e != "code_invalid" {
		t.Fatalf("remove without the second step = %d %s", code, e)
	}
	if r := doJSON(t, "DELETE", url, "/api/account/passkeys/"+id, alice, map[string]any{"password": "Secret-pass-1-alice", "code": reg.RecoveryCodes[0]}); r.StatusCode != 204 {
		t.Fatalf("remove = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	// The password alone signs in again; the old passkey no longer does.
	r = doJSON(t, "POST", url, "/api/auth/login", "", map[string]any{"username": "alice", "password": "Secret-pass-1-alice"})
	decodeJSON(t, r, &mfa)
	if mfa.Status != "ok" {
		t.Fatalf("after removal = %+v", mfa)
	}
	if r, _ := passkeyLogin(t, url, k); r.StatusCode != 401 {
		t.Fatalf("removed passkey signs in: %d", r.StatusCode)
	}
}

func TestPasskeyVerificationRefusals(t *testing.T) {
	url, owner := newPasskeyEnv(t)
	alice := registerUser(t, url, "alice", owner)
	bob := registerUser(t, url, "bob", owner)
	k := newSoftKey(t, pkRPID, pkOrigin)
	registerPasskey(t, url, alice, "alice", k, nil)
	kb := newSoftKey(t, pkRPID, pkOrigin)
	registerPasskey(t, url, bob, "bob", kb, nil)

	// One good sign-in first, so the stored counter is above zero.
	if r, _ := passkeyLogin(t, url, k); r.StatusCode != 200 {
		t.Fatalf("first sign-in = %d", r.StatusCode)
	}
	try := func(name string, mutate func(k *softKey, opts json.RawMessage) map[string]any, wantStatus int, wantErr string) {
		t.Helper()
		b := begin(t, url, "/api/auth/passkey/begin", "", nil)
		r := doJSON(t, "POST", url, "/api/auth/passkey/finish", "", map[string]any{"ceremony": b.Ceremony, "credential": mutate(k, b.PublicKey)})
		if code, e := pkStatus(t, r); code != wantStatus || e != wantErr {
			t.Errorf("%s = %d %s, want %d %s", name, code, e, wantStatus, wantErr)
		}
	}
	try("wrong origin", func(k *softKey, o json.RawMessage) map[string]any {
		c := *k
		c.origin = "https://evil.example.com"
		defer func() { k.count = c.count }()
		return c.get(t, o)
	}, 401, "passkey_invalid")
	try("wrong RP ID", func(k *softKey, o json.RawMessage) map[string]any {
		c := *k
		c.rpID = "evil.example.com"
		defer func() { k.count = c.count }()
		return c.get(t, o)
	}, 401, "passkey_invalid")
	try("no user verification", func(k *softKey, o json.RawMessage) map[string]any {
		c := *k
		c.noUV = true
		defer func() { k.count = c.count }()
		return c.get(t, o)
	}, 401, "passkey_invalid")
	try("wrong challenge", func(k *softKey, o json.RawMessage) map[string]any {
		return k.sign(b64.EncodeToString([]byte("not the challenge of this ceremony!")), k.handle)
	}, 401, "passkey_invalid")
	try("another user's handle with alice's key", func(k *softKey, o json.RawMessage) map[string]any {
		var ro requestOptions
		json.Unmarshal(o, &ro)
		return k.sign(ro.Challenge, kb.handle)
	}, 401, "passkey_invalid")
	try("an unknown handle", func(k *softKey, o json.RawMessage) map[string]any {
		var ro requestOptions
		json.Unmarshal(o, &ro)
		return k.sign(ro.Challenge, bytes.Repeat([]byte{7}, 32))
	}, 401, "passkey_invalid")
	try("garbage", func(k *softKey, o json.RawMessage) map[string]any { return map[string]any{"id": "x"} }, 401, "passkey_invalid")
	// The counter going back is a cloned key: refused and audited.
	try("counter regression", func(k *softKey, o json.RawMessage) map[string]any {
		k.count = 0
		return k.get(t, o)
	}, 401, "passkey_invalid")
	// A replayed ceremony and an unknown one.
	b := begin(t, url, "/api/auth/passkey/begin", "", nil)
	cred := k.get(t, b.PublicKey)
	k.count += 10
	if r := doJSON(t, "POST", url, "/api/auth/passkey/finish", "", map[string]any{"ceremony": b.Ceremony, "credential": cred}); r.StatusCode != 200 {
		t.Fatalf("good sign-in after the refusals = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	r := doJSON(t, "POST", url, "/api/auth/passkey/finish", "", map[string]any{"ceremony": b.Ceremony, "credential": cred})
	if code, e := pkStatus(t, r); code != 409 || e != "passkey_expired" {
		t.Fatalf("replay = %d %s", code, e)
	}
	audit := readBody(t, doJSON(t, "GET", url, "/api/admin/audit", owner, nil).Body)
	if !strings.Contains(audit, "passkey_clone_warning") || !strings.Contains(audit, "passkey_added") {
		t.Fatalf("audit = %.400s", audit)
	}
	// Registration without user verification, or for another origin, is refused.
	for _, bad := range []func(*softKey){func(k *softKey) { k.noUV = true }, func(k *softKey) { k.origin = "https://evil.example.com" }} {
		kn := newSoftKey(t, pkRPID, pkOrigin)
		bad(kn)
		k.count += 5
		bb := begin(t, url, "/api/account/passkeys/register/begin", alice, map[string]any{"name": "x", "passkeyConfirmation": confirmWith(t, url, alice, k)})
		r := doJSON(t, "POST", url, "/api/account/passkeys/register/finish", alice, map[string]any{"ceremony": bb.Ceremony, "credential": kn.create(t, bb.PublicKey)})
		if code, e := pkStatus(t, r); code != 403 || e != "passkey_rejected" {
			t.Errorf("bad registration = %d %s", code, e)
		}
	}
	// Re-authentication: the password alone is not enough once a passkey exists.
	r = doJSON(t, "POST", url, "/api/account/passkeys/register/begin", alice, map[string]any{"name": "x", "password": "Secret-pass-1-alice"})
	if code, e := pkStatus(t, r); code != 403 || e != "code_invalid" {
		t.Errorf("password only = %d %s", code, e)
	}
	r = doJSON(t, "POST", url, "/api/account/passkeys/register/begin", alice, map[string]any{"name": "x"})
	if code, e := pkStatus(t, r); code != 403 || e != "current_password_required" {
		t.Errorf("no proof = %d %s", code, e)
	}
}

func TestPasskeyOriginAndAvailability(t *testing.T) {
	url, _ := newPasskeyEnv(t)
	req, _ := http.NewRequest("POST", url+"/api/auth/passkey/begin", strings.NewReader("{}"))
	req.Header.Set("Origin", "https://other.example.org")
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if code, e := pkStatus(t, r); code != 409 || e != "passkey_origin_mismatch" {
		t.Fatalf("other origin = %d %s", code, e)
	}
	req, _ = http.NewRequest("POST", url+"/api/auth/passkey/begin", strings.NewReader("{}"))
	req.Header.Set("Origin", pkOrigin)
	if r, _ := http.DefaultClient.Do(req); r.StatusCode != 200 {
		t.Fatalf("own origin = %d", r.StatusCode)
	}
	// Without a public address there are no passkeys, and the options say so.
	sqlDB := dbtest.Open(t)
	ts := newTestServer(sqlDB, api.New(sqlDB, t.TempDir(), nil))
	defer ts.Close()
	if code, e := pkStatus(t, doJSON(t, "POST", ts.URL, "/api/auth/passkey/begin", "", map[string]any{})); code != 409 || e != "passkeys_unavailable" {
		t.Fatalf("no address = %d %s", code, e)
	}
	if o := readBody(t, doJSON(t, "GET", ts.URL, "/api/auth/options", "", nil).Body); !strings.Contains(o, `"passkeys":false`) {
		t.Fatalf("options = %s", o)
	}
	if o := readBody(t, doJSON(t, "GET", url, "/api/auth/options", "", nil).Body); !strings.Contains(o, `"passkeys":true`) {
		t.Fatalf("options = %s", o)
	}
	for _, c := range []struct{ addr, reason string }{
		{"http://qinqin.example.org", "not_https"}, {"https://192.168.1.5", "ip_address"}, {"https://nas", "not_a_domain"},
		{"http://localhost:5173", ""}, {"https://qinqin.example.org:8443", ""},
	} {
		if _, _, reason := api.PasskeyOriginForTest(c.addr); reason != c.reason {
			t.Errorf("%s: reason %q, want %q", c.addr, reason, c.reason)
		}
	}
	if origin, rpID, _ := api.PasskeyOriginForTest("https://Qinqin.Example.org:8443"); origin != "https://qinqin.example.org:8443" || rpID != "qinqin.example.org" {
		t.Errorf("origin %s rp %s", origin, rpID)
	}
}

func TestPasskeyRoutesNeedASessionAndStayOwn(t *testing.T) {
	url, owner := newPasskeyEnv(t)
	alice := registerUser(t, url, "alice", owner)
	bob := registerUser(t, url, "bob", owner)
	k := newSoftKey(t, pkRPID, pkOrigin)
	reg := registerPasskey(t, url, alice, "alice", k, nil)
	id := strconv.FormatInt(int64(reg["passkey"].(map[string]any)["id"].(float64)), 10)
	for _, rt := range []struct{ method, path string }{
		{"GET", "/api/account/passkeys"}, {"POST", "/api/account/passkeys/register/begin"}, {"POST", "/api/account/passkeys/register/finish"},
		{"PATCH", "/api/account/passkeys/" + id}, {"DELETE", "/api/account/passkeys/" + id},
		{"POST", "/api/account/passkeys/confirm/begin"}, {"POST", "/api/account/passkeys/confirm/finish"},
	} {
		if code, e := pkStatus(t, doJSON(t, rt.method, url, rt.path, "", map[string]any{})); code != 401 || e != "unauthorized" {
			t.Errorf("anonymous %s %s = %d %s", rt.method, rt.path, code, e)
		}
	}
	// Bob neither sees nor changes alice's passkey.
	if l := readBody(t, doJSON(t, "GET", url, "/api/account/passkeys", bob, nil).Body); !strings.Contains(l, `"passkeys":[]`) {
		t.Fatalf("bob's list = %s", l)
	}
	if code, _ := pkStatus(t, doJSON(t, "PATCH", url, "/api/account/passkeys/"+id, bob, map[string]any{"name": "mine"})); code != 404 {
		t.Fatalf("bob renames = %d", code)
	}
	if code, _ := pkStatus(t, doJSON(t, "DELETE", url, "/api/account/passkeys/"+id, bob, map[string]any{"password": "Secret-pass-1-bob"})); code != 404 {
		t.Fatalf("bob removes = %d", code)
	}
	// Bob cannot finish alice's registration or spend her confirmation.
	b := begin(t, url, "/api/account/passkeys/register/begin", alice, map[string]any{"name": "Second", "passkeyConfirmation": confirmWith(t, url, alice, k)})
	kb := newSoftKey(t, pkRPID, pkOrigin)
	if code, e := pkStatus(t, doJSON(t, "POST", url, "/api/account/passkeys/register/finish", bob, map[string]any{"ceremony": b.Ceremony, "credential": kb.create(t, b.PublicKey)})); code != 409 || e != "passkey_expired" {
		t.Fatalf("bob finishes alice's registration = %d %s", code, e)
	}
	conf := confirmWith(t, url, alice, k)
	if code, e := pkStatus(t, doJSON(t, "POST", url, "/api/account/tokens", bob, map[string]any{"name": "x", "scope": "read", "expiresInDays": 30, "passkeyConfirmation": conf})); code != 403 || e != "confirmation_invalid" {
		t.Fatalf("bob spends alice's confirmation = %d %s", code, e)
	}
	// Bob cannot confirm with alice's key: his ceremony lists only his passkeys (none).
	if code, e := pkStatus(t, doJSON(t, "POST", url, "/api/account/passkeys/confirm/begin", bob, map[string]any{})); code != 409 || e != "method_unavailable" {
		t.Fatalf("bob confirm begin = %d %s", code, e)
	}
	// Access tokens never reach passkey routes.
	r := doJSON(t, "POST", url, "/api/account/tokens", alice, map[string]any{"name": "t", "scope": "read", "expiresInDays": 30, "passkeyConfirmation": confirmWith(t, url, alice, k)})
	var tok struct {
		Token string `json:"token"`
	}
	decodeJSON(t, r, &tok)
	if r.StatusCode != 201 || tok.Token == "" {
		t.Fatalf("token create with a passkey = %d", r.StatusCode)
	}
	if code, _ := pkStatus(t, doJSON(t, "GET", url, "/api/account/passkeys", tok.Token, nil)); code != 403 {
		t.Fatalf("an access token lists passkeys: %d", code)
	}
}

// confirmWith runs a passkey confirmation for token and returns it.
func confirmWith(t *testing.T, url, token string, k *softKey) string {
	t.Helper()
	b := begin(t, url, "/api/account/passkeys/confirm/begin", token, nil)
	r := doJSON(t, "POST", url, "/api/account/passkeys/confirm/finish", token, map[string]any{"ceremony": b.Ceremony, "credential": k.get(t, b.PublicKey)})
	var out struct {
		Confirmation string `json:"confirmation"`
	}
	decodeJSON(t, r, &out)
	if r.StatusCode != 200 || out.Confirmation == "" {
		t.Fatalf("confirm = %d", r.StatusCode)
	}
	return out.Confirmation
}

func TestPasskeyConfirmationIsSingleUseAndSessionBound(t *testing.T) {
	url, owner := newPasskeyEnv(t)
	alice := registerUser(t, url, "alice", owner)
	k := newSoftKey(t, pkRPID, pkOrigin)
	registerPasskey(t, url, alice, "alice", k, nil)
	conf := confirmWith(t, url, alice, k)
	// Another session of alice cannot spend it (bound to the session).
	_, out := passkeyLogin(t, url, k)
	if code, e := pkStatus(t, doJSON(t, "POST", url, "/api/account/tokens", out["token"].(string), map[string]any{"name": "a", "scope": "read", "expiresInDays": 30, "passkeyConfirmation": conf})); code != 403 || e != "confirmation_invalid" {
		t.Fatalf("other session = %d %s", code, e)
	}
	// The refusal above spent it.
	conf = confirmWith(t, url, alice, k)
	if r := doJSON(t, "POST", url, "/api/account/tokens", alice, map[string]any{"name": "a", "scope": "read", "expiresInDays": 30, "passkeyConfirmation": conf}); r.StatusCode != 201 {
		t.Fatalf("first use = %d", r.StatusCode)
	}
	if code, e := pkStatus(t, doJSON(t, "POST", url, "/api/account/tokens", alice, map[string]any{"name": "b", "scope": "read", "expiresInDays": 30, "passkeyConfirmation": conf})); code != 403 || e != "confirmation_invalid" {
		t.Fatalf("second use = %d %s", code, e)
	}
	// A wrong assertion is refused without a confirmation.
	b := begin(t, url, "/api/account/passkeys/confirm/begin", alice, nil)
	c := *k
	c.origin = "https://evil.example.com"
	if code, e := pkStatus(t, doJSON(t, "POST", url, "/api/account/passkeys/confirm/finish", alice, map[string]any{"ceremony": b.Ceremony, "credential": c.get(t, b.PublicKey)})); code != 403 || e != "passkey_rejected" {
		t.Fatalf("bad confirmation = %d %s", code, e)
	}
	// Deleting the account with a confirmation.
	k.count += 5
	if r := doJSON(t, "DELETE", url, "/api/account", alice, map[string]any{"confirm": "alice", "passkeyConfirmation": confirmWith(t, url, alice, k)}); r.StatusCode != 204 {
		t.Fatalf("delete with a passkey = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	if r, _ := passkeyLogin(t, url, k); r.StatusCode != 401 {
		t.Fatalf("a deleted account's passkey signs in: %d", r.StatusCode)
	}
}

func TestPasskeySignInIsRateLimited(t *testing.T) {
	pol := api.DefaultAuthPolicy()
	pol.Named["passkey-begin"] = ratelimit.BucketPolicy{Burst: 3, Every: time.Hour, MaxKeys: 100}
	pol.Client.Burst = 3
	sqlDB := dbtest.Open(t)
	ts := newTestServer(sqlDB, api.New(sqlDB, t.TempDir(), nil, api.WithPublicURL(pkOrigin), api.WithAuthPolicy(pol)))
	defer ts.Close()
	got := 0
	for i := 0; i < 6; i++ {
		if r := doJSON(t, "POST", ts.URL, "/api/auth/passkey/begin", "", map[string]any{}); r.StatusCode == 429 {
			got++
		}
	}
	if got == 0 {
		t.Fatal("the passkey options never hit their bucket")
	}
	// finish spends the sign-in client bucket.
	got = 0
	for i := 0; i < 6; i++ {
		if r := doJSON(t, "POST", ts.URL, "/api/auth/passkey/finish", "", map[string]any{"ceremony": "x"}); r.StatusCode == 429 {
			got++
		}
	}
	if got == 0 {
		t.Fatal("the passkey sign-in never hit the client bucket")
	}
}

func TestAdminResetRemovesPasskeys(t *testing.T) {
	url, owner := newPasskeyEnv(t)
	alice := registerUser(t, url, "alice", owner)
	k := newSoftKey(t, pkRPID, pkOrigin)
	registerPasskey(t, url, alice, "alice", k, nil)
	users := readBody(t, doJSON(t, "GET", url, "/api/admin/users", owner, nil).Body)
	if !strings.Contains(users, `"passkeys":1`) {
		t.Fatalf("admin list = %.300s", users)
	}
	var id int64
	var list struct {
		Users []struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
		} `json:"users"`
	}
	json.Unmarshal([]byte(users), &list)
	for _, u := range list.Users {
		if u.Username == "alice" {
			id = u.ID
		}
	}
	r := doJSON(t, "POST", url, "/api/admin/users/"+strconv.FormatInt(id, 10)+"/mfa/reset", owner, map[string]any{"currentPassword": "Secret-pass-1-owner"})
	if r.StatusCode != 204 {
		t.Fatalf("reset = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	if r, _ := passkeyLogin(t, url, k); r.StatusCode != 401 {
		t.Fatalf("passkey after the reset = %d", r.StatusCode)
	}
	prev := readBody(t, doJSON(t, "GET", url, "/api/admin/users/"+strconv.FormatInt(id, 10)+"/deletion-preview", owner, nil).Body)
	if !strings.Contains(prev, `"passkeys":0`) {
		t.Fatalf("preview = %s", prev)
	}
}

func TestAddingAnAuthenticatorToAPasskeyAccountNeedsItsSecondStep(t *testing.T) {
	url, owner := newPasskeyEnv(t, api.WithSecrets(testSealer(), nil))
	alice := registerUser(t, url, "alice", owner)
	k := newSoftKey(t, pkRPID, pkOrigin)
	reg := registerPasskey(t, url, alice, "alice", k, nil)
	codes := reg["recoveryCodes"].([]any)
	r := doJSON(t, "POST", url, "/api/account/mfa/totp/setup", alice, map[string]any{"password": "Secret-pass-1-alice"})
	if code, e := pkStatus(t, r); code != 403 || e != "code_invalid" {
		t.Fatalf("password alone = %d %s", code, e)
	}
	if r := doJSON(t, "POST", url, "/api/account/mfa/totp/setup", alice, map[string]any{"password": "Secret-pass-1-alice", "code": codes[0]}); r.StatusCode != 200 {
		t.Fatalf("with a recovery code = %d", r.StatusCode)
	}
	if r := doJSON(t, "POST", url, "/api/account/mfa/totp/setup", alice, map[string]any{"passkeyConfirmation": confirmWith(t, url, alice, k)}); r.StatusCode != 200 {
		t.Fatalf("with a passkey = %d", r.StatusCode)
	}
}

// Containment (#325's revokeCredentials) also drops passkey ceremonies and
// confirmations: after "sign out everywhere else", a confirmation made in
// another session is gone, while one of the spared session survives.
func TestRevokingCredentialsDropsPasskeyCeremonies(t *testing.T) {
	sqlDB := dbtest.Open(t)
	pol := api.DefaultAuthPolicy()
	pol.Client.Burst = 5000
	h, has := api.NewWithCeremoniesForTest(sqlDB, t.TempDir(), api.WithPublicURL(pkOrigin), api.WithAuthPolicy(pol))
	ts := newTestServer(sqlDB, h)
	defer ts.Close()
	url := ts.URL
	owner := registerUser(t, url, "owner", "")
	alice := registerUser(t, url, "alice", owner)
	k := newSoftKey(t, pkRPID, pkOrigin)
	registerPasskey(t, url, alice, "alice", k, nil)
	_, out := passkeyLogin(t, url, k)
	other := out["token"].(string)
	stale := confirmWith(t, url, other, k)
	pending := begin(t, url, "/api/account/passkeys/confirm/begin", other, nil)
	kept := confirmWith(t, url, alice, k)
	if r := doJSON(t, "POST", url, "/api/account/sessions/revoke", alice, map[string]any{"scope": "others"}); r.StatusCode >= 300 {
		t.Fatalf("revoke others = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	// The other session is gone, and so are its confirmation and ceremony:
	// a new session of the same user cannot find them either.
	if code, _ := pkStatus(t, doJSON(t, "GET", url, "/api/account/passkeys", other, nil)); code != 401 {
		t.Fatalf("revoked session still works: %d", code)
	}
	if has(stale) || has(pending.Ceremony) {
		t.Fatal("a revoked session's passkey confirmation or ceremony survived")
	}
	if !has(kept) {
		t.Fatal("the spared session's confirmation was dropped")
	}
}

package api_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
)

// TestPasskeyContractFixturesMatchTheServer runs every case of
// docs/contracts/auth/passkeys.json against the server with a software
// authenticator. The relying party here comes from the mail settings'
// public address (https://words.example.org), the fallback when
// QINQIN_PUBLIC_URL is unset.
func TestPasskeyContractFixturesMatchTheServer(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	const rp, origin = "words.example.org", "https://words.example.org"
	bob := registerUser(t, e.ts.URL, "bobby", e.owner)
	fx := readFixture(t, "passkeys.json")
	check := func(name string, status int, body any) {
		t.Helper()
		var c fixtureCase
		raw, ok := fx[name]
		if !ok {
			t.Errorf("passkeys.json has no case %q", name)
			return
		}
		if err := json.Unmarshal(raw, &c); err != nil {
			t.Fatal(err)
		}
		secretFree(t, "passkeys.json/"+name, c.Body)
		if status != c.Status {
			t.Errorf("passkeys.json/%s: status %d, fixture says %d", name, status, c.Status)
		}
		if c.Body != nil {
			sameShape(t, "passkeys.json/"+name, c.Body, body)
		}
	}
	options := func(b any) json.RawMessage {
		raw, _ := json.Marshal(b.(map[string]any)["publicKey"])
		return raw
	}
	k := newSoftKey(t, rp, origin)

	st, b := callJSON(t, e.ts, "POST", "/api/account/passkeys/register/begin", bob, map[string]any{"name": "Laptop", "password": "Secret-pass-1-bobby"})
	check("register_begin", st, b)
	cer := b.(map[string]any)["ceremony"].(string)
	st, b = callJSON(t, e.ts, "POST", "/api/account/passkeys/register/finish", bob, map[string]any{"ceremony": cer, "credential": k.create(t, options(b))})
	check("register_finish", st, b)
	id := strconv.FormatInt(int64(b.(map[string]any)["passkey"].(map[string]any)["id"].(float64)), 10)

	st, b = callJSON(t, e.ts, "POST", "/api/account/passkeys/register/begin", bob, map[string]any{"name": "Phone", "passkeyConfirmation": confirmWith(t, e.ts.URL, bob, k)})
	// The second key's begin also lists the first key under excludeCredentials, so only its status is checked.
	if st != 200 {
		t.Fatalf("register_begin of a second key = %d %v", st, b)
	}
	cer = b.(map[string]any)["ceremony"].(string)
	bad := newSoftKey(t, rp, origin)
	bad.noUV = true
	st, b = callJSON(t, e.ts, "POST", "/api/account/passkeys/register/finish", bob, map[string]any{"ceremony": cer, "credential": bad.create(t, options(b))})
	check("register_rejected", st, b)

	st, b = callJSON(t, e.ts, "POST", "/api/auth/passkey/begin", "", map[string]any{})
	check("login_begin", st, b)
	cer = b.(map[string]any)["ceremony"].(string)
	st, b = callJSON(t, e.ts, "POST", "/api/auth/passkey/finish", "", map[string]any{"ceremony": cer, "credential": k.get(t, options(b)), "deviceName": "Firefox on Linux"})
	check("login_finish", st, b)
	st, b = callJSON(t, e.ts, "POST", "/api/auth/passkey/begin", "", map[string]any{})
	check("login_begin", st, b)
	cer = b.(map[string]any)["ceremony"].(string)
	st, b = callJSON(t, e.ts, "POST", "/api/auth/passkey/finish", "", map[string]any{"ceremony": cer, "credential": map[string]any{"id": "Y3JlZA"}})
	check("login_invalid", st, b)
	st, b = callJSON(t, e.ts, "POST", "/api/auth/passkey/finish", "", map[string]any{"ceremony": "cer_gone", "credential": map[string]any{}})
	check("expired", st, b)

	st, b = callJSON(t, e.ts, "GET", "/api/account/passkeys", bob, nil)
	check("list", st, b)

	st, b = callJSON(t, e.ts, "POST", "/api/auth/login", "", map[string]any{"username": "bobby", "password": "Secret-pass-1-bobby"})
	check("mfa_required", st, b)
	chal := b.(map[string]any)["challenge"].(string)
	st, b = callJSON(t, e.ts, "POST", "/api/auth/login/mfa/passkey/begin", "", map[string]any{"challenge": chal})
	check("mfa_begin", st, b)
	cer = b.(map[string]any)["ceremony"].(string)
	wrong := *k
	wrong.origin = "https://evil.example.com"
	st, b2 := callJSON(t, e.ts, "POST", "/api/auth/login/mfa/passkey/finish", "", map[string]any{"challenge": chal, "ceremony": cer, "credential": wrong.get(t, options(b))})
	check("mfa_invalid", st, b2)
	k.count = wrong.count
	st, b = callJSON(t, e.ts, "POST", "/api/auth/login/mfa/passkey/begin", "", map[string]any{"challenge": chal})
	check("mfa_begin", st, b)
	cer = b.(map[string]any)["ceremony"].(string)
	st, b = callJSON(t, e.ts, "POST", "/api/auth/login/mfa/passkey/finish", "", map[string]any{"challenge": chal, "ceremony": cer, "credential": k.get(t, options(b))})
	check("mfa_finish", st, b)

	st, b = callJSON(t, e.ts, "POST", "/api/account/passkeys/confirm/begin", bob, map[string]any{})
	check("confirm_begin", st, b)
	cer = b.(map[string]any)["ceremony"].(string)
	st, b = callJSON(t, e.ts, "POST", "/api/account/passkeys/confirm/finish", bob, map[string]any{"ceremony": cer, "credential": k.get(t, options(b))})
	check("confirm_finish", st, b)
	conf := b.(map[string]any)["confirmation"].(string)
	if st, _ := callJSON(t, e.ts, "POST", "/api/account/tokens", bob, map[string]any{"name": "sync", "scope": "read", "expiresInDays": 30, "passkeyConfirmation": conf}); st != 201 {
		t.Fatalf("token with a confirmation = %d", st)
	}
	st, b = callJSON(t, e.ts, "POST", "/api/account/tokens", bob, map[string]any{"name": "sync", "scope": "read", "expiresInDays": 30, "passkeyConfirmation": conf})
	check("confirmation_invalid", st, b)

	st, b = callJSON(t, e.ts, "PATCH", "/api/account/passkeys/"+id, bob, map[string]any{"name": "Work key"})
	check("rename", st, b)
	setAuthSetting(t, e.db, "mfa_enforced", "1")
	st, b = callJSON(t, e.ts, "DELETE", "/api/account/passkeys/"+id, bob, map[string]any{"passkeyConfirmation": confirmWith(t, e.ts.URL, bob, k)})
	check("remove_last_enforced", st, b)
	setAuthSetting(t, e.db, "mfa_enforced", "0")
	st, b = callJSON(t, e.ts, "DELETE", "/api/account/passkeys/"+id, bob, map[string]any{"passkeyConfirmation": confirmWith(t, e.ts.URL, bob, k)})
	check("remove", st, b)

	// The origin check, and a server without a public address.
	req, _ := http.NewRequest("POST", e.ts.URL+"/api/auth/passkey/begin", strings.NewReader("{}"))
	req.Header.Set("Origin", "https://other.example.org")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var ob any
	json.NewDecoder(resp.Body).Decode(&ob)
	resp.Body.Close()
	check("origin_mismatch", resp.StatusCode, ob)
	sqlDB := dbtest.Open(t)
	ts := newTestServer(sqlDB, api.New(sqlDB, t.TempDir(), nil))
	defer ts.Close()
	st, b = callJSON(t, ts, "POST", "/api/auth/passkey/begin", "", map[string]any{})
	check("unavailable", st, b)
	alone := registerUser(t, ts.URL, "solo", "")
	st, b = callJSON(t, ts, "GET", "/api/account/passkeys", alone, nil)
	check("list_unavailable", st, b)
}

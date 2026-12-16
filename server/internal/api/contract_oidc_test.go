package api_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// TestOIDCContractFixturesMatchTheServer runs every case of
// docs/contracts/auth/oidc.json against the server and the fake provider.
func TestOIDCContractFixturesMatchTheServer(t *testing.T) {
	fx := readFixture(t, "oidc.json")
	seen := map[string]bool{}
	check := func(name string, r *http.Response) {
		t.Helper()
		seen[name] = true
		var c fixtureCase
		raw, ok := fx[name]
		if !ok {
			t.Errorf("oidc.json has no case %q", name)
			return
		}
		if err := json.Unmarshal(raw, &c); err != nil {
			t.Fatal(err)
		}
		secretFree(t, "oidc.json/"+name, c.Body)
		body := readBody(t, r.Body)
		if r.StatusCode != c.Status {
			t.Errorf("oidc.json/%s: status %d, fixture says %d: %s", name, r.StatusCode, c.Status, body)
			return
		}
		if c.Body != nil {
			var got any
			if err := json.Unmarshal([]byte(body), &got); err != nil {
				t.Fatalf("oidc.json/%s: %v", name, err)
			}
			sameShape(t, "oidc.json/"+name, c.Body, got)
			if want, ok := c.Body.(map[string]any); ok {
				if code, ok := want["error"]; ok && got.(map[string]any)["error"] != code {
					t.Errorf("oidc.json/%s: error %v, fixture says %v", name, got.(map[string]any)["error"], code)
				}
			}
		}
	}
	e := newOIDCEnv(t)
	pw := "Secret-pass-1-owner"
	body := map[string]any{"slug": "kc", "name": "Keycloak", "issuer": e.idp.ts.URL, "clientId": e.idp.clientID,
		"clientSecret": e.idp.secret, "scopes": "", "enabled": true, "allowSignup": false, "trustMfa": false, "currentPassword": pw}
	check("admin_invalid", doJSON(t, "POST", e.url, "/api/admin/oidc/providers", e.owner,
		map[string]any{"slug": "kc", "name": "Keycloak", "issuer": "http://id.example.org", "clientId": "qinqin", "currentPassword": pw}))
	r := doJSON(t, "POST", e.url, "/api/admin/oidc/providers", e.owner, body)
	check("admin_create", r)
	e.providerID = 1
	check("start_unknown", doJSON(t, "POST", e.url, "/api/auth/oidc/nope/start", "", map[string]any{}))
	check("start", doJSON(t, "POST", e.url, "/api/auth/oidc/kc/start", "", map[string]any{}))

	alice := registerUser(t, e.url, "alice", e.owner)
	// Not linked yet.
	s := e.start(t, "/api/auth/oidc/kc/start", "", nil)
	_, frag := e.run(t, s, sub("alice-kc"), idpTweak{})
	check("handoff_invalid", doJSON(t, "POST", e.url, "/api/auth/oidc/complete", "", map[string]any{"handoff": frag.Get("oidc"), "binding": "wrong"}))
	s = e.start(t, "/api/auth/oidc/kc/start", "", nil)
	_, frag = e.run(t, s, sub("alice-kc"), idpTweak{})
	check("not_linked", doJSON(t, "POST", e.url, "/api/auth/oidc/complete", "", map[string]any{"handoff": frag.Get("oidc"), "binding": s.Binding}))
	// The verified-email case: told only where a new account could be made
	// (#330 review accounts).
	e.setProvider(t, map[string]any{"allowSignup": true})
	e.registration(t, "open")
	e.db.Exec(`UPDATE users SET email = 'alice@corp.example', email_norm = 'alice@corp.example', email_verified_at = 't' WHERE username = 'alice'`)
	s = e.start(t, "/api/auth/oidc/kc/start", "", nil)
	_, frag = e.run(t, s, map[string]any{"sub": "other", "email": "alice@corp.example", "email_verified": true}, idpTweak{})
	check("account_exists", doJSON(t, "POST", e.url, "/api/auth/oidc/complete", "", map[string]any{"handoff": frag.Get("oidc"), "binding": s.Binding}))
	e.db.Exec(`UPDATE users SET email = NULL, email_norm = NULL, email_verified_at = NULL WHERE username = 'alice'`)
	e.setProvider(t, map[string]any{"allowSignup": false})

	// Link, sign in, list, confirm.
	s = e.start(t, "/api/account/oidc/kc/link", alice, map[string]any{"password": "Secret-pass-1-alice"})
	_, frag = e.run(t, s, map[string]any{"sub": "alice-kc", "email": "alice@corp.example"}, idpTweak{})
	check("complete_linked", doJSON(t, "POST", e.url, "/api/auth/oidc/complete", alice, map[string]any{"handoff": frag.Get("oidc"), "binding": s.Binding}))
	s = e.start(t, "/api/auth/oidc/kc/start", "", nil)
	_, frag = e.run(t, s, sub("alice-kc"), idpTweak{})
	check("complete_login", doJSON(t, "POST", e.url, "/api/auth/oidc/complete", "", map[string]any{"handoff": frag.Get("oidc"), "binding": s.Binding, "deviceName": "Firefox on Linux"}))
	check("list", doJSON(t, "GET", e.url, "/api/account/oidc", alice, nil))
	s = e.start(t, "/api/account/oidc/kc/confirm", alice, nil)
	_, frag = e.run(t, s, sub("alice-kc"), idpTweak{})
	check("complete_confirmed", doJSON(t, "POST", e.url, "/api/auth/oidc/complete", alice, map[string]any{"handoff": frag.Get("oidc"), "binding": s.Binding}))
	check("admin_list", doJSON(t, "GET", e.url, "/api/admin/oidc/providers", e.owner, nil))
	check("admin_has_links", doJSON(t, "DELETE", e.url, "/api/admin/oidc/providers/1", e.owner, map[string]any{"currentPassword": pw}))

	// Unlink: the only method of a provider account is refused; with a password it goes.
	check("unlink", doJSON(t, "DELETE", e.url, "/api/account/oidc/links/1", alice, map[string]any{"password": "Secret-pass-1-alice"}))
	e.setProvider(t, map[string]any{"allowSignup": true})
	e.registration(t, "open")
	_, out := e.signIn(t, sub("carol-kc"), nil)
	carol := out["token"].(string)
	var list struct {
		Links []struct {
			ID int64 `json:"id"`
		} `json:"links"`
	}
	decodeJSON(t, doJSON(t, "GET", e.url, "/api/account/oidc", carol, nil), &list)
	check("unlink_last", doJSON(t, "DELETE", e.url, "/api/account/oidc/links/"+itoa(list.Links[0].ID), carol, map[string]any{}))

	// An OAuth adapter (#343): a fixed issuer, no discovery.
	check("admin_create_github", doJSON(t, "POST", e.url, "/api/admin/oidc/providers", e.owner, map[string]any{"slug": "github",
		"kind": "github", "name": "GitHub", "clientId": "Ov23liExampleClient", "clientSecret": "example-secret", "scopes": "",
		"enabled": true, "allowSignup": false, "trustMfa": false, "currentPassword": pw}))

	for name := range fx {
		if !strings.HasPrefix(name, "_") && !seen[name] {
			t.Errorf("oidc.json/%s is not exercised", name)
		}
	}
}

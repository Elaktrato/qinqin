package api_test

import (
	"context"
	"testing"

	"qinqin/internal/auth"
)

// #367 (design §12): an administrator may confirm a destructive admin action
// with a fresh sign-in at their linked account, the same proof the own-account
// routes take; spent once, and with the account's second step unless the
// provider is trusted for two-step sign-in.
func TestAdminReauthTakesALinkedAccountConfirmation(t *testing.T) {
	e := newOIDCEnv(t)
	e.addProvider(t, nil)
	e.link(t, e.owner, "owner", sub("owner-kc"))
	confirm := func() string {
		t.Helper()
		s := e.start(t, "/api/account/oidc/kc/confirm", e.owner, nil)
		_, frag := e.run(t, s, sub("owner-kc"), idpTweak{})
		r, conf := e.complete(t, e.owner, frag.Get("oidc"), s.Binding)
		if r.StatusCode != 200 || conf["status"] != "confirmed" {
			t.Fatalf("confirm = %d %v", r.StatusCode, conf)
		}
		return conf["confirmation"].(string)
	}
	registerUser(t, e.url, "bobby", e.owner)
	registerUser(t, e.url, "carol", e.owner)
	idOf := func(name string) string {
		var id string
		e.db.QueryRow(`SELECT id FROM users WHERE username = ?`, name).Scan(&id)
		return id
	}
	grant := "/api/admin/users/" + idOf("bobby")
	c := confirm()
	if r := doJSON(t, "PATCH", e.url, grant, e.owner, map[string]any{"admin": true, "providerConfirmation": c}); r.StatusCode != 200 {
		t.Fatalf("grant admin with a provider confirmation = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	revoke := "/api/admin/users/" + idOf("carol") + "/sessions/revoke"
	if r, code := pkStatus(t, doJSON(t, "POST", e.url, revoke, e.owner, map[string]any{"providerConfirmation": c})); r != 403 || code != "confirmation_invalid" {
		t.Fatalf("a spent confirmation = %d %s", r, code)
	}
	if r, code := pkStatus(t, doJSON(t, "POST", e.url, revoke, e.owner, map[string]any{"providerConfirmation": "made-up"})); r != 403 || code != "confirmation_invalid" {
		t.Fatalf("an unknown confirmation = %d %s", r, code)
	}

	// With a second step (passkeys: a recovery code) and an untrusted provider, the code goes with it.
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
	if r, code := pkStatus(t, doJSON(t, "POST", e.url, revoke, e.owner, map[string]any{"providerConfirmation": confirm()})); r != 403 || code != "code_invalid" {
		t.Fatalf("an untrusted provider without the code = %d %s", r, code)
	}
	if r := doJSON(t, "POST", e.url, revoke, e.owner, map[string]any{"providerConfirmation": confirm(), "code": codes[0]}); r.StatusCode != 200 {
		t.Fatalf("provider + recovery code = %d %s", r.StatusCode, readBody(t, r.Body))
	}
	// A provider trusted for two-step sign-in stands for both steps.
	e.setProvider(t, map[string]any{"trustMfa": true, "code": codes[1]})
	if r := doJSON(t, "POST", e.url, revoke, e.owner, map[string]any{"providerConfirmation": confirm()}); r.StatusCode != 200 {
		t.Fatalf("a trusted provider alone = %d %s", r.StatusCode, readBody(t, r.Body))
	}
}

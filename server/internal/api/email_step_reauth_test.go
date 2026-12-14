package api_test

import (
	"context"
	"encoding/json"
	"net/http"

	"qinqin/internal/auth"
	"testing"
)

// An account whose sign-in asks for an emailed code re-confirms sensitive
// changes with one too (#424): the password alone mints no token, adds no
// passkey or authenticator, and does not turn the emailed step off.
func TestEmailStepAccountConfirmsChangesWithAMailedCode(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	setAuthSetting(t, e.db, "email_policy", "optional")
	bob := registerUser(t, e.ts.URL, "bobby", e.owner)
	if _, err := e.db.Exec(`UPDATE users SET email = 'bob@example.org', email_norm = 'bob@example.org', email_verified_at = 't' WHERE username = 'bobby'`); err != nil {
		t.Fatal(err)
	}
	const pw = "Secret-pass-1-bobby"
	if r := doJSON(t, "POST", e.ts.URL, "/api/account/mfa/email", bob, map[string]any{"enabled": true, "password": pw}); r.StatusCode != 200 {
		t.Fatal(r.StatusCode)
	}
	refused := func(method, path string, body map[string]any) {
		t.Helper()
		var eb errBody
		r := doJSON(t, method, e.ts.URL, path, bob, body)
		decodeJSON(t, r, &eb)
		if r.StatusCode != http.StatusForbidden || eb.Error != "code_required" {
			t.Errorf("%s %s with the password alone = %d %q, want 403 code_required", method, path, r.StatusCode, eb.Error)
		}
	}
	refused("POST", "/api/account/tokens", map[string]any{"name": "x", "scope": "write", "currentPassword": pw})
	refused("POST", "/api/account/mfa/totp/setup", map[string]any{"password": pw})
	refused("POST", "/api/account/passkeys/register/begin", map[string]any{"name": "evil", "password": pw})
	refused("POST", "/api/account/mfa/email", map[string]any{"enabled": false, "password": pw})
	refused("DELETE", "/api/account", map[string]any{"confirm": "bobby", "password": pw})

	// The mailed code confirms one change.
	before := len(e.inbox())
	if r := doJSON(t, "POST", e.ts.URL, "/api/account/confirm/code", bob, nil); r.StatusCode != http.StatusAccepted {
		t.Fatalf("confirm/code = %d, want 202", r.StatusCode)
	}
	code := codeIn(t, e.waitMails(t, before+1)[before])
	r := doJSON(t, "POST", e.ts.URL, "/api/account/tokens", bob, map[string]any{"name": "x", "scope": "write", "currentPassword": pw, "code": code})
	r.Body.Close()
	if r.StatusCode != http.StatusCreated {
		t.Errorf("token with the mailed code = %d, want 201", r.StatusCode)
	}
	// Once: the same code does not confirm a second change.
	var eb errBody
	r = doJSON(t, "POST", e.ts.URL, "/api/account/mfa/email", bob, map[string]any{"enabled": false, "password": pw, "code": code})
	decodeJSON(t, r, &eb)
	if r.StatusCode != http.StatusForbidden {
		t.Errorf("a spent code turned the emailed step off: %d", r.StatusCode)
	}
}

// Without an emailed second step there is no code to mail.
func TestConfirmCodeIsOnlyForEmailStepAccounts(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	bob := registerUser(t, e.ts.URL, "bobby", e.owner)
	var eb errBody
	r := doJSON(t, "POST", e.ts.URL, "/api/account/confirm/code", bob, nil)
	decodeJSON(t, r, &eb)
	if r.StatusCode != http.StatusConflict || eb.Error != "no_email_step" {
		t.Errorf("confirm/code without an emailed step = %d %q, want 409 no_email_step", r.StatusCode, eb.Error)
	}
	// And the password alone still confirms, as before.
	r = doJSON(t, "POST", e.ts.URL, "/api/account/tokens", bob, map[string]any{"name": "x", "scope": "write", "currentPassword": "Secret-pass-1-bobby"})
	r.Body.Close()
	if r.StatusCode != http.StatusCreated {
		t.Errorf("token without a second step = %d, want 201", r.StatusCode)
	}
}

// A passkey confirmation turns the emailed step off on its own, as it
// confirms every other own-account change: a passkey account with no
// recovery codes left is not stuck (#424 review).
func TestPasskeyConfirmationTurnsTheEmailedStepOff(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	setAuthSetting(t, e.db, "email_policy", "optional")
	bob := registerUser(t, e.ts.URL, "bobby", e.owner)
	const pw = "Secret-pass-1-bobby"
	k := newSoftKey(t, "words.example.org", "https://words.example.org")
	st, b := callJSON(t, e.ts, "POST", "/api/account/passkeys/register/begin", bob, map[string]any{"name": "Laptop", "password": pw})
	if st != 200 {
		t.Fatalf("register begin = %d %v", st, b)
	}
	raw, _ := json.Marshal(b.(map[string]any)["publicKey"])
	if st, b := callJSON(t, e.ts, "POST", "/api/account/passkeys/register/finish", bob, map[string]any{"ceremony": b.(map[string]any)["ceremony"], "credential": k.create(t, raw)}); st != 201 && st != 200 {
		t.Fatalf("register finish = %d %v", st, b)
	}
	if _, err := e.db.Exec(`UPDATE users SET email = 'bob@example.org', email_norm = 'bob@example.org', email_verified_at = 't' WHERE username = 'bobby'`); err != nil {
		t.Fatal(err)
	}
	// Turning emailed codes on beside a passkey asks for it too (#424
	// review): the password alone is refused.
	if r := doJSON(t, "POST", e.ts.URL, "/api/account/mfa/email", bob, map[string]any{"enabled": true, "password": pw}); r.StatusCode != http.StatusForbidden {
		t.Fatalf("on with the password alone = %d, want 403", r.StatusCode)
	}
	if st, b := callJSON(t, e.ts, "POST", "/api/account/mfa/email", bob, map[string]any{"enabled": true, "passkeyConfirmation": confirmWith(t, e.ts.URL, bob, k)}); st != 200 {
		t.Fatalf("on with a passkey = %d %v", st, b)
	}
	if st, b := callJSON(t, e.ts, "POST", "/api/account/mfa/email", bob, map[string]any{"enabled": false, "passkeyConfirmation": confirmWith(t, e.ts.URL, bob, k)}); st != 200 {
		t.Errorf("turning off with a passkey = %d %v, want 200", st, b)
	}
}

// While mail does not work, an account whose second step is email cannot
// sign in; its live session cannot make sensitive changes either: 503
// mail_outage, with or without a code (#424 review).
func TestEmailStepChangesFailClosedWithoutMail(t *testing.T) {
	e := newMailEnv(t, mailOpts{configure: true})
	setAuthSetting(t, e.db, "email_policy", "optional")
	bob := registerUser(t, e.ts.URL, "bobby", e.owner)
	if _, err := e.db.Exec(`UPDATE users SET email = 'bob@example.org', email_norm = 'bob@example.org', email_verified_at = 't', mfa_email = 1 WHERE username = 'bobby'`); err != nil {
		t.Fatal(err)
	}
	var id int64
	e.db.QueryRow(`SELECT id FROM users WHERE username = 'bobby'`).Scan(&id)
	codes, err := auth.NewRecoveryCodes(context.Background(), e.db, id)
	if err != nil {
		t.Fatal(err)
	}
	doJSON(t, "DELETE", e.ts.URL, "/api/admin/settings/smtp", e.owner, ownerReauth).Body.Close()
	const pw = "Secret-pass-1-bobby"
	var eb errBody
	r := doJSON(t, "POST", e.ts.URL, "/api/account/tokens", bob, map[string]any{"name": "x", "scope": "write", "currentPassword": pw})
	decodeJSON(t, r, &eb)
	if r.StatusCode != http.StatusServiceUnavailable || eb.Error != "mail_outage" {
		t.Errorf("password alone without mail = %d %q, want 503 mail_outage", r.StatusCode, eb.Error)
	}
	r = doJSON(t, "POST", e.ts.URL, "/api/account/tokens", bob, map[string]any{"name": "x", "scope": "write", "currentPassword": pw, "code": codes[0]})
	r.Body.Close()
	if r.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("password and a code without mail = %d, want 503", r.StatusCode)
	}
}

package api_test

import (
	"context"
	"testing"

	"qinqin/internal/auth"
)

// #330 accounts review: the own address is the recovery channel, so moving it
// from a full session needs the account's second step whatever it is. An
// account whose second step is a passkey gives a recovery code (or a passkey
// confirmation) with the password, as one with an authenticator gives its code.
func TestOwnEmailChangeAsksAPasskeyAccountForItsSecondStep(t *testing.T) {
	ts, sqlDB := newLooseServer(t)
	owner := registerUser(t, ts.URL, "owner", "")
	bob := registerUser(t, ts.URL, "bobby", owner)
	setAuthSetting(t, sqlDB, "email_policy", "optional")
	var id int64
	sqlDB.QueryRow(`SELECT id FROM users WHERE username = 'bobby'`).Scan(&id)
	if _, err := sqlDB.Exec(`INSERT INTO passkeys (user_id, credential_id, public_key, sign_count, name, created_at)
		VALUES (?, x'0102030405060708090a0b0c0d0e0f10', x'02', 0, 'key', 't')`, id); err != nil {
		t.Fatal(err)
	}
	codes, err := auth.NewRecoveryCodes(context.Background(), sqlDB, id)
	if err != nil {
		t.Fatal(err)
	}
	put := func(body map[string]any) (int, string) {
		r := doJSON(t, "PUT", ts.URL, "/api/account/email", bob, body)
		var e errBody
		decodeJSON(t, r, &e)
		return r.StatusCode, e.Error
	}
	pw := "Secret-pass-1-bobby"
	if st, code := put(map[string]any{"email": "evil@attacker.test", "currentPassword": pw}); st != 403 || code != "code_invalid" {
		t.Errorf("password alone = %d %s, want 403 code_invalid", st, code)
	}
	if st, code := put(map[string]any{"email": "evil@attacker.test", "passkeyConfirmation": "not-a-confirmation"}); st != 403 || code != "confirmation_invalid" {
		t.Errorf("unknown passkey confirmation = %d %s, want 403 confirmation_invalid", st, code)
	}
	var stored *string
	sqlDB.QueryRow(`SELECT email FROM users WHERE id = ?`, id).Scan(&stored)
	if stored != nil {
		t.Fatalf("address moved to %q", *stored)
	}
	if st, code := put(map[string]any{"email": "b@example.org", "currentPassword": pw, "code": codes[0]}); st != 200 {
		t.Errorf("password + recovery code = %d %s, want 200", st, code)
	}
}

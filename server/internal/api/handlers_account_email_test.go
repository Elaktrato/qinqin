package api_test

import "testing"

func TestAccountEmailFollowsThePolicy(t *testing.T) {
	ts, sqlDB := newLooseServer(t)
	owner := registerUser(t, ts.URL, "owner", "")
	bob := registerUser(t, ts.URL, "bobby", owner)
	put := func(tok string, body map[string]any) (int, errBody) {
		r := doJSON(t, "PUT", ts.URL, "/api/account/email", tok, body)
		var e errBody
		decodeJSON(t, r, &e)
		return r.StatusCode, e
	}
	pw := "Secret-pass-1-bobby"
	// off: an address is refused
	if st, e := put(bob, map[string]any{"email": "b@example.org", "currentPassword": pw}); st != 422 || e.Error != "email_disabled" {
		t.Errorf("off = %d %s", st, e.Error)
	}
	setAuthSetting(t, sqlDB, "email_policy", "optional")
	if st, e := put(bob, map[string]any{"email": "b@example.org", "currentPassword": "wrong-password-x"}); st != 403 || e.Error != "wrong_password" {
		t.Errorf("wrong password = %d %s", st, e.Error)
	}
	if st, _ := put(bob, map[string]any{"email": "b@example.org", "currentPassword": pw}); st != 200 {
		t.Fatalf("set = %d", st)
	}
	var me struct {
		Email         *string `json:"email"`
		EmailVerified bool    `json:"emailVerified"`
	}
	decodeJSON(t, doJSON(t, "GET", ts.URL, "/api/auth/me", bob, nil), &me)
	if me.Email == nil || *me.Email != "b@example.org" || me.EmailVerified {
		t.Errorf("me = %+v, want the address, unverified", me)
	}
	// someone else's address is not told (#325): it is stored unverified
	if st, e := put(owner, map[string]any{"email": "B@Example.org", "currentPassword": "Secret-pass-1-owner"}); st != 200 {
		t.Errorf("in use elsewhere = %d %s, want 200", st, e.Error)
	}
	// probing: a wrong or missing password never reveals a taken address
	if st, e := put(owner, map[string]any{"email": "b@example.org", "currentPassword": "wrong-password-x"}); st != 403 || e.Error != "wrong_password" {
		t.Errorf("probe with a wrong password = %d %s, want 403 wrong_password", st, e.Error)
	}
	if st, e := put(owner, map[string]any{"email": "b@example.org"}); st != 403 || e.Error != "current_password_required" {
		t.Errorf("probe without a password = %d %s, want 403 current_password_required", st, e.Error)
	}
	// an enrolment session may set an address without the password (it just proved
	// it at sign-in); a password-change session may not use the route
	sqlDB.Exec(`UPDATE sessions SET level = 'enroll' WHERE user_id = (SELECT id FROM users WHERE username = 'owner')`)
	if st, e := put(owner, map[string]any{"email": "o@example.org"}); st != 200 {
		t.Errorf("enrolment session = %d %s", st, e.Error)
	}
	sqlDB.Exec(`UPDATE users SET must_change_password = 1 WHERE username = 'bobby'`)
	if st, e := put(bob, map[string]any{"email": "b@example.org", "currentPassword": pw}); st != 403 || e.Error != "password_change_required" {
		t.Errorf("password-change session = %d %s", st, e.Error)
	}
	sqlDB.Exec(`UPDATE users SET must_change_password = 0 WHERE username = 'bobby'`)
	sqlDB.Exec(`UPDATE users SET email = NULL, email_norm = NULL WHERE username = 'owner'`)
	sqlDB.Exec(`UPDATE sessions SET level = 'full'`)
	// re-saving the same address keeps verification
	sqlDB.Exec(`UPDATE users SET email_verified_at = '2026-01-01T00:00:00Z' WHERE username = 'bobby'`)
	put(bob, map[string]any{"email": "B@example.org", "currentPassword": pw})
	var verified *string
	sqlDB.QueryRow(`SELECT email_verified_at FROM users WHERE username = 'bobby'`).Scan(&verified)
	if verified == nil {
		t.Error("re-saving the same address dropped its verification")
	}
	// required: cannot clear; optional: can
	setAuthSetting(t, sqlDB, "email_policy", "required")
	if st, e := put(bob, map[string]any{"email": nil, "currentPassword": pw}); st != 422 || e.Error != "email_required" {
		t.Errorf("clear under required = %d %s", st, e.Error)
	}
	setAuthSetting(t, sqlDB, "email_policy", "optional")
	// a confirmed address needs the old mailbox's consent, which this
	// server (no mail) cannot ask (#378)
	if st, e := put(bob, map[string]any{"email": nil, "currentPassword": pw}); st != 409 || e.Error != "mail_unavailable" {
		t.Errorf("clear a confirmed address without mail = %d %s", st, e.Error)
	}
	sqlDB.Exec(`UPDATE users SET email_verified_at = NULL WHERE username = 'bobby'`)
	if st, _ := put(bob, map[string]any{"email": nil, "currentPassword": pw}); st != 200 {
		t.Errorf("clear under optional = %d", st)
	}
	if st, _ := put("", map[string]any{"email": nil}); st != 401 {
		t.Errorf("anonymous = %d", st)
	}
}

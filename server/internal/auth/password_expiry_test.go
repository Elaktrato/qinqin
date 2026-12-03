package auth_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
)

// A sign-in after the policy's maximum age opens a password-change session
// (#316): the flag is set before the session is made, so the new session is
// above the watermark (it may set the new password without the old one); the
// other sessions are not ended; an audit row says why.
func TestPasswordMaxAgeFlagsAtSignIn(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	u, _ := auth.CreateUser(ctx, sqlDB, "alice", "Secret-pass-1-1", false)
	old, _ := auth.NewSession(ctx, sqlDB, u.ID, auth.LoginOptions{})
	set := func(changed time.Time, days int) {
		t.Helper()
		if _, err := sqlDB.Exec(`UPDATE users SET password_changed_at = ?, must_change_password = 0, must_change_after = NULL WHERE id = ?`,
			changed.UTC().Format(time.RFC3339), u.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := sqlDB.Exec(`UPDATE auth_settings SET password_max_age_days = ? WHERE id = 1`, days); err != nil {
			t.Fatal(err)
		}
	}
	must := func() bool {
		var m int
		sqlDB.QueryRow(`SELECT must_change_password FROM users WHERE id = ?`, u.ID).Scan(&m)
		return m != 0
	}

	// Off: a ten-year-old password signs in normally.
	set(time.Now().AddDate(-10, 0, 0), 0)
	auth.NewSession(ctx, sqlDB, u.ID, auth.LoginOptions{})
	if must() {
		t.Fatal("max age off: flagged")
	}
	// Younger than the age.
	set(time.Now().AddDate(0, 0, -29), 30)
	auth.NewSession(ctx, sqlDB, u.ID, auth.LoginOptions{})
	if must() {
		t.Fatal("29 days of 30: flagged")
	}
	// Older than the age.
	set(time.Now().AddDate(0, 0, -31), 30)
	tok, err := auth.NewSession(ctx, sqlDB, u.ID, auth.LoginOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !must() {
		t.Fatal("31 days of 30: not flagged")
	}
	if p := principalOf(t, sqlDB, tok); p == nil || !p.TemporarySession || p.Restriction() != "password_change" {
		t.Errorf("new session = %+v, want a temporary password-change session", p)
	}
	if p := principalOf(t, sqlDB, old); p == nil || p.TemporarySession || p.Restriction() != "password_change" {
		t.Errorf("older session = %+v, want kept, restricted, not temporary", p)
	}
	var n int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'password_expired' AND target_id = ?`, u.ID).Scan(&n)
	if n != 1 {
		t.Errorf("password_expired audit rows = %d", n)
	}
	// No password change on record: the account's creation counts.
	sqlDB.Exec(`UPDATE users SET password_changed_at = NULL, must_change_password = 0, must_change_after = NULL, created_at = ? WHERE id = ?`,
		time.Now().AddDate(-1, 0, 0).UTC().Format(time.RFC3339), u.ID)
	auth.NewSession(ctx, sqlDB, u.ID, auth.LoginOptions{})
	if !must() {
		t.Error("a year-old account without a change: not flagged")
	}
}

func principalOf(t *testing.T, sqlDB *sql.DB, token string) *auth.Principal {
	t.Helper()
	p, err := auth.Authenticate(newReq(token), sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

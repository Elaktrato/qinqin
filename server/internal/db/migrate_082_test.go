package db_test

import (
	"testing"
	"time"

	"qinqin/internal/db"
)

// Migration 082 (#321): the approval registration mode, the queue of
// waiting sign-ups, and every invite expires (existing ones without an
// expiry get 30 days from the upgrade).
func TestMigration082ApprovalQueueAndInviteCap(t *testing.T) {
	sqlDB := open030(t)
	if err := db.MigrateThrough(sqlDB, "079_user_groups"); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`UPDATE auth_settings SET registration = 'approval'`); err == nil {
		t.Fatal("before 082 the approval mode was accepted")
	}
	if _, err := sqlDB.Exec(`UPDATE auth_settings SET registration = 'invite', email_policy = 'optional', mfa_enforced = 1, updated_by = 7`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO users (id, username, hash, admin, updated_at, created_at) VALUES (1, 'root', 'h', 1, 't', 't')`); err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		`INSERT INTO invites (token_hash, note, max_uses, expires_at, created_by, created_at) VALUES ('a', '', 1, NULL, 1, 't')`,
		`INSERT INTO invites (token_hash, note, max_uses, expires_at, created_by, created_at) VALUES ('b', '', 1, '2030-01-01T00:00:00Z', 1, 't')`,
	} {
		if _, err := sqlDB.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := db.MigrateThrough(sqlDB, "082_registration_approval"); err != nil {
		t.Fatalf("migration 082: %v", err)
	}
	var reg, policy string
	var mfa int
	var by int64
	if err := sqlDB.QueryRow(`SELECT registration, email_policy, mfa_enforced, updated_by FROM auth_settings WHERE id = 1`).Scan(&reg, &policy, &mfa, &by); err != nil {
		t.Fatal(err)
	}
	if reg != "invite" || policy != "optional" || mfa != 1 || by != 7 {
		t.Errorf("settings after 082 = %s %s %d %d, want them kept", reg, policy, mfa, by)
	}
	if _, err := sqlDB.Exec(`UPDATE auth_settings SET registration = 'approval'`); err != nil {
		t.Errorf("approval refused after 082: %v", err)
	}
	if _, err := sqlDB.Exec(`UPDATE auth_settings SET registration = 'everyone'`); err == nil {
		t.Error("an unknown mode was accepted after 082")
	}
	var a, b string
	sqlDB.QueryRow(`SELECT expires_at FROM invites WHERE token_hash = 'a'`).Scan(&a)
	sqlDB.QueryRow(`SELECT expires_at FROM invites WHERE token_hash = 'b'`).Scan(&b)
	if b != "2030-01-01T00:00:00Z" {
		t.Errorf("an invite with an expiry changed to %q", b)
	}
	at, err := time.Parse(time.RFC3339, a)
	if err != nil {
		t.Fatalf("a never-expiring invite now expires at %q: %v", a, err)
	}
	if d := time.Until(at); d < 29*24*time.Hour || d > 31*24*time.Hour {
		t.Errorf("a never-expiring invite expires in %v, want about 30 days", d)
	}
	ins := `INSERT INTO registration_requests (username, username_key, hash, created_at, expires_at) VALUES (?, ?, 'h', 't', 't')`
	if _, err := sqlDB.Exec(ins, "Newbie", "newbie"); err != nil {
		t.Fatalf("queue insert: %v", err)
	}
	if _, err := sqlDB.Exec(ins, "NEWBIE", "newbie"); err == nil {
		t.Error("two waiting sign-ups share a username key")
	}
}

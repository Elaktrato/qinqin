package db_test

import (
	"strings"
	"testing"

	"qinqin/internal/db"
)

// Migration 076 (#325): only verified addresses are unique. Existing
// addresses stay as they were, several accounts may hold the same unverified
// address, and a second verified holder is refused.
func TestMigration076OnlyVerifiedAddressesAreUnique(t *testing.T) {
	sqlDB := open030(t)
	if err := db.MigrateThrough(sqlDB, "072_update_attempts"); err != nil {
		t.Fatal(err)
	}
	ins := func(name string, email any, verified any) error {
		_, err := sqlDB.Exec(`INSERT INTO users (username, hash, admin, updated_at, created_at, email, email_norm, email_verified_at)
			VALUES (?, 'h', 0, 't', 't', ?, ?, ?)`, name, email, email, verified)
		return err
	}
	if err := ins("alice", "a@x.example", "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if err := ins("bob", "b@x.example", nil); err != nil {
		t.Fatal(err)
	}
	if err := ins("bob2", "b@x.example", nil); err == nil {
		t.Fatal("before 076 two accounts shared an address")
	}
	if err := db.MigrateThrough(sqlDB, "076_email_ownership"); err != nil {
		t.Fatalf("migration 076: %v", err)
	}
	var n int
	sqlDB.QueryRow(`SELECT COUNT(*) FROM users WHERE email_norm IS NOT NULL`).Scan(&n)
	if n != 2 {
		t.Errorf("%d addresses after 076, want 2", n)
	}
	if err := ins("bob2", "b@x.example", nil); err != nil {
		t.Errorf("a second unverified holder: %v", err)
	}
	if err := ins("mallory", "a@x.example", nil); err != nil {
		t.Errorf("an unverified copy of a verified address: %v", err)
	}
	if err := ins("carol", "a@x.example", "2026-02-01T00:00:00Z"); err == nil {
		t.Error("two accounts verified the same address")
	}
	if _, err := sqlDB.Exec(`UPDATE users SET email_verified_at = 't' WHERE username = 'bob'`); err != nil {
		t.Errorf("the first to verify a shared address: %v", err)
	}
	if _, err := sqlDB.Exec(`UPDATE users SET email_verified_at = 't' WHERE username = 'bob2'`); err == nil {
		t.Error("the second to verify a shared address was allowed")
	}
	// Lookups by address still use an index.
	var plan string
	sqlDB.QueryRow(`EXPLAIN QUERY PLAN SELECT id FROM users WHERE email_norm = 'a@x.example'`).Scan(new(int), new(int), new(int), &plan)
	if plan == "" || !strings.Contains(plan, "INDEX") {
		t.Errorf("query plan %q does not use an index", plan)
	}
}

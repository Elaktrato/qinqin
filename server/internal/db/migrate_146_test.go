package db_test

import (
	"testing"

	"qinqin/internal/db"
)

// Migration 146 (#685): the reader keys whose maker is no longer an active
// administrator (demoted, disabled, deleted) are deleted; an active
// administrator's key stays, and from then on a key goes with its maker's role.
func TestMigration146ReaderKeysEndWithTheirMaker(t *testing.T) {
	sqlDB := open030(t)
	if err := db.MigrateThrough(sqlDB, "145_grammar_explanation_language"); err != nil {
		t.Fatal(err)
	}
	users := []struct {
		name     string
		admin    bool
		disabled bool
	}{{"active", true, false}, {"demoted", false, false}, {"disabled", true, true}}
	for _, u := range users {
		var disabled any
		if u.disabled {
			disabled = "t"
		}
		if _, err := sqlDB.Exec(`INSERT INTO users (username, hash, admin, disabled_at, updated_at, created_at) VALUES (?, 'x', ?, ?, 't', 't')`,
			u.name, u.admin, disabled); err != nil {
			t.Fatal(err)
		}
	}
	key := func(name string, by any) {
		t.Helper()
		if _, err := sqlDB.Exec(`INSERT INTO problem_report_keys (name, key_hash, hint, created_by, created_at) VALUES (?, ?, 'abcdef', ?, 't')`,
			name, "hash-"+name, by); err != nil {
			t.Fatal(err)
		}
	}
	id := func(name string) int64 {
		t.Helper()
		var id int64
		if err := sqlDB.QueryRow(`SELECT id FROM users WHERE username = ?`, name).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	key("active", id("active"))
	key("demoted", id("demoted"))
	key("disabled", id("disabled"))
	key("nobody", nil)
	if err := db.MigrateThrough(sqlDB, "146_problem_report_keys_end"); err != nil {
		t.Fatalf("migration 146: %v", err)
	}
	keys := func() []string {
		t.Helper()
		rows, err := sqlDB.Query(`SELECT name FROM problem_report_keys ORDER BY name`)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var n string
			if err := rows.Scan(&n); err != nil {
				t.Fatal(err)
			}
			out = append(out, n)
		}
		return out
	}
	if got := keys(); len(got) != 1 || got[0] != "active" {
		t.Fatalf("after the migration: keys %v, want [active]", got)
	}
	if _, err := sqlDB.Exec(`UPDATE users SET admin = 0 WHERE username = 'active'`); err != nil {
		t.Fatal(err)
	}
	if got := keys(); len(got) != 0 {
		t.Errorf("after demoting the maker: keys %v, want none", got)
	}
}

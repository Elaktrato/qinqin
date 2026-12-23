package db_test

import (
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/db"
)

// An older binary must not serve or seed a database a newer qinqin migrated
// (found by the v0.13.0 -> v0.14.0 update test: the old image started and
// served on the upgraded database). Open and OpenForSeed refuse it with
// ErrNewerSchema, name the newest unknown migration and change nothing.
func TestOpenRefusesANewerDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "qinqin.db")
	sqlDB, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sqlDB.Exec(`INSERT INTO schema_migrations (version, updated_at) VALUES ('998_future', 't'), ('999_future', 't')`); err != nil {
		t.Fatal(err)
	}
	var before int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&before); err != nil {
		t.Fatal(err)
	}
	sqlDB.Close()

	for name, open := range map[string]func(string) (*sql.DB, error){"Open": db.Open, "OpenForSeed": db.OpenForSeed} {
		got, err := open(path) // reopen
		if err == nil {
			got.Close()
			t.Fatalf("%s served a database with migrations this binary does not know", name)
		}
		if !errors.Is(err, db.ErrNewerSchema) {
			t.Fatalf("%s: %v, want ErrNewerSchema", name, err)
		}
		if msg := err.Error(); !strings.Contains(msg, "2 migration(s)") || !strings.Contains(msg, "999_future") {
			t.Errorf("%s: message %q names neither the count nor the newest migration", name, msg)
		}
	}

	ro, err := db.OpenReadOnly(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ro.Close()
	var after int
	if err := ro.QueryRow(`SELECT COUNT(*) FROM schema_migrations`).Scan(&after); err != nil {
		t.Fatal(err)
	}
	if after != before {
		t.Errorf("schema_migrations went from %d to %d rows", before, after)
	}
}

// A database at exactly this binary's migrations opens again.
func TestOpenAcceptsItsOwnDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "qinqin.db")
	sqlDB, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.Close()
	again, err := db.Open(path) // reopen
	if err != nil {
		t.Fatalf("reopening this binary's own database: %v", err)
	}
	again.Close()
}

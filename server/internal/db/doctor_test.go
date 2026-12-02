package db_test

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"qinqin/internal/db"
)

func TestMigrationsAndAppliedAgree(t *testing.T) {
	sqlDB := openDB(t)
	want := db.Migrations()
	if len(want) < 60 || !slices.IsSorted(want) || want[0] != "001_init" {
		t.Fatalf("Migrations() = %d versions starting %v", len(want), want[:1])
	}
	got, err := db.Applied(context.Background(), sqlDB)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, want) {
		t.Errorf("Applied = %v, want %v", got, want)
	}
	if _, err := sqlDB.Exec(`DELETE FROM schema_migrations WHERE version = ?`, want[len(want)-1]); err != nil {
		t.Fatal(err)
	}
	if got, _ := db.Applied(context.Background(), sqlDB); len(got) != len(want)-1 {
		t.Errorf("after removing one: %d applied", len(got))
	}
}

func TestOpenExistingNeverMigratesNorCreates(t *testing.T) {
	dir := t.TempDir()
	if _, err := db.OpenExisting(filepath.Join(dir, "missing.db")); err == nil {
		t.Error("a missing file opened")
	}
	if _, err := os.Stat(filepath.Join(dir, "missing.db")); err == nil {
		t.Error("OpenExisting created the file")
	}
	path := filepath.Join(dir, "q.db")
	rw, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	last := db.Migrations()[len(db.Migrations())-1]
	rw.Exec(`DELETE FROM schema_migrations WHERE version = ?`, last)
	rw.Close()
	ex, err := db.OpenExisting(path)
	if err != nil {
		t.Fatal(err)
	}
	defer ex.Close()
	got, _ := db.Applied(context.Background(), ex)
	if slices.Contains(got, last) {
		t.Error("OpenExisting migrated")
	}
	if _, err := ex.Exec(`INSERT INTO languages (code, name, updated_at) VALUES ('xx', 'x', 't')`); err != nil {
		t.Errorf("not writable: %v", err)
	}
}

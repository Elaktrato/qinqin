package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func TestTightenDataRemovesGroupAndOtherAccess(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	os.Chmod(dir, 0o755)
	for _, name := range []string{"qinqin.db", "qinqin.db-wal", "other.txt"} {
		os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644)
		os.Chmod(filepath.Join(dir, name), 0o644)
	}
	os.Mkdir(filepath.Join(dir, "backups"), 0o755)
	os.Chmod(filepath.Join(dir, "backups"), 0o775)
	changed := tightenData(dir)
	if len(changed) != 4 {
		t.Errorf("changed %v, want the directory, two database files and backups", changed)
	}
	for name, want := range map[string]os.FileMode{"": 0o700, "qinqin.db": 0o600, "qinqin.db-wal": 0o600, "backups": 0o700, "other.txt": 0o644} {
		st, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if st.Mode().Perm() != want {
			t.Errorf("%q: mode %v, want %v", name, st.Mode().Perm(), want)
		}
	}
	if again := tightenData(dir); len(again) != 0 {
		t.Errorf("a second pass changed %v", again)
	}
}

// openData creates a missing data directory for its owner only.
func TestOpenDataCreatesAPrivateDirectory(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fresh")
	_, err := openDataWith(dir, func(string) (*sql.DB, error) { return nil, nil })
	if err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm()&0o077 != 0 {
		t.Errorf("data directory mode %v", st.Mode().Perm())
	}
}

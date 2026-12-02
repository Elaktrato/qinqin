package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/db"
	"qinqin/internal/dbtest"
	"qinqin/internal/doctor"
	"qinqin/internal/pack"
	"qinqin/internal/packs"
	"qinqin/internal/storage"
)

// doctorData is a data directory with a migrated database and the
// environment of a healthy server.
func doctorData(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	dbtest.File(t, filepath.Join(dir, "qinqin.db"))
	t.Setenv("QINQIN_SECRET", base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32)))
	t.Setenv("QINQIN_SECRET_PREVIOUS", "")
	t.Setenv("QINQIN_PACKS", "")
	doctorDisk = func(string) *storage.Disk { return &storage.Disk{TotalBytes: 100 << 30, FreeBytes: 50 << 30} }
	t.Cleanup(func() { doctorDisk = nil })
	return dir
}

func runDoctor(t *testing.T, args ...string) (int, string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	code, err := doctorCmd(args, &out, &errOut)
	return code, out.String() + errOut.String(), err
}

func TestDoctorTextAndExitCode(t *testing.T) {
	data := doctorData(t)
	code, out, err := runDoctor(t, "--data", data, "--packs", t.TempDir())
	if err != nil || code != 0 {
		t.Fatalf("a healthy instance: code %d err %v\n%s", code, err, out)
	}
	for _, want := range []string{"qinqin doctor", "database", "integrity", "warning", "storage.backup"[8:]} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	// A problem: a migration of a newer binary.
	sqlDB, err := db.OpenExisting(filepath.Join(data, "qinqin.db"))
	if err != nil {
		t.Fatal(err)
	}
	sqlDB.Exec(`INSERT INTO schema_migrations (version, updated_at) VALUES ('999_future', 't')`)
	sqlDB.Close()
	code, out, err = runDoctor(t, "--data", data, "--json")
	if err != nil || code != 1 {
		t.Fatalf("a problem: code %d err %v", code, err)
	}
	var rep doctor.Report
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("--json: %v\n%s", err, out)
	}
	if rep.Mode != doctor.Full || rep.Summary.Problem < 1 {
		t.Errorf("report %+v", rep.Summary)
	}
	// --fix refuses to write to a database of another schema.
	code, out, _ = runDoctor(t, "--data", data, "--fix")
	if code != 1 || !strings.Contains(out, "not repaired") {
		t.Errorf("--fix on a newer schema: code %d\n%s", code, out)
	}
}

func TestDoctorNeverMigratesOrCreates(t *testing.T) {
	dir := t.TempDir()
	if _, _, err := runDoctor(t, "--data", dir); err == nil {
		t.Error("an empty data directory: no error")
	}
	if _, err := os.Stat(filepath.Join(dir, "qinqin.db")); !errors.Is(err, os.ErrNotExist) {
		t.Error("doctor created a database")
	}
	data := doctorData(t)
	sqlDB, _ := db.OpenExisting(filepath.Join(data, "qinqin.db"))
	last := db.Migrations()[len(db.Migrations())-1]
	sqlDB.Exec(`DELETE FROM schema_migrations WHERE version = ?`, last)
	sqlDB.Close()
	code, out, err := runDoctor(t, "--data", data, "--fix")
	if err != nil || code != 0 || !strings.Contains(out, "not applied yet") {
		t.Fatalf("pending migration: code %d err %v\n%s", code, err, out)
	}
	sqlDB, _ = db.OpenReadOnly(filepath.Join(data, "qinqin.db"))
	defer sqlDB.Close()
	applied, _ := db.Applied(context.Background(), sqlDB)
	for _, v := range applied {
		if v == last {
			t.Error("doctor migrated the database")
		}
	}
}

func TestDoctorFixRebuildsPackagesAndRemovesOrphansOnlyOnRequest(t *testing.T) {
	data := doctorData(t)
	registerLanguages()
	sqlDB, err := db.OpenExisting(filepath.Join(data, "qinqin.db"))
	if err != nil {
		t.Fatal(err)
	}
	pk, err := pack.LoadPack(dbtest.DictPack(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := packs.Import(context.Background(), sqlDB, pk); err != nil {
		t.Fatal(err)
	}
	sqlDB.Close()
	orphan := filepath.Join(data, "books", "4242")
	os.MkdirAll(orphan, 0o755)

	_, out, _ := runDoctor(t, "--data", data, "--json")
	if !strings.Contains(out, `"rebuildPackages"`) {
		t.Fatalf("no rebuild asked:\n%s", out)
	}
	code, out, err := runDoctor(t, "--data", data, "--fix")
	if err != nil || code != 0 {
		t.Fatalf("--fix: code %d err %v\n%s", code, err, out)
	}
	if !strings.Contains(out, "rebuildPackages") || strings.Contains(out, "packages.state") {
		t.Logf("%s", out)
	}
	if _, err := os.Stat(filepath.Join(data, "packages", "lexicon.zh", "r1.qqpkg")); err != nil {
		t.Errorf("the package was not built: %v", err)
	}
	if _, err := os.Stat(orphan); err != nil {
		t.Fatal("--fix removed a user folder")
	}
	if _, _, err := runDoctor(t, "--data", data, "--remove-orphans"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(orphan); !errors.Is(err, os.ErrNotExist) {
		t.Error("--remove-orphans kept the folder")
	}
	ro, _ := db.OpenReadOnly(filepath.Join(data, "qinqin.db"))
	defer ro.Close()
	var repairs, removals int
	ro.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'health_repair' AND actor_name = 'cli'`).Scan(&repairs)
	ro.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'health_orphans_removed' AND actor_name = 'cli'`).Scan(&removals)
	if repairs < 1 || removals != 1 {
		t.Errorf("audit: %d repairs, %d removals", repairs, removals)
	}
}

func TestDoctorUsage(t *testing.T) {
	if _, _, err := runDoctor(t, "--bogus"); err == nil {
		t.Error("an unknown flag passed")
	}
	if _, _, err := runDoctor(t, "--json", "--quick", "extra"); !errors.Is(err, errUsage) {
		t.Errorf("an argument: %v", err)
	}
}

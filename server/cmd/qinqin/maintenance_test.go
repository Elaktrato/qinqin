package main

import (
	"bytes"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"qinqin/internal/db"
	"qinqin/internal/dbtest"
)

func maintenanceDataDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	dbtest.File(t, filepath.Join(dir, "qinqin.db"))
	return dir
}

func runMaintenance(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out, errOut bytes.Buffer
	now := func() time.Time { return time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC) }
	err := maintenanceCmd(args, &out, &errOut, func(string) string { return "" }, now)
	return out.String() + errOut.String(), err
}

func TestMaintenanceCommandOnStatusOff(t *testing.T) {
	dir := maintenanceDataDir(t)
	out, err := runMaintenance(t, "on", "--data", dir, "--message", "Updating to v0.10.0.", "--for", "90m")
	if err != nil {
		t.Fatalf("on: %v\n%s", err, out)
	}
	if !strings.Contains(out, "on") || !strings.Contains(out, "2026-12-02T11:30:00Z") {
		t.Fatalf("on printed %q", out)
	}
	out, err = runMaintenance(t, "status", "--data", dir)
	if err != nil || !strings.Contains(out, "Updating to v0.10.0.") || !strings.Contains(out, "2026-12-02T11:30:00Z") {
		t.Fatalf("status: %v %q", err, out)
	}
	out, err = runMaintenance(t, "off", "--data", dir)
	if err != nil || !strings.Contains(out, "off") {
		t.Fatalf("off: %v %q", err, out)
	}
	sqlDB, err := db.OpenReadOnly(filepath.Join(dir, "qinqin.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer sqlDB.Close()
	var got string
	if err := sqlDB.QueryRow(`SELECT group_concat(action || ':' || actor_name, ',') FROM (SELECT action, actor_name FROM auth_audit ORDER BY id)`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != "maintenance_started:cli,maintenance_ended:cli" {
		t.Fatalf("audit = %q", got)
	}
}

func TestMaintenanceCommandRefusesBadArguments(t *testing.T) {
	dir := maintenanceDataDir(t)
	for _, args := range [][]string{
		{},
		{"maybe", "--data", dir},
		{"on", "--data", dir, "--for", "90m", "--until", "2026-12-02T12:00:00Z"},
		{"on", "--data", dir, "--until", "tomorrow"},
		{"on", "--data", dir, "extra"},
	} {
		if _, err := runMaintenance(t, args...); !errors.Is(err, errUsage) {
			t.Errorf("%v: err = %v; want a usage error", args, err)
		}
	}
	// A message over the limit is refused and changes nothing.
	if _, err := runMaintenance(t, "on", "--data", dir, "--message", strings.Repeat("a", 501)); err == nil {
		t.Error("an over-long message was accepted")
	}
	if out, _ := runMaintenance(t, "status", "--data", dir); !strings.Contains(out, "off") {
		t.Errorf("status after a refused on: %q", out)
	}
}

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
)

func TestOffsiteFromEnv(t *testing.T) {
	sqlDB := dbtest.Open(t)
	data, nas := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(data, "backups"), 0o700)
	if _, err := sqlDB.Exec(`INSERT INTO offsite_backup_runs (kind, trigger, target, status, started_at) VALUES ('backup', 'schedule', 'local', 'running', 't')`); err != nil {
		t.Fatal(err)
	}
	run := func(env map[string]string) (string, []string) {
		var logs []string
		r := offsiteFromEnv(context.Background(), sqlDB, data, secretsFromEnv(func(string) string { return "" }), nil,
			func(k string) string { return env[k] }, func(f string, a ...any) { logs = append(logs, f) })
		return r.Store.LocalDir, logs
	}
	dir, logs := run(map[string]string{"QINQIN_BACKUP_LOCAL_DIR": nas})
	if dir != nas {
		t.Fatalf("local dir = %q", dir)
	}
	if !strings.Contains(strings.Join(logs, "\n"), "interrupted") {
		t.Fatalf("logs = %v", logs)
	}
	var status string
	sqlDB.QueryRow(`SELECT status FROM offsite_backup_runs`).Scan(&status)
	if status != "failed" {
		t.Fatalf("interrupted run = %s", status)
	}
	for _, bad := range []string{filepath.Join(data, "backups"), "relative", filepath.Join(nas, "missing")} {
		if dir, logs := run(map[string]string{"QINQIN_BACKUP_LOCAL_DIR": bad}); dir != "" || len(logs) != 1 || strings.Contains(logs[0], bad) {
			t.Errorf("%q: dir %q, logs %v", bad, dir, logs)
		}
	}
}

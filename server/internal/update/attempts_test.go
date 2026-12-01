package update

import (
	"context"
	"database/sql"
	"strings"
	"testing"
	"time"

	"qinqin/internal/dbtest"
)

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func newAttempt(actor int64) NewAttempt {
	return NewAttempt{ActorID: actor, Provider: KindPortainer, From: "0.9.0", Target: "0.10.0", Image: "ghcr.io/elaktrato/qinqin:latest",
		BackupAt: t0.Add(-10 * time.Minute), Nonce: "abc", Now: t0}
}

func auditActions(t *testing.T, db *sql.DB) string {
	t.Helper()
	rows, err := db.Query(`SELECT action || ' ' || detail FROM auth_audit ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var s string
		rows.Scan(&s)
		out = append(out, s)
	}
	return strings.Join(out, "\n")
}

func TestRecordAttemptAuditsAndLists(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	a, err := RecordAttempt(ctx, db, newAttempt(0))
	if err != nil {
		t.Fatal(err)
	}
	if a.State != AttemptRequested || a.From != "0.9.0" || a.Target != "0.10.0" || a.BackupAt == nil || a.BackupSkipped {
		t.Fatalf("attempt %+v", a)
	}
	if got := auditActions(t, db); got != `update_requested {"backupSkipped":false,"provider":"portainer","to":"0.10.0"}` {
		t.Errorf("audit %s", got)
	}
	if err := MarkSent(ctx, db, a.ID); err != nil {
		t.Fatal(err)
	}
	list, err := ListAttempts(ctx, db, 10)
	if err != nil || len(list) != 1 || list[0].State != AttemptSent {
		t.Fatalf("list %+v %v", list, err)
	}
}

func TestRunningAttempt(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	if r, err := RunningAttempt(ctx, db, t0); err != nil || r != nil {
		t.Fatalf("none: %+v %v", r, err)
	}
	a, _ := RecordAttempt(ctx, db, newAttempt(0))
	MarkSent(ctx, db, a.ID)
	if r, _ := RunningAttempt(ctx, db, t0.Add(9*time.Minute)); r == nil || r.ID != a.ID {
		t.Errorf("within the wait: %+v", r)
	}
	if r, _ := RunningAttempt(ctx, db, t0.Add(WaitLimit+time.Second)); r != nil {
		t.Errorf("after the wait: %+v", r)
	}
	MarkRejected(ctx, db, a.ID, FailUnauthorized, t0)
	if r, _ := RunningAttempt(ctx, db, t0); r != nil {
		t.Errorf("a rejected attempt runs: %+v", r)
	}
	list, _ := ListAttempts(ctx, db, 10)
	if list[0].State != AttemptRejected || list[0].Error != FailUnauthorized || list[0].FinishedAt == nil {
		t.Errorf("rejected %+v", list[0])
	}
	if !strings.Contains(auditActions(t, db), `update_failed {"reason":"unauthorized"}`) {
		t.Errorf("audit %s", auditActions(t, db))
	}
	// A late refusal never overwrites a settled attempt.
	MarkRejected(ctx, db, a.ID, FailRejected, t0)
	list, _ = ListAttempts(ctx, db, 10)
	if list[0].Error != FailUnauthorized {
		t.Errorf("overwritten: %+v", list[0])
	}
}

func TestSettleAttempts(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name    string
		running string
		after   time.Duration
		state   string
		result  string
		audit   string
	}{
		{"newer answers", "0.10.0", time.Minute, AttemptCompleted, "0.10.0", `update_completed {"to":"0.10.0"}`},
		{"still the same within the wait", "0.9.0", time.Minute, AttemptSent, "", ""},
		{"same after the wait", "0.9.0", WaitLimit + time.Minute, AttemptTimedOut, "", `update_failed {"reason":"timed_out"}`},
		{"older answers", "0.8.0", time.Minute, AttemptOlder, "0.8.0", `update_failed {"reason":"older"}`},
		{"an unreadable version", "dev", time.Minute, AttemptCompleted, "dev", `update_completed {"to":"dev"}`},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := dbtest.Open(t)
			a, _ := RecordAttempt(ctx, db, newAttempt(0))
			MarkSent(ctx, db, a.ID)
			if err := SettleAttempts(ctx, db, c.running, t0.Add(c.after)); err != nil {
				t.Fatal(err)
			}
			list, _ := ListAttempts(ctx, db, 10)
			if list[0].State != c.state || list[0].ResultVersion != c.result {
				t.Errorf("settled %+v", list[0])
			}
			audit := auditActions(t, db)
			if c.audit != "" && !strings.HasSuffix(audit, c.audit) {
				t.Errorf("audit %s", audit)
			}
			if c.audit == "" && strings.Contains(audit, "update_failed") {
				t.Errorf("audit %s", audit)
			}
		})
	}
}

func TestSettleTimesOutARequestThatNeverReturned(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	a, _ := RecordAttempt(ctx, db, newAttempt(0))
	SettleAttempts(ctx, db, "0.9.0", t0.Add(WaitLimit+time.Second))
	list, _ := ListAttempts(ctx, db, 10)
	if list[0].ID != a.ID || list[0].State != AttemptTimedOut {
		t.Errorf("%+v", list[0])
	}
}

func TestAttemptRetention(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	for i := 0; i < KeepAttempts+5; i++ {
		a, err := RecordAttempt(ctx, db, newAttempt(0))
		if err != nil {
			t.Fatal(err)
		}
		MarkRejected(ctx, db, a.ID, FailRejected, t0)
	}
	var n, minID int
	db.QueryRow(`SELECT COUNT(*), MIN(id) FROM update_attempts`).Scan(&n, &minID)
	if n != KeepAttempts || minID != 6 {
		t.Errorf("kept %d rows from id %d", n, minID)
	}
}

func TestSkippedBackupIsRecorded(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	na := newAttempt(0)
	na.BackupAt = time.Time{}
	na.BackupSkipped = true
	a, err := RecordAttempt(ctx, db, na)
	if err != nil || !a.BackupSkipped || a.BackupAt != nil {
		t.Fatalf("%+v %v", a, err)
	}
	if !strings.Contains(auditActions(t, db), `"backupSkipped":true`) {
		t.Errorf("audit %s", auditActions(t, db))
	}
}

func TestLastServerBackupCountsOnlyDatabaseBackups(t *testing.T) {
	ctx := context.Background()
	db := dbtest.Open(t)
	if at, err := LastServerBackup(ctx, db); err != nil || !at.IsZero() {
		t.Fatalf("none: %v %v", at, err)
	}
	db.Exec(`INSERT INTO auth_audit (at, action, detail) VALUES ('2026-11-01T10:00:00Z', 'server_backup_created', '{"count":4}')`)
	db.Exec(`INSERT INTO auth_audit (at, action, detail) VALUES ('2026-11-02T10:00:00Z', 'server_backup_created', '{"count":4,"db":true}')`)
	db.Exec(`INSERT INTO auth_audit (at, action, detail) VALUES ('2026-11-03T10:00:00Z', 'server_backup_created', '{"count":1,"db":false}')`)
	at, err := LastServerBackup(ctx, db)
	if err != nil || !at.Equal(time.Date(2026, 11, 2, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("newest database backup = %v, %v", at, err)
	}
}

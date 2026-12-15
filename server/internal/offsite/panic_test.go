package offsite

import (
	"context"
	"testing"

	"qinqin/internal/backup"
)

// A backup that panics is recorded as failed, not as a success, and the
// panic still reaches the caller's recovery (#596).
func TestPanickingBackupIsRecordedAsFailed(t *testing.T) {
	w := newWorld(t)
	w.key()
	w.store.LocalDir = t.TempDir()
	if _, err := w.store.Save(context.Background(), Input{Settings: Settings{Enabled: true, Target: TargetLocal, Frequency: "daily", Time: "03:00", TimeZone: "UTC", Keep: 7}}, 1); err != nil {
		t.Fatal(err)
	}
	w.runner.Meta = func(context.Context) backup.Meta { panic("meta exploded") }
	job, err := w.runner.Begin(context.Background(), KindBackup, TriggerSchedule, 0)
	if err != nil {
		t.Fatal(err)
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Error("the panic did not reach the caller")
			}
		}()
		_ = job.Backup(context.Background())
	}()
	r, err := w.store.Last(context.Background(), KindBackup, "")
	if err != nil || r == nil {
		t.Fatalf("last run = %v, %v", r, err)
	}
	if r.Status == StatusOK {
		t.Fatalf("a panicking backup was recorded as %q", r.Status)
	}
	if _, err := w.runner.Begin(context.Background(), KindBackup, TriggerManual, 1); err != nil {
		t.Fatalf("the runner stayed busy after the panic: %v", err)
	}
}

// A panic inside Begin frees the runner again before it goes on (#596).
func TestPanicInBeginFreesTheRunner(t *testing.T) {
	w := newWorld(t)
	w.key()
	w.store.LocalDir = t.TempDir()
	if _, err := w.store.Save(context.Background(), Input{Settings: Settings{Enabled: true, Target: TargetLocal, Frequency: "daily", Time: "03:00", TimeZone: "UTC", Keep: 7}}, 1); err != nil {
		t.Fatal(err)
	}
	w.runner.Exclusive = func() (func(), bool) { panic("slot exploded") }
	func() {
		defer func() {
			if recover() == nil {
				t.Error("the panic did not reach the caller")
			}
		}()
		_, _ = w.runner.Begin(context.Background(), KindBackup, TriggerManual, 1)
	}()
	w.runner.Exclusive = nil
	job, err := w.runner.Begin(context.Background(), KindBackup, TriggerManual, 1)
	if err != nil {
		t.Fatalf("the runner stayed busy after the panic: %v", err)
	}
	job.Abandon()
}

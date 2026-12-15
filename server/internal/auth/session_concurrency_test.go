package auth

import (
	"context"
	"sync"
	"testing"

	"qinqin/internal/dbx"
)

// Sign-ins succeed while other requests write. NewSession reads the password
// policy before it inserts the session; begun as a deferred transaction, that
// read took a WAL snapshot and the insert failed at once with SQLITE_BUSY(_SNAPSHOT)
// whenever another connection committed in between, a 500 for the sign-in.
// The database handle begins every write transaction with the write lock
// (db.Params), so they take turns instead. The counts are fixed, not a
// duration: before the change nearly every run of this size failed.
func TestNewSessionUnderConcurrentWrites(t *testing.T) {
	sqlDB := openTest(t)
	uid := seedUser(t, sqlDB, "a")
	other := seedUser(t, sqlDB, "b")
	ctx := context.Background()

	const signers, signIns = 4, 50
	const writers, writes = 2, 100
	errs := make(chan error, signers*signIns+writers*writes)
	var wg sync.WaitGroup
	for range signers {
		wg.Go(func() {
			for range signIns {
				if _, err := NewSession(ctx, sqlDB, uid, LoginOptions{Device: "test"}); err != nil {
					errs <- err
				}
			}
		})
	}
	for range writers {
		wg.Go(func() {
			for range writes {
				tx, err := dbx.BeginWrite(ctx, sqlDB)
				if err != nil {
					errs <- err
					continue
				}
				if _, err := tx.ExecContext(ctx, `UPDATE users SET updated_at = 'w' WHERE id = ?`, other); err != nil {
					errs <- err
				}
				if err := tx.Commit(); err != nil {
					errs <- err
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	failed := 0
	for err := range errs {
		if failed == 0 {
			t.Errorf("first failure: %v", err)
		}
		failed++
	}
	if failed > 0 {
		t.Fatalf("%d of %d sign-ins and writes failed", failed, signers*signIns+writers*writes)
	}
	var n int
	if err := sqlDB.QueryRow(`SELECT COUNT(*) FROM sessions WHERE user_id = ?`, uid).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != signers*signIns {
		t.Fatalf("sessions = %d, want %d", n, signers*signIns)
	}
}

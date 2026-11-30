package auth

import (
	"context"
	"testing"
	"time"

	"qinqin/internal/db"
	"qinqin/internal/dbtest"
)

// A long write elsewhere (a pack import holds one write transaction for
// minutes) must not turn signed-in requests into errors: a session used
// within lastUsedEvery is read, not written, and a due touch that cannot
// get the write lock is skipped, not an error.
func TestAuthenticateWhileAnotherWriterHoldsTheLock(t *testing.T) {
	sqlDB, path := dbtest.OpenPath(t)
	uid := seedUser(t, sqlDB, "a")
	clock := setClock(t, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	tok, err := NewSession(context.Background(), sqlDB, uid, LoginOptions{})
	if err != nil {
		t.Fatal(err)
	}

	other, err := db.Open(path) // reopen: the importer's own connection
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	tx, err := other.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE users SET updated_at = 'locked' WHERE id = ?`, uid); err != nil {
		t.Fatal(err)
	}

	*clock = clock.Add(time.Minute) // fresh: no touch is due
	start := time.Now()
	if p, err := Authenticate(reqWith(tok), sqlDB); err != nil || p == nil {
		t.Fatalf("fresh session under a held write lock: p=%v err=%v, want valid", p, err)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("fresh session waited %v for the write lock, want no write", d)
	}

	*clock = clock.Add(lastUsedEvery + time.Minute) // a touch is due
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if p, err := Authenticate(reqWith(tok).WithContext(ctx), sqlDB); err != nil || p == nil {
		t.Fatalf("due touch under a held write lock: p=%v err=%v, want valid (the touch is skipped)", p, err)
	}
}

package auth_test

import (
	"context"
	"database/sql"
	"testing"

	"qinqin/internal/auth"
	"qinqin/internal/dbx"
)

// Creating a token holds SQLite's write lock from the start of its
// transaction. A workspace-bound token reads the workspace first; in a
// deferred transaction that read takes a WAL snapshot, and the INSERT then
// fails at once with SQLITE_BUSY when another connection writes or wrote in
// between: the busy timeout does not help a transaction that already reads.
// CI hit it while the offline dictionary build wrote its rows (#455).
func TestCreateTokenHoldsTheWriteLockFromTheStart(t *testing.T) {
	sqlDB, path, u1, _, ws1, _ := tokenDB(t)
	if _, err := sqlDB.Exec(`CREATE TABLE other_writes (n INTEGER)`); err != nil {
		t.Fatal(err)
	}
	other, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(0)&_pragma=journal_mode(WAL)") // reopen
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { other.Close() })

	begins, committedBetween := 0, 0
	restore := dbx.SetAfterBeginForTests(func(*sql.Tx) {
		begins++
		if _, err := other.Exec(`INSERT INTO other_writes VALUES (1)`); err == nil {
			committedBetween++
		}
	})
	defer restore()

	for _, ws := range []*int64{nil, &ws1} {
		before := begins
		if _, _, err := auth.CreateToken(context.Background(), sqlDB, u1, req("lock", "write", 30, ws)); err != nil {
			t.Errorf("workspace %v: %v", ws != nil, err)
		}
		if begins == before {
			t.Errorf("workspace %v: the transaction did not begin through dbx.BeginWrite", ws != nil)
		}
	}
	if committedBetween > 0 {
		t.Errorf("another connection committed inside %d of %d token transactions", committedBetween, begins)
	}
}

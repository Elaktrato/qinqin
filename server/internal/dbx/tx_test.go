package dbx_test

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"

	_ "modernc.org/sqlite"

	"qinqin/internal/dbx"
)

func migrated(t *testing.T) (*sql.DB, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "x.db")
	db, err := sql.Open("sqlite", path+"?_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for _, q := range []string{
		`CREATE TABLE schema_migrations (version TEXT PRIMARY KEY, updated_at TEXT NOT NULL)`,
		`CREATE TABLE t (v TEXT)`,
		`CREATE TABLE other_writes (n INTEGER)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	return db, path
}

// From BeginWrite on, another connection that does not wait for locks
// cannot write, even before the transaction wrote anything itself.
func TestBeginWriteHoldsTheWriteLockFromTheStart(t *testing.T) {
	db, path := migrated(t)
	ctx := context.Background()
	other, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(0)&_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()

	tx, err := dbx.BeginWrite(ctx, db)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	var n int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM t`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if _, err := other.Exec(`INSERT INTO other_writes VALUES (1)`); err == nil {
		t.Fatal("another connection wrote while the write transaction was open")
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO t VALUES ('a')`); err != nil {
		t.Fatalf("write after the read: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); !errors.Is(err, sql.ErrTxDone) {
		t.Fatalf("rollback after commit = %v, want sql.ErrTxDone", err)
	}
	if _, err := other.Exec(`INSERT INTO other_writes VALUES (1)`); err != nil {
		t.Fatalf("write after the commit: %v", err)
	}
	if err := db.QueryRow(`SELECT COUNT(*) FROM t`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("rows = %d, %v; want 1", n, err)
	}
}

func TestBeginWriteRunsTheTestHook(t *testing.T) {
	db, _ := migrated(t)
	calls := 0
	restore := dbx.SetAfterBeginForTests(func(*sql.Tx) { calls++ })
	tx, err := dbx.BeginWrite(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	tx.Rollback()
	restore()
	tx, err = dbx.BeginWrite(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	tx.Rollback()
	if calls != 1 {
		t.Fatalf("hook ran %d times, want 1", calls)
	}
}

// A fake driver whose ROLLBACK or COMMIT fails, to see what happens to the
// connection (#408: it may still hold the transaction and its lock).
type fakeDriver struct {
	failRollback, failCommit bool
	closed                   atomic.Int32
}

func (d *fakeDriver) Open(string) (driver.Conn, error) { return &fakeConn{d: d}, nil }

type fakeConn struct{ d *fakeDriver }

func (c *fakeConn) Prepare(string) (driver.Stmt, error) { return nil, errors.New("no prepare") }
func (c *fakeConn) Close() error                        { c.d.closed.Add(1); return nil }
func (c *fakeConn) Begin() (driver.Tx, error)           { return fakeTx{c.d}, nil }
func (c *fakeConn) ExecContext(context.Context, string, []driver.NamedValue) (driver.Result, error) {
	return driver.RowsAffected(0), nil
}

type fakeTx struct{ d *fakeDriver }

func (x fakeTx) Commit() error {
	if x.d.failCommit {
		return errors.New("commit failed")
	}
	return nil
}

func (x fakeTx) Rollback() error {
	if x.d.failRollback {
		return errors.New("rollback failed")
	}
	return nil
}

type fakeConnector struct{ d *fakeDriver }

func (k fakeConnector) Connect(context.Context) (driver.Conn, error) { return k.d.Open("") }
func (k fakeConnector) Driver() driver.Driver                        { return k.d }

func TestAFailedRollbackOrCommitDropsTheConnection(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		failRollback, failCommit bool
		commit                   bool
		wantClosed               int32
	}{
		{name: "rollback", wantClosed: 0},
		{name: "commit", commit: true, wantClosed: 0},
		{name: "failed rollback", failRollback: true, wantClosed: 1},
		{name: "failed commit", failCommit: true, commit: true, wantClosed: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := &fakeDriver{failRollback: tc.failRollback, failCommit: tc.failCommit}
			db := sql.OpenDB(fakeConnector{d})
			defer db.Close()
			tx, err := dbx.BeginWrite(context.Background(), db)
			if err != nil {
				t.Fatal(err)
			}
			if tc.commit {
				_ = tx.Commit()
			}
			_ = tx.Rollback()
			if got := d.closed.Load(); got != tc.wantClosed {
				t.Fatalf("closed connections = %d, want %d", got, tc.wantClosed)
			}
			if open := db.Stats().OpenConnections; open != 1-int(tc.wantClosed) {
				t.Fatalf("open connections = %d, want %d", open, 1-tc.wantClosed)
			}
		})
	}
}

package dbx

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"log"
	"testing"
)

// takeWriteLock is a write statement that changes no row: run first in a
// transaction it takes SQLite's write lock, as BEGIN IMMEDIATE does, while
// the transaction stays a *sql.Tx. On a handle from db.Open the BEGIN has
// taken the lock already (its DSN sets _txlock=immediate) and the statement
// is a no-op; it keeps BeginWrite's guarantee on any other handle.
// schema_migrations exists in every migrated database (the migrations create
// it before their first one).
const takeWriteLock = `UPDATE schema_migrations SET version = version WHERE 0`

// Tx is a write transaction begun by BeginWrite: a *sql.Tx on a connection
// of its own. Commit and Rollback also hand the connection back to the pool,
// except when they fail: SQLite may then still hold the transaction and its
// write lock on that connection, so it is logged and closed instead (#408).
// A deferred Rollback after a successful Commit does nothing.
type Tx struct {
	*sql.Tx
	conn     *sql.Conn
	released bool
}

// BeginWrite begins a transaction that holds SQLite's write lock from the
// start. A deferred transaction that reads first takes a WAL snapshot; its
// first write then fails at once with SQLITE_BUSY(_SNAPSHOT) when another
// connection committed in between, and the busy timeout does not help.
// With the lock taken first, the other writer waits instead, or this one
// waits (busy_timeout) for it (#411).
//
// A handle from db.Open begins every transaction that is not read-only with
// BEGIN IMMEDIATE (db.Params), so a plain BeginTx(ctx, nil) on it holds the
// lock from the start as well. BeginWrite adds two things: the lock on any
// handle, whatever its DSN, and a connection that is closed instead of
// reused when Commit or Rollback fails (Tx). Write transactions that may run
// on another handle, such as the pack imports (docs/architecture/0008),
// begin here.
func BeginWrite(ctx context.Context, db *sql.DB) (*Tx, error) {
	conn, err := db.Conn(ctx)
	if err != nil {
		return nil, err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	t := &Tx{Tx: tx, conn: conn}
	if _, err := tx.ExecContext(ctx, takeWriteLock); err != nil {
		_ = t.Rollback()
		return nil, fmt.Errorf("take the write lock: %w", err)
	}
	if afterBegin != nil {
		afterBegin(tx)
	}
	return t, nil
}

// Commit commits the transaction and hands its connection back.
func (t *Tx) Commit() error {
	err := t.Tx.Commit()
	t.release("commit", err)
	return err
}

// Rollback rolls the transaction back and hands its connection back. After
// Commit it returns sql.ErrTxDone and does nothing else.
func (t *Tx) Rollback() error {
	err := t.Tx.Rollback()
	t.release("rollback", err)
	return err
}

// release hands the connection back once; after a failed commit or
// rollback it drops the connection from the pool instead.
func (t *Tx) release(op string, err error) {
	if t.released {
		return
	}
	t.released = true
	if err != nil && !errors.Is(err, sql.ErrTxDone) {
		// A cancelled request's transaction is rolled back by database/sql
		// itself; only the other failures are news.
		if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
			log.Printf("dbx: write transaction: %s: %v (the connection is closed)", op, err)
		}
		// Raw returning driver.ErrBadConn makes the pool close the
		// connection rather than reuse it.
		_ = t.conn.Raw(func(any) error { return driver.ErrBadConn })
	}
	_ = t.conn.Close()
}

// afterBegin, if set, runs right after BeginWrite took the lock (a test
// hook).
var afterBegin func(*sql.Tx)

// SetAfterBeginForTests has fn run right after every BeginWrite took the
// lock, until the returned restore is called. It panics outside a test
// binary.
func SetAfterBeginForTests(fn func(*sql.Tx)) (restore func()) {
	if !testing.Testing() {
		panic("dbx: SetAfterBeginForTests outside a test binary")
	}
	prev := afterBegin
	afterBegin = fn
	return func() { afterBegin = prev }
}

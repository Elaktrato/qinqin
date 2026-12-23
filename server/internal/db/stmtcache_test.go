package db

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func cachedTestDB(t testing.TB) *sql.DB {
	t.Helper()
	sqlDB, err := openCached(filepath.Join(t.TempDir(), "t.db") + "?" + Params("FULL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { sqlDB.Close() })
	if _, err := sqlDB.Exec(`CREATE TABLE t (id INTEGER PRIMARY KEY, v TEXT)`); err != nil {
		t.Fatal(err)
	}
	return sqlDB
}

// cacheOf runs f on one connection of sqlDB with its cache.
func cacheOf(t *testing.T, sqlDB *sql.DB, f func(conn *sql.Conn, c *cachedConn)) {
	t.Helper()
	conn, err := sqlDB.Conn(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var c *cachedConn
	if err := conn.Raw(func(dc any) error { c = dc.(*cachedConn); return nil }); err != nil {
		t.Fatal(err)
	}
	f(conn, c)
}

// warm runs q once and drops its rows, so its next run keeps the
// statement (a statement is kept on its second run).
func warm(t *testing.T, conn *sql.Conn, q string, args ...any) {
	t.Helper()
	r, err := conn.QueryContext(context.Background(), q, args...)
	if err != nil {
		t.Fatal(err)
	}
	r.Close()
}

func TestCacheableStatements(t *testing.T) {
	for q, want := range map[string]bool{
		"SELECT 1": true, "  select v FROM t": true, "INSERT INTO t VALUES (1)": true, "update t SET v = 1": true,
		"DELETE FROM t": true, "REPLACE INTO t VALUES (1, 'a')": true, "WITH x AS (SELECT 1) SELECT * FROM x": true,
		"WITHOUT": false, "BEGIN": false, "PRAGMA user_version": false, "CREATE TABLE u (a)": false,
		"SELECT 1; SELECT 2": false, "SAVEPOINT a": false, "": false,
		"SELECT * FROM t WHERE id IN (" + strings.Repeat("?,", StmtCacheMaxParams-1) + "?)": true,
		"SELECT * FROM t WHERE id IN (" + strings.Repeat("?,", StmtCacheMaxParams) + "?)":   false,
	} {
		if got := cacheable(q); got != want {
			t.Errorf("cacheable(%q) = %v, want %v", q, got, want)
		}
	}
}

// A statement run twice is prepared once and gives the same answers with
// new arguments; scripts and schema changes are not kept.
func TestStatementsAreReused(t *testing.T) {
	sqlDB := cachedTestDB(t)
	cacheOf(t, sqlDB, func(conn *sql.Conn, c *cachedConn) {
		ctx := context.Background()
		for i := range 3 {
			if _, err := conn.ExecContext(ctx, `INSERT INTO t (id, v) VALUES (?, ?)`, i, fmt.Sprint("v", i)); err != nil {
				t.Fatal(err)
			}
		}
		for i := range 3 {
			var v string
			if err := conn.QueryRowContext(ctx, `SELECT v FROM t WHERE id = ?`, i).Scan(&v); err != nil || v != fmt.Sprint("v", i) {
				t.Fatalf("row %d = %q, %v", i, v, err)
			}
		}
		if _, err := conn.ExecContext(ctx, `CREATE TABLE u (a); INSERT INTO u VALUES (1)`); err != nil {
			t.Fatal(err)
		}
		if len(c.stmts) != 2 || c.order.Len() != 2 {
			t.Fatalf("%d cached statements, want 2 (the insert and the select)", len(c.stmts))
		}
		// Run again: the very same prepared statement serves the call.
		sel := c.stmts[`SELECT v FROM t WHERE id = ?`]
		var v string
		if err := conn.QueryRowContext(ctx, `SELECT v FROM t WHERE id = ?`, 2).Scan(&v); err != nil || v != "v2" {
			t.Fatalf("again: %q, %v", v, err)
		}
		if c.stmts[`SELECT v FROM t WHERE id = ?`] != sel || sel.busy {
			t.Fatal("the second run did not reuse the cached statement")
		}
	})
}

// A query of the same SQL while the first one's rows are still open gets a
// statement of its own: the open rows are not reset under the reader.
func TestNestedQueryOfTheSameSQL(t *testing.T) {
	sqlDB := cachedTestDB(t)
	cacheOf(t, sqlDB, func(conn *sql.Conn, c *cachedConn) {
		ctx := context.Background()
		for i := range 5 {
			if _, err := conn.ExecContext(ctx, `INSERT INTO t (id, v) VALUES (?, ?)`, i, "x"); err != nil {
				t.Fatal(err)
			}
		}
		const q = `SELECT id FROM t WHERE id >= ? ORDER BY id`
		warm(t, conn, q, 0)
		outer, err := conn.QueryContext(ctx, q, 0)
		if err != nil {
			t.Fatal(err)
		}
		if s := c.stmts[q]; s == nil || !s.busy {
			t.Fatalf("the outer query does not run on a kept statement: %+v", s)
		}
		var seen []int
		for outer.Next() {
			var id int
			if err := outer.Scan(&id); err != nil {
				t.Fatal(err)
			}
			seen = append(seen, id)
			// database/sql runs this on the same connection while outer is open.
			n := 0
			inner, err := conn.QueryContext(ctx, q, id)
			if err != nil {
				t.Fatal(err)
			}
			for inner.Next() {
				n++
			}
			inner.Close()
			if n != 5-id {
				t.Fatalf("inner query from %d saw %d rows", id, n)
			}
		}
		if err := outer.Err(); err != nil {
			t.Fatal(err)
		}
		outer.Close()
		if fmt.Sprint(seen) != "[0 1 2 3 4]" {
			t.Fatalf("outer rows = %v", seen)
		}
		if s := c.stmts[q]; s == nil || s.busy {
			t.Fatalf("after the rows closed: %+v, want a free cached statement", s)
		}
	})
}

// The cache keeps at most StmtCacheSize statements, dropping the least
// recently used, and a statement evicted while its rows are open keeps
// serving them (they step and scan after the eviction) and is closed when
// they close.
func TestCacheIsBounded(t *testing.T) {
	sqlDB := cachedTestDB(t)
	cacheOf(t, sqlDB, func(conn *sql.Conn, c *cachedConn) {
		ctx := context.Background()
		for i := range 5 {
			if _, err := conn.ExecContext(ctx, `INSERT INTO t (id, v) VALUES (?, ?)`, i, fmt.Sprint("v", i)); err != nil {
				t.Fatal(err)
			}
		}
		const q = `SELECT id, v FROM t ORDER BY id`
		warm(t, conn, q)
		open, err := conn.QueryContext(ctx, q)
		if err != nil {
			t.Fatal(err)
		}
		first := c.stmts[q]
		readRow := func(want int) {
			t.Helper()
			if !open.Next() {
				t.Fatalf("row %d missing: %v", want, open.Err())
			}
			var id int
			var v string
			if err := open.Scan(&id, &v); err != nil || id != want || v != fmt.Sprint("v", want) {
				t.Fatalf("row %d = %d %q, %v", want, id, v, err)
			}
		}
		readRow(0)
		for i := 1; i <= StmtCacheSize+10; i++ {
			for range 2 { // kept on the second run
				var n int
				if err := conn.QueryRowContext(ctx, fmt.Sprintf(`SELECT %d AS n`, i)).Scan(&n); err != nil || n != i {
					t.Fatalf("%d: %d, %v", i, n, err)
				}
			}
		}
		if len(c.stmts) != StmtCacheSize || c.order.Len() != StmtCacheSize {
			t.Fatalf("%d cached, want %d", len(c.stmts), StmtCacheSize)
		}
		if !first.evicted || c.stmts[q] != nil {
			t.Fatal("the oldest statement was not evicted")
		}
		if first.closed {
			t.Fatal("the evicted statement was closed under its open rows")
		}
		for want := 1; want < 5; want++ {
			readRow(want) // each step runs on the evicted statement
		}
		open.Close()
		if first.busy {
			t.Fatal("the evicted statement is still busy after its rows closed")
		}
		if !first.closed {
			t.Fatal("the evicted statement was not closed after its rows closed")
		}
	})
}

// A statement that fails is dropped, and a table changed after a statement
// was cached is read correctly (SQLite prepares the statement again).
func TestFailuresAndSchemaChanges(t *testing.T) {
	sqlDB := cachedTestDB(t)
	cacheOf(t, sqlDB, func(conn *sql.Conn, c *cachedConn) {
		ctx := context.Background()
		const ins = `INSERT INTO t (id, v) VALUES (?, ?)`
		if _, err := conn.ExecContext(ctx, ins, 1, "a"); err != nil {
			t.Fatal(err)
		}
		if _, err := conn.ExecContext(ctx, ins, 1, "a"); err == nil {
			t.Fatal("a duplicate key did not fail")
		}
		if c.stmts[ins] != nil {
			t.Fatal("a failed statement stayed cached")
		}
		const sel = `SELECT * FROM t WHERE id = 1`
		cols := func() []string {
			r, err := conn.QueryContext(ctx, sel)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Close()
			cs, _ := r.Columns()
			return cs
		}
		if got := fmt.Sprint(cols()); got != "[id v]" {
			t.Fatalf("columns %s", got)
		}
		if _, err := conn.ExecContext(ctx, `ALTER TABLE t ADD COLUMN w TEXT`); err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprint(cols()); got != "[id v w]" {
			t.Fatalf("after ALTER TABLE: columns %s, want [id v w]", got)
		}
	})
}

// Many goroutines over the pool, in and out of transactions: every answer
// is right (run with -race).
func TestCacheUnderConcurrency(t *testing.T) {
	sqlDB := cachedTestDB(t)
	ctx := context.Background()
	for i := range 50 {
		if _, err := sqlDB.Exec(`INSERT INTO t (id, v) VALUES (?, ?)`, i, fmt.Sprint(i)); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	errs := make(chan error, 16)
	for g := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 200 {
				id := (g*7 + i) % 50
				if i%10 == 0 {
					tx, err := sqlDB.BeginTx(ctx, nil)
					if err != nil {
						errs <- err
						return
					}
					if _, err := tx.Exec(`UPDATE t SET v = ? WHERE id = ?`, fmt.Sprint(id), id); err != nil {
						tx.Rollback()
						errs <- err
						return
					}
					if err := tx.Commit(); err != nil {
						errs <- err
						return
					}
					continue
				}
				var v string
				if err := sqlDB.QueryRow(`SELECT v FROM t WHERE id = ?`, id).Scan(&v); err != nil || v != fmt.Sprint(id) {
					errs <- fmt.Errorf("row %d = %q, %v", id, v, err)
					return
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}

// Least recently used: a statement used again survives StmtCacheSize-1 new
// ones; the one not used again is the one dropped.
func TestCacheEvictsTheLeastRecentlyUsed(t *testing.T) {
	sqlDB := cachedTestDB(t)
	cacheOf(t, sqlDB, func(conn *sql.Conn, c *cachedConn) {
		ctx := context.Background()
		one := func(q string) {
			t.Helper()
			for range 2 { // kept on the second run
				var n int
				if err := conn.QueryRowContext(ctx, q).Scan(&n); err != nil {
					t.Fatal(err)
				}
			}
		}
		one(`SELECT 1 AS hot`)
		one(`SELECT 2 AS cold`)
		for i := range StmtCacheSize - 2 {
			if i == 10 {
				one(`SELECT 1 AS hot`) // used again: now among the most recent
			}
			one(fmt.Sprintf(`SELECT %d AS n`, 100+i))
		}
		one(`SELECT 3 AS newest`) // one over the bound: the least recently used goes
		if c.stmts[`SELECT 1 AS hot`] == nil {
			t.Error("the statement used again was evicted")
		}
		if c.stmts[`SELECT 2 AS cold`] != nil {
			t.Error("the least recently used statement was kept")
		}
	})
}

// Closing a connection closes every statement it kept.
func TestConnectionCloseClosesItsStatements(t *testing.T) {
	sqlDB := cachedTestDB(t)
	var kept []*cachedStmt
	cacheOf(t, sqlDB, func(conn *sql.Conn, c *cachedConn) {
		ctx := context.Background()
		for i := range 3 {
			for range 2 { // kept on the second run
				var n int
				if err := conn.QueryRowContext(ctx, fmt.Sprintf(`SELECT %d`, i)).Scan(&n); err != nil {
					t.Fatal(err)
				}
			}
		}
		for _, s := range c.stmts {
			kept = append(kept, s)
		}
		// Make database/sql drop this connection when it is returned.
		_ = conn.Raw(func(any) error { return driver.ErrBadConn })
	})
	if len(kept) != 3 {
		t.Fatalf("%d statements kept, want 3", len(kept))
	}
	for _, s := range kept {
		if !s.closed {
			t.Errorf("statement %q still open after its connection closed", s.sql)
		}
	}
}

// A query that fails, at once or while its rows are read, frees its
// statement and drops it from the cache.
func TestFailingQueriesFreeTheirStatement(t *testing.T) {
	sqlDB := cachedTestDB(t)
	cacheOf(t, sqlDB, func(conn *sql.Conn, c *cachedConn) {
		ctx := context.Background()
		// Fails on its first step: json_extract of text that is not JSON.
		const bad = `SELECT json_extract(?, '$.a')`
		warm(t, conn, bad, `{"a":0}`)
		if _, err := conn.QueryContext(ctx, bad, "not json"); err == nil {
			t.Fatal("the query did not fail")
		}
		if c.stmts[bad] != nil {
			t.Fatal("the failed query's statement stayed cached")
		}
		var a any
		if err := conn.QueryRowContext(ctx, bad, `{"a":1}`).Scan(&a); err != nil || fmt.Sprint(a) != "1" {
			t.Fatalf("the same SQL afterwards: %v, %v", a, err)
		}
		// Fails on a later row: the newest row is JSON, the one before not.
		if _, err := conn.ExecContext(ctx, `INSERT INTO t (id, v) VALUES (1, 'not json'), (2, '{"a":2}')`); err != nil {
			t.Fatal(err)
		}
		const q = `SELECT json_extract(v, '$.a') FROM t ORDER BY id DESC`
		warm(t, conn, q) // its first row reads; its rows are dropped before the bad one
		r, err := conn.QueryContext(ctx, q)
		if err != nil {
			t.Fatalf("the first row should read: %v", err)
		}
		s := c.stmts[q]
		if s == nil {
			t.Fatal("the query does not run on a kept statement")
		}
		for r.Next() {
		}
		if r.Err() == nil {
			t.Fatal("the read did not fail on the second row")
		}
		r.Close()
		if s == nil || s.busy || !s.closed || c.stmts[q] != nil {
			t.Fatalf("after a failed read: %+v, want it closed and out of the cache", s)
		}
		var n int
		if err := conn.QueryRowContext(ctx, `SELECT COUNT(*) FROM t`).Scan(&n); err != nil || n != 2 {
			t.Fatalf("the connection after a failed query: %d, %v", n, err)
		}
	})
}

// A statement is kept only on its second run: SQL texts run once, such as
// those carrying a viewer's id in their text, never push a kept statement
// out, and the memory of texts run once is bounded.
func TestStatementsAreKeptOnTheirSecondRun(t *testing.T) {
	sqlDB := cachedTestDB(t)
	cacheOf(t, sqlDB, func(conn *sql.Conn, c *cachedConn) {
		const hot = `SELECT COUNT(*) FROM t`
		warm(t, conn, hot)
		if c.stmts[hot] != nil {
			t.Fatal("kept on its first run")
		}
		warm(t, conn, hot)
		if c.stmts[hot] == nil {
			t.Fatal("not kept on its second run")
		}
		for i := range 2 * stmtSeenSize {
			warm(t, conn, fmt.Sprintf(`SELECT %d AS once`, i))
		}
		if len(c.stmts) != 1 || c.stmts[hot] == nil {
			t.Fatalf("%d statements kept after one-off texts, want only the hot one", len(c.stmts))
		}
		if len(c.seen) != stmtSeenSize || c.seenOrder.Len() != stmtSeenSize {
			t.Fatalf("%d texts remembered, want %d", len(c.seen), stmtSeenSize)
		}
		// The oldest one-off texts were forgotten: a rerun is a first run again.
		warm(t, conn, `SELECT 0 AS once`)
		if c.stmts[`SELECT 0 AS once`] != nil {
			t.Fatal("a forgotten text was kept on its next run")
		}
	})
}

// A kept statement interrupted by its context is freed, and the same SQL
// runs correctly afterwards on the same connection.
func TestCancelledQueriesFreeTheirStatement(t *testing.T) {
	sqlDB := cachedTestDB(t)
	cacheOf(t, sqlDB, func(conn *sql.Conn, c *cachedConn) {
		bg := context.Background()
		// The cancelled run asks for more rows than it can read, so it ends
		// only through the cancel: a bounded query could reach its last row
		// before database/sql notices the cancel and end without an error.
		const q = `WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < ?) SELECT i FROM n`
		warm(t, conn, q, 5000)
		ctx, cancel := context.WithCancel(bg)
		r, err := conn.QueryContext(ctx, q, int64(1)<<62)
		if err != nil {
			t.Fatal(err)
		}
		if c.stmts[q] == nil {
			t.Fatal("the query does not run on a kept statement")
		}
		if !r.Next() {
			t.Fatalf("no first row: %v", r.Err())
		}
		cancel()
		for r.Next() {
		}
		r.Close()
		if !errorsIs(r.Err(), context.Canceled) {
			t.Fatalf("the read after cancel: %v, want context.Canceled", r.Err())
		}
		// Closing the rows resets the statement, so it may stay kept, but
		// never busy.
		if s := c.stmts[q]; s != nil && s.busy {
			t.Fatal("the cancelled query's statement is still busy")
		}
		var n, sum int
		r, err = conn.QueryContext(bg, q, 5000)
		if err != nil {
			t.Fatal(err)
		}
		for r.Next() {
			var id int
			if err := r.Scan(&id); err != nil {
				t.Fatal(err)
			}
			n++
			sum += id
		}
		if err := r.Close(); err != nil || r.Err() != nil || n != 5000 || sum != 5000*5001/2 {
			t.Fatalf("the same SQL afterwards: %d rows, sum %d, %v", n, sum, r.Err())
		}

		if _, err := conn.ExecContext(bg, `INSERT INTO t (id, v) VALUES (1, 'x')`); err != nil {
			t.Fatal(err)
		}
		const upd = `UPDATE t SET v = ? WHERE id = 1`
		warm(t, conn, upd, "y")
		expired, stop := context.WithDeadline(bg, time.Now().Add(-time.Second))
		defer stop()
		if _, err := conn.ExecContext(expired, upd, "z"); !errorsIs(err, context.DeadlineExceeded) {
			t.Fatalf("the update under an expired context: %v, want context.DeadlineExceeded", err)
		}
		var v string
		if _, err := conn.ExecContext(bg, upd, "w"); err != nil {
			t.Fatal(err)
		}
		if err := conn.QueryRowContext(bg, `SELECT v FROM t WHERE id = 1`).Scan(&v); err != nil || v != "w" {
			t.Fatalf("the update afterwards: %q, %v", v, err)
		}
	})
}

func errorsIs(err, target error) bool { return errors.Is(err, target) }

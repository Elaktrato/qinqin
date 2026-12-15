package db

import (
	"container/list"
	"context"
	"database/sql"
	"database/sql/driver"
	"reflect"
	"strings"

	"modernc.org/sqlite"
)

// StmtCacheSize is how many prepared statements each connection keeps
// (#585). SQLite parses and plans a statement on every prepare; a profile of
// GET /api/entries/{id} spent two thirds of its time there. Each connection
// keeps the statements it ran most recently, keyed by their SQL text, and
// runs them again with new arguments. A kept statement of the usual size
// holds about 3 to 15 KB of connection memory (more with more parameters),
// so with StmtCacheMaxParams a connection keeps at most about 2 MB more.
const StmtCacheSize = 128

// StmtCacheMaxParams: a statement with more parameters than this is not
// kept. Those are the IN lists and multi-row inserts built for a varying
// number of values: each length is its own SQL text, rarely run again, and
// a statement of hundreds of parameters holds 100 KB or more.
const StmtCacheMaxParams = 32

// stmtSeenSize is how many SQL texts run once a connection remembers. A
// statement is kept only on its second run within that window: some SQL
// carries a value in its text (the viewer's id in the dictionary
// conditions, pack.VisibleCondition), and kept on first sight each such
// text would push a shared hot statement out of the cache.
const stmtSeenSize = 4 * StmtCacheSize

// openCached opens dsn through the statement cache. The connections come
// from modernc's own connector, as sql.Open("sqlite", dsn) would make them.
func openCached(dsn string) (*sql.DB, error) {
	inner, err := sqlite.NewConnector(dsn)
	if err != nil {
		return nil, err
	}
	return sql.OpenDB(cachedConnector{inner}), nil
}

type cachedConnector struct{ inner driver.Connector }

func (k cachedConnector) Connect(ctx context.Context) (driver.Conn, error) {
	c, err := k.inner.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return newCachedConn(c.(sqliteConn)), nil
}

func (k cachedConnector) Driver() driver.Driver { return k.inner.Driver() }

// sqliteConn is what the modernc connection implements and the cache
// forwards.
type sqliteConn interface {
	driver.Conn
	driver.ConnBeginTx
	driver.ConnPrepareContext
	driver.ExecerContext
	driver.QueryerContext
	driver.Pinger
	driver.SessionResetter
	driver.Validator
}

type sqliteStmt interface {
	driver.Stmt
	driver.StmtExecContext
	driver.StmtQueryContext
}

// cachedConn is one connection with its statements. database/sql uses a
// connection from one goroutine at a time (rows are closed under the same
// lock), so the cache needs no lock of its own.
type cachedConn struct {
	sqliteConn
	stmts map[string]*cachedStmt
	order *list.List // front: most recently used
	// seen holds SQL texts run once and not kept yet (oldest at the front
	// of seenOrder); a second run keeps the statement.
	seen      map[string]*list.Element
	seenOrder *list.List
}

type cachedStmt struct {
	sql  string
	st   sqliteStmt
	elem *list.Element
	// busy: open rows still read this statement; a second query of the same
	// SQL meanwhile prepares its own statement.
	busy bool
	// evicted: dropped from the cache while busy; closed when its rows close.
	evicted bool
	closed  bool
}

func (s *cachedStmt) close() {
	if !s.closed {
		s.closed = true
		s.st.Close()
	}
}

func newCachedConn(inner sqliteConn) *cachedConn {
	return &cachedConn{sqliteConn: inner, stmts: map[string]*cachedStmt{}, order: list.New(),
		seen: map[string]*list.Element{}, seenOrder: list.New()}
}

// cacheable is a single statement that reads or writes rows with at most
// StmtCacheMaxParams parameters (counted as question marks, which may
// overcount one inside a string literal: such a statement is then only not
// kept). Scripts (more than one statement), transaction control, PRAGMA,
// ATTACH and schema changes run as before, prepared once per call.
func cacheable(q string) bool {
	if strings.Contains(q, ";") || strings.Count(q, "?") > StmtCacheMaxParams {
		return false
	}
	t := strings.TrimLeft(q, " \t\r\n")
	if len(t) < 6 {
		return false
	}
	switch strings.ToUpper(t[:6]) {
	case "SELECT", "INSERT", "UPDATE", "DELETE", "REPLAC":
		return true
	}
	return len(t) >= 4 && strings.EqualFold(t[:4], "WITH") && (t[4] == ' ' || t[4] == '\n' || t[4] == '\t' || t[4] == '\r')
}

// acquire returns the cached statement of q, preparing it on its second
// run, or nil when q is not cached (yet) or its statement is busy.
func (c *cachedConn) acquire(ctx context.Context, q string) (*cachedStmt, error) {
	if !cacheable(q) {
		return nil, nil
	}
	if s := c.stmts[q]; s != nil {
		if s.busy {
			return nil, nil
		}
		c.order.MoveToFront(s.elem)
		s.busy = true
		return s, nil
	}
	if !c.admit(q) {
		return nil, nil
	}
	st, err := c.sqliteConn.PrepareContext(ctx, q)
	if err != nil {
		return nil, err
	}
	s := &cachedStmt{sql: q, st: st.(sqliteStmt), busy: true}
	s.elem = c.order.PushFront(s)
	c.stmts[q] = s
	for c.order.Len() > StmtCacheSize {
		c.evict(c.order.Back().Value.(*cachedStmt))
	}
	return s, nil
}

// admit reports whether q ran recently (keep it now), and otherwise
// remembers that it ran.
func (c *cachedConn) admit(q string) bool {
	if e, ok := c.seen[q]; ok {
		c.seenOrder.Remove(e)
		delete(c.seen, q)
		return true
	}
	c.seen[q] = c.seenOrder.PushBack(q)
	for c.seenOrder.Len() > stmtSeenSize {
		old := c.seenOrder.Remove(c.seenOrder.Front()).(string)
		delete(c.seen, old)
	}
	return false
}

// release ends a use of s. A statement that failed is dropped, so a broken
// statement is never run again from the cache.
func (c *cachedConn) release(s *cachedStmt, failed bool) {
	s.busy = false
	if s.evicted {
		s.close()
		return
	}
	if failed {
		c.evict(s)
	}
}

func (c *cachedConn) evict(s *cachedStmt) {
	if s.evicted {
		return
	}
	s.evicted = true
	c.order.Remove(s.elem)
	delete(c.stmts, s.sql)
	if !s.busy {
		s.close()
	}
}

func (c *cachedConn) ExecContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	s, err := c.acquire(ctx, q)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return c.sqliteConn.ExecContext(ctx, q, args)
	}
	res, err := s.st.ExecContext(ctx, args)
	c.release(s, err != nil)
	return res, err
}

func (c *cachedConn) QueryContext(ctx context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	s, err := c.acquire(ctx, q)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return c.sqliteConn.QueryContext(ctx, q, args)
	}
	r, err := s.st.QueryContext(ctx, args)
	if err != nil {
		c.release(s, true)
		return nil, err
	}
	return &cachedRows{inner: r.(sqliteRows), c: c, s: s}, nil
}

// Close finalizes every cached statement, then closes the connection.
func (c *cachedConn) Close() error {
	for _, s := range c.stmts {
		s.evicted = true
		s.close()
	}
	c.stmts, c.order = map[string]*cachedStmt{}, list.New()
	return c.sqliteConn.Close()
}

// The deprecated forms database/sql still reaches through the interfaces.
func (c *cachedConn) Prepare(q string) (driver.Stmt, error) {
	return c.sqliteConn.PrepareContext(context.Background(), q)
}

func (c *cachedConn) Begin() (driver.Tx, error) {
	return c.sqliteConn.BeginTx(context.Background(), driver.TxOptions{})
}

// sqliteRows is what the modernc rows implement and cachedRows forwards.
type sqliteRows interface {
	driver.Rows
	driver.RowsColumnScanner
	driver.RowsColumnTypeDatabaseTypeName
	driver.RowsColumnTypeLength
	driver.RowsColumnTypeNullable
	driver.RowsColumnTypePrecisionScale
	driver.RowsColumnTypeScanType
}

// cachedRows are the rows of a cached statement: closing them resets the
// statement (the driver does) and frees it for the next query.
type cachedRows struct {
	inner  sqliteRows
	c      *cachedConn
	s      *cachedStmt
	closed bool
}

func (r *cachedRows) Close() error {
	err := r.inner.Close()
	if !r.closed {
		r.closed = true
		r.c.release(r.s, err != nil)
	}
	return err
}

func (r *cachedRows) Columns() []string              { return r.inner.Columns() }
func (r *cachedRows) Next(dest []driver.Value) error { return r.inner.Next(dest) }
func (r *cachedRows) NextRow() error                 { return r.inner.NextRow() }
func (r *cachedRows) ScanColumn(sc driver.ScanContext, i int, dest any) error {
	return r.inner.ScanColumn(sc, i, dest)
}
func (r *cachedRows) ColumnTypeDatabaseTypeName(i int) string {
	return r.inner.ColumnTypeDatabaseTypeName(i)
}
func (r *cachedRows) ColumnTypeLength(i int) (int64, bool)  { return r.inner.ColumnTypeLength(i) }
func (r *cachedRows) ColumnTypeNullable(i int) (bool, bool) { return r.inner.ColumnTypeNullable(i) }
func (r *cachedRows) ColumnTypePrecisionScale(i int) (int64, int64, bool) {
	return r.inner.ColumnTypePrecisionScale(i)
}
func (r *cachedRows) ColumnTypeScanType(i int) reflect.Type { return r.inner.ColumnTypeScanType(i) }

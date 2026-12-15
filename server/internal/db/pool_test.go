package db_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"sync"
	"testing"

	"qinqin/internal/db"
)

func openTB(tb testing.TB) (*sql.DB, string) {
	tb.Helper()
	path := filepath.Join(tb.TempDir(), "test.db")
	sqlDB, err := db.Open(path)
	if err != nil {
		tb.Fatalf("db.Open: %v", err)
	}
	tb.Cleanup(func() { sqlDB.Close() })
	return sqlDB, path
}

// A transaction begun with plain BeginTx holds the write lock from its
// first statement (BEGIN IMMEDIATE): another connection that does not wait
// cannot write while it is open, even though it has only read. A read-only
// transaction stays deferred and leaves writers alone.
func TestWriteTransactionsTakeTheLockAtBegin(t *testing.T) {
	sqlDB, path := openTB(t)
	ctx := context.Background()
	other, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(0)&_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	write := func() error {
		_, err := other.Exec(`INSERT INTO languages (code, name, updated_at) VALUES ('xx', 'x', 't') ON CONFLICT DO NOTHING`)
		return err
	}

	for _, tc := range []struct {
		name     string
		opts     *sql.TxOptions
		blocking bool
	}{
		{"default", nil, true},
		{"read-only", &sql.TxOptions{ReadOnly: true}, false},
	} {
		tx, err := sqlDB.BeginTx(ctx, tc.opts)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		var n int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM languages`).Scan(&n); err != nil {
			t.Fatalf("%s: read: %v", tc.name, err)
		}
		err = write()
		if tc.blocking && err == nil {
			t.Errorf("%s: another connection wrote while the transaction was open", tc.name)
		}
		if !tc.blocking && err != nil {
			t.Errorf("%s: another connection could not write: %v", tc.name, err)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatal(err)
		}
	}
	if err := write(); err != nil {
		t.Fatalf("write after both transactions ended: %v", err)
	}
}

// The pool keeps IdleConns connections after a burst instead of closing all
// but one (the idle limit migrating left behind) and opening them again.
func TestPoolKeepsIdleConnections(t *testing.T) {
	sqlDB, _ := openTB(t)
	ctx := context.Background()
	n := db.IdleConns()
	if n < 8 {
		t.Fatalf("IdleConns = %d, want at least 8", n)
	}
	burst := func() {
		conns := make([]*sql.Conn, n)
		for i := range conns {
			c, err := sqlDB.Conn(ctx)
			if err != nil {
				t.Fatal(err)
			}
			conns[i] = c
		}
		for _, c := range conns {
			c.Close()
		}
	}
	burst()
	opened := sqlDB.Stats().OpenConnections
	burst()
	st := sqlDB.Stats()
	if st.MaxIdleClosed != 0 || st.MaxIdleTimeClosed != 0 {
		t.Errorf("MaxIdleClosed = %d, MaxIdleTimeClosed = %d, want 0", st.MaxIdleClosed, st.MaxIdleTimeClosed)
	}
	if st.Idle != n || st.OpenConnections != opened {
		t.Errorf("idle %d, open %d after the second burst; want %d idle, still %d open", st.Idle, st.OpenConnections, n, opened)
	}
}

// BenchmarkParallelQuery measures a short indexed read from 2 goroutines per
// CPU, as parallel API requests issue them, with the idle limit migrating
// left (1, before #411's pool change), database/sql's default (2) and
// IdleConns. Each op also reports how many connections the pool closed and
// so had to open again.
//
//	go test ./internal/db -run '^$' -bench ParallelQuery -count 5
func BenchmarkParallelQuery(b *testing.B) {
	for _, tc := range []struct {
		name string
		idle int
	}{{"idle=1", 1}, {"idle=2", 2}, {"idle=IdleConns", db.IdleConns()}} {
		b.Run(tc.name, func(b *testing.B) {
			sqlDB, _ := openTB(b)
			sqlDB.SetMaxIdleConns(tc.idle)
			if _, err := sqlDB.Exec(`INSERT INTO languages (code, name, updated_at) VALUES ('xx', 'x', 't')`); err != nil {
				b.Fatal(err)
			}
			ctx := context.Background()
			var once sync.Once
			before := sqlDB.Stats().MaxIdleClosed
			b.SetParallelism(2)
			b.ResetTimer()
			b.RunParallel(func(pb *testing.PB) {
				var name string
				for pb.Next() {
					if err := sqlDB.QueryRowContext(ctx, `SELECT name FROM languages WHERE code = ?`, "xx").Scan(&name); err != nil {
						once.Do(func() { b.Error(err) })
						return
					}
				}
			})
			b.StopTimer()
			b.ReportMetric(float64(sqlDB.Stats().MaxIdleClosed-before)/float64(b.N), "closed/op")
		})
	}
}

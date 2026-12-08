package dbx_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"

	"qinqin/internal/dbx"
)

func insert(ctx context.Context, ex dbx.Execer, v string) error {
	_, err := ex.ExecContext(ctx, `INSERT INTO t (v) VALUES (?)`, v)
	return err
}

func count(ctx context.Context, q dbx.Querier) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM t`).Scan(&n)
	return n, err
}

func values(ctx context.Context, q dbx.Querier) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT v FROM t ORDER BY v`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// One store function serves a database, a transaction and a connection.
func TestHandlesServeTheSameFunctions(t *testing.T) {
	ctx := context.Background()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "x.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.ExecContext(ctx, `CREATE TABLE t (v TEXT)`); err != nil {
		t.Fatal(err)
	}

	if err := insert(ctx, db, "a"); err != nil {
		t.Fatalf("db: %v", err)
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := insert(ctx, tx, "b"); err != nil {
		t.Fatalf("tx: %v", err)
	}
	if n, err := count(ctx, tx); err != nil || n != 2 {
		t.Fatalf("tx count = %d, %v; want 2", n, err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := insert(ctx, conn, "c"); err != nil {
		t.Fatalf("conn: %v", err)
	}

	for name, q := range map[string]dbx.Querier{"db": db, "conn": conn} {
		got, err := values(ctx, q)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
			t.Fatalf("%s: values = %v, want [a b c]", name, got)
		}
	}
}

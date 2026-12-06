package dbx

import (
	"context"
	"database/sql"
)

// Querier is a handle that can read: *sql.DB, *sql.Tx and *sql.Conn all
// satisfy it.
type Querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Execer is a handle that can also write. *sql.DB, *sql.Tx and *sql.Conn all
// satisfy it.
type Execer interface {
	Querier
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// The three database/sql handles must keep satisfying both interfaces.
var (
	_ Execer = (*sql.DB)(nil)
	_ Execer = (*sql.Tx)(nil)
	_ Execer = (*sql.Conn)(nil)
)

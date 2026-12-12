package db

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"sort"
)

// Migrations lists the migration versions this binary carries, in order
// ("001_init", ...). qinqin doctor (#309) compares them with Applied.
func Migrations() []string {
	names, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		return nil
	}
	sort.Strings(names)
	out := make([]string, len(names))
	for i, n := range names {
		out[i] = versionOf(n)
	}
	return out
}

// Applied lists the migration versions recorded in the database, in order
// (none when it has no schema_migrations table).
func Applied(ctx context.Context, q interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}) ([]string, error) {
	rows, err := q.QueryContext(ctx, `SELECT version FROM schema_migrations ORDER BY version`)
	if err != nil {
		var n int
		if r, qerr := q.QueryContext(ctx, `SELECT COUNT(*) FROM sqlite_master WHERE name = 'schema_migrations'`); qerr == nil {
			if r.Next() {
				if serr := r.Scan(&n); serr != nil {
					n = -1 // unknown: the read error below is reported
				}
			}
			r.Close()
			if n == 0 {
				return nil, nil
			}
		}
		return nil, fmt.Errorf("read schema_migrations: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, fmt.Errorf("scan schema_migrations: %w", err)
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// OpenExisting opens an existing database for reading and writing WITHOUT
// applying migrations (the serving settings otherwise): qinqin doctor --fix
// repairs a database whose schema it has checked and must never migrate it,
// which only serve does. A missing file is an error, not a new database.
func OpenExisting(path string) (*sql.DB, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	u := url.URL{Scheme: "file", Path: abs}
	sqlDB, err := sql.Open("sqlite", u.String()+"?mode=rw&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)")
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	return sqlDB, nil
}

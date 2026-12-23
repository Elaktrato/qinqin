// Package db opens the qinqin SQLite database and applies embedded,
// ordered schema migrations.
package db

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Params is the DSN query of every read-write handle on the qinqin database
// (Open, OpenForSeed, OpenThrough, OpenExisting), with synchronous FULL or
// NORMAL. Each setting applies per pooled connection:
//
//   - busy_timeout(5000): a statement or BEGIN that finds the write lock taken
//     waits up to 5 s for it instead of failing at once with SQLITE_BUSY.
//   - journal_mode(WAL): readers keep reading while one connection (or
//     another process, such as qinqin seed) writes.
//   - _txlock=immediate: every transaction not begun read-only
//     (sql.TxOptions{ReadOnly: true}) starts with BEGIN IMMEDIATE, so it holds
//     the write lock from its first statement. A deferred transaction that
//     reads before it writes takes a WAL snapshot, and its first write then
//     fails at once with SQLITE_BUSY(_SNAPSHOT) when another connection
//     committed in between; busy_timeout cannot help it. With the lock taken
//     at BEGIN, the transaction waits there instead (#411). Read-only
//     transactions stay deferred and never wait for writers.
func Params(synchronous string) string {
	return "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(" + synchronous + ")&_txlock=immediate"
}

// IdleConns is how many idle connections a handle from Open keeps: at
// least 8, and 2 per usable CPU on bigger machines. The database/sql default
// of 2 closes every connection a burst of parallel requests opened beyond
// it, and the next burst opens them again; a new SQLite connection applies
// its pragmas and reads the schema, about 100 times the cost of a warm
// query. An idle connection costs its page cache (up to 2 MiB, filled only
// as it reads). The number of open connections stays unbounded, as before:
// a transaction that waits for the write lock holds a connection, and a cap
// would make the requests behind it wait for the pool as well.
func IdleConns() int {
	return max(8, 2*runtime.GOMAXPROCS(0))
}

// ConnIdleTime is how long a pooled connection may stay idle before the pool
// closes it, so the connections of a past burst do not stay open while the
// server is quiet.
const ConnIdleTime = 5 * time.Minute

// ConfigurePool sets the idle limits of every handle Open, OpenForSeed and
// OpenThrough return: IdleConns idle connections, each closed after
// ConnIdleTime unused. The handles of one-shot commands (OpenReadOnly,
// OpenExisting) keep database/sql's defaults.
func ConfigurePool(sqlDB *sql.DB) {
	sqlDB.SetMaxIdleConns(IdleConns())
	sqlDB.SetConnMaxIdleTime(ConnIdleTime)
}

// Open opens the SQLite database at path with synchronous=FULL, the
// durable default for serving: committed transactions survive an OS or
// power failure.
func Open(path string) (*sql.DB, error) {
	return open(path, "FULL")
}

// OpenForSeed opens the database like Open but with synchronous=NORMAL,
// the WAL bulk-import setting: no fsync per commit. Seeding is
// idempotent, so a crash costs a re-run, never corruption or stale
// user data. Only seed uses this.
func OpenForSeed(path string) (*sql.DB, error) {
	return open(path, "NORMAL")
}

// OpenThrough opens the database like Open but applies the migrations only
// up to and including version `last` (e.g. "037_access_tokens"). It exists
// for compatibility tests in other packages that must build a database the
// way an older release left it before the next migration runs; serving code
// always uses Open.
func OpenThrough(path, last string) (*sql.DB, error) {
	sqlDB, err := openCached(path + "?" + Params("FULL"))
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	if err := migrateThrough(sqlDB, last); err != nil {
		sqlDB.Close()
		return nil, err
	}
	ConfigurePool(sqlDB)
	return sqlDB, nil
}

// OpenReadOnly opens an existing database read-only and WITHOUT applying
// migrations, so a command such as `qinqin backup` can run beside the server
// (or against an older database) and never changes it. A missing file is an
// error, not a new database.
func OpenReadOnly(path string) (*sql.DB, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	// A URI: characters such as ? # % and spaces in the path must be escaped.
	u := url.URL{Scheme: "file", Path: abs}
	sqlDB, err := sql.Open("sqlite", u.String()+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	if err := sqlDB.Ping(); err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("open database %s read-only: %w", path, err)
	}
	return sqlDB, nil
}

func open(path, synchronous string) (*sql.DB, error) {
	// Through the statement cache (#585): each connection keeps the
	// statements it ran recently.
	sqlDB, err := openCached(path + "?" + Params(synchronous))
	if err != nil {
		return nil, fmt.Errorf("open database %s: %w", path, err)
	}
	if err := migrate(sqlDB); err != nil {
		sqlDB.Close()
		return nil, err
	}
	// After migrating: holding the pool to one connection there also
	// lowered its idle limit to one.
	ConfigurePool(sqlDB)
	return sqlDB, nil
}

// migrate applies each migrations/00N_*.sql file once, in filename order.
func migrate(sqlDB *sql.DB) error {
	return migrateThrough(sqlDB, "")
}

// migrateThrough applies the pending migrations up to and including
// version last ("" for all), so tests can populate a database at an
// older schema before the next migration runs.
//
// Each migration runs in one transaction on a pooled connection with
// SQLite's default foreign_keys=OFF (the DSN never enables it), which
// is what lets a migration rebuild a referenced table (create, copy,
// drop, rename) without the drop cascading into its children.
//
// Decision (#1): foreign keys stay declarative at runtime too. No path
// deletes users, and an orphaned session row is inert (the session
// lookup joins users); enabling the pragma would mean reworking every
// table-rebuilding migration.
func migrateThrough(sqlDB *sql.DB, last string) error {
	// secure_delete zeroes the pages a migration frees, so the plaintext
	// session tokens of the pre-032 table do not linger in the file. It is
	// per connection, so the pool is held to one connection while migrating
	// and the pragma is switched off again afterwards (a pack uninstall or an
	// import must not pay for it).
	sqlDB.SetMaxOpenConns(1)
	defer sqlDB.SetMaxOpenConns(0)
	if _, err := sqlDB.Exec(`PRAGMA secure_delete = ON`); err != nil {
		return fmt.Errorf("secure_delete on: %w", err)
	}
	// Left on when this fails: slower deletes, never weaker ones.
	defer func() { _, _ = sqlDB.Exec(`PRAGMA secure_delete = OFF`) }()
	if _, err := sqlDB.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		version TEXT PRIMARY KEY,
		updated_at TEXT NOT NULL
	)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	applied, err := appliedMigrations(sqlDB)
	if err != nil {
		return err
	}

	names, err := fs.Glob(migrationsFS, "migrations/*.sql")
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}
	sort.Strings(names)
	if err := refuseNewer(applied, names); err != nil {
		return err
	}

	for _, name := range names {
		version := versionOf(name)
		if last != "" && version > last {
			break
		}
		if applied[version] {
			continue
		}
		body, err := migrationsFS.ReadFile(name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		if err := applyMigration(sqlDB, version, body); err != nil {
			return err
		}
	}
	return nil
}

// ErrNewerSchema is the error Open and OpenForSeed wrap when the database
// holds a migration this binary does not carry: a newer qinqin migrated it.
// Migrations are one-way, so an older binary must not serve or seed such a
// database (it would write rows the newer schema reads differently); the way
// back is the backup made before the upgrade.
var ErrNewerSchema = errors.New("the database was migrated by a newer qinqin")

// refuseNewer returns ErrNewerSchema, naming the count and the last of them,
// when applied holds a version none of the embedded migration files has.
// It runs before any migration, so the database is left as it was.
func refuseNewer(applied map[string]bool, names []string) error {
	known := make(map[string]bool, len(names))
	for _, name := range names {
		known[versionOf(name)] = true
	}
	var newer []string
	for v := range applied {
		if !known[v] {
			newer = append(newer, v)
		}
	}
	if len(newer) == 0 {
		return nil
	}
	sort.Strings(newer)
	return fmt.Errorf("%w: it has %d migration(s) this binary does not know (up to %s); run that version again, or restore the backup made before the upgrade",
		ErrNewerSchema, len(newer), newer[len(newer)-1])
}

// appliedMigrations returns the set of migration versions already recorded.
func appliedMigrations(sqlDB *sql.DB) (map[string]bool, error) {
	rows, err := sqlDB.Query(`SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, fmt.Errorf("read schema_migrations: %w", err)
	}
	defer rows.Close()

	applied := map[string]bool{}
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, fmt.Errorf("scan schema_migrations: %w", err)
		}
		applied[version] = true
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scan schema_migrations: %w", err)
	}
	return applied, nil
}

// versionOf derives the migration version from its embedded file path:
// "migrations/001_init.sql" -> "001_init".
func versionOf(name string) string {
	return strings.TrimSuffix(strings.TrimPrefix(name, "migrations/"), ".sql")
}

// applyMigration runs one migration and records it in schema_migrations
// within a single transaction, so a failed migration is never recorded.
// The version's Go step (goSteps), if any, runs after its SQL in the same
// transaction.
func applyMigration(sqlDB *sql.DB, version string, body []byte) error {
	// Migrations run at startup, on the one connection the pool is held to.
	// They stay a plain transaction rather than dbx.BeginWrite: migration
	// code imports no live code (#171, TestMigrationCodeImportsNoLiveCode).
	ctx := context.Background()
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", version, err)
	}
	defer tx.Rollback()

	if stmt := strings.TrimSpace(string(body)); stmt != "" {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("apply migration %s: %w", version, err)
		}
	}
	if step := goSteps[version]; step != nil {
		if err := step(tx); err != nil {
			return fmt.Errorf("go step of migration %s: %w", version, err)
		}
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO schema_migrations (version, updated_at) VALUES (?, ?)`,
		version, time.Now().UTC().Format(time.RFC3339),
	); err != nil {
		return fmt.Errorf("record migration %s: %w", version, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %s: %w", version, err)
	}
	return nil
}

package doctor

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"qinqin/internal/db"
)

// walLimit is the WAL size above which a checkpoint is advised (a var:
// tests lower it).
var walLimit int64 = 256 << 20

// fkScanLimit bounds how many foreign key violations are read.
const fkScanLimit = 100000

func checkDatabase(ctx context.Context, env Env, r *Report) {
	pragma, name := "integrity_check", "integrity_check"
	if env.Mode == Quick {
		pragma, name = "quick_check", "quick_check"
	}
	check(r, CheckDBIntegrity, "The database passed SQLite's "+name+".", map[string]any{"pragma": name}, func(c *collector) error {
		msgs, err := pragmaLines(ctx, env, pragma)
		if err != nil {
			// A damaged page can stop the pragma itself: that is its answer.
			if !corrupt(err) {
				return err
			}
			msgs = []string{err.Error()}
		}
		if len(msgs) == 1 && msgs[0] == "ok" {
			return nil
		}
		first := ""
		if len(msgs) > 0 {
			first = short(msgs[0])
		}
		c.add("failed", Problem, map[string]any{"pragma": name, "count": len(msgs), "first": first},
			nil,
			"SQLite's %s found %d problem(s), the first: %s. Stop the server, keep a copy of the data directory and restore the last good backup.", name, len(msgs), first)
		return nil
	})

	check(r, CheckDBForeignKeys, "No row points at a missing row.", nil, func(c *collector) error {
		rows, err := env.DB.QueryContext(ctx, `PRAGMA foreign_key_check`)
		if err != nil {
			return err
		}
		defer rows.Close()
		per := map[string]int{}
		n := 0
		for rows.Next() && n < fkScanLimit {
			var table, parent string
			var rowid, fkid any
			if err := rows.Scan(&table, &rowid, &parent, &fkid); err != nil {
				return err
			}
			per[table+" → "+parent]++
			n++
		}
		if err := rows.Err(); err != nil {
			return err
		}
		keys := make([]string, 0, len(per))
		for k := range per {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			table, parent, _ := strings.Cut(k, " → ")
			c.add("violations", Warning, map[string]any{"table": table, "parent": parent, "count": per[k]}, nil,
				"%d row(s) of %s point at a missing row of %s. qinqin keeps foreign keys declarative; such rows are inert, and doctor never deletes them.", per[k], table, parent)
		}
		return nil
	})

	check(r, CheckDBMigrations, "", nil, func(c *collector) error {
		applied, err := db.Applied(ctx, env.DB)
		if err != nil {
			return err
		}
		binary := db.Migrations()
		var pending, newer []string
		for _, v := range binary {
			if !slices.Contains(applied, v) {
				pending = append(pending, v)
			}
		}
		for _, v := range applied {
			if !slices.Contains(binary, v) {
				newer = append(newer, v)
			}
		}
		last := ""
		if len(applied) > 0 {
			last = applied[len(applied)-1]
		}
		switch {
		case len(newer) > 0:
			c.add("newer", Problem, map[string]any{"count": len(newer), "version": last}, nil,
				"The database has %d migration(s) this binary does not know (up to %s): a newer qinqin wrote it. Run that version again, or restore a backup made for this one.", len(newer), last)
		case len(pending) > 0:
			c.add("pending", Warning, map[string]any{"count": len(pending), "version": last}, &Fix{Command: "qinqin serve"},
				"%d migration(s) of this binary are not applied yet (the database is at %s). Starting the server applies them.", len(pending), last)
		default:
			r.SchemaMatches = true
			c.add("ok", OK, map[string]any{"version": last}, nil, "The database is at %s, this binary's last migration.", last)
		}
		return nil
	})

	check(r, CheckDBWAL, "", nil, func(c *collector) error {
		st, err := os.Stat(filepath.Join(env.DataDir, "qinqin.db-wal"))
		var size int64
		if err == nil {
			size = st.Size()
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if size > walLimit {
			c.add("large", Warning, map[string]any{"bytes": size}, &Fix{Repair: RepairCheckpoint},
				"The write-ahead log is %s. A checkpoint writes it back into the database.", bytesText(size))
			return nil
		}
		c.add("ok", OK, map[string]any{"bytes": size}, nil, "The write-ahead log is %s.", bytesText(size))
		return nil
	})
}

// pragmaLines reads the rows of a check pragma.
func pragmaLines(ctx context.Context, env Env, pragma string) ([]string, error) {
	rows, err := env.DB.QueryContext(ctx, `PRAGMA `+pragma+`(20)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var msgs []string
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}

// corrupt reports SQLite's errors for a damaged file (SQLITE_CORRUPT,
// SQLITE_NOTADB).
func corrupt(err error) bool {
	m := err.Error()
	return strings.Contains(m, "malformed") || strings.Contains(m, "corrupt") || strings.Contains(m, "not a database")
}

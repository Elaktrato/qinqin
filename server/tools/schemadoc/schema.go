package main

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"qinqin/internal/db"
)

// object is one table, virtual table or view of the final schema.
type object struct {
	name    string
	kind    string // "table", "virtual" or "view"
	sql     string
	columns []column
	indexes []index
	trigs   []trigger
	created string // migration version that first had the object
	changed string // migration version that last changed it ("" = never after created)
}

type column struct {
	name, typ, dflt string
	notNull         bool
	pk              int // position in the primary key, 0 = not part of it
	generated       bool
	refs            []string // rendered references, filled from the foreign keys
}

type index struct {
	name    string
	unique  bool
	origin  string // "c" CREATE INDEX, "u" UNIQUE constraint, "pk" PRIMARY KEY
	columns []string
	sql     string // CREATE INDEX statement when it has an expression or a WHERE
}

type trigger struct {
	name, when string
}

type foreignKey struct {
	from, to         []string
	table            string
	onDelete, onUpdt string
}

// build replays the migrations one at a time into a new database under dir
// and returns the final schema, with the migration that created and last
// changed each object. Each migration's Go step runs too (db.OpenThrough
// applies the real migrator), so the result is the schema a server builds.
func build(dir string) ([]*object, []string, error) {
	path := filepath.Join(dir, "schema.db")
	versions := db.Migrations()
	if len(versions) == 0 {
		return nil, nil, fmt.Errorf("no embedded migrations")
	}
	created := map[string]string{}
	changed := map[string]string{}
	prev := map[string]string{}
	for _, v := range versions {
		sqlDB, err := db.OpenThrough(path, v)
		if err != nil {
			return nil, nil, err
		}
		sig, err := signatures(sqlDB)
		sqlDB.Close()
		if err != nil {
			return nil, nil, fmt.Errorf("after %s: %w", v, err)
		}
		for name, s := range sig {
			if _, ok := created[name]; !ok {
				created[name] = v
			} else if prev[name] != s {
				changed[name] = v
			}
		}
		prev = sig
	}
	sqlDB, err := db.OpenThrough(path, versions[len(versions)-1])
	if err != nil {
		return nil, nil, err
	}
	defer sqlDB.Close()
	objs, err := inspect(sqlDB)
	if err != nil {
		return nil, nil, err
	}
	for _, o := range objs {
		o.created = created[o.name]
		o.changed = changed[o.name]
	}
	return objs, versions, nil
}

// signatures maps every table and view to the text of its own definition and
// of the indexes and triggers on it, so a migration that alters any of them
// counts as a change.
func signatures(sqlDB *sql.DB) (map[string]string, error) {
	rows, err := sqlDB.Query(`SELECT tbl_name, type, name, COALESCE(sql, '') FROM sqlite_master
		WHERE name NOT LIKE 'sqlite_%' ORDER BY tbl_name, type, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var tbl, typ, name, text string
		if err := rows.Scan(&tbl, &typ, &name, &text); err != nil {
			return nil, err
		}
		out[tbl] += typ + " " + name + "\n" + text + "\n"
	}
	return out, rows.Err()
}

// inspect reads the final schema through SQLite's pragmas, sorted by name.
// FTS5 shadow tables are left out: they belong to their virtual table.
func inspect(sqlDB *sql.DB) ([]*object, error) {
	kinds := map[string]string{}
	rows, err := sqlDB.Query(`SELECT name, type FROM pragma_table_list WHERE schema = 'main'`)
	if err != nil {
		return nil, fmt.Errorf("table list: %w", err)
	}
	for rows.Next() {
		var name, typ string
		if err := rows.Scan(&name, &typ); err != nil {
			rows.Close()
			return nil, err
		}
		kinds[name] = typ
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	var objs []*object
	rows, err = sqlDB.Query(`SELECT name, type, COALESCE(sql, '') FROM sqlite_master
		WHERE type IN ('table', 'view') AND name NOT LIKE 'sqlite_%' ORDER BY name`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		o := &object{}
		if err := rows.Scan(&o.name, &o.kind, &o.sql); err != nil {
			rows.Close()
			return nil, err
		}
		switch kinds[o.name] {
		case "shadow":
			continue
		case "virtual":
			o.kind = "virtual"
		}
		objs = append(objs, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Every object's columns first: a foreign key without target columns
	// names the target's primary key.
	for _, o := range objs {
		if err := readColumns(sqlDB, o); err != nil {
			return nil, err
		}
	}
	for _, o := range objs {
		if o.kind != "table" {
			continue
		}
		if err := readIndexes(sqlDB, o); err != nil {
			return nil, err
		}
		if err := readForeignKeys(sqlDB, o, objs); err != nil {
			return nil, err
		}
	}
	if err := readTriggers(sqlDB, objs); err != nil {
		return nil, err
	}
	return objs, nil
}

func readColumns(sqlDB *sql.DB, o *object) error {
	rows, err := sqlDB.Query(`SELECT name, type, "notnull", COALESCE(dflt_value, ''), pk, hidden FROM pragma_table_xinfo(?) ORDER BY cid`, o.name)
	if err != nil {
		return fmt.Errorf("columns of %s: %w", o.name, err)
	}
	defer rows.Close()
	for rows.Next() {
		var c column
		var hidden int
		if err := rows.Scan(&c.name, &c.typ, &c.notNull, &c.dflt, &c.pk, &hidden); err != nil {
			return err
		}
		switch hidden {
		case 1: // a virtual table's hidden column
			continue
		case 2, 3:
			c.generated = true
		}
		o.columns = append(o.columns, c)
	}
	return rows.Err()
}

func readIndexes(sqlDB *sql.DB, o *object) error {
	rows, err := sqlDB.Query(`SELECT l.name, l."unique", l.origin, l.partial, COALESCE(m.sql, '')
		FROM pragma_index_list(?) AS l LEFT JOIN sqlite_master AS m ON m.type = 'index' AND m.name = l.name`, o.name)
	if err != nil {
		return fmt.Errorf("indexes of %s: %w", o.name, err)
	}
	var list []index
	var partial []bool
	for rows.Next() {
		var ix index
		var p bool
		if err := rows.Scan(&ix.name, &ix.unique, &ix.origin, &p, &ix.sql); err != nil {
			rows.Close()
			return err
		}
		list = append(list, ix)
		partial = append(partial, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	for i := range list {
		ix := &list[i]
		expr := false
		cols, err := sqlDB.Query(`SELECT cid, COALESCE(name, '') FROM pragma_index_info(?) ORDER BY seqno`, ix.name)
		if err != nil {
			return fmt.Errorf("index %s: %w", ix.name, err)
		}
		for cols.Next() {
			var cid int
			var name string
			if err := cols.Scan(&cid, &name); err != nil {
				cols.Close()
				return err
			}
			if cid == -2 {
				expr = true
			}
			ix.columns = append(ix.columns, name)
		}
		cols.Close()
		if err := cols.Err(); err != nil {
			return err
		}
		if !expr && !partial[i] {
			ix.sql = ""
		}
	}
	// A WITHOUT ROWID table's primary key and the rowid alias are no
	// separate index worth naming; the Key column already shows them.
	out := list[:0]
	for _, ix := range list {
		if ix.origin != "pk" {
			out = append(out, ix)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	o.indexes = out
	return nil
}

func readForeignKeys(sqlDB *sql.DB, o *object, objs []*object) error {
	rows, err := sqlDB.Query(`SELECT id, "table", "from", COALESCE("to", ''), on_update, on_delete FROM pragma_foreign_key_list(?) ORDER BY id, seq`, o.name)
	if err != nil {
		return fmt.Errorf("foreign keys of %s: %w", o.name, err)
	}
	defer rows.Close()
	byID := map[int]*foreignKey{}
	var ids []int
	for rows.Next() {
		var id int
		var table, from, to, onUpdate, onDelete string
		if err := rows.Scan(&id, &table, &from, &to, &onUpdate, &onDelete); err != nil {
			return err
		}
		fk := byID[id]
		if fk == nil {
			fk = &foreignKey{table: table, onDelete: onDelete, onUpdt: onUpdate}
			byID[id] = fk
			ids = append(ids, id)
		}
		fk.from = append(fk.from, from)
		fk.to = append(fk.to, to)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	known := map[string]*object{}
	for _, x := range objs {
		known[x.name] = x
	}
	for _, id := range ids {
		fk := byID[id]
		target := known[fk.table]
		for i, from := range fk.from {
			to := fk.to[i]
			if to == "" && target != nil {
				to = strings.Join(primaryKey(target), ", ")
			}
			ref := "→ " + fk.table
			if target != nil {
				ref = "→ [" + fk.table + "](#" + fk.table + ")"
			}
			if to != "" {
				ref += "." + to
			}
			if target == nil {
				ref += " (no such table)"
			}
			if len(fk.from) > 1 {
				ref += " (with " + strings.Join(fk.from, ", ") + ")"
			}
			for _, a := range [][2]string{{"delete", fk.onDelete}, {"update", fk.onUpdt}} {
				if a[1] != "" && a[1] != "NO ACTION" {
					ref += ", on " + a[0] + " " + strings.ToLower(a[1])
				}
			}
			for c := range o.columns {
				if o.columns[c].name == from {
					o.columns[c].refs = append(o.columns[c].refs, ref)
				}
			}
		}
	}
	for c := range o.columns {
		sort.Strings(o.columns[c].refs)
	}
	return nil
}

// primaryKey lists a table's primary key columns in key order.
func primaryKey(o *object) []string {
	var pk []column
	for _, c := range o.columns {
		if c.pk > 0 {
			pk = append(pk, c)
		}
	}
	sort.Slice(pk, func(i, j int) bool { return pk[i].pk < pk[j].pk })
	out := make([]string, len(pk))
	for i, c := range pk {
		out[i] = c.name
	}
	return out
}

var triggerHead = regexp.MustCompile(`(?is)^\s*CREATE\s+(?:TEMP\s+|TEMPORARY\s+)?TRIGGER\s+(?:IF\s+NOT\s+EXISTS\s+)?\S+\s+(.*?)\s+ON\s`)

func readTriggers(sqlDB *sql.DB, objs []*object) error {
	rows, err := sqlDB.Query(`SELECT name, tbl_name, COALESCE(sql, '') FROM sqlite_master WHERE type = 'trigger' ORDER BY name`)
	if err != nil {
		return err
	}
	defer rows.Close()
	known := map[string]*object{}
	for _, o := range objs {
		known[o.name] = o
	}
	for rows.Next() {
		var name, tbl, text string
		if err := rows.Scan(&name, &tbl, &text); err != nil {
			return err
		}
		when := ""
		if m := triggerHead.FindStringSubmatch(text); m != nil {
			when = strings.ToLower(collapse(m[1]))
		}
		if o := known[tbl]; o != nil {
			o.trigs = append(o.trigs, trigger{name: name, when: when})
		}
	}
	return rows.Err()
}

// collapse folds runs of white space (newlines, indentation) to one space.
func collapse(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

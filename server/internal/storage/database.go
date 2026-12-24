package storage

import (
	"cmp"
	"context"
	"database/sql"
	"math"
	"slices"
	"strings"

	"qinqin/internal/dbx"
	"qinqin/internal/pack"
)

// packKey names a pack by its type and manifest id.
type packKey struct{ Type, ID string }

// dbSizes is what the database's pages hold, and the owners' shares.
type dbSizes struct {
	pageBytes int64
	groups    []Group
	tables    []Table
	users     map[int64]Share
	search    map[int64]Share
	packs     map[packKey]Share
	packAudio map[packKey]Usage
	packFonts map[packKey]map[string]bool
}

func quote(name string) string { return `"` + strings.ReplaceAll(name, `"`, `""`) + `"` }

// hasColumn reports whether table has the column.
func hasColumn(ctx context.Context, db *sql.DB, table, column string) bool {
	var n int
	err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pragma_table_info(?) WHERE name = ?`, table, column).Scan(&n)
	return err == nil && n > 0
}

// installedPacks is every live pack of the registries, without sizes.
func installedPacks(ctx context.Context, db *sql.DB) (map[packKey]*Pack, error) {
	out := map[packKey]*Pack{}
	for _, d := range pack.All {
		local := "0"
		if d.LocalColumn {
			local = "local"
		}
		rows, err := db.QueryContext(ctx, `SELECT pack_id, name, version, `+local+` FROM `+quote(d.Registry)+` WHERE deleted_at IS NULL`)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			p := &Pack{Type: d.Type, Installed: true}
			if err := rows.Scan(&p.PackID, &p.Name, &p.Version, &p.Local); err != nil {
				rows.Close()
				return nil, err
			}
			out[packKey{p.Type, p.PackID}] = p
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// counts runs a query answering (key, rows) pairs.
func counts[K comparable](ctx context.Context, db dbx.Querier, q string) (map[K]int64, error) {
	rows, err := db.QueryContext(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[K]int64{}
	for rows.Next() {
		var k K
		var n int64
		if err := rows.Scan(&k, &n); err != nil {
			return nil, err
		}
		out[k] += n
	}
	return out, rows.Err()
}

// share is bytes times part of whole.
func share(bytes, part, whole int64) float64 {
	if whole <= 0 || part <= 0 {
		return 0
	}
	return float64(bytes) * float64(part) / float64(whole)
}

func measureDB(ctx context.Context, db *sql.DB, live map[packKey]*Pack) (*dbSizes, error) {
	out := &dbSizes{users: map[int64]Share{}, search: map[int64]Share{}, packs: map[packKey]Share{},
		packAudio: map[packKey]Usage{}, packFonts: map[packKey]map[string]bool{}}
	var pageSize, pageCount int64
	if err := db.QueryRowContext(ctx, `PRAGMA page_size`).Scan(&pageSize); err != nil {
		return nil, err
	}
	if err := db.QueryRowContext(ctx, `PRAGMA page_count`).Scan(&pageCount); err != nil {
		return nil, err
	}
	out.pageBytes = pageSize * pageCount

	// Every b-tree's table: an index counts for its table.
	owner := map[string]string{}
	var tables []string
	rows, err := db.QueryContext(ctx, `SELECT type, name, tbl_name FROM sqlite_schema WHERE type IN ('table', 'index')`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var typ, name, tbl string
		if err := rows.Scan(&typ, &name, &tbl); err != nil {
			rows.Close()
			return nil, err
		}
		owner[name] = tbl
		if typ == "table" {
			tables = append(tables, name)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	pages, err := counts[string](ctx, db, `SELECT name, pgsize FROM dbstat WHERE aggregate = TRUE`)
	if err != nil {
		return nil, err
	}
	tableBytes := map[string]int64{}
	for name, size := range pages {
		tbl := owner[name]
		if tbl == "" {
			tbl = name // sqlite_schema
		}
		tableBytes[tbl] += size
	}
	rowCount := map[string]int64{}
	for _, t := range tables {
		var n int64
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+quote(t)).Scan(&n); err == nil {
			rowCount[t] = n
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	cl := newClassifier()
	groupBytes := map[string]int64{}
	var used int64
	for t, b := range tableBytes {
		groupBytes[cl.group(t)] += b
		used += b
	}
	groupBytes[GroupFree] = max(out.pageBytes-used, 0)
	for _, g := range Groups {
		out.groups = append(out.groups, Group{ID: g, Bytes: groupBytes[g]})
	}
	for t, b := range tableBytes {
		out.tables = append(out.tables, Table{Name: t, Group: cl.group(t), Bytes: b, Rows: rowCount[t]})
	}
	slices.SortFunc(out.tables, func(a, b Table) int { return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.Name, b.Name)) })
	if len(out.tables) > LargestTables {
		out.tables = out.tables[:LargestTables]
	}

	// The users' shares: their rows of every user table; the search index by
	// the rows of its tables that name a user.
	userEst := map[int64]float64{}
	searchRows := map[int64]int64{}
	var searchTotal int64
	for _, t := range tables {
		switch {
		case strings.HasPrefix(t, searchPrefix):
			if !hasColumn(ctx, db, t, "user_id") {
				continue
			}
			per, err := counts[int64](ctx, db, `SELECT user_id, COUNT(*) FROM `+quote(t)+` WHERE user_id IS NOT NULL GROUP BY 1`)
			if err != nil {
				return nil, err
			}
			for id, n := range per {
				searchRows[id] += n
			}
			searchTotal += rowCount[t]
		case cl.ownedByUser(t):
			q := `SELECT user_id, COUNT(*) FROM ` + quote(t) + ` WHERE user_id IS NOT NULL GROUP BY 1`
			if t == usersTable {
				q = `SELECT id, 1 FROM users`
			}
			per, err := counts[int64](ctx, db, q)
			if err != nil {
				return nil, err
			}
			for id, n := range per {
				s := out.users[id]
				s.Rows += n
				out.users[id] = s
				userEst[id] += share(tableBytes[t], n, rowCount[t])
			}
		}
	}
	for id, e := range userEst {
		s := out.users[id]
		s.Bytes = int64(math.Round(e))
		out.users[id] = s
	}
	for id, n := range searchRows {
		out.search[id] = Share{Rows: n, Bytes: int64(math.Round(share(groupBytes[GroupSearchIndex], n, searchTotal)))}
	}

	// The packs' shares: their registry rows and the rows of their content tables.
	byID := map[string]map[int64]string{}
	packEst := map[packKey]float64{}
	addPack := func(k packKey, table string, n int64) {
		if _, ok := live[k]; !ok {
			return
		}
		s := out.packs[k]
		s.Rows += n
		out.packs[k] = s
		packEst[k] += share(tableBytes[table], n, rowCount[table])
	}
	for _, d := range pack.All {
		per, err := counts[string](ctx, db, `SELECT pack_id, COUNT(*) FROM `+quote(d.Registry)+` GROUP BY 1`)
		if err != nil {
			return nil, err
		}
		for id, n := range per {
			addPack(packKey{d.Type, id}, d.Registry, n)
		}
		if hasColumn(ctx, db, d.Registry, "id") {
			ids := map[int64]string{}
			r, err := db.QueryContext(ctx, `SELECT id, pack_id FROM `+quote(d.Registry))
			if err != nil {
				return nil, err
			}
			for r.Next() {
				var id int64
				var pid string
				if err := r.Scan(&id, &pid); err != nil {
					r.Close()
					return nil, err
				}
				ids[id] = pid
			}
			r.Close()
			byID[d.Type] = ids
		}
	}
	for _, pt := range packTables {
		if pt.Type == "" {
			r, err := db.QueryContext(ctx, pt.Query)
			if err != nil {
				return nil, err
			}
			for r.Next() {
				var typ, id string
				var n int64
				if err := r.Scan(&typ, &id, &n); err != nil {
					r.Close()
					return nil, err
				}
				addPack(packKey{typ, id}, pt.Table, n)
			}
			r.Close()
			continue
		}
		if pt.ByID {
			per, err := counts[int64](ctx, db, pt.Query)
			if err != nil {
				return nil, err
			}
			for id, n := range per {
				if pid, ok := byID[pt.Type][id]; ok {
					addPack(packKey{pt.Type, pid}, pt.Table, n)
				}
			}
			continue
		}
		per, err := stringCounts(ctx, db, pt.Table, pt.Query, nil)
		if err != nil {
			return nil, err
		}
		for id, n := range per {
			addPack(packKey{pt.Type, id}, pt.Table, n)
		}
	}
	for k, e := range packEst {
		s := out.packs[k]
		s.Bytes = int64(math.Round(e))
		out.packs[k] = s
	}

	// Pack blobs: each distinct clip and font slice once per pack.
	r, err := db.QueryContext(ctx, `SELECT p.pack_id, COUNT(*), COALESCE(SUM(c.bytes), 0)
		FROM (SELECT DISTINCT pack_id, sha256, bytes FROM audio_clips) c JOIN audio_packs p ON p.id = c.pack_id GROUP BY 1`)
	if err != nil {
		return nil, err
	}
	for r.Next() {
		var id string
		var u Usage
		if err := r.Scan(&id, &u.Files, &u.Bytes); err != nil {
			r.Close()
			return nil, err
		}
		out.packAudio[packKey{pack.TypeAudio, id}] = u
	}
	r.Close()
	r, err = db.QueryContext(ctx, `SELECT DISTINCT pack_id, sha FROM font_slices`)
	if err != nil {
		return nil, err
	}
	for r.Next() {
		var id, sha string
		if err := r.Scan(&id, &sha); err != nil {
			r.Close()
			return nil, err
		}
		k := packKey{pack.TypeFont, id}
		if out.packFonts[k] == nil {
			out.packFonts[k] = map[string]bool{}
		}
		out.packFonts[k][sha] = true
	}
	r.Close()
	return out, r.Err()
}

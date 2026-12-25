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

// tableSizes is every table of the database with the bytes of its b-trees (an index counts for its table) and its
// rows.
type tableSizes struct {
	names []string
	bytes map[string]int64
	rows  map[string]int64
}

// share is the part of table's bytes that n of its rows hold.
func (ts tableSizes) share(table string, n int64) float64 {
	return share(ts.bytes[table], n, ts.rows[table])
}

func measureDB(ctx context.Context, db *sql.DB, live map[packKey]*Pack) (*dbSizes, error) {
	out := &dbSizes{users: map[int64]Share{}, search: map[int64]Share{}, packs: map[packKey]Share{},
		packAudio: map[packKey]Usage{}, packFonts: map[packKey]map[string]bool{}}
	var err error
	if out.pageBytes, err = measurePages(ctx, db); err != nil {
		return nil, err
	}
	ts, err := measureTables(ctx, db)
	if err != nil {
		return nil, err
	}
	cl := newClassifier()
	groupBytes := out.addGroups(ts, cl)
	if err := out.addUserShares(ctx, db, ts, cl, groupBytes[GroupSearchIndex]); err != nil {
		return nil, err
	}
	if err := out.addPackShares(ctx, db, ts, live); err != nil {
		return nil, err
	}
	if err := out.addPackBlobs(ctx, db); err != nil {
		return nil, err
	}
	return out, nil
}

// measurePages is the size of the database file's pages.
func measurePages(ctx context.Context, db *sql.DB) (int64, error) {
	var pageSize, pageCount int64
	if err := db.QueryRowContext(ctx, `PRAGMA page_size`).Scan(&pageSize); err != nil {
		return 0, err
	}
	if err := db.QueryRowContext(ctx, `PRAGMA page_count`).Scan(&pageCount); err != nil {
		return 0, err
	}
	return pageSize * pageCount, nil
}

// measureTables reads every b-tree's size from dbstat and counts every table's rows.
func measureTables(ctx context.Context, db *sql.DB) (tableSizes, error) {
	ts := tableSizes{bytes: map[string]int64{}, rows: map[string]int64{}}
	owner := map[string]string{}
	rows, err := db.QueryContext(ctx, `SELECT type, name, tbl_name FROM sqlite_schema WHERE type IN ('table', 'index')`)
	if err != nil {
		return ts, err
	}
	for rows.Next() {
		var typ, name, tbl string
		if err := rows.Scan(&typ, &name, &tbl); err != nil {
			rows.Close()
			return ts, err
		}
		owner[name] = tbl
		if typ == "table" {
			ts.names = append(ts.names, name)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return ts, err
	}
	pages, err := counts[string](ctx, db, `SELECT name, pgsize FROM dbstat WHERE aggregate = TRUE`)
	if err != nil {
		return ts, err
	}
	for name, size := range pages {
		tbl := owner[name]
		if tbl == "" {
			tbl = name // sqlite_schema
		}
		ts.bytes[tbl] += size
	}
	for _, t := range ts.names {
		var n int64
		if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM `+quote(t)).Scan(&n); err == nil {
			ts.rows[t] = n
		}
		if err := ctx.Err(); err != nil {
			return ts, err
		}
	}
	return ts, nil
}

// addGroups fills the groups (free pages included) and the largest tables, and answers each group's bytes.
func (out *dbSizes) addGroups(ts tableSizes, cl classifier) map[string]int64 {
	groupBytes := map[string]int64{}
	var used int64
	for t, b := range ts.bytes {
		groupBytes[cl.group(t)] += b
		used += b
	}
	groupBytes[GroupFree] = max(out.pageBytes-used, 0)
	for _, g := range Groups {
		out.groups = append(out.groups, Group{ID: g, Bytes: groupBytes[g]})
	}
	for t, b := range ts.bytes {
		out.tables = append(out.tables, Table{Name: t, Group: cl.group(t), Bytes: b, Rows: ts.rows[t]})
	}
	slices.SortFunc(out.tables, func(a, b Table) int { return cmp.Or(cmp.Compare(b.Bytes, a.Bytes), cmp.Compare(a.Name, b.Name)) })
	if len(out.tables) > LargestTables {
		out.tables = out.tables[:LargestTables]
	}
	return groupBytes
}

// addUserShares fills the users' shares: their rows of every user table; the search index (searchBytes) by the rows
// of its tables that name a user.
func (out *dbSizes) addUserShares(ctx context.Context, db *sql.DB, ts tableSizes, cl classifier, searchBytes int64) error {
	userEst := map[int64]float64{}
	searchRows := map[int64]int64{}
	var searchTotal int64
	for _, t := range ts.names {
		switch {
		case strings.HasPrefix(t, searchPrefix):
			if !hasColumn(ctx, db, t, "user_id") {
				continue
			}
			per, err := counts[int64](ctx, db, `SELECT user_id, COUNT(*) FROM `+quote(t)+` WHERE user_id IS NOT NULL GROUP BY 1`)
			if err != nil {
				return err
			}
			for id, n := range per {
				searchRows[id] += n
			}
			searchTotal += ts.rows[t]
		case cl.ownedByUser(t):
			q := `SELECT user_id, COUNT(*) FROM ` + quote(t) + ` WHERE user_id IS NOT NULL GROUP BY 1`
			if t == usersTable {
				q = `SELECT id, 1 FROM users`
			}
			per, err := counts[int64](ctx, db, q)
			if err != nil {
				return err
			}
			for id, n := range per {
				s := out.users[id]
				s.Rows += n
				out.users[id] = s
				userEst[id] += ts.share(t, n)
			}
		}
	}
	for id, e := range userEst {
		s := out.users[id]
		s.Bytes = int64(math.Round(e))
		out.users[id] = s
	}
	for id, n := range searchRows {
		out.search[id] = Share{Rows: n, Bytes: int64(math.Round(share(searchBytes, n, searchTotal)))}
	}
	return nil
}

// addPackShares fills the live packs' shares: their registry rows and the rows of their content tables.
func (out *dbSizes) addPackShares(ctx context.Context, db *sql.DB, ts tableSizes, live map[packKey]*Pack) error {
	packEst := map[packKey]float64{}
	addPack := func(k packKey, table string, n int64) {
		if _, ok := live[k]; !ok {
			return
		}
		s := out.packs[k]
		s.Rows += n
		out.packs[k] = s
		packEst[k] += ts.share(table, n)
	}
	byID, err := registryRows(ctx, db, addPack)
	if err != nil {
		return err
	}
	for _, pt := range packTables {
		switch {
		case pt.Type == "":
			if err := typedPackRows(ctx, db, pt, addPack); err != nil {
				return err
			}
		case pt.ByID:
			per, err := counts[int64](ctx, db, pt.Query)
			if err != nil {
				return err
			}
			for id, n := range per {
				if pid, ok := byID[pt.Type][id]; ok {
					addPack(packKey{pt.Type, pid}, pt.Table, n)
				}
			}
		default:
			per, err := stringCounts(ctx, db, pt.Table, pt.Query, nil)
			if err != nil {
				return err
			}
			for id, n := range per {
				addPack(packKey{pt.Type, id}, pt.Table, n)
			}
		}
	}
	for k, e := range packEst {
		s := out.packs[k]
		s.Bytes = int64(math.Round(e))
		out.packs[k] = s
	}
	return nil
}

// registryRows counts every registry's rows per pack, and answers, for each registry with a row id, which pack each
// id is (the content tables that name a registry row instead of a pack).
func registryRows(ctx context.Context, db *sql.DB, addPack func(packKey, string, int64)) (map[string]map[int64]string, error) {
	byID := map[string]map[int64]string{}
	for _, d := range pack.All {
		per, err := counts[string](ctx, db, `SELECT pack_id, COUNT(*) FROM `+quote(d.Registry)+` GROUP BY 1`)
		if err != nil {
			return nil, err
		}
		for id, n := range per {
			addPack(packKey{d.Type, id}, d.Registry, n)
		}
		if !hasColumn(ctx, db, d.Registry, "id") {
			continue
		}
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
	return byID, nil
}

// typedPackRows counts a content table whose query answers (type, pack id, rows) itself.
func typedPackRows(ctx context.Context, db *sql.DB, pt packTable, addPack func(packKey, string, int64)) error {
	r, err := db.QueryContext(ctx, pt.Query)
	if err != nil {
		return err
	}
	for r.Next() {
		var typ, id string
		var n int64
		if err := r.Scan(&typ, &id, &n); err != nil {
			r.Close()
			return err
		}
		addPack(packKey{typ, id}, pt.Table, n)
	}
	r.Close()
	return nil
}

// addPackBlobs fills the pack blobs: each distinct clip and font slice once per pack.
func (out *dbSizes) addPackBlobs(ctx context.Context, db *sql.DB) error {
	r, err := db.QueryContext(ctx, `SELECT p.pack_id, COUNT(*), COALESCE(SUM(c.bytes), 0)
		FROM (SELECT DISTINCT pack_id, sha256, bytes FROM audio_clips) c JOIN audio_packs p ON p.id = c.pack_id GROUP BY 1`)
	if err != nil {
		return err
	}
	for r.Next() {
		var id string
		var u Usage
		if err := r.Scan(&id, &u.Files, &u.Bytes); err != nil {
			r.Close()
			return err
		}
		out.packAudio[packKey{pack.TypeAudio, id}] = u
	}
	r.Close()
	r, err = db.QueryContext(ctx, `SELECT DISTINCT pack_id, sha FROM font_slices`)
	if err != nil {
		return err
	}
	for r.Next() {
		var id, sha string
		if err := r.Scan(&id, &sha); err != nil {
			r.Close()
			return err
		}
		k := packKey{pack.TypeFont, id}
		if out.packFonts[k] == nil {
			out.packFonts[k] = map[string]bool{}
		}
		out.packFonts[k][sha] = true
	}
	r.Close()
	return r.Err()
}

package storage

import (
	"context"
	"database/sql"
	"slices"
	"strconv"

	"qinqin/internal/pack"
)

// liveQueries are the packTables queries of the content tables that keep
// tombstones (deleted_at), counting only the live rows: a tombstone of an
// uninstalled pack is what the sync pull ships, not an orphan.
var liveQueries = map[string]string{
	"senses":          `SELECT dictionary_id, COUNT(*) FROM senses WHERE deleted_at IS NULL GROUP BY 1`,
	"levels":          `SELECT scheme_id, COUNT(*) FROM levels WHERE deleted_at IS NULL GROUP BY 1`,
	"level_members":   `SELECT l.scheme_id, COUNT(*) FROM level_members m JOIN levels l ON l.id = m.level_id WHERE m.deleted_at IS NULL GROUP BY 1`,
	"sentences":       `SELECT source_pack, COUNT(*) FROM sentences WHERE source_pack IS NOT NULL AND source_pack <> '' AND deleted_at IS NULL GROUP BY 1`,
	"grammar_lessons": `SELECT pack_id, COUNT(*) FROM grammar_lessons WHERE deleted_at IS NULL GROUP BY 1`,
	// A lesson's key words have no tombstone of their own: they live while
	// their lesson does.
	"grammar_lesson_words": `SELECT l.pack_id, COUNT(*) FROM grammar_lesson_words w JOIN grammar_lessons l ON l.id = w.lesson_id WHERE l.deleted_at IS NULL GROUP BY 1`,
}

// OrphanRows is a pack content table's live rows that belong to no
// installed pack: Key is the pack id, or "#<id>" for a registry row id
// that no longer exists.
type OrphanRows struct {
	Type  string `json:"type"`
	Table string `json:"table"`
	Key   string `json:"key"`
	Rows  int64  `json:"rows"`
}

// OrphanPackRows lists the live rows of the pack content tables (the same
// map the storage report attributes, packTables) whose pack has no live
// registry row, ordered by table and key. qinqin doctor (#309) reports them.
func OrphanPackRows(ctx context.Context, db *sql.DB) ([]OrphanRows, error) {
	live, err := installedPacks(ctx, db)
	if err != nil {
		return nil, err
	}
	// Registry row ids (live or not) to pack ids, per type.
	byID := map[string]map[int64]string{}
	for _, d := range pack.All {
		if !hasColumn(ctx, db, d.Registry, "id") {
			continue
		}
		ids := map[int64]string{}
		rows, err := db.QueryContext(ctx, `SELECT id, pack_id FROM `+quote(d.Registry))
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id int64
			var pid string
			if err := rows.Scan(&id, &pid); err != nil {
				rows.Close()
				return nil, err
			}
			ids[id] = pid
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		byID[d.Type] = ids
	}
	var out []OrphanRows
	add := func(typ, table, id, key string, n int64) {
		if _, ok := live[packKey{typ, id}]; ok || n == 0 {
			return
		}
		out = append(out, OrphanRows{Type: typ, Table: table, Key: key, Rows: n})
	}
	for _, pt := range packTables {
		q := pt.Query
		if lq := liveQueries[pt.Table]; lq != "" {
			q = lq
		}
		switch {
		case pt.Type == "":
			rows, err := db.QueryContext(ctx, q)
			if err != nil {
				return nil, err
			}
			for rows.Next() {
				var typ, id string
				var n int64
				if err := rows.Scan(&typ, &id, &n); err != nil {
					rows.Close()
					return nil, err
				}
				add(typ, pt.Table, id, id, n)
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return nil, err
			}
		case pt.ByID:
			per, err := counts[int64](ctx, db, q)
			if err != nil {
				return nil, err
			}
			for id, n := range per {
				if pid, ok := byID[pt.Type][id]; ok {
					add(pt.Type, pt.Table, pid, pid, n)
				} else {
					add(pt.Type, pt.Table, "", "#"+strconv.FormatInt(id, 10), n)
				}
			}
		default:
			// Only the rows of packs that are not installed are orphans.
			per, err := stringCounts(ctx, db, pt.Table, q, func(id string) bool {
				_, ok := live[packKey{pt.Type, id}]
				return !ok
			})
			if err != nil {
				return nil, err
			}
			for id, n := range per {
				add(pt.Type, pt.Table, id, id, n)
			}
		}
	}
	slices.SortFunc(out, func(a, b OrphanRows) int {
		if a.Table != b.Table {
			if a.Table < b.Table {
				return -1
			}
			return 1
		}
		if a.Key < b.Key {
			return -1
		}
		if a.Key > b.Key {
			return 1
		}
		return 0
	})
	return out, nil
}

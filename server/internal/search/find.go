package search

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"
)

// Query is one search of a learner's own content.
type Query struct {
	UserID, WorkspaceID int64
	// Language is the workspace's: own sentences (no workspace) of entries
	// in it are searched too.
	Language string
	// Terms are searched as written (after the term rule).
	Terms []string
	// Source limits the page to one source; "" is all of them.
	Source        string
	Limit, Offset int
}

// Piece is one matching search_docs row.
type Piece struct {
	ID        int64
	Source    string
	Ref       string
	Part      int
	Title     string
	Body      string
	UpdatedAt string
}

// Found is the counts of the matching pieces per source, the number of
// them under the source filter and one page of them, in result order.
type Found struct {
	Counts map[string]int
	Total  int
	Pieces []Piece
}

// scope is the SQL condition of the caller's pieces (?1 user, ?2 workspace,
// ?3 language): the workspace's own and the user's sentences of its
// language. Every read of search_docs has it.
const scope = `d.user_id = ?1 AND (d.workspace_id = ?2 OR (d.workspace_id IS NULL AND d.language = ?3))`

// Find searches the caller's indexed pieces for any of the terms: terms of
// three or more code points through the trigram index, shorter ones by a
// scan of the caller's pieces. It does not drain the queue (the caller
// does, Indexer.Drain).
func Find(ctx context.Context, sqlDB *sql.DB, q Query) (Found, error) {
	found := Found{Counts: map[string]int{}}
	var long, short []string
	for _, t := range q.Terms {
		if t == "" {
			continue
		}
		if len([]rune(t)) >= 3 {
			long = append(long, t)
		} else {
			short = append(short, t)
		}
	}
	type hit struct {
		id              int64
		source, updated string
	}
	byID := map[int64]hit{}
	collect := func(query string, args ...any) error {
		rows, err := sqlDB.QueryContext(ctx, query, args...)
		if err != nil {
			return fmt.Errorf("search: find: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var h hit
			if err := rows.Scan(&h.id, &h.source, &h.updated); err != nil {
				return err
			}
			byID[h.id] = h
		}
		return rows.Err()
	}
	base := []any{q.UserID, q.WorkspaceID, q.Language}
	if len(long) > 0 {
		quoted := make([]string, len(long))
		for i, t := range long {
			quoted[i] = `"` + strings.ReplaceAll(t, `"`, `""`) + `"`
		}
		if err := collect(`SELECT d.id, d.source, d.updated_at FROM search_fts JOIN search_docs d ON d.id = search_fts.rowid
			WHERE search_fts MATCH ?4 AND `+scope, append(base, strings.Join(quoted, " OR "))...); err != nil {
			return found, err
		}
	}
	if len(short) > 0 {
		var conds []string
		args := slices.Clone(base)
		for _, t := range short {
			args = append(args, t)
			n := len(args)
			conds = append(conds, fmt.Sprintf("instr(d.body, ?%d) > 0 OR instr(d.title, ?%d) > 0", n, n))
		}
		if err := collect(`SELECT d.id, d.source, d.updated_at FROM search_docs d WHERE `+scope+` AND (`+strings.Join(conds, " OR ")+`)`, args...); err != nil {
			return found, err
		}
	}
	hits := make([]hit, 0, len(byID))
	for _, h := range byID {
		found.Counts[h.source]++
		if q.Source == "" || h.source == q.Source {
			hits = append(hits, h)
		}
	}
	slices.SortFunc(hits, func(a, b hit) int {
		if c := slices.Index(Sources, a.source) - slices.Index(Sources, b.source); c != 0 {
			return c
		}
		if c := strings.Compare(b.updated, a.updated); c != 0 {
			return c
		}
		return int(a.id - b.id)
	})
	found.Total = len(hits)
	if q.Offset >= len(hits) {
		return found, nil
	}
	hits = hits[q.Offset:min(len(hits), q.Offset+max(q.Limit, 0))]
	for _, h := range hits {
		var p Piece
		err := sqlDB.QueryRowContext(ctx, `SELECT d.id, d.source, d.ref, d.part, d.title, d.body, d.updated_at FROM search_docs d
			WHERE d.id = ?4 AND `+scope, q.UserID, q.WorkspaceID, q.Language, h.id).
			Scan(&p.ID, &p.Source, &p.Ref, &p.Part, &p.Title, &p.Body, &p.UpdatedAt)
		if err == sql.ErrNoRows {
			continue // removed since
		}
		if err != nil {
			return found, fmt.Errorf("search: read a piece: %w", err)
		}
		found.Pieces = append(found.Pieces, p)
	}
	return found, nil
}

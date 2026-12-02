package search

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

// Health is what Check found: Missing journal entries and own sentences
// that are neither indexed nor queued (books and notes can have no rows
// when they hold no text, so they are not counted), Queued pieces waiting
// for the indexer, and Damaged, FTS5's integrity-check error ("" when the
// index matches search_docs).
type Health struct {
	Missing int    `json:"missing"`
	Queued  int    `json:"queued"`
	Damaged string `json:"damaged,omitempty"`
	// FTSChecked is false when the connection is read-only: FTS5's
	// integrity-check is an INSERT command, which SQLite refuses there.
	FTSChecked bool `json:"ftsChecked"`
}

// Check reads the index's health (qinqin doctor, #309); Rebuild repairs
// what it finds. It writes nothing.
func Check(ctx context.Context, db *sql.DB) (Health, error) {
	var h Health
	err := db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM journal_entries j WHERE NOT EXISTS (SELECT 1 FROM search_docs d
			WHERE d.user_id = j.user_id AND d.workspace_id = j.workspace_id AND d.source = 'journal' AND d.ref = j.id)
			AND NOT EXISTS (SELECT 1 FROM search_dirty q
			WHERE q.user_id = j.user_id AND q.workspace_id = j.workspace_id AND q.source = 'journal' AND q.ref = j.id))
		+ (SELECT COUNT(*) FROM sentences s WHERE s.user_id IS NOT NULL AND s.deleted_at IS NULL
			AND NOT EXISTS (SELECT 1 FROM search_docs d WHERE d.user_id = s.user_id AND d.source = 'sentence' AND d.ref = CAST(s.id AS TEXT))
			AND NOT EXISTS (SELECT 1 FROM search_dirty q WHERE q.user_id = s.user_id AND q.source = 'sentence' AND q.ref = CAST(s.id AS TEXT))),
		(SELECT COUNT(*) FROM search_dirty)`).Scan(&h.Missing, &h.Queued)
	if err != nil {
		return h, fmt.Errorf("search: check: %w", err)
	}
	// rank 1 also compares the index with its external content table.
	if _, err := db.ExecContext(ctx, `INSERT INTO search_fts (search_fts, rank) VALUES ('integrity-check', 1)`); err != nil {
		if ctx.Err() != nil {
			return h, ctx.Err()
		}
		if strings.Contains(err.Error(), "readonly") {
			return h, nil
		}
		h.Damaged = err.Error()
	}
	h.FTSChecked = true
	return h, nil
}

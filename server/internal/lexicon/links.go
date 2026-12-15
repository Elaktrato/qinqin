package lexicon

import (
	"context"
	"database/sql"
	"fmt"
)

// Link links fromID to toID with typ (LinkVariant or LinkRadical). A
// variant link is stored in both directions so reads are symmetric.
// Linking an existing pair again writes nothing; a soft-deleted link
// revives.
func (s Store) Link(ctx context.Context, fromID, toID int64, typ string) error {
	if typ != LinkVariant && typ != LinkRadical {
		return fmt.Errorf("link %d->%d: unknown link type %q", fromID, toID, typ)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("link %d->%d (%s): %w", fromID, toID, typ, err)
	}
	defer tx.Rollback()
	if err := s.LinkTx(ctx, tx, fromID, toID, typ); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("link %d->%d (%s): %w", fromID, toID, typ, err)
	}
	return nil
}

// LinkTx is Link inside the caller's transaction: it neither begins,
// commits nor rolls back, so a bulk import can link entries it wrote in
// the same transaction, all-or-nothing.
func (s Store) LinkTx(ctx context.Context, tx *sql.Tx, fromID, toID int64, typ string) error {
	if typ != LinkVariant && typ != LinkRadical {
		return fmt.Errorf("link %d->%d: unknown link type %q", fromID, toID, typ)
	}
	// Only a variant link is meaningless on one entry; a radical link of a
	// character to itself is real data (the radical 一 is its own radical).
	if fromID == toID && typ == LinkVariant {
		return fmt.Errorf("link %d->%d (%s): an entry cannot be its own variant", fromID, toID, typ)
	}
	// Existence means a row in entries, soft-deleted or not: linking to a
	// tombstoned entry is allowed (the link revives with it).
	// The foreign keys are declarative only (see db.migrateThrough), so
	// check here that both ends exist: no dangling link is representable
	// through the store.
	want := 2
	if fromID == toID {
		want = 1
	}
	var found int
	if err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM entries WHERE id IN (?, ?)`, fromID, toID).Scan(&found); err != nil {
		return fmt.Errorf("link %d->%d (%s): %w", fromID, toID, typ, err)
	}
	if found != want {
		return fmt.Errorf("link %d->%d (%s): an entry does not exist", fromID, toID, typ)
	}
	stamp := now()
	pairs := [][2]int64{{fromID, toID}}
	if typ == LinkVariant {
		pairs = append(pairs, [2]int64{toID, fromID})
	}
	for _, p := range pairs {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO entry_links (from_id, to_id, type, updated_at)
			VALUES (?, ?, ?, ?)
			ON CONFLICT (from_id, to_id, type) DO UPDATE SET
				deleted_at = NULL,
				updated_at = excluded.updated_at
			WHERE entry_links.deleted_at IS NOT NULL`,
			p[0], p[1], typ, stamp); err != nil {
			return fmt.Errorf("link %d->%d (%s): %w", p[0], p[1], typ, err)
		}
	}
	return nil
}

// Variants returns the active entries linked to id as variants, fully
// loaded, ordered by entry id. It returns a non-nil (possibly empty) slice.
func (s Store) Variants(ctx context.Context, id int64) ([]Entry, error) {
	ids, err := queryIDs(ctx, s.DB, `
		SELECT to_id FROM entry_links
		WHERE from_id = ? AND type = 'variant' AND deleted_at IS NULL
		ORDER BY to_id`, id)
	if err != nil {
		return nil, fmt.Errorf("variants of %d: %w", id, err)
	}
	return s.GetMany(ctx, ids)
}

// childChunk is how many values one IN (...) list binds, well under
// SQLite's bound-variable limit.
const childChunk = 500

package journalshare

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"qinqin/internal/safety"
)

// Who a share reaches: the chosen people, and the active members of the
// chosen groups while the owner is one too.

// liveTargetSQL is the condition that target t of share s still holds: a
// chosen person while they are still the owner's friend (unfriending also
// removes them, DropPeople; the condition covers rows from before that and an
// unfriend whose clean-up failed), a chosen group while the owner is an
// active member of it (#424: a share must not outlive the owner leaving the
// group, and a later member must not inherit it).
const liveTargetSQL = `(t.target_id IS NOT NULL AND EXISTS (SELECT 1 FROM friends f WHERE f.user_id = s.user_id AND f.target_id = t.target_id)
		OR t.group_id IS NOT NULL AND EXISTS (SELECT 1 FROM group_members mo
			WHERE mo.group_id = t.group_id AND mo.user_id = s.user_id AND mo.status = 'active'))`

// DropPeople removes a and b from each other's shares as chosen people: a
// friendship ended (#424), and the contract's recipients are friends.
func (s *Store) DropPeople(ctx context.Context, a, b int64) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM journal_share_targets WHERE
		(target_id = ?2 AND share_id IN (SELECT id FROM journal_shares WHERE user_id = ?1))
		OR (target_id = ?1 AND share_id IN (SELECT id FROM journal_shares WHERE user_id = ?2))`, a, b)
	if err != nil {
		return fmt.Errorf("journalshare: drop people: %w", err)
	}
	return nil
}

// viewerSQL is the condition that viewer ?1 sees share s: its owner, a
// chosen person, or an active member of a chosen group the owner is still in
// (the entry must still exist).
const viewerSQL = `EXISTS (SELECT 1 FROM journal_entries e WHERE e.user_id = s.user_id AND e.workspace_id = s.workspace_id AND e.id = s.entry_id)
	AND (s.user_id = ?1
		OR EXISTS (SELECT 1 FROM journal_share_targets t WHERE t.share_id = s.id AND t.target_id = ?1 AND ` + liveTargetSQL + `)
		OR EXISTS (SELECT 1 FROM journal_share_targets t JOIN group_members m ON m.group_id = t.group_id
			WHERE t.share_id = s.id AND m.user_id = ?1 AND m.status = 'active' AND ` + liveTargetSQL + `))`

// Access is the share as viewer may see it, and the group through which
// they see it (nil: the owner or a chosen person). ErrNotFound for a share
// they are not in, or one a moderator hid (for everyone but its owner).
func (s *Store) Access(ctx context.Context, viewer, id int64) (Share, *int64, error) {
	var owner int64
	err := s.DB.QueryRowContext(ctx, `SELECT s.user_id FROM journal_shares s WHERE s.id = ?2 AND `+viewerSQL+`
		AND (s.user_id = ?1 OR `+safety.NotHiddenSQL(KindShare, "s.id")+`)`, viewer, id).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) {
		return Share{}, nil, ErrNotFound
	}
	if err != nil {
		return Share{}, nil, fmt.Errorf("journalshare: access: %w", err)
	}
	sh, err := s.Get(ctx, id)
	if err != nil {
		return Share{}, nil, err
	}
	if owner == viewer {
		return sh, nil, nil
	}
	var direct int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM journal_share_targets t JOIN journal_shares s ON s.id = t.share_id
		WHERE t.share_id = ? AND t.target_id = ? AND `+liveTargetSQL, id, viewer).Scan(&direct); err != nil {
		return Share{}, nil, err
	}
	if direct > 0 {
		return sh, nil, nil
	}
	var g int64
	err = s.DB.QueryRowContext(ctx, `SELECT t.group_id FROM journal_share_targets t JOIN journal_shares s ON s.id = t.share_id
		JOIN group_members m ON m.group_id = t.group_id
		WHERE t.share_id = ? AND m.user_id = ? AND m.status = 'active' AND `+liveTargetSQL+` ORDER BY t.group_id LIMIT 1`, id, viewer).Scan(&g)
	if err != nil {
		return Share{}, nil, err
	}
	return sh, &g, nil
}

package safety

import (
	"context"
	"fmt"

	"qinqin/internal/dbx"
)

// Block is one person on a user's blocked list.
type Block struct {
	UserID    int64  `json:"userId"`
	Username  string `json:"username"`
	BlockedAt string `json:"blockedAt"`
}

// Knows reports whether a may know b already: the people the app shows a
// today. The built-in rule mirrors what #313 shows: a member (or a person
// asked to join) sees the group admins of the group (groups.View.Admins); a
// group admin sees the group's members and requests (groups.Store.Members);
// a server admin sees every account. The Acquaintances add later features'
// people. Nobody knows themselves; an unknown account is known by nobody.
func (s *Store) Knows(ctx context.Context, a, b int64) (bool, error) {
	if a == b {
		return false, nil
	}
	var exists int
	err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE id = ?`, b).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("read account: %w", err)
	}
	if exists == 0 {
		return false, nil
	}
	if _, admin, err := accountState(ctx, s.DB, a); err != nil || admin {
		return admin, err
	}
	var one int
	err = s.DB.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM group_members x JOIN group_members y ON y.group_id = x.group_id
		WHERE x.user_id = ?1 AND y.user_id = ?2 AND (
			(y.role = 'group_admin' AND y.status = 'active')
			OR (x.role = 'group_admin' AND x.status = 'active'))`, a, b).Scan(&one)
	if err != nil {
		return false, fmt.Errorf("read groups in common: %w", err)
	}
	if one > 0 {
		return true, nil
	}
	for _, src := range s.Acquaintances {
		ok, err := src(ctx, s.DB, a, b)
		if err != nil || ok {
			return ok, err
		}
	}
	return false, nil
}

// Block makes userID block targetID: ErrInput for oneself, ErrNotFound for
// a person userID does not know (or no such account). Repeating it is fine.
// Blocking is silent and not audited (a private choice).
func (s *Store) Block(ctx context.Context, userID, targetID int64) error {
	if userID == targetID {
		return fmt.Errorf("%w: you cannot block yourself", ErrInput)
	}
	known, err := s.Knows(ctx, userID, targetID)
	if err != nil {
		return err
	}
	if !known {
		// Already blocked people stay blockable (a repeated request).
		var n int
		if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_blocks WHERE user_id = ? AND target_id = ?`, userID, targetID).Scan(&n); err != nil {
			return fmt.Errorf("read block: %w", err)
		}
		if n == 0 {
			return ErrNotFound
		}
		return nil
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO user_blocks (user_id, target_id, created_at) VALUES (?, ?, ?)
		ON CONFLICT (user_id, target_id) DO NOTHING`, userID, targetID, s.now())
	if err != nil {
		return fmt.Errorf("block: %w", err)
	}
	return nil
}

// Unblock lifts userID's block of targetID (no block: nothing happens).
func (s *Store) Unblock(ctx context.Context, userID, targetID int64) error {
	if _, err := s.DB.ExecContext(ctx, `DELETE FROM user_blocks WHERE user_id = ? AND target_id = ?`, userID, targetID); err != nil {
		return fmt.Errorf("unblock: %w", err)
	}
	return nil
}

// Blocks is userID's blocked list, by username.
func (s *Store) Blocks(ctx context.Context, userID int64) ([]Block, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT b.target_id, u.username, b.created_at FROM user_blocks b JOIN users u ON u.id = b.target_id
		WHERE b.user_id = ? ORDER BY u.username COLLATE NOCASE, b.target_id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list blocks: %w", err)
	}
	defer rows.Close()
	out := []Block{}
	for rows.Next() {
		var b Block
		if err := rows.Scan(&b.UserID, &b.Username, &b.BlockedAt); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// Blocked reports a block between a and b in either direction.
func Blocked(ctx context.Context, q dbx.Querier, a, b int64) (bool, error) {
	var n int
	err := q.QueryRowContext(ctx, `SELECT COUNT(*) FROM user_blocks
		WHERE (user_id = ?1 AND target_id = ?2) OR (user_id = ?2 AND target_id = ?1)`, a, b).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("read blocks: %w", err)
	}
	return n > 0, nil
}

// BlockedPeers is everyone userID has blocked or is blocked by: what a
// list route (a feed, shared decks) leaves out.
func BlockedPeers(ctx context.Context, q dbx.Querier, userID int64) (map[int64]bool, error) {
	rows, err := q.QueryContext(ctx, `SELECT target_id FROM user_blocks WHERE user_id = ?1
		UNION SELECT user_id FROM user_blocks WHERE target_id = ?1`, userID)
	if err != nil {
		return nil, fmt.Errorf("list blocked peers: %w", err)
	}
	defer rows.Close()
	out := map[int64]bool{}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out[id] = true
	}
	return out, rows.Err()
}

// NotBlockedSQL is the BlockedPeers filter as an SQL condition for a store
// that pages in SQL: viewer is a parameter (such as "?1") and owner a
// column (such as "d.user_id"); both are the caller's constants, never
// user input.
func NotBlockedSQL(viewer, owner string) string {
	return `NOT EXISTS (SELECT 1 FROM user_blocks sb WHERE (sb.user_id = ` + viewer + ` AND sb.target_id = ` + owner +
		`) OR (sb.user_id = ` + owner + ` AND sb.target_id = ` + viewer + `))`
}

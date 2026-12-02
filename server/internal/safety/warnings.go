package safety

import (
	"context"
	"database/sql"
	"fmt"
)

// Where a warning comes from.
const (
	SourceServer = "server" // the server's administration
	SourceGroup  = "group"  // the admins of a group
)

// Warning is a moderator's warning as the warned person sees it: the
// reason and the message, from the server or a group; never who reported.
type Warning struct {
	ID        int64    `json:"id"`
	Source    string   `json:"source"`
	Group     *NameRef `json:"group"`
	Reason    string   `json:"reason"`
	Message   string   `json:"message"`
	CreatedAt string   `json:"createdAt"`
}

// Warnings are userID's unseen warnings, oldest first.
func (s *Store) Warnings(ctx context.Context, userID int64) ([]Warning, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT w.id, w.source, w.group_id, g.name, w.reason, w.message, w.created_at
		FROM safety_warnings w LEFT JOIN user_groups g ON g.id = w.group_id
		WHERE w.user_id = ? AND w.seen_at IS NULL ORDER BY w.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list warnings: %w", err)
	}
	defer rows.Close()
	out := []Warning{}
	for rows.Next() {
		var w Warning
		var gid sql.NullInt64
		var gname sql.NullString
		if err := rows.Scan(&w.ID, &w.Source, &gid, &gname, &w.Reason, &w.Message, &w.CreatedAt); err != nil {
			return nil, err
		}
		if gid.Valid && gname.Valid {
			w.Group = &NameRef{ID: gid.Int64, Name: gname.String}
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

// SeeWarning marks userID's warning seen; ErrNotFound for another's or an
// unknown one. Marking it again is fine.
func (s *Store) SeeWarning(ctx context.Context, userID, id int64) error {
	res, err := s.DB.ExecContext(ctx, `UPDATE safety_warnings SET seen_at = COALESCE(seen_at, ?) WHERE id = ? AND user_id = ?`, s.now(), id, userID)
	if err != nil {
		return fmt.Errorf("see warning: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

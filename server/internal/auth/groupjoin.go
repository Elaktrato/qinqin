package auth

import (
	"context"
	"errors"
	"fmt"

	"qinqin/internal/dbx"
)

// The membership vocabulary of group_members (#313, docs/contracts/groups/).
// The groups package owns the model; the two statements that make someone a
// member live here because an invite (this package) can do it inside the
// registration's transaction.
const (
	RoleMember     = "member"
	RoleGroupAdmin = "group_admin"
	StatusPending  = "pending"
	StatusActive   = "active"
)

// ErrGroupNotFound: no group with that id.
var ErrGroupNotFound = errors.New("group not found")

// ActivateMembership makes userID an active member of groupID with role:
// a new row, or a pending one turned active (its role is replaced). An
// active membership is left as it is. Activation takes the next join_seq,
// the server-wide join order (#314 applies group defaults in it).
func ActivateMembership(ctx context.Context, ex dbx.Execer, groupID, userID int64, role string) error {
	at := now()
	_, err := ex.ExecContext(ctx, `
		INSERT INTO group_members (group_id, user_id, role, status, join_seq, joined_at, created_at)
		VALUES (?1, ?2, ?3, 'active', (SELECT COALESCE(MAX(join_seq), 0) + 1 FROM group_members), ?4, ?4)
		ON CONFLICT (group_id, user_id) DO UPDATE SET role = excluded.role, status = 'active',
			join_seq = excluded.join_seq, joined_at = excluded.joined_at
		WHERE group_members.status = 'pending'`, groupID, userID, role, at)
	if err != nil {
		return fmt.Errorf("activate membership: %w", err)
	}
	return nil
}

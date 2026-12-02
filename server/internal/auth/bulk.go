package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// Bulk account actions (#316, docs/contracts/auth/admin-bulk.json): an
// administrator requires a password change at the next sign-in and/or signs
// people out, for every account, a selection, or the active members of a
// group (#313).

// MaxBulkSelection caps an explicit selection of accounts.
const MaxBulkSelection = 1000

// ErrBulkSelection marks a selection that is empty, too long or repeats an id.
var ErrBulkSelection = errors.New("invalid selection")

// ErrBulkGroupNotFound marks a group scope naming no group.
var ErrBulkGroupNotFound = errors.New("group not found")

// BulkScope names the accounts of a bulk action: All, the ids in UserIDs,
// or the active members of GroupID (exactly one of the three).
type BulkScope struct {
	All     bool
	UserIDs []int64
	GroupID int64
}

// Name is the scope as the audit log records it.
func (s BulkScope) Name() string {
	switch {
	case s.All:
		return "all"
	case s.GroupID != 0:
		return "group"
	}
	return "selected"
}

// ResolveBulkTargets returns the ids of the scope, ascending. A selection
// with an unknown id is refused whole (ErrUserNotFound): nothing changes.
func ResolveBulkTargets(ctx context.Context, ex rowsQuerier, scope BulkScope) ([]int64, error) {
	kinds := 0
	for _, set := range []bool{scope.All, len(scope.UserIDs) > 0, scope.GroupID != 0} {
		if set {
			kinds++
		}
	}
	switch {
	case kinds > 1:
		return nil, fmt.Errorf("%w: one of all, userIds and groupId", ErrBulkSelection)
	case scope.All:
		return queryIDs(ctx, ex, `SELECT id FROM users ORDER BY id`)
	case scope.GroupID != 0:
		// The group's active members (#313); a pending invitee is not in it.
		var one int
		if err := ex.QueryRowContext(ctx, `SELECT 1 FROM user_groups WHERE id = ?`, scope.GroupID).Scan(&one); errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBulkGroupNotFound
		} else if err != nil {
			return nil, fmt.Errorf("bulk group: %w", err)
		}
		ids, err := queryIDs(ctx, ex, `SELECT user_id FROM group_members WHERE group_id = ? AND status = 'active' ORDER BY user_id`, scope.GroupID)
		if err != nil {
			return nil, err
		}
		if len(ids) == 0 {
			return nil, fmt.Errorf("%w: the group has no members", ErrBulkSelection)
		}
		return ids, nil
	}
	if len(scope.UserIDs) == 0 || len(scope.UserIDs) > MaxBulkSelection {
		return nil, fmt.Errorf("%w: select 1 to %d accounts", ErrBulkSelection, MaxBulkSelection)
	}
	seen := make(map[int64]bool, len(scope.UserIDs))
	args := make([]any, 0, len(scope.UserIDs))
	for _, id := range scope.UserIDs {
		if id <= 0 || seen[id] {
			return nil, fmt.Errorf("%w: each id once", ErrBulkSelection)
		}
		seen[id] = true
		args = append(args, id)
	}
	ids, err := queryIDs(ctx, ex, `SELECT id FROM users WHERE id IN (?`+strings.Repeat(",?", len(args)-1)+`) ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	if len(ids) != len(args) {
		return nil, ErrUserNotFound
	}
	return ids, nil
}

type rowsQuerier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func queryIDs(ctx context.Context, ex rowsQuerier, q string, args ...any) ([]int64, error) {
	rows, err := ex.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("bulk targets: %w", err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("bulk targets: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// BulkPreview is what a bulk action would reach, for the confirmation: the
// accounts, their sessions (the acting administrator's current one never
// counts) and access tokens, and how many have a verified address.
type BulkPreview struct {
	Users        int64 `json:"users"`
	Sessions     int64 `json:"sessions"`
	Tokens       int64 `json:"tokens"`
	TokenOwners  int64 `json:"tokenOwners"`
	Reachable    int64 `json:"reachableByEmail"`
	IncludesSelf bool  `json:"includesSelf"`
	// Passwordless counts the accounts without a password (made through a
	// sign-in provider, #337): a required password change skips them and
	// signs them out instead.
	Passwordless int64 `json:"passwordless"`
}

// PreviewBulk counts what a bulk action on scope would reach.
func PreviewBulk(ctx context.Context, sqlDB *sql.DB, actorID, actorSessionID int64, scope BulkScope) (BulkPreview, error) {
	tx, err := sqlDB.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return BulkPreview{}, fmt.Errorf("begin bulk preview: %w", err)
	}
	defer tx.Rollback()
	ids, err := ResolveBulkTargets(ctx, tx, scope)
	if err != nil {
		return BulkPreview{}, err
	}
	var p BulkPreview
	p.Users = int64(len(ids))
	for _, id := range ids {
		if id == actorID {
			p.IncludesSelf = true
		}
		var sessions, tokens, reachable, passwordless int64
		if err := tx.QueryRowContext(ctx, `
			SELECT (SELECT COUNT(*) FROM sessions WHERE user_id = ?1 AND id <> ?2),
			       (SELECT COUNT(*) FROM access_tokens WHERE user_id = ?1),
			       (SELECT COUNT(*) FROM users WHERE id = ?1 AND id <> ?3 AND email IS NOT NULL
			          AND email_verified_at IS NOT NULL AND disabled_at IS NULL),
			       (SELECT COUNT(*) FROM users WHERE id = ?1 AND id <> ?3 AND hash = '')`,
			id, actorSessionID, actorID).Scan(&sessions, &tokens, &reachable, &passwordless); err != nil {
			return BulkPreview{}, fmt.Errorf("bulk preview: %w", err)
		}
		p.Sessions += sessions
		p.Tokens += tokens
		if tokens > 0 {
			p.TokenOwners++
		}
		p.Reachable += reachable
		p.Passwordless += passwordless
	}
	return p, nil
}

// BulkAction is what a bulk action does. RequireChange implies signing out
// and revoking access tokens (the containment of a forced change).
type BulkAction struct {
	RequireChange bool
	SignOut       bool
	RevokeTokens  bool
}

// BulkResult reports a bulk action. Notify lists the people to tell by mail:
// affected, enabled, with a verified address, never the acting administrator.
type BulkResult struct {
	Users       int64 // accounts flagged or signed out
	Sessions    int64
	Tokens      int64
	SkippedSelf bool // the acting administrator was in scope and not flagged
	// SkippedPasswordless counts the accounts without a password (#337) a
	// required change did not flag: there is no password to change, so they
	// are signed out and their access tokens revoked instead.
	SkippedPasswordless int64
	Notify              []MailTarget
}

// Bulk runs a bulk action in one transaction, under the users mutex: every
// account of scope (resolved inside the transaction) is flagged and/or
// signed out, with one audit row per changed account and one for the action.
// The acting administrator is never flagged and keeps actorSessionID; their
// other sessions (and tokens, when chosen) go like everyone's.
func (u *Users) Bulk(ctx context.Context, actorID, actorSessionID int64, scope BulkScope, a BulkAction) (BulkResult, error) {
	if !a.RequireChange && !a.SignOut {
		return BulkResult{}, fmt.Errorf("%w: choose a password change or a sign-out", ErrBulkSelection)
	}
	u.mu.Lock()
	defer u.mu.Unlock()
	tx, err := u.DB.BeginTx(ctx, nil)
	if err != nil {
		return BulkResult{}, fmt.Errorf("begin bulk: %w", err)
	}
	defer tx.Rollback()
	// A write first, so the read of the scope sees a settled database.
	if _, err := tx.ExecContext(ctx, `UPDATE auth_settings SET updated_at = updated_at WHERE id = 1`); err != nil {
		return BulkResult{}, fmt.Errorf("bulk lock: %w", err)
	}
	ids, err := ResolveBulkTargets(ctx, tx, scope)
	if err != nil {
		return BulkResult{}, err
	}
	var res BulkResult
	for _, id := range ids {
		var sessions, tokens int64
		changed := false
		switch {
		case id == actorID:
			if a.RequireChange {
				res.SkippedSelf = true
			}
			if sessions, tokens, err = signOutTx(ctx, tx, actorID, id, actorSessionID, a.RequireChange || a.RevokeTokens); err != nil {
				return BulkResult{}, err
			}
			changed = sessions+tokens > 0
		case a.RequireChange:
			has, herr := HasPassword(ctx, tx, id)
			if herr != nil {
				return BulkResult{}, herr
			}
			if !has {
				// No password to change (#337): flagging would lock the person
				// out (a restricted session cannot confirm with the provider).
				res.SkippedPasswordless++
				if sessions, tokens, err = signOutTx(ctx, tx, actorID, id, 0, true); err != nil {
					return BulkResult{}, err
				}
				changed = sessions+tokens > 0
				break
			}
			if sessions, tokens, err = forceChangeCountTx(ctx, tx, id, actorID); err != nil {
				return BulkResult{}, err
			}
			changed = true
		default:
			if sessions, tokens, err = signOutTx(ctx, tx, actorID, id, 0, a.RevokeTokens); err != nil {
				return BulkResult{}, err
			}
			changed = sessions+tokens > 0
		}
		res.Sessions += sessions
		res.Tokens += tokens
		if !changed {
			continue
		}
		res.Users++
		if id == actorID {
			continue
		}
		var email, verified, disabled sql.NullString
		if err := tx.QueryRowContext(ctx, `SELECT email, email_verified_at, disabled_at FROM users WHERE id = ?`, id).
			Scan(&email, &verified, &disabled); err != nil {
			return BulkResult{}, fmt.Errorf("bulk mail target: %w", err)
		}
		if email.Valid && verified.Valid && !disabled.Valid {
			res.Notify = append(res.Notify, MailTarget{UserID: id, Email: email.String, Eligible: true})
		}
	}
	action := "bulk_signed_out"
	if a.RequireChange {
		action = "bulk_password_change_forced"
	}
	if err := Audit(ctx, tx, AuditEvent{Action: action, ActorID: actorID, Detail: map[string]any{
		"scope": scope.Name(), "count": res.Users, "revoked": res.Sessions, "tokens": res.Tokens}}); err != nil {
		return BulkResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return BulkResult{}, fmt.Errorf("commit bulk: %w", err)
	}
	return res, nil
}

// forceChangeCountTx is forceChangeTx that also reports what it revoked.
func forceChangeCountTx(ctx context.Context, tx *sql.Tx, userID, actorID int64) (sessions, tokens int64, err error) {
	if err := tx.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM sessions WHERE user_id = ?1),
		(SELECT COUNT(*) FROM access_tokens WHERE user_id = ?1)`, userID).Scan(&sessions, &tokens); err != nil {
		return 0, 0, fmt.Errorf("count credentials: %w", err)
	}
	if err := forceChangeTx(ctx, tx, userID, actorID); err != nil {
		return 0, 0, err
	}
	return sessions, tokens, nil
}

// signOutTx ends the user's sessions except keepSessionID, their pending
// sign-ins and reset links (and their access tokens when tokens is set),
// audited sessions_revoked with scope "bulk" when anything went.
func signOutTx(ctx context.Context, tx *sql.Tx, actorID, userID, keepSessionID int64, tokens bool) (int64, int64, error) {
	var sessions, revokedTokens int64
	var err error
	if tokens {
		sessions, revokedTokens, err = revokeCredentials(ctx, tx, userID, keepSessionID)
	} else {
		sessions, err = revokeSessionsOnly(ctx, tx, userID, keepSessionID)
	}
	if err != nil {
		return 0, 0, err
	}
	if err := dropPendingResets(ctx, tx, userID); err != nil {
		return 0, 0, err
	}
	if sessions+revokedTokens > 0 {
		if err := Audit(ctx, tx, AuditEvent{Action: "sessions_revoked", ActorID: actorID, TargetID: &userID,
			Detail: map[string]any{"scope": "bulk", "revoked": sessions, "tokens": revokedTokens}}); err != nil {
			return 0, 0, err
		}
	}
	return sessions, revokedTokens, nil
}

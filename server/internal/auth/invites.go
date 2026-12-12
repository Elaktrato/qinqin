package auth

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"qinqin/internal/model"
	"qinqin/internal/randx"
)

// ErrInviteInvalid is the one answer for an unknown, expired, used up or
// revoked invite: the caller must not be able to tell them apart.
var ErrInviteInvalid = errors.New("invite invalid")

// ErrInviteInput marks an out-of-range invite parameter.
var ErrInviteInput = errors.New("invalid invite")

// MaxInviteNoteRunes caps the admin's label of an invite.
const MaxInviteNoteRunes = 100

// MaxInviteDays caps an invite's lifetime; every invite expires (#321).
const MaxInviteDays = 90

// Invite is one invite as an admin sees it. The token is never part of it.
type Invite struct {
	ID        int64   `json:"id"`
	Note      string  `json:"note"`
	MaxUses   int     `json:"maxUses"`
	Uses      int     `json:"uses"`
	ExpiresAt *string `json:"expiresAt"`
	CreatedAt string  `json:"createdAt"`
	CreatedBy NameRef `json:"createdBy"`
	State     string  `json:"state"`
	// Group is the group the invite adds its user to (#313), nil for a
	// plain invite.
	Group *NameRef `json:"group"`
}

// InviteRequest is what CreateInviteFor stores. ExpiresInDays must be set
// (1–MaxInviteDays). GroupID nil: a plain invite.
type InviteRequest struct {
	MaxUses       int
	ExpiresInDays *int
	Note          string
	GroupID       *int64
}

// NameRef is an id with the name at the time of reading.
type NameRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// newToken is 32 random bytes as 43 base64url characters (URL-safe, usable
// in a link fragment).
// NewOpaqueToken returns a fresh 256-bit handle, base64url (a passkey
// ceremony's handle, #156).
func NewOpaqueToken() string { return newToken() }

func newToken() string {
	return base64.RawURLEncoding.EncodeToString(randx.Bytes(32))
}

// CreateInvite stores a plain invite and returns it with its token, which
// is shown once (only its SHA-256 is stored). expiresInDays must be set.
func CreateInvite(ctx context.Context, sqlDB *sql.DB, actorID int64, maxUses int, expiresInDays *int, note string) (Invite, string, error) {
	return CreateInviteFor(ctx, sqlDB, actorID, InviteRequest{MaxUses: maxUses, ExpiresInDays: expiresInDays, Note: note})
}

// CreateInviteFor stores an invite, a group invite when req.GroupID is set
// (the group must exist: ErrGroupNotFound; a group invite must expire). The
// caller decides who may create it; every use checks that its creator still
// may (inviteCreatorStands).
func CreateInviteFor(ctx context.Context, sqlDB *sql.DB, actorID int64, req InviteRequest) (Invite, string, error) {
	maxUses, expiresInDays, note := req.MaxUses, req.ExpiresInDays, req.Note
	// Every invite expires (#321, #325 finding 10): a link left behind
	// stops working within MaxInviteDays.
	if expiresInDays == nil {
		return Invite{}, "", fmt.Errorf("%w: an invite must expire", ErrInviteInput)
	}
	if maxUses < 1 || maxUses > 100 {
		return Invite{}, "", fmt.Errorf("%w: uses must be between 1 and 100", ErrInviteInput)
	}
	if *expiresInDays < 1 || *expiresInDays > MaxInviteDays {
		return Invite{}, "", fmt.Errorf("%w: expiry must be between 1 and %d days", ErrInviteInput, MaxInviteDays)
	}
	if utf8.RuneCountInString(note) > MaxInviteNoteRunes {
		return Invite{}, "", fmt.Errorf("%w: the note is limited to %d characters", ErrInviteInput, MaxInviteNoteRunes)
	}
	token := newToken()
	created := now()
	var expires any = nowFunc().UTC().Add(time.Duration(*expiresInDays) * 24 * time.Hour).Format(time.RFC3339)
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return Invite{}, "", fmt.Errorf("begin invite: %w", err)
	}
	defer tx.Rollback()
	var group *NameRef
	if req.GroupID != nil {
		group = &NameRef{ID: *req.GroupID}
		err := tx.QueryRowContext(ctx, `SELECT name FROM user_groups WHERE id = ?`, *req.GroupID).Scan(&group.Name)
		if errors.Is(err, sql.ErrNoRows) {
			return Invite{}, "", ErrGroupNotFound
		}
		if err != nil {
			return Invite{}, "", fmt.Errorf("read invite group: %w", err)
		}
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO invites (token_hash, note, max_uses, expires_at, created_by, created_at, group_id) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		hashToken(token), note, maxUses, expires, actorID, created, req.GroupID)
	if err != nil {
		return Invite{}, "", fmt.Errorf("insert invite: %w", err)
	}
	id, _ := res.LastInsertId()
	detail := map[string]any{"maxUses": maxUses}
	action := "invite_created"
	if req.GroupID != nil {
		detail["groupId"] = *req.GroupID
		action = "group_invite_created"
	}
	if err := Audit(ctx, tx, AuditEvent{Action: action, ActorID: actorID, Detail: detail}); err != nil {
		return Invite{}, "", err
	}
	if err := tx.Commit(); err != nil {
		return Invite{}, "", fmt.Errorf("commit invite: %w", err)
	}
	inv := Invite{ID: id, Note: note, MaxUses: maxUses, CreatedAt: created, State: "active", Group: group}
	if s, ok := expires.(string); ok {
		inv.ExpiresAt = &s
	}
	var name string
	// The invite exists already; a name that cannot be read shows as none.
	_ = sqlDB.QueryRowContext(ctx, `SELECT username FROM users WHERE id = ?`, actorID).Scan(&name)
	inv.CreatedBy = NameRef{ID: actorID, Name: name}
	return inv, token, nil
}

// ListInvites returns every invite, newest first, with its state. The
// state is "inactive" for an otherwise active invite while registration is
// closed, and for a group invite whose creator may no longer invite to the
// group.
func ListInvites(ctx context.Context, sqlDB *sql.DB, registration string) ([]Invite, error) {
	return listInvites(ctx, sqlDB, registration, nil)
}

// ListGroupInvites returns the invites of one group (a group admin's view).
func ListGroupInvites(ctx context.Context, sqlDB *sql.DB, registration string, groupID int64) ([]Invite, error) {
	return listInvites(ctx, sqlDB, registration, &groupID)
}

func listInvites(ctx context.Context, sqlDB *sql.DB, registration string, groupID *int64) ([]Invite, error) {
	rows, err := sqlDB.QueryContext(ctx, `
		SELECT i.id, i.note, i.max_uses, i.uses, i.expires_at, i.created_at, i.created_by,
		       COALESCE(u.username, ''), i.revoked_at, i.group_id, COALESCE(g.name, ''),
		       `+inviteCreatorStands+`
		FROM invites i LEFT JOIN users u ON u.id = i.created_by LEFT JOIN user_groups g ON g.id = i.group_id
		WHERE ?1 IS NULL OR i.group_id = ?1
		ORDER BY i.id DESC`, groupID)
	if err != nil {
		return nil, fmt.Errorf("list invites: %w", err)
	}
	defer rows.Close()
	out := []Invite{}
	at := now()
	for rows.Next() {
		var inv Invite
		var expires, revoked sql.NullString
		var group sql.NullInt64
		var groupName string
		var stands bool
		if err := rows.Scan(&inv.ID, &inv.Note, &inv.MaxUses, &inv.Uses, &expires, &inv.CreatedAt,
			&inv.CreatedBy.ID, &inv.CreatedBy.Name, &revoked, &group, &groupName, &stands); err != nil {
			return nil, fmt.Errorf("scan invite: %w", err)
		}
		if expires.Valid {
			inv.ExpiresAt = &expires.String
		}
		if group.Valid {
			inv.Group = &NameRef{ID: group.Int64, Name: groupName}
		}
		switch {
		case revoked.Valid:
			inv.State = "revoked"
		case inv.Uses >= inv.MaxUses:
			inv.State = "used_up"
		case expires.Valid && expires.String <= at:
			inv.State = "expired"
		case !stands:
			inv.State = "inactive"
		case registration == "closed" && !group.Valid:
			inv.State = "inactive"
		default:
			inv.State = "active"
		}
		out = append(out, inv)
	}
	return out, rows.Err()
}

// RevokeInvite sets revoked_at (false: no such invite or already revoked).
func RevokeInvite(ctx context.Context, sqlDB *sql.DB, actorID, id int64) (bool, error) {
	return revokeInvite(ctx, sqlDB, actorID, id, nil)
}

// RevokeGroupInvite is RevokeInvite for an invite of groupID only (false:
// no such invite in that group, or already revoked).
func RevokeGroupInvite(ctx context.Context, sqlDB *sql.DB, actorID, groupID, id int64) (bool, error) {
	return revokeInvite(ctx, sqlDB, actorID, id, &groupID)
}

func revokeInvite(ctx context.Context, sqlDB *sql.DB, actorID, id int64, groupID *int64) (bool, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return false, fmt.Errorf("begin revoke invite: %w", err)
	}
	defer tx.Rollback()
	var uses int
	var group sql.NullInt64
	err = tx.QueryRowContext(ctx, `
		UPDATE invites SET revoked_at = ?1 WHERE id = ?2 AND revoked_at IS NULL AND (?3 IS NULL OR group_id = ?3)
		RETURNING uses, group_id`, now(), id, groupID).Scan(&uses, &group)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("revoke invite: %w", err)
	}
	detail := map[string]any{"uses": uses}
	action := "invite_revoked"
	if group.Valid {
		detail["groupId"] = group.Int64
		action = "group_invite_revoked"
	}
	if err := Audit(ctx, tx, AuditEvent{Action: action, ActorID: actorID, Detail: detail}); err != nil {
		return false, err
	}
	return true, tx.Commit()
}

// inviteCreatorStands is true for a plain invite, and for a group invite
// whose group exists and whose creator is still an active server admin or an
// active group admin of that group (#313): stepping down ends one's links.
// It reads the invite as i.
const inviteCreatorStands = `(i.group_id IS NULL OR (
	EXISTS (SELECT 1 FROM user_groups sg WHERE sg.id = i.group_id) AND
	EXISTS (SELECT 1 FROM users sc WHERE sc.id = i.created_by AND sc.disabled_at IS NULL AND (sc.admin = 1 OR
		EXISTS (SELECT 1 FROM group_members sm WHERE sm.group_id = i.group_id AND sm.user_id = sc.id
			AND sm.role = 'group_admin' AND sm.status = 'active')))))`

// inviteMakesAccounts is true for a plain invite, and for a group invite
// created by a server admin or of a group that allows new accounts. It reads
// the invite as i.
const inviteMakesAccounts = `(i.group_id IS NULL OR
	EXISTS (SELECT 1 FROM users ac WHERE ac.id = i.created_by AND ac.admin = 1) OR
	EXISTS (SELECT 1 FROM user_groups ag WHERE ag.id = i.group_id AND ag.allow_new_accounts = 1))`

// inviteLive: uses left, not revoked, not expired (?2 is the time), and the
// creator stands. It reads the invite as i.
const inviteLive = `i.uses < i.max_uses AND i.revoked_at IS NULL AND (i.expires_at IS NULL OR i.expires_at > ?2) AND ` + inviteCreatorStands

// CheckInvite reports whether token is an invite that can create an
// account, and when it expires; ErrInviteInvalid for every kind of bad
// token. It does not spend a use.
func CheckInvite(ctx context.Context, sqlDB *sql.DB, token string) (expiresAt *string, err error) {
	var expires sql.NullString
	err = sqlDB.QueryRowContext(ctx, `
		SELECT i.expires_at FROM invites i WHERE i.token_hash = ?1 AND `+inviteLive+` AND `+inviteMakesAccounts,
		hashToken(token), now()).Scan(&expires)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrInviteInvalid
	}
	if err != nil {
		return nil, fmt.Errorf("check invite: %w", err)
	}
	if expires.Valid {
		return &expires.String, nil
	}
	return nil, nil
}

// RegisterWithInvite spends one use of the invite and inserts the user in
// ONE transaction. The guarded UPDATE is the first statement; a username
// or email clash rolls the use back. A group invite also makes the new
// account an active member of its group.
func RegisterWithInvite(ctx context.Context, sqlDB *sql.DB, token string, nu NewUser) (model.User, error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return model.User{}, fmt.Errorf("begin invite registration: %w", err)
	}
	defer tx.Rollback()
	u, err := registerWithInviteTx(ctx, tx, token, nu)
	if err != nil {
		return model.User{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.User{}, fmt.Errorf("commit invite registration: %w", err)
	}
	return u, nil
}

// registerWithInviteTx is RegisterWithInvite inside the caller's
// transaction (a provider sign-up adds its link in the same one, #337).
func registerWithInviteTx(ctx context.Context, tx *sql.Tx, token string, nu NewUser) (model.User, error) {
	var uses int
	var group sql.NullInt64
	err := tx.QueryRowContext(ctx, `
		UPDATE invites AS i SET uses = uses + 1 WHERE i.token_hash = ?1 AND `+inviteLive+` AND `+inviteMakesAccounts+`
		RETURNING uses, group_id`, hashToken(token), now()).Scan(&uses, &group)
	if errors.Is(err, sql.ErrNoRows) {
		return model.User{}, ErrInviteInvalid
	}
	if err != nil {
		return model.User{}, fmt.Errorf("spend invite: %w", err)
	}
	u, err := CreateUserWith(ctx, tx, nu)
	if err != nil {
		return model.User{}, err
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "invite_used", ActorID: u.ID, TargetID: &u.ID, Detail: map[string]any{"uses": uses}}); err != nil {
		return model.User{}, err
	}
	if group.Valid {
		if err := ActivateMembership(ctx, tx, group.Int64, u.ID, RoleMember); err != nil {
			return model.User{}, err
		}
		if err := Audit(ctx, tx, AuditEvent{Action: "group_member_joined", ActorID: u.ID, TargetID: &u.ID,
			Detail: map[string]any{"groupId": group.Int64}}); err != nil {
			return model.User{}, err
		}
	}
	return u, nil
}

// GroupInvite is what a signed-in person sees before joining with a code.
type GroupInvite struct {
	GroupID     int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// CheckGroupInvite reports the group a live group invite adds its user to;
// ErrInviteInvalid for every bad token and for a plain invite. It does not
// spend a use.
func CheckGroupInvite(ctx context.Context, sqlDB *sql.DB, token string) (GroupInvite, error) {
	var g GroupInvite
	err := sqlDB.QueryRowContext(ctx, `
		SELECT g.id, g.name, g.description FROM invites i JOIN user_groups g ON g.id = i.group_id
		WHERE i.token_hash = ?1 AND `+inviteLive, hashToken(token), now()).Scan(&g.GroupID, &g.Name, &g.Description)
	if errors.Is(err, sql.ErrNoRows) {
		return GroupInvite{}, ErrInviteInvalid
	}
	if err != nil {
		return GroupInvite{}, fmt.Errorf("check group invite: %w", err)
	}
	return g, nil
}

// JoinWithInvite makes userID an active member of the invite's group,
// spending one use, in one transaction. Someone already active in the group
// spends nothing and gets the group back (joined false); a pending request
// becomes active. ErrInviteInvalid for every bad token and for a plain invite.
func JoinWithInvite(ctx context.Context, sqlDB *sql.DB, token string, userID int64) (g GroupInvite, joined bool, err error) {
	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return GroupInvite{}, false, fmt.Errorf("begin join: %w", err)
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, `
		SELECT g.id, g.name, g.description FROM invites i JOIN user_groups g ON g.id = i.group_id
		WHERE i.token_hash = ?1 AND `+inviteLive, hashToken(token), now()).Scan(&g.GroupID, &g.Name, &g.Description)
	if errors.Is(err, sql.ErrNoRows) {
		return GroupInvite{}, false, ErrInviteInvalid
	}
	if err != nil {
		return GroupInvite{}, false, fmt.Errorf("read group invite: %w", err)
	}
	var status string
	err = tx.QueryRowContext(ctx, `SELECT status FROM group_members WHERE group_id = ? AND user_id = ?`, g.GroupID, userID).Scan(&status)
	if err == nil && status == StatusActive {
		return g, false, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return GroupInvite{}, false, fmt.Errorf("read membership: %w", err)
	}
	var uses int
	err = tx.QueryRowContext(ctx, `
		UPDATE invites AS i SET uses = uses + 1 WHERE i.token_hash = ?1 AND `+inviteLive+` RETURNING uses`,
		hashToken(token), now()).Scan(&uses)
	if errors.Is(err, sql.ErrNoRows) {
		return GroupInvite{}, false, ErrInviteInvalid
	}
	if err != nil {
		return GroupInvite{}, false, fmt.Errorf("spend group invite: %w", err)
	}
	if err := ActivateMembership(ctx, tx, g.GroupID, userID, RoleMember); err != nil {
		return GroupInvite{}, false, err
	}
	if err := Audit(ctx, tx, AuditEvent{Action: "group_member_joined", ActorID: userID, TargetID: &userID,
		Detail: map[string]any{"groupId": g.GroupID, "uses": uses}}); err != nil {
		return GroupInvite{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return GroupInvite{}, false, fmt.Errorf("commit join: %w", err)
	}
	return g, true, nil
}

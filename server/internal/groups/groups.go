// Package groups is the user groups of a server and their group admins
// (#313, docs/contracts/groups/): the model, every change to it (each one
// audited with who did it) and the authorization helpers later features
// build on (permissions #319, defaults #314, the overview #315, classes
// #187).
//
// Roles: a server admin manages every group through the admin routes; a
// group admin manages the members of their own group; a member sees the
// group and may leave unless it is locked. A group admin never reaches
// another group, and nobody reaches a member's study data through a group.
package groups

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"qinqin/internal/activityfeed"
	"qinqin/internal/pack"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/announcements"
	"qinqin/internal/auth"
	"qinqin/internal/classes"
	"qinqin/internal/model"
	"qinqin/internal/notify"
)

// The roles and states as the API spells them (the database spells the
// group admin role group_admin).
const (
	RoleMember     = "member"
	RoleGroupAdmin = "groupAdmin"
	StatusPending  = auth.StatusPending
	StatusActive   = auth.StatusActive
)

// Limits of the group's texts, in characters.
const (
	MaxNameRunes        = 80
	MaxDescriptionRunes = 500
)

var (
	// ErrNotFound: no such group (or, on the member routes, not the
	// caller's: the API answers both 404).
	ErrNotFound = auth.ErrGroupNotFound
	// ErrNameTaken: another group has this name (case-folded).
	ErrNameTaken = errors.New("group name taken")
	// ErrInput: a value out of its range; the message names it.
	ErrInput = errors.New("invalid group input")
	// ErrNotMember: the user is not in the group (no row at all).
	ErrNotMember = errors.New("not a member")
	// ErrUserNotFound: no active account with that id or username.
	ErrUserNotFound = errors.New("user not found")
	// ErrLocked: a member tried to leave a locked group.
	ErrLocked = errors.New("group locked")
	// ErrLastGroupAdmin: the last active group admin tried to leave.
	ErrLastGroupAdmin = errors.New("last group admin")
	// ErrNotAllowed: a group admin tried to remove a group admin.
	ErrNotAllowed = errors.New("not allowed for a group admin")
	// ErrSelf: a group admin tried to remove themselves (leave instead).
	ErrSelf = errors.New("self target")
)

// dbRole maps an API role to the stored one; "" for an unknown role.
func dbRole(role string) string {
	switch role {
	case RoleMember:
		return auth.RoleMember
	case RoleGroupAdmin:
		return auth.RoleGroupAdmin
	}
	return ""
}

// apiRole maps a stored role to the API's.
func apiRole(role string) string {
	if role == auth.RoleGroupAdmin {
		return RoleGroupAdmin
	}
	return RoleMember
}

// ValidRole reports whether role is an API role.
func ValidRole(role string) bool { return dbRole(role) != "" }

// Group is a group as a server admin sees it.
type Group struct {
	ID               int64  `json:"id"`
	Name             string `json:"name"`
	Description      string `json:"description"`
	Locked           bool   `json:"locked"`
	AllowNewAccounts bool   `json:"allowNewAccounts"`
	MemberCount      int    `json:"memberCount"`  // active members, group admins included
	AdminCount       int    `json:"adminCount"`   // active group admins (0: the group has none)
	PendingCount     int    `json:"pendingCount"` // requests not yet accepted
	CreatedAt        string `json:"createdAt"`
	UpdatedAt        string `json:"updatedAt"`
}

// Member is one membership as a group admin or a server admin sees it.
type Member struct {
	ID       int64   `json:"id"` // the user's id
	Username string  `json:"username"`
	Role     string  `json:"role"`
	Status   string  `json:"status"`
	JoinedAt *string `json:"joinedAt"`
}

// NameRef is an id with a name.
type NameRef = auth.NameRef

// View is a group as its members (and a person asked to join) see it: no
// member list, only the group admins' usernames and how many members it has.
type View struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Locked      bool      `json:"locked"`
	MemberCount int       `json:"memberCount"`
	Admins      []NameRef `json:"admins"`
	Role        string    `json:"role"`
	Status      string    `json:"status"`
	JoinedAt    *string   `json:"joinedAt"`
}

// Standing is a user's place in a group: Status "" means not in it.
type Standing struct {
	Role   string // RoleMember or RoleGroupAdmin
	Status string // "", StatusPending or StatusActive
	Locked bool   // the group's lock
}

// Active reports an accepted membership.
func (s Standing) Active() bool { return s.Status == StatusActive }

// GroupAdmin reports an active group admin.
func (s Standing) GroupAdmin() bool { return s.Active() && s.Role == RoleGroupAdmin }

// Membership is one active membership in join order (#314, #319).
type Membership struct {
	GroupID int64
	Role    string
	JoinSeq int64
}

type queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// Store changes and reads the groups of one database.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
}

func (s *Store) now() string {
	f := s.Now
	if f == nil {
		f = time.Now
	}
	return f().UTC().Format(time.RFC3339)
}

// cleanName trims and checks a group name: 1-80 characters, no control
// characters.
func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	n := utf8.RuneCountInString(name)
	if n == 0 || n > MaxNameRunes {
		return "", fmt.Errorf("%w: the name must be 1 to %d characters", ErrInput, MaxNameRunes)
	}
	if strings.ContainsFunc(name, unicode.IsControl) {
		return "", fmt.Errorf("%w: the name holds a control character", ErrInput)
	}
	return name, nil
}

// cleanDescription trims and checks a description: at most 500 characters,
// line breaks allowed, no other control characters.
func cleanDescription(d string) (string, error) {
	d = strings.TrimSpace(d)
	if utf8.RuneCountInString(d) > MaxDescriptionRunes {
		return "", fmt.Errorf("%w: the description is limited to %d characters", ErrInput, MaxDescriptionRunes)
	}
	if strings.ContainsFunc(d, func(r rune) bool { return unicode.IsControl(r) && r != '\n' }) {
		return "", fmt.Errorf("%w: the description holds a control character", ErrInput)
	}
	return d, nil
}

func nameNorm(name string) string { return strings.ToLower(name) }

func isUnique(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed")
}

func audit(ctx context.Context, tx *sql.Tx, action string, actorID int64, target *int64, groupID int64, extra map[string]any) error {
	d := map[string]any{"groupId": groupID}
	for k, v := range extra {
		d[k] = v
	}
	return auth.Audit(ctx, tx, auth.AuditEvent{Action: action, ActorID: actorID, TargetID: target, Detail: d})
}

const groupColumns = `g.id, g.name, g.description, g.locked, g.allow_new_accounts,
	(SELECT COUNT(*) FROM group_members m WHERE m.group_id = g.id AND m.status = 'active'),
	(SELECT COUNT(*) FROM group_members m WHERE m.group_id = g.id AND m.status = 'active' AND m.role = 'group_admin'),
	(SELECT COUNT(*) FROM group_members m WHERE m.group_id = g.id AND m.status = 'pending'),
	g.created_at, g.updated_at`

func scanGroup(sc interface{ Scan(...any) error }) (Group, error) {
	var g Group
	err := sc.Scan(&g.ID, &g.Name, &g.Description, &g.Locked, &g.AllowNewAccounts, &g.MemberCount, &g.AdminCount,
		&g.PendingCount, &g.CreatedAt, &g.UpdatedAt)
	return g, err
}

// Create makes a group (server admin).
func (s *Store) Create(ctx context.Context, actorID int64, name, description string) (Group, error) {
	name, err := cleanName(name)
	if err != nil {
		return Group{}, err
	}
	description, err = cleanDescription(description)
	if err != nil {
		return Group{}, err
	}
	tx, err := pack.BeginWrite(ctx, s.DB)
	if err != nil {
		return Group{}, fmt.Errorf("begin create group: %w", err)
	}
	defer tx.Rollback()
	at := s.now()
	res, err := tx.ExecContext(ctx, `INSERT INTO user_groups (name, name_norm, description, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		name, nameNorm(name), description, at, at)
	if isUnique(err) {
		return Group{}, ErrNameTaken
	}
	if err != nil {
		return Group{}, fmt.Errorf("insert group: %w", err)
	}
	id, _ := res.LastInsertId()
	if err := audit(ctx, tx, "group_created", actorID, nil, id, nil); err != nil {
		return Group{}, err
	}
	if err := tx.Commit(); err != nil {
		return Group{}, fmt.Errorf("commit create group: %w", err)
	}
	return s.Get(ctx, id)
}

// List returns every group by name (server admin).
func (s *Store) List(ctx context.Context) ([]Group, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT `+groupColumns+` FROM user_groups g ORDER BY g.name_norm, g.id`)
	if err != nil {
		return nil, fmt.Errorf("list groups: %w", err)
	}
	defer rows.Close()
	out := []Group{}
	for rows.Next() {
		g, err := scanGroup(rows)
		if err != nil {
			return nil, fmt.Errorf("scan group: %w", err)
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// Get returns one group (ErrNotFound).
func (s *Store) Get(ctx context.Context, id int64) (Group, error) {
	g, err := scanGroup(s.DB.QueryRowContext(ctx, `SELECT `+groupColumns+` FROM user_groups g WHERE g.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Group{}, ErrNotFound
	}
	if err != nil {
		return Group{}, fmt.Errorf("read group: %w", err)
	}
	return g, nil
}

// Patch is a change of a group; nil fields stay. A group admin may change
// Description and Locked only (the API enforces it).
type Patch struct {
	Name             *string
	Description      *string
	Locked           *bool
	AllowNewAccounts *bool
}

// Update applies p, auditing one row per field that changed.
func (s *Store) Update(ctx context.Context, actorID, id int64, p Patch) (Group, error) {
	cur, err := s.Get(ctx, id)
	if err != nil {
		return Group{}, err
	}
	name, desc, locked, allow := cur.Name, cur.Description, cur.Locked, cur.AllowNewAccounts
	if p.Name != nil {
		if name, err = cleanName(*p.Name); err != nil {
			return Group{}, err
		}
	}
	if p.Description != nil {
		if desc, err = cleanDescription(*p.Description); err != nil {
			return Group{}, err
		}
	}
	if p.Locked != nil {
		locked = *p.Locked
	}
	if p.AllowNewAccounts != nil {
		allow = *p.AllowNewAccounts
	}
	tx, err := pack.BeginWrite(ctx, s.DB)
	if err != nil {
		return Group{}, fmt.Errorf("begin update group: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `UPDATE user_groups SET name = ?, name_norm = ?, description = ?, locked = ?, allow_new_accounts = ?, updated_at = ? WHERE id = ?`,
		name, nameNorm(name), desc, locked, allow, s.now(), id)
	if isUnique(err) {
		return Group{}, ErrNameTaken
	}
	if err != nil {
		return Group{}, fmt.Errorf("update group: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Group{}, ErrNotFound
	}
	changes := []struct {
		field   string
		changed bool
		extra   map[string]any
	}{
		{"name", name != cur.Name, nil},
		{"description", desc != cur.Description, nil},
		{"locked", locked != cur.Locked, map[string]any{"enabled": locked}},
		{"allowNewAccounts", allow != cur.AllowNewAccounts, map[string]any{"enabled": allow}},
	}
	for _, c := range changes {
		if !c.changed {
			continue
		}
		extra := map[string]any{"field": c.field}
		for k, v := range c.extra {
			extra[k] = v
		}
		if err := audit(ctx, tx, "group_updated", actorID, nil, id, extra); err != nil {
			return Group{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Group{}, fmt.Errorf("commit update group: %w", err)
	}
	return s.Get(ctx, id)
}

// Delete removes a group, its memberships, its invites and its permissions, and
// clears it from waiting sign-ups, in one transaction (foreign keys do not cascade
// here: db.go, decision #1).
func (s *Store) Delete(ctx context.Context, actorID, id int64) error {
	tx, err := pack.BeginWrite(ctx, s.DB)
	if err != nil {
		return fmt.Errorf("begin delete group: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM user_groups WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete group: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	// The inbox items about the group's challenges, announcements, shared decks
	// and notes (#365), before those rows go.
	if err := notify.ForgetGroup(ctx, tx, id); err != nil {
		return err
	}
	res, err = tx.ExecContext(ctx, `DELETE FROM group_members WHERE group_id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete group members: %w", err)
	}
	members, _ := res.RowsAffected()
	if _, err := tx.ExecContext(ctx, `DELETE FROM invites WHERE group_id = ?`, id); err != nil {
		return fmt.Errorf("delete group invites: %w", err)
	}
	// A waiting sign-up from a group admin's invite stays in the queue
	// without its group (#321).
	if _, err := tx.ExecContext(ctx, `UPDATE registration_requests SET group_id = NULL WHERE group_id = ?`, id); err != nil {
		return fmt.Errorf("clear the group of waiting sign-ups: %w", err)
	}
	// Its announcements (#320): the group leaves every audience; one left
	// without groups goes, never widened to everyone.
	if err := announcements.ForgetGroup(ctx, tx, id); err != nil {
		return err
	}
	// Its exemption from the inactive account policy (#341, migration 088).
	if _, err := tx.ExecContext(ctx, `DELETE FROM inactivity_exempt_groups WHERE group_id = ?`, id); err != nil {
		return fmt.Errorf("delete group inactivity exemption: %w", err)
	}
	// Its reports and warnings (#329) stay with the server, without the group.
	if _, err := tx.ExecContext(ctx, `UPDATE reports SET group_id = NULL WHERE group_id = ?`, id); err != nil {
		return fmt.Errorf("clear group reports: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `UPDATE safety_warnings SET group_id = NULL WHERE group_id = ?`, id); err != nil {
		return fmt.Errorf("clear group warnings: %w", err)
	}
	// Its shared decks (#142, migration 098) go with it, never widened to
	// everyone, with their reports and hidden marks.
	for _, q := range []string{
		// Their ratings, imports and comments (#336) first.
		`DELETE FROM reports WHERE content_kind = 'deckComment' AND content_id IN (SELECT id FROM shared_deck_comments WHERE deck_id IN (SELECT id FROM shared_decks WHERE group_id = ?1))`,
		`DELETE FROM hidden_content WHERE content_kind = 'deckComment' AND content_id IN (SELECT id FROM shared_deck_comments WHERE deck_id IN (SELECT id FROM shared_decks WHERE group_id = ?1))`,
		`DELETE FROM shared_deck_comments WHERE deck_id IN (SELECT id FROM shared_decks WHERE group_id = ?1)`,
		`DELETE FROM shared_deck_ratings WHERE deck_id IN (SELECT id FROM shared_decks WHERE group_id = ?1)`,
		`DELETE FROM shared_deck_imports WHERE deck_id IN (SELECT id FROM shared_decks WHERE group_id = ?1)`,
		`DELETE FROM hidden_content WHERE content_kind = 'deck' AND content_id IN (SELECT id FROM shared_decks WHERE group_id = ?1)`,
		`DELETE FROM reports WHERE content_kind = 'deck' AND content_id IN (SELECT id FROM shared_decks WHERE group_id = ?1)`,
		`DELETE FROM shared_decks WHERE group_id = ?1`,
	} {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return fmt.Errorf("delete group shared decks: %w", err)
		}
	}
	// Its challenges (#334, migration 101) with every target, and its switch.
	for _, q := range []string{
		`DELETE FROM challenge_members WHERE challenge_id IN (SELECT id FROM challenges WHERE group_id = ?1)`,
		`DELETE FROM challenges WHERE group_id = ?1`,
		`DELETE FROM challenge_group_settings WHERE group_id = ?1`,
	} {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return fmt.Errorf("delete group challenges: %w", err)
		}
	}
	// Its library shares (#322, migration 095): a book shared with no other
	// group is no longer shared, so its reports and hidden marks go (as
	// libraryshare.RemoveFromGroup does); members' linked copies are pruned
	// when they next read. Its journal share targets (#59, migration 094):
	// the shares stay with their other targets.
	for _, q := range []string{
		`DELETE FROM reports WHERE content_kind = 'book' AND content_id IN (SELECT book_id FROM library_shares WHERE group_id = ?1)
			AND content_id NOT IN (SELECT book_id FROM library_shares WHERE group_id <> ?1)`,
		`DELETE FROM hidden_content WHERE content_kind = 'book' AND content_id IN (SELECT book_id FROM library_shares WHERE group_id = ?1)
			AND content_id NOT IN (SELECT book_id FROM library_shares WHERE group_id <> ?1)`,
		`DELETE FROM library_shares WHERE group_id = ?1`,
		`DELETE FROM journal_share_targets WHERE group_id = ?1`,
	} {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return fmt.Errorf("delete group shares: %w", err)
		}
	}
	// Its storage quota (#317, migration 090).
	if _, err := tx.ExecContext(ctx, `DELETE FROM storage_quotas WHERE scope = 'group' AND group_id = ?`, id); err != nil {
		return fmt.Errorf("delete group storage quota: %w", err)
	}
	// Its shared notes (#332, migration 096) with their votes, reports and
	// hidden marks.
	for _, q := range []string{
		`DELETE FROM reports WHERE content_kind = 'note' AND content_id IN (SELECT id FROM shared_notes WHERE group_id = ?1)`,
		`DELETE FROM hidden_content WHERE content_kind = 'note' AND content_id IN (SELECT id FROM shared_notes WHERE group_id = ?1)`,
		`DELETE FROM shared_note_votes WHERE note_id IN (SELECT id FROM shared_notes WHERE group_id = ?1)`,
		`DELETE FROM shared_notes WHERE group_id = ?1`,
	} {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return fmt.Errorf("delete group shared notes: %w", err)
		}
	}
	// Its dictionary corrections (#333, migration 097) with their reports
	// and hidden marks.
	for _, q := range []string{
		`DELETE FROM reports WHERE content_kind = 'correction' AND content_id IN (SELECT id FROM dictionary_corrections WHERE group_id = ?1)`,
		`DELETE FROM hidden_content WHERE content_kind = 'correction' AND content_id IN (SELECT id FROM dictionary_corrections WHERE group_id = ?1)`,
		`DELETE FROM dictionary_corrections WHERE group_id = ?1`,
	} {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return fmt.Errorf("delete group corrections: %w", err)
		}
	}
	// Its assignments (#187, migration 100) with the students' marks.
	for _, q := range classes.ForgetGroupSQL {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return fmt.Errorf("delete group assignments: %w", err)
		}
	}
	// It leaves everyone's activity feed sharing (#335, migration 102).
	if _, err := tx.ExecContext(ctx, activityfeed.ForgetGroupSQL, id); err != nil {
		return fmt.Errorf("delete group feed sharing: %w", err)
	}
	// Its permissions (#319, migration 081).
	if _, err := tx.ExecContext(ctx, `DELETE FROM group_permissions WHERE group_id = ?`, id); err != nil {
		return fmt.Errorf("delete group permissions: %w", err)
	}
	// Its dictionaries (#318, migration 091) go with everything they made.
	for _, q := range pack.PurgeScopedSQL(pack.PurgeGroup) {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return fmt.Errorf("delete group dictionaries: %w", err)
		}
	}
	// Its default profile (#314, migration 087).
	if _, err := tx.ExecContext(ctx, `DELETE FROM group_default_profiles WHERE group_id = ?`, id); err != nil {
		return fmt.Errorf("delete group defaults: %w", err)
	}
	if err := audit(ctx, tx, "group_deleted", actorID, nil, id, map[string]any{"count": members}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete group: %w", err)
	}
	return nil
}

// Members lists a group's members and requests: group admins first, then
// by username.
func (s *Store) Members(ctx context.Context, groupID int64) ([]Member, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT u.id, u.username, m.role, m.status, m.joined_at FROM group_members m JOIN users u ON u.id = m.user_id
		WHERE m.group_id = ? ORDER BY m.status = 'pending', m.role <> 'group_admin', u.username_key, u.id`, groupID)
	if err != nil {
		return nil, fmt.Errorf("list members: %w", err)
	}
	defer rows.Close()
	out := []Member{}
	for rows.Next() {
		var m Member
		var joined sql.NullString
		if err := rows.Scan(&m.ID, &m.Username, &m.Role, &m.Status, &joined); err != nil {
			return nil, fmt.Errorf("scan member: %w", err)
		}
		m.Role = apiRole(m.Role)
		if joined.Valid {
			m.JoinedAt = &joined.String
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// member reads one membership (ErrNotMember).
func member(ctx context.Context, q queryer, groupID, userID int64) (Member, error) {
	var m Member
	var joined sql.NullString
	err := q.QueryRowContext(ctx, `
		SELECT u.id, u.username, m.role, m.status, m.joined_at FROM group_members m JOIN users u ON u.id = m.user_id
		WHERE m.group_id = ? AND m.user_id = ?`, groupID, userID).Scan(&m.ID, &m.Username, &m.Role, &m.Status, &joined)
	if errors.Is(err, sql.ErrNoRows) {
		return Member{}, ErrNotMember
	}
	if err != nil {
		return Member{}, fmt.Errorf("read member: %w", err)
	}
	m.Role = apiRole(m.Role)
	if joined.Valid {
		m.JoinedAt = &joined.String
	}
	return m, nil
}

func groupExists(ctx context.Context, q queryer, id int64) error {
	var one int
	err := q.QueryRowContext(ctx, `SELECT 1 FROM user_groups WHERE id = ?`, id).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("read group: %w", err)
	}
	return nil
}

func activeUser(ctx context.Context, q queryer, userID int64) error {
	var one int
	err := q.QueryRowContext(ctx, `SELECT 1 FROM users WHERE id = ? AND disabled_at IS NULL`, userID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrUserNotFound
	}
	if err != nil {
		return fmt.Errorf("read user: %w", err)
	}
	return nil
}

// SetMember makes userID an active member of the group with role (server
// admin): added at once, a request accepted for them, or the role changed.
// created reports a new membership.
func (s *Store) SetMember(ctx context.Context, actorID, groupID, userID int64, role string) (Member, bool, error) {
	stored := dbRole(role)
	if stored == "" {
		return Member{}, false, fmt.Errorf("%w: role must be member or groupAdmin", ErrInput)
	}
	tx, err := pack.BeginWrite(ctx, s.DB)
	if err != nil {
		return Member{}, false, fmt.Errorf("begin set member: %w", err)
	}
	defer tx.Rollback()
	if err := groupExists(ctx, tx, groupID); err != nil {
		return Member{}, false, err
	}
	if err := activeUser(ctx, tx, userID); err != nil {
		return Member{}, false, err
	}
	cur, err := member(ctx, tx, groupID, userID)
	if err != nil && !errors.Is(err, ErrNotMember) {
		return Member{}, false, err
	}
	created := errors.Is(err, ErrNotMember)
	switch {
	case created || cur.Status == StatusPending:
		if err := auth.ActivateMembership(ctx, tx, groupID, userID, stored); err != nil {
			return Member{}, false, err
		}
		if err := audit(ctx, tx, "group_member_added", actorID, &userID, groupID, map[string]any{"to": role}); err != nil {
			return Member{}, false, err
		}
	case cur.Role != role:
		if _, err := tx.ExecContext(ctx, `UPDATE group_members SET role = ? WHERE group_id = ? AND user_id = ?`, stored, groupID, userID); err != nil {
			return Member{}, false, fmt.Errorf("change role: %w", err)
		}
		if err := audit(ctx, tx, "group_role_changed", actorID, &userID, groupID, map[string]any{"to": role}); err != nil {
			return Member{}, false, err
		}
	}
	m, err := member(ctx, tx, groupID, userID)
	if err != nil {
		return Member{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return Member{}, false, fmt.Errorf("commit set member: %w", err)
	}
	return m, created, nil
}

// Request asks an existing account, named by its exact username, to join
// the group (a group admin): a pending membership the person accepts or
// declines. Someone already in the group (active or pending) is returned
// as is (created false). ErrUserNotFound for an unknown or disabled name.
func (s *Store) Request(ctx context.Context, actorID, groupID int64, username string) (Member, bool, error) {
	tx, err := pack.BeginWrite(ctx, s.DB)
	if err != nil {
		return Member{}, false, fmt.Errorf("begin request: %w", err)
	}
	defer tx.Rollback()
	if err := groupExists(ctx, tx, groupID); err != nil {
		return Member{}, false, err
	}
	var userID int64
	err = tx.QueryRowContext(ctx, `SELECT id FROM users WHERE username_key = ? AND disabled_at IS NULL`,
		model.UsernameKey(strings.TrimSpace(username))).Scan(&userID)
	if errors.Is(err, sql.ErrNoRows) {
		return Member{}, false, ErrUserNotFound
	}
	if err != nil {
		return Member{}, false, fmt.Errorf("find user: %w", err)
	}
	if m, err := member(ctx, tx, groupID, userID); err == nil {
		return m, false, nil
	} else if !errors.Is(err, ErrNotMember) {
		return Member{}, false, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO group_members (group_id, user_id, role, status, created_at) VALUES (?, ?, 'member', 'pending', ?)`,
		groupID, userID, s.now()); err != nil {
		return Member{}, false, fmt.Errorf("insert request: %w", err)
	}
	if err := audit(ctx, tx, "group_member_requested", actorID, &userID, groupID, nil); err != nil {
		return Member{}, false, err
	}
	m, err := member(ctx, tx, groupID, userID)
	if err != nil {
		return Member{}, false, err
	}
	if err := tx.Commit(); err != nil {
		return Member{}, false, fmt.Errorf("commit request: %w", err)
	}
	return m, true, nil
}

// Remove takes userID out of the group (or withdraws a request). A group
// admin (byGroupAdmin) removes plain members and requests only: another
// group admin is ErrNotAllowed, themselves ErrSelf (leave instead). A server
// admin removes anyone, the last group admin included.
func (s *Store) Remove(ctx context.Context, actorID, groupID, userID int64, byGroupAdmin bool) error {
	tx, err := pack.BeginWrite(ctx, s.DB)
	if err != nil {
		return fmt.Errorf("begin remove: %w", err)
	}
	defer tx.Rollback()
	if err := groupExists(ctx, tx, groupID); err != nil {
		return err
	}
	cur, err := member(ctx, tx, groupID, userID)
	if err != nil {
		return err
	}
	if byGroupAdmin {
		if userID == actorID {
			return ErrSelf
		}
		if cur.Role == RoleGroupAdmin && cur.Status == StatusActive {
			return ErrNotAllowed
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM group_members WHERE group_id = ? AND user_id = ?`, groupID, userID); err != nil {
		return fmt.Errorf("remove member: %w", err)
	}
	if _, err := tx.ExecContext(ctx, classes.ForgetMemberSQL, groupID, userID); err != nil {
		return fmt.Errorf("remove member's assignment marks: %w", err)
	}
	// The group leaves their activity feed sharing (#335).
	if _, err := tx.ExecContext(ctx, activityfeed.ForgetMemberSQL, groupID, userID); err != nil {
		return fmt.Errorf("remove member's feed sharing: %w", err)
	}
	if err := audit(ctx, tx, "group_member_removed", actorID, &userID, groupID, nil); err != nil {
		return err
	}
	return tx.Commit()
}

// Leave takes the caller out of a group, or declines a request. A member
// of a locked group gets ErrLocked; the last active group admin gets
// ErrLastGroupAdmin. One guarded statement decides, so two group admins
// leaving at once cannot both go.
func (s *Store) Leave(ctx context.Context, userID, groupID int64) error {
	tx, err := pack.BeginWrite(ctx, s.DB)
	if err != nil {
		return fmt.Errorf("begin leave: %w", err)
	}
	defer tx.Rollback()
	st, err := standing(ctx, tx, groupID, userID)
	if err != nil {
		return err
	}
	if st.Status == "" {
		return ErrNotMember
	}
	res, err := tx.ExecContext(ctx, `
		DELETE FROM group_members WHERE group_id = ?1 AND user_id = ?2 AND (
			status = 'pending'
			OR (role = 'member' AND NOT (SELECT locked FROM user_groups WHERE id = ?1))
			OR (role = 'group_admin' AND EXISTS (SELECT 1 FROM group_members o WHERE o.group_id = ?1 AND o.user_id <> ?2
				AND o.role = 'group_admin' AND o.status = 'active')))`, groupID, userID)
	if err != nil {
		return fmt.Errorf("leave: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		if st.Role == RoleGroupAdmin {
			return ErrLastGroupAdmin
		}
		return ErrLocked
	}
	// Their own marks of the group's assignments (#187) go with them.
	if _, err := tx.ExecContext(ctx, classes.ForgetMemberSQL, groupID, userID); err != nil {
		return fmt.Errorf("leave: assignment marks: %w", err)
	}
	// The group leaves their activity feed sharing (#335).
	if _, err := tx.ExecContext(ctx, activityfeed.ForgetMemberSQL, groupID, userID); err != nil {
		return fmt.Errorf("leave: feed sharing: %w", err)
	}
	action := "group_member_left"
	if st.Status == StatusPending {
		action = "group_member_declined"
	}
	if err := audit(ctx, tx, action, userID, &userID, groupID, nil); err != nil {
		return err
	}
	return tx.Commit()
}

// Accept turns the caller's request into an active membership. Accepting
// an active membership again is a no-op; no row at all is ErrNotMember.
func (s *Store) Accept(ctx context.Context, userID, groupID int64) error {
	tx, err := pack.BeginWrite(ctx, s.DB)
	if err != nil {
		return fmt.Errorf("begin accept: %w", err)
	}
	defer tx.Rollback()
	st, err := standing(ctx, tx, groupID, userID)
	if err != nil {
		return err
	}
	switch st.Status {
	case "":
		return ErrNotMember
	case StatusActive:
		return nil
	}
	if err := auth.ActivateMembership(ctx, tx, groupID, userID, dbRole(st.Role)); err != nil {
		return err
	}
	if err := audit(ctx, tx, "group_member_accepted", userID, &userID, groupID, nil); err != nil {
		return err
	}
	return tx.Commit()
}

// standing reads a user's place in a group; ErrNotFound when the group
// does not exist.
func standing(ctx context.Context, q queryer, groupID, userID int64) (Standing, error) {
	var st Standing
	var role, status sql.NullString
	err := q.QueryRowContext(ctx, `
		SELECT g.locked, m.role, m.status FROM user_groups g
		LEFT JOIN group_members m ON m.group_id = g.id AND m.user_id = ?2 WHERE g.id = ?1`, groupID, userID).Scan(&st.Locked, &role, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return Standing{}, ErrNotFound
	}
	if err != nil {
		return Standing{}, fmt.Errorf("read standing: %w", err)
	}
	if status.Valid {
		st.Status = status.String
		st.Role = apiRole(role.String)
	}
	return st, nil
}

// StandingOf is a user's place in a group: the authorization helper every
// group route starts with. A missing group and no membership both come back
// as Status "" (the API answers 404 for both).
func StandingOf(ctx context.Context, q queryer, groupID, userID int64) (Standing, error) {
	st, err := standing(ctx, q, groupID, userID)
	if errors.Is(err, ErrNotFound) {
		return Standing{}, nil
	}
	return st, err
}

// ActiveMemberships are the user's active memberships in join order: the
// order group defaults apply in (#314) and the groups whose permissions
// combine (#319).
func ActiveMemberships(ctx context.Context, q queryer, userID int64) ([]Membership, error) {
	rows, err := q.QueryContext(ctx, `SELECT group_id, role, join_seq FROM group_members WHERE user_id = ? AND status = 'active' ORDER BY join_seq`, userID)
	if err != nil {
		return nil, fmt.Errorf("list memberships: %w", err)
	}
	defer rows.Close()
	out := []Membership{}
	for rows.Next() {
		var m Membership
		if err := rows.Scan(&m.GroupID, &m.Role, &m.JoinSeq); err != nil {
			return nil, err
		}
		m.Role = apiRole(m.Role)
		out = append(out, m)
	}
	return out, rows.Err()
}

// IsGroupAdminOf reports whether actorID is an active group admin of a
// group in which userID is an active member: who may see a member's numbers
// (#315) or act as their teacher (#187). Nobody is their own group admin
// here.
func IsGroupAdminOf(ctx context.Context, q queryer, actorID, userID int64) (bool, error) {
	if actorID == userID {
		return false, nil
	}
	var one int
	err := q.QueryRowContext(ctx, `
		SELECT 1 FROM group_members a JOIN group_members m ON m.group_id = a.group_id
		WHERE a.user_id = ? AND a.role = 'group_admin' AND a.status = 'active' AND m.user_id = ? AND m.status = 'active' LIMIT 1`,
		actorID, userID).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("group admin of: %w", err)
	}
	return true, nil
}

// ViewFor is the group as userID sees it (a member or a person asked to
// join); ErrNotMember when they are neither.
func ViewFor(ctx context.Context, q queryer, groupID, userID int64) (View, error) {
	var v View
	var role, status sql.NullString
	var joined sql.NullString
	err := q.QueryRowContext(ctx, `
		SELECT g.id, g.name, g.description, g.locked,
			(SELECT COUNT(*) FROM group_members c WHERE c.group_id = g.id AND c.status = 'active'),
			m.role, m.status, m.joined_at
		FROM user_groups g JOIN group_members m ON m.group_id = g.id AND m.user_id = ?2 WHERE g.id = ?1`,
		groupID, userID).Scan(&v.ID, &v.Name, &v.Description, &v.Locked, &v.MemberCount, &role, &status, &joined)
	if errors.Is(err, sql.ErrNoRows) {
		return View{}, ErrNotMember
	}
	if err != nil {
		return View{}, fmt.Errorf("read group view: %w", err)
	}
	v.Role, v.Status = apiRole(role.String), status.String
	if joined.Valid {
		v.JoinedAt = &joined.String
	}
	rows, err := q.QueryContext(ctx, `
		SELECT u.id, u.username FROM group_members m JOIN users u ON u.id = m.user_id
		WHERE m.group_id = ? AND m.role = 'group_admin' AND m.status = 'active' ORDER BY u.username_key, u.id`, groupID)
	if err != nil {
		return View{}, fmt.Errorf("list group admins: %w", err)
	}
	defer rows.Close()
	v.Admins = []NameRef{}
	for rows.Next() {
		var a NameRef
		if err := rows.Scan(&a.ID, &a.Name); err != nil {
			return View{}, err
		}
		v.Admins = append(v.Admins, a)
	}
	return v, rows.Err()
}

// MyGroups lists the groups userID is in or asked to join: requests first,
// then by name.
func MyGroups(ctx context.Context, q queryer, userID int64) ([]View, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT g.id FROM group_members m JOIN user_groups g ON g.id = m.group_id
		WHERE m.user_id = ? ORDER BY m.status = 'active', g.name_norm, g.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list my groups: %w", err)
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	out := []View{}
	for _, id := range ids {
		v, err := ViewFor(ctx, q, id, userID)
		if errors.Is(err, ErrNotMember) {
			continue // left meanwhile
		}
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// UserGroup is one of a user's memberships as a server admin (the user
// overview) or the user's own backup lists it.
type UserGroup struct {
	ID       int64   `json:"id"`
	Name     string  `json:"name"`
	Role     string  `json:"role"`
	Status   string  `json:"status"`
	JoinedAt *string `json:"joinedAt"`
}

// GroupsOfUser lists every membership and request of userID by group name.
func GroupsOfUser(ctx context.Context, q queryer, userID int64) ([]UserGroup, error) {
	rows, err := q.QueryContext(ctx, `
		SELECT g.id, g.name, m.role, m.status, m.joined_at FROM group_members m JOIN user_groups g ON g.id = m.group_id
		WHERE m.user_id = ? ORDER BY g.name_norm, g.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list user groups: %w", err)
	}
	defer rows.Close()
	out := []UserGroup{}
	for rows.Next() {
		var g UserGroup
		var joined sql.NullString
		if err := rows.Scan(&g.ID, &g.Name, &g.Role, &g.Status, &joined); err != nil {
			return nil, err
		}
		g.Role = apiRole(g.Role)
		if joined.Valid {
			g.JoinedAt = &joined.String
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

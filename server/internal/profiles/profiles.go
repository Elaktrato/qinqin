// Package profiles is a person's profile on one server (#364,
// docs/contracts/profiles/): what they write on it (name, about, face colour,
// the languages shown), who sees each part (the audience table), and how a
// viewer stands to its owner (the relation). The numbers a profile shows
// (streak, today's goal, this week, the course) are #236's, computed on
// request by internal/friends.
//
// The audiences live in #236's friend_sharing row (migration 116): the four
// friend switches became the audiences of their parts, so a switch that was
// on reads as Friends and nobody sees more than before.
//
// Who may reach whom (#329's safety.CanInteract and #319's social key) is the
// API's decision, made before a profile is answered.
package profiles

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// ErrInput is a value out of its range; the message names it.
var ErrInput = errors.New("profiles: invalid input")

// Limits of what a person writes.
const (
	NameMax      = 40
	AboutMax     = 160
	Tints        = 4
	LanguagesMax = 12
)

// Audience is who sees one part of a profile, widest last.
type Audience int

const (
	OnlyMe   Audience = 0 // the person alone
	Friends  Audience = 1 // their friends
	Groups   Audience = 2 // friends, and the group admins and members their groups already show them
	Everyone Audience = 3 // everyone who can open the profile
)

var audienceNames = []string{"me", "friends", "groups", "everyone"}

// String is the audience's name in the contract.
func (a Audience) String() string {
	if a < OnlyMe || a > Everyone {
		return audienceNames[0]
	}
	return audienceNames[a]
}

// ParseAudience reads an audience's name.
func ParseAudience(s string) (Audience, bool) {
	i := slices.Index(audienceNames, s)
	return Audience(max(i, 0)), i >= 0
}

// AudienceOf reads a stored value; anything out of range is OnlyMe.
func AudienceOf(stored int64) Audience {
	if stored < int64(OnlyMe) || stored > int64(Everyone) {
		return OnlyMe
	}
	return Audience(stored)
}

// MarshalJSON writes the audience's name.
func (a Audience) MarshalJSON() ([]byte, error) { return json.Marshal(a.String()) }

// UnmarshalJSON reads an audience's name; another value is an error.
func (a *Audience) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("%w: an audience is a name", ErrInput)
	}
	v, ok := ParseAudience(s)
	if !ok {
		return fmt.Errorf("%w: audience must be me, friends, groups or everyone", ErrInput)
	}
	*a = v
	return nil
}

// Relation is how a viewer stands to a profile's owner.
type Relation string

const (
	Self      Relation = "self"      // the viewer owns the profile
	Friend    Relation = "friend"    // they are friends
	Group     Relation = "group"     // one of them is a group admin of a group the other is an active member of
	Requester Relation = "requester" // an open friend request between them, either way
	None      Relation = "none"      // the viewer cannot open the profile
)

// ValidRelation reports a relation of the contract.
func ValidRelation(r Relation) bool {
	switch r {
	case Self, Friend, Group, Requester, None:
		return true
	}
	return false
}

// Visible reports whether a part with audience a is shown to a viewer with
// relation r.
func Visible(a Audience, r Relation) bool {
	switch r {
	case Self:
		return true
	case Friend:
		return a >= Friends
	case Group:
		return a >= Groups
	case Requester:
		return a >= Everyone
	}
	return false
}

// PreviewRelation reads the `as` of the preview route: the relations a
// person may preview their own profile as.
func PreviewRelation(as string) (Relation, bool) {
	switch r := Relation(as); r {
	case Friend, Group, Requester:
		return r, true
	}
	return None, false
}

// Parts are the parts of a profile that have an audience, in the order the
// privacy table lists them.
var Parts = []string{"about", "streak", "goal", "week", "course", "shared"}

// Privacy is a person's audience table.
type Privacy struct {
	About  Audience `json:"about"`
	Streak Audience `json:"streak"`
	Goal   Audience `json:"goal"`
	Week   Audience `json:"week"`
	Course Audience `json:"course"`
	// Shared: the decks and named mnemonics the person shared (#364 part 2),
	// as their profile lists them; only what the viewer already sees.
	Shared Audience `json:"shared"`
	// GroupRequests: the person appears in the friend candidates of the group
	// admins and members their groups show them (#236).
	GroupRequests bool `json:"groupRequests"`
}

// DefaultPrivacy is a person without a row: every part only for them, and
// today's friend candidates rule.
func DefaultPrivacy() Privacy { return Privacy{GroupRequests: true} }

// Fields are what a person writes on their profile.
type Fields struct {
	Name      string   `json:"name"`
	About     string   `json:"about"`
	Tint      *int     `json:"tint"`
	Languages []string `json:"languages"`
}

// Clean checks and normalises fields: the name trimmed (no control
// characters), about trimmed (line breaks kept), the tint in range, the
// languages without repeats and each one of the person's workspaces.
func Clean(f Fields, workspaceLanguages []string) (Fields, error) {
	out := Fields{Name: strings.TrimSpace(f.Name), About: strings.TrimSpace(f.About), Tint: f.Tint, Languages: []string{}}
	if !utf8.ValidString(out.Name) || utf8.RuneCountInString(out.Name) > NameMax {
		return Fields{}, fmt.Errorf("%w: name must be at most %d characters", ErrInput, NameMax)
	}
	for _, r := range out.Name {
		if unicode.IsControl(r) {
			return Fields{}, fmt.Errorf("%w: name holds a control character", ErrInput)
		}
	}
	out.About = strings.ReplaceAll(out.About, "\r\n", "\n")
	if !utf8.ValidString(out.About) || utf8.RuneCountInString(out.About) > AboutMax {
		return Fields{}, fmt.Errorf("%w: about must be at most %d characters", ErrInput, AboutMax)
	}
	for _, r := range out.About {
		if unicode.IsControl(r) && r != '\n' {
			return Fields{}, fmt.Errorf("%w: about holds a control character", ErrInput)
		}
	}
	if f.Tint != nil && (*f.Tint < 0 || *f.Tint >= Tints) {
		return Fields{}, fmt.Errorf("%w: tint must be 0 to %d", ErrInput, Tints-1)
	}
	for _, l := range f.Languages {
		if !slices.Contains(workspaceLanguages, l) {
			return Fields{}, fmt.Errorf("%w: language %q is not one of your workspaces", ErrInput, l)
		}
		if !slices.Contains(out.Languages, l) {
			out.Languages = append(out.Languages, l)
		}
	}
	if len(out.Languages) > LanguagesMax {
		return Fields{}, fmt.Errorf("%w: at most %d languages", ErrInput, LanguagesMax)
	}
	return out, nil
}

// Store reads and changes the profiles of one database.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
}

func (s *Store) clock() time.Time {
	if s.Now == nil {
		return time.Now().UTC()
	}
	return s.Now().UTC()
}

func (s *Store) stamp() string { return s.clock().Format(time.RFC3339) }

// PrivacyOf reads a person's audience table (DefaultPrivacy without a row).
func (s *Store) PrivacyOf(ctx context.Context, userID int64) (Privacy, error) {
	var about, streak, goal, week, course, shared int64
	var requests bool
	err := s.DB.QueryRowContext(ctx, `SELECT about, streak, goal, week, course, shared, group_requests <> 0 FROM friend_sharing WHERE user_id = ?`, userID).
		Scan(&about, &streak, &goal, &week, &course, &shared, &requests)
	if errors.Is(err, sql.ErrNoRows) {
		return DefaultPrivacy(), nil
	}
	if err != nil {
		return Privacy{}, fmt.Errorf("profiles: read privacy: %w", err)
	}
	return Privacy{About: AudienceOf(about), Streak: AudienceOf(streak), Goal: AudienceOf(goal), Week: AudienceOf(week),
		Course: AudienceOf(course), Shared: AudienceOf(shared), GroupRequests: requests}, nil
}

// SetPrivacy replaces a person's audience table.
func (s *Store) SetPrivacy(ctx context.Context, userID int64, p Privacy) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO friend_sharing (user_id, streak, goal, week, course, about, shared, group_requests, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET streak = excluded.streak, goal = excluded.goal, week = excluded.week,
		course = excluded.course, about = excluded.about, shared = excluded.shared, group_requests = excluded.group_requests,
		updated_at = excluded.updated_at`,
		userID, int(p.Streak), int(p.Goal), int(p.Week), int(p.Course), int(p.About), int(p.Shared), p.GroupRequests, s.stamp())
	if err != nil {
		return fmt.Errorf("profiles: save privacy: %w", err)
	}
	return nil
}

// FieldsOf reads what a person wrote (empty without a row); the languages
// shown are those of their current workspaces.
func (s *Store) FieldsOf(ctx context.Context, userID int64) (Fields, error) {
	f := Fields{Languages: []string{}}
	var tint sql.NullInt64
	var langs string
	err := s.DB.QueryRowContext(ctx, `SELECT name, about, tint, languages FROM profiles WHERE user_id = ?`, userID).
		Scan(&f.Name, &f.About, &tint, &langs)
	if errors.Is(err, sql.ErrNoRows) {
		return f, nil
	}
	if err != nil {
		return Fields{}, fmt.Errorf("profiles: read: %w", err)
	}
	if tint.Valid {
		v := int(tint.Int64)
		f.Tint = &v
	}
	var stored []string
	if err := json.Unmarshal([]byte(langs), &stored); err != nil {
		stored = nil
	}
	// Only languages the person still has a workspace in: a deleted
	// workspace's language leaves the profile with it.
	have, err := s.WorkspaceLanguages(ctx, userID)
	if err != nil {
		return Fields{}, err
	}
	for _, l := range stored {
		if slices.Contains(have, l) {
			f.Languages = append(f.Languages, l)
		}
	}
	return f, nil
}

// SetFields replaces what a person wrote (already Clean).
func (s *Store) SetFields(ctx context.Context, userID int64, f Fields) error {
	if f.Languages == nil {
		f.Languages = []string{}
	}
	langs, err := json.Marshal(f.Languages)
	if err != nil {
		return err
	}
	var tint any
	if f.Tint != nil {
		tint = *f.Tint
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO profiles (user_id, name, about, tint, languages, updated_at) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET name = excluded.name, about = excluded.about, tint = excluded.tint,
		languages = excluded.languages, updated_at = excluded.updated_at`, userID, f.Name, f.About, tint, string(langs), s.stamp())
	if err != nil {
		return fmt.Errorf("profiles: save: %w", err)
	}
	return nil
}

// WorkspaceLanguages are the distinct languages of a person's workspaces.
func (s *Store) WorkspaceLanguages(ctx context.Context, userID int64) ([]string, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT language FROM workspaces WHERE user_id = ? GROUP BY language ORDER BY MIN(id)`, userID)
	if err != nil {
		return nil, fmt.Errorf("profiles: workspaces: %w", err)
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var l string
		if err := rows.Scan(&l); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// Joined is the month an account was created (YYYY-MM; "" when unknown).
func (s *Store) Joined(ctx context.Context, userID int64) (string, error) {
	var created string
	err := s.DB.QueryRowContext(ctx, `SELECT created_at FROM users WHERE id = ?`, userID).Scan(&created)
	if err != nil {
		return "", fmt.Errorf("profiles: joined: %w", err)
	}
	if len(created) < 7 {
		return "", nil
	}
	return created[:7], nil
}

// Request is the open friend request between a viewer and a profile's
// owner: Incoming when the owner asked the viewer.
type Request struct {
	ID       int64 `json:"id"`
	Incoming bool  `json:"incoming"`
}

// Standing is a viewer's relation to a profile's owner, with the date of
// their friendship or the open request.
type Standing struct {
	Relation     Relation
	FriendsSince *string
	Request      *Request
}

// RequestDays is how long a friend request waits (#236).
const RequestDays = 30

// RelationOf is how viewer stands to owner, from the stored links only
// (friends, groups, requests); blocks and permissions are the caller's.
func (s *Store) RelationOf(ctx context.Context, viewer, owner int64) (Standing, error) {
	if viewer == owner {
		return Standing{Relation: Self}, nil
	}
	var since string
	err := s.DB.QueryRowContext(ctx, `SELECT created_at FROM friends WHERE user_id = ? AND target_id = ?`, viewer, owner).Scan(&since)
	switch {
	case err == nil:
		return Standing{Relation: Friend, FriendsSince: &since}, nil
	case !errors.Is(err, sql.ErrNoRows):
		return Standing{}, fmt.Errorf("profiles: friends: %w", err)
	}
	var one int
	err = s.DB.QueryRowContext(ctx, `SELECT 1 FROM group_members a JOIN group_members b ON b.group_id = a.group_id
		WHERE a.user_id = ? AND b.user_id = ? AND a.status = 'active' AND b.status = 'active'
		AND (a.role = 'group_admin' OR b.role = 'group_admin') LIMIT 1`, viewer, owner).Scan(&one)
	group := err == nil
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return Standing{}, fmt.Errorf("profiles: groups: %w", err)
	}
	var req Request
	var from int64
	cutoff := s.clock().AddDate(0, 0, -RequestDays).Format(time.RFC3339)
	err = s.DB.QueryRowContext(ctx, `SELECT id, user_id FROM friend_requests
		WHERE ((user_id = ?1 AND target_id = ?2) OR (user_id = ?2 AND target_id = ?1)) AND created_at >= ?3 ORDER BY id LIMIT 1`,
		viewer, owner, cutoff).Scan(&req.ID, &from)
	switch {
	case err == nil:
		req.Incoming = from == owner
		rel := Requester
		if group {
			rel = Group
		}
		return Standing{Relation: rel, Request: &req}, nil
	case !errors.Is(err, sql.ErrNoRows):
		return Standing{}, fmt.Errorf("profiles: requests: %w", err)
	}
	if group {
		return Standing{Relation: Group}, nil
	}
	return Standing{Relation: None}, nil
}

// GroupRef is a group by id and name.
type GroupRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// SharedGroups are the groups a profile shows its viewer: for the owner
// their active groups; for another person the active groups of both in
// which one of them is a group admin (where #313 already shows them to each
// other), never a plain membership the viewer could not see.
func (s *Store) SharedGroups(ctx context.Context, viewer, owner int64) ([]GroupRef, error) {
	q := `SELECT g.id, g.name FROM group_members a JOIN user_groups g ON g.id = a.group_id
		WHERE a.user_id = ?1 AND a.status = 'active' ORDER BY a.join_seq`
	args := []any{owner}
	if viewer != owner {
		q = `SELECT g.id, g.name FROM group_members a JOIN group_members b ON b.group_id = a.group_id JOIN user_groups g ON g.id = a.group_id
			WHERE a.user_id = ?1 AND b.user_id = ?2 AND a.status = 'active' AND b.status = 'active'
			AND (a.role = 'group_admin' OR b.role = 'group_admin') ORDER BY g.name COLLATE NOCASE, g.id`
		args = []any{owner, viewer}
	}
	rows, err := s.DB.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("profiles: groups: %w", err)
	}
	defer rows.Close()
	out := []GroupRef{}
	for rows.Next() {
		var g GroupRef
		if err := rows.Scan(&g.ID, &g.Name); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

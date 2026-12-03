// Package challenges is group challenges (#334, docs/contracts/challenges/):
// time-limited challenges of a group (#313) that members join with their own
// target in one of their workspaces. Progress is computed on request from
// each person's event log (progress.go); nothing is published by clients.
//
// The store keeps the data; who may see whom (#329's blocks, #319's social
// key, the group's standing) is the API's decision.
package challenges

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/courses"
	"qinqin/internal/studyday"
)

var (
	// ErrNotFound: no such challenge, target or workspace of the caller.
	ErrNotFound = errors.New("challenges: not found")
	// ErrInput: a value out of its range; the message names it.
	ErrInput = errors.New("challenges: invalid input")
	// ErrTooMany: the group has MaxOpen challenges that have not ended.
	ErrTooMany = errors.New("challenges: too many open challenges")
)

const (
	// MaxName is the longest name (characters).
	MaxName = 80
	// MaxDays is the longest challenge, start and end included.
	MaxDays = 92
	// MaxOpen is how many challenges of a group may not have ended yet.
	MaxOpen = 20
)

// Target kinds (docs/contracts/challenges/kinds.json).
const (
	KindReviews        = "reviews"
	KindReadingMinutes = "readingMinutes"
	KindLessons        = "lessons"
	KindGrammarPoints  = "grammarPoints"
	KindJournalEntries = "journalEntries"
	KindStreakDays     = "streakDays"
	KindCourseUnit     = "courseUnit"
	KindLevel          = "level"
)

// KindSpec is a target kind: the largest amount and whether it is a count
// (counted inside the challenge's days; a shared total may use it).
type KindSpec struct {
	Kind  string `json:"kind"`
	Max   int    `json:"max"`
	Count bool   `json:"count"`
}

// Kinds are the target kinds in display order. A course unit's amount is
// the unit's position, set by the server.
var Kinds = []KindSpec{
	{KindReviews, 100000, true},
	{KindReadingMinutes, 100000, true},
	{KindLessons, 100000, true},
	{KindGrammarPoints, 100000, true},
	{KindJournalEntries, 100000, true},
	{KindStreakDays, MaxDays, false},
	{KindCourseUnit, 2000, false},
	{KindLevel, 20, false},
}

// SpecOf finds a kind.
func SpecOf(kind string) (KindSpec, bool) {
	for _, k := range Kinds {
		if k.Kind == kind {
			return k, true
		}
	}
	return KindSpec{}, false
}

// Notices a participant dismisses.
const (
	NoticeMet      = "met"
	NoticeEndsSoon = "endsSoon"
)

// Store reads and changes the challenges of one database.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
}

func (s *Store) stamp() string {
	now := time.Now()
	if s.Now != nil {
		now = s.Now()
	}
	return now.UTC().Format(time.RFC3339)
}

// Total is a challenge's shared total: one count kind and its amount.
type Total struct {
	Kind   string `json:"kind"`
	Amount int    `json:"amount"`
}

// New is what a creator sets.
type New struct {
	Name    string
	Start   string
	End     string
	Total   *Total
	Ranking bool
}

// Challenge is one stored challenge.
type Challenge struct {
	ID           int64
	GroupID      int64
	GroupName    string
	CreatedBy    int64
	Name         string
	Start        string
	End          string
	Total        *Total
	Ranking      bool
	CreatedAt    string
	Participants int // stored targets (the API counts only the people a viewer sees)
}

func inputf(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInput}, args...)...)
}

func cleanName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > MaxName {
		return "", inputf("name must be 1 to %d characters", MaxName)
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return "", inputf("name holds a control character")
		}
	}
	return s, nil
}

// Create stores a challenge of groupID by userID; today is the creator's
// learner date (the end may not be before it).
func (s *Store) Create(ctx context.Context, userID, groupID int64, in New, today studyday.Date) (int64, error) {
	name, err := cleanName(in.Name)
	if err != nil {
		return 0, err
	}
	start, err1 := studyday.ParseDate(in.Start)
	end, err2 := studyday.ParseDate(in.End)
	if err1 != nil || err2 != nil {
		return 0, inputf("start and end must be dates (YYYY-MM-DD)")
	}
	if end.Before(start) {
		return 0, inputf("the end is before the start")
	}
	if start.DaysUntil(end)+1 > MaxDays {
		return 0, inputf("a challenge lasts at most %d days", MaxDays)
	}
	if end.Before(today) {
		return 0, inputf("the end is in the past")
	}
	var kind any
	var amount any
	if in.Total != nil {
		spec, ok := SpecOf(in.Total.Kind)
		if !ok || !spec.Count {
			return 0, inputf("the total must be a count kind")
		}
		if in.Total.Amount < 1 || in.Total.Amount > spec.Max {
			return 0, inputf("the total must be 1 to %d", spec.Max)
		}
		kind, amount = in.Total.Kind, in.Total.Amount
	}
	// The limit check and the insert are one statement, so parallel creates
	// cannot all pass the count (SQLite runs a write statement alone).
	res, err := s.DB.ExecContext(ctx, `INSERT INTO challenges (group_id, user_id, name, start_date, end_date, total_kind, total_amount, ranking, created_at)
		SELECT ?, ?, ?, ?, ?, ?, ?, ?, ?
		WHERE (SELECT COUNT(*) FROM challenges WHERE group_id = ? AND end_date >= ?) < ?`,
		groupID, userID, name, start.String(), end.String(), kind, amount, in.Ranking, s.stamp(), groupID, today.String(), MaxOpen)
	if err != nil {
		return 0, fmt.Errorf("challenges: create: %w", err)
	}
	if n, err := res.RowsAffected(); err != nil {
		return 0, fmt.Errorf("challenges: create: %w", err)
	} else if n == 0 {
		return 0, ErrTooMany
	}
	return res.LastInsertId()
}

const selectChallenge = `SELECT c.id, c.group_id, g.name, c.user_id, c.name, c.start_date, c.end_date, c.total_kind, c.total_amount, c.ranking, c.created_at,
	(SELECT COUNT(*) FROM challenge_members m WHERE m.challenge_id = c.id)
	FROM challenges c JOIN user_groups g ON g.id = c.group_id`

func scan(sc interface{ Scan(...any) error }) (Challenge, error) {
	var c Challenge
	var kind sql.NullString
	var amount sql.NullInt64
	err := sc.Scan(&c.ID, &c.GroupID, &c.GroupName, &c.CreatedBy, &c.Name, &c.Start, &c.End, &kind, &amount, &c.Ranking, &c.CreatedAt, &c.Participants)
	if kind.Valid && amount.Valid {
		c.Total = &Total{Kind: kind.String, Amount: int(amount.Int64)}
	}
	return c, err
}

// Get reads one challenge.
func (s *Store) Get(ctx context.Context, id int64) (Challenge, error) {
	c, err := scan(s.DB.QueryRowContext(ctx, selectChallenge+` WHERE c.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Challenge{}, ErrNotFound
	}
	if err != nil {
		return Challenge{}, fmt.Errorf("challenges: read: %w", err)
	}
	return c, nil
}

// ForGroups lists the challenges of the groups, newest end first.
func (s *Store) ForGroups(ctx context.Context, groupIDs []int64) ([]Challenge, error) {
	out := []Challenge{}
	if len(groupIDs) == 0 {
		return out, nil
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(groupIDs)), ",")
	args := make([]any, len(groupIDs))
	for i, id := range groupIDs {
		args[i] = id
	}
	rows, err := s.DB.QueryContext(ctx, selectChallenge+` WHERE c.group_id IN (`+marks+`) ORDER BY c.end_date DESC, c.id DESC`, args...)
	if err != nil {
		return nil, fmt.Errorf("challenges: list: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		c, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Delete removes a challenge with its targets.
func (s *Store) Delete(ctx context.Context, id int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM challenge_members WHERE challenge_id = ?`, id); err != nil {
		return fmt.Errorf("challenges: delete: %w", err)
	}
	res, err := tx.ExecContext(ctx, `DELETE FROM challenges WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("challenges: delete: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return tx.Commit()
}

// MembersCreate reports a group's switch (off without a row).
func (s *Store) MembersCreate(ctx context.Context, groupID int64) (bool, error) {
	var on bool
	err := s.DB.QueryRowContext(ctx, `SELECT members_create FROM challenge_group_settings WHERE group_id = ?`, groupID).Scan(&on)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("challenges: settings: %w", err)
	}
	return on, nil
}

// SetMembersCreate sets a group's switch.
func (s *Store) SetMembersCreate(ctx context.Context, groupID int64, on bool) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO challenge_group_settings (group_id, members_create, updated_at) VALUES (?, ?, ?)
		ON CONFLICT (group_id) DO UPDATE SET members_create = excluded.members_create, updated_at = excluded.updated_at`, groupID, on, s.stamp())
	if err != nil {
		return fmt.Errorf("challenges: settings: %w", err)
	}
	return nil
}

// Target is a person's own target.
type Target struct {
	Kind        string `json:"kind"`
	WorkspaceID int64  `json:"workspaceId"`
	Amount      int    `json:"amount"`
	Course      string `json:"course"`
	Unit        string `json:"unit"`
}

// LoadCourse reads and parses an installed course pack; ErrNotFound when
// it is not installed or no longer parses.
func LoadCourse(ctx context.Context, db *sql.DB, packID string) (*courses.Course, error) {
	var raw string
	err := db.QueryRowContext(ctx, `SELECT course_json FROM course_packs WHERE pack_id = ? AND deleted_at IS NULL`, packID).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("challenges: course pack: %w", err)
	}
	c, err := courses.Parse([]byte(raw))
	if err != nil {
		return nil, ErrNotFound
	}
	return c, nil
}

// Join stores (or replaces) userID's target in challenge id. The workspace
// must be the person's (ErrNotFound otherwise); a course target names an
// installed course and one of its units, and its amount becomes the unit's
// position.
func (s *Store) Join(ctx context.Context, id, userID int64, t Target) error {
	spec, ok := SpecOf(t.Kind)
	if !ok {
		return inputf("unknown kind")
	}
	var owner int64
	err := s.DB.QueryRowContext(ctx, `SELECT user_id FROM workspaces WHERE id = ?`, t.WorkspaceID).Scan(&owner)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && owner != userID) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("challenges: workspace: %w", err)
	}
	if t.Kind == KindCourseUnit {
		c, err := LoadCourse(ctx, s.DB, t.Course)
		if errors.Is(err, ErrNotFound) {
			return inputf("no such course")
		}
		if err != nil {
			return err
		}
		if t.Amount = UnitPosition(c, t.Unit); t.Amount == 0 {
			return inputf("no such unit in the course")
		}
	} else {
		t.Course, t.Unit = "", ""
	}
	if t.Amount < 1 || t.Amount > spec.Max {
		return inputf("amount must be 1 to %d", spec.Max)
	}
	if _, err := s.Get(ctx, id); err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO challenge_members (challenge_id, user_id, workspace_id, kind, amount, course, unit, joined_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (challenge_id, user_id) DO UPDATE SET workspace_id = excluded.workspace_id, kind = excluded.kind,
		amount = excluded.amount, course = excluded.course, unit = excluded.unit, met_seen = 0`,
		id, userID, t.WorkspaceID, t.Kind, t.Amount, t.Course, t.Unit, s.stamp())
	if err != nil {
		return fmt.Errorf("challenges: join: %w", err)
	}
	return nil
}

// Leave removes userID's target.
func (s *Store) Leave(ctx context.Context, id, userID int64) error {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM challenge_members WHERE challenge_id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return fmt.Errorf("challenges: leave: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Member is one participant.
type Member struct {
	UserID   int64
	Username string
	Language string // the target workspace's language
	Target   Target
	MetSeen  bool
	EndSeen  bool
	JoinedAt string
}

const selectMember = `SELECT m.user_id, u.username, w.language, m.workspace_id, m.kind, m.amount, m.course, m.unit, m.met_seen, m.end_seen, m.joined_at
	FROM challenge_members m JOIN users u ON u.id = m.user_id JOIN workspaces w ON w.id = m.workspace_id`

func scanMember(sc interface{ Scan(...any) error }) (Member, error) {
	var m Member
	err := sc.Scan(&m.UserID, &m.Username, &m.Language, &m.Target.WorkspaceID, &m.Target.Kind, &m.Target.Amount, &m.Target.Course, &m.Target.Unit, &m.MetSeen, &m.EndSeen, &m.JoinedAt)
	return m, err
}

// Members lists a challenge's participants by user name.
func (s *Store) Members(ctx context.Context, id int64) ([]Member, error) {
	rows, err := s.DB.QueryContext(ctx, selectMember+` WHERE m.challenge_id = ? ORDER BY u.username COLLATE NOCASE, m.user_id`, id)
	if err != nil {
		return nil, fmt.Errorf("challenges: members: %w", err)
	}
	defer rows.Close()
	out := []Member{}
	for rows.Next() {
		m, err := scanMember(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// MemberOf is userID's target in a challenge, nil when they have not joined.
func (s *Store) MemberOf(ctx context.Context, id, userID int64) (*Member, error) {
	m, err := scanMember(s.DB.QueryRowContext(ctx, selectMember+` WHERE m.challenge_id = ? AND m.user_id = ?`, id, userID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("challenges: member: %w", err)
	}
	return &m, nil
}

// Seen dismisses one of userID's notices of a challenge.
func (s *Store) Seen(ctx context.Context, id, userID int64, notice string) error {
	var col string
	switch notice {
	case NoticeMet:
		col = "met_seen"
	case NoticeEndsSoon:
		col = "end_seen"
	default:
		return inputf("notice must be met or endsSoon")
	}
	res, err := s.DB.ExecContext(ctx, `UPDATE challenge_members SET `+col+` = 1 WHERE challenge_id = ? AND user_id = ?`, id, userID)
	if err != nil {
		return fmt.Errorf("challenges: seen: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

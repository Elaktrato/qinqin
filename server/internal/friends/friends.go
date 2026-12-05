// Package friends is studying together on one server (#236,
// docs/contracts/friends/): friend requests, friendships, what each person
// shares with their friends, nudges and one shared goal per pair. The
// numbers a person shares are computed on request from their event log
// (numbers.go).
//
// The store keeps the data; who may reach whom (#329's safety.CanInteract
// and #319's social key) is the API's decision, made before each call that
// reaches another person.
package friends

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	// ErrNotFound: no such request, friend, nudge or goal of the caller.
	ErrNotFound = errors.New("friends: not found")
	// ErrInput: a value out of its range; the message names it.
	ErrInput = errors.New("friends: invalid input")
	// ErrTooMany: the caller (or the other person) has MaxFriends friends.
	ErrTooMany = errors.New("friends: too many friends")
)

const (
	// MaxFriends is how many friends one person may have.
	MaxFriends = 100
	// RequestDays is how long a request waits for an answer.
	RequestDays = 30
	// MaxLabel is the longest name or email a request keeps (characters).
	MaxLabel = 254
	// MinGoalMinutes and MaxGoalMinutes bound a shared goal.
	MinGoalMinutes = 5
	MaxGoalMinutes = 240
)

// Nudge kinds.
const (
	NudgeKeepGoing     = "keepGoing"
	NudgeStudyTogether = "studyTogether"
)

// ValidNudge reports a nudge kind.
func ValidNudge(kind string) bool { return kind == NudgeKeepGoing || kind == NudgeStudyTogether }

// Store reads and changes the friends data of one database.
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

// Sharing is what a person shows every friend; all false by default.
type Sharing struct {
	Streak bool `json:"streak"`
	Goal   bool `json:"goal"`
	Week   bool `json:"week"`
	Course bool `json:"course"`
}

// Any reports whether anything is shared.
func (s Sharing) Any() bool { return s.Streak || s.Goal || s.Week || s.Course }

// SharingOf reads a person's switches (all off without a row).
func (s *Store) SharingOf(ctx context.Context, userID int64) (Sharing, error) {
	var sh Sharing
	// The columns hold an audience since #364 (0 only me, 1 friends, wider
	// above): a friend sees every item shared with friends or wider.
	err := s.DB.QueryRowContext(ctx, `SELECT streak >= 1, goal >= 1, week >= 1, course >= 1 FROM friend_sharing WHERE user_id = ?`, userID).
		Scan(&sh.Streak, &sh.Goal, &sh.Week, &sh.Course)
	if errors.Is(err, sql.ErrNoRows) {
		return Sharing{}, nil
	}
	if err != nil {
		return Sharing{}, fmt.Errorf("friends: read sharing: %w", err)
	}
	return sh, nil
}

// SetSharing sets a person's switches: off is only me, on is friends, or
// the wider audience the item already has (#364's privacy table).
func (s *Store) SetSharing(ctx context.Context, userID int64, sh Sharing) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO friend_sharing (user_id, streak, goal, week, course, updated_at) VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET
		streak = CASE WHEN excluded.streak = 0 THEN 0 ELSE MAX(friend_sharing.streak, 1) END,
		goal = CASE WHEN excluded.goal = 0 THEN 0 ELSE MAX(friend_sharing.goal, 1) END,
		week = CASE WHEN excluded.week = 0 THEN 0 ELSE MAX(friend_sharing.week, 1) END,
		course = CASE WHEN excluded.course = 0 THEN 0 ELSE MAX(friend_sharing.course, 1) END,
		updated_at = excluded.updated_at`, userID, sh.Streak, sh.Goal, sh.Week, sh.Course, s.stamp())
	if err != nil {
		return fmt.Errorf("friends: save sharing: %w", err)
	}
	return nil
}

// CleanLabel checks what a person typed to find someone: 1..MaxLabel
// characters, no control characters, trimmed.
func CleanLabel(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > MaxLabel {
		return "", fmt.Errorf("%w: name must be 1 to %d characters", ErrInput, MaxLabel)
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return "", fmt.Errorf("%w: name holds a control character", ErrInput)
		}
	}
	return s, nil
}

// Friend is one friend as the caller sees them.
type Friend struct {
	UserID   int64  `json:"userId"`
	Username string `json:"username"`
	Muted    bool   `json:"muted"`
	Since    string `json:"since"`
}

// Friends lists the caller's friends by user name.
func (s *Store) Friends(ctx context.Context, userID int64) ([]Friend, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT f.target_id, u.username, f.muted, f.created_at FROM friends f JOIN users u ON u.id = f.target_id
		WHERE f.user_id = ? ORDER BY u.username COLLATE NOCASE, f.target_id`, userID)
	if err != nil {
		return nil, fmt.Errorf("friends: list: %w", err)
	}
	defer rows.Close()
	out := []Friend{}
	for rows.Next() {
		var f Friend
		if err := rows.Scan(&f.UserID, &f.Username, &f.Muted, &f.Since); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// AreFriends reports a friendship.
func (s *Store) AreFriends(ctx context.Context, a, b int64) (bool, error) {
	var n int
	if err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM friends WHERE user_id = ? AND target_id = ?`, a, b).Scan(&n); err != nil {
		return false, fmt.Errorf("friends: read: %w", err)
	}
	return n > 0, nil
}

func count(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, query string, args ...any) (int, error) {
	var n int
	err := q.QueryRowContext(ctx, query, args...).Scan(&n)
	return n, err
}

// Incoming is a request to the caller.
type Incoming struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"userId"`
	Username  string `json:"username"`
	CreatedAt string `json:"createdAt"`
}

// Outgoing is a request by the caller, shown as they typed it.
type Outgoing struct {
	ID        int64  `json:"id"`
	Label     string `json:"label"`
	CreatedAt string `json:"createdAt"`
}

func (s *Store) cutoff() string {
	return s.clock().AddDate(0, 0, -RequestDays).Format(time.RFC3339)
}

// prune removes the requests that waited longer than RequestDays.
func (s *Store) prune(ctx context.Context) error {
	_, err := s.DB.ExecContext(ctx, `DELETE FROM friend_requests WHERE created_at < ?`, s.cutoff())
	return err
}

// Requests lists the caller's waiting requests, both ways.
func (s *Store) Requests(ctx context.Context, userID int64) ([]Incoming, []Outgoing, error) {
	if err := s.prune(ctx); err != nil {
		return nil, nil, fmt.Errorf("friends: prune: %w", err)
	}
	in := []Incoming{}
	rows, err := s.DB.QueryContext(ctx, `SELECT r.id, r.user_id, u.username, r.created_at FROM friend_requests r JOIN users u ON u.id = r.user_id
		WHERE r.target_id = ? ORDER BY r.id`, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("friends: requests: %w", err)
	}
	for rows.Next() {
		var r Incoming
		if err := rows.Scan(&r.ID, &r.UserID, &r.Username, &r.CreatedAt); err != nil {
			rows.Close()
			return nil, nil, err
		}
		in = append(in, r)
	}
	rows.Close()
	out := []Outgoing{}
	rows, err = s.DB.QueryContext(ctx, `SELECT id, label, created_at FROM friend_requests WHERE user_id = ? ORDER BY id`, userID)
	if err != nil {
		return nil, nil, fmt.Errorf("friends: requests: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var r Outgoing
		if err := rows.Scan(&r.ID, &r.Label, &r.CreatedAt); err != nil {
			return nil, nil, err
		}
		out = append(out, r)
	}
	return in, out, rows.Err()
}

// Request stores a request from userID to targetID (0: nobody, a request
// that looks sent but reached no one) under label. Asking a friend again,
// or repeating a waiting request, changes nothing. When targetID already
// asked userID, the two become friends at once (friends true).
func (s *Store) Request(ctx context.Context, userID, targetID int64, label string) (friends bool, err error) {
	if targetID == userID {
		return false, fmt.Errorf("%w: you cannot ask yourself", ErrInput)
	}
	if err := s.prune(ctx); err != nil {
		return false, fmt.Errorf("friends: prune: %w", err)
	}
	if targetID == 0 {
		_, err := s.DB.ExecContext(ctx, `INSERT INTO friend_requests (user_id, target_id, label, created_at) VALUES (?, NULL, ?, ?)`, userID, label, s.stamp())
		return false, err
	}
	if ok, err := s.AreFriends(ctx, userID, targetID); err != nil || ok {
		return false, err
	}
	var reverse int64
	err = s.DB.QueryRowContext(ctx, `SELECT id FROM friend_requests WHERE user_id = ? AND target_id = ? ORDER BY id LIMIT 1`, targetID, userID).Scan(&reverse)
	switch {
	case err == nil:
		return true, s.befriend(ctx, userID, targetID)
	case !errors.Is(err, sql.ErrNoRows):
		return false, fmt.Errorf("friends: read request: %w", err)
	}
	n, err := count(ctx, s.DB, `SELECT COUNT(*) FROM friend_requests WHERE user_id = ? AND target_id = ?`, userID, targetID)
	if err != nil || n > 0 {
		return false, err
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO friend_requests (user_id, target_id, label, created_at) VALUES (?, ?, ?, ?)`, userID, targetID, label, s.stamp())
	return false, err
}

// IncomingFrom is the sender of the caller's request id; ErrNotFound when
// it is not a request to the caller.
func (s *Store) IncomingFrom(ctx context.Context, userID, id int64) (int64, error) {
	var from int64
	err := s.DB.QueryRowContext(ctx, `SELECT user_id FROM friend_requests WHERE id = ? AND target_id = ? AND created_at >= ?`, id, userID, s.cutoff()).Scan(&from)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	return from, err
}

// Accept makes the caller and the sender of request id friends.
func (s *Store) Accept(ctx context.Context, userID, id int64) error {
	from, err := s.IncomingFrom(ctx, userID, id)
	if err != nil {
		return err
	}
	return s.befriend(ctx, userID, from)
}

// befriend links a and b both ways and removes their requests to each
// other; ErrTooMany when either has MaxFriends.
func (s *Store) befriend(ctx context.Context, a, b int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, id := range []int64{a, b} {
		n, err := count(ctx, tx, `SELECT COUNT(*) FROM friends WHERE user_id = ?`, id)
		if err != nil {
			return fmt.Errorf("friends: count: %w", err)
		}
		if n >= MaxFriends {
			return ErrTooMany
		}
	}
	now := s.stamp()
	for _, pair := range [][2]int64{{a, b}, {b, a}} {
		if _, err := tx.ExecContext(ctx, `INSERT INTO friends (user_id, target_id, created_at) VALUES (?, ?, ?) ON CONFLICT DO NOTHING`, pair[0], pair[1], now); err != nil {
			return fmt.Errorf("friends: link: %w", err)
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM friend_requests WHERE (user_id = ?1 AND target_id = ?2) OR (user_id = ?2 AND target_id = ?1)`, a, b); err != nil {
		return fmt.Errorf("friends: requests: %w", err)
	}
	return tx.Commit()
}

// DeleteRequest declines a request to the caller or cancels one of theirs.
func (s *Store) DeleteRequest(ctx context.Context, userID, id int64) error {
	res, err := s.DB.ExecContext(ctx, `DELETE FROM friend_requests WHERE id = ? AND (user_id = ?2 OR target_id = ?2)`, id, userID)
	if err != nil {
		return fmt.Errorf("friends: delete request: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Unfriend ends a friendship both ways, with the pair's nudges and goal.
func (s *Store) Unfriend(ctx context.Context, userID, friendID int64) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `DELETE FROM friends WHERE (user_id = ?1 AND target_id = ?2) OR (user_id = ?2 AND target_id = ?1)`, userID, friendID)
	if err != nil {
		return fmt.Errorf("friends: unfriend: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	for _, q := range []string{
		`DELETE FROM friend_nudges WHERE (user_id = ?1 AND target_id = ?2) OR (user_id = ?2 AND target_id = ?1)`,
		`DELETE FROM friend_goals WHERE (user_id = ?1 AND target_id = ?2) OR (user_id = ?2 AND target_id = ?1)`,
	} {
		if _, err := tx.ExecContext(ctx, q, userID, friendID); err != nil {
			return fmt.Errorf("friends: unfriend: %w", err)
		}
	}
	return tx.Commit()
}

// SetMuted mutes or unmutes the nudges of a friend.
func (s *Store) SetMuted(ctx context.Context, userID, friendID int64, muted bool) error {
	res, err := s.DB.ExecContext(ctx, `UPDATE friends SET muted = ? WHERE user_id = ? AND target_id = ?`, muted, userID, friendID)
	if err != nil {
		return fmt.Errorf("friends: mute: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// Nudge sends a nudge to a friend, replacing an unseen one of the same
// sender. A friend who muted the sender gets nothing (no error: the sender
// is not told). ErrNotFound for someone who is not a friend.
func (s *Store) Nudge(ctx context.Context, userID, friendID int64, kind string) error {
	if !ValidNudge(kind) {
		return fmt.Errorf("%w: kind must be keepGoing or studyTogether", ErrInput)
	}
	var muted bool
	err := s.DB.QueryRowContext(ctx, `SELECT muted FROM friends WHERE user_id = ? AND target_id = ?`, friendID, userID).Scan(&muted)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("friends: nudge: %w", err)
	}
	if muted {
		return nil
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `DELETE FROM friend_nudges WHERE user_id = ? AND target_id = ? AND seen_at IS NULL`, userID, friendID); err != nil {
		return fmt.Errorf("friends: nudge: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO friend_nudges (user_id, target_id, kind, created_at) VALUES (?, ?, ?, ?)`, userID, friendID, kind, s.stamp()); err != nil {
		return fmt.Errorf("friends: nudge: %w", err)
	}
	return tx.Commit()
}

// NudgeView is an unseen nudge to the caller.
type NudgeView struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"userId"`
	Username  string `json:"username"`
	Kind      string `json:"kind"`
	CreatedAt string `json:"createdAt"`
}

// Nudges lists the caller's unseen nudges from friends, oldest first.
func (s *Store) Nudges(ctx context.Context, userID int64) ([]NudgeView, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT n.id, n.user_id, u.username, n.kind, n.created_at FROM friend_nudges n
		JOIN users u ON u.id = n.user_id JOIN friends f ON f.user_id = n.target_id AND f.target_id = n.user_id
		WHERE n.target_id = ? AND n.seen_at IS NULL AND f.muted = 0 ORDER BY n.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("friends: nudges: %w", err)
	}
	defer rows.Close()
	out := []NudgeView{}
	for rows.Next() {
		var n NudgeView
		if err := rows.Scan(&n.ID, &n.UserID, &n.Username, &n.Kind, &n.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// SeeNudge marks the caller's nudge seen; ErrNotFound for another's.
func (s *Store) SeeNudge(ctx context.Context, userID, id int64) error {
	res, err := s.DB.ExecContext(ctx, `UPDATE friend_nudges SET seen_at = ? WHERE id = ? AND target_id = ? AND seen_at IS NULL`, s.stamp(), id, userID)
	if err != nil {
		return fmt.Errorf("friends: see nudge: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		var one int
		if err := s.DB.QueryRowContext(ctx, `SELECT 1 FROM friend_nudges WHERE id = ? AND target_id = ?`, id, userID).Scan(&one); err != nil {
			return ErrNotFound
		}
	}
	return nil
}

// Goal is the shared goal of a pair.
type Goal struct {
	Minutes    int    `json:"minutes"`
	Week       string `json:"week"`
	ProposedBy int64  `json:"proposedBy"`
	Accepted   bool   `json:"accepted"`
}

func pair(a, b int64) (int64, int64) {
	if a < b {
		return a, b
	}
	return b, a
}

// GoalOf is the pair's shared goal; nil when there is none or its week is
// before week (the earlier of the two people's current weeks).
func (s *Store) GoalOf(ctx context.Context, a, b int64, week string) (*Goal, error) {
	lo, hi := pair(a, b)
	var g Goal
	var accepted sql.NullString
	err := s.DB.QueryRowContext(ctx, `SELECT minutes, week, proposed_by, accepted_at FROM friend_goals WHERE user_id = ? AND target_id = ?`, lo, hi).
		Scan(&g.Minutes, &g.Week, &g.ProposedBy, &accepted)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("friends: goal: %w", err)
	}
	if g.Week < week {
		return nil, nil
	}
	g.Accepted = accepted.Valid
	return &g, nil
}

// SetGoal proposes minutes a day for week (the caller's current Monday)
// to a friend, or accepts the friend's waiting proposal when it has the same
// minutes. shown is the week the caller's list shows goals from (the
// earlier of the two people's current weeks, as GoalOf takes it): a
// proposal shown there is accepted with its own week, so two friends in
// different ISO weeks (time zones) can still accept each other's goal.
// ErrNotFound for someone who is not a friend.
func (s *Store) SetGoal(ctx context.Context, userID, friendID int64, minutes int, week, shown string) (Goal, error) {
	if minutes < MinGoalMinutes || minutes > MaxGoalMinutes {
		return Goal{}, fmt.Errorf("%w: minutes must be %d to %d", ErrInput, MinGoalMinutes, MaxGoalMinutes)
	}
	if ok, err := s.AreFriends(ctx, userID, friendID); err != nil {
		return Goal{}, err
	} else if !ok {
		return Goal{}, ErrNotFound
	}
	if shown > week {
		shown = week
	}
	cur, err := s.GoalOf(ctx, userID, friendID, shown)
	if err != nil {
		return Goal{}, err
	}
	lo, hi := pair(userID, friendID)
	now := s.stamp()
	if cur != nil && cur.ProposedBy == friendID && !cur.Accepted && cur.Minutes == minutes {
		if _, err := s.DB.ExecContext(ctx, `UPDATE friend_goals SET accepted_at = ? WHERE user_id = ? AND target_id = ?`, now, lo, hi); err != nil {
			return Goal{}, fmt.Errorf("friends: accept goal: %w", err)
		}
		cur.Accepted = true
		return *cur, nil
	}
	if cur != nil && cur.Accepted && cur.Minutes == minutes && cur.Week == week {
		return *cur, nil
	}
	_, err = s.DB.ExecContext(ctx, `INSERT INTO friend_goals (user_id, target_id, proposed_by, minutes, week, accepted_at, created_at) VALUES (?, ?, ?, ?, ?, NULL, ?)
		ON CONFLICT (user_id, target_id) DO UPDATE SET proposed_by = excluded.proposed_by, minutes = excluded.minutes, week = excluded.week,
		accepted_at = NULL, created_at = excluded.created_at`, lo, hi, userID, minutes, week, now)
	if err != nil {
		return Goal{}, fmt.Errorf("friends: goal: %w", err)
	}
	return Goal{Minutes: minutes, Week: week, ProposedBy: userID}, nil
}

// EndGoal removes the pair's shared goal (204 also without one, as long as
// the two are friends).
func (s *Store) EndGoal(ctx context.Context, userID, friendID int64) error {
	if ok, err := s.AreFriends(ctx, userID, friendID); err != nil {
		return err
	} else if !ok {
		return ErrNotFound
	}
	lo, hi := pair(userID, friendID)
	_, err := s.DB.ExecContext(ctx, `DELETE FROM friend_goals WHERE user_id = ? AND target_id = ?`, lo, hi)
	return err
}

// Candidate is a person the caller's groups already show them.
type Candidate struct {
	UserID   int64  `json:"userId"`
	Username string `json:"username"`
}

// Candidates are the people #313 shows the caller (the group admins of
// their active groups, the members of groups they lead), not yet friends
// and not asked, active accounts only, without those who turned "friend
// requests from group members" off (#364).
func (s *Store) Candidates(ctx context.Context, userID int64) ([]Candidate, error) {
	rows, err := s.DB.QueryContext(ctx, `
		SELECT DISTINCT u.id, u.username FROM group_members me JOIN group_members o ON o.group_id = me.group_id
		JOIN users u ON u.id = o.user_id
		WHERE me.user_id = ?1 AND me.status = 'active' AND o.status = 'active' AND o.user_id <> ?1
		AND (o.role = 'group_admin' OR me.role = 'group_admin') AND u.disabled_at IS NULL
		AND NOT EXISTS (SELECT 1 FROM friend_sharing sh WHERE sh.user_id = u.id AND sh.group_requests = 0)
		AND NOT EXISTS (SELECT 1 FROM friends f WHERE f.user_id = ?1 AND f.target_id = u.id)
		AND NOT EXISTS (SELECT 1 FROM friend_requests r WHERE (r.user_id = ?1 AND r.target_id = u.id) OR (r.user_id = u.id AND r.target_id = ?1))
		ORDER BY u.username COLLATE NOCASE, u.id`, userID)
	if err != nil {
		return nil, fmt.Errorf("friends: candidates: %w", err)
	}
	defer rows.Close()
	out := []Candidate{}
	for rows.Next() {
		var c Candidate
		if err := rows.Scan(&c.UserID, &c.Username); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// IsCandidate reports whether the caller's groups show them other (the
// rule of Candidates, without the friend and request filters; other's
// "friend requests from group members" off answers false).
func (s *Store) IsCandidate(ctx context.Context, userID, other int64) (bool, error) {
	n, err := count(ctx, s.DB, `SELECT COUNT(*) FROM group_members me JOIN group_members o ON o.group_id = me.group_id
		WHERE me.user_id = ?1 AND o.user_id = ?2 AND me.status = 'active' AND o.status = 'active'
		AND (o.role = 'group_admin' OR me.role = 'group_admin')
		AND NOT EXISTS (SELECT 1 FROM friend_sharing sh WHERE sh.user_id = ?2 AND sh.group_requests = 0)`, userID, other)
	return n > 0, err
}

// FindByName is the account of an exact user name (case-folded as at
// sign-in) or email; 0 when there is none.
func (s *Store) FindByName(ctx context.Context, usernameKey, emailNorm string) (int64, error) {
	var id int64
	err := s.DB.QueryRowContext(ctx, `SELECT id FROM users WHERE (username_key = ?1 AND ?1 <> '') OR (email_norm = ?2 AND ?2 <> '') ORDER BY id LIMIT 1`,
		usernameKey, emailNorm).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

// Username is an account's user name; ErrNotFound for none.
func (s *Store) Username(ctx context.Context, id int64) (string, error) {
	var name string
	err := s.DB.QueryRowContext(ctx, `SELECT username FROM users WHERE id = ?`, id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return name, err
}

// Muted reports whether userID muted friendID's nudges (false when they are
// not friends).
func (s *Store) Muted(ctx context.Context, userID, friendID int64) (bool, error) {
	var muted bool
	err := s.DB.QueryRowContext(ctx, `SELECT muted FROM friends WHERE user_id = ? AND target_id = ?`, userID, friendID).Scan(&muted)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return muted, err
}

// OpenRequest is the id of from's waiting request to to (0: none).
func (s *Store) OpenRequest(ctx context.Context, from, to int64) (int64, error) {
	var id int64
	err := s.DB.QueryRowContext(ctx, `SELECT id FROM friend_requests WHERE user_id = ? AND target_id = ? AND created_at >= ? ORDER BY id LIMIT 1`,
		from, to, s.cutoff()).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return id, err
}

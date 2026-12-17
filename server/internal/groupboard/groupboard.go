// Package groupboard is the weekly group board (docs/contracts/group-board/):
// the members of a group who opt in show each other their week (days
// active, reviews, study minutes), ranked per measure. Opt-in per person and
// group, off by default; only someone on the board sees it. The numbers are
// computed on request from each person's event log (friends.WeekBetween);
// nothing is stored but who is on the board.
//
// The store keeps who is on the board; who may see whom (#329's blocks,
// #319's social key, the group's standing) is the API's decision.
package groupboard

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"time"

	"qinqin/internal/friends"
	"qinqin/internal/studyday"
)

// ErrInput is a value out of its range; the message names it.
var ErrInput = errors.New("groupboard: invalid input")

// The weeks a board shows.
const (
	WeekCurrent = "current"
	WeekLast    = "last"
)

// The measures a board ranks by, in display order.
const (
	MeasureDays    = "days"
	MeasureReviews = "reviews"
	MeasureMinutes = "minutes"
)

// Measures are the measures in display order.
var Measures = []string{MeasureDays, MeasureReviews, MeasureMinutes}

// ForgetMemberSQL takes a person off a group's board when they leave or are
// removed (?1 group, ?2 user).
const ForgetMemberSQL = `DELETE FROM group_board_members WHERE group_id = ?1 AND user_id = ?2`

// ForgetGroupSQL empties a deleted group's board (?1 group).
const ForgetGroupSQL = `DELETE FROM group_board_members WHERE group_id = ?1`

// Store reads and changes who is on the boards of one database.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
}

func (s *Store) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// Member is a person on a group's board.
type Member struct {
	UserID   int64
	Username string
}

// On reports whether userID is on groupID's board.
func (s *Store) On(ctx context.Context, groupID, userID int64) (bool, error) {
	var n int
	err := s.DB.QueryRowContext(ctx, `SELECT COUNT(*) FROM group_board_members WHERE group_id = ? AND user_id = ?`, groupID, userID).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("groupboard: on: %w", err)
	}
	return n > 0, nil
}

// Set puts userID on groupID's board, or takes them off. The caller checks
// that they are an active member of the group.
func (s *Store) Set(ctx context.Context, groupID, userID int64, on bool) error {
	var err error
	if on {
		_, err = s.DB.ExecContext(ctx, `INSERT INTO group_board_members (group_id, user_id, joined_at) VALUES (?, ?, ?)
			ON CONFLICT (group_id, user_id) DO NOTHING`, groupID, userID, s.now().UTC().Format(time.RFC3339))
	} else {
		_, err = s.DB.ExecContext(ctx, ForgetMemberSQL, groupID, userID)
	}
	if err != nil {
		return fmt.Errorf("groupboard: set: %w", err)
	}
	return nil
}

// Members are the people on groupID's board, in the order they joined.
func (s *Store) Members(ctx context.Context, groupID int64) ([]Member, error) {
	rows, err := s.DB.QueryContext(ctx, `SELECT b.user_id, COALESCE(u.username, '') FROM group_board_members b
		JOIN users u ON u.id = b.user_id WHERE b.group_id = ? ORDER BY b.joined_at, b.user_id`, groupID)
	if err != nil {
		return nil, fmt.Errorf("groupboard: members: %w", err)
	}
	defer rows.Close()
	var out []Member
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.UserID, &m.Username); err != nil {
			return nil, fmt.Errorf("groupboard: members: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// Range is the learner days of a week of a person whose date is today: the
// current week is Monday to today, the last one Monday to Sunday before it.
func Range(week string, today studyday.Date) (studyday.Date, studyday.Date, error) {
	monday := friends.Monday(today)
	switch week {
	case WeekCurrent:
		return monday, today, nil
	case WeekLast:
		return monday.AddDays(-7), monday.AddDays(-1), nil
	}
	return studyday.Date{}, studyday.Date{}, fmt.Errorf("%w: week must be %s or %s", ErrInput, WeekCurrent, WeekLast)
}

// Numbers are a person's week on the board.
type Numbers struct {
	From         string `json:"from"`
	To           string `json:"to"`
	DaysActive   int    `json:"daysActive"`
	Reviews      int    `json:"reviews"`
	StudyMinutes int    `json:"studyMinutes"`
}

// Week computes userID's numbers of week at now, in their own learner days.
func Week(ctx context.Context, db *sql.DB, userID int64, week string, now time.Time) (Numbers, error) {
	d, err := friends.DayOf(ctx, db, userID, now)
	if err != nil {
		return Numbers{}, err
	}
	from, to, err := Range(week, d.Today)
	if err != nil {
		return Numbers{}, err
	}
	w, err := friends.WeekBetween(ctx, db, userID, d.Hist, from, to)
	if err != nil {
		return Numbers{}, err
	}
	return Numbers{From: from.String(), To: to.String(), DaysActive: w.DaysActive, Reviews: w.Reviews, StudyMinutes: w.StudyMinutes}, nil
}

// Ranks are a person's rank per measure; nil for an amount of zero (nobody
// is ranked for nothing).
type Ranks struct {
	Days    *int `json:"days"`
	Reviews *int `json:"reviews"`
	Minutes *int `json:"minutes"`
}

// Rank ranks rows per measure, highest first; ties share a rank and the
// next rank skips them (1, 1, 3). Its result is in the order of rows.
func Rank(rows []Numbers) []Ranks {
	out := make([]Ranks, len(rows))
	measure := func(get func(Numbers) int, set func(*Ranks, *int)) {
		idx := make([]int, len(rows))
		for i := range idx {
			idx[i] = i
		}
		sort.SliceStable(idx, func(a, b int) bool { return get(rows[idx[a]]) > get(rows[idx[b]]) })
		rank := 0
		for pos, i := range idx {
			v := get(rows[i])
			if v <= 0 {
				continue
			}
			if pos == 0 || v != get(rows[idx[pos-1]]) {
				rank = pos + 1
			}
			r := rank
			set(&out[i], &r)
		}
	}
	measure(func(n Numbers) int { return n.DaysActive }, func(r *Ranks, v *int) { r.Days = v })
	measure(func(n Numbers) int { return n.Reviews }, func(r *Ranks, v *int) { r.Reviews = v })
	measure(func(n Numbers) int { return n.StudyMinutes }, func(r *Ranks, v *int) { r.Minutes = v })
	return out
}

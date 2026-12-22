// Package dashboard computes the server dashboard's database aggregates
// (#338, docs/contracts/dashboard/): totals across all users, never a
// per-user value or a name. The API adds the in-memory parts (storage
// report, health checks, counters since start, maintenance, mail queue).
package dashboard

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"qinqin/internal/dbx"
	"qinqin/internal/overview"
)

// The windows the usage chart may cover, in UTC days.
const (
	DefaultDays = 30
	LongDays    = 90
)

const tsLayout = time.RFC3339

// ParseDays reads ?days= ("" is DefaultDays); only 30 and 90 are allowed.
func ParseDays(v string) (int, bool) {
	switch v {
	case "", "30":
		return DefaultDays, true
	case "90":
		return LongDays, true
	}
	return 0, false
}

// Users are the account totals. Active7 and Active30 are filled by the
// caller from #315's cached activity.
type Users struct {
	Total    int64 `json:"total"`
	Admins   int64 `json:"admins"`
	Disabled int64 `json:"disabled"`
	Active7  int64 `json:"active7"`
	Active30 int64 `json:"active30"`
}

// Day is one UTC day of usage, totals only.
type Day struct {
	Day            string `json:"day"`
	ActiveUsers    int64  `json:"activeUsers"` // users with any study event that day
	Reviews        int64  `json:"reviews"`     // a changed grade counted once
	SignUps        int64  `json:"signUps"`
	JournalEntries int64  `json:"journalEntries"`
}

// Queues are the moderation and approval queues' lengths.
type Queues struct {
	OpenReports    int64 `json:"openReports"`
	WaitingSignUps int64 `json:"waitingSignUps"`
	// NewProblemReports are the problem reports nobody has looked at yet (docs/contracts/problem-reports/).
	NewProblemReports int64 `json:"newProblemReports"`
}

// OffsiteRun is the last off-site backup run (#233): state and times only.
type OffsiteRun struct {
	Status     string  `json:"status"`
	StartedAt  string  `json:"startedAt"`
	FinishedAt *string `json:"finishedAt"`
}

// UpdateAttempt is the last update attempt (#153): state and times only.
type UpdateAttempt struct {
	State       string  `json:"state"`
	RequestedAt string  `json:"requestedAt"`
	FinishedAt  *string `json:"finishedAt"`
}

// ActionCount is how often an audit action was logged in the window; never
// who did it or to whom.
type ActionCount struct {
	Action string `json:"action"`
	Count  int64  `json:"count"`
}

// Data is the database part of the dashboard.
type Data struct {
	Users        Users
	Days         []Day
	Queues       Queues
	Offsite      *OffsiteRun
	Update       *UpdateAttempt
	AdminActions []ActionCount
}

// Compute reads the aggregates for the last days UTC days up to now (today
// included). Events and rows stamped after now are ignored. A fixed number
// of statements, whatever the number of users.
func Compute(ctx context.Context, q dbx.Querier, now time.Time, days int) (Data, error) {
	now = now.UTC()
	nowS := now.Format(tsLayout)
	first := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))
	from := first.Format(tsLayout)
	var d Data

	if err := q.QueryRowContext(ctx, `SELECT COUNT(*), COALESCE(SUM(admin != 0), 0), COALESCE(SUM(disabled_at IS NOT NULL), 0) FROM users`).
		Scan(&d.Users.Total, &d.Users.Admins, &d.Users.Disabled); err != nil {
		return d, fmt.Errorf("dashboard: users: %w", err)
	}

	d.Days = make([]Day, days)
	index := make(map[string]int, days)
	for i := range d.Days {
		day := first.AddDate(0, 0, i).Format("2006-01-02")
		d.Days[i].Day = day
		index[day] = i
	}
	// CROSS JOIN fixes users as the outer loop: each user is one range of
	// idx_study_events_user_ts.
	if err := eachDay(ctx, q, `
		SELECT substr(e.ts, 1, 10), COUNT(DISTINCT e.user_id), COALESCE(SUM(e.type = 'review' AND `+overview.NotReplacing+`), 0)
		FROM users u CROSS JOIN study_events e INDEXED BY idx_study_events_user_ts
		WHERE e.user_id = u.id AND e.ts >= ?1 AND e.ts <= ?2
		GROUP BY 1`, from, nowS, index, func(i int, a, b int64) { d.Days[i].ActiveUsers, d.Days[i].Reviews = a, b }); err != nil {
		return d, fmt.Errorf("dashboard: study: %w", err)
	}
	if err := eachDay(ctx, q, `SELECT substr(created_at, 1, 10), COUNT(*), 0 FROM users WHERE created_at >= ?1 AND created_at <= ?2 GROUP BY 1`,
		from, nowS, index, func(i int, a, _ int64) { d.Days[i].SignUps = a }); err != nil {
		return d, fmt.Errorf("dashboard: sign-ups: %w", err)
	}
	if err := eachDay(ctx, q, `SELECT substr(created_at, 1, 10), COUNT(*), 0 FROM journal_entries WHERE created_at >= ?1 AND created_at <= ?2 GROUP BY 1`,
		from, nowS, index, func(i int, a, _ int64) { d.Days[i].JournalEntries = a }); err != nil {
		return d, fmt.Errorf("dashboard: journal: %w", err)
	}

	if err := q.QueryRowContext(ctx, `SELECT (SELECT COUNT(*) FROM reports WHERE status = 'open'),
		(SELECT COUNT(*) FROM registration_requests WHERE expires_at > ?),
		(SELECT COUNT(*) FROM problem_reports WHERE status = 'new')`, nowS).
		Scan(&d.Queues.OpenReports, &d.Queues.WaitingSignUps, &d.Queues.NewProblemReports); err != nil {
		return d, fmt.Errorf("dashboard: queues: %w", err)
	}

	var run OffsiteRun
	switch err := q.QueryRowContext(ctx, `SELECT status, started_at, finished_at FROM offsite_backup_runs
		WHERE kind = 'backup' ORDER BY started_at DESC, id DESC LIMIT 1`).Scan(&run.Status, &run.StartedAt, &run.FinishedAt); {
	case err == nil:
		d.Offsite = &run
	case err != sql.ErrNoRows:
		return d, fmt.Errorf("dashboard: offsite: %w", err)
	}
	var up UpdateAttempt
	switch err := q.QueryRowContext(ctx, `SELECT state, requested_at, finished_at FROM update_attempts ORDER BY id DESC LIMIT 1`).
		Scan(&up.State, &up.RequestedAt, &up.FinishedAt); {
	case err == nil:
		d.Update = &up
	case err != sql.ErrNoRows:
		return d, fmt.Errorf("dashboard: update: %w", err)
	}

	rows, err := q.QueryContext(ctx, `SELECT action, COUNT(*) FROM auth_audit WHERE at >= ? AND at <= ?
		GROUP BY action ORDER BY COUNT(*) DESC, action`, from, nowS)
	if err != nil {
		return d, fmt.Errorf("dashboard: audit: %w", err)
	}
	defer rows.Close()
	d.AdminActions = []ActionCount{}
	for rows.Next() {
		var a ActionCount
		if err := rows.Scan(&a.Action, &a.Count); err != nil {
			return d, fmt.Errorf("dashboard: audit: %w", err)
		}
		d.AdminActions = append(d.AdminActions, a)
	}
	if err := rows.Err(); err != nil {
		return d, fmt.Errorf("dashboard: audit: %w", err)
	}
	return d, nil
}

// eachDay runs a statement answering (day, a, b) rows and hands each day in
// the window to set.
func eachDay(ctx context.Context, q dbx.Querier, query, from, to string, index map[string]int, set func(i int, a, b int64)) error {
	return eachDayArgs(ctx, q, query, []any{from, to}, index, set)
}

// eachDayArgs is eachDay with the statement's arguments given whole.
func eachDayArgs(ctx context.Context, q dbx.Querier, query string, args []any, index map[string]int, set func(i int, a, b int64)) error {
	rows, err := q.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var day string
		var a, b int64
		if err := rows.Scan(&day, &a, &b); err != nil {
			return err
		}
		if i, ok := index[day]; ok {
			set(i, a, b)
		}
	}
	return rows.Err()
}

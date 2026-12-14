package dashboard

import (
	"context"
	"fmt"
	"time"

	"qinqin/internal/dbx"
	"qinqin/internal/overview"
)

// The group dashboard (#382, docs/contracts/dashboard/README.md "A group's
// dashboard"): the server dashboard's rule for one group's admins. Totals
// over the group's active members only, never a per-member value or a
// name; a member's numbers stay on the group's activity board (#315).

// GroupMembers are the group's membership totals. Active7 and Active30 are
// filled by the caller from #315's cached activity.
type GroupMembers struct {
	Total       int64 `json:"total"`       // active members, group admins included
	GroupAdmins int64 `json:"groupAdmins"` // active group admins
	Pending     int64 `json:"pending"`     // asked to join, not let in yet
	Active7     int64 `json:"active7"`
	Active30    int64 `json:"active30"`
}

// GroupDay is one UTC day of the group's usage.
type GroupDay struct {
	Day         string `json:"day"`
	ActiveUsers int64  `json:"activeUsers"` // active members with any study event that day
	Reviews     int64  `json:"reviews"`     // their reviews, a changed grade counted once
	// Reviewers: the members with a review that day; never answered, only
	// kept so that a day's reviews are never one or two people's.
	Reviewers int64 `json:"-"`
	// Hidden: fewer than MinUsageMembers studied that day, or between one
	// and MinUsageMembers-1 reviewed, so its numbers (0 here) would be one
	// or two people's (the kept row has them); or the day is not kept yet
	// and maintenance keeps it from being stored.
	Hidden bool `json:"hidden"`
}

// GroupQueues are what waits for the viewing group admin, counted by the
// caller with the queues' own rules (safety and corrections): never a
// report about the viewer, never a suggestion of someone they blocked or
// who blocked them.
type GroupQueues struct {
	OpenReports        int64 `json:"openReports"`        // reports about the group's content
	PendingCorrections int64 `json:"pendingCorrections"` // dictionary corrections suggested for the group (#333)
}

// Members are the group's active members whose account is not disabled,
// as on the activity board.

// GroupData is the database part of a group's dashboard.
type GroupData struct {
	Members         GroupMembers
	MemberIDs       []int64 // for the caller's activity totals; never answered
	Days            []GroupDay
	DictionaryBytes int64 // the group's own dictionaries (#318)
}

// MinUsageMembers is the fewest counted members (the viewing admin
// included) a day of the usage chart is worked out over: with fewer, the
// totals less the admin's own numbers would be one or two people's days.
const MinUsageMembers = 4

// ComputeGroup reads group's aggregates over its active members as they are
// now, and the usage of the last days closed UTC days (yesterday back; today
// is not over and would change when someone leaves). A closed day is kept in
// group_usage_days once worked out and never worked out again. A day shows
// only when at least MinUsageMembers of the counted members had joined by its
// end; as members only join later, those days are the window's last ones,
// and Days starts at the first of them (empty when there is none).
func ComputeGroup(ctx context.Context, q dbx.Execer, group int64, now time.Time, days int, keep bool) (GroupData, error) {
	now = now.UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	first := today.AddDate(0, 0, -days)
	to := today.Format(tsLayout)
	var d GroupData

	if err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(m.status = 'active'), 0), COALESCE(SUM(m.status = 'active' AND m.role = 'group_admin'), 0),
		COALESCE(SUM(m.status = 'pending'), 0) FROM group_members m JOIN users u ON u.id = m.user_id
		WHERE m.group_id = ? AND u.disabled_at IS NULL`, group).
		Scan(&d.Members.Total, &d.Members.GroupAdmins, &d.Members.Pending); err != nil {
		return d, fmt.Errorf("group dashboard: members: %w", err)
	}
	rows, err := q.QueryContext(ctx, `SELECT m.user_id, m.joined_at FROM group_members m JOIN users u ON u.id = m.user_id
		WHERE m.group_id = ? AND m.status = 'active' AND u.disabled_at IS NULL ORDER BY m.user_id`, group)
	if err != nil {
		return d, fmt.Errorf("group dashboard: members: %w", err)
	}
	var joined []string
	for rows.Next() {
		var id int64
		var at string
		if err := rows.Scan(&id, &at); err != nil {
			rows.Close()
			return d, fmt.Errorf("group dashboard: members: %w", err)
		}
		d.MemberIDs = append(d.MemberIDs, id)
		joined = append(joined, at)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return d, fmt.Errorf("group dashboard: members: %w", err)
	}

	if err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(bytes), 0) FROM dictionaries WHERE owner_group_id = ? AND deleted_at IS NULL`, group).
		Scan(&d.DictionaryBytes); err != nil {
		return d, fmt.Errorf("group dashboard: dictionaries: %w", err)
	}
	d.Days = []GroupDay{}
	start := 0 // the first day by whose end enough members had joined; every later day has them too
	for start < days && joinedBy(joined, first.AddDate(0, 0, start+1).Format(tsLayout)) < MinUsageMembers {
		start++
	}
	if start == days {
		return d, nil
	}
	first = first.AddDate(0, 0, start)
	if err := usageDays(ctx, q, group, first, first.Format(tsLayout), to, days-start, keep, &d); err != nil {
		return d, err
	}
	for i := range d.Days {
		if g := d.Days[i]; g.ActiveUsers < MinUsageMembers || (g.Reviewers > 0 && g.Reviewers < MinUsageMembers) {
			d.Days[i] = GroupDay{Day: d.Days[i].Day, Hidden: true}
		}
	}
	return d, nil
}

// joinedBy counts the members who had joined before end.
func joinedBy(joined []string, end string) int {
	n := 0
	for _, at := range joined {
		if at < end {
			n++
		}
	}
	return n
}

// usageDays fills d.Days from the kept closed days, working out and keeping
// the ones not kept yet. The answer always comes from the kept rows: when two
// requests work out the same day at once, the second insert is ignored and
// both answer the first one's row.
func usageDays(ctx context.Context, q dbx.Execer, group int64, first time.Time, from, to string, days int, keep bool, d *GroupData) error {
	d.Days = make([]GroupDay, days)
	index := make(map[string]int, days)
	for i := range d.Days {
		day := first.AddDate(0, 0, i).Format("2006-01-02")
		d.Days[i].Day = day
		index[day] = i
	}
	kept, err := keptDays(ctx, q, group, from[:10], to[:10])
	if err != nil {
		return err
	}
	if len(kept) < days && keep {
		if err := keepDays(ctx, q, group, from, to, index, kept); err != nil {
			return err
		}
		if kept, err = keptDays(ctx, q, group, from[:10], to[:10]); err != nil {
			return err
		}
	}
	for i, g := range d.Days {
		if k, ok := kept[g.Day]; ok {
			d.Days[i] = k
		} else {
			// Maintenance: a read stores nothing, and a day shown unkept
			// could differ once kept later; it shows as hidden until then.
			d.Days[i] = GroupDay{Day: g.Day, Hidden: true}
		}
	}
	return nil
}

// keptDays reads the group's kept days in [from, to).
func keptDays(ctx context.Context, q dbx.Execer, group int64, from, to string) (map[string]GroupDay, error) {
	kept := map[string]GroupDay{}
	rows, err := q.QueryContext(ctx, `SELECT day, active_users, reviews, reviewers FROM group_usage_days WHERE group_id = ? AND day >= ? AND day < ?`,
		group, from, to)
	if err != nil {
		return nil, fmt.Errorf("group dashboard: kept days: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var g GroupDay
		if err := rows.Scan(&g.Day, &g.ActiveUsers, &g.Reviews, &g.Reviewers); err != nil {
			return nil, fmt.Errorf("group dashboard: kept days: %w", err)
		}
		kept[g.Day] = g
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("group dashboard: kept days: %w", err)
	}
	return kept, nil
}

// keepDays works out and stores the days of index not in kept (a row
// already there wins).
func keepDays(ctx context.Context, q dbx.Execer, group int64, from, to string, index map[string]int, kept map[string]GroupDay) error {
	worked := make(map[string]GroupDay, len(index))
	for day := range index {
		worked[day] = GroupDay{Day: day}
	}
	// As the server dashboard: the members are the outer loop, each one
	// range of idx_study_events_user_ts. A member's study counts only from
	// the moment they joined: otherwise comparing the chart before and after
	// someone joins would show that one person's days (#382 review).
	rows, err := q.QueryContext(ctx, `
		SELECT substr(e.ts, 1, 10), COUNT(DISTINCT e.user_id), COALESCE(SUM(e.type = 'review' AND `+overview.NotReplacing+`), 0),
			COUNT(DISTINCT CASE WHEN e.type = 'review' AND `+overview.NotReplacing+` THEN e.user_id END)
		FROM group_members m JOIN users u ON u.id = m.user_id CROSS JOIN study_events e INDEXED BY idx_study_events_user_ts
		WHERE m.group_id = ?3 AND m.status = 'active' AND u.disabled_at IS NULL AND e.user_id = m.user_id AND e.ts >= ?1 AND e.ts < ?2
			AND e.ts >= m.joined_at
		GROUP BY 1`, from, to, group)
	if err != nil {
		return fmt.Errorf("group dashboard: study: %w", err)
	}
	for rows.Next() {
		var g GroupDay
		if err := rows.Scan(&g.Day, &g.ActiveUsers, &g.Reviews, &g.Reviewers); err != nil {
			rows.Close()
			return fmt.Errorf("group dashboard: study: %w", err)
		}
		if _, ok := index[g.Day]; ok {
			worked[g.Day] = g
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("group dashboard: study: %w", err)
	}
	for day, g := range worked {
		if _, ok := kept[day]; ok {
			continue
		}
		if _, err := q.ExecContext(ctx, `INSERT INTO group_usage_days (group_id, day, active_users, reviews, reviewers) VALUES (?, ?, ?, ?, ?)
			ON CONFLICT DO NOTHING`, group, g.Day, g.ActiveUsers, g.Reviews, g.Reviewers); err != nil {
			return fmt.Errorf("group dashboard: keep day: %w", err)
		}
	}
	return nil
}

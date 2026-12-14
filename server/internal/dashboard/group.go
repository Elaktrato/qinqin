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

// ComputeGroup reads group's aggregates for the last days UTC days up to now
// (today included), over its active members as they are now.
func ComputeGroup(ctx context.Context, q dbx.Querier, group int64, now time.Time, days int) (GroupData, error) {
	now = now.UTC()
	nowS := now.Format(tsLayout)
	first := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -(days - 1))
	from := first.Format(tsLayout)
	var d GroupData

	if err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(m.status = 'active'), 0), COALESCE(SUM(m.status = 'active' AND m.role = 'group_admin'), 0),
		COALESCE(SUM(m.status = 'pending'), 0) FROM group_members m JOIN users u ON u.id = m.user_id
		WHERE m.group_id = ? AND u.disabled_at IS NULL`, group).
		Scan(&d.Members.Total, &d.Members.GroupAdmins, &d.Members.Pending); err != nil {
		return d, fmt.Errorf("group dashboard: members: %w", err)
	}
	rows, err := q.QueryContext(ctx, `SELECT m.user_id FROM group_members m JOIN users u ON u.id = m.user_id
		WHERE m.group_id = ? AND m.status = 'active' AND u.disabled_at IS NULL ORDER BY m.user_id`, group)
	if err != nil {
		return d, fmt.Errorf("group dashboard: members: %w", err)
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return d, fmt.Errorf("group dashboard: members: %w", err)
		}
		d.MemberIDs = append(d.MemberIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return d, fmt.Errorf("group dashboard: members: %w", err)
	}

	d.Days = make([]GroupDay, days)
	index := make(map[string]int, days)
	for i := range d.Days {
		day := first.AddDate(0, 0, i).Format("2006-01-02")
		d.Days[i].Day = day
		index[day] = i
	}
	// As the server dashboard: the members are the outer loop, each one
	// range of idx_study_events_user_ts. A member's study counts only from
	// the moment they joined: otherwise comparing the chart before and after
	// someone joins would show that one person's days (#382 review).
	if err := eachDayArgs(ctx, q, `
		SELECT substr(e.ts, 1, 10), COUNT(DISTINCT e.user_id), COALESCE(SUM(e.type = 'review' AND `+overview.NotReplacing+`), 0)
		FROM group_members m JOIN users u ON u.id = m.user_id CROSS JOIN study_events e INDEXED BY idx_study_events_user_ts
		WHERE m.group_id = ?3 AND m.status = 'active' AND u.disabled_at IS NULL AND e.user_id = m.user_id AND e.ts >= ?1 AND e.ts <= ?2
			AND e.ts >= m.joined_at
		GROUP BY 1`, []any{from, nowS, group}, index, func(i int, a, b int64) { d.Days[i].ActiveUsers, d.Days[i].Reviews = a, b }); err != nil {
		return d, fmt.Errorf("group dashboard: study: %w", err)
	}

	if err := q.QueryRowContext(ctx, `SELECT COALESCE(SUM(bytes), 0) FROM dictionaries WHERE owner_group_id = ? AND deleted_at IS NULL`, group).
		Scan(&d.DictionaryBytes); err != nil {
		return d, fmt.Errorf("group dashboard: dictionaries: %w", err)
	}
	return d, nil
}

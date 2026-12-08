package notify

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"qinqin/internal/announcements"
	"qinqin/internal/studyday"
)

// Sweep brings into a person's inbox what has no event of its own: each
// active announcement they see (#320), and, when challenges is true (their
// groups allow `social`), the current phase of each running challenge of a
// group they are an active member of (#334). An item already there stays
// as it is (read or not).
func (s *Store) Sweep(ctx context.Context, userID int64, now time.Time, challenges bool) error {
	list, err := announcements.Visible(ctx, s.DB, userID, now)
	if err != nil {
		return fmt.Errorf("notify: sweep announcements: %w", err)
	}
	for _, a := range list {
		if !a.Active {
			continue
		}
		// Its start, or now for one that started before the inbox keeps items
		// (it would be pruned at once).
		at, err := time.Parse(time.RFC3339, a.StartsAt)
		if err != nil || at.Before(now.AddDate(0, 0, -KeepDays+1)) {
			at = now
		}
		if err := s.Ensure(ctx, userID, Event{Kind: Announcement, Ref: a.ID, Subject: a.Title}, at); err != nil {
			return err
		}
	}
	if !challenges {
		return nil
	}
	_, err = s.SweepChallenges(ctx, userID, now)
	return err
}

// SweepChallenges adds the item of the current phase of each running
// challenge of a group userID is an active member of, once; it answers how
// many items are new (the Pusher's pass tells about those). The caller
// checked the `social` permission.
func (s *Store) SweepChallenges(ctx context.Context, userID int64, now time.Time) (int, error) {
	hist, _, err := studyday.Load(ctx, s.DB, userID)
	if err != nil {
		return 0, fmt.Errorf("notify: sweep zone: %w", err)
	}
	today := hist.DayOf(now)
	rows, err := s.DB.QueryContext(ctx, `SELECT c.id, c.name, g.name, c.start_date, c.end_date FROM challenges c
		JOIN user_groups g ON g.id = c.group_id
		JOIN group_members m ON m.group_id = c.group_id AND m.user_id = ? AND m.status = 'active'
		WHERE c.start_date <= ?2 AND c.end_date >= ?2`, userID, today.String())
	if err != nil {
		return 0, fmt.Errorf("notify: sweep challenges: %w", err)
	}
	type running struct {
		id                      int64
		name, group, start, end string
	}
	var found []running
	for rows.Next() {
		var c running
		if err := rows.Scan(&c.id, &c.name, &c.group, &c.start, &c.end); err != nil {
			rows.Close()
			return 0, err
		}
		found = append(found, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	added := 0
	for _, c := range found {
		start, err1 := studyday.ParseDate(c.start)
		end, err2 := studyday.ParseDate(c.end)
		if err1 != nil || err2 != nil {
			continue
		}
		phase := ChallengePhase(start, end, today)
		if phase == "" {
			continue
		}
		key := Challenge + ":" + strconv.FormatInt(c.id, 10) + ":" + phase
		isNew, err := s.ensure(ctx, userID, Event{Kind: Challenge, Ref: c.id, Subject: c.name, Detail: c.group, Phase: phase, Key: key}, now)
		if err != nil {
			return added, err
		}
		if isNew {
			added++
		}
	}
	return added, nil
}

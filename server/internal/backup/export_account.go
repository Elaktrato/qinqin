package backup

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"qinqin/internal/profiles"
)

// exportProfile is the person's profile (nil when they have neither written
// one nor set an audience).
func exportProfile(ctx context.Context, tx *sql.Tx, userID int64) (*AccountProfile, error) {
	p := AccountProfile{Languages: []string{}, Privacy: ProfilePrivacy{About: "me", Streak: "me", Goal: "me", Week: "me", Course: "me", Shared: "me", GroupRequests: true}}
	found := false
	var tint sql.NullInt64
	var langs string
	err := tx.QueryRowContext(ctx, `SELECT name, about, tint, languages FROM profiles WHERE user_id = ?`, userID).Scan(&p.Name, &p.About, &tint, &langs)
	switch {
	case err == nil:
		found = true
		if tint.Valid {
			v := int(tint.Int64)
			p.Tint = &v
		}
		var l []string
		if json.Unmarshal([]byte(langs), &l) == nil && l != nil {
			p.Languages = l
		}
	case !errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("backup: profile: %w", err)
	}
	var about, streak, goal, week, course, shared int64
	err = tx.QueryRowContext(ctx, `SELECT about, streak, goal, week, course, shared, group_requests <> 0 FROM friend_sharing WHERE user_id = ?`, userID).
		Scan(&about, &streak, &goal, &week, &course, &shared, &p.Privacy.GroupRequests)
	switch {
	case err == nil:
		found = true
		p.Privacy.About, p.Privacy.Streak, p.Privacy.Goal = profiles.AudienceOf(about).String(), profiles.AudienceOf(streak).String(), profiles.AudienceOf(goal).String()
		p.Privacy.Week, p.Privacy.Course = profiles.AudienceOf(week).String(), profiles.AudienceOf(course).String()
		p.Privacy.Shared = profiles.AudienceOf(shared).String()
	case !errors.Is(err, sql.ErrNoRows):
		return nil, fmt.Errorf("backup: profile privacy: %w", err)
	}
	if !found {
		return nil, nil
	}
	return &p, nil
}

// exportNotifications is the person's inbox, newest first.
func exportNotifications(ctx context.Context, tx *sql.Tx, userID int64) ([]AccountNotification, error) {
	rows, err := tx.QueryContext(ctx, `SELECT n.kind, n.created_at, n.read_at IS NOT NULL, u.username, n.subject, n.detail, n.phase, n.count
		FROM notifications n LEFT JOIN users u ON u.id = n.actor_id WHERE n.user_id = ? ORDER BY n.created_at DESC, n.id DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("backup: notifications: %w", err)
	}
	defer rows.Close()
	var out []AccountNotification
	for rows.Next() {
		var n AccountNotification
		var actor sql.NullString
		if err := rows.Scan(&n.Kind, &n.At, &n.Read, &actor, &n.Subject, &n.Detail, &n.Phase, &n.Count); err != nil {
			return nil, err
		}
		if actor.Valid {
			n.Actor = &actor.String
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

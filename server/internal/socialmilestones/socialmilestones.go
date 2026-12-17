// Package socialmilestones is the counts behind the Community achievements
// (docs/contracts/milestones/README.md "Community"): the instants at which a
// person made each friend, received each clap on the group activity feed,
// got each importer of a deck they shared, joined each group challenge and
// met the target of each challenge that ended. The web app turns the n-th
// instant into the tier of n. Read on request from the social tables; nothing
// is stored. Only the person's own rows are read.
package socialmilestones

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	"qinqin/internal/challenges"
	"qinqin/internal/studyday"
)

// The families, in catalogue order (the web's milestone catalogue).
const (
	FriendsMade         = "friends-made"
	ClapsReceived       = "claps-received"
	DeckImporters       = "deck-importers"
	ChallengesJoined    = "challenges-joined"
	ChallengesCompleted = "challenges-completed"
)

// Caps is the most instants an answer holds per family: the family's
// highest tier, so no list grows past what a tier can use.
var Caps = map[string]int{
	FriendsMade:         25,
	ClapsReceived:       500,
	DeckImporters:       100,
	ChallengesJoined:    25,
	ChallengesCompleted: 50,
}

// Families are the family names in catalogue order.
var Families = []string{FriendsMade, ClapsReceived, DeckImporters, ChallengesJoined, ChallengesCompleted}

// Instants are, per family, the instants (RFC 3339, UTC) of its units, oldest
// first, at most its cap.
type Instants map[string][]string

func stamps(ctx context.Context, db *sql.DB, limit int, query string, args ...any) ([]string, error) {
	rows, err := db.QueryContext(ctx, query+` ORDER BY 1 LIMIT ?`, append(args, limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			return nil, err
		}
		t, err := time.Parse(time.RFC3339, s)
		if err != nil {
			continue // a row from before the RFC 3339 stamps: not counted
		}
		out = append(out, t.UTC().Format(time.RFC3339))
	}
	return out, rows.Err()
}

// Of reads userID's instants at now.
func Of(ctx context.Context, db *sql.DB, userID int64, now time.Time) (Instants, error) {
	out := Instants{}
	queries := []struct {
		family, sql string
	}{
		// Each friend once (a friendship is a row each way; this is the person's own).
		{FriendsMade, `SELECT created_at FROM friends WHERE user_id = ?`},
		// Each clap on the person's feed items by someone else.
		{ClapsReceived, `SELECT created_at FROM activity_reactions WHERE target_id = ? AND user_id <> target_id`},
		// Each other person's first import of any of the person's shared decks.
		{DeckImporters, `SELECT MIN(i.created_at) FROM shared_deck_imports i JOIN shared_decks d ON d.id = i.deck_id
			WHERE d.user_id = ? AND i.user_id <> d.user_id GROUP BY i.user_id`},
		// Each challenge joined (and not left).
		{ChallengesJoined, `SELECT joined_at FROM challenge_members WHERE user_id = ?`},
	}
	for _, q := range queries {
		s, err := stamps(ctx, db, Caps[q.family], q.sql, userID)
		if err != nil {
			return nil, fmt.Errorf("socialmilestones: %s: %w", q.family, err)
		}
		out[q.family] = s
	}
	done, err := completed(ctx, db, userID, now)
	if err != nil {
		return nil, err
	}
	out[ChallengesCompleted] = done
	return out, nil
}

// completed are the challenges whose end date is before the person's today
// and whose target the person met, each at the last second of its end date
// in the person's learner days (so the web app's day of it is the end date).
func completed(ctx context.Context, db *sql.DB, userID int64, now time.Time) ([]string, error) {
	hist, _, err := studyday.Load(ctx, db, userID)
	if err != nil {
		return nil, fmt.Errorf("socialmilestones: zone: %w", err)
	}
	today := hist.DayOf(now)
	rows, err := db.QueryContext(ctx, `SELECT c.start_date, c.end_date, m.workspace_id, m.kind, m.amount, m.course, m.unit
		FROM challenge_members m JOIN challenges c ON c.id = m.challenge_id
		WHERE m.user_id = ? AND c.end_date < ? ORDER BY c.end_date, c.id`, userID, today.String())
	if err != nil {
		return nil, fmt.Errorf("socialmilestones: challenges: %w", err)
	}
	type joined struct {
		start, end studyday.Date
		target     challenges.Target
	}
	var list []joined
	for rows.Next() {
		var start, end string
		var j joined
		if err := rows.Scan(&start, &end, &j.target.WorkspaceID, &j.target.Kind, &j.target.Amount, &j.target.Course, &j.target.Unit); err != nil {
			rows.Close()
			return nil, fmt.Errorf("socialmilestones: challenges: %w", err)
		}
		var e1, e2 error
		j.start, e1 = studyday.ParseDate(start)
		j.end, e2 = studyday.ParseDate(end)
		if e1 == nil && e2 == nil {
			list = append(list, j)
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("socialmilestones: challenges: %w", err)
	}
	out := []string{}
	for _, j := range list {
		if len(out) >= Caps[ChallengesCompleted] {
			break
		}
		n, err := challenges.Amount(ctx, db, userID, j.target, j.start, j.end, now)
		if err != nil {
			return nil, fmt.Errorf("socialmilestones: progress: %w", err)
		}
		if n >= j.target.Amount {
			at := hist.DayStart(j.end.AddDays(1)).Add(-time.Second)
			out = append(out, at.UTC().Format(time.RFC3339))
		}
	}
	sort.Strings(out)
	return out, nil
}

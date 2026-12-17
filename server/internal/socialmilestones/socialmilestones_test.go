package socialmilestones_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/socialmilestones"
)

func TestOf(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC)
	ann, ben, cat := dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben"), dbtest.User(t, db, "cat")
	ws := dbtest.Workspace(t, db, ann, "zh")
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	// Two friends (a row each way), one of ben's: ann made two.
	exec(`INSERT INTO friends (user_id, target_id, created_at) VALUES (?, ?, '2026-12-03T10:00:00Z'), (?, ?, '2026-12-03T10:00:00Z'),
		(?, ?, '2026-12-01T10:00:00Z'), (?, ?, '2026-12-01T10:00:00Z')`, ann, ben, ben, ann, ann, cat, cat, ann)
	// Claps: two on ann's items, one by ann on ben's, one by ann on her own (a restored row; not counted).
	exec(`INSERT INTO activity_reactions (target_id, item_id, user_id, created_at) VALUES (?, 'm:1', ?, '2026-12-05T10:00:00Z'),
		(?, 'm:2', ?, '2026-12-06T10:00:00Z'), (?, 'm:3', ?, '2026-12-07T10:00:00Z'), (?, 'm:4', ?, '2026-12-04T10:00:00Z')`,
		ann, ben, ann, cat, ben, ann, ann, ann)
	// ann's two decks: ben imported both (one importer), cat one, ann her own (not counted).
	exec(`INSERT INTO shared_decks (id, source_id, user_id, workspace_id, deck_id, name, language, licence, author, created_at, updated_at)
		VALUES (1, 's1', ?, ?, 'd1', 'A', 'zh', 'CC0', 'ann', 't', 't'), (2, 's2', ?, ?, 'd2', 'B', 'zh', 'CC0', 'ann', 't', 't')`, ann, ws, ann, ws)
	exec(`INSERT INTO shared_deck_imports (deck_id, user_id, created_at) VALUES (1, ?, '2026-12-08T10:00:00Z'), (2, ?, '2026-12-09T10:00:00Z'),
		(1, ?, '2026-12-10T10:00:00Z'), (1, ?, '2026-12-11T10:00:00Z')`, ben, ben, cat, ann)
	// Challenges: one ended and met (one review asked, one made), one ended and missed, one still running.
	exec(`INSERT INTO challenges (id, group_id, user_id, name, start_date, end_date, created_at) VALUES
		(1, 1, ?, 'met', '2026-12-01', '2026-12-07', 't'), (2, 1, ?, 'missed', '2026-12-01', '2026-12-07', 't'),
		(3, 1, ?, 'running', '2026-12-10', '2026-12-31', 't')`, ann, ann, ann)
	exec(`INSERT INTO challenge_members (challenge_id, user_id, workspace_id, kind, amount, joined_at) VALUES
		(1, ?, ?, 'reviews', 1, '2026-12-01T08:00:00Z'), (2, ?, ?, 'reviews', 5, '2026-12-01T09:00:00Z'),
		(3, ?, ?, 'reviews', 1, '2026-12-10T08:00:00Z')`, ann, ws, ann, ws, ann, ws)
	exec(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at)
		VALUES ('e1', ?, ?, 'd', '2026-12-02T09:00:00Z', 'review', '{"cardId":"a","grade":3}', 't')`, ann, ws)

	got, err := socialmilestones.Of(ctx, db, ann, now)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		socialmilestones.FriendsMade:         {"2026-12-01", "2026-12-03"},
		socialmilestones.ClapsReceived:       {"2026-12-05", "2026-12-06"},
		socialmilestones.DeckImporters:       {"2026-12-08", "2026-12-10"},
		socialmilestones.ChallengesJoined:    {"2026-12-01", "2026-12-01", "2026-12-10"},
		socialmilestones.ChallengesCompleted: {"2026-12-07"},
	}
	for _, f := range socialmilestones.Families {
		if !slices.Equal(got[f], want[f]) {
			t.Errorf("%s: %v, want %v", f, got[f], want[f])
		}
	}
	if len(got) != len(socialmilestones.Families) {
		t.Errorf("families %v", got)
	}
	// Someone with nothing gets empty lists, never null.
	none, err := socialmilestones.Of(ctx, db, cat, now)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range socialmilestones.Families {
		if none[f] == nil || (f != socialmilestones.FriendsMade && len(none[f]) != 0) {
			t.Errorf("cat %s: %v", f, none[f])
		}
	}
}

// The days are the learner's own: a clap at 23:30 UTC is the next day in Tokyo, and a challenge ending today
// (the learner's today) is not completed yet even when met.
func TestOfInLearnerZone(t *testing.T) {
	db := dbtest.Open(t)
	ctx := context.Background()
	now := time.Date(2026, 12, 17, 10, 0, 0, 0, time.UTC) // 19:00 on 17 December in Tokyo
	ann, ben := dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben")
	ws := dbtest.Workspace(t, db, ann, "zh")
	exec := func(q string, args ...any) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`INSERT INTO user_time_zones (user_id, seq, zone, effective_from, created_at) VALUES (?, 0, 'Asia/Tokyo', NULL, 't')`, ann)
	exec(`INSERT INTO activity_reactions (target_id, item_id, user_id, created_at) VALUES (?, 'm:1', ?, '2026-12-05T23:30:00Z')`, ann, ben)
	exec(`INSERT INTO challenges (id, group_id, user_id, name, start_date, end_date, created_at) VALUES
		(1, 1, ?, 'ends today', '2026-12-10', '2026-12-17', 't')`, ann)
	exec(`INSERT INTO challenge_members (challenge_id, user_id, workspace_id, kind, amount, joined_at) VALUES
		(1, ?, ?, 'reviews', 1, '2026-12-09T20:00:00Z')`, ann, ws)
	exec(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at)
		VALUES ('e1', ?, ?, 'd', '2026-12-12T09:00:00Z', 'review', '{"cardId":"a","grade":3}', 't')`, ann, ws)

	got, err := socialmilestones.Of(ctx, db, ann, now)
	if err != nil {
		t.Fatal(err)
	}
	if c := got[socialmilestones.ClapsReceived]; !slices.Equal(c, []string{"2026-12-06"}) {
		t.Errorf("claps: %v, want the Tokyo day 2026-12-06", c)
	}
	if j := got[socialmilestones.ChallengesJoined]; !slices.Equal(j, []string{"2026-12-10"}) {
		t.Errorf("joined: %v, want the Tokyo day 2026-12-10", j)
	}
	if c := got[socialmilestones.ChallengesCompleted]; len(c) != 0 {
		t.Errorf("completed: %v, want none while the challenge still runs today", c)
	}
}

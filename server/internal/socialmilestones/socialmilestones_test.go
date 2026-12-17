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
	// Claps: two on ann's items, one by ann on ben's.
	exec(`INSERT INTO activity_reactions (target_id, item_id, user_id, created_at) VALUES (?, 'm:1', ?, '2026-12-05T10:00:00Z'),
		(?, 'm:2', ?, '2026-12-06T10:00:00Z'), (?, 'm:3', ?, '2026-12-07T10:00:00Z')`, ann, ben, ann, cat, ben, ann)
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
		socialmilestones.FriendsMade:         {"2026-12-01T10:00:00Z", "2026-12-03T10:00:00Z"},
		socialmilestones.ClapsReceived:       {"2026-12-05T10:00:00Z", "2026-12-06T10:00:00Z"},
		socialmilestones.DeckImporters:       {"2026-12-08T10:00:00Z", "2026-12-10T10:00:00Z"},
		socialmilestones.ChallengesJoined:    {"2026-12-01T08:00:00Z", "2026-12-01T09:00:00Z", "2026-12-10T08:00:00Z"},
		socialmilestones.ChallengesCompleted: {"2026-12-07T23:59:59Z"},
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

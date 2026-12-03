package friends_test

import "testing"

// The contract: PUT goal with the same minutes ACCEPTS the friend's waiting
// proposal. Across an ISO-week boundary the two people's current weeks
// differ; the proposal the caller is shown (the earlier of the two weeks)
// is still the one accepted, with its own week (review server-2).
func TestAcceptingAGoalAcrossTimeZones(t *testing.T) {
	// ben (Pacific/Kiritimati) is already on Monday 2026-12-07; cat
	// (Pacific/Honolulu) is still on Sunday 2026-12-06, week of 2026-11-30.
	const benWeek, catWeek = "2026-12-07", "2026-11-30"
	t.Run("the later proposer", func(t *testing.T) {
		w := newWorld(t)
		befriend(t, w, w.ben, w.cat)
		if _, err := w.s.SetGoal(ctx, w.ben, w.cat, 20, benWeek, catWeek); err != nil {
			t.Fatal(err)
		}
		g, err := w.s.GoalOf(ctx, w.cat, w.ben, catWeek)
		if err != nil || g == nil || g.ProposedBy != w.ben {
			t.Fatalf("cat does not see ben's proposal: %+v %v", g, err)
		}
		got, err := w.s.SetGoal(ctx, w.cat, w.ben, 20, catWeek, catWeek)
		if err != nil {
			t.Fatal(err)
		}
		if !got.Accepted || got.Week != benWeek || got.ProposedBy != w.ben {
			t.Errorf("accepting with the same minutes made a new proposal instead: %+v", got)
		}
	})
	t.Run("the earlier proposer", func(t *testing.T) {
		w := newWorld(t)
		befriend(t, w, w.ben, w.cat)
		if _, err := w.s.SetGoal(ctx, w.cat, w.ben, 20, catWeek, catWeek); err != nil {
			t.Fatal(err)
		}
		got, err := w.s.SetGoal(ctx, w.ben, w.cat, 20, benWeek, catWeek)
		if err != nil {
			t.Fatal(err)
		}
		if !got.Accepted || got.Week != catWeek || got.ProposedBy != w.cat {
			t.Errorf("accepting the proposal ben is shown made a new one: %+v", got)
		}
	})
	t.Run("a proposal of a week neither is in", func(t *testing.T) {
		w := newWorld(t)
		befriend(t, w, w.ben, w.cat)
		if _, err := w.s.SetGoal(ctx, w.cat, w.ben, 20, "2026-11-23", "2026-11-23"); err != nil {
			t.Fatal(err)
		}
		got, err := w.s.SetGoal(ctx, w.ben, w.cat, 20, benWeek, catWeek)
		if err != nil {
			t.Fatal(err)
		}
		if got.Accepted || got.Week != benWeek || got.ProposedBy != w.ben {
			t.Errorf("a past week's proposal was accepted: %+v", got)
		}
	})
}

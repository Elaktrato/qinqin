package friends_test

import (
	"fmt"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/friends"
)

func TestMondayAndStreak(t *testing.T) {
	if got := friends.Monday(date(t, "2026-12-02")).String(); got != "2026-11-30" {
		t.Errorf("Monday of a Wednesday = %s", got)
	}
	if got := friends.Monday(date(t, "2026-12-06")).String(); got != "2026-11-30" {
		t.Errorf("Monday of a Sunday = %s", got)
	}
	days := map[string]bool{"2026-11-29": true, "2026-11-30": true, "2026-12-01": true}
	if n := friends.StreakFrom(days, date(t, "2026-12-02")); n != 3 {
		t.Errorf("open today: %d, want 3 (from yesterday)", n)
	}
	days["2026-12-02"] = true
	if n := friends.StreakFrom(days, date(t, "2026-12-02")); n != 4 {
		t.Errorf("done today: %d", n)
	}
	if n := friends.StreakFrom(days, date(t, "2026-12-04")); n != 0 {
		t.Errorf("broken: %d", n)
	}
}

func TestPrimaryGoal(t *testing.T) {
	day := date(t, "2026-12-02")
	row := `{"version":1,"history":[{"from":"2026-11-01","metric":"activity:review","target":50},
		{"from":"2026-12-01","metric":"flashcards:studyTime","target":15},{"from":"2026-12-10","metric":null,"target":null},
		{"from":"bad","metric":"activity:read","target":3}]}`
	m, n, ok := friends.PrimaryGoal([]byte(row), day)
	if !ok || m != "flashcards:studyTime" || n != 15 {
		t.Errorf("goal = %s %d %v", m, n, ok)
	}
	if _, _, ok := friends.PrimaryGoal([]byte(row), date(t, "2026-12-11")); ok {
		t.Error("a null entry is no goal")
	}
	if _, _, ok := friends.PrimaryGoal([]byte(`{"version":2,"history":[]}`), day); ok {
		t.Error("a newer row is no goal")
	}
}

func event(t *testing.T, w *world, user, ws int64, id, ts, typ, payload string) {
	t.Helper()
	if _, err := w.db.Exec(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES (?, ?, ?, 'd', ?, ?, ?, 't')`,
		id, user, ws, ts, typ, payload); err != nil {
		t.Fatal(err)
	}
}

func TestNumbersOnlyWhatIsShared(t *testing.T) {
	w := newWorld(t)
	ws := dbtest.Workspace(t, w.db, w.ben, "zh")
	// Reviews on Mon 30 Nov, Tue 1 Dec and today (Wed 2 Dec, UTC): today two new cards, 90 s of study (one capped at 60 s).
	for i, e := range []struct {
		ts, card string
		ms       int
	}{
		{"2026-11-30T09:00:00Z", "a", 30000}, {"2026-12-01T09:00:00Z", "a", 30000},
		{"2026-12-02T08:00:00Z", "b", 30000}, {"2026-12-02T08:01:00Z", "c", 90000}, {"2026-12-02T08:02:00Z", "a", 1000},
	} {
		event(t, w, w.ben, ws, fmt.Sprintf("e%02d", i), e.ts, "review", fmt.Sprintf(`{"cardId":%q,"mode":"vocab","grade":3,"meta":{"durationMs":%d}}`, e.card, e.ms))
	}
	w.db.Exec(`INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at) VALUES (?, ?, 'goals:workspace', ?, 1, 't', 't')`,
		w.ben, ws, `{"version":1,"history":[{"from":"2026-11-01","metric":"flashcards:new","target":2}]}`)

	none, err := friends.Numbers(ctx, w.db, w.ben, friends.Sharing{}, w.now)
	must(t, err)
	if none.Streak != nil || none.Goal != nil || none.Week != nil || none.Course != nil {
		t.Errorf("nothing shared but %+v", none)
	}
	all, err := friends.Numbers(ctx, w.db, w.ben, friends.Sharing{Streak: true, Goal: true, Week: true, Course: true}, w.now)
	must(t, err)
	if all.Streak == nil || all.Streak.Current != 3 || !all.Streak.TodayDone {
		t.Errorf("streak %+v", all.Streak)
	}
	if all.Week == nil || all.Week.From != "2026-11-30" || all.Week.DaysActive != 3 || all.Week.Reviews != 5 || all.Week.StudyMinutes != 2 {
		t.Errorf("week %+v (30+30+30+60+1 s = 151 s: 2 minutes)", all.Week)
	}
	if all.Goal == nil || len(all.Goal.Workspaces) != 1 {
		t.Fatalf("goal %+v", all.Goal)
	}
	g := all.Goal.Workspaces[0]
	if g.Language != "zh" || g.Metric != "flashcards:new" || g.Amount != 2 || !g.Met || g.Unit != "count" {
		t.Errorf("goal today %+v", g)
	}
	if all.Course == nil || all.Course.Title != nil {
		t.Errorf("no course yet: %+v", all.Course)
	}
	if n, err := friends.DaysReached(ctx, w.db, w.ben, date(t, "2026-11-30"), 1, w.now); err != nil || n != 1 {
		t.Errorf("days with at least a minute = %d %v (today only: 91 s)", n, err)
	}
}

// New cards today (#589): a card is new today when its first valid review
// is today. An earlier review that is not valid (no grade, grade 0, a
// payload that is not JSON) does not make it old; a valid one does, in
// this workspace only.
func TestNewCardsTodayEdges(t *testing.T) {
	w := newWorld(t)
	ws := dbtest.Workspace(t, w.db, w.ben, "zh")
	other := dbtest.Workspace(t, w.db, w.ben, "ja")
	review := func(id string, ws int64, ts, payload string) { event(t, w, w.ben, ws, id, ts, "review", payload) }
	// Before today.
	review("p1", ws, "2026-11-20T09:00:00Z", `{"cardId":"old","grade":3}`)
	review("p2", ws, "2026-11-20T09:01:00Z", `{"cardId":"ungraded"}`)
	review("p3", ws, "2026-11-20T09:02:00Z", `{"cardId":"zero","grade":0}`)
	review("p4", ws, "2026-11-20T09:03:00Z", `not json`)
	review("p5", other, "2026-11-20T09:04:00Z", `{"cardId":"elsewhere","grade":3}`)
	event(t, w, w.ben, ws, "p6", "2026-11-20T09:05:00Z", "practice", `{"cardId":"practised","grade":3}`)
	// Today (Wed 2 Dec, UTC).
	for i, c := range []string{"old", "ungraded", "zero", "elsewhere", "practised", "fresh", "fresh"} {
		review(fmt.Sprintf("t%d", i), ws, fmt.Sprintf("2026-12-02T08:%02d:00Z", i), fmt.Sprintf(`{"cardId":%q,"grade":2}`, c))
	}
	review("t9", ws, "2026-12-02T09:00:00Z", `{"cardId":"","grade":3}`)
	review("t10", ws, "2026-12-02T09:01:00Z", `{"cardId":"bad","grade":5}`)
	review("t11", ws, "2026-12-02T09:02:00Z", `still not json`)
	w.db.Exec(`INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at) VALUES (?, ?, 'goals:workspace', ?, 1, 't', 't')`,
		w.ben, ws, `{"version":1,"history":[{"from":"2026-11-01","metric":"flashcards:new","target":10}]}`)
	got, err := friends.Numbers(ctx, w.db, w.ben, friends.Sharing{Goal: true}, w.now)
	must(t, err)
	if got.Goal == nil || len(got.Goal.Workspaces) != 1 {
		t.Fatalf("goal %+v", got.Goal)
	}
	// ungraded, zero, elsewhere, practised, fresh: 5 (old is old; "", bad and the broken payload are not valid).
	if n := got.Goal.Workspaces[0].Amount; n != 5 {
		t.Errorf("new cards today = %d, want 5", n)
	}
}

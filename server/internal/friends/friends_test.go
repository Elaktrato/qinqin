package friends_test

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/friends"
	"qinqin/internal/groups"
	"qinqin/internal/studyday"
)

var ctx = context.Background()

type world struct {
	db                  *sql.DB
	s                   *friends.Store
	now                 time.Time
	root, ann, ben, cat int64
}

// newWorld: class (ann its group admin, ben and cat members).
func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{db: db, now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	w.s = &friends.Store{DB: db, Now: func() time.Time { return w.now }}
	w.root = dbtest.User(t, db, "root")
	db.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, w.root)
	w.ann, w.ben, w.cat = dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben"), dbtest.User(t, db, "cat")
	g := &groups.Store{DB: db, Now: func() time.Time { return w.now }}
	class, err := g.Create(ctx, w.root, "Class", "")
	if err != nil {
		t.Fatal(err)
	}
	for u, role := range map[int64]string{w.ann: groups.RoleGroupAdmin, w.ben: groups.RoleMember, w.cat: groups.RoleMember} {
		if _, _, err := g.SetMember(ctx, w.root, class.ID, u, role); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestARequestToNobodyLooksLikeAnyOther(t *testing.T) {
	w := newWorld(t)
	_, err := w.s.Request(ctx, w.ben, 0, "nobody@example.com")
	must(t, err)
	_, err = w.s.Request(ctx, w.ben, w.cat, "cat")
	must(t, err)
	in, out, err := w.s.Requests(ctx, w.ben)
	must(t, err)
	if len(in) != 0 || len(out) != 2 || out[0].Label != "nobody@example.com" || out[1].Label != "cat" {
		t.Fatalf("ben's requests in=%v out=%v", in, out)
	}
	in, _, _ = w.s.Requests(ctx, w.cat)
	if len(in) != 1 || in[0].UserID != w.ben || in[0].Username != "ben" {
		t.Fatalf("cat's incoming %v", in)
	}
	// Repeating the request stores nothing new.
	w.s.Request(ctx, w.ben, w.cat, "cat")
	if _, out, _ := w.s.Requests(ctx, w.ben); len(out) != 2 {
		t.Errorf("repeat stored again: %v", out)
	}
	if _, err := w.s.Request(ctx, w.ben, w.ben, "ben"); !errors.Is(err, friends.ErrInput) {
		t.Errorf("asking oneself: %v", err)
	}
	// Requests end after 30 days.
	w.now = w.now.AddDate(0, 0, 31)
	if _, out, _ := w.s.Requests(ctx, w.ben); len(out) != 0 {
		t.Errorf("old requests stayed: %v", out)
	}
}

func TestAcceptCrossingDeclineUnfriend(t *testing.T) {
	w := newWorld(t)
	w.s.Request(ctx, w.ben, w.cat, "cat")
	in, _, _ := w.s.Requests(ctx, w.cat)
	if err := w.s.Accept(ctx, w.ben, in[0].ID); !errors.Is(err, friends.ErrNotFound) {
		t.Errorf("the sender accepting their own request: %v", err)
	}
	must(t, w.s.Accept(ctx, w.cat, in[0].ID))
	for _, pair := range [][2]int64{{w.ben, w.cat}, {w.cat, w.ben}} {
		if ok, _ := w.s.AreFriends(ctx, pair[0], pair[1]); !ok {
			t.Errorf("%v not friends", pair)
		}
	}
	if in, out, _ := w.s.Requests(ctx, w.cat); len(in)+len(out) != 0 {
		t.Errorf("requests stayed after accepting")
	}
	// Crossing requests: friends at once.
	w.s.Request(ctx, w.ann, w.ben, "ben")
	both, err := w.s.Request(ctx, w.ben, w.ann, "ann")
	if err != nil || !both {
		t.Fatalf("crossing request = %v, %v", both, err)
	}
	// Declining and cancelling.
	w.s.Request(ctx, w.ann, w.cat, "cat")
	in, _, _ = w.s.Requests(ctx, w.cat)
	if err := w.s.DeleteRequest(ctx, w.ben, in[0].ID); !errors.Is(err, friends.ErrNotFound) {
		t.Errorf("a stranger deleting a request: %v", err)
	}
	must(t, w.s.DeleteRequest(ctx, w.cat, in[0].ID))
	// Unfriend removes both ways, the nudges and the goal.
	must(t, w.s.Nudge(ctx, w.ben, w.cat, friends.NudgeKeepGoing))
	_, err = w.s.SetGoal(ctx, w.ben, w.cat, 20, "2026-11-30", "2026-11-30")
	must(t, err)
	must(t, w.s.Unfriend(ctx, w.cat, w.ben))
	if ok, _ := w.s.AreFriends(ctx, w.ben, w.cat); ok {
		t.Error("still friends")
	}
	var n int
	w.db.QueryRow(`SELECT (SELECT COUNT(*) FROM friend_nudges) + (SELECT COUNT(*) FROM friend_goals)`).Scan(&n)
	if n != 0 {
		t.Errorf("%d nudges and goals left", n)
	}
	if err := w.s.Unfriend(ctx, w.cat, w.ben); !errors.Is(err, friends.ErrNotFound) {
		t.Errorf("unfriending twice: %v", err)
	}
}

func befriend(t *testing.T, w *world, a, b int64) {
	t.Helper()
	w.s.Request(ctx, a, b, "x")
	if both, err := w.s.Request(ctx, b, a, "y"); err != nil || !both {
		t.Fatalf("befriend: %v %v", both, err)
	}
}

func TestNudgesReplaceAndMute(t *testing.T) {
	w := newWorld(t)
	if err := w.s.Nudge(ctx, w.ben, w.cat, friends.NudgeKeepGoing); !errors.Is(err, friends.ErrNotFound) {
		t.Errorf("nudging a stranger: %v", err)
	}
	befriend(t, w, w.ben, w.cat)
	if err := w.s.Nudge(ctx, w.ben, w.cat, "poke"); !errors.Is(err, friends.ErrInput) {
		t.Errorf("unknown kind: %v", err)
	}
	must(t, w.s.Nudge(ctx, w.ben, w.cat, friends.NudgeKeepGoing))
	must(t, w.s.Nudge(ctx, w.ben, w.cat, friends.NudgeStudyTogether))
	list, _ := w.s.Nudges(ctx, w.cat)
	if len(list) != 1 || list[0].Kind != friends.NudgeStudyTogether || list[0].Username != "ben" {
		t.Fatalf("nudges %v (one unseen per pair, the newest)", list)
	}
	if err := w.s.SeeNudge(ctx, w.ben, list[0].ID); !errors.Is(err, friends.ErrNotFound) {
		t.Errorf("the sender seeing it: %v", err)
	}
	must(t, w.s.SeeNudge(ctx, w.cat, list[0].ID))
	if list, _ := w.s.Nudges(ctx, w.cat); len(list) != 0 {
		t.Errorf("seen nudge still listed")
	}
	must(t, w.s.SetMuted(ctx, w.cat, w.ben, true))
	must(t, w.s.Nudge(ctx, w.ben, w.cat, friends.NudgeKeepGoing))
	if list, _ := w.s.Nudges(ctx, w.cat); len(list) != 0 {
		t.Errorf("a muted friend's nudge arrived")
	}
	if err := w.s.SetMuted(ctx, w.cat, w.ann, true); !errors.Is(err, friends.ErrNotFound) {
		t.Errorf("muting a stranger: %v", err)
	}
}

func TestSharedGoalProposeAccept(t *testing.T) {
	w := newWorld(t)
	befriend(t, w, w.ben, w.cat)
	week := "2026-11-30"
	if _, err := w.s.SetGoal(ctx, w.ben, w.cat, 4, week, week); !errors.Is(err, friends.ErrInput) {
		t.Errorf("4 minutes: %v", err)
	}
	if _, err := w.s.SetGoal(ctx, w.ben, w.ann, 20, week, week); !errors.Is(err, friends.ErrNotFound) {
		t.Errorf("a goal with a stranger: %v", err)
	}
	g, err := w.s.SetGoal(ctx, w.ben, w.cat, 20, week, week)
	must(t, err)
	if g.Accepted || g.ProposedBy != w.ben {
		t.Errorf("proposal %+v", g)
	}
	// The proposer repeating it does not accept it.
	g, _ = w.s.SetGoal(ctx, w.ben, w.cat, 20, week, week)
	if g.Accepted {
		t.Error("the proposer accepted their own goal")
	}
	g, _ = w.s.SetGoal(ctx, w.cat, w.ben, 20, week, week)
	if !g.Accepted {
		t.Errorf("same minutes by the friend: %+v, want accepted", g)
	}
	got, _ := w.s.GoalOf(ctx, w.ben, w.cat, week)
	if got == nil || !got.Accepted || got.Minutes != 20 {
		t.Errorf("goal %+v", got)
	}
	// Other minutes: a new proposal.
	g, _ = w.s.SetGoal(ctx, w.cat, w.ben, 30, week, week)
	if g.Accepted || g.ProposedBy != w.cat {
		t.Errorf("counter proposal %+v", g)
	}
	// A past week is no goal.
	if got, _ := w.s.GoalOf(ctx, w.ben, w.cat, "2026-12-07"); got != nil {
		t.Errorf("last week's goal %+v", got)
	}
	must(t, w.s.EndGoal(ctx, w.ben, w.cat))
	if got, _ := w.s.GoalOf(ctx, w.ben, w.cat, week); got != nil {
		t.Error("ended goal stayed")
	}
}

func TestCandidatesAreWhatGroupsAlreadyShow(t *testing.T) {
	w := newWorld(t)
	list, err := w.s.Candidates(ctx, w.ben)
	must(t, err)
	if len(list) != 1 || list[0].Username != "ann" {
		t.Errorf("ben's candidates %v, want only ann (members do not see each other)", list)
	}
	list, _ = w.s.Candidates(ctx, w.ann)
	if len(list) != 2 {
		t.Errorf("ann leads the class: %v", list)
	}
	if ok, _ := w.s.IsCandidate(ctx, w.ben, w.cat); ok {
		t.Error("ben may pick cat")
	}
	w.s.Request(ctx, w.ann, w.ben, "ben")
	if list, _ := w.s.Candidates(ctx, w.ann); len(list) != 1 {
		t.Errorf("an asked person stays a candidate: %v", list)
	}
}

func TestFindByNameOrEmail(t *testing.T) {
	w := newWorld(t)
	w.db.Exec(`UPDATE users SET email = 'Cat@Example.com', email_norm = 'cat@example.com' WHERE id = ?`, w.cat)
	if id, _ := w.s.FindByName(ctx, "", "cat@example.com"); id != w.cat {
		t.Errorf("by email = %d", id)
	}
	if id, _ := w.s.FindByName(ctx, "nobody", ""); id != 0 {
		t.Errorf("unknown = %d", id)
	}
	if id, _ := w.s.FindByName(ctx, "", ""); id != 0 {
		t.Errorf("empty = %d", id)
	}
}

func TestTooManyFriends(t *testing.T) {
	w := newWorld(t)
	for i := 0; i < friends.MaxFriends; i++ {
		id := dbtest.User(t, w.db, "u"+itoa(i))
		w.db.Exec(`INSERT INTO friends (user_id, target_id, created_at) VALUES (?, ?, 't'), (?, ?, 't')`, w.ben, id, id, w.ben)
	}
	w.s.Request(ctx, w.cat, w.ben, "ben")
	in, _, _ := w.s.Requests(ctx, w.ben)
	if err := w.s.Accept(ctx, w.ben, in[0].ID); !errors.Is(err, friends.ErrTooMany) {
		t.Errorf("101st friend: %v", err)
	}
}

func itoa(i int) string { return strconv.Itoa(i) }

func date(t *testing.T, s string) studyday.Date {
	d, err := studyday.ParseDate(s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

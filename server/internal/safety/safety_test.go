package safety_test

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/dbx"
	"qinqin/internal/groups"
	"qinqin/internal/safety"
)

var ctx = context.Background()

func user(t *testing.T, db *sql.DB, name string) int64 {
	t.Helper()
	u, err := auth.CreateUserWith(ctx, db, auth.NewUser{Username: name, Hash: "x"})
	if err != nil {
		t.Fatal(err)
	}
	return u.ID
}

// world: root (server admin); class 3B (ann its group admin, ben and cat
// members, pia asked to join); book club (ann and dan members, no group
// admin); eve is in no group.
type world struct {
	db                                 *sql.DB
	s                                  *safety.Store
	g                                  *groups.Store
	now                                time.Time
	root, ann, ben, cat, dan, eve, pia int64
	class, club                        int64
	suspended                          []int64
}

func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{db: db, now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	clock := func() time.Time { return w.now }
	w.g = &groups.Store{DB: db, Now: clock}
	w.s = &safety.Store{DB: db, Now: clock, Suspend: func(_ context.Context, _, id int64) error {
		w.suspended = append(w.suspended, id)
		_, err := db.Exec(`UPDATE users SET disabled_at = 't' WHERE id = ?`, id)
		return err
	}}
	w.root = user(t, db, "root")
	db.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, w.root)
	w.ann, w.ben, w.cat, w.dan, w.eve, w.pia = user(t, db, "ann"), user(t, db, "ben"), user(t, db, "cat"), user(t, db, "dan"), user(t, db, "eve"), user(t, db, "pia")
	class, err := w.g.Create(ctx, w.root, "Class 3B", "")
	if err != nil {
		t.Fatal(err)
	}
	club, err := w.g.Create(ctx, w.root, "Book club", "")
	if err != nil {
		t.Fatal(err)
	}
	w.class, w.club = class.ID, club.ID
	for _, m := range []struct {
		g, u int64
		role string
	}{{w.class, w.ann, groups.RoleGroupAdmin}, {w.class, w.ben, groups.RoleMember}, {w.class, w.cat, groups.RoleMember},
		{w.club, w.ann, groups.RoleMember}, {w.club, w.dan, groups.RoleMember}} {
		if _, _, err := w.g.SetMember(ctx, w.root, m.g, m.u, m.role); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := w.g.Request(ctx, w.ann, w.class, "pia"); err != nil {
		t.Fatal(err)
	}
	return w
}

func names(bs []safety.Block) string {
	var out []string
	for _, b := range bs {
		out = append(out, b.Username)
	}
	return strings.Join(out, ",")
}

func TestKnownPeopleAreWhatTheCallerCanAlreadySee(t *testing.T) {
	w := newWorld(t)
	cases := []struct {
		a, b int64
		want bool
		why  string
	}{
		{w.ben, w.ann, true, "a member sees the group admins of their group"},
		{w.pia, w.ann, true, "a person asked to join sees the group admins"},
		{w.ann, w.ben, true, "a group admin sees the members"},
		{w.ann, w.pia, true, "a group admin sees the people asked to join"},
		{w.ben, w.cat, false, "members do not see each other (no member list)"},
		{w.dan, w.ann, false, "the club has no group admin; members do not see each other"},
		{w.ann, w.dan, false, "ann is only a member of the club"},
		{w.eve, w.ann, false, "no group in common"},
		{w.root, w.eve, true, "a server admin sees everyone"},
		{w.ben, w.root, false, "a server admin is not visible by being one"},
		{w.ben, w.ben, false, "nobody is their own acquaintance"},
	}
	for _, c := range cases {
		got, err := w.s.Knows(ctx, c.a, c.b)
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("%s: Knows = %v, want %v", c.why, got, c.want)
		}
	}
	// A later feature's source (friends, #236) adds people.
	w.s.Acquaintances = []safety.Acquaintance{func(_ context.Context, _ dbx.Querier, a, b int64) (bool, error) {
		return a == w.ben && b == w.cat, nil
	}}
	if ok, _ := w.s.Knows(ctx, w.ben, w.cat); !ok {
		t.Error("an acquaintance source is not consulted")
	}
}

func TestBlockUnblockAndTheList(t *testing.T) {
	w := newWorld(t)
	if err := w.s.Block(ctx, w.ben, w.ann); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Block(ctx, w.ben, w.ann); err != nil {
		t.Errorf("a repeated block: %v", err)
	}
	if err := w.s.Block(ctx, w.ben, w.cat); !errors.Is(err, safety.ErrNotFound) {
		t.Errorf("blocking someone not known: %v, want ErrNotFound", err)
	}
	if err := w.s.Block(ctx, w.ben, 9999); !errors.Is(err, safety.ErrNotFound) {
		t.Errorf("blocking an unknown id: %v, want ErrNotFound", err)
	}
	if err := w.s.Block(ctx, w.ben, w.ben); !errors.Is(err, safety.ErrInput) {
		t.Errorf("blocking oneself: %v, want ErrInput", err)
	}
	list, err := w.s.Blocks(ctx, w.ben)
	if err != nil {
		t.Fatal(err)
	}
	if names(list) != "ann" || list[0].UserID != w.ann || list[0].BlockedAt == "" {
		t.Errorf("ben's blocks = %+v", list)
	}
	if other, _ := w.s.Blocks(ctx, w.ann); len(other) != 0 {
		t.Errorf("the blocked person's list shows the block: %+v", other)
	}
	// The block stays after the two stop sharing a group.
	if err := w.g.Remove(ctx, w.root, w.class, w.ben, false); err != nil {
		t.Fatal(err)
	}
	if list, _ := w.s.Blocks(ctx, w.ben); names(list) != "ann" {
		t.Errorf("the block went with the group: %+v", list)
	}
	if err := w.s.Unblock(ctx, w.ben, w.ann); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Unblock(ctx, w.ben, w.ann); err != nil {
		t.Errorf("a repeated unblock: %v", err)
	}
	if list, _ := w.s.Blocks(ctx, w.ben); len(list) != 0 {
		t.Errorf("after unblock: %+v", list)
	}
}

func TestCanInteract(t *testing.T) {
	w := newWorld(t)
	check := func(a, b int64, want bool, why string) {
		t.Helper()
		got, err := w.s.CanInteract(ctx, a, b)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: CanInteract(%d, %d) = %v, want %v", why, a, b, got, want)
		}
	}
	check(w.ben, w.cat, true, "no block")
	check(w.ben, w.ben, true, "oneself")
	if err := w.s.Block(ctx, w.ann, w.ben); err != nil {
		t.Fatal(err)
	}
	check(w.ann, w.ben, false, "the blocker")
	check(w.ben, w.ann, false, "the blocked person (a block works both ways)")
	check(w.ann, w.cat, true, "others are not touched")
	check(w.ben, 9999, false, "an unknown account")
	w.db.Exec(`UPDATE users SET disabled_at = 't' WHERE id = ?`, w.cat)
	check(w.dan, w.cat, false, "a disabled account")
	check(w.cat, w.dan, false, "a disabled account, the other way")

	peers, err := safety.BlockedPeers(ctx, w.db, w.ben)
	if err != nil {
		t.Fatal(err)
	}
	if !peers[w.ann] || len(peers) != 1 {
		t.Errorf("ben's blocked peers = %v", peers)
	}
	// The SQL form filters the same pairs.
	var n int
	err = w.db.QueryRow(`SELECT COUNT(*) FROM users u WHERE u.id <> ?1 AND `+safety.NotBlockedSQL("?1", "u.id"), w.ann).Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	var all int
	w.db.QueryRow(`SELECT COUNT(*) FROM users WHERE id <> ?`, w.ann).Scan(&all)
	if n != all-1 {
		t.Errorf("NotBlockedSQL left %d of %d, want one fewer", n, all)
	}
}

func TestTheContactRuleLimitsToGroupAdmins(t *testing.T) {
	w := newWorld(t)
	// Ben's groups switch off direct contact (#319 directContact).
	w.s.Contact = func(_ context.Context, _ dbx.Querier, userID int64) (bool, error) { return userID != w.ben, nil }
	check := func(a, b int64, want bool, why string) {
		t.Helper()
		got, err := w.s.CanInteract(ctx, a, b)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s: CanInteract = %v, want %v", why, got, want)
		}
	}
	check(w.ben, w.cat, false, "a classmate")
	check(w.cat, w.ben, false, "a classmate, the other way")
	check(w.ben, w.ann, true, "his group admin")
	check(w.ann, w.ben, true, "his group admin, the other way")
	check(w.ben, w.root, true, "a server admin")
	check(w.cat, w.dan, true, "people without the rule")
}

func TestReportsAreStoredOnlyForKnownTargetsAndOncePerReporter(t *testing.T) {
	w := newWorld(t)
	stored, err := w.s.Report(ctx, w.ben, safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: w.ann}, Reason: "harassment", Note: "Rude in the class chat.", GroupID: &w.class})
	if err != nil || !stored {
		t.Fatalf("report a known person: %v %v", stored, err)
	}
	again, err := w.s.Report(ctx, w.ben, safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: w.ann}, Reason: "spam"})
	if err != nil || again {
		t.Errorf("a second open report by the same reporter: stored=%v err=%v", again, err)
	}
	for _, c := range []struct {
		in  safety.ReportInput
		why string
	}{
		{safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: w.cat}, Reason: "spam"}, "a person the reporter cannot see"},
		{safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: 9999}, Reason: "spam"}, "an unknown id"},
		{safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: w.ben}, Reason: "spam"}, "oneself"},
	} {
		if stored, err := w.s.Report(ctx, w.ben, c.in); err != nil || stored {
			t.Errorf("%s: stored=%v err=%v, want silently not stored", c.why, stored, err)
		}
	}
	for _, c := range []struct {
		in  safety.ReportInput
		why string
	}{
		{safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: w.ann}, Reason: "rude"}, "an unknown reason"},
		{safety.ReportInput{Target: safety.Target{Kind: unregisteredKind(), ID: 1}, Reason: "spam"}, "a kind no feature registered"},
		{safety.ReportInput{Target: safety.Target{Kind: "nope", ID: 1}, Reason: "spam"}, "an unknown kind"},
		{safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: w.ann}, Reason: "other", Note: strings.Repeat("x", 1001)}, "a note too long"},
		{safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: w.ann}, Reason: "other", Note: "bell\a"}, "a control character"},
	} {
		if _, err := w.s.Report(ctx, w.ann, c.in); !errors.Is(err, safety.ErrInput) {
			t.Errorf("%s: %v, want ErrInput", c.why, err)
		}
	}
	// The group is kept only when both are active in it.
	if _, err := w.s.Report(ctx, w.ann, safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: w.pia}, Reason: "spam", GroupID: &w.class}); err != nil {
		t.Fatal(err)
	}
	list, err := w.s.List(ctx, safety.ServerScope(), safety.StatusOpen)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("open reports = %d, want 2", len(list))
	}
	byTarget := map[int64]safety.Report{}
	for _, r := range list {
		byTarget[r.Subject.ID] = r
	}
	if g := byTarget[w.ann].Group; g == nil || g.ID != w.class || g.Name != "Class 3B" {
		t.Errorf("ben's report about ann lost its group: %+v", byTarget[w.ann].Group)
	}
	if byTarget[w.pia].Group != nil {
		t.Errorf("a report about a pending member kept the group: %+v", byTarget[w.pia].Group)
	}
	if r := byTarget[w.ann]; r.Reporter == nil || r.Reporter.Name != "ben" || r.Note != "Rude in the class chat." || r.Reason != "harassment" || r.Status != safety.StatusOpen {
		t.Errorf("the server's view = %+v", r)
	}
	// The audit row names the reporter and no target.
	var actor, target sql.NullInt64
	w.db.QueryRow(`SELECT actor_id, target_id FROM auth_audit WHERE action = 'report_created' ORDER BY id LIMIT 1`).Scan(&actor, &target)
	if actor.Int64 != w.ben || target.Valid {
		t.Errorf("report_created audit: actor %v target %v", actor, target)
	}
}

func TestTheGroupQueueHidesTheReporterAndReportsAboutTheViewer(t *testing.T) {
	w := newWorld(t)
	report := func(by, about int64, g *int64) {
		t.Helper()
		if ok, err := w.s.Report(ctx, by, safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: about}, Reason: "spam", GroupID: g}); err != nil || !ok {
			t.Fatalf("report: %v %v", ok, err)
		}
	}
	report(w.ben, w.ann, &w.class) // about the group admin herself
	report(w.ann, w.cat, &w.class) // in the group
	report(w.ann, w.ben, nil)      // not in a group
	list, err := w.s.List(ctx, safety.GroupScope(w.class, w.ann), safety.StatusOpen)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Subject.Name != "cat" {
		t.Fatalf("ann's group queue = %+v, want only the report about cat", list)
	}
	if list[0].Reporter != nil {
		t.Errorf("the group queue shows the reporter: %+v", list[0].Reporter)
	}
	// The server queue has all three.
	if all, _ := w.s.List(ctx, safety.ServerScope(), safety.StatusOpen); len(all) != 3 {
		t.Errorf("server queue = %d, want 3", len(all))
	}
	// A report about the group admin cannot be acted on by her.
	var about int64
	w.db.QueryRow(`SELECT id FROM reports WHERE target_id = ?`, w.ann).Scan(&about)
	if _, err := w.s.Act(ctx, w.ann, safety.GroupScope(w.class, w.ann), about, safety.ActionDismiss, ""); !errors.Is(err, safety.ErrNotFound) {
		t.Errorf("a group admin dismissing a report about herself: %v, want ErrNotFound", err)
	}
	// Another group's report is not found under this group.
	if _, err := w.s.Act(ctx, w.ann, safety.GroupScope(w.club, w.ann), list[0].ID, safety.ActionDismiss, ""); !errors.Is(err, safety.ErrNotFound) {
		t.Errorf("a report under another group: %v, want ErrNotFound", err)
	}
}

// unregisteredKind is a reserved content kind no feature has registered yet
// (once every one is, an unknown name stands in).
func unregisteredKind() string {
	for _, k := range safety.ReservedKinds() {
		if !slices.Contains(safety.Kinds(), k) {
			return k
		}
	}
	return "nope"
}

// testKindName is the content kind testKind registers: not a feature's kind,
// as the features' kinds are registered in this test binary too.
const testKindName = "testComment"

// testKind registers a content kind for the test: items 1..3 owned by
// owner, in group (0: none); item 3 is not visible to anyone but the owner.
func testKind(t *testing.T, owner, group int64) {
	t.Helper()
	undo := safety.RegisterTestKind(safety.ContentKind{Name: testKindName, Lookup: func(_ context.Context, _ dbx.Querier, viewer, id int64) (safety.Content, error) {
		if id < 1 || id > 3 {
			return safety.Content{}, safety.ErrNotFound
		}
		c := safety.Content{Owner: owner, Visible: id != 3 || viewer == owner}
		if group != 0 {
			c.GroupID = &group
		}
		return c, nil
	}})
	t.Cleanup(undo)
}

func TestContentReportsHideUnhideAndForget(t *testing.T) {
	w := newWorld(t)
	testKind(t, w.cat, w.class)
	in := func(id int64) safety.ReportInput {
		return safety.ReportInput{Target: safety.Target{Kind: testKindName, ID: id}, Reason: "hate"}
	}
	if ok, err := w.s.Report(ctx, w.ben, in(1)); err != nil || !ok {
		t.Fatalf("report content: %v %v", ok, err)
	}
	for _, id := range []int64{3, 7} {
		if ok, err := w.s.Report(ctx, w.ben, in(id)); err != nil || ok {
			t.Errorf("content %d (invisible or unknown): stored=%v err=%v", id, ok, err)
		}
	}
	list, _ := w.s.List(ctx, safety.GroupScope(w.class, w.ann), safety.StatusOpen)
	if len(list) != 1 || list[0].Subject.ID != w.cat || list[0].Group == nil || list[0].Target != (safety.Target{Kind: testKindName, ID: 1}) {
		t.Fatalf("the group admin's queue = %+v", list)
	}
	id := list[0].ID
	r, err := w.s.Act(ctx, w.ann, safety.GroupScope(w.class, w.ann), id, safety.ActionHide, "")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Hidden || r.Status != safety.StatusClosed || r.Resolution == nil || *r.Resolution != safety.ActionHide {
		t.Errorf("after hide: %+v", r)
	}
	if h, _ := safety.IsHidden(ctx, w.db, testKindName, 1); !h {
		t.Error("IsHidden after hide")
	}
	var visible int
	w.db.QueryRow(`SELECT COUNT(*) FROM (SELECT 1 AS id UNION SELECT 2) c WHERE ` + safety.NotHiddenSQL(testKindName, "c.id")).Scan(&visible)
	if visible != 1 {
		t.Errorf("NotHiddenSQL left %d of 2, want 1", visible)
	}
	if _, err := w.s.Act(ctx, w.root, safety.ServerScope(), id, safety.ActionUnhide, ""); err != nil {
		t.Fatal(err)
	}
	if h, _ := safety.IsHidden(ctx, w.db, testKindName, 1); h {
		t.Error("still hidden after unhide")
	}
	if _, err := w.s.Act(ctx, w.root, safety.ServerScope(), id, safety.ActionHide, ""); err != nil {
		t.Fatal(err)
	}
	// The content is deleted the normal way: its mark and its reports go.
	tx, _ := w.db.Begin()
	if err := safety.ForgetContent(ctx, tx, testKindName, 1); err != nil {
		t.Fatal(err)
	}
	tx.Commit()
	var reports, hidden int
	w.db.QueryRow(`SELECT COUNT(*) FROM reports`).Scan(&reports)
	w.db.QueryRow(`SELECT COUNT(*) FROM hidden_content`).Scan(&hidden)
	if reports != 0 || hidden != 0 {
		t.Errorf("after ForgetContent: %d reports, %d hidden", reports, hidden)
	}
	// hide is for content only.
	w.s.Report(ctx, w.ben, safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: w.ann}, Reason: "spam"})
	var userReport int64
	w.db.QueryRow(`SELECT id FROM reports WHERE content_kind = 'user'`).Scan(&userReport)
	if _, err := w.s.Act(ctx, w.root, safety.ServerScope(), userReport, safety.ActionHide, ""); !errors.Is(err, safety.ErrInput) {
		t.Errorf("hiding a person: %v, want ErrInput", err)
	}
}

func TestWarnSuspendAndDismiss(t *testing.T) {
	w := newWorld(t)
	report := func(by, about int64, g *int64) int64 {
		t.Helper()
		if ok, err := w.s.Report(ctx, by, safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: about}, Reason: "harassment", GroupID: g}); err != nil || !ok {
			t.Fatalf("report: %v %v", ok, err)
		}
		var id int64
		w.db.QueryRow(`SELECT MAX(id) FROM reports`).Scan(&id)
		return id
	}
	inGroup := report(w.ann, w.cat, &w.class)
	if _, err := w.s.Act(ctx, w.ann, safety.GroupScope(w.class, w.ann), inGroup, safety.ActionSuspend, ""); !errors.Is(err, safety.ErrNotAllowed) {
		t.Errorf("a group admin suspending: %v, want ErrNotAllowed", err)
	}
	if _, err := w.s.Act(ctx, w.ann, safety.GroupScope(w.class, w.ann), inGroup, safety.ActionWarn, "Please be kind."); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Act(ctx, w.ann, safety.GroupScope(w.class, w.ann), inGroup, "ban", ""); !errors.Is(err, safety.ErrInput) {
		t.Errorf("an unknown action: %v", err)
	}
	ws, err := w.s.Warnings(ctx, w.cat)
	if err != nil {
		t.Fatal(err)
	}
	if len(ws) != 1 || ws[0].Source != safety.SourceGroup || ws[0].Group == nil || ws[0].Group.Name != "Class 3B" || ws[0].Reason != "harassment" || ws[0].Message != "Please be kind." {
		t.Fatalf("cat's warnings = %+v", ws)
	}
	if strings.Contains(strings.ToLower(ws[0].Message+ws[0].Reason), "ann") {
		t.Error("the warning names the reporter")
	}
	if err := w.s.SeeWarning(ctx, w.ben, ws[0].ID); !errors.Is(err, safety.ErrNotFound) {
		t.Errorf("another user marks cat's warning seen: %v", err)
	}
	if err := w.s.SeeWarning(ctx, w.cat, ws[0].ID); err != nil {
		t.Fatal(err)
	}
	if ws, _ := w.s.Warnings(ctx, w.cat); len(ws) != 0 {
		t.Errorf("a seen warning shows again: %+v", ws)
	}
	// A message too long is refused.
	other := report(w.ann, w.ben, &w.class)
	if _, err := w.s.Act(ctx, w.root, safety.ServerScope(), other, safety.ActionWarn, strings.Repeat("x", 501)); !errors.Is(err, safety.ErrInput) {
		t.Errorf("a long warning: %v", err)
	}
	if _, err := w.s.Act(ctx, w.root, safety.ServerScope(), other, safety.ActionSuspend, ""); err != nil {
		t.Fatal(err)
	}
	if len(w.suspended) != 1 || w.suspended[0] != w.ben {
		t.Errorf("suspended = %v", w.suspended)
	}
	// Never an administrator.
	adminReport := report(w.root, w.ann, nil)
	w.db.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, w.ann)
	if _, err := w.s.Act(ctx, w.root, safety.ServerScope(), adminReport, safety.ActionSuspend, ""); !errors.Is(err, safety.ErrNotAllowed) {
		t.Errorf("suspending an administrator: %v, want ErrNotAllowed", err)
	}
	r, err := w.s.Act(ctx, w.root, safety.ServerScope(), adminReport, safety.ActionDismiss, "")
	if err != nil || r.Status != safety.StatusClosed || *r.Resolution != safety.ActionDismiss {
		t.Fatalf("dismiss: %+v %v", r, err)
	}
	if open, _ := w.s.List(ctx, safety.ServerScope(), safety.StatusOpen); len(open) != 0 {
		t.Errorf("open after acting on all: %d", len(open))
	}
	if closed, _ := w.s.List(ctx, safety.ServerScope(), safety.StatusClosed); len(closed) != 3 {
		t.Errorf("closed = %d, want 3", len(closed))
	}
	var actions int
	w.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'report_action'`).Scan(&actions)
	if actions != 3 {
		t.Errorf("report_action audit rows = %d, want 3 (warn, suspend, dismiss)", actions)
	}
	var to string
	w.db.QueryRow(`SELECT json_extract(detail, '$.to') FROM auth_audit WHERE action = 'report_action' AND actor_id = ? ORDER BY id LIMIT 1`, w.ann).Scan(&to)
	if to != "warn" {
		t.Errorf("the group admin's audit row: to = %q", to)
	}
}

func TestDeletingAccountsAndGroups(t *testing.T) {
	w := newWorld(t)
	w.s.Block(ctx, w.ben, w.ann)
	w.s.Block(ctx, w.ann, w.cat)
	w.s.Report(ctx, w.ben, safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: w.ann}, Reason: "spam", GroupID: &w.class})
	w.s.Report(ctx, w.ann, safety.ReportInput{Target: safety.Target{Kind: safety.KindUser, ID: w.cat}, Reason: "spam", GroupID: &w.class})
	var aboutCat int64
	w.db.QueryRow(`SELECT id FROM reports WHERE target_id = ?`, w.cat).Scan(&aboutCat)
	if _, err := w.s.Act(ctx, w.root, safety.ServerScope(), aboutCat, safety.ActionWarn, ""); err != nil {
		t.Fatal(err)
	}
	// The group goes: reports and warnings stay with the server.
	if err := w.g.Delete(ctx, w.root, w.class); err != nil {
		t.Fatal(err)
	}
	var withGroup int
	w.db.QueryRow(`SELECT (SELECT COUNT(*) FROM reports WHERE group_id IS NOT NULL) + (SELECT COUNT(*) FROM safety_warnings WHERE group_id IS NOT NULL)`).Scan(&withGroup)
	if withGroup != 0 {
		t.Errorf("rows still name the deleted group: %d", withGroup)
	}
	if all, _ := w.s.List(ctx, safety.ServerScope(), ""); len(all) != 2 {
		t.Errorf("reports after the group's deletion = %d, want 2", len(all))
	}
	// Ann's account goes: blocks on either side, reports about her; her own
	// report stays without the reporter.
	if err := auth.NewUsers(w.db).DeleteUser(ctx, w.root, w.ann, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	var blocks, aboutAnn, byNobody int
	w.db.QueryRow(`SELECT COUNT(*) FROM user_blocks`).Scan(&blocks)
	w.db.QueryRow(`SELECT COUNT(*) FROM reports WHERE target_id = ?`, w.ann).Scan(&aboutAnn)
	w.db.QueryRow(`SELECT COUNT(*) FROM reports WHERE created_by IS NULL AND target_id = ?`, w.cat).Scan(&byNobody)
	if blocks != 0 || aboutAnn != 0 || byNobody != 1 {
		t.Errorf("after ann's deletion: blocks %d, reports about her %d, her report kept without reporter %d", blocks, aboutAnn, byNobody)
	}
	// Cat's account goes with her warning; the moderator's goes, the
	// warning's author is cleared.
	if err := auth.NewUsers(w.db).DeleteUser(ctx, w.root, w.cat, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	var warnings int
	w.db.QueryRow(`SELECT COUNT(*) FROM safety_warnings`).Scan(&warnings)
	if warnings != 0 {
		t.Errorf("cat's warning outlived her account")
	}
}

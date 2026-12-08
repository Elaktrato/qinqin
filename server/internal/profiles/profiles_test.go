package profiles_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/friends"
	"qinqin/internal/groups"
	"qinqin/internal/profiles"
)

var ctx = context.Background()

type world struct {
	db                       *sql.DB
	s                        *profiles.Store
	f                        *friends.Store
	now                      time.Time
	root, ann, ben, cat, dan int64
	class, club              int64
}

// newWorld: Class (ann its group admin, ben and cat members), Club (ben and
// cat plain members), dan in no group.
func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{db: db, now: time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)}
	clock := func() time.Time { return w.now }
	w.s = &profiles.Store{DB: db, Now: clock}
	w.f = &friends.Store{DB: db, Now: clock}
	w.root = dbtest.User(t, db, "root")
	db.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, w.root)
	w.ann, w.ben, w.cat, w.dan = dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben"), dbtest.User(t, db, "cat"), dbtest.User(t, db, "dan")
	g := &groups.Store{DB: db, Now: clock}
	class, err := g.Create(ctx, w.root, "Class", "")
	must(t, err)
	club, err := g.Create(ctx, w.root, "Club", "")
	must(t, err)
	w.class, w.club = class.ID, club.ID
	for u, role := range map[int64]string{w.ann: groups.RoleGroupAdmin, w.ben: groups.RoleMember, w.cat: groups.RoleMember} {
		_, _, err := g.SetMember(ctx, w.root, class.ID, u, role)
		must(t, err)
	}
	for _, u := range []int64{w.ben, w.cat} {
		_, _, err := g.SetMember(ctx, w.root, club.ID, u, groups.RoleMember)
		must(t, err)
	}
	return w
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (w *world) rel(t *testing.T, viewer, owner int64) profiles.Relation {
	t.Helper()
	r, err := w.s.RelationOf(ctx, viewer, owner)
	must(t, err)
	return r.Relation
}

func TestRelations(t *testing.T) {
	w := newWorld(t)
	if got := w.rel(t, w.ben, w.ben); got != profiles.Self {
		t.Errorf("self: %s", got)
	}
	// A group admin and a member of their group see each other; two plain
	// members do not (#313 shows plain members no member list).
	if got := w.rel(t, w.ben, w.ann); got != profiles.Group {
		t.Errorf("member to group admin: %s", got)
	}
	if got := w.rel(t, w.ann, w.ben); got != profiles.Group {
		t.Errorf("group admin to member: %s", got)
	}
	if got := w.rel(t, w.ben, w.cat); got != profiles.None {
		t.Errorf("two plain members: %s", got)
	}
	if got := w.rel(t, w.dan, w.ben); got != profiles.None {
		t.Errorf("a stranger: %s", got)
	}
	// An open request relates both people; the recipient sees its id.
	_, err := w.f.Request(ctx, w.dan, w.ben, "ben")
	must(t, err)
	r, err := w.s.RelationOf(ctx, w.ben, w.dan)
	must(t, err)
	if r.Relation != profiles.Requester || r.Request == nil || !r.Request.Incoming {
		t.Errorf("recipient of a request: %+v", r)
	}
	r, err = w.s.RelationOf(ctx, w.dan, w.ben)
	must(t, err)
	if r.Relation != profiles.Requester || r.Request == nil || r.Request.Incoming {
		t.Errorf("sender of a request: %+v", r)
	}
	// A request older than 30 days relates nobody.
	w.now = w.now.AddDate(0, 0, 31)
	if got := w.rel(t, w.ben, w.dan); got != profiles.None {
		t.Errorf("expired request: %s", got)
	}
	// Friends win over the group relation and carry the date.
	_, err = w.f.Request(ctx, w.ben, w.ann, "ann")
	must(t, err)
	_, err = w.f.Request(ctx, w.ann, w.ben, "ben")
	must(t, err)
	r, err = w.s.RelationOf(ctx, w.ben, w.ann)
	must(t, err)
	if r.Relation != profiles.Friend || r.FriendsSince == nil {
		t.Errorf("friends: %+v", r)
	}
}

func TestPrivacyDefaultsAndTodaysSwitches(t *testing.T) {
	w := newWorld(t)
	p, err := w.s.PrivacyOf(ctx, w.ben)
	must(t, err)
	if p != profiles.DefaultPrivacy() {
		t.Errorf("no row: %+v", p)
	}
	// Today's friend switches (#236) read as Friends, never wider.
	must(t, w.f.SetSharing(ctx, w.ben, friends.Sharing{Streak: true, Week: true}))
	p, err = w.s.PrivacyOf(ctx, w.ben)
	must(t, err)
	if p.Streak != profiles.Friends || p.Week != profiles.Friends || p.Goal != profiles.OnlyMe || p.About != profiles.OnlyMe {
		t.Errorf("after the switches: %+v", p)
	}
	// A wider audience is kept when the friends switch stays on, and the
	// friends view still reads it as shared.
	p.Streak, p.Course, p.GroupRequests = profiles.Everyone, profiles.Groups, false
	must(t, w.s.SetPrivacy(ctx, w.ben, p))
	must(t, w.f.SetSharing(ctx, w.ben, friends.Sharing{Streak: true, Week: false, Course: true}))
	p, err = w.s.PrivacyOf(ctx, w.ben)
	must(t, err)
	if p.Streak != profiles.Everyone || p.Course != profiles.Groups || p.Week != profiles.OnlyMe || p.GroupRequests {
		t.Errorf("after the switches again: %+v", p)
	}
	sh, err := w.f.SharingOf(ctx, w.ben)
	must(t, err)
	if !sh.Streak || !sh.Course || sh.Week || sh.Goal {
		t.Errorf("friends sharing %+v", sh)
	}
}

func TestGroupRequestsOffLeavesTheCandidates(t *testing.T) {
	w := newWorld(t)
	c, err := w.f.Candidates(ctx, w.ann)
	must(t, err)
	if len(c) != 2 {
		t.Fatalf("ann's candidates %+v", c)
	}
	p := profiles.DefaultPrivacy()
	p.GroupRequests = false
	must(t, w.s.SetPrivacy(ctx, w.ben, p))
	c, err = w.f.Candidates(ctx, w.ann)
	must(t, err)
	if len(c) != 1 || c[0].UserID != w.cat {
		t.Errorf("ben still offered: %+v", c)
	}
	if ok, err := w.f.IsCandidate(ctx, w.ann, w.ben); err != nil || ok {
		t.Errorf("IsCandidate(ann, ben) = %v %v", ok, err)
	}
	// Ben can still ask from his own list.
	if ok, err := w.f.IsCandidate(ctx, w.ben, w.ann); err != nil || !ok {
		t.Errorf("IsCandidate(ben, ann) = %v %v", ok, err)
	}
}

func TestFields(t *testing.T) {
	w := newWorld(t)
	f, err := w.s.FieldsOf(ctx, w.ben)
	must(t, err)
	if f.Name != "" || f.About != "" || f.Tint != nil || len(f.Languages) != 0 {
		t.Errorf("no row: %+v", f)
	}
	_, err = w.db.Exec(`INSERT INTO workspaces (user_id, language, name, settings, updated_at) VALUES (?, 'zh', '', '{}', 't'), (?, 'ja', '', '{}', 't')`, w.ben, w.ben)
	must(t, err)
	langs, err := w.s.WorkspaceLanguages(ctx, w.ben)
	must(t, err)
	if strings.Join(langs, ",") != "ja,zh" && strings.Join(langs, ",") != "zh,ja" {
		t.Errorf("workspace languages %v", langs)
	}
	one := 1
	in := profiles.Fields{Name: "  Ben  ", About: "Reading 活着 slowly.", Tint: &one, Languages: []string{"zh", "zh"}}
	clean, err := profiles.Clean(in, langs)
	must(t, err)
	if clean.Name != "Ben" || len(clean.Languages) != 1 {
		t.Errorf("clean %+v", clean)
	}
	must(t, w.s.SetFields(ctx, w.ben, clean))
	got, err := w.s.FieldsOf(ctx, w.ben)
	must(t, err)
	if got.Name != "Ben" || got.About != "Reading 活着 slowly." || got.Tint == nil || *got.Tint != 1 || len(got.Languages) != 1 {
		t.Errorf("read back %+v", got)
	}
	five := 4
	bad := []profiles.Fields{
		{Name: strings.Repeat("a", profiles.NameMax+1)},
		{About: strings.Repeat("あ", profiles.AboutMax+1)},
		{Name: "a\x00b"},
		{Tint: &five},
		{Languages: []string{"de"}},
	}
	for _, b := range bad {
		if _, err := profiles.Clean(b, langs); !errors.Is(err, profiles.ErrInput) {
			t.Errorf("Clean(%+v) = %v, want ErrInput", b, err)
		}
	}
	// A line break in about is kept; in a name it is not allowed.
	if _, err := profiles.Clean(profiles.Fields{About: "one\ntwo"}, langs); err != nil {
		t.Errorf("about with a line break: %v", err)
	}
	if _, err := profiles.Clean(profiles.Fields{Name: "one\ntwo"}, langs); !errors.Is(err, profiles.ErrInput) {
		t.Errorf("name with a line break: %v", err)
	}
}

func TestSharedGroupsFollowWhatEachAlreadySees(t *testing.T) {
	w := newWorld(t)
	mine, err := w.s.SharedGroups(ctx, w.ben, w.ben)
	must(t, err)
	if len(mine) != 2 {
		t.Errorf("own groups %+v", mine)
	}
	// ann leads Class where ben is: shown. Club has no group admin in
	// common, so ben and cat (plain members of both) see none.
	got, err := w.s.SharedGroups(ctx, w.ann, w.ben)
	must(t, err)
	if len(got) != 1 || got[0].Name != "Class" {
		t.Errorf("ann and ben share %+v", got)
	}
	got, err = w.s.SharedGroups(ctx, w.ben, w.cat)
	must(t, err)
	if len(got) != 0 {
		t.Errorf("two plain members share %+v", got)
	}
}

func TestJoined(t *testing.T) {
	w := newWorld(t)
	_, err := w.db.Exec(`UPDATE users SET created_at = '2026-06-14T08:00:00Z' WHERE id = ?`, w.ben)
	must(t, err)
	got, err := w.s.Joined(ctx, w.ben)
	must(t, err)
	if got != "2026-06" {
		t.Errorf("joined %q", got)
	}
}

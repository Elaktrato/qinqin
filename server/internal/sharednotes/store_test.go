package sharednotes_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
	"qinqin/internal/safety"
	"qinqin/internal/sharednotes"
)

var ctx = context.Background()

const entry = int64(42)

type world struct {
	db                  *sql.DB
	s                   *sharednotes.Store
	g                   *groups.Store
	clock               time.Time
	root, ann, ben, cat int64
	class               int64 // ann and ben
}

func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{db: db, clock: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	w.g = &groups.Store{DB: db, Now: func() time.Time { return w.clock }}
	w.s = &sharednotes.Store{DB: db, Now: func() time.Time { return w.clock }}
	w.root = dbtest.User(t, db, "root")
	w.ann, w.ben, w.cat = dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben"), dbtest.User(t, db, "cat")
	g, err := w.g.Create(ctx, w.root, "Class", "")
	must(t, err)
	w.class = g.ID
	for _, u := range []int64{w.ann, w.ben} {
		_, _, err := w.g.SetMember(ctx, w.root, g.ID, u, groups.RoleMember)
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

func all(int64) bool { return true }

func (w *world) publish(t *testing.T, user int64, text string, group *int64, anon bool) sharednotes.Note {
	t.Helper()
	w.clock = w.clock.Add(time.Minute)
	n, err := w.s.Publish(ctx, user, entry, sharednotes.Input{Text: text, Language: "en", GroupID: group, Anonymous: anon})
	must(t, err)
	return n
}

func texts(l []sharednotes.Note) string {
	out := []string{}
	for _, n := range l {
		out = append(out, n.Text)
	}
	return strings.Join(out, ",")
}

func (w *world) list(t *testing.T, viewer int64) []sharednotes.Note {
	t.Helper()
	l, err := w.s.List(ctx, viewer, entry, all)
	must(t, err)
	return l
}

func TestCleanText(t *testing.T) {
	cases := []struct {
		in, want string
		ok       bool
	}{
		{"  a\r\nb\rc  \n", "a\nb\nc", true},
		{"<b>x</b>", "<b>x</b>", true},
		{"tab\there", "tab\there", true},
		{"   \n ", "", false},
		{"bell\a", "", false},
		{strings.Repeat("字", 1000), strings.Repeat("字", 1000), true},
		{strings.Repeat("字", 1001), "", false},
	}
	for _, c := range cases {
		got, err := sharednotes.CleanText(c.in)
		if (err == nil) != c.ok || (c.ok && got != c.want) {
			t.Errorf("CleanText(%q) = %q, %v", c.in, got, err)
		}
		if err != nil && !errors.Is(err, sharednotes.ErrInput) {
			t.Errorf("CleanText(%q) error %v is not ErrInput", c.in, err)
		}
	}
	for tag, ok := range map[string]bool{"en": true, "de": true, "zh-hans": true, "ja": true, "EN": false, "": false, "e": false, "en_US": false, "x-" + strings.Repeat("a", 40): false} {
		if sharednotes.ValidLanguage(tag) != ok {
			t.Errorf("ValidLanguage(%q) != %v", tag, ok)
		}
	}
}

func TestVisibilityPerScope(t *testing.T) {
	w := newWorld(t)
	w.publish(t, w.ann, "server", nil, false)
	w.publish(t, w.ann, "class", &w.class, false)
	if got := texts(w.list(t, w.ben)); got != "class,server" {
		t.Errorf("ben (in the class) sees %q", got)
	}
	if got := texts(w.list(t, w.cat)); got != "server" {
		t.Errorf("cat (not in the class) sees %q", got)
	}
	// keep leaves out authors out of reach.
	l, err := w.s.List(ctx, w.ben, entry, func(a int64) bool { return a != w.ann })
	must(t, err)
	if len(l) != 0 {
		t.Errorf("an author out of reach is listed: %q", texts(l))
	}
	// Publishing to a group one is not an active member of is not found.
	if _, err := w.s.Publish(ctx, w.cat, entry, sharednotes.Input{Text: "x", Language: "en", GroupID: &w.class}); !errors.Is(err, sharednotes.ErrNotFound) {
		t.Errorf("cat publishes to the class: %v", err)
	}
	// The author leaves the group: members stop seeing the note, the author keeps it.
	must(t, w.g.Leave(ctx, w.ann, w.class))
	if got := texts(w.list(t, w.ben)); got != "server" {
		t.Errorf("after ann left, ben sees %q", got)
	}
	if got := texts(w.list(t, w.ann)); got != "class,server" {
		t.Errorf("ann sees her own %q", got)
	}
}

func TestAnonymousHidesTheAuthorFromOthersOnly(t *testing.T) {
	w := newWorld(t)
	n := w.publish(t, w.ann, "anon", &w.class, true)
	if n.Author == nil || !n.Mine || !n.Anonymous {
		t.Errorf("the author's own view %+v", n)
	}
	l := w.list(t, w.ben)
	if len(l) != 1 || l[0].Author != nil || l[0].Mine || !l[0].Anonymous {
		t.Fatalf("ben's view of an anonymous note %+v", l)
	}
	// Reports about it go to the server admins only (no group).
	c, err := sharednotes.Lookup(ctx, w.db, w.ben, n.ID)
	must(t, err)
	if c.Owner != w.ann || c.GroupID != nil || !c.Visible {
		t.Errorf("anonymous lookup %+v", c)
	}
	named := w.publish(t, w.ann, "named", &w.class, false)
	c, err = sharednotes.Lookup(ctx, w.db, w.ben, named.ID)
	must(t, err)
	if c.GroupID == nil || *c.GroupID != w.class {
		t.Errorf("named group note lookup %+v", c)
	}
	if _, err := sharednotes.Lookup(ctx, w.db, w.cat, named.ID); !errors.Is(err, safety.ErrNotFound) {
		t.Errorf("cat looks up a class note: %v", err)
	}
}

func TestOrderVotesThenNewest(t *testing.T) {
	w := newWorld(t)
	a := w.publish(t, w.ann, "a", nil, false)
	w.publish(t, w.ann, "b", nil, false)
	c := w.publish(t, w.ben, "c", nil, false)
	if got := texts(w.list(t, w.cat)); got != "c,b,a" {
		t.Errorf("newest first %q", got)
	}
	votes, voted, err := w.s.Vote(ctx, w.cat, a.ID, true)
	must(t, err)
	if votes != 1 || !voted {
		t.Errorf("vote %d %v", votes, voted)
	}
	// A second vote by the same person counts once.
	votes, _, err = w.s.Vote(ctx, w.cat, a.ID, true)
	must(t, err)
	if votes != 1 {
		t.Errorf("a second vote counted: %d", votes)
	}
	_, _, err = w.s.Vote(ctx, w.ann, c.ID, true)
	must(t, err)
	_, _, err = w.s.Vote(ctx, w.cat, c.ID, true)
	must(t, err)
	l := w.list(t, w.cat)
	if texts(l) != "c,a,b" || l[0].Votes != 2 || !l[0].Voted || l[2].Voted {
		t.Errorf("by votes %q %+v", texts(l), l)
	}
	votes, voted, err = w.s.Vote(ctx, w.cat, c.ID, false)
	must(t, err)
	if votes != 1 || voted {
		t.Errorf("unvote %d %v", votes, voted)
	}
	if _, _, err := w.s.Vote(ctx, w.ann, a.ID, true); !errors.Is(err, sharednotes.ErrInput) {
		t.Errorf("vote on one's own note: %v", err)
	}
}

func TestEditAndWithdrawOwnOnly(t *testing.T) {
	w := newWorld(t)
	n := w.publish(t, w.ann, "first", nil, false)
	if _, err := w.s.Update(ctx, w.ben, n.ID, sharednotes.Input{Text: "x", Language: "en"}); !errors.Is(err, sharednotes.ErrNotFound) {
		t.Errorf("ben edits ann's note: %v", err)
	}
	w.clock = w.clock.Add(time.Hour)
	up, err := w.s.Update(ctx, w.ann, n.ID, sharednotes.Input{Text: "second", Language: "de", Anonymous: true, GroupID: &w.class})
	must(t, err)
	if up.Text != "second" || up.Language != "de" || !up.Anonymous || up.Group == nil || up.Group.Name != "Class" || up.UpdatedAt == n.UpdatedAt {
		t.Errorf("edited %+v", up)
	}
	if got := texts(w.list(t, w.cat)); got != "" {
		t.Errorf("moved to the class, cat still sees %q", got)
	}
	_, _, err = w.s.Vote(ctx, w.ben, n.ID, true)
	must(t, err)
	_, err = w.db.Exec(`INSERT INTO hidden_content (content_kind, content_id, created_at) VALUES ('note', ?, 't')`, n.ID)
	must(t, err)
	if err := w.s.Withdraw(ctx, w.ben, n.ID); !errors.Is(err, sharednotes.ErrNotFound) {
		t.Errorf("ben withdraws ann's note: %v", err)
	}
	must(t, w.s.Withdraw(ctx, w.ann, n.ID))
	for _, q := range []string{`SELECT COUNT(*) FROM shared_notes`, `SELECT COUNT(*) FROM shared_note_votes`, `SELECT COUNT(*) FROM hidden_content`} {
		var c int
		must(t, w.db.QueryRow(q).Scan(&c))
		if c != 0 {
			t.Errorf("%s = %d after withdraw", q, c)
		}
	}
}

func TestHiddenOnlyForTheAuthor(t *testing.T) {
	w := newWorld(t)
	n := w.publish(t, w.ann, "rude", nil, false)
	_, err := w.db.Exec(`INSERT INTO hidden_content (content_kind, content_id, created_at) VALUES ('note', ?, 't')`, n.ID)
	must(t, err)
	if got := texts(w.list(t, w.ben)); got != "" {
		t.Errorf("ben sees a hidden note %q", got)
	}
	l := w.list(t, w.ann)
	if len(l) != 1 || !l[0].Hidden {
		t.Errorf("ann's own hidden note %+v", l)
	}
	if _, _, err := w.s.Vote(ctx, w.ben, n.ID, true); !errors.Is(err, sharednotes.ErrNotFound) {
		t.Errorf("vote on a hidden note: %v", err)
	}
}

func TestLimits(t *testing.T) {
	w := newWorld(t)
	for i := 0; i < sharednotes.MaxPerEntry; i++ {
		w.publish(t, w.ann, "n", nil, false)
	}
	if _, err := w.s.Publish(ctx, w.ann, entry, sharednotes.Input{Text: "one more", Language: "en"}); !errors.Is(err, sharednotes.ErrInput) {
		t.Errorf("past the per-entry limit: %v", err)
	}
	if _, err := w.s.Publish(ctx, w.ben, entry, sharednotes.Input{Text: "x", Language: "English"}); !errors.Is(err, sharednotes.ErrInput) {
		t.Errorf("bad language: %v", err)
	}
}

func TestGroupDeleteTakesItsNotes(t *testing.T) {
	w := newWorld(t)
	n := w.publish(t, w.ann, "class", &w.class, false)
	w.publish(t, w.ann, "server", nil, false)
	_, _, err := w.s.Vote(ctx, w.ben, n.ID, true)
	must(t, err)
	_, err = w.db.Exec(`INSERT INTO hidden_content (content_kind, content_id, created_at) VALUES ('note', ?, 't')`, n.ID)
	must(t, err)
	must(t, w.g.Delete(ctx, w.root, w.class))
	if got := texts(w.list(t, w.ann)); got != "server" {
		t.Errorf("after the group went ann has %q", got)
	}
	for _, q := range []string{`SELECT COUNT(*) FROM shared_note_votes`, `SELECT COUNT(*) FROM hidden_content`} {
		var c int
		must(t, w.db.QueryRow(q).Scan(&c))
		if c != 0 {
			t.Errorf("%s = %d after the group went", q, c)
		}
	}
}

// A note for all my groups (#361, design §12) is seen by whoever shares an active group with its author when it is
// read, and by nobody else; it names no group and its reports go to the server administrators.
func TestAllMyGroups(t *testing.T) {
	w := newWorld(t)
	club, err := w.g.Create(ctx, w.root, "Club", "")
	must(t, err)
	_, _, err = w.g.SetMember(ctx, w.root, club.ID, w.cat, groups.RoleMember)
	must(t, err)
	_, _, err = w.g.SetMember(ctx, w.root, club.ID, w.ann, groups.RoleMember)
	must(t, err)
	n, err := w.s.Publish(ctx, w.ann, entry, sharednotes.Input{Text: "groups", Language: "en", AllGroups: true})
	must(t, err)
	if !n.AllGroups || n.Group != nil {
		t.Fatalf("note = %+v, want allGroups and no group", n)
	}
	for _, viewer := range []int64{w.ann, w.ben, w.cat} {
		if got := texts(w.list(t, viewer)); got != "groups" {
			t.Errorf("viewer %d sees %q, want the note", viewer, got)
		}
	}
	if got := texts(w.list(t, w.root)); got != "" {
		t.Errorf("root (in no group with ann) sees %q", got)
	}
	// Leaving the shared group hides it again: membership is read with the note.
	must(t, w.g.Leave(ctx, w.cat, club.ID))
	if got := texts(w.list(t, w.cat)); got != "" {
		t.Errorf("cat after leaving sees %q", got)
	}
	c, err := sharednotes.Lookup(ctx, w.db, w.ben, n.ID)
	must(t, err)
	if c.GroupID != nil {
		t.Errorf("report group = %v, want none (server administrators)", *c.GroupID)
	}
	if _, err := w.s.Publish(ctx, w.ann, entry, sharednotes.Input{Text: "x", Language: "en", AllGroups: true, GroupID: &w.class}); !errors.Is(err, sharednotes.ErrInput) {
		t.Errorf("all groups with a group: err = %v, want ErrInput", err)
	}
	// Editing back to the whole server clears it.
	n, err = w.s.Update(ctx, w.ann, n.ID, sharednotes.Input{Text: "groups", Language: "en"})
	must(t, err)
	if n.AllGroups {
		t.Errorf("after edit allGroups stayed")
	}
}

package announcements_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"qinqin/internal/announcements"
	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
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

// world: root (server admin); class 3B (ann its group admin, ben a member,
// pia asked to join), book club (cat a member); dan is in no group.
type world struct {
	db                            *sql.DB
	s                             *announcements.Store
	g                             *groups.Store
	now                           time.Time
	root, ann, ben, cat, dan, pia int64
	class, club                   int64
}

func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{db: db, now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	clock := func() time.Time { return w.now }
	w.s = &announcements.Store{DB: db, Now: clock}
	w.g = &groups.Store{DB: db, Now: clock}
	w.root = user(t, db, "root")
	db.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, w.root)
	w.ann, w.ben, w.cat, w.dan, w.pia = user(t, db, "ann"), user(t, db, "ben"), user(t, db, "cat"), user(t, db, "dan"), user(t, db, "pia")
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
	}{{w.class, w.ann, groups.RoleGroupAdmin}, {w.class, w.ben, groups.RoleMember}, {w.club, w.cat, groups.RoleMember}} {
		if _, _, err := w.g.SetMember(ctx, w.root, m.g, m.u, m.role); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := w.g.Request(ctx, w.ann, w.class, "pia"); err != nil {
		t.Fatal(err)
	}
	return w
}

func ptr[T any](v T) *T { return &v }

func (w *world) server(t *testing.T, in announcements.Input) announcements.Announcement {
	t.Helper()
	if in.Severity == "" {
		in.Severity = announcements.SeverityInfo
	}
	if in.Lang == "" {
		in.Lang = "en"
	}
	if in.Body == "" {
		in.Body = "Body of " + in.Title
	}
	a, err := w.s.Create(ctx, w.root, announcements.ServerScope, in)
	if err != nil {
		t.Fatalf("create %q: %v", in.Title, err)
	}
	return a
}

func (w *world) titles(t *testing.T, userID int64) []string {
	t.Helper()
	list, err := announcements.Visible(ctx, w.db, userID, w.now)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, it := range list {
		s := it.Title
		if !it.Active {
			s += " (past)"
		}
		if it.Dismissed {
			s += " (dismissed)"
		}
		out = append(out, s)
	}
	return out
}

func eq(t *testing.T, what string, got, want []string) {
	t.Helper()
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("%s = %q, want %q", what, got, want)
	}
}

func TestAudienceIsResolvedAtReadTime(t *testing.T) {
	w := newWorld(t)
	w.server(t, announcements.Input{Audience: announcements.AudienceAll, Title: "Everyone"})
	w.now = w.now.Add(time.Minute)
	w.server(t, announcements.Input{Audience: announcements.AudienceGroups, GroupIDs: []int64{w.class}, Title: "Class"})
	w.now = w.now.Add(time.Minute)
	if _, err := w.s.Create(ctx, w.ann, announcements.GroupScope(w.class), announcements.Input{Severity: "info", Lang: "en", Title: "From ann", Body: "Homework"}); err != nil {
		t.Fatal(err)
	}
	w.now = w.now.Add(time.Minute)

	eq(t, "ann", w.titles(t, w.ann), []string{"From ann", "Class", "Everyone"})
	eq(t, "ben", w.titles(t, w.ben), []string{"From ann", "Class", "Everyone"})
	eq(t, "cat (book club)", w.titles(t, w.cat), []string{"Everyone"})
	eq(t, "dan (no group)", w.titles(t, w.dan), []string{"Everyone"})
	eq(t, "pia (pending)", w.titles(t, w.pia), []string{"Everyone"})
	// The server admin sees group announcements only through memberships.
	eq(t, "root", w.titles(t, w.root), []string{"Everyone"})

	// Joining later shows the group's announcements; leaving hides them.
	if err := w.g.Accept(ctx, w.pia, w.class); err != nil {
		t.Fatal(err)
	}
	eq(t, "pia after accepting", w.titles(t, w.pia), []string{"From ann", "Class", "Everyone"})
	if err := w.g.Leave(ctx, w.ben, w.class); err != nil {
		t.Fatal(err)
	}
	eq(t, "ben after leaving", w.titles(t, w.ben), []string{"Everyone"})
}

func TestStartAndEndTimes(t *testing.T) {
	w := newWorld(t)
	w.server(t, announcements.Input{Audience: "all", Title: "Later", StartsAt: ptr("2026-12-03T09:00:00+01:00")})
	w.server(t, announcements.Input{Audience: "all", Title: "Ends", EndsAt: ptr("2026-12-02T12:00:00Z")})
	eq(t, "before", w.titles(t, w.dan), []string{"Ends"})
	w.now = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	eq(t, "at the end time", w.titles(t, w.dan), []string{"Ends (past)"})
	w.now = time.Date(2026, 12, 3, 8, 0, 0, 0, time.UTC)
	eq(t, "at the start (UTC)", w.titles(t, w.dan), []string{"Later", "Ends (past)"})
}

func TestDismissalIsPerUser(t *testing.T) {
	w := newWorld(t)
	a := w.server(t, announcements.Input{Audience: "all", Title: "Everyone"})
	c := w.server(t, announcements.Input{Audience: "groups", GroupIDs: []int64{w.class}, Title: "Class"})
	if err := w.s.Dismiss(ctx, w.ben, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := w.s.Dismiss(ctx, w.ben, a.ID); err != nil {
		t.Fatalf("dismissing twice: %v", err)
	}
	eq(t, "ben", w.titles(t, w.ben), []string{"Class", "Everyone (dismissed)"})
	eq(t, "ann", w.titles(t, w.ann), []string{"Class", "Everyone"})
	// An announcement the caller does not see cannot be dismissed (or confirmed).
	if err := w.s.Dismiss(ctx, w.cat, c.ID); !errors.Is(err, announcements.ErrNotFound) {
		t.Errorf("cat dismissing the class's: %v", err)
	}
	if err := w.s.Dismiss(ctx, w.cat, 9999); !errors.Is(err, announcements.ErrNotFound) {
		t.Errorf("unknown id: %v", err)
	}
	later := w.server(t, announcements.Input{Audience: "all", Title: "Later", StartsAt: ptr("2026-12-05T00:00:00Z")})
	if err := w.s.Dismiss(ctx, w.dan, later.ID); !errors.Is(err, announcements.ErrNotFound) {
		t.Errorf("not started: %v", err)
	}
}

func TestPublicShowsOnlyActiveImportantToEveryone(t *testing.T) {
	w := newWorld(t)
	w.server(t, announcements.Input{Audience: "all", Title: "Info"})
	w.server(t, announcements.Input{Audience: "all", Title: "Maintenance", Severity: "important"})
	w.server(t, announcements.Input{Audience: "groups", GroupIDs: []int64{w.class}, Title: "Class exam", Severity: "important"})
	w.server(t, announcements.Input{Audience: "all", Title: "Ended", Severity: "important", StartsAt: ptr("2026-12-01T00:00:00Z"), EndsAt: ptr("2026-12-02T00:00:00Z")})
	w.server(t, announcements.Input{Audience: "all", Title: "Later", Severity: "important", StartsAt: ptr("2026-12-09T00:00:00Z")})
	list, err := announcements.Public(ctx, w.db, w.now)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Title != "Maintenance" {
		t.Errorf("public = %+v", list)
	}
}

func TestScopes(t *testing.T) {
	w := newWorld(t)
	srv := w.server(t, announcements.Input{Audience: "all", Title: "Server"})
	own, err := w.s.Create(ctx, w.ann, announcements.GroupScope(w.class), announcements.Input{Severity: "info", Lang: "en", Title: "Class note", Body: "x"})
	if err != nil {
		t.Fatal(err)
	}
	if own.Group == nil || own.Group.ID != w.class || own.Audience != "groups" || len(own.Groups) != 1 || own.Groups[0].ID != w.class {
		t.Errorf("a group's own: %+v", own)
	}
	club := announcements.GroupScope(w.club)
	for name, err := range map[string]error{
		"edit the server's": func() error {
			_, err := w.s.Update(ctx, w.ann, announcements.GroupScope(w.class), srv.ID, announcements.Patch{Title: ptr("x")})
			return err
		}(),
		"delete the server's": w.s.Delete(ctx, w.ann, announcements.GroupScope(w.class), srv.ID),
		"another group's edit": func() error {
			_, err := w.s.Update(ctx, w.cat, club, own.ID, announcements.Patch{Title: ptr("x")})
			return err
		}(),
		"another group's delete": w.s.Delete(ctx, w.cat, club, own.ID),
		"another group's get":    func() error { _, err := w.s.Get(ctx, club, own.ID); return err }(),
	} {
		if !errors.Is(err, announcements.ErrNotFound) {
			t.Errorf("%s: %v, want ErrNotFound", name, err)
		}
	}
	// A group's own announcement keeps its audience; it cannot mail.
	for name, p := range map[string]announcements.Patch{
		"widen":  {Audience: ptr("all")},
		"groups": {GroupIDs: &[]int64{w.club}},
		"email":  {Email: ptr(true)},
	} {
		if _, err := w.s.Update(ctx, w.ann, announcements.GroupScope(w.class), own.ID, p); !errors.Is(err, announcements.ErrInput) {
			t.Errorf("group admin %s: %v", name, err)
		}
		if _, err := w.s.Update(ctx, w.root, announcements.ServerScope, own.ID, p); !errors.Is(err, announcements.ErrInput) {
			t.Errorf("server admin %s on a group's own: %v", name, err)
		}
	}
	// The server admin edits and deletes anything.
	if _, err := w.s.Update(ctx, w.root, announcements.ServerScope, own.ID, announcements.Patch{Title: ptr("Checked")}); err != nil {
		t.Fatal(err)
	}
	list, _ := w.s.List(ctx, announcements.GroupScope(w.class))
	if len(list) != 1 || list[0].Title != "Checked" {
		t.Errorf("the class's list = %+v", list)
	}
	all, _ := w.s.List(ctx, announcements.ServerScope)
	if len(all) != 2 {
		t.Errorf("the server's list = %d", len(all))
	}
}

func TestValidation(t *testing.T) {
	w := newWorld(t)
	ok := announcements.Input{Audience: "all", Severity: "info", Lang: "en", Title: "T", Body: "B"}
	bad := map[string]func(in *announcements.Input){
		"empty title":      func(in *announcements.Input) { in.Title = "  " },
		"long title":       func(in *announcements.Input) { in.Title = strings.Repeat("あ", 121) },
		"control in title": func(in *announcements.Input) { in.Title = "a\nb" },
		"empty body":       func(in *announcements.Input) { in.Body = "" },
		"long body":        func(in *announcements.Input) { in.Body = strings.Repeat("x", 2001) },
		"control in body":  func(in *announcements.Input) { in.Body = "a\x00b" },
		"severity":         func(in *announcements.Input) { in.Severity = "urgent" },
		"audience":         func(in *announcements.Input) { in.Audience = "friends" },
		"lang":             func(in *announcements.Input) { in.Lang = "EN" },
		"groups for all":   func(in *announcements.Input) { in.GroupIDs = []int64{w.class} },
		"no groups":        func(in *announcements.Input) { in.Audience = "groups" },
		"unknown group":    func(in *announcements.Input) { in.Audience, in.GroupIDs = "groups", []int64{999} },
		"start format":     func(in *announcements.Input) { in.StartsAt = ptr("tomorrow") },
		"end before start": func(in *announcements.Input) { in.EndsAt = ptr("2026-12-01T00:00:00Z") },
		"end at start": func(in *announcements.Input) {
			in.StartsAt, in.EndsAt = ptr("2026-12-05T00:00:00Z"), ptr("2026-12-05T00:00:00Z")
		},
		"translation = main": func(in *announcements.Input) {
			in.Translations = []announcements.Text{{Lang: "en", Title: "x", Body: "y"}}
		},
		"duplicate translation": func(in *announcements.Input) {
			in.Translations = []announcements.Text{{Lang: "de", Title: "x", Body: "y"}, {Lang: "de", Title: "x", Body: "y"}}
		},
		"empty translation": func(in *announcements.Input) {
			in.Translations = []announcements.Text{{Lang: "de", Title: "", Body: "y"}}
		},
		"nine translations": func(in *announcements.Input) {
			for _, l := range []string{"de", "ja", "fr", "es", "it", "nl", "pt", "ko", "zh"} {
				in.Translations = append(in.Translations, announcements.Text{Lang: l, Title: "t", Body: "b"})
			}
		},
	}
	for name, f := range bad {
		in := ok
		f(&in)
		if _, err := w.s.Create(ctx, w.root, announcements.ServerScope, in); !errors.Is(err, announcements.ErrInput) {
			t.Errorf("%s: %v, want ErrInput", name, err)
		}
	}
	// Trimmed, normalised to UTC seconds, groups deduplicated.
	in := ok
	in.Title, in.Body = "  Hello ", " line 1\nline 2 "
	in.Audience, in.GroupIDs = "groups", []int64{w.club, w.class, w.club}
	in.StartsAt, in.EndsAt = ptr("2026-12-02T12:30:15.9+01:00"), ptr("2026-12-03T00:00:00Z")
	a, err := w.s.Create(ctx, w.root, announcements.ServerScope, in)
	if err != nil {
		t.Fatal(err)
	}
	if a.Title != "Hello" || a.Body != "line 1\nline 2" || a.StartsAt != "2026-12-02T11:30:15Z" || a.EndsAt == nil || *a.EndsAt != "2026-12-03T00:00:00Z" || len(a.Groups) != 2 {
		t.Errorf("stored = %+v", a)
	}
}

func TestLimitPerGroup(t *testing.T) {
	w := newWorld(t)
	sc := announcements.GroupScope(w.class)
	for i := 0; i < announcements.MaxPerGroup; i++ {
		if _, err := w.s.Create(ctx, w.ann, sc, announcements.Input{Severity: "info", Lang: "en", Title: "n", Body: "b"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.s.Create(ctx, w.ann, sc, announcements.Input{Severity: "info", Lang: "en", Title: "n", Body: "b"}); !errors.Is(err, announcements.ErrLimit) {
		t.Errorf("over the limit: %v", err)
	}
}

func count(t *testing.T, db *sql.DB, q string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestGroupDeletionNeverWidens(t *testing.T) {
	w := newWorld(t)
	own, _ := w.s.Create(ctx, w.ann, announcements.GroupScope(w.class), announcements.Input{Severity: "info", Lang: "en", Title: "Own", Body: "b",
		Translations: []announcements.Text{{Lang: "de", Title: "Eigene", Body: "b"}}})
	only := w.server(t, announcements.Input{Audience: "groups", GroupIDs: []int64{w.class}, Title: "Only class"})
	both := w.server(t, announcements.Input{Audience: "groups", GroupIDs: []int64{w.class, w.club}, Title: "Both"})
	w.s.Dismiss(ctx, w.ben, own.ID)
	w.s.Dismiss(ctx, w.ben, only.ID)
	if err := w.g.Delete(ctx, w.root, w.class); err != nil {
		t.Fatal(err)
	}
	if n := count(t, w.db, `SELECT COUNT(*) FROM announcements WHERE id IN (?, ?)`, own.ID, only.ID); n != 0 {
		t.Errorf("the class's announcements left: %d", n)
	}
	for _, tbl := range []string{"announcement_texts", "announcement_groups", "announcement_dismissals"} {
		if n := count(t, w.db, `SELECT COUNT(*) FROM `+tbl+` WHERE announcement_id IN (?, ?)`, own.ID, only.ID); n != 0 {
			t.Errorf("%s rows left: %d", tbl, n)
		}
	}
	a, err := w.s.Get(ctx, announcements.ServerScope, both.ID)
	if err != nil || len(a.Groups) != 1 || a.Groups[0].ID != w.club {
		t.Errorf("the two-group announcement: %+v %v", a, err)
	}
	eq(t, "dan", w.titles(t, w.dan), nil)
	eq(t, "cat", w.titles(t, w.cat), []string{"Both"})
}

func TestDeleteRemovesEverything(t *testing.T) {
	w := newWorld(t)
	a := w.server(t, announcements.Input{Audience: "groups", GroupIDs: []int64{w.class}, Title: "x", Translations: []announcements.Text{{Lang: "ja", Title: "x", Body: "y"}}})
	w.s.Dismiss(ctx, w.ben, a.ID)
	if err := w.s.Delete(ctx, w.root, announcements.ServerScope, a.ID); err != nil {
		t.Fatal(err)
	}
	for _, tbl := range []string{"announcement_texts", "announcement_groups", "announcement_dismissals"} {
		if n := count(t, w.db, `SELECT COUNT(*) FROM `+tbl); n != 0 {
			t.Errorf("%s rows left: %d", tbl, n)
		}
	}
	if err := w.s.Delete(ctx, w.root, announcements.ServerScope, a.ID); !errors.Is(err, announcements.ErrNotFound) {
		t.Errorf("deleting twice: %v", err)
	}
	if n := count(t, w.db, `SELECT COUNT(*) FROM auth_audit WHERE action LIKE 'announcement_%'`); n != 2 {
		t.Errorf("audit rows: %d", n)
	}
}

func TestAccountDeletion(t *testing.T) {
	w := newWorld(t)
	own, _ := w.s.Create(ctx, w.ann, announcements.GroupScope(w.class), announcements.Input{Severity: "info", Lang: "en", Title: "Own", Body: "b"})
	w.s.Dismiss(ctx, w.ann, own.ID)
	w.s.Dismiss(ctx, w.ben, own.ID)
	if err := auth.NewUsers(w.db).DeleteUser(ctx, w.root, w.ann, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	a, err := w.s.Get(ctx, announcements.ServerScope, own.ID)
	if err != nil || a.Author != nil {
		t.Errorf("after the author's deletion: %+v %v", a, err)
	}
	if n := count(t, w.db, `SELECT COUNT(*) FROM announcement_dismissals WHERE user_id = ?`, w.ann); n != 0 {
		t.Errorf("ann's dismissals left: %d", n)
	}
	if n := count(t, w.db, `SELECT COUNT(*) FROM announcement_dismissals`); n != 1 {
		t.Errorf("ben's dismissal: %d", n)
	}
}

func TestPickText(t *testing.T) {
	it := announcements.Item{Lang: "en", Title: "Hello", Body: "b", Translations: []announcements.Text{{Lang: "de", Title: "Hallo", Body: "b"}, {Lang: "zh-Hant", Title: "你好", Body: "b"}}}
	for lang, want := range map[string]string{"": "Hello", "en": "Hello", "de": "Hallo", "de-AT": "Hallo", "fr": "Hello", "zh-Hant-TW": "你好", "zh": "Hello"} {
		if got := announcements.Pick(it.Lang, it.Title, it.Body, it.Translations, lang).Title; got != want {
			t.Errorf("Pick(%q) = %q, want %q", lang, got, want)
		}
	}
}

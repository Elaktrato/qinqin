package classes_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"qinqin/internal/classes"
	"qinqin/internal/courses"
	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
	"qinqin/internal/pack"
)

var ctx = context.Background()

type world struct {
	db                       *sql.DB
	s                        *classes.Store
	g                        *groups.Store
	root, tea, ann, ben, cat int64
	annWS                    int64
	class, other             int64
	deck, book               int64
}

func ptr[T any](v T) *T { return &v }

// newWorld: root (server admin); class 3B with tea (group admin), ann and ben
// (members); cat in no group. A published deck for everyone, a book of tea's
// shared with the class, a grammar lesson and the zh sample course.
func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	clock := func() time.Time { return now }
	w := &world{db: db, s: &classes.Store{DB: db, Now: clock}, g: &groups.Store{DB: db, Now: clock}}
	w.root, w.tea, w.ann, w.ben, w.cat = dbtest.User(t, db, "root"), dbtest.User(t, db, "tea"), dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben"), dbtest.User(t, db, "cat")
	w.annWS = dbtest.Workspace(t, db, w.ann, "zh")
	teaWS := dbtest.Workspace(t, db, w.tea, "zh")
	for name, id := range map[string]*int64{"Class 3B": &w.class, "Other": &w.other} {
		g, err := w.g.Create(ctx, w.root, name, "")
		if err != nil {
			t.Fatal(err)
		}
		*id = g.ID
	}
	set := func(g, u int64, role string) {
		if _, _, err := w.g.SetMember(ctx, w.root, g, u, role); err != nil {
			t.Fatal(err)
		}
	}
	set(w.class, w.tea, groups.RoleGroupAdmin)
	set(w.class, w.ann, groups.RoleMember)
	set(w.class, w.ben, groups.RoleMember)
	set(w.other, w.cat, groups.RoleMember)
	mustExec(t, db, `INSERT INTO shared_decks (source_id, user_id, workspace_id, deck_id, name, language, licence, author, created_at, updated_at)
		VALUES ('s1', ?, ?, 'd1', 'Animals', 'zh', 'CC0-1.0', 'tea', 't', 't')`, w.tea, teaWS)
	w.deck = lastID(t, db, "shared_decks")
	mustExec(t, db, `INSERT INTO library_books (user_id, workspace_id, language, title, created_at) VALUES (?, ?, 'zh', 'The Fox', 't')`, w.tea, teaWS)
	w.book = lastID(t, db, "library_books")
	mustExec(t, db, `INSERT INTO library_shares (user_id, book_id, group_id, created_at) VALUES (?, ?, ?, 't')`, w.tea, w.book, w.class)
	mustExec(t, db, `INSERT INTO grammar_packs (pack_id, name, version, language, license, attribution, levels_json, updated_at)
		VALUES ('zh-grammar', 'G', '1', 'zh', 'CC0', 'a', '[]', 't')`)
	mustExec(t, db, `INSERT INTO grammar_lessons (pack_id, lesson_id, level_id, ord, title, summary, content_json, updated_at)
		VALUES (?, 'le-change', 'l1', 1, '了 for change', 's', '{}', 't')`, lastID(t, db, "grammar_packs"))
	p, err := pack.LoadPack(filepath.Join("../../../plugins/samples", "zh-course-mini"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := courses.Import(ctx, db, p); err != nil {
		t.Fatal(err)
	}
	return w
}

func mustExec(t *testing.T, db *sql.DB, q string, args ...any) {
	t.Helper()
	if _, err := db.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

func lastID(t *testing.T, db *sql.DB, table string) int64 {
	t.Helper()
	var id int64
	if err := db.QueryRow(`SELECT MAX(id) FROM ` + table).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func (w *world) event(t *testing.T, user, ws int64, id, typ, payload string) {
	t.Helper()
	mustExec(t, w.db, `INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES (?, ?, ?, 'web', '2026-12-01T00:00:00Z', ?, ?, 't')`,
		id, user, ws, typ, payload)
}

func (w *world) create(t *testing.T, kind, target string) classes.Assignment {
	t.Helper()
	a, err := w.s.Create(ctx, w.class, w.tea, classes.Input{Kind: kind, Target: target, Note: "Read it", DueDate: ptr("2026-12-20")})
	if err != nil {
		t.Fatalf("create %s %s: %v", kind, target, err)
	}
	return a
}

func TestCreateResolvesEachKindAndRefusesUnknownTargets(t *testing.T) {
	w := newWorld(t)
	deck := w.create(t, classes.KindDeck, itoa(w.deck))
	text := w.create(t, classes.KindText, itoa(w.book))
	gram := w.create(t, classes.KindGrammarLesson, "zh-grammar:le-change")
	unit := w.create(t, classes.KindCourseUnit, "zh-course-mini/hello")
	for _, c := range []struct {
		a     classes.Assignment
		title string
	}{{deck, "Animals"}, {text, "The Fox"}, {gram, "了 for change"}, {unit, "Hello"}} {
		if c.a.Title != c.title || !c.a.Available || c.a.Note != "Read it" || c.a.DueDate == nil || *c.a.DueDate != "2026-12-20" {
			t.Errorf("%s: %+v", c.a.Kind, c.a)
		}
	}
	if unit.Titles["en"] != "Hello" || deck.Titles != nil {
		t.Errorf("titles: unit %v deck %v", unit.Titles, deck.Titles)
	}
	for _, in := range []classes.Input{
		{Kind: classes.KindDeck, Target: "999"},
		{Kind: classes.KindText, Target: "999"},
		{Kind: classes.KindGrammarLesson, Target: "zh-grammar:nope"},
		{Kind: classes.KindCourseUnit, Target: "zh-course-mini/nope"},
		{Kind: classes.KindCourseUnit, Target: "nope/hello"},
	} {
		if _, err := w.s.Create(ctx, w.class, w.tea, in); !errors.Is(err, classes.ErrTarget) {
			t.Errorf("%+v: %v, want ErrTarget", in, err)
		}
	}
	// A deck for another group, or a book shared with another group, is no target of this class.
	mustExec(t, w.db, `UPDATE shared_decks SET group_id = ? WHERE id = ?`, w.other, w.deck)
	mustExec(t, w.db, `DELETE FROM class_assignments`)
	if _, err := w.s.Create(ctx, w.class, w.tea, classes.Input{Kind: classes.KindDeck, Target: itoa(w.deck)}); !errors.Is(err, classes.ErrTarget) {
		t.Errorf("another group's deck: %v", err)
	}
	if _, err := w.s.Create(ctx, w.other, w.root, classes.Input{Kind: classes.KindText, Target: itoa(w.book)}); !errors.Is(err, classes.ErrTarget) {
		t.Errorf("a book not shared with the group: %v", err)
	}
}

func TestDuplicatesLimitsAndInput(t *testing.T) {
	w := newWorld(t)
	w.create(t, classes.KindDeck, itoa(w.deck))
	if _, err := w.s.Create(ctx, w.class, w.tea, classes.Input{Kind: classes.KindDeck, Target: itoa(w.deck)}); !errors.Is(err, classes.ErrExists) {
		t.Errorf("duplicate: %v", err)
	}
	for _, in := range []classes.Input{
		{Kind: "video", Target: "1"},
		{Kind: classes.KindDeck, Target: "01"},
		{Kind: classes.KindDeck, Target: itoa(w.deck), DueDate: ptr("2026-02-30")},
		{Kind: classes.KindGrammarLesson, Target: "zh-grammar"},
	} {
		if _, err := w.s.Create(ctx, w.class, w.tea, in); !errors.Is(err, classes.ErrInput) {
			t.Errorf("%+v: %v, want ErrInput", in, err)
		}
	}
	// The group's cap.
	for i := 1; i < classes.MaxPerGroup; i++ {
		mustExec(t, w.db, `INSERT INTO class_assignments (group_id, user_id, kind, target, created_at, updated_at) VALUES (?, ?, 'deck', ?, 't', 't')`, w.class, w.tea, itoa(int64(1000+i)))
	}
	if _, err := w.s.Create(ctx, w.class, w.tea, classes.Input{Kind: classes.KindText, Target: itoa(w.book)}); !errors.Is(err, classes.ErrTooMany) {
		t.Errorf("over the cap: %v", err)
	}
}

func TestDoneByMarkAndByEvents(t *testing.T) {
	w := newWorld(t)
	deck := w.create(t, classes.KindDeck, itoa(w.deck))
	gram := w.create(t, classes.KindGrammarLesson, "zh-grammar:le-change")
	unit := w.create(t, classes.KindCourseUnit, "zh-course-mini/hello")
	// ann: a lesson run (auto), a failed unit test (not done), a review run of the lesson does not count for ben.
	w.event(t, w.ann, w.annWS, "e1", "grammar", `{"point":"zh-grammar:le-change","mode":"lesson","score":3,"total":4}`)
	w.event(t, w.ann, w.annWS, "e2", "course", `{"kind":"unit-test","course":"zh-course-mini","unit":"hello","score":1,"total":10,"passed":false,"early":false}`)
	w.event(t, w.ann, w.annWS, "e3", "review", `not json`)
	benWS := dbtest.Workspace(t, w.db, w.ben, "zh")
	w.event(t, w.ben, benWS, "e4", "grammar", `{"point":"zh-grammar:le-change","mode":"review","score":3,"total":4}`)
	w.event(t, w.ben, benWS, "e5", "course", `{"kind":"unit-test","course":"zh-course-mini","unit":"hello","score":9,"total":10,"passed":true,"early":false}`)
	if _, err := w.s.Mark(ctx, w.class, deck.ID, w.ann, true); err != nil {
		t.Fatal(err)
	}
	mine, err := w.s.List(ctx, w.class, w.ann, false)
	if err != nil {
		t.Fatal(err)
	}
	got := map[int64]string{}
	for _, a := range mine {
		got[a.ID] = deref(a.Done)
		if a.DoneCount != nil || a.StudentCount != nil {
			t.Errorf("a student sees counts: %+v", a)
		}
	}
	if got[deck.ID] != classes.DoneMarked || got[gram.ID] != classes.DoneAuto || got[unit.ID] != "" {
		t.Errorf("ann's done = %v", got)
	}
	// The teacher's counts: 2 students (tea is a group admin).
	all, err := w.s.List(ctx, w.class, w.tea, true)
	if err != nil {
		t.Fatal(err)
	}
	counts := map[int64]int{}
	for _, a := range all {
		if a.StudentCount == nil || *a.StudentCount != 2 {
			t.Errorf("studentCount %+v", a)
		}
		counts[a.ID] = *a.DoneCount
	}
	if counts[deck.ID] != 1 || counts[gram.ID] != 1 || counts[unit.ID] != 1 {
		t.Errorf("counts = %v", counts)
	}
	prog, err := w.s.Progress(ctx, w.class)
	if err != nil {
		t.Fatal(err)
	}
	if len(prog) != 2 || prog[0].Username != "ann" || !slices.Equal(prog[0].Done, []int64{deck.ID, gram.ID}) || prog[0].DoneCount != 2 ||
		prog[1].Username != "ben" || !slices.Equal(prog[1].Done, []int64{unit.ID}) {
		t.Errorf("progress = %+v", prog)
	}
	// Unmarking takes the mark away; an automatic done stays.
	if a, err := w.s.Mark(ctx, w.class, deck.ID, w.ann, false); err != nil || a.Done != nil {
		t.Errorf("unmark: %+v %v", a, err)
	}
	if a, err := w.s.Mark(ctx, w.class, gram.ID, w.ann, false); err != nil || deref(a.Done) != classes.DoneAuto {
		t.Errorf("unmark auto: %+v %v", a, err)
	}
}

func TestMineOrdersAndScopesToActiveGroups(t *testing.T) {
	w := newWorld(t)
	late := w.create(t, classes.KindDeck, itoa(w.deck))
	none, err := w.s.Create(ctx, w.class, w.tea, classes.Input{Kind: classes.KindText, Target: itoa(w.book)})
	if err != nil {
		t.Fatal(err)
	}
	soon, err := w.s.Create(ctx, w.class, w.tea, classes.Input{Kind: classes.KindGrammarLesson, Target: "zh-grammar:le-change", DueDate: ptr("2026-12-05")})
	if err != nil {
		t.Fatal(err)
	}
	done, err := w.s.Create(ctx, w.class, w.tea, classes.Input{Kind: classes.KindCourseUnit, Target: "zh-course-mini/hello", DueDate: ptr("2026-12-04")})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Mark(ctx, w.class, done.ID, w.ann, true); err != nil {
		t.Fatal(err)
	}
	mine, err := w.s.Mine(ctx, w.ann)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, a := range mine {
		ids = append(ids, a.ID)
		if a.GroupName != "Class 3B" {
			t.Errorf("group name %+v", a)
		}
	}
	if !slices.Equal(ids, []int64{soon.ID, late.ID, none.ID, done.ID}) {
		t.Errorf("order = %v", ids)
	}
	// cat is in no class with assignments; leaving removes ann's marks and her list.
	if m, _ := w.s.Mine(ctx, w.cat); len(m) != 0 {
		t.Errorf("cat sees %+v", m)
	}
	if err := w.g.Leave(ctx, w.ann, w.class); err != nil {
		t.Fatal(err)
	}
	var marks int
	w.db.QueryRow(`SELECT COUNT(*) FROM class_assignment_marks WHERE user_id = ?`, w.ann).Scan(&marks)
	if m, _ := w.s.Mine(ctx, w.ann); len(m) != 0 || marks != 0 {
		t.Errorf("after leaving: %d listed, %d marks", len(m), marks)
	}
}

func TestUpdateDeleteAndGone(t *testing.T) {
	w := newWorld(t)
	a := w.create(t, classes.KindDeck, itoa(w.deck))
	if _, err := w.s.Mark(ctx, w.class, a.ID, w.ann, true); err != nil {
		t.Fatal(err)
	}
	u, err := w.s.Update(ctx, w.class, a.ID, classes.Patch{Note: ptr("Chapter 2"), DueDate: ptr[*string](nil)})
	if err != nil || u.Note != "Chapter 2" || u.DueDate != nil {
		t.Fatalf("update: %+v %v", u, err)
	}
	// Not this group's assignment.
	if _, err := w.s.Update(ctx, w.other, a.ID, classes.Patch{Note: ptr("x")}); !errors.Is(err, classes.ErrNotFound) {
		t.Errorf("update in another group: %v", err)
	}
	if _, err := w.s.Mark(ctx, w.other, a.ID, w.cat, true); !errors.Is(err, classes.ErrNotFound) {
		t.Errorf("mark in another group: %v", err)
	}
	// A target that went away stays listed, unavailable.
	mustExec(t, w.db, `DELETE FROM shared_decks`)
	l, _ := w.s.List(ctx, w.class, w.ann, false)
	if len(l) != 1 || l[0].Available || l[0].Title != "" {
		t.Errorf("gone target: %+v", l)
	}
	if err := w.s.Delete(ctx, w.other, a.ID); !errors.Is(err, classes.ErrNotFound) {
		t.Errorf("delete in another group: %v", err)
	}
	if err := w.s.Delete(ctx, w.class, a.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	w.db.QueryRow(`SELECT (SELECT COUNT(*) FROM class_assignments) + (SELECT COUNT(*) FROM class_assignment_marks)`).Scan(&n)
	if n != 0 {
		t.Errorf("%d rows left", n)
	}
}

func TestGroupDeleteAndRemoveTakeTheirRows(t *testing.T) {
	w := newWorld(t)
	a := w.create(t, classes.KindDeck, itoa(w.deck))
	w.s.Mark(ctx, w.class, a.ID, w.ann, true)
	w.s.Mark(ctx, w.class, a.ID, w.ben, true)
	if err := w.g.Remove(ctx, w.tea, w.class, w.ben, true); err != nil {
		t.Fatal(err)
	}
	var marks int
	w.db.QueryRow(`SELECT COUNT(*) FROM class_assignment_marks`).Scan(&marks)
	if marks != 1 {
		t.Errorf("after removing ben: %d marks", marks)
	}
	if err := w.g.Delete(ctx, w.root, w.class); err != nil {
		t.Fatal(err)
	}
	var n int
	w.db.QueryRow(`SELECT (SELECT COUNT(*) FROM class_assignments) + (SELECT COUNT(*) FROM class_assignment_marks)`).Scan(&n)
	if n != 0 {
		t.Errorf("after the group's delete: %d rows", n)
	}
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

package challenges_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"qinqin/internal/challenges"
	"qinqin/internal/courses"
	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
	"qinqin/internal/studyday"
)

var ctx = context.Background()

type world struct {
	db                  *sql.DB
	s                   *challenges.Store
	now                 time.Time
	root, ann, ben, cat int64
	class               int64
}

// newWorld: class (ann its group admin, ben and cat members), on Wed 2 Dec 2026.
func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{db: db, now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	w.s = &challenges.Store{DB: db, Now: func() time.Time { return w.now }}
	w.root = dbtest.User(t, db, "root")
	db.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, w.root)
	w.ann, w.ben, w.cat = dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben"), dbtest.User(t, db, "cat")
	g := &groups.Store{DB: db, Now: func() time.Time { return w.now }}
	class, err := g.Create(ctx, w.root, "Class", "")
	must(t, err)
	w.class = class.ID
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

func date(t *testing.T, s string) studyday.Date {
	t.Helper()
	d, err := studyday.ParseDate(s)
	must(t, err)
	return d
}

func event(t *testing.T, db *sql.DB, user, ws int64, id, ts, typ, payload string) {
	t.Helper()
	if _, err := db.Exec(`INSERT INTO study_events (id, user_id, workspace_id, device, ts, type, payload, updated_at) VALUES (?, ?, ?, 'd', ?, ?, ?, 't')`,
		id, user, ws, ts, typ, payload); err != nil {
		t.Fatal(err)
	}
}

func TestLongestRun(t *testing.T) {
	days := map[string]bool{"2026-11-28": true, "2026-11-30": true, "2026-12-01": true, "2026-12-02": true, "2026-12-04": true}
	if n := challenges.LongestRun(days, date(t, "2026-11-29"), date(t, "2026-12-05")); n != 3 {
		t.Errorf("longest run = %d, want 3", n)
	}
	if n := challenges.LongestRun(days, date(t, "2026-12-01"), date(t, "2026-12-01")); n != 1 {
		t.Errorf("one day = %d", n)
	}
	if n := challenges.LongestRun(days, date(t, "2026-12-05"), date(t, "2026-12-01")); n != 0 {
		t.Errorf("empty range = %d", n)
	}
}

func TestRankOnlyComparableTargets(t *testing.T) {
	rows := []challenges.RankRow{
		{Kind: "reviews", Language: "zh", Target: 500, Amount: 120},
		{Kind: "reviews", Language: "zh", Target: 500, Amount: 300},
		{Kind: "reviews", Language: "zh", Target: 500, Amount: 120},
		{Kind: "reviews", Language: "ja", Target: 500, Amount: 900}, // another language: alone
		{Kind: "reviews", Language: "zh", Target: 200, Amount: 900}, // another target: alone
	}
	got := challenges.Rank(rows)
	want := []int{2, 1, 2, 0, 0}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("ranks %v, want %v", got, want)
	}
}

func level(n int) *int { return &n }

func TestUnitReach(t *testing.T) {
	c := &courses.Course{Sections: []courses.Section{
		{ID: "s1", Level: level(1), Units: []courses.Unit{{ID: "u1"}, {ID: "u2"}}},
		{ID: "s2", Level: level(2), Units: []courses.Unit{{ID: "u3"}, {ID: "u4"}}},
		{ID: "s3", Level: level(3), Units: []courses.Unit{{ID: "u5"}}},
	}}
	cases := []struct {
		name       string
		steps      []courses.Progress
		pos, level int
	}{
		{"nothing", nil, 0, 0},
		{"a lesson started only", []courses.Progress{{Kind: courses.EventLessonStarted, Unit: "u3"}}, 0, 0},
		{"a finished lesson", []courses.Progress{{Kind: courses.EventLessonFinished, Unit: "u2"}}, 2, 1},
		{"a unit test", []courses.Progress{{Kind: courses.EventUnitTest, Unit: "u3", Passed: false}, {Kind: courses.EventLessonFinished, Unit: "u1"}}, 3, 2},
		{"a passed exam: the section's last unit", []courses.Progress{{Kind: courses.EventSectionExam, Section: "s2", Passed: true}}, 4, 2},
		{"a failed exam", []courses.Progress{{Kind: courses.EventSectionExam, Section: "s2", Passed: false}}, 0, 0},
		{"a placement: the section's first unit", []courses.Progress{{Kind: courses.EventPlacement, Section: "s3"}}, 5, 3},
		{"an unknown unit", []courses.Progress{{Kind: courses.EventLessonFinished, Unit: "zz"}}, 0, 0},
	}
	for _, tc := range cases {
		pos, lvl := challenges.UnitReach(c, tc.steps)
		if pos != tc.pos || lvl != tc.level {
			t.Errorf("%s: position %d level %d, want %d %d", tc.name, pos, lvl, tc.pos, tc.level)
		}
	}
	if n := challenges.UnitPosition(c, "u4"); n != 4 {
		t.Errorf("position of u4 = %d", n)
	}
}

func TestCreateChecksAndLimits(t *testing.T) {
	w := newWorld(t)
	today := date(t, "2026-12-02")
	ok := challenges.New{Name: "  December sprint ", Start: "2026-12-01", End: "2026-12-31", Total: &challenges.Total{Kind: "reviews", Amount: 500}}
	id, err := w.s.Create(ctx, w.ann, w.class, ok, today)
	must(t, err)
	c, err := w.s.Get(ctx, id)
	must(t, err)
	if c.Name != "December sprint" || c.GroupID != w.class || c.CreatedBy != w.ann || c.Total == nil || c.Total.Amount != 500 || c.Ranking {
		t.Errorf("challenge %+v", c)
	}
	bad := []challenges.New{
		{Name: "", Start: "2026-12-01", End: "2026-12-02"},
		{Name: "x", Start: "2026-12-03", End: "2026-12-02"},
		{Name: "x", Start: "2026-12-01", End: "2027-03-15"},                                                     // 105 days
		{Name: "x", Start: "2026-11-01", End: "2026-12-01"},                                                     // ended
		{Name: "x", Start: "bad", End: "2026-12-04"},                                                            // a date
		{Name: "x", Start: "2026-12-01", End: "2026-12-04", Total: &challenges.Total{Kind: "level", Amount: 3}}, // not a count kind
		{Name: "x", Start: "2026-12-01", End: "2026-12-04", Total: &challenges.Total{Kind: "reviews", Amount: 0}},
	}
	for _, in := range bad {
		if _, err := w.s.Create(ctx, w.ann, w.class, in, today); !errors.Is(err, challenges.ErrInput) {
			t.Errorf("%+v: %v, want ErrInput", in, err)
		}
	}
	for i := 1; i < challenges.MaxOpen; i++ {
		_, err := w.s.Create(ctx, w.ann, w.class, challenges.New{Name: "c", Start: "2026-12-02", End: "2026-12-03"}, today)
		must(t, err)
	}
	if _, err := w.s.Create(ctx, w.ann, w.class, challenges.New{Name: "c", Start: "2026-12-02", End: "2026-12-03"}, today); !errors.Is(err, challenges.ErrTooMany) {
		t.Errorf("challenge %d: %v, want ErrTooMany", challenges.MaxOpen+1, err)
	}
	list, err := w.s.ForGroups(ctx, []int64{w.class})
	must(t, err)
	if len(list) != challenges.MaxOpen || list[0].GroupName != "Class" {
		t.Errorf("listed %d", len(list))
	}
}

func TestSwitchJoinLeaveAndNotices(t *testing.T) {
	w := newWorld(t)
	if on, err := w.s.MembersCreate(ctx, w.class); err != nil || on {
		t.Fatalf("switch off by default: %v %v", on, err)
	}
	must(t, w.s.SetMembersCreate(ctx, w.class, true))
	if on, _ := w.s.MembersCreate(ctx, w.class); !on {
		t.Error("switch not on")
	}
	id, err := w.s.Create(ctx, w.ben, w.class, challenges.New{Name: "x", Start: "2026-12-01", End: "2026-12-07"}, date(t, "2026-12-02"))
	must(t, err)
	zh := dbtest.Workspace(t, w.db, w.ben, "zh")
	catWS := dbtest.Workspace(t, w.db, w.cat, "ja")
	if err := w.s.Join(ctx, id, w.ben, challenges.Target{Kind: "reviews", WorkspaceID: catWS, Amount: 10}); !errors.Is(err, challenges.ErrNotFound) {
		t.Errorf("another person's workspace: %v", err)
	}
	for _, tg := range []challenges.Target{
		{Kind: "hugs", WorkspaceID: zh, Amount: 1},
		{Kind: "reviews", WorkspaceID: zh, Amount: 0},
		{Kind: "streakDays", WorkspaceID: zh, Amount: 93},
		{Kind: "courseUnit", WorkspaceID: zh, Amount: 1, Course: "nope", Unit: "u1"},
	} {
		if err := w.s.Join(ctx, id, w.ben, tg); !errors.Is(err, challenges.ErrInput) {
			t.Errorf("%+v: %v, want ErrInput", tg, err)
		}
	}
	must(t, w.s.Join(ctx, id, w.ben, challenges.Target{Kind: "reviews", WorkspaceID: zh, Amount: 10}))
	must(t, w.s.Join(ctx, id, w.ben, challenges.Target{Kind: "reviews", WorkspaceID: zh, Amount: 20})) // a changed target
	must(t, w.s.Join(ctx, id, w.cat, challenges.Target{Kind: "journalEntries", WorkspaceID: catWS, Amount: 2}))
	ms, err := w.s.Members(ctx, id)
	must(t, err)
	if len(ms) != 2 || ms[0].Username != "ben" || ms[0].Target.Amount != 20 || ms[0].Language != "zh" || ms[1].Language != "ja" {
		t.Fatalf("members %+v", ms)
	}
	must(t, w.s.Seen(ctx, id, w.ben, challenges.NoticeMet))
	m, err := w.s.MemberOf(ctx, id, w.ben)
	must(t, err)
	if m == nil || !m.MetSeen || m.EndSeen {
		t.Errorf("seen %+v", m)
	}
	if err := w.s.Seen(ctx, id, w.ben, "other"); !errors.Is(err, challenges.ErrInput) {
		t.Errorf("unknown notice: %v", err)
	}
	must(t, w.s.Leave(ctx, id, w.ben))
	if err := w.s.Leave(ctx, id, w.ben); !errors.Is(err, challenges.ErrNotFound) {
		t.Errorf("leaving twice: %v", err)
	}
	must(t, w.s.Delete(ctx, id))
	if _, err := w.s.Get(ctx, id); !errors.Is(err, challenges.ErrNotFound) {
		t.Errorf("deleted challenge: %v", err)
	}
	var n int
	w.db.QueryRow(`SELECT COUNT(*) FROM challenge_members WHERE challenge_id = ?`, id).Scan(&n)
	if n != 0 {
		t.Errorf("%d targets left after the delete", n)
	}
}

func TestAmountsPerKind(t *testing.T) {
	w := newWorld(t)
	zh := dbtest.Workspace(t, w.db, w.ben, "zh")
	ja := dbtest.Workspace(t, w.db, w.ben, "ja")
	n := 0
	add := func(ws int64, ts, typ, payload string) {
		n++
		event(t, w.db, w.ben, ws, fmt.Sprintf("e%03d", n), ts, typ, payload)
	}
	// Before the start (30 Nov): counts for nothing but the course state.
	add(zh, "2026-11-30T09:00:00Z", "review", `{"cardId":"a","grade":3}`)
	// 1 and 2 Dec in zh: three reviews, 10 minutes read, a grammar point twice, a journal entry on both days.
	add(zh, "2026-12-01T09:00:00Z", "review", `{"cardId":"a","grade":3}`)
	add(zh, "2026-12-01T09:01:00Z", "review", `{"cardId":"b","grade":3}`)
	add(zh, "2026-12-02T08:00:00Z", "review", `{"cardId":"c","grade":3}`)
	add(zh, "2026-12-01T10:00:00Z", "read", `{"seconds":600}`)
	add(zh, "2026-12-01T11:00:00Z", "grammar", `{"point":"p:1","mode":"lesson","score":3,"total":3}`)
	add(zh, "2026-12-02T09:00:00Z", "grammar", `{"point":"p:1","mode":"lesson","score":3,"total":3}`)
	add(zh, "2026-12-01T12:00:00Z", "journal", `{"entryId":"j1"}`)
	add(zh, "2026-12-02T12:00:00Z", "journal", `{"entryId":"j1"}`)
	// ja: one review, which a zh target never counts.
	add(ja, "2026-12-01T09:00:00Z", "review", `{"cardId":"x","grade":3}`)
	start, end := date(t, "2026-12-01"), date(t, "2026-12-07")
	for kind, want := range map[string]int{"reviews": 3, "readingMinutes": 10, "grammarPoints": 1, "journalEntries": 1, "streakDays": 2, "lessons": 0, "level": 0} {
		got, err := challenges.Amount(ctx, w.db, w.ben, challenges.Target{Kind: kind, WorkspaceID: zh}, start, end, w.now)
		must(t, err)
		if got != want {
			t.Errorf("%s = %d, want %d", kind, got, want)
		}
	}
	if got, _ := challenges.Amount(ctx, w.db, w.ben, challenges.Target{Kind: "reviews", WorkspaceID: ja}, start, end, w.now); got != 1 {
		t.Errorf("ja reviews = %d", got)
	}
	// A challenge that has not started counts nothing.
	if got, _ := challenges.Amount(ctx, w.db, w.ben, challenges.Target{Kind: "reviews", WorkspaceID: zh}, date(t, "2026-12-05"), date(t, "2026-12-09"), w.now); got != 0 {
		t.Errorf("future challenge = %d", got)
	}
}

const tinyCourse = `{"version":1,"language":"zh","title":{"en":"Tiny"},"checkpoints":{},
 "sections":[{"id":"s1","level":1,"title":{"en":"One"},"units":[{"id":"u1","title":{"en":"U1"}},{"id":"u2","title":{"en":"U2"}}]},
  {"id":"s2","level":2,"title":{"en":"Two"},"units":[{"id":"u3","title":{"en":"U3"}}]}]}`

func TestCourseTargets(t *testing.T) {
	w := newWorld(t)
	if _, err := courses.Parse([]byte(tinyCourse)); err != nil {
		t.Fatalf("test course: %v", err)
	}
	if _, err := w.db.Exec(`INSERT INTO course_packs (pack_id, name, version, language, license, attribution, course_json, content_hash, updated_at)
		VALUES ('zh-tiny', 'Tiny', '1', 'zh', 'CC0-1.0', '', ?, 'h', 't')`, tinyCourse); err != nil {
		t.Fatal(err)
	}
	zh := dbtest.Workspace(t, w.db, w.ben, "zh")
	id, err := w.s.Create(ctx, w.ann, w.class, challenges.New{Name: "x", Start: "2026-12-01", End: "2026-12-07"}, date(t, "2026-12-02"))
	must(t, err)
	if err := w.s.Join(ctx, id, w.ben, challenges.Target{Kind: "courseUnit", WorkspaceID: zh, Course: "zh-tiny", Unit: "u9"}); !errors.Is(err, challenges.ErrInput) {
		t.Errorf("unknown unit: %v", err)
	}
	must(t, w.s.Join(ctx, id, w.ben, challenges.Target{Kind: "courseUnit", WorkspaceID: zh, Course: "zh-tiny", Unit: "u3", Amount: 99}))
	m, err := w.s.MemberOf(ctx, id, w.ben)
	must(t, err)
	if m.Target.Amount != 3 {
		t.Errorf("a course target's amount is the unit's position: %d", m.Target.Amount)
	}
	event(t, w.db, w.ben, zh, "c1", "2026-11-20T09:00:00Z", "course", `{"kind":"lesson-finished","course":"zh-tiny","unit":"u2","lesson":"l1","score":3,"total":3,"words":[]}`)
	start, end := date(t, "2026-12-01"), date(t, "2026-12-07")
	if got, _ := challenges.Amount(ctx, w.db, w.ben, m.Target, start, end, w.now); got != 2 {
		t.Errorf("unit reached = %d, want 2 (before the start counts for a state)", got)
	}
	if got, _ := challenges.Amount(ctx, w.db, w.ben, challenges.Target{Kind: "level", WorkspaceID: zh}, start, end, w.now); got != 1 {
		t.Errorf("level = %d, want 1", got)
	}
	if got, _ := challenges.Amount(ctx, w.db, w.ben, challenges.Target{Kind: "lessons", WorkspaceID: zh}, start, end, w.now); got != 0 {
		t.Errorf("lessons before the start = %d", got)
	}
}

func TestDeletedWithGroupAndWorkspace(t *testing.T) {
	w := newWorld(t)
	id, err := w.s.Create(ctx, w.ann, w.class, challenges.New{Name: "x", Start: "2026-12-01", End: "2026-12-07"}, date(t, "2026-12-02"))
	must(t, err)
	must(t, w.s.SetMembersCreate(ctx, w.class, true))
	zh := dbtest.Workspace(t, w.db, w.ben, "zh")
	must(t, w.s.Join(ctx, id, w.ben, challenges.Target{Kind: "reviews", WorkspaceID: zh, Amount: 5}))
	g := &groups.Store{DB: w.db, Now: func() time.Time { return w.now }}
	must(t, g.Delete(ctx, w.root, w.class))
	for _, table := range []string{"challenges", "challenge_members", "challenge_group_settings"} {
		var n int
		w.db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n)
		if n != 0 {
			t.Errorf("%s: %d rows after the group's delete", table, n)
		}
	}
}

package activityfeed_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"testing"
	"time"

	"qinqin/internal/activityfeed"
	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
)

var ctx = context.Background()

type world struct {
	db             *sql.DB
	s              *activityfeed.Store
	g              *groups.Store
	clock          time.Time
	root, ann, ben int64
	cat            int64
	benWS          int64
	class, other   int64
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{db: db, clock: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	now := func() time.Time { return w.clock }
	w.g = &groups.Store{DB: db, Now: now}
	w.s = &activityfeed.Store{DB: db, Now: now}
	w.root = dbtest.User(t, db, "root")
	w.ann, w.ben, w.cat = dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben"), dbtest.User(t, db, "cat")
	w.benWS = dbtest.Workspace(t, db, w.ben, "ja")
	g, err := w.g.Create(ctx, w.root, "Class", "")
	must(t, err)
	w.class = g.ID
	o, err := w.g.Create(ctx, w.root, "Other", "")
	must(t, err)
	w.other = o.ID
	for _, u := range []int64{w.ann, w.ben} {
		_, _, err := w.g.SetMember(ctx, w.root, g.ID, u, groups.RoleMember)
		must(t, err)
	}
	_, _, err = w.g.SetMember(ctx, w.root, o.ID, w.ben, groups.RoleMember)
	must(t, err)
	// An installed course and level scheme the titles come from.
	must(t, exec(db, `INSERT INTO course_packs (pack_id, name, version, language, license, attribution, course_json, content_hash, updated_at)
		VALUES ('ja-course', 'Course', '1', 'ja', 'CC BY 4.0', 'qinqin', ?, 'h', 't')`,
		`{"version":1,"language":"ja","title":{"en":"Japanese path"},"sections":[{"id":"s1","level":1,"title":{"en":"First steps"},"units":[{"id":"u1","title":{"en":"Greetings"}}]}]}`))
	must(t, exec(db, `INSERT INTO schemes (id, pack_id, name, unit, language, version, license, attribution, updated_at) VALUES (7, 'jlpt-kanji', 'JLPT kanji', 'character', 'ja', '1', 'l', 'a', 't')`))
	must(t, exec(db, `INSERT INTO levels (scheme_id, ord, name, updated_at) VALUES (7, 1, 'N5', 't')`))
	return w
}

func exec(db *sql.DB, q string, args ...any) error {
	_, err := db.Exec(q, args...)
	return err
}

// seen writes ben's seen milestone row id reached on day.
func (w *world) seen(t *testing.T, id, day string) {
	t.Helper()
	data, _ := json.Marshal(map[string]any{"version": 1, "id": id, "seenAt": "2026-12-01T10:00:00Z", "reachedDay": day})
	must(t, exec(w.db, `INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at) VALUES (?, ?, ?, ?, 1, 't', 't')`,
		w.ben, w.benWS, "milestone:"+id, string(data)))
}

func allKinds() activityfeed.KindSet {
	return activityfeed.KindSet{Streak: true, Unit: true, Section: true, Level: true, Deck: true}
}

func everyone(int64) bool { return true }

func ids(items []activityfeed.Item) map[string]activityfeed.Item {
	out := map[string]activityfeed.Item{}
	for _, it := range items {
		out[it.ID] = it
	}
	return out
}

func (w *world) feed(t *testing.T, viewer, group int64) map[string]activityfeed.Item {
	t.Helper()
	items, err := w.s.Feed(ctx, viewer, group, everyone)
	must(t, err)
	return ids(items)
}

func TestSharingIsOffUntilSwitchedOn(t *testing.T) {
	w := newWorld(t)
	sh, err := w.s.Sharing(ctx, w.ben)
	must(t, err)
	if sh.Kinds != (activityfeed.KindSet{}) || len(sh.Groups) != 0 {
		t.Fatalf("default sharing %+v, want everything off", sh)
	}
	if _, err := w.s.SetSharing(ctx, w.cat, activityfeed.Sharing{Groups: []int64{w.class}}); !errors.Is(err, activityfeed.ErrInput) {
		t.Fatalf("a group cat is not in: %v, want ErrInput", err)
	}
	sh, err = w.s.SetSharing(ctx, w.ben, activityfeed.Sharing{Kinds: activityfeed.KindSet{Streak: true}, Groups: []int64{w.class, w.class}})
	must(t, err)
	if !sh.Kinds.Streak || sh.Kinds.Unit || len(sh.Groups) != 1 || sh.Groups[0] != w.class {
		t.Fatalf("saved %+v", sh)
	}
}

func TestNothingAppearsWithoutOptIn(t *testing.T) {
	w := newWorld(t)
	w.seen(t, "streak:7", "2026-11-30")
	w.seen(t, "course-unit:ja-course:u1", "2026-12-01")
	if got := w.feed(t, w.ann, w.class); len(got) != 0 {
		t.Fatalf("nothing switched on: %v", got)
	}
	// Kinds on, but not shared with the group: still nothing.
	_, err := w.s.SetSharing(ctx, w.ben, activityfeed.Sharing{Kinds: allKinds()})
	must(t, err)
	if got := w.feed(t, w.ann, w.class); len(got) != 0 {
		t.Fatalf("no group shared: %v", got)
	}
	// The group on, one kind on: only that kind.
	_, err = w.s.SetSharing(ctx, w.ben, activityfeed.Sharing{Kinds: activityfeed.KindSet{Streak: true}, Groups: []int64{w.class}})
	must(t, err)
	got := w.feed(t, w.ann, w.class)
	if len(got) != 1 {
		t.Fatalf("streak only: %v", got)
	}
	it := got["m:"+itoa(w.benWS)+":streak:7"]
	if it.Kind != "streak" || it.Streak == nil || *it.Streak != 7 || it.Day != "2026-11-30" || it.Username != "ben" || it.Language != "ja" {
		t.Fatalf("streak item %+v", it)
	}
	// The other group ben is in sees nothing: not shared there.
	if got := w.feed(t, w.ben, w.other); len(got) != 0 {
		t.Fatalf("other group: %v", got)
	}
}

func TestOnlyMilestonesOfTheWindowWithTitles(t *testing.T) {
	w := newWorld(t)
	_, err := w.s.SetSharing(ctx, w.ben, activityfeed.Sharing{Kinds: allKinds(), Groups: []int64{w.class}})
	must(t, err)
	w.seen(t, "streak:3", "2026-12-01")                                 // below 7: never
	w.seen(t, "reviews:1000", "2026-12-01")                             // counts: never
	w.seen(t, "streak:30", "2026-10-01")                                // older than 30 days
	w.seen(t, "course-unit:ja-course:u1", "2026-12-01")                 // a unit
	w.seen(t, "course-section:ja-course:s1", "2026-12-01")              // a section
	w.seen(t, "course-graduated:ja-course", "2026-12-02")               // the course
	w.seen(t, "course-unit:gone:u1", "2026-12-01")                      // a course the server cannot name
	w.seen(t, "level-complete:d-lvl-jlpt-kanji-62c91d56", "2026-11-20") // N5
	w.seen(t, "level-complete:d-lvl-unknown-00000000", "2026-11-20")
	must(t, exec(w.db, `INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at, deleted_at) VALUES (?, ?, 'milestone:streak:100', '{"reachedDay":"2026-12-01"}', 1, 't', 't', 't')`, w.ben, w.benWS))
	got := w.feed(t, w.ann, w.class)
	p := "m:" + itoa(w.benWS) + ":"
	want := []string{p + "course-unit:ja-course:u1", p + "course-section:ja-course:s1", p + "course-graduated:ja-course", p + "level-complete:d-lvl-jlpt-kanji-62c91d56"}
	if len(got) != len(want) {
		t.Fatalf("items %v, want %v", keys(got), want)
	}
	unit := got[want[0]]
	if unit.Kind != "unit" || unit.Course["en"] != "Japanese path" || unit.Part["en"] != "Greetings" {
		t.Errorf("unit %+v", unit)
	}
	if s := got[want[1]]; s.Kind != "section" || s.Part["en"] != "First steps" {
		t.Errorf("section %+v", s)
	}
	if g := got[want[2]]; g.Kind != "section" || g.Part != nil || g.Course["en"] != "Japanese path" {
		t.Errorf("graduated %+v", g)
	}
	if l := got[want[3]]; l.Kind != "level" || l.Level == nil || *l.Level != "N5" || l.Scheme == nil || *l.Scheme != "JLPT kanji" {
		t.Errorf("level %+v", l)
	}
	// Newest day first.
	items, err := w.s.Feed(ctx, w.ann, w.class, everyone)
	must(t, err)
	if items[0].ID != want[2] || items[len(items)-1].ID != want[3] {
		t.Errorf("order %v", items)
	}
}

func TestDeckItemsOnlyWhereTheDeckIsVisible(t *testing.T) {
	w := newWorld(t)
	_, err := w.s.SetSharing(ctx, w.ben, activityfeed.Sharing{Kinds: activityfeed.KindSet{Deck: true}, Groups: []int64{w.class, w.other}})
	must(t, err)
	deck := func(source string, group any, status string) int64 {
		res, err := w.db.Exec(`INSERT INTO shared_decks (source_id, user_id, workspace_id, deck_id, group_id, name, language, licence, author, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, 'ja', 'CC BY 4.0', 'ben', ?, '2026-12-01T08:00:00Z', '2026-12-01T08:00:00Z')`, source, w.ben, w.benWS, "d-"+source, group, "Deck "+source, status)
		must(t, err)
		id, _ := res.LastInsertId()
		return id
	}
	everywhere := deck("a", nil, "published")
	classOnly := deck("b", w.class, "published")
	otherOnly := deck("c", w.other, "published")
	deck("d", nil, "pending")
	hidden := deck("e", nil, "published")
	must(t, exec(w.db, `INSERT INTO hidden_content (content_kind, content_id, created_at) VALUES ('deck', ?, 't')`, hidden))
	got := w.feed(t, w.ann, w.class)
	if len(got) != 2 || got["deck:"+itoa(everywhere)].Deck == nil || got["deck:"+itoa(classOnly)].Day != "2026-12-01" {
		t.Fatalf("class feed %v", keys(got))
	}
	if _, ok := got["deck:"+itoa(otherOnly)]; ok {
		t.Fatal("another group's deck leaked")
	}
	if d := got["deck:"+itoa(everywhere)].Deck; d.ID != everywhere || d.Name != "Deck a" {
		t.Errorf("deck %+v", d)
	}
}

func TestPeopleOutOfReachAreLeftOut(t *testing.T) {
	w := newWorld(t)
	_, err := w.s.SetSharing(ctx, w.ben, activityfeed.Sharing{Kinds: allKinds(), Groups: []int64{w.class}})
	must(t, err)
	w.seen(t, "streak:7", "2026-12-01")
	items, err := w.s.Feed(ctx, w.ann, w.class, func(u int64) bool { return u != w.ben })
	must(t, err)
	if len(items) != 0 {
		t.Fatalf("ben out of reach: %v", items)
	}
}

func TestLeavingAndDeletingTheGroupDropTheSharing(t *testing.T) {
	w := newWorld(t)
	_, err := w.s.SetSharing(ctx, w.ben, activityfeed.Sharing{Kinds: allKinds(), Groups: []int64{w.class, w.other}})
	must(t, err)
	must(t, w.g.Leave(ctx, w.ben, w.class))
	sh, err := w.s.Sharing(ctx, w.ben)
	must(t, err)
	if len(sh.Groups) != 1 || sh.Groups[0] != w.other {
		t.Fatalf("after leaving: %v", sh.Groups)
	}
	must(t, w.g.Remove(ctx, w.root, w.other, w.ben, false))
	if sh, _ = w.s.Sharing(ctx, w.ben); len(sh.Groups) != 0 {
		t.Fatalf("after removal: %v", sh.Groups)
	}
	_, _, err = w.g.SetMember(ctx, w.root, w.other, w.ben, groups.RoleMember)
	must(t, err)
	_, err = w.s.SetSharing(ctx, w.ben, activityfeed.Sharing{Kinds: allKinds(), Groups: []int64{w.other}})
	must(t, err)
	must(t, w.g.Delete(ctx, w.root, w.other))
	if sh, _ = w.s.Sharing(ctx, w.ben); len(sh.Groups) != 0 {
		t.Fatalf("after the group's deletion: %v", sh.Groups)
	}
}

func TestOneReactionPerPerson(t *testing.T) {
	w := newWorld(t)
	_, err := w.s.SetSharing(ctx, w.ben, activityfeed.Sharing{Kinds: activityfeed.KindSet{Streak: true}, Groups: []int64{w.class}})
	must(t, err)
	w.seen(t, "streak:7", "2026-12-01")
	item := "m:" + itoa(w.benWS) + ":streak:7"
	if _, _, err := w.s.React(ctx, w.ben, w.class, w.ben, item, true); !errors.Is(err, activityfeed.ErrInput) {
		t.Fatalf("own item: %v", err)
	}
	if _, _, err := w.s.React(ctx, w.ann, w.class, w.ben, "m:1:streak:30", true); !errors.Is(err, activityfeed.ErrNotFound) {
		t.Fatalf("no such item: %v", err)
	}
	if _, _, err := w.s.React(ctx, w.ann, w.other, w.ben, item, true); !errors.Is(err, activityfeed.ErrNotFound) {
		t.Fatalf("not shared with that group: %v", err)
	}
	for i := 0; i < 2; i++ {
		n, on, err := w.s.React(ctx, w.ann, w.class, w.ben, item, true)
		must(t, err)
		if n != 1 || !on {
			t.Fatalf("react #%d: %d %v", i, n, on)
		}
	}
	if it := w.feed(t, w.ann, w.class)[item]; it.Reactions != 1 || !it.Reacted {
		t.Fatalf("ann's view %+v", it)
	}
	if it := w.feed(t, w.ben, w.class)[item]; it.Reactions != 1 || it.Reacted {
		t.Fatalf("ben's view %+v", it)
	}
	n, on, err := w.s.React(ctx, w.ann, w.class, w.ben, item, false)
	must(t, err)
	if n != 0 || on {
		t.Fatalf("taken back: %d %v", n, on)
	}
}

func TestPreviewListsEveryKindAsTheGroupWouldSeeIt(t *testing.T) {
	w := newWorld(t)
	w.seen(t, "streak:7", "2026-12-01")
	w.seen(t, "course-unit:ja-course:u1", "2026-12-01")
	items, err := w.s.Preview(ctx, w.ben, w.class)
	must(t, err)
	if len(items) != 2 {
		t.Fatalf("preview with everything off still lists every item: %v", items)
	}
}

func TestLevelDeckIDMatchesTheDecksContract(t *testing.T) {
	b, err := os.ReadFile("../../../docs/contracts/decks/system-deck-ids.json")
	must(t, err)
	var f struct {
		Cases []struct{ Kind, PackID, Level, ID string }
	}
	must(t, json.Unmarshal(b, &f))
	n := 0
	for _, c := range f.Cases {
		if c.Kind != "level" {
			continue
		}
		n++
		if got := activityfeed.LevelDeckID(c.PackID, c.Level); got != c.ID {
			t.Errorf("LevelDeckID(%q, %q) = %q, want %q", c.PackID, c.Level, got, c.ID)
		}
	}
	if n == 0 {
		t.Fatal("no level cases")
	}
}

func keys(m map[string]activityfeed.Item) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

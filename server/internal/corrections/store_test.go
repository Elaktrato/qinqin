package corrections_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"qinqin/internal/corrections"
	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
	"qinqin/internal/lexicon"
	"qinqin/internal/pack"
	"qinqin/internal/safety"
)

var ctx = context.Background()

type world struct {
	db                  *sql.DB
	s                   *corrections.Store
	lex                 lexicon.Store
	clock               time.Time
	root, ann, ben, cat int64
	class               int64 // ann (group admin) and ben
	cedict, groupDict   int64
	cat1                int64 // the entry 猫
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func dictionary(t *testing.T, db *sql.DB, packID, license, scope string, group *int64) int64 {
	t.Helper()
	var id int64
	must(t, db.QueryRow(`INSERT INTO dictionaries (pack_id, name, version, license, attribution, updated_at, scope, owner_group_id, local)
		VALUES (?, ?, '1', ?, 'test', '2026-01-01T00:00:00Z', ?, ?, ?) RETURNING id`,
		packID, packID, license, scope, group, scope != pack.ScopeServer).Scan(&id))
	return id
}

func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{db: db, clock: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC), lex: lexicon.Store{DB: db}}
	w.s = &corrections.Store{DB: db, Now: func() time.Time { return w.clock }}
	w.root = dbtest.User(t, db, "root")
	w.ann, w.ben, w.cat = dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben"), dbtest.User(t, db, "cat")
	gs := &groups.Store{DB: db, Now: func() time.Time { return w.clock }}
	g, err := gs.Create(ctx, w.root, "Class", "")
	must(t, err)
	w.class = g.ID
	_, _, err = gs.SetMember(ctx, w.root, g.ID, w.ann, groups.RoleGroupAdmin)
	must(t, err)
	_, _, err = gs.SetMember(ctx, w.root, g.ID, w.ben, groups.RoleMember)
	must(t, err)
	w.cedict = dictionary(t, db, "cedict", "CC BY-SA 4.0", pack.ScopeServer, nil)
	w.groupDict = dictionary(t, db, "~g1.class", "CC BY 4.0", pack.ScopeGroup, &w.class)
	e := &lexicon.Entry{Language: "zh", Kind: "word", Key: "猫",
		Forms:    []lexicon.Form{{Text: "猫"}},
		Readings: []lexicon.Reading{{Type: "pinyin", Value: "mao1", Plain: "mao"}},
		Senses:   []lexicon.Sense{{Glosses: []string{"cat"}}, {Glosses: []string{"wrong sense"}}}}
	w.cat1, err = w.lex.Put(ctx, e, w.cedict)
	must(t, err)
	return w
}

// viewer is a request context of user (the #318 visibility of scoped dictionaries).
func (w *world) viewer(user int64) context.Context {
	return pack.WithViewer(ctx, func() *pack.Viewer { return &pack.Viewer{UserID: user, Groups: []int64{w.class}} })
}

func (w *world) entry(t *testing.T) *lexicon.Entry {
	t.Helper()
	e, err := w.lex.Get(w.viewer(w.ann), w.cat1)
	must(t, err)
	return e
}

func (w *world) suggestSense(t *testing.T, user int64, group *int64, ord int, gloss string) corrections.Item {
	t.Helper()
	w.clock = w.clock.Add(time.Minute)
	it, err := w.s.Suggest(w.viewer(user), user, w.entry(t), corrections.Input{Kind: corrections.KindMeaning, GroupID: group,
		Patch:  corrections.Patch{Sense: &corrections.SensePatch{DictionaryID: w.cedict, Ord: ord, Glosses: []string{gloss}}},
		Reason: "the second sense is wrong", Source: "https://www.mdbg.net/"})
	must(t, err)
	return it
}

func (w *world) decide(t *testing.T, reviewer int64, group *int64, id int64, d corrections.Decision) corrections.Item {
	t.Helper()
	w.clock = w.clock.Add(time.Minute)
	it, err := w.s.Decide(w.viewer(reviewer), reviewer, group, id, d)
	must(t, err)
	return it
}

func (w *world) layer(t *testing.T, groupIDs []int64) []string {
	t.Helper()
	list, err := w.s.Approved(ctx, []int64{w.cat1}, groupIDs)
	must(t, err)
	out, _, _ := corrections.Apply(*w.entry(t), list[w.cat1])
	var glosses []string
	for _, s := range out.Senses {
		glosses = append(glosses, s.Glosses[0])
	}
	return glosses
}

func TestSuggestApproveAndTheLayer(t *testing.T) {
	w := newWorld(t)
	it := w.suggestSense(t, w.ben, nil, 1, "right sense")
	if it.Status != "pending" || it.License != "CC BY-SA 4.0" || it.Before.Sense == nil || it.Before.Sense.Glosses[0] != "wrong sense" {
		t.Fatalf("suggested %+v", it)
	}
	if got := w.layer(t, nil); got[1] != "wrong sense" {
		t.Fatalf("a pending suggestion applied: %v", got)
	}
	queue, err := w.s.Queue(w.viewer(w.root), nil, "pending", nil)
	must(t, err)
	if len(queue) != 1 || queue[0].Author == nil || queue[0].Author.Username != "ben" || queue[0].Entry.Written != "猫" {
		t.Fatalf("queue %+v", queue)
	}
	// Edit and approve, with a note back.
	edited := corrections.Patch{Sense: &corrections.SensePatch{DictionaryID: w.cedict, Ord: 1, Glosses: []string{"a better sense"}}}
	it = w.decide(t, w.root, nil, it.ID, corrections.Decision{Action: "approve", Patch: &edited, Note: "thanks"})
	if it.Status != "approved" || it.Note != "thanks" {
		t.Fatalf("approved %+v", it)
	}
	if got := w.layer(t, nil); got[1] != "a better sense" {
		t.Errorf("layer %v", got)
	}
	var audits int
	must(t, w.db.QueryRow(`SELECT COUNT(*) FROM auth_audit WHERE action = 'correction_approved'`).Scan(&audits))
	if audits != 1 {
		t.Errorf("approval audits = %d", audits)
	}
	mine, err := w.s.Mine(ctx, w.ben)
	must(t, err)
	if len(mine) != 1 || mine[0].Status != "approved" || mine[0].Note != "thanks" || mine[0].Author != nil {
		t.Errorf("mine %+v", mine)
	}
	// The export names nobody and carries the licence.
	ex, err := w.s.Export(w.viewer(w.root), nil)
	must(t, err)
	if len(ex) != 1 || ex[0].License != "CC BY-SA 4.0" || ex[0].Dictionary == nil || ex[0].Dictionary.PackID != "cedict" || ex[0].Entry.Key != "猫" {
		t.Errorf("export %+v", ex)
	}
}

func TestGroupLayerOverServerAndScopes(t *testing.T) {
	w := newWorld(t)
	s := w.suggestSense(t, w.ben, nil, 1, "server sense")
	w.decide(t, w.root, nil, s.ID, corrections.Decision{Action: "approve"})
	g := w.suggestSense(t, w.ben, &w.class, 1, "class sense")
	// A server admin does not review the group's scope; its group admin does.
	if _, err := w.s.Decide(w.viewer(w.root), w.root, nil, g.ID, corrections.Decision{Action: "approve"}); !errors.Is(err, corrections.ErrNotFound) {
		t.Fatalf("server queue decided a group suggestion: %v", err)
	}
	w.decide(t, w.ann, &w.class, g.ID, corrections.Decision{Action: "approve"})
	if got := w.layer(t, []int64{w.class}); got[1] != "class sense" {
		t.Errorf("member layer %v, want the group's on top", got)
	}
	if got := w.layer(t, nil); got[1] != "server sense" {
		t.Errorf("outsider layer %v", got)
	}
	// Cat is no member: no group suggestion.
	_, err := w.s.Suggest(w.viewer(w.cat), w.cat, w.entry(t), corrections.Input{Kind: corrections.KindExample, GroupID: &w.class,
		Patch: corrections.Patch{Example: &corrections.Example{Text: "猫"}}, Reason: "x"})
	if !errors.Is(err, corrections.ErrNotFound) {
		t.Errorf("non-member suggested to the group: %v", err)
	}
	// A group dictionary is corrected only in its group's scope.
	in := corrections.Input{Kind: corrections.KindMeaning, Reason: "x",
		Patch: corrections.Patch{Sense: &corrections.SensePatch{DictionaryID: w.groupDict, Ord: -1, Glosses: []string{"x"}}}}
	if _, err := w.s.Suggest(w.viewer(w.ben), w.ben, w.entry(t), in); !errors.Is(err, corrections.ErrInput) {
		t.Errorf("server suggestion on a group dictionary: %v", err)
	}
}

func TestPackUpdateFlagsAndReapproveAndRevert(t *testing.T) {
	w := newWorld(t)
	it := w.suggestSense(t, w.ben, nil, 1, "right sense")
	w.decide(t, w.root, nil, it.ID, corrections.Decision{Action: "approve"})
	// A pack update changes the corrected sense.
	e := &lexicon.Entry{Language: "zh", Kind: "word", Key: "猫", Forms: []lexicon.Form{{Text: "猫"}},
		Readings: []lexicon.Reading{{Type: "pinyin", Value: "mao1", Plain: "mao"}},
		Senses:   []lexicon.Sense{{Glosses: []string{"cat"}}, {Glosses: []string{"upstream sense"}}}}
	_, err := w.lex.Put(ctx, e, w.cedict)
	must(t, err)
	if got := w.layer(t, nil); got[1] != "upstream sense" {
		t.Errorf("a conflicting correction applied: %v", got)
	}
	approved, err := w.s.Queue(w.viewer(w.root), nil, "approved", nil)
	must(t, err)
	if len(approved) != 1 || !approved[0].Conflict || approved[0].Now == nil || approved[0].Now.Sense.Glosses[0] != "upstream sense" {
		t.Fatalf("not flagged: %+v", approved)
	}
	// Approving it again re-bases it on the current value.
	w.decide(t, w.root, nil, it.ID, corrections.Decision{Action: "approve"})
	if got := w.layer(t, nil); got[1] != "right sense" {
		t.Errorf("re-approved layer %v", got)
	}
	w.decide(t, w.root, nil, it.ID, corrections.Decision{Action: "revert", Note: "not needed"})
	if got := w.layer(t, nil); got[1] != "upstream sense" {
		t.Errorf("reverted layer %v", got)
	}
	if _, err := w.s.Decide(w.viewer(w.root), w.root, nil, it.ID, corrections.Decision{Action: "reject"}); !errors.Is(err, corrections.ErrState) {
		t.Errorf("reject after revert: %v", err)
	}
}

func TestWithdrawWaitingLimitAndHidden(t *testing.T) {
	w := newWorld(t)
	it := w.suggestSense(t, w.ben, nil, 1, "x")
	if err := w.s.Withdraw(ctx, w.cat, it.ID); !errors.Is(err, corrections.ErrNotFound) {
		t.Errorf("another withdrew: %v", err)
	}
	must(t, w.s.Withdraw(ctx, w.ben, it.ID))
	for i := 0; i < corrections.MaxWaiting; i++ {
		_, err := w.db.Exec(`INSERT INTO dictionary_corrections (entry_id, user_id, kind, patch, reason, license, created_at) VALUES (?, ?, 'example', '{}', 'x', 'x', 't')`, w.cat1, w.ben)
		must(t, err)
	}
	_, err := w.s.Suggest(w.viewer(w.ben), w.ben, w.entry(t), corrections.Input{Kind: corrections.KindExample,
		Patch: corrections.Patch{Example: &corrections.Example{Text: "猫"}}, Reason: "x"})
	if !errors.Is(err, corrections.ErrInput) {
		t.Errorf("over the waiting limit: %v", err)
	}
	// A hidden correction stops applying, and the content kind finds it.
	a := w.suggestSense(t, w.cat, nil, 1, "spam")
	w.decide(t, w.root, nil, a.ID, corrections.Decision{Action: "approve"})
	c, err := corrections.Lookup(ctx, w.db, w.ben, a.ID)
	if err != nil || c.Owner != w.cat || c.GroupID != nil || !c.Visible {
		t.Fatalf("lookup %+v %v", c, err)
	}
	_, err = w.db.Exec(`INSERT INTO hidden_content (content_kind, content_id, created_by, created_at) VALUES ('correction', ?, ?, 't')`, a.ID, w.root)
	must(t, err)
	if got := w.layer(t, nil); got[1] != "wrong sense" {
		t.Errorf("a hidden correction applied: %v", got)
	}
	_ = safety.ErrNotFound
}

// A group's deletion takes its corrections; purging a group dictionary takes
// the corrections of its senses; the server's stay.
func TestGroupDeleteAndDictionaryPurge(t *testing.T) {
	w := newWorld(t)
	server := w.suggestSense(t, w.ben, nil, 1, "server")
	w.suggestSense(t, w.ben, &w.class, 1, "group")
	_, err := w.db.Exec(`INSERT INTO dictionary_corrections (entry_id, kind, dictionary_id, patch, reason, license, created_at) VALUES (?, 'meaning', ?, '{}', 'x', 'x', 't')`, w.cat1, w.groupDict)
	must(t, err)
	for _, q := range pack.PurgeScopedSQL(pack.PurgeGroup) {
		_, err := w.db.Exec(q, w.class)
		must(t, err)
	}
	must(t, (&groups.Store{DB: w.db}).Delete(ctx, w.root, w.class))
	var left []int64
	rows, err := w.db.Query(`SELECT id FROM dictionary_corrections`)
	must(t, err)
	defer rows.Close()
	for rows.Next() {
		var id int64
		must(t, rows.Scan(&id))
		left = append(left, id)
	}
	if len(left) != 1 || left[0] != server.ID {
		t.Errorf("left %v, want only the server's %d", left, server.ID)
	}
}

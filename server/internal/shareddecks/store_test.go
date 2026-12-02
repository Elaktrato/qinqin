package shareddecks_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
	"qinqin/internal/lexicon"
	"qinqin/internal/shareddecks"
	"qinqin/internal/study"
	"qinqin/internal/study/rows"
)

var ctx = context.Background()

type world struct {
	db                  *sql.DB
	s                   *shareddecks.Store
	root, ann, ben, cat int64
	annWS               int64
	class               int64
	now                 time.Time
}

// newWorld: root (server admin); ann and ben in class 3B, cat in no group;
// ann has a Japanese workspace.
func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{db: db, now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	clock := func() time.Time { return w.now }
	w.s = &shareddecks.Store{DB: db, Now: clock}
	w.root, w.ann, w.ben, w.cat = dbtest.User(t, db, "root"), dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben"), dbtest.User(t, db, "cat")
	db.Exec(`UPDATE users SET admin = 1 WHERE id = ?`, w.root)
	w.annWS = dbtest.Workspace(t, db, w.ann, "ja")
	g := &groups.Store{DB: db, Now: clock}
	class, err := g.Create(ctx, w.root, "Class 3B", "")
	if err != nil {
		t.Fatal(err)
	}
	w.class = class.ID
	for _, u := range []int64{w.ann, w.ben} {
		if _, _, err := g.SetMember(ctx, w.root, w.class, u, groups.RoleMember); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func (w *world) publish(t *testing.T, deckID string, group *int64, words ...string) shareddecks.Deck {
	t.Helper()
	p := shareddecks.Publication{UserID: w.ann, WorkspaceID: w.annWS, DeckID: deckID, GroupID: group, Name: "Animals " + deckID,
		Language: "ja", Licence: "CC-BY-4.0", Author: "ann", CardTypes: []string{"cloze"}}
	for _, x := range words {
		p.Words = append(p.Words, shareddecks.Word{Written: x})
	}
	d, _, err := w.s.Publish(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func ids(ds []shareddecks.Deck) []int64 {
	out := []int64{}
	for _, d := range ds {
		out = append(out, d.ID)
	}
	return out
}

func TestPublishingAgainIsAnUpdateOfTheSameSource(t *testing.T) {
	w := newWorld(t)
	first := w.publish(t, "d-1", nil, "猫", "犬")
	if first.Version != 1 || !shareddecks.ValidSourceID(first.SourceID) || first.Status != shareddecks.StatusPublished || first.WordCount != 2 {
		t.Fatalf("first %+v", first)
	}
	w.now = w.now.Add(time.Hour)
	second := w.publish(t, "d-1", nil, "猫", "鳥", "魚")
	if second.ID != first.ID || second.SourceID != first.SourceID || second.Version != 2 || second.WordCount != 3 {
		t.Fatalf("second %+v", second)
	}
	got, err := w.s.Get(ctx, first.ID)
	if err != nil || len(got.Words) != 3 || got.Words[1].Written != "鳥" || !slices.Equal(got.CardTypes, []string{"cloze"}) {
		t.Fatalf("get %+v %v", got, err)
	}
	if f := got.File(); f.Format != "qinqin-deck" || f.Version != 2 || f.SourceID != first.SourceID {
		t.Errorf("file %+v", f)
	}
	// Another deck of the same workspace is another source.
	if other := w.publish(t, "d-2", nil, "猫"); other.SourceID == first.SourceID {
		t.Error("a second deck took the first one's source id")
	}
}

func TestWhoSeesADeck(t *testing.T) {
	w := newWorld(t)
	open := w.publish(t, "d-open", nil, "猫")
	class := w.publish(t, "d-class", &w.class, "犬")
	visible := func(viewer int64, d shareddecks.Deck) bool {
		ok, err := shareddecks.VisibleTo(ctx, w.db, viewer, d)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	if !visible(w.cat, open) || visible(w.cat, class) || !visible(w.ben, class) || !visible(w.root, class) || !visible(w.ann, class) {
		t.Error("group rule")
	}
	list := func(viewer int64, q shareddecks.ListQuery) []int64 {
		ds, err := w.s.List(ctx, viewer, q)
		if err != nil {
			t.Fatal(err)
		}
		return ids(ds)
	}
	if got := list(w.cat, shareddecks.ListQuery{}); !reflect.DeepEqual(got, []int64{open.ID}) {
		t.Errorf("cat sees %v", got)
	}
	if got := list(w.ben, shareddecks.ListQuery{Language: "ja"}); len(got) != 2 {
		t.Errorf("ben sees %v", got)
	}
	if got := list(w.ben, shareddecks.ListQuery{Language: "zh"}); len(got) != 0 {
		t.Errorf("ben sees Chinese %v", got)
	}
	if got := list(w.ben, shareddecks.ListQuery{Text: "D-CLASS"}); !reflect.DeepEqual(got, []int64{class.ID}) {
		t.Errorf("search %v", got)
	}
	if got := list(w.ben, shareddecks.ListQuery{Text: "%"}); len(got) != 0 {
		t.Errorf("a wildcard matched %v", got)
	}
	// A hidden deck leaves the listing and the view of others; its author still sees it.
	w.db.Exec(`INSERT INTO hidden_content (content_kind, content_id, created_at) VALUES ('deck', ?, 't')`, open.ID)
	open, _ = w.s.Get(ctx, open.ID)
	if !open.Hidden || visible(w.cat, open) || !visible(w.ann, open) || len(list(w.cat, shareddecks.ListQuery{})) != 0 {
		t.Error("hidden rule")
	}
	if got := list(w.ann, shareddecks.ListQuery{}); len(got) != 2 {
		t.Errorf("the author's own %v", got)
	}
	// A block either way leaves the author's decks out of the listing.
	w.db.Exec(`DELETE FROM hidden_content`)
	w.db.Exec(`INSERT INTO user_blocks (user_id, target_id, created_at) VALUES (?, ?, 't')`, w.ann, w.cat)
	if got := list(w.cat, shareddecks.ListQuery{}); len(got) != 0 {
		t.Errorf("blocked cat sees %v", got)
	}
}

func TestApprovalHoldsFirstPublicationsAndUpdates(t *testing.T) {
	w := newWorld(t)
	if on, err := shareddecks.RequireApproval(ctx, w.db); err != nil || on {
		t.Fatalf("approval is off by default: %v %v", on, err)
	}
	if err := shareddecks.SetRequireApproval(ctx, w.db, true); err != nil {
		t.Fatal(err)
	}
	d := w.publish(t, "d-1", nil, "猫")
	if d.Status != shareddecks.StatusPending {
		t.Fatalf("status %s", d.Status)
	}
	if ok, _ := shareddecks.VisibleTo(ctx, w.db, w.cat, d); ok {
		t.Error("cat sees a waiting deck")
	}
	if p, _ := w.s.Pending(ctx); !reflect.DeepEqual(ids(p), []int64{d.ID}) {
		t.Errorf("pending %v", ids(p))
	}
	if d, err := w.s.Approve(ctx, d.ID); err != nil || d.Status != shareddecks.StatusPublished {
		t.Fatalf("approve %+v %v", d, err)
	}
	if _, err := w.s.Approve(ctx, d.ID); !errors.Is(err, shareddecks.ErrNotFound) {
		t.Errorf("approving twice = %v", err)
	}
	if d := w.publish(t, "d-1", nil, "猫", "犬"); d.Status != shareddecks.StatusPending || d.Version != 2 {
		t.Errorf("update %+v", d)
	}
}

func TestDeleteForgetsReportsAndCountsImports(t *testing.T) {
	w := newWorld(t)
	d := w.publish(t, "d-1", nil, "猫")
	if err := w.s.CountImport(ctx, d.ID); err != nil {
		t.Fatal(err)
	}
	if got, _ := w.s.Get(ctx, d.ID); got.Downloads != 1 {
		t.Errorf("downloads %d", got.Downloads)
	}
	w.db.Exec(`INSERT INTO reports (target_id, content_kind, content_id, reason, created_at) VALUES (?, 'deck', ?, 'spam', 't')`, w.ann, d.ID)
	w.db.Exec(`INSERT INTO hidden_content (content_kind, content_id, created_at) VALUES ('deck', ?, 't')`, d.ID)
	if err := w.s.Delete(ctx, d.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	w.db.QueryRow(`SELECT (SELECT COUNT(*) FROM reports) + (SELECT COUNT(*) FROM hidden_content) + (SELECT COUNT(*) FROM shared_decks)`).Scan(&n)
	if n != 0 {
		t.Errorf("%d rows left", n)
	}
	if err := w.s.Delete(ctx, d.ID); !errors.Is(err, shareddecks.ErrNotFound) {
		t.Errorf("second delete = %v", err)
	}
}

type fakeResolver map[string]int64

func (f fakeResolver) BestWordReadingID(_ context.Context, _, form, reading string) (int64, error) {
	if id, ok := f[form+"|"+reading]; ok {
		return id, nil
	}
	return 0, lexicon.ErrNotFound
}

func (f fakeResolver) BestCharacterID(_ context.Context, _, form string) (int64, error) {
	if id, ok := f["char:"+form]; ok {
		return id, nil
	}
	return 0, lexicon.ErrNotFound
}

func TestResolveSkipsMissingAndRepeatedEntries(t *testing.T) {
	r := fakeResolver{"猫|ねこ": 1, "ねこ|": 1, "char:狗": 7}
	got, err := shareddecks.Resolve(ctx, r, "ja", []shareddecks.Word{{Written: "猫", Reading: "ねこ"}, {Written: "犬"}, {Written: "ねこ"}, {Written: "狗"}})
	if err != nil {
		t.Fatal(err)
	}
	want := []int64{1, 0, 0, 7}
	for i, g := range got {
		if g.EntryID != want[i] {
			t.Errorf("%d: %+v", i, g)
		}
	}
	if !got[3].Character || got[0].Character {
		t.Error("character flag")
	}
}

func TestSnapshotTakesTheDecksVocabCardsInOrder(t *testing.T) {
	w := newWorld(t)
	put := func(r rows.Row) {
		t.Helper()
		r.M().WorkspaceID = w.annWS
		r.M().UpdatedAt = w.now
		if err := study.Insert(ctx, w.db, w.ann, r); err != nil {
			t.Fatal(err)
		}
	}
	str := func(s string) *string { return &s }
	put(&rows.Deck{ID: "d-1", Name: "Animals", CreatedAt: "2026-12-01T00:00:00Z"})
	put(&rows.Card{ID: "c-vocab-2", Kind: "vocab", EntryID: 2, Written: str("犬"), DeckIDs: []string{"d-1"}, CreatedAt: "2026-12-01T00:00:02Z",
		Extra: json.RawMessage(`{"reading":"いぬ"}`)})
	put(&rows.Card{ID: "c-vocab-1", Kind: "vocab", EntryID: 1, Written: str("猫"), DeckIDs: []string{"general", "d-1"}, CreatedAt: "2026-12-01T00:00:01Z"})
	put(&rows.Card{ID: "c-cloze-1", Kind: "cloze", EntryID: 1, Written: str("猫"), DeckIDs: []string{"d-1"}, CreatedAt: "2026-12-01T00:00:03Z"})
	put(&rows.Card{ID: "c-vocab-3", Kind: "vocab", EntryID: 3, Written: str("鳥"), DeckIDs: []string{"general"}, CreatedAt: "2026-12-01T00:00:04Z"})
	put(&rows.DeckSettingsRow{DeckID: "d-1", CardTypes: []string{"cloze", "reverse"}})
	words, kinds, err := shareddecks.Snapshot(ctx, w.db, w.ann, w.annWS, "d-1")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(words, []shareddecks.Word{{Written: "猫"}, {Written: "犬", Reading: "いぬ"}}) || !slices.Equal(kinds, []string{"reverse", "cloze"}) {
		t.Errorf("words %+v kinds %v", words, kinds)
	}
	if words, _, err := shareddecks.Snapshot(ctx, w.db, w.ann, w.annWS, "general"); err != nil || len(words) != 2 {
		t.Errorf("general %+v %v", words, err)
	}
	if _, _, err := shareddecks.Snapshot(ctx, w.db, w.ann, w.annWS, "d-none"); !errors.Is(err, shareddecks.ErrNoDeck) {
		t.Errorf("unknown deck = %v", err)
	}
	if _, _, err := shareddecks.Snapshot(ctx, w.db, w.ben, w.annWS, "d-1"); !errors.Is(err, shareddecks.ErrNoDeck) {
		t.Errorf("another user's deck = %v", err)
	}
}

// Deleting a group deletes the decks limited to it (never widened); deleting
// the author deletes theirs with their reports; deleting the workspace keeps them.
func TestGroupAccountAndWorkspaceDeletion(t *testing.T) {
	w := newWorld(t)
	open := w.publish(t, "d-open", nil, "猫")
	class := w.publish(t, "d-class", &w.class, "犬")
	w.db.Exec(`INSERT INTO reports (target_id, content_kind, content_id, reason, created_at) VALUES (?, 'deck', ?, 'spam', 't')`, w.ann, class.ID)
	if err := (&groups.Store{DB: w.db}).Delete(ctx, w.root, w.class); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Get(ctx, class.ID); !errors.Is(err, shareddecks.ErrNotFound) {
		t.Errorf("the group's deck = %v", err)
	}
	var reports int
	w.db.QueryRow(`SELECT COUNT(*) FROM reports`).Scan(&reports)
	if reports != 0 {
		t.Errorf("%d reports left", reports)
	}
	p, err := auth.DeletionPreview(ctx, w.db, w.ann)
	if err != nil || p.SharedDecks != 1 {
		t.Fatalf("preview %+v %v", p, err)
	}
	users := auth.NewUsers(w.db)
	if err := users.DeleteUser(ctx, w.root, w.ann, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.Get(ctx, open.ID); !errors.Is(err, shareddecks.ErrNotFound) {
		t.Errorf("the author's deck = %v", err)
	}
}

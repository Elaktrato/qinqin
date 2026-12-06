package ankiimport

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"slices"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/events"
	"qinqin/internal/model"
	"qinqin/internal/study"
	"qinqin/internal/study/rows"
)

// Users alice (1) with workspace 12 and bob (2) with workspace 13.
func writeDB(t *testing.T) *sql.DB {
	t.Helper()
	db := dbtest.Open(t)
	for _, q := range []string{
		`INSERT INTO users (id, username, hash, admin, updated_at) VALUES (1, 'alice', 'h', 1, 't'), (2, 'bob', 'h', 0, 't')`,
		`INSERT INTO workspaces (id, user_id, language, name, settings, updated_at) VALUES (12, 1, 'zh', '', '{}', 't'), (13, 2, 'zh', '', '{}', 't')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func samplePlan(t *testing.T, user, ws int64) (*Plan, Options) {
	t.Helper()
	col := mustRead(t, legacyPackage(t, sampleCollection(), 1))
	o := opts()
	o.UserID, o.WorkspaceID = user, ws
	p, err := Build(context.Background(), col, o, &fakeLexicon{words: map[string]int64{"学习": 101, "水": 102}})
	if err != nil {
		t.Fatal(err)
	}
	// Rows are written at the server's time (last write wins against the
	// learner's own edits).
	o.Now = time.Now().UTC()
	return p, o
}

func liveCard(t *testing.T, db *sql.DB, user, ws int64, id string) *rows.Card {
	t.Helper()
	r, ok, err := study.Get(context.Background(), db, user, ws, rows.Cards, id)
	if err != nil || !ok {
		t.Fatalf("card %s: %v %v", id, ok, err)
	}
	return r.(*rows.Card)
}

func reviewEvents(t *testing.T, db *sql.DB, user int64) []model.StudyEvent {
	t.Helper()
	evs, err := events.Since(context.Background(), db, user, time.Unix(0, 0), nil)
	if err != nil {
		t.Fatal(err)
	}
	return evs
}

func TestWriteImportsDecksCardsAndHistory(t *testing.T) {
	db := writeDB(t)
	p, o := samplePlan(t, 1, 12)
	res, err := Write(context.Background(), db, p, o)
	if err != nil {
		t.Fatal(err)
	}
	want := Result{DecksCreated: 2, CardsCreated: 4, ReviewsAdded: 3, OtherCards: 1, Media: 1}
	if res != want {
		t.Fatalf("result %+v, want %+v", res, want)
	}
	hsk, def := DeckID("Chinese::HSK 1"), DeckID("Default")
	ctx := context.Background()
	if d, ok, _ := study.Get(ctx, db, 1, 12, rows.Decks, hsk); !ok || d.(*rows.Deck).Name != "Chinese::HSK 1" {
		t.Fatalf("deck %v %+v", ok, d)
	}
	s, ok, _ := study.Get(ctx, db, 1, 12, rows.DeckSettings, hsk)
	if !ok || !reflect.DeepEqual(s.(*rows.DeckSettingsRow).CardTypes, []string{"reverse"}) {
		t.Fatalf("settings of the HSK deck: %+v", s)
	}
	if s, ok, _ := study.Get(ctx, db, 1, 12, rows.DeckSettings, def); !ok || !reflect.DeepEqual(s.(*rows.DeckSettingsRow).CardTypes, []string{"cloze"}) {
		t.Fatalf("settings of Default: %+v", s)
	}
	v := liveCard(t, db, 1, 12, "c-vocab-101")
	var extra map[string]any
	json.Unmarshal(v.Extra, &extra)
	if !slices.Equal(v.DeckIDs, []string{hsk}) || *v.Written != "学习" || v.CreatedAt != "2026-01-09T23:06:40.000Z" ||
		!reflect.DeepEqual(extra["tags"], []any{"verb", "hsk1"}) || len(v.SkipKinds) != 0 {
		t.Fatalf("vocab card %+v extra %s", v, v.Extra)
	}
	r := liveCard(t, db, 1, 12, "c-reverse-101")
	if !slices.Equal(r.DeckIDs, []string{hsk}) || !json.Valid(r.Extra) || !reflect.DeepEqual(mustExtra(t, r)["suspended"].(map[string]any)["reason"], "manual") {
		t.Fatalf("reverse card %+v", r)
	}
	// 水's note has no reverse card: its new vocab card skips the kind the deck now has.
	if w := liveCard(t, db, 1, 12, "c-vocab-102"); !slices.Equal(w.SkipKinds, []string{"reverse"}) {
		t.Fatalf("水 %+v", w)
	}
	evs := reviewEvents(t, db, 1)
	if len(evs) != 3 {
		t.Fatalf("%d events", len(evs))
	}
	first := evs[0]
	if first.ID != EventID(1, 12, "g-xuexi", 0, 1768035600000) || first.Type != "review" || first.Device != EventDevice ||
		first.WorkspaceID != 12 || !first.TS.Equal(time.UnixMilli(1768035600000)) ||
		string(first.Payload) != `{"cardId":"c-vocab-101","mode":"vocab","grade":3,"meta":{"durationMs":4000}}` {
		t.Fatalf("event %+v %s", first, first.Payload)
	}
}

func mustExtra(t *testing.T, c *rows.Card) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(c.Extra, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func TestWriteTwiceWritesNothingNew(t *testing.T) {
	db := writeDB(t)
	p, o := samplePlan(t, 1, 12)
	if _, err := Write(context.Background(), db, p, o); err != nil {
		t.Fatal(err)
	}
	var versions int
	db.QueryRow(`SELECT sum(version) FROM study_cards`).Scan(&versions)
	p, o = samplePlan(t, 1, 12)
	o.Now = o.Now.Add(time.Hour)
	res, err := Write(context.Background(), db, p, o)
	if err != nil {
		t.Fatal(err)
	}
	if res.CardsCreated != 0 || res.CardsAlready != 4 || res.DecksCreated != 0 || res.ReviewsAdded != 0 || res.ReviewsKnown != 3 {
		t.Fatalf("second import %+v", res)
	}
	var again int
	db.QueryRow(`SELECT sum(version) FROM study_cards`).Scan(&again)
	if again != versions || len(reviewEvents(t, db, 1)) != 3 {
		t.Fatalf("versions %d -> %d: a re-import rewrote rows", versions, again)
	}
}

func TestWriteJoinsExistingCardsAndKeepsTheirHistory(t *testing.T) {
	db := writeDB(t)
	ctx := context.Background()
	written := "学习"
	own := &rows.Card{ID: "c-vocab-101", Kind: "vocab", EntryID: 101, Written: &written, DeckIDs: []string{"mine"},
		CreatedAt: "2025-01-01T00:00:00.000Z", SkipKinds: []string{}, Extra: json.RawMessage(`{"tags":["own"]}`)}
	own.WorkspaceID = 12
	if _, err := study.Apply(ctx, db, 1, own, time.Now(), false); err != nil {
		t.Fatal(err)
	}
	// The learner's own review in the second of the first Anki review: the same review.
	if _, _, err := events.Append(ctx, db, []model.StudyEvent{{ID: "01KEKJ4HM0AAAAAAAAAAAAAAAA", UserID: 1, WorkspaceID: 12, Device: "web",
		TS: time.UnixMilli(1768035600000), Type: "review", Payload: json.RawMessage(`{"cardId":"c-vocab-101","mode":"vocab","grade":3}`)}}); err != nil {
		t.Fatal(err)
	}
	// A deleted 水 card comes back with its id.
	gone := &rows.Card{ID: "c-vocab-102", Kind: "vocab", EntryID: 102, DeckIDs: []string{}, CreatedAt: "2025-01-01T00:00:00.000Z",
		SkipKinds: []string{}, Extra: json.RawMessage(`{}`)}
	gone.WorkspaceID = 12
	study.Apply(ctx, db, 1, gone, time.Now().Add(-time.Hour), false)
	study.Apply(ctx, db, 1, gone, time.Now().Add(-time.Minute), true)

	p, o := samplePlan(t, 1, 12)
	res, err := Write(ctx, db, p, o)
	if err != nil {
		t.Fatal(err)
	}
	if res.CardsJoined != 1 || res.CardsCreated != 3 || res.ReviewsAdded != 2 || res.ReviewsKnown != 1 {
		t.Fatalf("result %+v", res)
	}
	v := liveCard(t, db, 1, 12, "c-vocab-101")
	if !slices.Equal(v.DeckIDs, []string{"mine", DeckID("Chinese::HSK 1")}) || string(v.Extra) != `{"tags":["own"]}` || v.CreatedAt != "2025-01-01T00:00:00.000Z" {
		t.Fatalf("joined card %+v %s: only the deck changes", v, v.Extra)
	}
	liveCard(t, db, 1, 12, "c-vocab-102")
}

func TestWriteIntoOneDeckAndOnlyForItsUser(t *testing.T) {
	db := writeDB(t)
	p, o := samplePlan(t, 1, 12)
	o.Deck = GeneralDeckID
	p, err := Build(context.Background(), mustRead(t, legacyPackage(t, sampleCollection(), 0)), o, &fakeLexicon{words: map[string]int64{"学习": 101, "水": 102}})
	if err != nil {
		t.Fatal(err)
	}
	o.Now = time.Now().UTC()
	res, err := Write(context.Background(), db, p, o)
	if err != nil || res.DecksCreated != 0 || res.CardsCreated != 4 {
		t.Fatalf("%+v %v", res, err)
	}
	if v := liveCard(t, db, 1, 12, "c-vocab-101"); !slices.Equal(v.DeckIDs, []string{GeneralDeckID}) {
		t.Fatalf("card %+v", v)
	}
	s, ok, _ := study.Get(context.Background(), db, 1, 12, rows.DeckSettings, GeneralDeckID)
	if !ok || !reflect.DeepEqual(s.(*rows.DeckSettingsRow).CardTypes, []string{"reverse", "cloze"}) {
		t.Fatalf("general settings %+v", s)
	}
	// Bob imports the same file: his own rows and events, alice's untouched.
	pb, ob := samplePlan(t, 2, 13)
	rb, err := Write(context.Background(), db, pb, ob)
	if err != nil || rb.CardsCreated != 4 || rb.ReviewsAdded != 3 {
		t.Fatalf("bob %+v %v", rb, err)
	}
	if len(reviewEvents(t, db, 1)) != 3 || len(reviewEvents(t, db, 2)) != 3 {
		t.Fatal("each user has their own events")
	}
	cards, _ := study.ListCards(context.Background(), db, 1, 12)
	if len(cards) != 4 {
		t.Fatalf("alice has %d cards", len(cards))
	}
	if reviewEvents(t, db, 1)[0].ID == reviewEvents(t, db, 2)[0].ID {
		t.Fatal("event ids are per user")
	}
}

func TestWriteLeavesAnUnreadableRowAlone(t *testing.T) {
	db := writeDB(t)
	// A stored card this version cannot read (a deck id that is no string).
	if _, err := db.Exec(`INSERT INTO study_cards (user_id, workspace_id, id, kind, entry_id, deck_ids, created_at, skip_kinds, extra, version, updated_at, modified_at)
		VALUES (1, 12, 'c-cloze-101', 'cloze', 101, '[1]', 'x', '[]', '{}', 1, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	p, o := samplePlan(t, 1, 12)
	res, err := Write(context.Background(), db, p, o)
	if err != nil {
		t.Fatal(err)
	}
	if res.CardsUnreadable != 1 || res.CardsCreated != 3 {
		t.Fatalf("result %+v", res)
	}
	var decks string
	db.QueryRow(`SELECT deck_ids FROM study_cards WHERE id = 'c-cloze-101'`).Scan(&decks)
	if decks != "[1]" {
		t.Fatalf("deck ids %q: the unreadable row was overwritten", decks)
	}
}

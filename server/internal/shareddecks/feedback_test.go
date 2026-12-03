package shareddecks_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/groups"
	"qinqin/internal/shareddecks"
)

// Ratings and comments (#336): only importers rate and comment, one rating
// per person, the author replies, sorting, hiding and deletion.

func TestOnlyImportersRateOncePerPerson(t *testing.T) {
	w := newWorld(t)
	d := w.publish(t, "d-1", nil, "猫")
	if _, err := w.s.Rate(ctx, d, w.ben, 4); !errors.Is(err, shareddecks.ErrNotImported) {
		t.Fatalf("rating before an import = %v", err)
	}
	if err := w.s.RecordImport(ctx, d.ID, w.ben); err != nil {
		t.Fatal(err)
	}
	if err := w.s.RecordImport(ctx, d.ID, w.ben); err != nil { // a second import counts once
		t.Fatal(err)
	}
	for _, bad := range []int{0, 6, -1} {
		if _, err := w.s.Rate(ctx, d, w.ben, bad); !errors.Is(err, shareddecks.ErrInput) {
			t.Errorf("stars %d = %v", bad, err)
		}
	}
	if _, err := w.s.Rate(ctx, d, w.ben, 2); err != nil {
		t.Fatal(err)
	}
	r, err := w.s.Rate(ctx, d, w.ben, 5) // replaces, never a second rating
	if err != nil || r.Count != 1 || r.Average != 5 {
		t.Fatalf("rating %+v %v", r, err)
	}
	w.s.RecordImport(ctx, d.ID, w.cat)
	if r, _ = w.s.Rate(ctx, d, w.cat, 2); r.Count != 2 || r.Average != 3.5 {
		t.Errorf("two ratings %+v", r)
	}
	// The author imports their own deck but never rates it.
	w.s.RecordImport(ctx, d.ID, w.ann)
	if _, err := w.s.Rate(ctx, d, w.ann, 5); !errors.Is(err, shareddecks.ErrInput) {
		t.Errorf("the author's own rating = %v", err)
	}
	got, _ := w.s.Get(ctx, d.ID)
	if got.RatingCount != 2 || got.RatingAverage != 3.5 || got.Imports != 3 {
		t.Errorf("deck %+v", got)
	}
	stars, imported, err := w.s.Standing(ctx, d.ID, w.ben)
	if err != nil || stars != 5 || !imported {
		t.Errorf("ben's standing %d %v %v", stars, imported, err)
	}
	if r, err = w.s.Unrate(ctx, d.ID, w.ben); err != nil || r.Count != 1 || r.Average != 2 {
		t.Errorf("after removing %+v %v", r, err)
	}
	if stars, _, _ = w.s.Standing(ctx, d.ID, w.ben); stars != 0 {
		t.Errorf("ben's stars after removing %d", stars)
	}
}

func TestSortByRatingImportsOrNewest(t *testing.T) {
	w := newWorld(t)
	a := w.publish(t, "d-a", nil, "猫")
	w.now = w.now.Add(time.Minute)
	b := w.publish(t, "d-b", nil, "犬")
	w.now = w.now.Add(time.Minute)
	c := w.publish(t, "d-c", nil, "魚")
	// a: one 4 from ben (1 import); b: 5 and 3 (avg 4, 2 ratings, 2 imports); c: nothing.
	for _, x := range []struct {
		deck  shareddecks.Deck
		user  int64
		stars int
	}{{a, w.ben, 4}, {b, w.ben, 5}, {b, w.cat, 3}} {
		w.s.RecordImport(ctx, x.deck.ID, x.user)
		if _, err := w.s.Rate(ctx, x.deck, x.user, x.stars); err != nil {
			t.Fatal(err)
		}
	}
	for sort, want := range map[string][]int64{
		"":        {c.ID, b.ID, a.ID},
		"newest":  {c.ID, b.ID, a.ID},
		"rating":  {b.ID, a.ID, c.ID}, // same average: more ratings first; unrated last
		"imports": {b.ID, a.ID, c.ID},
	} {
		got, err := w.s.List(ctx, w.root, shareddecks.ListQuery{Sort: sort})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(ids(got), want) {
			t.Errorf("sort %q = %v, want %v", sort, ids(got), want)
		}
	}
	if !shareddecks.ValidSort("rating") || shareddecks.ValidSort("stars") {
		t.Error("ValidSort")
	}
}

func TestCommentsRepliesEditsAndHiding(t *testing.T) {
	w := newWorld(t)
	d := w.publish(t, "d-1", nil, "猫")
	if _, err := w.s.AddComment(ctx, d, w.ben, "Nice", nil); !errors.Is(err, shareddecks.ErrNotImported) {
		t.Fatalf("a comment before an import = %v", err)
	}
	w.s.RecordImport(ctx, d.ID, w.ben)
	w.s.RecordImport(ctx, d.ID, w.cat)
	for _, bad := range []string{"", "  ", strings.Repeat("あ", shareddecks.MaxCommentRunes+1), "a\x00b"} {
		if _, err := w.s.AddComment(ctx, d, w.ben, bad, nil); !errors.Is(err, shareddecks.ErrInput) {
			t.Errorf("text %q = %v", bad, err)
		}
	}
	first, err := w.s.AddComment(ctx, d, w.ben, " Nice\ndeck ", nil)
	if err != nil || first.Text != "Nice\ndeck" {
		t.Fatalf("comment %+v %v", first, err)
	}
	w.now = w.now.Add(time.Minute)
	second, _ := w.s.AddComment(ctx, d, w.cat, "Typo in 猫", nil)
	// Only the deck's author replies, and only to a comment (one level).
	if _, err := w.s.AddComment(ctx, d, w.cat, "me too", &first.ID); !errors.Is(err, shareddecks.ErrInput) {
		t.Errorf("a reply by someone else = %v", err)
	}
	reply, err := w.s.AddComment(ctx, d, w.ann, "Thanks!", &first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.s.AddComment(ctx, d, w.ann, "again", &reply.ID); !errors.Is(err, shareddecks.ErrInput) {
		t.Errorf("a reply to a reply = %v", err)
	}
	// The author writes replies only.
	if _, err := w.s.AddComment(ctx, d, w.ann, "top", nil); !errors.Is(err, shareddecks.ErrInput) {
		t.Errorf("the author's own top-level comment = %v", err)
	}
	other := w.publish(t, "d-2", nil, "犬")
	if _, err := w.s.AddComment(ctx, other, w.ann, "wrong deck", &first.ID); !errors.Is(err, shareddecks.ErrNotFound) {
		t.Errorf("a reply across decks = %v", err)
	}

	list, err := w.s.Comments(ctx, d.ID, w.ben, nil)
	if err != nil || len(list) != 2 || list[0].ID != second.ID || list[1].ID != first.ID || len(list[1].Replies) != 1 || list[1].Replies[0].ID != reply.ID {
		t.Fatalf("list %+v %v", list, err)
	}
	// Edits and removal: the writer's only.
	if _, err := w.s.EditComment(ctx, d.ID, w.cat, first.ID, "hijack"); !errors.Is(err, shareddecks.ErrNotFound) {
		t.Errorf("someone else's edit = %v", err)
	}
	if c, err := w.s.EditComment(ctx, d.ID, w.ben, first.ID, "Very nice"); err != nil || c.Text != "Very nice" {
		t.Errorf("edit %+v %v", c, err)
	}
	if err := w.s.DeleteComment(ctx, d.ID, w.ann, first.ID); !errors.Is(err, shareddecks.ErrNotFound) {
		t.Errorf("the deck author deletes a comment = %v", err)
	}
	// A block leaves the person out (and the replies under their comment).
	list, _ = w.s.Comments(ctx, d.ID, w.cat, func(u int64) bool { return u == w.ben })
	if len(list) != 1 || list[0].ID != second.ID {
		t.Errorf("without ben %+v", list)
	}
	// A moderator's hide: gone for everyone but its writer.
	w.db.Exec(`INSERT INTO hidden_content (content_kind, content_id, created_at) VALUES ('deckComment', ?, 't')`, second.ID)
	if list, _ = w.s.Comments(ctx, d.ID, w.ben, nil); len(list) != 1 {
		t.Errorf("ben sees a hidden comment %+v", list)
	}
	if list, _ = w.s.Comments(ctx, d.ID, w.cat, nil); len(list) != 2 || !list[0].Hidden {
		t.Errorf("cat's own hidden comment %+v", list)
	}
	// The content kind: the writer is the subject, the deck's group moderates.
	c, err := shareddecks.LookupComment(ctx, w.db, w.ben, first.ID)
	if err != nil || c.Owner != w.ben || !c.Visible || c.GroupID != nil {
		t.Errorf("lookup %+v %v", c, err)
	}
	if c, _ := shareddecks.LookupComment(ctx, w.db, w.ben, second.ID); c.Visible {
		t.Error("a hidden comment is visible to a reporter")
	}
	// Removing a comment removes its replies and their reports.
	w.db.Exec(`INSERT INTO reports (target_id, content_kind, content_id, reason, created_at) VALUES (?, 'deckComment', ?, 'spam', 't')`, w.ann, reply.ID)
	if err := w.s.DeleteComment(ctx, d.ID, w.ben, first.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	w.db.QueryRow(`SELECT (SELECT COUNT(*) FROM shared_deck_comments WHERE deck_id = ?) + (SELECT COUNT(*) FROM reports)`, d.ID).Scan(&n)
	if n != 1 {
		t.Errorf("%d rows left, want cat's comment only", n)
	}
}

func TestDeletingADeckOrAPersonRemovesTheirFeedback(t *testing.T) {
	w := newWorld(t)
	open := w.publish(t, "d-open", nil, "猫")
	class := w.publish(t, "d-class", &w.class, "犬")
	gone := w.publish(t, "d-gone", nil, "魚")
	for _, d := range []shareddecks.Deck{open, class, gone} {
		w.s.RecordImport(ctx, d.ID, w.ben)
		w.s.Rate(ctx, d, w.ben, 3)
		c, err := w.s.AddComment(ctx, d, w.ben, "hi", nil)
		if err != nil {
			t.Fatal(err)
		}
		w.s.AddComment(ctx, d, w.ann, "thanks", &c.ID)
		w.db.Exec(`INSERT INTO reports (target_id, content_kind, content_id, reason, created_at) VALUES (?, 'deckComment', ?, 'spam', 't')`, w.ben, c.ID)
	}
	count := func(deck int64) int {
		var n int
		w.db.QueryRow(`SELECT (SELECT COUNT(*) FROM shared_deck_imports WHERE deck_id = ?1) + (SELECT COUNT(*) FROM shared_deck_ratings WHERE deck_id = ?1)
			+ (SELECT COUNT(*) FROM shared_deck_comments WHERE deck_id = ?1)`, deck).Scan(&n)
		return n
	}
	if err := w.s.Delete(ctx, gone.ID); err != nil {
		t.Fatal(err)
	}
	if n := count(gone.ID); n != 0 {
		t.Errorf("unpublish left %d rows", n)
	}
	if err := (&groups.Store{DB: w.db}).Delete(ctx, w.root, w.class); err != nil {
		t.Fatal(err)
	}
	if n := count(class.ID); n != 0 {
		t.Errorf("group delete left %d rows", n)
	}
	p, err := auth.DeletionPreview(ctx, w.db, w.ben)
	if err != nil || p.DeckComments != 1 {
		t.Fatalf("preview %+v %v", p, err)
	}
	if err := auth.NewUsers(w.db).DeleteUser(ctx, w.root, w.ben, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	if n := count(open.ID); n != 0 {
		t.Errorf("ben's account delete left %d rows (with ann's reply)", n)
	}
	var reports int
	w.db.QueryRow(`SELECT COUNT(*) FROM reports WHERE content_kind = 'deckComment'`).Scan(&reports)
	if reports != 0 {
		t.Errorf("%d comment reports left", reports)
	}
}

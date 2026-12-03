package journal

import (
	"context"
	"reflect"
	"testing"

	"qinqin/internal/dbtest"
)

// #375: GrammarMistakes reads the grammar mistakes of the current reviews of
// one workspace of one user, newest entries first; it follows an entry
// delete, a new review and a "not a mistake" mark, and reads nobody else's.
func TestGrammarMistakesFollowTheJournal(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ctx := context.Background()
	alice, bob := dbtest.User(t, sqlDB, "alice"), dbtest.User(t, sqlDB, "bob")
	ws, ws2 := dbtest.Workspace(t, sqlDB, alice, "ja"), dbtest.Workspace(t, sqlDB, alice, "zh")
	bobWS := dbtest.Workspace(t, sqlDB, bob, "ja")

	review := func(entry, at string, anns ...Annotation) Review {
		return Review{EntryID: entry, TextHash: "h", Annotations: anns, Model: "m", CreatedAt: at}
	}
	tame := Annotation{ID: "a1", Quote: "行くの", Correction: "行くために", Category: "grammar", Kind: "mistake"}
	style := Annotation{ID: "a2", Quote: "行く", Correction: "参る", Category: "style", Kind: "suggestion"}
	teiru := Annotation{ID: "a1", Quote: "見る", Correction: "見ている", Category: "Grammar", Kind: "mistake"}
	for _, w := range []struct {
		user, ws  int64
		id, date  string
		title     string
		anns      []Annotation
		noReview  bool
		reviewTag string
	}{
		{user: alice, ws: ws, id: "E1", date: "2026-11-20", title: "Old", anns: []Annotation{tame, style}},
		{user: alice, ws: ws, id: "E2", date: "2026-11-25", title: "New", anns: []Annotation{teiru}},
		{user: alice, ws: ws, id: "E3", date: "2026-11-26", title: "Unreviewed", noReview: true},
		{user: alice, ws: ws2, id: "E4", date: "2026-11-27", title: "Other workspace", anns: []Annotation{tame}},
		{user: bob, ws: bobWS, id: "E1", date: "2026-11-28", title: "Bob's", anns: []Annotation{tame}},
	} {
		if _, err := PutEntry(ctx, sqlDB, w.user, w.ws, Entry{ID: w.id, Date: w.date, Title: w.title, Text: "見る。行くの。", Source: "typed"}); err != nil {
			t.Fatal(err)
		}
		if !w.noReview {
			if err := PutReview(ctx, sqlDB, w.user, w.ws, review(w.id, "2026-11-29T00:00:00Z", w.anns...)); err != nil {
				t.Fatal(err)
			}
		}
	}

	got, err := GrammarMistakes(ctx, sqlDB, alice, ws)
	if err != nil {
		t.Fatal(err)
	}
	want := []GrammarMistake{
		{EntryID: "E2", Date: "2026-11-25", Title: "New", AnnotationID: "a1", Quote: "見る", Correction: "見ている"},
		{EntryID: "E1", Date: "2026-11-20", Title: "Old", AnnotationID: "a1", Quote: "行くの", Correction: "行くために"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("alice = %+v, want %+v", got, want)
	}
	if got, _ := GrammarMistakes(ctx, sqlDB, bob, ws); len(got) != 0 {
		t.Errorf("bob reads alice's workspace: %+v", got)
	}
	if got, _ := GrammarMistakes(ctx, sqlDB, bob, bobWS); len(got) != 1 || got[0].Title != "Bob's" {
		t.Errorf("bob = %+v", got)
	}

	// A "not a mistake" mark takes the correction out; clearing it brings it back.
	if _, err := SetNotMistake(ctx, sqlDB, alice, ws, SourceEntry, "E2", "a1", true); err != nil {
		t.Fatal(err)
	}
	if got, _ := GrammarMistakes(ctx, sqlDB, alice, ws); len(got) != 1 || got[0].EntryID != "E1" {
		t.Errorf("after the mark = %+v", got)
	}
	// A new review replaces the corrections (and the marks of the old one).
	if err := PutReview(ctx, sqlDB, alice, ws, review("E2", "2026-11-30T00:00:00Z", teiru)); err != nil {
		t.Fatal(err)
	}
	if got, _ := GrammarMistakes(ctx, sqlDB, alice, ws); len(got) != 2 {
		t.Errorf("a new review's corrections = %+v", got)
	}
	if err := PutReview(ctx, sqlDB, alice, ws, review("E2", "2026-11-30T01:00:00Z", style)); err != nil {
		t.Fatal(err)
	}
	if got, _ := GrammarMistakes(ctx, sqlDB, alice, ws); len(got) != 1 || got[0].EntryID != "E1" {
		t.Errorf("a review without the correction = %+v", got)
	}
	// Deleting the entry takes its corrections.
	if err := DeleteEntry(ctx, sqlDB, alice, ws, "E1"); err != nil {
		t.Fatal(err)
	}
	if got, err := GrammarMistakes(ctx, sqlDB, alice, ws); err != nil || got == nil || len(got) != 0 {
		t.Errorf("after the delete = %#v, %v (want an empty list)", got, err)
	}
}

package library_test

import (
	"context"
	"testing"
)

// #324: a book's title and author never carry bidi overrides or isolates,
// whatever parser produced them (an epub's metadata, a source's catalogue,
// a file name): the store drops them.
func TestCreateDropsBidiControlsFromTitleAndAuthor(t *testing.T) {
	f := setup(t)
	b := book(f.a, f.wa, "bidi")
	b.Title, b.Author = "evil\u202etxt.exe", "\u2067someone\u2069"
	got, err := f.Store.Create(context.Background(), b, chapters())
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "eviltxt.exe" || got.Author != "someone" {
		t.Fatalf("stored %q by %q", got.Title, got.Author)
	}
}

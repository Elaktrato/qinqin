package library_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"qinqin/internal/library"
)

// TestDerivedFileRoundTrip: a book's derived file (#183, the read-next tally) is written and read beside its
// content; another user's book or a missing one has none; an unknown kind is refused.
func TestDerivedFileRoundTrip(t *testing.T) {
	f := setup(t)
	s := f.Store
	ctx := context.Background()
	bk, err := s.Create(ctx, book(f.a, f.wa, "d1"), chapters())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReadDerived(f.a, bk.ID, library.DerivedTally); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("before a write: %v, want os.ErrNotExist", err)
	}
	if err := s.WriteDerived(f.a, bk.ID, library.DerivedTally, []byte(`{"x":1}`)); err != nil {
		t.Fatal(err)
	}
	got, err := s.ReadDerived(f.a, bk.ID, library.DerivedTally)
	if err != nil || string(got) != `{"x":1}` {
		t.Fatalf("read %q %v", got, err)
	}
	if _, err := s.ReadDerived(f.b, bk.ID, library.DerivedTally); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("another user's: %v, want os.ErrNotExist", err)
	}
	if err := s.WriteDerived(f.a, bk.ID, "../x", []byte(`{}`)); err == nil {
		t.Fatal("a kind with a path was accepted")
	}
}

// TestDeleteRemovesDerivedFiles: deleting a book, or a workspace's books, removes their derived files too.
func TestDeleteRemovesDerivedFiles(t *testing.T) {
	f := setup(t)
	s := f.Store
	ctx := context.Background()
	one, _ := s.Create(ctx, book(f.a, f.wa, "d1"), chapters())
	two, _ := s.Create(ctx, book(f.a, f.wa, "d2"), chapters())
	for _, id := range []int64{one.ID, two.ID} {
		if err := s.WriteDerived(f.a, id, library.DerivedTally, []byte(`{}`)); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Delete(ctx, f.a, one.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ReadDerived(f.a, one.ID, library.DerivedTally); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("after the book delete: %v", err)
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := library.DeleteWorkspaceBooks(ctx, tx, f.a, f.wa)
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	if err := s.RemoveContent(f.a, ids); err != nil {
		t.Fatal(err)
	}
	if n := countFiles(t, s.Dir); n != 0 {
		t.Fatalf("files remain: %d", n)
	}
}

// TestWriteDerivedAfterDeleteWritesNothing: a read-next count that loaded a book before its delete and writes the
// tally after it leaves no orphan file (ids are never reused, so no later delete would remove it).
func TestWriteDerivedAfterDeleteWritesNothing(t *testing.T) {
	f := setup(t)
	s := f.Store
	ctx := context.Background()
	bk, err := s.Create(ctx, book(f.a, f.wa, "d1"), chapters())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, f.a, bk.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.WriteDerived(f.a, bk.ID, library.DerivedTally, []byte(`{}`)); !errors.Is(err, library.ErrNotFound) {
		t.Fatalf("write after the delete: %v, want ErrNotFound", err)
	}
	if n := countFiles(t, s.Dir); n != 0 {
		t.Fatalf("files remain: %d", n)
	}
}

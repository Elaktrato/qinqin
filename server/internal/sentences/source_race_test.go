package sentences_test

import (
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/sentences"
)

// addBook stores a book of userID with id.
func addBook(t *testing.T, e examplesEnv, userID, id int64) {
	t.Helper()
	var ws int64
	if err := e.db.QueryRow(`SELECT id FROM workspaces WHERE user_id = ? AND language = 'zh' AND name = ''`, userID).Scan(&ws); err != nil {
		ws = dbtest.Workspace(t, e.db, userID, "zh")
	}
	if _, err := e.db.Exec(`INSERT INTO library_books (id, user_id, workspace_id, language, title, chapter_count, created_at)
		VALUES (?, ?, ?, 'zh', 'Book', 3, '2026-11-01T00:00:00Z')`, id, userID, ws); err != nil {
		t.Fatal(err)
	}
}

// A book deleted between the handler's check and the write (or one that is
// not the caller's) never stays on the sentence: the source keeps its title
// and place without the book, as a detach leaves it (#280).
func TestSourceOfABookGoneBeforeTheWriteIsDetached(t *testing.T) {
	e := newExamplesEnv(t)
	addBook(t, e, e.bob, 9) // Bob's book: never Alice's source
	for _, bookID := range []int64{7, 9} {
		src := sentences.BookSource(sentences.SourceRequest{BookID: bookID, Chapter: 1, Paragraph: 2, Start: 3, End: 5}, "Gone")
		m := sentencesModel("书" + string(rune('0'+bookID)) + "。")
		m.Source = &src
		id, err := sentences.AddUser(e.ctx, e.db, e.alice, e.xuexi, m)
		if err != nil {
			t.Fatal(err)
		}
		got, err := sentences.Get(e.ctx, e.db, id, e.alice)
		if err != nil {
			t.Fatal(err)
		}
		if got.Source == nil || got.Source.BookID != nil || got.Source.Title != "Gone" || got.Source.Chapter != 1 {
			t.Fatalf("book %d: AddUser stored source %+v, want the title and place without the book", bookID, got.Source)
		}

		plain, err := sentences.AddUser(e.ctx, e.db, e.alice, e.xuexi, sentencesModel("无"+string(rune('0'+bookID))+"。"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := sentences.AdoptSource(e.ctx, e.db, e.alice, plain, src); err != nil {
			t.Fatal(err)
		}
		got, err = sentences.Get(e.ctx, e.db, plain, e.alice)
		if err != nil {
			t.Fatal(err)
		}
		if got.Source == nil || got.Source.BookID != nil || got.Source.Title != "Gone" {
			t.Fatalf("book %d: AdoptSource stored source %+v, want the title and place without the book", bookID, got.Source)
		}
	}
	// The caller's own live book is kept.
	addBook(t, e, e.alice, 5)
	src := sentences.BookSource(sentences.SourceRequest{BookID: 5, Chapter: 0, Paragraph: 0, Start: 0, End: 1}, "Mine")
	m := sentencesModel("我的书。")
	m.Source = &src
	id, err := sentences.AddUser(e.ctx, e.db, e.alice, e.xuexi, m)
	if err != nil {
		t.Fatal(err)
	}
	got, err := sentences.Get(e.ctx, e.db, id, e.alice)
	if err != nil {
		t.Fatal(err)
	}
	if got.Source == nil || got.Source.BookID == nil || *got.Source.BookID != 5 {
		t.Fatalf("own book: source %+v", got.Source)
	}
}

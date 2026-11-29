package backup

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A saved sentence's source (#280) goes into the backup with the book's
// archive id, and a restore points it at the restored book's new id.
func TestRestoreMapsTheSentenceSourceToTheRestoredBook(t *testing.T) {
	a, err := Open(writeZip(t, sampleFiles(t), zopts{}))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	tg, _ := sampleTarget(t)
	if _, _, err := Restore(context.Background(), deps(tg.baseWorld), tg.UID, 0, a, Options{}); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	var book int64
	if err := tg.DB.QueryRow(`SELECT id FROM library_books WHERE user_id = ? AND title = 'Sample book'`, tg.UID).Scan(&book); err != nil {
		t.Fatal(err)
	}
	var kind, title string
	var srcBook sql.NullInt64
	var chapter, paragraph, start, end int
	if err := tg.DB.QueryRow(`SELECT source_kind, source_book_id, source_title, source_chapter, source_paragraph, source_start, source_end
		FROM sentences WHERE user_id = ? AND hanzi = '你好，世界。' AND deleted_at IS NULL`, tg.UID).
		Scan(&kind, &srcBook, &title, &chapter, &paragraph, &start, &end); err != nil {
		t.Fatal(err)
	}
	if kind != "book" || !srcBook.Valid || srcBook.Int64 != book || title != "Sample book" || chapter != 0 || paragraph != 0 || start != 0 || end != 2 {
		t.Fatalf("restored source = %s %v %q %d %d %d %d, want book %d", kind, srcBook, title, chapter, paragraph, start, end, book)
	}

	// The export writes it back with the book's id; a sentence without a
	// book (deleted) keeps its title without one.
	if _, err := tg.DB.Exec(`INSERT INTO sentences (entry_id, source_pack, user_id, hanzi, pinyin, translation, updated_at,
		source_kind, source_book_id, source_title, source_chapter, source_paragraph, source_start, source_end)
		SELECT entry_id, '', user_id, '再见。', '', '', updated_at, 'book', NULL, 'Gone', 1, 2, 3, 4 FROM sentences
		WHERE user_id = ? AND hanzi = '你好，世界。'`, tg.UID); err != nil {
		t.Fatal(err)
	}
	data, _ := exportBytes(t, tg.baseWorld, tg.UID)
	files := mustUnzip(t, data)
	got := string(files[PartName(NameSentences, 1)])
	for _, want := range []string{
		`"source":{"kind":"book","bookId":` + itoa(int(book)) + `,"title":"Sample book","chapter":0,"paragraph":0,"start":0,"end":2}`,
		`"source":{"kind":"book","bookId":null,"title":"Gone","chapter":1,"paragraph":2,"start":3,"end":4}`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("export lacks %s:\n%s", want, got)
		}
	}
}

// A sentence that names a book the user no longer has (a row written
// before the book check moved into the write) is exported without the book,
// so the archive still opens: a dangling id would make Open refuse it all.
func TestExportLeavesOutASourceBookThatIsGone(t *testing.T) {
	a, err := Open(writeZip(t, sampleFiles(t), zopts{}))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	tg, _ := sampleTarget(t)
	if _, _, err := Restore(context.Background(), deps(tg.baseWorld), tg.UID, 0, a, Options{}); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if _, err := tg.DB.Exec(`INSERT INTO sentences (entry_id, source_pack, user_id, hanzi, pinyin, translation, updated_at,
		source_kind, source_book_id, source_title, source_chapter, source_paragraph, source_start, source_end)
		SELECT entry_id, '', user_id, '再见。', '', '', updated_at, 'book', 999999, 'Gone', 1, 2, 3, 4 FROM sentences
		WHERE user_id = ? AND hanzi = '你好，世界。'`, tg.UID); err != nil {
		t.Fatal(err)
	}
	data, _ := exportBytes(t, tg.baseWorld, tg.UID)
	if !strings.Contains(string(mustUnzip(t, data)[PartName(NameSentences, 1)]),
		`"source":{"kind":"book","bookId":null,"title":"Gone","chapter":1,"paragraph":2,"start":3,"end":4}`) {
		t.Fatal("the export kept the gone book's id")
	}
	p := filepath.Join(t.TempDir(), "gone.zip")
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	back, err := Open(p)
	if err != nil {
		t.Fatalf("the export does not open: %v", err)
	}
	back.Close()
}

// An own sentence's AI translation mark (#184) goes into the backup and a
// restore keeps it; a typed translation has none.
func TestRestoreKeepsTheTranslationMark(t *testing.T) {
	a, err := Open(writeZip(t, sampleFiles(t), zopts{}))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	tg, _ := sampleTarget(t)
	if _, _, err := Restore(context.Background(), deps(tg.baseWorld), tg.UID, 0, a, Options{}); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	var provider, model string
	if err := tg.DB.QueryRow(`SELECT translation_ai_provider, translation_ai_model FROM sentences
		WHERE user_id = ? AND hanzi = '你好，世界。' AND deleted_at IS NULL`, tg.UID).Scan(&provider, &model); err != nil {
		t.Fatal(err)
	}
	if provider != "anthropic" || model != "claude-sample" {
		t.Fatalf("restored mark = %q %q", provider, model)
	}
	if _, err := tg.DB.Exec(`INSERT INTO sentences (entry_id, source_pack, user_id, hanzi, pinyin, translation, updated_at)
		SELECT entry_id, '', user_id, '谢谢。', '', 'Thanks.', updated_at FROM sentences
		WHERE user_id = ? AND hanzi = '你好，世界。'`, tg.UID); err != nil {
		t.Fatal(err)
	}
	data, _ := exportBytes(t, tg.baseWorld, tg.UID)
	got := string(mustUnzip(t, data)[PartName(NameSentences, 1)])
	if !strings.Contains(got, `"translationAi":{"provider":"anthropic","model":"claude-sample"}`) {
		t.Errorf("export lacks the mark:\n%s", got)
	}
	for _, line := range strings.Split(strings.TrimSpace(got), "\n") {
		if strings.Contains(line, "谢谢") && strings.Contains(line, "translationAi") {
			t.Errorf("a typed translation carries a mark: %s", line)
		}
	}
}

// A restore removes the replaced books' derived files (the read-next tally,
// library/derived.go) with their content: no later delete names those ids.
func TestRestoreRemovesTheReplacedBooksDerivedFiles(t *testing.T) {
	tg, _ := sampleTarget(t)
	restore := func() {
		t.Helper()
		a, err := Open(writeZip(t, sampleFiles(t), zopts{}))
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		if _, _, err := Restore(context.Background(), deps(tg.baseWorld), tg.UID, 0, a, Options{}); err != nil {
			t.Fatalf("Restore: %v", err)
		}
	}
	restore()
	var book int64
	if err := tg.DB.QueryRow(`SELECT id FROM library_books WHERE user_id = ?`, tg.UID).Scan(&book); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(tg.Data, "books", itoa(int(tg.UID)))
	tally := filepath.Join(dir, itoa(int(book))+".tally.json")
	if err := os.WriteFile(tally, []byte(`{}`), 0o644); err != nil {
		t.Fatal(err)
	}
	restore()
	if _, err := os.Stat(filepath.Join(dir, itoa(int(book))+".json")); !os.IsNotExist(err) {
		t.Fatalf("the replaced book's content stayed: %v", err)
	}
	if _, err := os.Stat(tally); !os.IsNotExist(err) {
		t.Fatalf("the replaced book's tally stayed: %v", err)
	}
}

package search_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/search"
)

const stamp = "2026-12-01T10:00:00Z"

type fixture struct {
	db    *sql.DB
	books string
	ix    search.Indexer
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	sqlDB := dbtest.Open(t)
	books := t.TempDir()
	return fixture{db: sqlDB, books: books, ix: search.Indexer{DB: sqlDB, BooksDir: books}}
}

func (f fixture) exec(t *testing.T, q string, args ...any) {
	t.Helper()
	if _, err := f.db.Exec(q, args...); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

func (f fixture) journal(t *testing.T, user, ws int64, id, title, text string) {
	t.Helper()
	f.exec(t, `INSERT INTO journal_entries (user_id, workspace_id, id, date, title, text, source, created_at, updated_at)
		VALUES (?, ?, ?, '2026-11-30', ?, ?, 'typed', ?, ?)
		ON CONFLICT (user_id, workspace_id, id) DO UPDATE SET title = excluded.title, text = excluded.text`,
		user, ws, id, title, text, stamp, stamp)
}

// book inserts a library book with its content file and returns its id.
func (f fixture) book(t *testing.T, user, ws int64, language, title string, chapters any) int64 {
	t.Helper()
	res, err := f.db.Exec(`INSERT INTO library_books (user_id, workspace_id, language, title, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?)`, user, ws, language, title, stamp, stamp)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	raw, _ := json.Marshal(chapters)
	dir := filepath.Join(f.books, strconv.FormatInt(user, 10))
	os.MkdirAll(dir, 0o700)
	if err := os.WriteFile(filepath.Join(dir, strconv.FormatInt(id, 10)+".json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	return id
}

func (f fixture) note(t *testing.T, user, ws, entry int64, text string) {
	t.Helper()
	data, _ := json.Marshal(map[string]any{"version": 1, "entryId": entry, "text": text})
	f.exec(t, `INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at)
		VALUES (?, ?, ?, ?, 1, ?, ?)
		ON CONFLICT (user_id, IFNULL(workspace_id, 0), key) DO UPDATE SET data = excluded.data, deleted_at = NULL, version = version + 1`,
		user, ws, "note:"+strconv.FormatInt(entry, 10), string(data), stamp, stamp)
}

// entry inserts a dictionary entry and returns its id.
func (f fixture) entry(t *testing.T, language, written string) int64 {
	t.Helper()
	res, err := f.db.Exec(`INSERT INTO entries (language, kind, ext_key, updated_at) VALUES (?, 'word', ?, ?)`, language, "t-"+written, stamp)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

func (f fixture) sentence(t *testing.T, user, entry int64, text, translation string) int64 {
	t.Helper()
	res, err := f.db.Exec(`INSERT INTO sentences (entry_id, source_pack, user_id, hanzi, pinyin, translation, updated_at)
		VALUES (?, '', ?, ?, '', ?, ?)`, entry, user, text, translation, stamp)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

// find drains the user's queue and searches terms in the workspace.
func (f fixture) find(t *testing.T, user, ws int64, language string, terms ...string) []string {
	t.Helper()
	ctx := context.Background()
	if err := f.ix.Drain(ctx, user); err != nil {
		t.Fatal(err)
	}
	found, err := search.Find(ctx, f.db, search.Query{UserID: user, WorkspaceID: ws, Language: language, Terms: terms, Limit: 50})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, p := range found.Pieces {
		out = append(out, p.Source+":"+p.Ref+":"+strconv.Itoa(p.Part))
	}
	return out
}

func (f fixture) count(t *testing.T, q string, args ...any) int {
	t.Helper()
	var n int
	if err := f.db.QueryRow(q, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestEveryKindOfContentIsFoundBySubstring(t *testing.T) {
	f := newFixture(t)
	alice := dbtest.User(t, f.db, "alice")
	ws := dbtest.Workspace(t, f.db, alice, "zh")
	f.journal(t, alice, ws, "j1", "周末", "今天我和朋友一起学习中文。")
	bookID := f.book(t, alice, ws, "zh", "新朋友", []map[string]any{
		{"title": "第一章", "paragraphs": [][]map[string]string{{{"text": "他们在"}, {"text": "学", "ruby": "xué"}, {"text": "习。"}}}},
		{"title": "第二章", "paragraphs": [][]map[string]string{{{"text": "没有。"}}}},
	})
	word := f.entry(t, "zh", "学习")
	f.note(t, alice, ws, word, "学习 = to study")
	sid := f.sentence(t, alice, word, "我们学习了。", "We studied.")

	got := f.find(t, alice, ws, "zh", "学习")
	want := []string{"journal:j1:0", "book:" + strconv.FormatInt(bookID, 10) + ":0",
		"note:" + strconv.FormatInt(word, 10) + ":0", "sentence:" + strconv.FormatInt(sid, 10) + ":0"}
	if !slices.Equal(got, want) {
		t.Errorf("学习 found %v, want %v (ruby text left out, runs joined)", got, want)
	}
	// A one-rune term scans; a three-rune term uses the trigram index.
	if got := f.find(t, alice, ws, "zh", "习"); len(got) != 4 {
		t.Errorf("习 found %v, want the four pieces", got)
	}
	if got := f.find(t, alice, ws, "zh", "一起学习"); !slices.Equal(got, []string{"journal:j1:0"}) {
		t.Errorf("一起学习 found %v", got)
	}
	if got := f.find(t, alice, ws, "zh", "studied"); !slices.Equal(got, []string{"sentence:" + strconv.FormatInt(sid, 10) + ":0"}) {
		t.Errorf("the translation is searched too: %v", got)
	}
	if got := f.find(t, alice, ws, "zh", "第二章"); !slices.Equal(got, []string{"book:" + strconv.FormatInt(bookID, 10) + ":1"}) {
		t.Errorf("a chapter title is searched: %v", got)
	}
	if got := f.find(t, alice, ws, "zh", "xué"); len(got) != 0 {
		t.Errorf("ruby is not text: %v", got)
	}
}

func TestAnotherLearnersContentIsNeverFound(t *testing.T) {
	f := newFixture(t)
	alice := dbtest.User(t, f.db, "alice")
	bob := dbtest.User(t, f.db, "bob")
	wa := dbtest.Workspace(t, f.db, alice, "zh")
	wb := dbtest.Workspace(t, f.db, bob, "zh")
	wa2 := dbtest.Workspace(t, f.db, alice, "ja")
	f.journal(t, alice, wa, "j1", "", "秘密的日记")
	f.book(t, alice, wa, "zh", "书", []map[string]any{{"title": "", "paragraphs": [][]map[string]string{{{"text": "秘密的书"}}}}})
	word := f.entry(t, "zh", "秘密")
	f.note(t, alice, wa, word, "秘密的笔记")
	f.sentence(t, alice, word, "秘密的句子", "")
	if got := f.find(t, bob, wb, "zh", "秘密"); len(got) != 0 {
		t.Errorf("bob found alice's content: %v", got)
	}
	if got := f.find(t, bob, wa, "zh", "秘密"); len(got) != 0 {
		t.Errorf("bob naming alice's workspace found: %v", got)
	}
	if got := f.find(t, alice, wa2, "ja", "秘密"); len(got) != 0 {
		t.Errorf("alice's other workspace found the zh pieces: %v", got)
	}
	if got := f.find(t, alice, wa, "zh", "秘密"); len(got) != 4 {
		t.Errorf("alice found %v, want her four pieces", got)
	}
}

func TestChangesAndDeletesFollowTheContent(t *testing.T) {
	f := newFixture(t)
	alice := dbtest.User(t, f.db, "alice")
	ws := dbtest.Workspace(t, f.db, alice, "ja")
	f.journal(t, alice, ws, "j1", "", "猫が好きです。")
	word := f.entry(t, "ja", "猫")
	f.note(t, alice, ws, word, "ねこ")
	sid := f.sentence(t, alice, word, "猫がいる。", "")
	book := f.book(t, alice, ws, "ja", "本", []map[string]any{{"title": "", "paragraphs": [][]map[string]string{{{"text": "猫の本"}}}}})
	if got := f.find(t, alice, ws, "ja", "猫"); len(got) != 3 {
		t.Fatalf("found %v, want journal, sentence, book", got)
	}

	// An edit is found by its new text only, after the next drain.
	f.journal(t, alice, ws, "j1", "", "犬が好きです。")
	if got := f.find(t, alice, ws, "ja", "犬"); !slices.Equal(got, []string{"journal:j1:0"}) {
		t.Errorf("the edited entry: %v", got)
	}
	// Deletes and tombstones are gone at once, before any drain.
	f.exec(t, `DELETE FROM journal_entries WHERE id = 'j1'`)
	f.exec(t, `UPDATE keyed_rows SET deleted_at = ? WHERE key = ?`, stamp, "note:"+strconv.FormatInt(word, 10))
	f.exec(t, `UPDATE sentences SET deleted_at = ? WHERE id = ?`, stamp, sid)
	f.exec(t, `DELETE FROM library_books WHERE id = ?`, book)
	if n := f.count(t, `SELECT COUNT(*) FROM search_docs WHERE user_id = ?`, alice); n != 0 {
		t.Errorf("%d pieces left after the deletes", n)
	}
	if n := f.count(t, `SELECT COUNT(*) FROM search_fts WHERE search_fts MATCH '"好きです"'`); n != 0 {
		t.Errorf("the trigram index still finds the deleted text (%d)", n)
	}
	if got := f.find(t, alice, ws, "ja", "猫"); len(got) != 0 {
		t.Errorf("deleted content found: %v", got)
	}
	if got := f.find(t, alice, ws, "ja", "ねこ"); len(got) != 0 {
		t.Errorf("a tombstoned note found: %v", got)
	}
	// A note saved again comes back.
	f.note(t, alice, ws, word, "ねこ again")
	if got := f.find(t, alice, ws, "ja", "ねこ"); len(got) != 1 {
		t.Errorf("a revived note: %v", got)
	}
}

func TestABookWithoutItsFileStaysQueued(t *testing.T) {
	f := newFixture(t)
	alice := dbtest.User(t, f.db, "alice")
	ws := dbtest.Workspace(t, f.db, alice, "zh")
	f.exec(t, `INSERT INTO library_books (user_id, workspace_id, language, title, created_at, updated_at) VALUES (?, ?, 'zh', 't', ?, ?)`, alice, ws, stamp, stamp)
	if got := f.find(t, alice, ws, "zh", "猫"); len(got) != 0 {
		t.Fatal(got)
	}
	if n := f.count(t, `SELECT COUNT(*) FROM search_dirty WHERE user_id = ? AND source = 'book'`, alice); n != 1 {
		t.Errorf("queued books = %d, want 1 (the file arrives after a restore's commit)", n)
	}
	var id int64
	f.db.QueryRow(`SELECT id FROM library_books`).Scan(&id)
	dir := filepath.Join(f.books, strconv.FormatInt(alice, 10))
	os.MkdirAll(dir, 0o700)
	os.WriteFile(filepath.Join(dir, strconv.FormatInt(id, 10)+".json"), []byte(`[{"title":"","paragraphs":[[{"text":"一只猫"}]]}]`), 0o600)
	if got := f.find(t, alice, ws, "zh", "猫"); len(got) != 1 {
		t.Errorf("after the file arrived: %v", got)
	}
}

// A linked copy of a shared book (#322) has no file of its own: its title is
// indexed and it leaves the queue (its text is the owner's).
func TestALinkedBookIsIndexedByItsTitleAndLeavesTheQueue(t *testing.T) {
	f := newFixture(t)
	alice := dbtest.User(t, f.db, "alice")
	ws := dbtest.Workspace(t, f.db, alice, "zh")
	f.exec(t, `INSERT INTO library_books (user_id, workspace_id, language, title, source, source_id, created_at, updated_at) VALUES (?, ?, 'zh', '猫的书', 'shared', '77', ?, ?)`, alice, ws, stamp, stamp)
	f.find(t, alice, ws, "zh", "猫")
	if n := f.count(t, `SELECT COUNT(*) FROM search_dirty WHERE user_id = ? AND source = 'book'`, alice); n != 0 {
		t.Errorf("queued books = %d, want 0 (a linked copy never gets a file)", n)
	}
}

func TestNotesFollowTheNotesContract(t *testing.T) {
	f := newFixture(t)
	alice := dbtest.User(t, f.db, "alice")
	ws := dbtest.Workspace(t, f.db, alice, "zh")
	// Absent by the rule: a key and entryId that disagree, a version 2 row.
	f.exec(t, `INSERT INTO keyed_rows (user_id, workspace_id, key, data, version, updated_at, modified_at) VALUES
		(?1, ?2, 'note:5', '{"version":1,"entryId":6,"text":"不对"}', 1, 't', 't'),
		(?1, ?2, 'note:7', '{"version":2,"entryId":7,"text":"不对"}', 1, 't', 't'),
		(?1, ?2, 'note:8', '"{\"version\":1,\"entryId\":8,\"text\":\"不对 but decoded\"}"', 1, 't', 't')`, alice, ws)
	if got := f.find(t, alice, ws, "zh", "不对"); !slices.Equal(got, []string{"note:8:0"}) {
		t.Errorf("found %v, want only the note whose data is a JSON string of a valid note", got)
	}
	// An upsert of a queued piece (two saves before a search): the outer
	// statement's conflict clause must not trip over the queue.
	f.note(t, alice, ws, 9, "第一次")
	f.note(t, alice, ws, 9, "第二次")
	if got := f.find(t, alice, ws, "zh", "第二次"); !slices.Equal(got, []string{"note:9:0"}) {
		t.Errorf("after two saves: %v", got)
	}
}

func TestMigrationQueuesExistingContentAndRebuildStartsOver(t *testing.T) {
	f := newFixture(t)
	alice := dbtest.User(t, f.db, "alice")
	ws := dbtest.Workspace(t, f.db, alice, "zh")
	f.journal(t, alice, ws, "j1", "", "学习")
	if err := f.ix.Drain(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
	if n := f.count(t, `SELECT COUNT(*) FROM search_dirty`); n != 0 {
		t.Fatalf("a full drain left %d queued", n)
	}
	// A broken index (rows lost) is repaired by Rebuild.
	f.exec(t, `DELETE FROM search_docs`)
	if err := f.ix.Rebuild(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := f.count(t, `SELECT COUNT(*) FROM search_docs WHERE user_id = ?`, alice); n != 1 {
		t.Errorf("after Rebuild %d pieces, want 1", n)
	}
}

func TestTheContentTablesKeepTheirTriggers(t *testing.T) {
	f := newFixture(t)
	rows, err := f.db.Query(`SELECT name || ' ON ' || tbl_name FROM sqlite_master WHERE type = 'trigger' AND name LIKE 'search_%' ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var s string
		rows.Scan(&s)
		got = append(got, s)
	}
	want := []string{
		"search_book_ad ON library_books", "search_book_ai ON library_books", "search_book_au ON library_books",
		"search_docs_ad ON search_docs", "search_docs_ai ON search_docs", "search_docs_au ON search_docs",
		"search_journal_ad ON journal_entries", "search_journal_ai ON journal_entries", "search_journal_au ON journal_entries",
		"search_note_ad ON keyed_rows", "search_note_ai ON keyed_rows", "search_note_au ON keyed_rows",
		"search_sentence_ad ON sentences", "search_sentence_ai ON sentences", "search_sentence_au ON sentences",
	}
	if !slices.Equal(got, want) {
		t.Errorf("triggers = %v\nwant %v\n(a migration that rebuilds a content table must recreate its search triggers)", got, want)
	}
}

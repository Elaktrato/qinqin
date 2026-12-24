package readnext_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode"

	"qinqin/internal/auth"
	"qinqin/internal/courses"
	"qinqin/internal/dbtest"
	"qinqin/internal/library"
	"qinqin/internal/library/sources/graded"
	"qinqin/internal/pack"
	"qinqin/internal/readnext"
	"qinqin/internal/segment"
)

// fakeSegmenter reads every Han character as a word whose entry id is its code point, and counts its calls.
type fakeSegmenter struct{ calls atomic.Int64 }

func (f *fakeSegmenter) Segment(_ context.Context, _ string, text string) ([]segment.Match, error) {
	f.calls.Add(1)
	var out []segment.Match
	for i, r := range []rune(text) {
		if unicode.Is(unicode.Han, r) {
			out = append(out, segment.Match{Start: i, End: i + 1, Surface: string(r), Lemma: string(r),
				Entries: []segment.Candidate{{ID: int64(r), Kind: "word"}}})
		}
	}
	return out, nil
}

type world struct {
	db      *sql.DB
	books   library.Store
	seg     *fakeSegmenter
	mem     *readnext.Memory
	a, b    int64 // users
	wa, wb  int64 // their zh workspaces
	gradedF []graded.File
}

func newWorld(t *testing.T) *world {
	t.Helper()
	sqlDB := dbtest.Open(t)
	w := &world{db: sqlDB, books: library.Store{DB: sqlDB, Dir: t.TempDir()}, seg: &fakeSegmenter{}, mem: &readnext.Memory{}}
	for i, name := range []string{"a", "b"} {
		u, err := auth.CreateUser(context.Background(), sqlDB, name, "pw-"+name, false)
		if err != nil {
			t.Fatal(err)
		}
		res, err := sqlDB.Exec(`INSERT INTO workspaces (user_id, language, name, settings, updated_at) VALUES (?, 'zh', '', '{}', 't')`, u.ID)
		if err != nil {
			t.Fatal(err)
		}
		ws, _ := res.LastInsertId()
		if i == 0 {
			w.a, w.wa = u.ID, ws
		} else {
			w.b, w.wb = u.ID, ws
		}
	}
	w.gradedF = []graded.File{{Language: "zh", Scheme: "hsk-words", Levels: []string{"HSK 1", "HSK 2"}, Texts: []graded.Text{
		{ID: "zh-hsk1-cat", Level: 0, Title: "猫", Paragraphs: []string{"王明爱猫。", "猫爱王明。"}, Names: []string{"王明"}},
		{ID: "zh-hsk2-tea", Level: 1, Title: "茶", Paragraphs: []string{"我喝茶。"}},
	}}, {Language: "ja", Levels: []string{"≈ N5"}, Texts: []graded.Text{{ID: "ja-n5-x", Title: "x", Paragraphs: []string{"猫"}}}}}
	return w
}

func (w *world) service(build string) readnext.Service {
	return readnext.Service{DB: w.db, Books: w.books, Segment: w.seg, Memory: w.mem, Build: build,
		Graded: func() ([]graded.File, error) { return w.gradedF, nil }}
}

func (w *world) addBook(t *testing.T, user, ws int64, source, sourceID string, chapters ...[]string) library.Book {
	t.Helper()
	var cs []library.Chapter
	for i, ps := range chapters {
		c := library.Chapter{Title: "C" + string(rune('1'+i))}
		for _, p := range ps {
			c.Paragraphs = append(c.Paragraphs, library.Paragraph{{Text: p}})
		}
		cs = append(cs, c)
	}
	b, err := w.books.Create(context.Background(), library.Book{UserID: user, WorkspaceID: ws, Language: "zh", Title: "B-" + sourceID,
		Source: source, SourceID: sourceID}, cs)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func byKey(a readnext.Answer) map[string]readnext.Candidate {
	out := map[string]readnext.Candidate{}
	for _, c := range a.Candidates {
		out[c.Key] = c
	}
	return out
}

func known(s string) readnext.Known {
	k := readnext.Known{}
	for _, r := range s {
		k[int64(r)] = true
	}
	return k
}

// TestGradedReaders: every graded reader of the workspace language is a candidate with its figures (a story's: all
// its chapters); its names are left out; a text of another language is not.
func TestGradedReaders(t *testing.T) {
	w := newWorld(t)
	w.gradedF[0].Texts = append(w.gradedF[0].Texts, graded.Text{ID: "zh-hsk2-cats", Level: 1, Kind: graded.KindStory, Title: "两只猫",
		Chapters: []graded.Chapter{{Title: "一", Paragraphs: []string{"我爱猫。"}}, {Title: "二", Paragraphs: []string{"猫爱我。"}}}})
	ans, err := w.service("dev").Suggest(context.Background(), w.a, w.wa, known("爱猫"))
	if err != nil {
		t.Fatal(err)
	}
	got := byKey(ans)
	if len(got) != 3 || ans.Pending != 0 || ans.RetryAfter != 0 {
		t.Fatalf("answer %+v", ans)
	}
	if cats := got["graded:zh-hsk2-cats"]; cats.Tokens != 6 || cats.Known != 4 || cats.NewWords != 1 {
		t.Fatalf("story %+v (both chapters counted)", cats.Figures)
	}
	cat := got["graded:zh-hsk1-cat"]
	if cat.Kind != readnext.KindGraded || cat.Title != "猫" || cat.Graded == nil || cat.Graded.LevelName != "HSK 1" || cat.Graded.BookID != nil {
		t.Fatalf("cat %+v", cat)
	}
	if cat.Tokens != 4 || cat.Known != 4 || *cat.Percent != 100 || cat.NewWords != 0 {
		t.Fatalf("cat figures %+v (names left out: 4 tokens)", cat.Figures)
	}
	tea := got["graded:zh-hsk2-tea"]
	if tea.Tokens != 3 || tea.Known != 0 || tea.NewWords != 3 || tea.Graded.Level != 1 {
		t.Fatalf("tea %+v", tea)
	}

	// A story whose book is at chapter 2 is counted from there on and opens there.
	ctx := context.Background()
	book := w.addBook(t, w.a, w.wa, graded.SourceID, "zh-hsk2-cats", []string{"我爱猫。"}, []string{"猫爱我。"})
	if err := w.books.SetPosition(ctx, w.a, book.ID, "1:0"); err != nil {
		t.Fatal(err)
	}
	ans, err = w.service("dev").Suggest(ctx, w.a, w.wa, known("爱猫"))
	if err != nil {
		t.Fatal(err)
	}
	cats := byKey(ans)["graded:zh-hsk2-cats"]
	if cats.Graded == nil || cats.Graded.BookID == nil || *cats.Graded.BookID != book.ID || cats.Graded.Chapter != 1 || cats.Tokens != 3 {
		t.Fatalf("story in the library %+v %+v", cats.Graded, cats.Figures)
	}
}

// TestBookNextChapter: a book's candidate is the chapter of its position, the next one when the position is on the
// chapter's last paragraph; chapter 0 without a position; none when the last chapter is read to the end.
func TestBookNextChapter(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	three := [][]string{{"一。", "二。"}, {"三。", "四。", "五。"}, {"六。"}}
	fresh := w.addBook(t, w.a, w.wa, "upload", "fresh", three...)
	mid := w.addBook(t, w.a, w.wa, "upload", "mid", three...)
	end := w.addBook(t, w.a, w.wa, "upload", "end", three...)
	done := w.addBook(t, w.a, w.wa, "upload", "done", three...)
	junk := w.addBook(t, w.a, w.wa, "upload", "junk", three...)
	for id, pos := range map[int64]string{mid.ID: "1:1", end.ID: "1:2", done.ID: "2:0", junk.ID: "x:-1"} {
		if err := w.books.SetPosition(ctx, w.a, id, pos); err != nil {
			t.Fatal(err)
		}
	}
	ans, err := w.service("dev").Suggest(ctx, w.a, w.wa, known("一"))
	if err != nil {
		t.Fatal(err)
	}
	got := byKey(ans)
	want := map[int64]int{fresh.ID: 0, mid.ID: 1, end.ID: 2, junk.ID: 0}
	for id, ch := range want {
		c, ok := got["book:"+itoa(id)+":"+itoa(int64(ch))]
		if !ok || c.Book == nil || c.Book.ID != id || c.Book.Chapter != ch || c.Book.Chapters != 3 || c.Title != "B-"+map[int64]string{fresh.ID: "fresh", mid.ID: "mid", end.ID: "end", junk.ID: "junk"}[id] {
			t.Fatalf("book %d: want chapter %d, answer %+v", id, ch, ans.Candidates)
		}
		if c.Book.ChapterTitle != "C"+string(rune('1'+ch)) {
			t.Fatalf("chapter title %q", c.Book.ChapterTitle)
		}
	}
	for k := range got {
		if strings.HasPrefix(k, "book:"+itoa(done.ID)+":") {
			t.Fatalf("a finished book is a candidate: %s", k)
		}
	}
	if f := got["book:"+itoa(fresh.ID)+":0"]; f.Tokens != 2 || f.Known != 1 || *f.Percent != 50 || f.NewWords != 1 {
		t.Fatalf("fresh figures %+v", f.Figures)
	}
	// Books come first in the answer.
	if ans.Candidates[0].Kind != readnext.KindBook {
		t.Fatalf("order %+v", ans.Candidates)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

// TestCachedTallies: a counted text is not segmented again — not for another known set, not in a new service over
// the same files and memory; a book's tally survives a new Memory (it is a file); another build counts again.
func TestCachedTallies(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.addBook(t, w.a, w.wa, "upload", "one", []string{"我爱猫。"})
	if _, err := w.service("dev").Suggest(ctx, w.a, w.wa, known("")); err != nil {
		t.Fatal(err)
	}
	first := w.seg.calls.Load()
	if first == 0 {
		t.Fatal("nothing was segmented")
	}
	ans, err := w.service("dev").Suggest(ctx, w.a, w.wa, known("我爱猫"))
	if err != nil {
		t.Fatal(err)
	}
	if n := w.seg.calls.Load(); n != first {
		t.Fatalf("segmented again: %d calls after %d", n, first)
	}
	if len(ans.Candidates) != 3 || *ans.Candidates[0].Percent != 100 {
		t.Fatalf("answer %+v", ans)
	}
	// A new server process: the graded readers are counted again, the book is read from its file.
	w.mem = &readnext.Memory{}
	if _, err := w.service("dev").Suggest(ctx, w.a, w.wa, known("")); err != nil {
		t.Fatal(err)
	}
	if n := w.seg.calls.Load() - first; n != 3 {
		t.Fatalf("a new Memory segmented %d pieces, want the graded readers' 3", n)
	}
	before := w.seg.calls.Load()
	if _, err := w.service("other").Suggest(ctx, w.a, w.wa, known("")); err != nil {
		t.Fatal(err)
	}
	if n := w.seg.calls.Load() - before; n != 4 {
		t.Fatalf("another build segmented %d pieces, want 4 (graded 3, book 1)", n)
	}
}

// TestBudget: past the budget nothing more is counted: the rest is pending, with a retry hint; asking again counts on.
func TestBudget(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.addBook(t, w.a, w.wa, "upload", "one", []string{"我爱猫。"})
	clock := time.Unix(0, 0)
	s := w.service("dev")
	s.Budget = time.Second
	// Every reading of the clock moves it on by 0.6 s: the first text is counted, then the budget is spent.
	s.Now = func() time.Time { clock = clock.Add(600 * time.Millisecond); return clock }
	ans, err := s.Suggest(ctx, w.a, w.wa, known(""))
	if err != nil {
		t.Fatal(err)
	}
	if len(ans.Candidates) != 1 || ans.Pending != 2 || ans.RetryAfter != readnext.RetryAfterSeconds {
		t.Fatalf("first answer %+v", ans)
	}
	for range 3 {
		if ans, err = s.Suggest(ctx, w.a, w.wa, known("")); err != nil {
			t.Fatal(err)
		}
	}
	if len(ans.Candidates) != 3 || ans.Pending != 0 || ans.RetryAfter != 0 {
		t.Fatalf("after asking again %+v", ans)
	}
}

// TestOneCountAtATime: while another request counts, a request counts nothing and answers what is counted.
func TestOneCountAtATime(t *testing.T) {
	w := newWorld(t)
	w.mem.LockCountingForTest()
	defer w.mem.UnlockCountingForTest()
	ans, err := w.service("dev").Suggest(context.Background(), w.a, w.wa, known(""))
	if err != nil {
		t.Fatal(err)
	}
	if len(ans.Candidates) != 0 || ans.Pending != 2 || w.seg.calls.Load() != 0 {
		t.Fatalf("answer %+v, %d calls", ans, w.seg.calls.Load())
	}
}

// TestLongChapterIsSampled: a chapter is counted on its first MaxSampleRunes code points (whole paragraphs).
func TestLongChapterIsSampled(t *testing.T) {
	w := newWorld(t)
	para := strings.Repeat("猫", 3000) // 3,000 code points a paragraph
	var ps []string
	for range 10 {
		ps = append(ps, para)
	}
	b := w.addBook(t, w.a, w.wa, "upload", "long", ps)
	ans, err := w.service("dev").Suggest(context.Background(), w.a, w.wa, known(""))
	if err != nil {
		t.Fatal(err)
	}
	c := byKey(ans)["book:"+itoa(b.ID)+":0"]
	// 7 paragraphs: the seventh crosses 20,000.
	if !c.Sampled || c.Tokens != 21000 {
		t.Fatalf("candidate %+v", c)
	}
}

// TestGradedBookIsTheGradedCandidate: a library book of a graded reader is no book candidate; the graded candidate
// names it (the newest).
func TestGradedBookIsTheGradedCandidate(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.addBook(t, w.a, w.wa, graded.SourceID, "zh-hsk2-tea", []string{"我喝茶。"})
	ans, err := w.service("dev").Suggest(ctx, w.a, w.wa, known(""))
	if err != nil {
		t.Fatal(err)
	}
	got := byKey(ans)
	for k := range got {
		if strings.HasPrefix(k, "book:") {
			t.Fatalf("a graded book is a book candidate: %s", k)
		}
	}
	tea := got["graded:zh-hsk2-tea"]
	if tea.Graded.BookID == nil {
		t.Fatalf("tea %+v", tea.Graded)
	}
	if got["graded:zh-hsk1-cat"].Graded.BookID != nil {
		t.Fatal("cat has a book")
	}
}

// TestWorkspaces: another user's workspace is not found; a user sees only their own books.
func TestWorkspaces(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	w.addBook(t, w.b, w.wb, "upload", "theirs", []string{"我爱猫。"})
	if _, err := w.service("dev").Suggest(ctx, w.a, w.wb, known("")); !errors.Is(err, library.ErrWorkspaceNotFound) {
		t.Fatalf("another user's workspace: %v", err)
	}
	ans, err := w.service("dev").Suggest(ctx, w.a, w.wa, known(""))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range ans.Candidates {
		if c.Kind == readnext.KindBook {
			t.Fatalf("another user's book: %+v", c)
		}
	}
}

// TestCourseTexts: the unit texts of the installed courses of the language are candidates.
func TestCourseTexts(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	p, err := pack.LoadPack(filepath.Join("..", "..", "..", "plugins", "samples", "zh-course-mini"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := courses.Import(ctx, w.db, p); err != nil {
		t.Fatal(err)
	}
	ans, err := w.service("dev").Suggest(ctx, w.a, w.wa, known("你好"))
	if err != nil {
		t.Fatal(err)
	}
	c, ok := byKey(ans)["course:zh-course-mini:hello"]
	if !ok || c.Course == nil || c.Course.ID != "zh-course-mini" || c.Course.Unit != "hello" || c.Course.UnitTitle["en"] == "" || c.Title != "你好" {
		t.Fatalf("answer %+v", ans.Candidates)
	}
	if c.Tokens != 4 || c.Known != 2 {
		t.Fatalf("figures %+v", c.Figures)
	}
}

// TestFingerprint: the fingerprint is stable, and differs by build and language.
func TestFingerprint(t *testing.T) {
	w := newWorld(t)
	ctx := context.Background()
	a, err := w.service("dev").Fingerprint(ctx, "zh")
	if err != nil {
		t.Fatal(err)
	}
	again, _ := w.service("dev").Fingerprint(ctx, "zh")
	other, _ := w.service("v1").Fingerprint(ctx, "zh")
	if a == "" || a != again || a == other {
		t.Fatalf("fingerprints %q %q %q", a, again, other)
	}
}

// TestLongChapterResumes: a chapter is counted a paragraph at a time within the budget; the next request goes on from
// where the last one stopped (kept in the tally file), never counting a paragraph twice.
func TestLongChapterResumes(t *testing.T) {
	w := newWorld(t)
	w.gradedF = nil
	ctx := context.Background()
	b := w.addBook(t, w.a, w.wa, "upload", "long", []string{"一一", "二二", "三三", "四四", "五五"})
	clock := time.Unix(0, 0)
	s := w.service("dev")
	s.Budget = time.Second
	s.Now = func() time.Time { clock = clock.Add(600 * time.Millisecond); return clock }
	for i := range 4 {
		ans, err := s.Suggest(ctx, w.a, w.wa, known("一"))
		if err != nil {
			t.Fatal(err)
		}
		if len(ans.Candidates) != 0 || ans.Pending != 1 || w.seg.calls.Load() != int64(i+1) {
			t.Fatalf("request %d: %+v, %d calls", i, ans, w.seg.calls.Load())
		}
	}
	ans, err := s.Suggest(ctx, w.a, w.wa, known("一"))
	if err != nil {
		t.Fatal(err)
	}
	c := byKey(ans)["book:"+itoa(b.ID)+":0"]
	if ans.Pending != 0 || c.Tokens != 10 || c.Known != 2 || w.seg.calls.Load() != 5 {
		t.Fatalf("answer %+v, %d calls", ans, w.seg.calls.Load())
	}
}

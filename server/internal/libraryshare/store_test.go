package libraryshare_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
	"qinqin/internal/library"
	"qinqin/internal/libraryshare"
	"qinqin/internal/safety"
)

var ctx = context.Background()

type world struct {
	db                  *sql.DB
	s                   *libraryshare.Store
	books               library.Store
	g                   *groups.Store
	root, ann, ben, cat int64
	wsAnn, wsBen, wsCat int64
	class, club         int64
	book                library.Book
}

// newWorld: ann owns a Chinese book; class: ann and ben; club: ann and cat.
func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	now := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	w := &world{db: db, g: &groups.Store{DB: db, Now: func() time.Time { return now }}}
	w.s = &libraryshare.Store{DB: db, Now: func() time.Time { return now }}
	w.books = library.Store{DB: db, Dir: t.TempDir(), Linked: func(ctx context.Context, userID int64, b library.Book) (int64, int64, error) {
		return w.s.Resolve(ctx, userID, b)
	}}
	w.s.Books = w.books
	w.root = dbtest.User(t, db, "root")
	w.ann, w.ben, w.cat = dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben"), dbtest.User(t, db, "cat")
	w.wsAnn, w.wsBen, w.wsCat = dbtest.Workspace(t, db, w.ann, "zh"), dbtest.Workspace(t, db, w.ben, "zh"), dbtest.Workspace(t, db, w.cat, "zh")
	var err error
	w.book, err = w.books.Create(ctx, library.Book{UserID: w.ann, WorkspaceID: w.wsAnn, Language: "zh", Title: "西游记", Author: "吴承恩", Source: "upload"},
		[]library.Chapter{{Title: "一", Paragraphs: []library.Paragraph{{{Text: "花果山"}}}}})
	must(t, err)
	w.class = w.group(t, "Class", w.ann, w.ben)
	w.club = w.group(t, "Club", w.ann, w.cat)
	return w
}

func (w *world) group(t *testing.T, name string, members ...int64) int64 {
	t.Helper()
	g, err := w.g.Create(ctx, w.root, name, "")
	must(t, err)
	for _, u := range members {
		_, _, err := w.g.SetMember(ctx, w.root, g.ID, u, groups.RoleMember)
		must(t, err)
	}
	return g.ID
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (w *world) shareWith(t *testing.T, choices ...libraryshare.Choice) *libraryshare.Share {
	t.Helper()
	sh, _, err := w.s.SetShare(ctx, w.ann, w.book.ID, choices)
	must(t, err)
	return sh
}

func titles(l []libraryshare.Listed) []string {
	out := []string{}
	for _, x := range l {
		out = append(out, x.Title)
	}
	return out
}

func TestASharedBookIsSeenOnlyByTheGroupsMembers(t *testing.T) {
	w := newWorld(t)
	sh := w.shareWith(t, libraryshare.Choice{ID: w.class})
	if len(sh.Groups) != 1 || sh.Groups[0].Name != "Class" || sh.Groups[0].Highlights {
		t.Fatalf("share = %+v (highlights must be off by default)", sh)
	}
	ben, err := w.s.SharedWith(ctx, w.ben)
	must(t, err)
	if len(ben) != 1 || ben[0].Title != "西游记" || ben[0].Owner.Username != "ann" || ben[0].Mine {
		t.Fatalf("ben sees %+v", ben)
	}
	cat, err := w.s.SharedWith(ctx, w.cat)
	must(t, err)
	if len(cat) != 0 {
		t.Errorf("cat (not in the class) sees %v", titles(cat))
	}
	mine, err := w.s.Mine(ctx, w.ann)
	must(t, err)
	if len(mine) != 1 || !mine[0].Mine {
		t.Errorf("ann's own shares = %+v", mine)
	}
	if _, _, err := w.s.Open(ctx, w.cat, w.book.ID, w.wsCat); !errors.Is(err, libraryshare.ErrNotFound) {
		t.Errorf("cat opens: %v", err)
	}
	// A group the sharer is not in is none of theirs.
	other := w.group(t, "Other", w.ben)
	if _, _, err := w.s.SetShare(ctx, w.ann, w.book.ID, []libraryshare.Choice{{ID: other}}); !errors.Is(err, libraryshare.ErrNotFound) {
		t.Errorf("sharing with a group ann is not in: %v", err)
	}
	// Only the owner shares their book.
	if _, _, err := w.s.SetShare(ctx, w.ben, w.book.ID, []libraryshare.Choice{{ID: w.class}}); !errors.Is(err, libraryshare.ErrNotFound) {
		t.Errorf("ben shares ann's book: %v", err)
	}
}

func TestAMemberReadsTheOneCopyWithPrivateProgressAndHighlights(t *testing.T) {
	w := newWorld(t)
	w.shareWith(t, libraryshare.Choice{ID: w.class})
	copyB, created, err := w.s.Open(ctx, w.ben, w.book.ID, w.wsBen)
	must(t, err)
	if !created || copyB.UserID != w.ben || copyB.Source != library.SourceShared || copyB.Title != "西游记" || copyB.ChapterCount != 1 {
		t.Fatalf("ben's copy = %+v (created %v)", copyB, created)
	}
	again, created, err := w.s.Open(ctx, w.ben, w.book.ID, w.wsBen)
	must(t, err)
	if created || again.ID != copyB.ID {
		t.Errorf("opening again made another copy: %+v", again)
	}
	ch, err := w.books.Chapter(ctx, w.ben, copyB.ID, 0)
	must(t, err)
	if ch.Paragraphs[0][0].Text != "花果山" {
		t.Errorf("chapter = %+v", ch)
	}
	must(t, w.books.SetPosition(ctx, w.ben, copyB.ID, "0:3"))
	if _, err := w.books.AddHighlight(ctx, w.ben, copyB.ID, library.Highlight{Chapter: 0, Paragraph: 0, Start: 0, End: 2, Text: "花果", Color: "yellow"}); err != nil {
		t.Fatal(err)
	}
	orig, err := w.books.Get(ctx, w.ann, w.book.ID)
	must(t, err)
	if orig.Position != "" {
		t.Errorf("ben's progress moved ann's: %q", orig.Position)
	}
	if hs, _ := w.books.ListHighlights(ctx, w.ann, w.book.ID); len(hs) != 0 {
		t.Errorf("ann sees ben's highlights in her book: %+v", hs)
	}
	// The text is stored once: ben's copy has no file of its own.
	if _, err := w.books.Chapters(w.ben, copyB.ID); !errors.Is(err, library.ErrNotFound) {
		t.Errorf("ben's copy has its own content: %v", err)
	}
	// A wrong language is refused.
	wsJa := dbtest.Workspace(t, w.db, w.ben, "ja")
	var mismatch *library.LanguageMismatchError
	if _, _, err := w.s.Open(ctx, w.ben, w.book.ID, wsJa); !errors.As(err, &mismatch) {
		t.Errorf("open in a Japanese workspace: %v", err)
	}
}

func TestRevokingEndsTheMembersCopies(t *testing.T) {
	w := newWorld(t)
	w.shareWith(t, libraryshare.Choice{ID: w.class}, libraryshare.Choice{ID: w.club})
	copyB, _, err := w.s.Open(ctx, w.ben, w.book.ID, w.wsBen)
	must(t, err)
	copyC, _, err := w.s.Open(ctx, w.cat, w.book.ID, w.wsCat)
	must(t, err)
	// Dropping the class: ben's copy goes with his highlights, cat's stays.
	sh := w.shareWith(t, libraryshare.Choice{ID: w.club})
	if len(sh.Groups) != 1 {
		t.Fatalf("share = %+v", sh)
	}
	n, err := w.s.Prune(ctx, w.book.ID, nil)
	must(t, err)
	if n != 1 {
		t.Errorf("pruned %d copies, want 1", n)
	}
	if _, err := w.books.Get(ctx, w.ben, copyB.ID); !errors.Is(err, library.ErrNotFound) {
		t.Errorf("ben's copy after the class was dropped: %v", err)
	}
	if _, err := w.books.Chapter(ctx, w.cat, copyC.ID, 0); err != nil {
		t.Errorf("cat's copy: %v", err)
	}
	// Stopping: nobody reads it.
	must(t, w.s.Unshare(ctx, w.ann, w.book.ID))
	if _, err := w.books.Chapter(ctx, w.cat, copyC.ID, 0); !errors.Is(err, library.ErrNotFound) {
		t.Errorf("cat reads after the stop: %v", err)
	}
	list, err := w.books.List(ctx, w.cat, 0)
	must(t, err)
	if len(list) != 0 {
		t.Errorf("cat's library still lists the revoked copy: %+v", list)
	}
	if sh, err := w.s.ShareOf(ctx, w.ann, w.book.ID); err != nil || sh != nil {
		t.Errorf("share after the stop = %+v, %v", sh, err)
	}
}

func TestLeavingTheGroupOrAGroupAdminsRemovalEndsAccess(t *testing.T) {
	w := newWorld(t)
	w.shareWith(t, libraryshare.Choice{ID: w.class}, libraryshare.Choice{ID: w.club})
	copyB, _, err := w.s.Open(ctx, w.ben, w.book.ID, w.wsBen)
	must(t, err)
	must(t, w.g.Leave(ctx, w.ben, w.class))
	if _, err := w.books.Chapter(ctx, w.ben, copyB.ID, 0); !errors.Is(err, library.ErrNotFound) {
		t.Errorf("ben reads after leaving: %v", err)
	}
	must(t, w.s.PruneMine(ctx, w.ben, nil))
	var left int
	w.db.QueryRow(`SELECT COUNT(*) FROM library_books WHERE user_id = ?`, w.ben).Scan(&left)
	if left != 0 {
		t.Errorf("ben's dead copy was not pruned (%d rows)", left)
	}
	must(t, w.s.RemoveFromGroup(ctx, w.ann, w.club, w.book.ID))
	if l, _ := w.s.SharedWith(ctx, w.cat); len(l) != 0 {
		t.Errorf("cat still sees the book removed from the club: %v", titles(l))
	}
	if err := w.s.RemoveFromGroup(ctx, w.ann, w.club, w.book.ID); !errors.Is(err, libraryshare.ErrNotFound) {
		t.Errorf("removing again: %v", err)
	}
	// Audited once (#583): the group admin, the book's owner, the group and the book by id.
	var n int
	var actor, target int64
	var detail string
	must(t, w.db.QueryRow(`SELECT COUNT(*), MAX(actor_id), MAX(target_id), MAX(detail) FROM auth_audit WHERE action = 'group_book_removed'`).Scan(&n, &actor, &target, &detail))
	if want := fmt.Sprintf(`{"bookId":%d,"groupId":%d}`, w.book.ID, w.club); n != 1 || actor != w.ann || target != w.ann || detail != want {
		t.Errorf("audit = %d rows, actor %d, target %d, %s; want 1, %d, %d, %s", n, actor, target, detail, w.ann, w.ann, want)
	}
}

func TestDeletingTheOriginalEndsItsShares(t *testing.T) {
	w := newWorld(t)
	w.shareWith(t, libraryshare.Choice{ID: w.class})
	must(t, w.books.Delete(ctx, w.ann, w.book.ID))
	var n int
	w.db.QueryRow(`SELECT COUNT(*) FROM library_shares`).Scan(&n)
	if n != 0 {
		t.Errorf("%d shares outlive their book", n)
	}
}

func TestAHiddenBookIsLeftOutForEveryoneButItsOwner(t *testing.T) {
	w := newWorld(t)
	w.shareWith(t, libraryshare.Choice{ID: w.class})
	if _, err := w.db.Exec(`INSERT INTO hidden_content (content_kind, content_id, created_at) VALUES ('book', ?, 't')`, w.book.ID); err != nil {
		t.Fatal(err)
	}
	if l, _ := w.s.SharedWith(ctx, w.ben); len(l) != 0 {
		t.Errorf("ben sees a hidden book: %v", titles(l))
	}
	if l, _ := w.s.Mine(ctx, w.ann); len(l) != 1 {
		t.Errorf("ann's own list: %v", titles(l))
	}
}

func TestGroupHighlightsAreOffUntilTheSharerAndTheReaderBothSayYes(t *testing.T) {
	w := newWorld(t)
	w.shareWith(t, libraryshare.Choice{ID: w.class})
	copyB, _, err := w.s.Open(ctx, w.ben, w.book.ID, w.wsBen)
	must(t, err)
	_, err = w.books.AddHighlight(ctx, w.ben, copyB.ID, library.Highlight{Chapter: 0, Paragraph: 0, Start: 0, End: 2, Text: "花果", Color: "green", Note: "mountain"})
	must(t, err)
	view := func(viewer, book int64) libraryshare.Highlights {
		t.Helper()
		h, err := w.s.Highlights(ctx, viewer, book)
		must(t, err)
		return h
	}
	if h := view(w.ann, w.book.ID); h.Enabled || h.Show || len(h.Highlights) != 0 {
		t.Fatalf("default = %+v", h)
	}
	must(t, w.s.SetShow(ctx, w.ben, copyB.ID, true))
	if h := view(w.ann, w.book.ID); len(h.Highlights) != 0 {
		t.Errorf("shown before the sharer switched it on: %+v", h)
	}
	w.shareWith(t, libraryshare.Choice{ID: w.class, Highlights: true})
	h := view(w.ann, w.book.ID)
	if !h.Enabled || len(h.Highlights) != 1 || h.Highlights[0].Author.Username != "ben" || h.Highlights[0].Note != "mountain" {
		t.Fatalf("ann sees %+v", h)
	}
	if h := view(w.ben, copyB.ID); !h.Enabled || !h.Show || len(h.Highlights) != 0 {
		t.Errorf("ben's own view (his own are not repeated) = %+v", h)
	}
	must(t, w.s.SetShow(ctx, w.ben, copyB.ID, false))
	if h := view(w.ann, w.book.ID); len(h.Highlights) != 0 {
		t.Errorf("shown after ben stopped: %+v", h)
	}
	if _, err := w.s.Highlights(ctx, w.cat, w.book.ID); !errors.Is(err, libraryshare.ErrNotFound) {
		t.Errorf("cat (not the owner of that id): %v", err)
	}
}

// The library's access rule hides a book exactly as #329's registry does.
func TestTheAccessRuleUsesTheSafetyHiddenMark(t *testing.T) {
	if !strings.Contains(library.SharedWithSQL("o", "?1"), safety.NotHiddenSQL(libraryshare.KindBook, "o.id")) {
		t.Errorf("SharedWithSQL does not hold safety.NotHiddenSQL(book)")
	}
}

// When the audit row cannot be written, the book stays shared with the group (#583).
func TestGroupRemovalNeedsItsAuditRow(t *testing.T) {
	w := newWorld(t)
	w.shareWith(t, libraryshare.Choice{ID: w.club})
	if _, err := w.db.Exec(`CREATE TRIGGER refuse_audit BEFORE INSERT ON auth_audit BEGIN SELECT RAISE(ABORT, 'audit refused'); END`); err != nil {
		t.Fatal(err)
	}
	if err := w.s.RemoveFromGroup(ctx, w.ann, w.club, w.book.ID); err == nil {
		t.Error("removal without its audit row succeeded")
	}
	if l, _ := w.s.SharedWith(ctx, w.cat); len(l) != 1 {
		t.Errorf("cat sees %v after the refused removal, want the book", titles(l))
	}
}

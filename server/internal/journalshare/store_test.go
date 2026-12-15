package journalshare_test

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"testing"
	"time"

	"qinqin/internal/dbtest"
	"qinqin/internal/groups"
	"qinqin/internal/journal"
	"qinqin/internal/journalshare"
)

var ctx = context.Background()

type world struct {
	db                  *sql.DB
	s                   *journalshare.Store
	g                   *groups.Store
	now                 time.Time
	root, ann, ben, cat int64
	ws                  int64
	class               int64
}

const text = "Ich habe gestern ins Kino gegangen."

// newWorld: ann writes entry e1; class: ann and ben members, cat in no group.
func newWorld(t *testing.T) *world {
	t.Helper()
	db := dbtest.Open(t)
	w := &world{db: db, now: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)}
	clock := func() time.Time { return w.now }
	w.s = &journalshare.Store{DB: db, Now: clock}
	w.g = &groups.Store{DB: db, Now: clock}
	w.root = dbtest.User(t, db, "root")
	w.ann, w.ben, w.cat = dbtest.User(t, db, "ann"), dbtest.User(t, db, "ben"), dbtest.User(t, db, "cat")
	w.ws = dbtest.Workspace(t, db, w.ann, "de")
	// The contract's chosen people are the author's friends (the API checks it; a share reaches them only while
	// they still are, liveTargetSQL).
	for _, u := range []int64{w.root, w.ben, w.cat} {
		if _, err := db.Exec(`INSERT INTO friends (user_id, target_id, created_at) VALUES (?, ?, 't'), (?, ?, 't')`, w.ann, u, u, w.ann); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := journal.PutEntry(ctx, db, w.ann, w.ws, journal.Entry{ID: "e1", Date: "2026-12-01", Title: "Kino", Text: text, Source: "typed"}); err != nil {
		t.Fatal(err)
	}
	class, err := w.g.Create(ctx, w.root, "Class", "")
	must(t, err)
	w.class = class.ID
	for _, u := range []int64{w.ann, w.ben} {
		_, _, err := w.g.SetMember(ctx, w.root, class.ID, u, groups.RoleMember)
		must(t, err)
	}
	return w
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func (w *world) share(t *testing.T, people, grps []int64) *journalshare.Share {
	t.Helper()
	sh, _, err := w.s.SetShare(ctx, w.ann, w.ws, "e1", people, grps)
	must(t, err)
	return sh
}

func TestSharingReachesChosenPeopleAndActiveGroupMembers(t *testing.T) {
	w := newWorld(t)
	sh, added, err := w.s.SetShare(ctx, w.ann, w.ws, "e1", []int64{w.cat}, []int64{w.class})
	must(t, err)
	if len(sh.People) != 1 || sh.People[0].Username != "cat" || len(sh.Groups) != 1 || sh.Groups[0].Name != "Class" {
		t.Fatalf("share = %+v", sh)
	}
	if len(added) != 2 || added[0] != w.ben || added[1] != w.cat {
		t.Errorf("new recipients = %v, want ben and cat (never the owner)", added)
	}
	for _, u := range []int64{w.ann, w.ben, w.cat} {
		if _, _, err := w.s.Access(ctx, u, sh.ID); err != nil {
			t.Errorf("user %d: %v", u, err)
		}
	}
	if _, via, _ := w.s.Access(ctx, w.ben, sh.ID); via == nil || *via != w.class {
		t.Errorf("ben sees it through the class, got %v", via)
	}
	if _, _, err := w.s.Access(ctx, w.root, sh.ID); !errors.Is(err, journalshare.ErrNotFound) {
		t.Errorf("root (not chosen) = %v", err)
	}
	// Changing the audience: only newly reached people are new.
	_, added, err = w.s.SetShare(ctx, w.ann, w.ws, "e1", []int64{w.cat, w.root}, []int64{w.class})
	must(t, err)
	if len(added) != 1 || added[0] != w.root {
		t.Errorf("added = %v, want root", added)
	}
	// Leaving the group ends ben's view.
	must(t, w.g.Leave(ctx, w.ben, w.class))
	if _, _, err := w.s.Access(ctx, w.ben, sh.ID); !errors.Is(err, journalshare.ErrNotFound) {
		t.Errorf("ben after leaving = %v", err)
	}
}

func TestSharingRefusesForeignEntriesAndGroups(t *testing.T) {
	w := newWorld(t)
	if _, _, err := w.s.SetShare(ctx, w.ann, w.ws, "nope", []int64{w.ben}, nil); !errors.Is(err, journalshare.ErrNotFound) {
		t.Errorf("missing entry = %v", err)
	}
	if _, _, err := w.s.SetShare(ctx, w.ben, w.ws, "e1", []int64{w.cat}, nil); !errors.Is(err, journalshare.ErrNotFound) {
		t.Errorf("someone else's entry = %v", err)
	}
	other, err := w.g.Create(ctx, w.root, "Other", "")
	must(t, err)
	if _, _, err := w.s.SetShare(ctx, w.ann, w.ws, "e1", nil, []int64{other.ID}); !errors.Is(err, journalshare.ErrNotFound) {
		t.Errorf("a group ann is not in = %v", err)
	}
	if _, _, err := w.s.SetShare(ctx, w.ann, w.ws, "e1", []int64{w.ann}, nil); !errors.Is(err, journalshare.ErrInput) {
		t.Errorf("oneself = %v", err)
	}
	// Empty lists stop sharing.
	w.share(t, []int64{w.ben}, nil)
	sh, _, err := w.s.SetShare(ctx, w.ann, w.ws, "e1", nil, nil)
	if err != nil || sh != nil {
		t.Errorf("empty = %v %v", sh, err)
	}
	if got, _ := w.s.ShareOf(ctx, w.ann, w.ws, "e1"); got != nil {
		t.Errorf("share left: %+v", got)
	}
}

func TestPeerCorrectionsTakeTheReviewShape(t *testing.T) {
	w := newWorld(t)
	sh := w.share(t, []int64{w.ben}, nil)
	in := journalshare.CorrectionInput{Start: 4, End: 8, TextHash: journal.TextHash(text), Correction: "bin", Explanation: "gehen takes sein", Kind: "mistake"}
	c, err := w.s.AddCorrection(ctx, *sh, w.ben, in)
	must(t, err)
	a := c.Annotation
	if a == nil || a.Quote != "habe" || a.Prefix != "Ich " || a.Suffix != " gestern" || a.Correction != "bin" || a.Kind != "mistake" || c.Status != "open" {
		t.Fatalf("correction = %+v %+v", c, a)
	}
	if a.ID != "p"+itoa(c.ID) {
		t.Errorf("annotation id = %q", a.ID)
	}
	stale := in
	stale.TextHash = journal.TextHash("old text")
	if _, err := w.s.AddCorrection(ctx, *sh, w.ben, stale); !errors.Is(err, journalshare.ErrChanged) {
		t.Errorf("stale hash = %v", err)
	}
	for _, bad := range []journalshare.CorrectionInput{
		{Start: 8, End: 4, TextHash: in.TextHash, Correction: "x"},
		{Start: 0, End: 999, TextHash: in.TextHash, Correction: "x"},
		{Start: 4, End: 8, TextHash: in.TextHash, Correction: "habe"},
		{Start: 4, End: 8, TextHash: in.TextHash, Correction: ""},
	} {
		if _, err := w.s.AddCorrection(ctx, *sh, w.ben, bad); !errors.Is(err, journalshare.ErrInput) {
			t.Errorf("%+v = %v", bad, err)
		}
	}
	if _, err := w.s.AddCorrection(ctx, *sh, w.ann, in); !errors.Is(err, journalshare.ErrInput) {
		t.Errorf("own entry = %v", err)
	}
	// An unknown kind is a mistake, as in the review.
	odd := in
	odd.Start, odd.End, odd.Kind, odd.Correction = 26, 34, "bogus", "gegangen!"
	c2, err := w.s.AddCorrection(ctx, *sh, w.ben, odd)
	must(t, err)
	if c2.Annotation.Kind != "mistake" {
		t.Errorf("kind = %q", c2.Annotation.Kind)
	}
	// Only the owner decides.
	if _, err := w.s.Decide(ctx, *sh, w.ben, c.ID, "accepted"); !errors.Is(err, journalshare.ErrNotFound) {
		t.Errorf("ben decides = %v", err)
	}
	got, err := w.s.Decide(ctx, *sh, w.ann, c.ID, "accepted")
	must(t, err)
	if got.Status != "accepted" {
		t.Errorf("status = %q", got.Status)
	}
	if _, err := w.s.Decide(ctx, *sh, w.ann, c.ID, "maybe"); !errors.Is(err, journalshare.ErrInput) {
		t.Errorf("bad status = %v", err)
	}
}

func TestCommentsRepliesAndDeletion(t *testing.T) {
	w := newWorld(t)
	sh := w.share(t, []int64{w.ben, w.cat}, nil)
	top, err := w.s.AddComment(ctx, *sh, w.ben, "  Schön geschrieben!  ", 0)
	must(t, err)
	if top.Text != "Schön geschrieben!" {
		t.Errorf("text = %q", top.Text)
	}
	reply, err := w.s.AddComment(ctx, *sh, w.ann, "Danke!", top.ID)
	must(t, err)
	if _, err := w.s.AddComment(ctx, *sh, w.cat, "nested", reply.ID); !errors.Is(err, journalshare.ErrInput) {
		t.Errorf("reply to a reply = %v", err)
	}
	if _, err := w.s.AddComment(ctx, *sh, w.cat, "   ", 0); !errors.Is(err, journalshare.ErrInput) {
		t.Errorf("blank = %v", err)
	}
	list, err := w.s.Comments(ctx, sh.ID, w.cat)
	must(t, err)
	if len(list) != 1 || len(list[0].Replies) != 1 || list[0].Replies[0].Author.Username != "ann" {
		t.Fatalf("comments = %+v", list)
	}
	// cat may not delete ben's comment; ann (the owner) may, replies go with it.
	if err := w.s.DeleteComment(ctx, *sh, w.cat, top.ID); !errors.Is(err, journalshare.ErrNotFound) {
		t.Errorf("cat deletes = %v", err)
	}
	must(t, w.s.DeleteComment(ctx, *sh, w.ann, top.ID))
	if list, _ := w.s.Comments(ctx, sh.ID, w.cat); len(list) != 0 {
		t.Errorf("left: %+v", list)
	}
}

func TestHiddenCommentsShowOnlyToTheirAuthor(t *testing.T) {
	w := newWorld(t)
	sh := w.share(t, []int64{w.ben, w.cat}, nil)
	c, err := w.s.AddComment(ctx, *sh, w.ben, "spam", 0)
	must(t, err)
	_, err = w.db.Exec(`INSERT INTO hidden_content (content_kind, content_id, created_by, created_at) VALUES ('journalComment', ?, ?, 't')`, c.ID, w.root)
	must(t, err)
	if list, _ := w.s.Comments(ctx, sh.ID, w.cat); len(list) != 0 {
		t.Errorf("cat sees a hidden comment")
	}
	if list, _ := w.s.Comments(ctx, sh.ID, w.ben); len(list) != 1 {
		t.Errorf("ben does not see his own")
	}
}

func TestADeletedEntryEndsItsShare(t *testing.T) {
	w := newWorld(t)
	sh := w.share(t, []int64{w.ben}, nil)
	_, err := w.s.AddComment(ctx, *sh, w.ben, "hi", 0)
	must(t, err)
	_, err = w.s.Notify(ctx, []int64{w.ann}, w.ben, sh.ID, journalshare.NoticeComment)
	must(t, err)
	must(t, journal.DeleteEntry(ctx, w.db, w.ann, w.ws, "e1"))
	must(t, w.s.Prune(ctx))
	if _, _, err := w.s.Access(ctx, w.ben, sh.ID); !errors.Is(err, journalshare.ErrNotFound) {
		t.Errorf("after delete = %v", err)
	}
	for _, table := range []string{"journal_shares", "journal_share_targets", "journal_share_comments", "journal_share_notices"} {
		var n int
		must(t, w.db.QueryRow(`SELECT COUNT(*) FROM `+table).Scan(&n))
		if n != 0 {
			t.Errorf("%s keeps %d rows", table, n)
		}
	}
}

func TestListsAndUnshare(t *testing.T) {
	w := newWorld(t)
	sh := w.share(t, nil, []int64{w.class})
	_, err := w.s.AddComment(ctx, *sh, w.ben, "hi", 0)
	must(t, err)
	with, err := w.s.SharedWith(ctx, w.ben)
	must(t, err)
	if len(with) != 1 || with[0].Owner.Username != "ann" || with[0].Title != "Kino" || with[0].Comments != 1 {
		t.Fatalf("shared with ben = %+v", with)
	}
	if with, _ := w.s.SharedWith(ctx, w.cat); len(with) != 0 {
		t.Errorf("cat: %+v", with)
	}
	mine, err := w.s.Mine(ctx, w.ann)
	must(t, err)
	if len(mine) != 1 || mine[0].ID != sh.ID {
		t.Errorf("mine = %+v", mine)
	}
	must(t, w.s.Unshare(ctx, w.ann, w.ws, "e1"))
	if with, _ := w.s.SharedWith(ctx, w.ben); len(with) != 0 {
		t.Errorf("after unshare: %+v", with)
	}
	if err := w.s.Unshare(ctx, w.ann, w.ws, "e1"); !errors.Is(err, journalshare.ErrNotFound) {
		t.Errorf("second unshare = %v", err)
	}
}

func TestOnlyTheFirstUnseenNoticeGoesOut(t *testing.T) {
	w := newWorld(t)
	sh := w.share(t, []int64{w.ben, w.cat}, nil)
	first, err := w.s.Notify(ctx, []int64{w.ben, w.cat}, w.ann, sh.ID, journalshare.NoticeShared)
	must(t, err)
	if len(first) != 2 {
		t.Errorf("first = %v", first)
	}
	again, err := w.s.Notify(ctx, []int64{w.ben, w.ann}, w.cat, sh.ID, journalshare.NoticeComment)
	must(t, err)
	if len(again) != 1 || again[0] != w.ann {
		t.Errorf("again = %v, want ann only (ben has one unseen)", again)
	}
	list, err := w.s.Notices(ctx, w.ben)
	must(t, err)
	if len(list) != 2 || list[0].What != journalshare.NoticeComment || list[0].Username != "cat" || list[0].Title != "Kino" {
		t.Fatalf("notices = %+v", list)
	}
	must(t, w.s.SeeNotices(ctx, w.ben, nil))
	if list, _ := w.s.Notices(ctx, w.ben); len(list) != 0 {
		t.Errorf("after seen: %+v", list)
	}
	next, _ := w.s.Notify(ctx, []int64{w.ben}, w.cat, sh.ID, journalshare.NoticeReply)
	if len(next) != 1 {
		t.Errorf("after seeing, the next goes out: %v", next)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

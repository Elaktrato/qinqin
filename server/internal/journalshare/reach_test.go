package journalshare_test

import (
	"errors"
	"testing"

	"qinqin/internal/groups"
	"qinqin/internal/journal"
	"qinqin/internal/journalshare"
)

// An author who leaves a group stops sharing with it (#424 review). The
// contract says groups "must be the author's active groups"; library shares
// (library.SharedWithSQL) and shared notes (sharednotes.visibleSQL) both
// require the author to still be an active member.
func TestAuthorLeavingTheGroupEndsTheGroupShare(t *testing.T) {
	w := newWorld(t)
	sh := w.share(t, nil, []int64{w.class})
	if _, _, err := w.s.Access(ctx, w.ben, sh.ID); err != nil {
		t.Fatalf("ben before ann leaves: %v", err)
	}
	// ann leaves the class (or a group admin removes her).
	must(t, w.g.Leave(ctx, w.ann, w.class))
	// ann keeps writing in the entry: the share is live.
	if _, err := journal.PutEntry(ctx, w.db, w.ann, w.ws, journal.Entry{ID: "e1", Date: "2026-12-01", Title: "Kino", Text: "private after leaving", Source: "typed"}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.s.Access(ctx, w.ben, sh.ID); !errors.Is(err, journalshare.ErrNotFound) {
		t.Errorf("ben after ann left the class = %v, want ErrNotFound", err)
	}
	// Someone who joins the class only after ann left reads her entry too.
	_, _, err := w.g.SetMember(ctx, w.root, w.class, w.cat, groups.RoleMember)
	must(t, err)
	if _, _, err := w.s.Access(ctx, w.cat, sh.ID); !errors.Is(err, journalshare.ErrNotFound) {
		t.Errorf("cat, who joined after ann left = %v, want ErrNotFound", err)
	} else if err == nil {
		e, _ := w.s.Entry(ctx, *sh)
		t.Logf("cat reads: %q", e.Text)
	}
	list, err := w.s.SharedWith(ctx, w.cat)
	if err == nil && len(list) > 0 {
		t.Errorf("cat's shared list holds ann's entry: %+v", list)
	}
}

// A chosen person reads the share only while they are still the author's
// friend, even when the target row outlived the friendship (rows from before
// unfriending dropped them, or a clean-up that failed; #424 review).
func TestAChosenPersonWhoIsNoLongerAFriendLosesTheShare(t *testing.T) {
	w := newWorld(t)
	sh := w.share(t, []int64{w.cat}, nil)
	if _, _, err := w.s.Access(ctx, w.cat, sh.ID); err != nil {
		t.Fatalf("cat while a friend: %v", err)
	}
	if _, err := w.db.Exec(`DELETE FROM friends WHERE (user_id = ? AND target_id = ?) OR (user_id = ? AND target_id = ?)`,
		w.ann, w.cat, w.cat, w.ann); err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.s.Access(ctx, w.cat, sh.ID); !errors.Is(err, journalshare.ErrNotFound) {
		t.Errorf("cat after the friendship ended = %v, want ErrNotFound", err)
	}
	if list, err := w.s.SharedWith(ctx, w.cat); err != nil || len(list) > 0 {
		t.Errorf("cat's shared list: %+v, %v", list, err)
	}
}

package backup

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"qinqin/internal/sync"
)

// roundCards runs one v2 round of user at server time now, page by page,
// and returns how many cards it shipped and its cursor.
func roundCards(t *testing.T, db *sql.DB, user int64, since string, now time.Time) (int, string) {
	t.Helper()
	req := sync.PageRequest{Since: since, Limit: sync.MaxPageLimit, Only: map[string]bool{"cards": true}, Now: now}
	cards := 0
	for {
		page, err := sync.PullPage(context.Background(), db, user, req, nil)
		if err != nil {
			t.Fatal(err)
		}
		var rows []json.RawMessage
		if err := json.Unmarshal(page.Collections["cards"], &rows); err != nil {
			t.Fatal(err)
		}
		cards += len(rows)
		if !page.More {
			return cards, *page.Cursor
		}
		req = sync.PageRequest{Page: *page.Next, Now: now}
	}
}

// #806: a pull that runs while a long restore is still writing must not
// move the client's cursor past the rows the restore has stamped but not
// yet committed; the next delta pull ships them.
func TestRestoredRowsReachADeltaPullThatRanBeforeTheirCommit(t *testing.T) {
	w := newWorld(t)
	uid := w.AliceUID
	a := openExport(t, w, uid)
	start := time.Now()
	_, cursor := roundCards(t, w.DB, uid, "", start) // the client's last round before the restore
	// The restore has been writing for 40 s (more than the cursor's margin) when the
	// client's next round runs: the rows are stamped, not committed.
	opts := Options{BeforeCommit: func(*sql.Tx) error {
		_, cursor = roundCards(t, w.DB, uid, cursor, start.Add(40*time.Second))
		return nil
	}}
	if _, _, err := Restore(context.Background(), deps(w), uid, 0, a, opts); err != nil {
		t.Fatal(err)
	}
	if n, _ := roundCards(t, w.DB, uid, cursor, start.Add(41*time.Second)); n == 0 {
		t.Fatal("the delta round after the commit shipped no restored card")
	}
}

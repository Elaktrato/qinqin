package ankiimport

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"
	"time"

	"qinqin/internal/sync"
)

// pullDecks runs one v2 round of user 1 in workspace 12 at server time now
// and returns the deck ids it shipped and its cursor.
func pullDecks(t *testing.T, db *sql.DB, since string, now time.Time) ([]string, string) {
	t.Helper()
	page, err := sync.PullPage(context.Background(), db, 1, sync.PageRequest{Since: since, Workspace: 12, Now: now}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if page.More || page.Cursor == nil {
		t.Fatalf("a round of one page expected: more %v", page.More)
	}
	var decks []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(page.Collections["decks"], &decks); err != nil {
		t.Fatal(err)
	}
	ids := make([]string, len(decks))
	for i, d := range decks {
		ids[i] = d.ID
	}
	return ids, *page.Cursor
}

// #806: a pull that runs while a long import is still writing must not
// move the client's cursor past the rows the import has stamped but not
// yet committed; the next delta pull ships them.
func TestWriteRowsReachADeltaPullThatRanBeforeTheirCommit(t *testing.T) {
	db := writeDB(t)
	p, o := samplePlan(t, 1, 12)
	start := time.Now()
	_, cursor := pullDecks(t, db, "", start) // the client's last round before the import
	// The import has been writing for 40 s (more than the cursor's margin) when the
	// client's next round runs: the rows are stamped, not committed.
	beforeCommit = func() {
		got, c := pullDecks(t, db, cursor, start.Add(40*time.Second))
		if len(got) != 0 {
			t.Errorf("a round before the commit shipped decks %v", got)
		}
		cursor = c
	}
	defer func() { beforeCommit = nil }()
	if _, err := Write(context.Background(), db, p, o); err != nil {
		t.Fatal(err)
	}
	got, _ := pullDecks(t, db, cursor, start.Add(41*time.Second))
	if len(got) != 2 {
		t.Fatalf("the delta round after the commit shipped decks %v, want the 2 imported", got)
	}
}

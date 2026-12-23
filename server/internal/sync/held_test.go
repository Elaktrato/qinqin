package sync

import (
	"context"
	"slices"
	"testing"
	"time"

	"qinqin/internal/writehold"
)

// #806: while a long write of the user is open, a round's cursor lags the
// write's start instead of until, on every page of the round; rows the
// write stamped there and commits after the round come in the next one.
// Other users' rounds keep their cursor.
func TestCursorWaitsForAnOpenLongWrite(t *testing.T) {
	sqlDB := coreDB(t)
	now := time.Date(2026, 11, 12, 10, 0, 0, 0, time.UTC)
	put(t, sqlDB, "alpha_rows", 1, "a1", "2026-11-12T09:58:00Z", false)
	put(t, sqlDB, "beta_rows", 1, "b1", "2026-11-12T09:58:01Z", false)
	end := writehold.Begin(sqlDB, 1, now.Add(-2*time.Minute+500*time.Millisecond))
	defer end()

	// A round of two pages, the second read after the write ended: the
	// round keeps the hold it began with.
	first, err := pullPage(context.Background(), sqlDB, 1, PageRequest{Limit: 1, Now: now}, fakeSet(), nil)
	if err != nil || !first.More {
		t.Fatalf("first page: %v more %v", err, first.More)
	}
	end()
	last, err := pullPage(context.Background(), sqlDB, 1, PageRequest{Page: *first.Next, Now: now}, fakeSet(), nil)
	if err != nil || last.More || last.Cursor == nil {
		t.Fatalf("last page: %v more %v", err, last.More)
	}
	if got := cursorTime(t, *last.Cursor); got != "2026-11-12T09:57:30Z" {
		t.Errorf("cursor %s, want 30 s before the write's start", got)
	}
	// The write's row, stamped at its start, commits after that round.
	put(t, sqlDB, "alpha_rows", 1, "late", "2026-11-12T09:58:00Z", false)
	next, err := pullPage(context.Background(), sqlDB, 1, PageRequest{Since: *last.Cursor, Now: now.Add(time.Second)}, fakeSet(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if live, _ := vs(t, next, "alpha"); !slices.Contains(live, "late") {
		t.Errorf("the next round lacks the late row: %s", next.Collections["alpha"])
	}
	if got := cursorTime(t, *next.Cursor); got != "2026-11-12T09:59:31Z" {
		t.Errorf("cursor after the write %s, want 30 s before until", got)
	}

	// Another user's hold changes nothing for user 1.
	defer writehold.Begin(sqlDB, 2, now.Add(-time.Hour))()
	other, err := pullPage(context.Background(), sqlDB, 1, PageRequest{Now: now}, fakeSet(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := cursorTime(t, *other.Cursor); got != "2026-11-12T09:59:30Z" {
		t.Errorf("cursor %s with another user's hold", got)
	}
}

func cursorTime(t *testing.T, s string) string {
	t.Helper()
	var c cursorToken
	if err := decodeToken(cursorPrefix, s, &c); err != nil {
		t.Fatal(err)
	}
	return c.Time
}

package writehold

import (
	"database/sql"
	"testing"
	"time"
)

func TestOldestOpenHoldPerDatabaseAndUser(t *testing.T) {
	db, other := &sql.DB{}, &sql.DB{}
	t0 := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	if _, ok := Oldest(db, 1); ok {
		t.Fatal("a hold before any began")
	}
	endLate := Begin(db, 1, t0.Add(time.Minute))
	endEarly := Begin(db, 1, t0)
	endOther := Begin(other, 1, t0.Add(-time.Hour))
	defer endOther()
	endBob := Begin(db, 2, t0.Add(-time.Hour))
	defer endBob()
	if got, ok := Oldest(db, 1); !ok || !got.Equal(t0) {
		t.Fatalf("oldest %v %v, want %v", got, ok, t0)
	}
	endEarly()
	endEarly() // a second end changes nothing
	if got, ok := Oldest(db, 1); !ok || !got.Equal(t0.Add(time.Minute)) {
		t.Fatalf("after the early end: %v %v", got, ok)
	}
	endLate()
	if _, ok := Oldest(db, 1); ok {
		t.Fatal("a hold after every end")
	}
}

// Package writehold keeps the sync pull's cursor behind long write
// transactions (#806). A pull's cursor lags its round by a fixed margin
// (sync.cursorMargin) because a writer stamps its rows before it commits; a
// transaction that runs longer than that margin (an Anki import of a large
// collection, a restore of a large account) could otherwise commit rows
// stamped before a cursor a round has already handed out, and no later
// delta round would ship them.
//
// Such a writer holds the time from which its stamps start for as long as
// it writes; a round that starts meanwhile puts its cursor before the
// oldest hold of the user. The holds live in this process: the server is
// the database's only writer of user rows.
package writehold

import (
	"database/sql"
	"sync"
	"time"
)

type key struct {
	db   *sql.DB
	user int64
}

var (
	mu    sync.Mutex
	holds = map[key]map[*time.Time]struct{}{}
)

// Begin records that user's rows in db may be written with stamps at or
// after at until end is called. end may be called more than once.
func Begin(db *sql.DB, user int64, at time.Time) (end func()) {
	k := key{db, user}
	t := at.UTC()
	h := &t
	mu.Lock()
	if holds[k] == nil {
		holds[k] = map[*time.Time]struct{}{}
	}
	holds[k][h] = struct{}{}
	mu.Unlock()
	var once sync.Once
	return func() {
		once.Do(func() {
			mu.Lock()
			delete(holds[k], h)
			if len(holds[k]) == 0 {
				delete(holds, k)
			}
			mu.Unlock()
		})
	}
}

// Oldest is the earliest time of user's open holds in db; false when none
// is open.
func Oldest(db *sql.DB, user int64) (time.Time, bool) {
	mu.Lock()
	defer mu.Unlock()
	var oldest time.Time
	found := false
	for h := range holds[key{db, user}] {
		if !found || h.Before(oldest) {
			oldest, found = *h, true
		}
	}
	return oldest, found
}

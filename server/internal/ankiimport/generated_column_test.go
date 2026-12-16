package ankiimport

import (
	"context"
	"os"
	"runtime"
	"testing"
	"time"
)

// An Anki collection is an attacker's SQLite
// file. tables() lets through any "CREATE TABLE", including one whose
// columns are VIRTUAL generated columns: their expression runs at read
// time, so a few-KB file can make each row's guid (read with no length
// guard, unlike flds and tags) as long as SQLite allows (about 1 GB). Any
// user can send it to POST /api/import/anki/preview (no quota: nothing is
// kept), for up to 50,000 notes and the 10-minute import deadline. Here 8
// notes of 32 MiB each keep the test small.
func TestGeneratedColumnsAreRefused(t *testing.T) {
	const perRow = 32 << 20
	c := sampleCollection()
	c.extraSQL = `DROP TABLE notes;
CREATE TABLE notes (id integer primary key, guid text AS (printf('%.*c', 33554432, 'x')) VIRTUAL,
  mid integer not null, mod integer not null, usn integer not null, tags text not null, flds text not null,
  sfld integer not null, csum integer not null, flags integer not null, data text not null);
WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i+1 FROM n WHERE i < 8)
INSERT INTO notes (id, mid, mod, usn, tags, flds, sfld, csum, flags, data)
  SELECT 1768000000000 + i, 1700000000001, 0, 0, '', 'a' || char(31) || 'b' || char(31) || 'c', 0, 0, 0, '' FROM n;`
	path := legacyPackage(t, c, 0)
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	start := time.Now()
	col, err := ReadPackage(context.Background(), path, t.TempDir())
	took := time.Since(start)
	runtime.ReadMemStats(&after)
	alloc := after.TotalAlloc - before.TotalAlloc
	notes := -1
	if col != nil {
		notes = len(col.Notes)
	}
	t.Logf("package %d bytes: err=%v notes=%d, Go allocated %d MiB in %v (SQLite's own C-heap copies not counted)",
		st.Size(), err, notes, alloc>>20, took)
	if err == nil && alloc > 8*perRow/2 {
		t.Errorf("a %d-byte package made the reader allocate %d MiB: a generated column is evaluated and read without a cap", st.Size(), alloc>>20)
	}
}

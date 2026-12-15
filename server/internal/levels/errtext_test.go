package levels_test

import (
	"context"
	"strings"
	"testing"

	"qinqin/internal/dbtest"
	"qinqin/internal/levels"
)

// A failing lookup names the scheme, never the level name the request carried.
func TestEntryIDsErrorLeavesOutTheLevelName(t *testing.T) {
	sqlDB := dbtest.Open(t)
	sqlDB.Close()
	const typed = "typed-level-marker"
	_, err := levels.EntryIDs(context.Background(), sqlDB, 1, typed)
	if err == nil {
		t.Fatal("no error on a closed database")
	}
	if strings.Contains(err.Error(), typed) {
		t.Errorf("error %q carries the level name", err)
	}
}

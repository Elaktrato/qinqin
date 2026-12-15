package api_test

import (
	"testing"

	"qinqin/internal/api"
)

// waitForJobs counts the test server's background goroutines (the storage
// scan that the user overview and the admin dashboard start, staged pack
// imports, ...) and waits for them when the test ends. Call it after
// dbtest.Open: cleanups run last in, first out, so the wait comes before the
// database closes and its temporary directory is removed. Without it a scan
// still holding a connection can write the -wal/-shm files while the
// directory is being removed ("directory not empty"). Not for a server whose
// background context outlives the test (WithStageSweeper with a context the
// test does not cancel): the wait would never end. A later
// WithBackgroundGroup in the same options replaces this group, and then
// nothing is waited for.
func waitForJobs(t testing.TB) api.Option {
	t.Helper()
	jobs := &api.Jobs{}
	t.Cleanup(jobs.Wait)
	return api.WithBackgroundGroup(jobs)
}

package api

import (
	"testing"
	"time"
)

// A background job that panics is logged and leaves the group: the server
// keeps running and shutdown does not wait for it forever (#596).
func TestPanickingJobLeavesTheGroup(t *testing.T) {
	var jobs Jobs
	if !jobs.start(func() { panic("job exploded") }) {
		t.Fatal("an open group refused the job")
	}
	done := make(chan struct{})
	go func() { jobs.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the panicking job never left the group")
	}
}

// Without a group, goBackground still recovers a panicking job.
func TestGoBackgroundWithoutGroupRecoversAPanic(t *testing.T) {
	s := &server{}
	ran := make(chan struct{})
	s.goBackground(func() {
		defer close(ran)
		panic("job exploded")
	})
	select {
	case <-ran:
	case <-time.After(5 * time.Second):
		t.Fatal("the job did not run")
	}
}

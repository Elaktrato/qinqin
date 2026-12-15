package main

import (
	"testing"
	"time"
)

// A janitor whose function panics leaves the janitor group, so serve's
// shutdown does not wait for it, and the panic does not end the process (#596).
func TestRunJanitorRecoversAPanic(t *testing.T) {
	var in instance
	in.runJanitor(func() { panic("janitor exploded") })
	done := make(chan struct{})
	go func() { in.janitors.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("the panicking janitor never left the group")
	}
}

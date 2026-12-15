// Package periodic runs the server's background jobs that repeat on an
// interval (the janitors, the reminder and mail passes, the watches): one
// loop for all of them, so each starts, stops and survives a panic the same
// way (#596).
package periodic

import (
	"context"
	"errors"
	"fmt"
	"log"
	"runtime/debug"
	"time"
)

// Job is one periodic task.
type Job struct {
	// Name says which job a log line is about ("auth janitor").
	Name string
	// Every is the pause between the end of one pass and the start of the
	// next; a slow pass never makes passes pile up.
	Every time.Duration
	// Delay makes the first pass wait one interval; without it the first
	// pass runs at once.
	Delay bool
	// Pass is one run of the job. A panic in it is recovered and logged with
	// its stack, and the job keeps its schedule.
	Pass func(ctx context.Context)
	// Logf receives the panic lines; nil logs with log.Printf.
	Logf func(string, ...any)
}

// Run runs Pass on the schedule until ctx ends. It returns once ctx is done
// and the pass under way, if any, has returned.
func (j Job) Run(ctx context.Context) {
	if j.Every <= 0 {
		panic("periodic: " + j.Name + ": Every must be positive")
	}
	if !j.Delay {
		j.Once(ctx)
	}
	t := time.NewTimer(j.Every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if ctx.Err() != nil {
			return
		}
		j.Once(ctx)
		t.Reset(j.Every)
	}
}

// Once runs one pass and reports whether it returned normally (false: it
// panicked, and the panic was logged).
func (j Job) Once(ctx context.Context) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			logf := j.Logf
			if logf == nil {
				logf = log.Printf
			}
			logf("%s: pass panicked: %v\n%s", j.Name, r, debug.Stack())
			ok = false
		}
	}()
	j.Pass(ctx)
	return true
}

// ErrPanicked is the error Call returns for a function that panicked.
var ErrPanicked = errors.New("panicked")

// Call runs fn and turns a panic in it into an error wrapping ErrPanicked,
// after logging it with its stack under name: for a background job that
// must clear its own busy flag whatever happens to its work.
func Call(name string, logf func(string, ...any), fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if logf == nil {
				logf = log.Printf
			}
			logf("%s: panicked: %v\n%s", name, r, debug.Stack())
			err = fmt.Errorf("%s: %w: %v", name, ErrPanicked, r)
		}
	}()
	return fn()
}

// Recover runs fn and recovers a panic in it, logging it under name, and
// reports whether fn returned normally: for the one-off background
// goroutines that are not periodic, and for each item a worker loop takes
// (one bad item must not stop the worker for good).
func Recover(name string, logf func(string, ...any), fn func()) (ok bool) {
	defer func() {
		if r := recover(); r != nil {
			if logf == nil {
				logf = log.Printf
			}
			logf("%s: panicked: %v\n%s", name, r, debug.Stack())
			ok = false
		}
	}()
	fn()
	return true
}

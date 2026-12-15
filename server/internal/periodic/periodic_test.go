package periodic

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

// recorder collects log lines.
type recorder struct {
	mu    sync.Mutex
	lines []string
}

func (r *recorder) logf(f string, a ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lines = append(r.lines, fmt.Sprintf(f, a...))
}

func (r *recorder) all() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.lines...)
}

func TestRunFirstPassAtOnceAndKeepsGoingAfterAPanic(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	rec := &recorder{}
	passes := make(chan int, 8)
	n := 0
	job := Job{Name: "test job", Every: time.Millisecond, Logf: rec.logf, Pass: func(context.Context) {
		n++
		select {
		case passes <- n:
		default: // the test stopped reading: never block the loop
		}
		if n == 1 {
			panic("boom")
		}
	}}
	done := make(chan struct{})
	go func() { job.Run(ctx); close(done) }()
	for want := 1; want <= 3; want++ {
		if got := <-passes; got != want {
			t.Fatalf("pass %d, want %d", got, want)
		}
	}
	cancel()
	<-done
	lines := rec.all()
	if len(lines) != 1 || !strings.Contains(lines[0], "test job: pass panicked: boom") || !strings.Contains(lines[0], "goroutine") {
		t.Fatalf("log lines = %q, want one panic line with a stack", lines)
	}
}

func TestRunDelayWaitsOneInterval(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	ran := false
	done := make(chan struct{})
	go func() {
		Job{Name: "delayed", Every: time.Hour, Delay: true, Pass: func(context.Context) { ran = true }}.Run(ctx)
		close(done)
	}()
	cancel()
	<-done
	if ran {
		t.Fatal("a delayed job ran before its first interval")
	}
}

func TestRunStopsWhenContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	passes := 0
	Job{Name: "stopped", Every: time.Millisecond, Pass: func(context.Context) { passes++ }}.Run(ctx)
	if passes != 1 {
		t.Fatalf("passes = %d, want only the immediate one", passes)
	}
}

func TestRunRefusesNoInterval(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Run with Every 0 did not panic")
		}
	}()
	Job{Name: "bad", Pass: func(context.Context) {}}.Run(context.Background())
}

func TestOnceReportsAPanic(t *testing.T) {
	rec := &recorder{}
	j := Job{Name: "once", Logf: rec.logf}
	j.Pass = func(context.Context) {}
	if !j.Once(context.Background()) {
		t.Fatal("a normal pass reported a panic")
	}
	j.Pass = func(context.Context) { panic("x") }
	if j.Once(context.Background()) {
		t.Fatal("a panicking pass reported success")
	}
	if len(rec.all()) != 1 {
		t.Fatalf("log lines = %q", rec.all())
	}
}

func TestRecoverLogsAndReturns(t *testing.T) {
	rec := &recorder{}
	Recover("one-off", rec.logf, func() { panic("bad") })
	lines := rec.all()
	if len(lines) != 1 || !strings.Contains(lines[0], "one-off: panicked: bad") {
		t.Fatalf("log lines = %q", lines)
	}
	ran := false
	Recover("fine", rec.logf, func() { ran = true })
	if !ran || len(rec.all()) != 1 {
		t.Fatal("Recover changed a normal call")
	}
}

func TestCallTurnsAPanicIntoAnError(t *testing.T) {
	rec := &recorder{}
	err := Call("job", rec.logf, func() error { panic("bad") })
	if !errors.Is(err, ErrPanicked) || !strings.Contains(err.Error(), "bad") {
		t.Fatalf("err = %v", err)
	}
	if len(rec.all()) != 1 {
		t.Fatalf("log lines = %q", rec.all())
	}
	want := errors.New("plain")
	if err := Call("job", rec.logf, func() error { return want }); err != want {
		t.Fatalf("err = %v, want the function's own error", err)
	}
}

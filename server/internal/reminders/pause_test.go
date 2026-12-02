package reminders

import (
	"context"
	"testing"
	"time"
)

// Maintenance (#340): a paused tick sends nothing; the reminder still due
// goes out on the first tick after the pause.
func TestPausedTickSendsNothingAndResumes(t *testing.T) {
	w := newWorld(t, emailOnly)
	ctx := context.Background()
	paused := true
	w.s.Paused = func(context.Context) bool { return paused }
	w.s.Tick(ctx)
	if len(w.mail.sent) != 0 {
		t.Fatalf("sent %d while paused", len(w.mail.sent))
	}
	paused = false
	w.now = w.now.Add(10 * time.Minute)
	w.s.Tick(ctx)
	if len(w.mail.sent) != 1 {
		t.Fatalf("sent %d after the pause, want 1", len(w.mail.sent))
	}
}

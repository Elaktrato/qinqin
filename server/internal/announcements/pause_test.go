package announcements_test

import (
	"context"
	"testing"
	"time"

	"qinqin/internal/announcements"
)

// Maintenance (#340): a paused pass mails nobody; the next pass after the
// pause sends what is due.
func TestPausedMailerSendsNothingAndResumes(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.verify(t, w.ann, "ann@example.org", true)
	f := &fakeSender{cap: -1}
	paused := true
	m := &announcements.Mailer{DB: w.db, Mail: f, Now: func() time.Time { return w.now }, Paused: func(context.Context) bool { return paused }}
	w.server(t, announcements.Input{Audience: "all", Title: "Exam", Body: "Friday", Email: true})
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if len(f.sent) != 0 {
		t.Fatalf("mailed %d while paused", len(f.sent))
	}
	paused = false
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if len(f.sent) == 0 {
		t.Fatal("nothing mailed after the pause")
	}
}

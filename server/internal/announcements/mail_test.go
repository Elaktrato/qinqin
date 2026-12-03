package announcements_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	"qinqin/internal/announcements"
	"qinqin/internal/mail"
)

type sent struct {
	user       int64
	to, title  string
	link, text string
}

type fakeSender struct {
	off   bool
	cap   int // sends before ErrCapped; <0: no cap
	fail  map[int64]bool
	sent  []sent
	langs map[int64]string // the recipient's stored interface language
}

func (f *fakeSender) Configured(context.Context) bool { return !f.off }

func (f *fakeSender) SendAnnouncement(_ context.Context, userID int64, to, link string, pick func(string) (string, string)) error {
	if f.cap == 0 {
		return mail.ErrCapped
	}
	f.cap--
	if f.fail[userID] {
		return fmt.Errorf("smtp refused")
	}
	title, text := pick(f.langs[userID])
	f.sent = append(f.sent, sent{userID, to, title, link, text})
	return nil
}

func (w *world) verify(t *testing.T, id int64, email string, verified bool) {
	t.Helper()
	at := any(nil)
	if verified {
		at = "2026-11-01T00:00:00Z"
	}
	if _, err := w.db.Exec(`UPDATE users SET email = ?, email_norm = ?, email_verified_at = ? WHERE id = ?`, email, email, at, id); err != nil {
		t.Fatal(err)
	}
}

func users(s []sent) []int64 {
	var out []int64
	for _, x := range s {
		out = append(out, x.user)
	}
	return out
}

func TestMailRun(t *testing.T) {
	w := newWorld(t)
	w.verify(t, w.ann, "ann@example.org", true)
	w.verify(t, w.ben, "ben@example.org", true)
	w.verify(t, w.cat, "cat@example.org", true)
	w.verify(t, w.dan, "dan@example.org", false) // unverified: never mailed
	w.verify(t, w.pia, "pia@example.org", true)  // asked to join the class: not in it
	f := &fakeSender{cap: -1, langs: map[int64]string{w.ben: "de-AT"}}
	m := &announcements.Mailer{DB: w.db, Mail: f, PublicURL: func(context.Context) string { return "https://q.example.org" }, Now: func() time.Time { return w.now }}

	class := w.server(t, announcements.Input{Audience: "groups", GroupIDs: []int64{w.class}, Title: "Exam", Body: "Friday", Email: true,
		Translations: []announcements.Text{{Lang: "de", Title: "Prüfung", Body: "Freitag"}}})
	later := w.server(t, announcements.Input{Audience: "all", Title: "Later", Email: true, StartsAt: ptr("2026-12-05T00:00:00Z")})
	w.server(t, announcements.Input{Audience: "all", Title: "No mail"})
	if err := m.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := users(f.sent); !slices.Equal(got, []int64{w.ann, w.ben}) {
		t.Fatalf("the class's mail went to %v", got)
	}
	if f.sent[0].title != "Exam" || f.sent[0].text != "Friday" || f.sent[1].title != "Prüfung" || f.sent[1].link != "https://q.example.org/announcements" {
		t.Errorf("texts: %+v", f.sent)
	}
	if a, _ := w.s.Get(ctx, announcements.ServerScope, class.ID); !a.MailDone {
		t.Error("the class's mail run is not done")
	}
	// A done run never mails again, even to someone who joins later.
	if err := w.g.Accept(ctx, w.pia, w.class); err != nil {
		t.Fatal(err)
	}
	f.sent = nil
	m.Tick(ctx)
	if len(f.sent) != 0 {
		t.Errorf("a second pass mailed %v", users(f.sent))
	}

	// The everyone announcement starts; the cap stops it after two and the
	// next pass continues from the cursor; a dismissed user is skipped; a
	// failed send is not retried.
	w.now = w.now.AddDate(0, 0, 5)
	if err := w.s.Dismiss(ctx, w.cat, later.ID); err != nil {
		t.Fatal(err)
	}
	f.cap, f.fail = 2, map[int64]bool{w.ben: true}
	m.Tick(ctx)
	if got := users(f.sent); !slices.Equal(got, []int64{w.ann}) {
		t.Fatalf("capped pass mailed %v", got)
	}
	f.cap = -1
	m.Tick(ctx)
	if got := users(f.sent); !slices.Equal(got, []int64{w.ann, w.pia}) {
		t.Fatalf("after the cap: %v", got)
	}
}

func TestMailRunStops(t *testing.T) {
	w := newWorld(t)
	w.verify(t, w.ann, "ann@example.org", true)
	w.verify(t, w.ben, "ben@example.org", true)
	f := &fakeSender{cap: 1}
	m := &announcements.Mailer{DB: w.db, Mail: f, Now: func() time.Time { return w.now }}
	ends := w.server(t, announcements.Input{Audience: "all", Title: "Short", Email: true, EndsAt: ptr("2026-12-02T11:00:00Z")})
	off := w.server(t, announcements.Input{Audience: "all", Title: "Off", Email: true})
	m.Tick(ctx) // one mail of "Short", then capped
	w.now = w.now.Add(2 * time.Hour)
	if _, err := w.s.Update(ctx, w.root, announcements.ServerScope, off.ID, announcements.Patch{Email: ptr(false)}); err != nil {
		t.Fatal(err)
	}
	f.cap = -1
	m.Tick(ctx)
	if got := users(f.sent); !slices.Equal(got, []int64{w.ann}) {
		t.Errorf("mailed %v", got)
	}
	if a, _ := w.s.Get(ctx, announcements.ServerScope, ends.ID); !a.MailDone {
		t.Error("an ended announcement's run is not done")
	}
	// Mail not configured: nothing happens.
	f.off = true
	if _, err := w.s.Update(ctx, w.root, announcements.ServerScope, off.ID, announcements.Patch{Email: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	f.sent = nil
	m.Tick(ctx)
	if len(f.sent) != 0 {
		t.Errorf("unconfigured mail sent %v", users(f.sent))
	}
}

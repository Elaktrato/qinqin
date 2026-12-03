package mail

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"qinqin/internal/mail/mailtest"
)

func TestRenderInactivity(t *testing.T) {
	dis := time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC)
	del := time.Date(2027, 2, 10, 23, 30, 0, 0, time.UTC)
	m, err := RenderInactivity(KindInactiveWarning, "en", "words.example.org", InactivityData{Username: "alice", Link: "https://words.example.org/login", DisableOn: &dis, DeleteOn: &del})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m.Body, "On 2027-01-10, your account will be disabled.\nOn 2027-02-10, your account and all its data will be deleted.") ||
		!strings.Contains(m.Body, "Hello alice,") || !strings.Contains(m.Body, "https://words.example.org/login") {
		t.Errorf("warning body %q", m.Body)
	}
	if strings.Contains(m.Subject, "alice") || strings.Contains(m.Subject, "http") {
		t.Errorf("subject names the user or a link: %q", m.Subject)
	}
	// A notice names the deletion date only; without one, the data is kept.
	m, _ = RenderInactivity(KindInactiveDisabled, "en", "s", InactivityData{Username: "a", DisableOn: &dis, DeleteOn: &del})
	if strings.Contains(m.Body, "2027-01-10") || !strings.Contains(m.Body, "2027-02-10") {
		t.Errorf("notice body %q", m.Body)
	}
	m, _ = RenderInactivity(KindInactiveDisabled, "de", "s", InactivityData{Username: "a"})
	if !strings.Contains(m.Body, "Deine Daten bleiben vorerst erhalten.") {
		t.Errorf("de notice without deletion %q", m.Body)
	}
	m, _ = RenderInactivity(KindInactiveWarning, "ja", "s", InactivityData{Username: "a", DeleteOn: &del})
	if !strings.Contains(m.Body, "2027-02-10にアカウントとそのすべてのデータが削除されます。") {
		t.Errorf("ja warning %q", m.Body)
	}
	if _, err := RenderInactivity(KindInactiveWarning, "en", "s", InactivityData{Username: "a"}); err == nil {
		t.Error("a warning without a date rendered")
	}
	if _, err := RenderInactivity(KindTest, "en", "s", InactivityData{}); err == nil {
		t.Error("another kind rendered")
	}
}

func TestSendInactivityCountsAgainstTheCap(t *testing.T) {
	fake, err := mailtest.New(mailtest.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer fake.Close()
	sink := &logSink{}
	s := svcFor(t, fake, sink)
	s.GlobalPerHour = 1
	del := time.Date(2027, 2, 10, 0, 0, 0, 0, time.UTC)
	ctx := context.Background()
	if err := s.SendInactivity(ctx, KindInactiveWarning, 7, "alice@example.org", InactivityData{Username: "alice", DeleteOn: &del}); err != nil {
		t.Fatal(err)
	}
	if len(fake.Messages()) != 1 {
		t.Fatalf("%d messages", len(fake.Messages()))
	}
	if err := s.SendInactivity(ctx, KindInactiveWarning, 8, "bob@example.org", InactivityData{Username: "bob", DeleteOn: &del}); !errors.Is(err, ErrCapped) {
		t.Errorf("over the cap: %v", err)
	}
	if strings.Contains(sink.all(), "example.org>") || strings.Contains(sink.all(), "alice@") {
		t.Errorf("the log names an address: %s", sink.all())
	}
	var nilSvc *Service
	if err := nilSvc.SendInactivity(ctx, KindInactiveWarning, 1, "a@b", InactivityData{DeleteOn: &del}); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("nil service: %v", err)
	}
}

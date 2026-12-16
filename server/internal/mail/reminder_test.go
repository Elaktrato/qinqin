package mail

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"qinqin/internal/mail/mailtest"
)

func TestComposeListUnsubscribeHeaders(t *testing.T) {
	m := Message{To: "a@example.org", Subject: "s", Body: "b", ListUnsubscribe: "https://words.example.org/api/reminders/unsubscribe?t=v1.1.abc"}
	raw, err := Compose(Sender{Address: "q@example.org"}, m, t0(), strings.NewReader(strings.Repeat("x", 16)))
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if !strings.Contains(s, "List-Unsubscribe: <https://words.example.org/api/reminders/unsubscribe?t=v1.1.abc>\r\n") ||
		!strings.Contains(s, "List-Unsubscribe-Post: List-Unsubscribe=One-Click\r\n") {
		t.Fatalf("headers missing:\n%s", s)
	}
	for _, bad := range []string{"http://x.example/u", "https://x.example/u>\r\nBcc: z@example.org", "not a url", "https://x.example/ u"} {
		m.ListUnsubscribe = bad
		if _, err := Compose(Sender{Address: "q@example.org"}, m, t0(), strings.NewReader(strings.Repeat("x", 16))); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	m.ListUnsubscribe = ""
	raw, _ = Compose(Sender{Address: "q@example.org"}, m, t0(), strings.NewReader(strings.Repeat("x", 16)))
	if strings.Contains(string(raw), "List-Unsubscribe") {
		t.Fatal("a mail without the link must not carry the header")
	}
}

func TestRenderReminderCountsOnly(t *testing.T) {
	d := ReminderData{Site: "words.example.org", Link: "https://words.example.org/study", Unsubscribe: "https://words.example.org/api/reminders/unsubscribe?t=T",
		Items: []ReminderItem{{Kind: "due", Count: 12}, {Kind: "goal"}, {Kind: "streak", Count: 1}}}
	m, err := RenderReminder("en", d)
	if err != nil {
		t.Fatal(err)
	}
	if m.Subject != "Your qinqin study reminder" {
		t.Errorf("subject %q", m.Subject)
	}
	for _, want := range []string{"12 cards are due for review.", "Your daily goal is not met yet today.", "Your streak is at risk: 1 day.", d.Link, d.Unsubscribe, "Settings, Notifications"} {
		if !strings.Contains(m.Body, want) {
			t.Errorf("body lacks %q:\n%s", want, m.Body)
		}
	}
	d.Items = []ReminderItem{{Kind: "due", Count: 1}}
	m, _ = RenderReminder("en", d)
	if !strings.Contains(m.Body, "1 card is due for review.") || strings.Contains(m.Body, "goal") {
		t.Errorf("one item:\n%s", m.Body)
	}
	if _, err := RenderReminder("en", ReminderData{}); err == nil {
		t.Error("a reminder with nothing to say must not render")
	}
	if _, err := RenderReminder("xx", d); err != nil {
		t.Errorf("an unknown language falls back to en: %v", err)
	}
}

func TestSendReminderDeliversWithHeaders(t *testing.T) {
	fake, _ := mailtest.New(mailtest.Options{})
	defer fake.Close()
	sink := &logSink{}
	svc := svcFor(t, fake, sink)
	err := svc.SendReminder(context.Background(), 0, "ann@example.org", ReminderData{Items: []ReminderItem{{Kind: "due", Count: 3}}, Unsubscribe: "https://words.example.org/api/reminders/unsubscribe?t=T"})
	if err != nil {
		t.Fatal(err)
	}
	got := fake.Messages()
	if len(got) != 1 || got[0].To[0] != "ann@example.org" || !strings.Contains(got[0].Data, "List-Unsubscribe-Post: List-Unsubscribe=One-Click") {
		t.Fatalf("%+v", got)
	}
	if strings.Contains(sink.all(), "ann@example.org") {
		t.Fatalf("the address was logged: %s", sink.all())
	}
	svc.GlobalPerHour = 1
	if err := svc.SendReminder(context.Background(), 0, "ann@example.org", ReminderData{Items: []ReminderItem{{Kind: "due", Count: 3}}}); !errors.Is(err, ErrCapped) {
		t.Fatalf("second send over the cap: %v", err)
	}
	var none *Service
	if err := none.SendReminder(context.Background(), 0, "a@example.org", ReminderData{}); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("nil service: %v", err)
	}
}

func TestSendReminderOverHTTPPublicURLOmitsListUnsubscribeButKeepsBodyLink(t *testing.T) {
	fake, _ := mailtest.New(mailtest.Options{})
	defer fake.Close()
	svc := svcFor(t, fake, &logSink{})
	link := "http://words.example.org/api/reminders/unsubscribe?t=T"
	err := svc.SendReminder(context.Background(), 0, "ann@example.org", ReminderData{Items: []ReminderItem{{Kind: "due", Count: 3}}, Unsubscribe: link})
	if err != nil {
		t.Fatalf("an http public URL must still deliver: %v", err)
	}
	got := fake.Messages()
	if len(got) != 1 || strings.Contains(got[0].Data, "List-Unsubscribe") {
		t.Fatalf("headers must be omitted over http: %+v", got)
	}
	if !strings.Contains(got[0].Data, "http://words.example.org/api/reminders/unsubscribe?t=3DT") { // quoted-printable "="
		t.Fatalf("the body keeps the unsubscribe link: %s", got[0].Data)
	}
}

func t0() time.Time { return time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC) }

// A reminder mail follows the workspaces it counts when they agree (#297,
// docs/contracts/settings/interface-language.json "reminder"); otherwise, or
// with none named, the account's setting.
func TestSendReminderFollowsTheWorkspacesLanguage(t *testing.T) {
	withCatalogue(t, "de", map[string]string{"mail.reminder.subject": "Zeit zum Lernen"})
	fake, _ := mailtest.New(mailtest.Options{})
	defer fake.Close()
	svc := svcFor(t, fake, &logSink{})
	if _, err := svc.Store.DB.Exec(`INSERT INTO users (id, username, hash, updated_at, interface_language) VALUES (1, 'a', 'h', 't', 'en')`); err != nil {
		t.Fatal(err)
	}
	for i, c := range []struct {
		workspaces []string
		german     bool
	}{
		{nil, false},                 // no workspace named: the account's en
		{[]string{"de"}, true},       // one workspace in German
		{[]string{"de", "de"}, true}, // two that agree
		{[]string{"de", ""}, false},  // one follows the account: they differ
	} {
		d := ReminderData{Items: []ReminderItem{{Kind: "due", Count: 3}}, Workspaces: c.workspaces}
		if err := svc.SendReminder(context.Background(), 1, "ann@example.org", d); err != nil {
			t.Fatal(err)
		}
		got := fake.Messages()[i].Data
		if german := strings.Contains(got, "Zeit zum Lernen"); german != c.german {
			t.Errorf("workspaces %q: german %v, want %v", c.workspaces, german, c.german)
		}
	}
}

// The server's own name (#339, internal/branding) names the site in the
// mails instead of the host of the public URL.
func TestMailsNameTheServerByItsBrandedName(t *testing.T) {
	fake, _ := mailtest.New(mailtest.Options{})
	defer fake.Close()
	svc := svcFor(t, fake, &logSink{})
	send := func() string {
		if err := svc.SendReminder(context.Background(), 0, "ann@example.org", ReminderData{Items: []ReminderItem{{Kind: "due", Count: 3}}}); err != nil {
			t.Fatal(err)
		}
		got := fake.Messages()
		return got[len(got)-1].Data
	}
	if got := send(); !strings.Contains(got, "words.example.org") {
		t.Fatalf("without a name the host names the site: %s", got)
	}
	if _, err := svc.Store.DB.Exec(`UPDATE branding SET name = 'Acme Chinese' WHERE id = 1`); err != nil {
		t.Fatal(err)
	}
	if got := send(); !strings.Contains(got, "Acme Chinese") {
		t.Fatalf("the name names the site: %s", got)
	}
}

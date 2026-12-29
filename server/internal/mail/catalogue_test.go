package mail

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"qinqin/internal/i18n"
	"qinqin/internal/mail/mailtest"
)

var allKinds = []Kind{KindReset, KindLoginCode, KindMFACode, KindConfirmChange, KindVerifyEmail, KindTest, KindEmailChanged, KindReminder, KindOffsiteFailed, KindPasswordChangeRequired, KindSignedOut, KindSignedOutTokens, KindAnnouncement,
	KindRegistrationWaiting, KindRegistrationApproved, KindRegistrationApprovedProvider, KindRegistrationDenied,
	KindInactiveWarning, KindInactiveDisabled, KindJournalActivity, KindEmailChangeConfirm, KindEmailRemoveConfirm, KindEmailRemoved}

// lineKinds are the body-only lines the reminder mail is built from.
var lineKinds = []Kind{"reminder_due", "reminder_goal", "reminder_streak", "reminder_test", "reminder_page_ask", "reminder_page_button", "reminder_page_done", "registration_note", "inactive_disable_on", "inactive_delete_on", "inactive_kept"}

// The English mails are byte-identical to the text/template versions they
// replaced, except the reset mail's hour, which is now a real plural.
func TestEnglishMailsKeepTheirText(t *testing.T) {
	d := TemplateData{Site: "words.example.org", Link: "https://words.example.org/reset#t=abc", Code: "123456", Minutes: 10, Hours: 1, Lines: "3 cards are due.", Unsubscribe: "https://words.example.org/u?t=T",
		Title: "Maintenance on Sunday", Text: "The server is down from 8 to 9.\nSee https://status.example.org", User: "alice", Address: "new@example.org", Provider: "Keycloak"}
	want := map[Kind][2]string{
		KindReset:                        {"Reset your qinqin password", "Someone asked to reset the password of your words.example.org account.\n\nOpen this link within 1 hour to choose a new password:\n\nhttps://words.example.org/reset#t=abc\n\nIf this was not you, ignore this message: nothing changes until the link is used.\n"},
		KindLoginCode:                    {"Your qinqin sign-in code", "Your sign-in code for words.example.org is:\n\n123456\n\nIt is valid for 10 minutes and works once.\n\nIf this was not you, ignore this message and do not share the code with anyone.\n"},
		KindMFACode:                      {"Your qinqin two-step code", "Your two-step check code for words.example.org is:\n\n123456\n\nIt is valid for 10 minutes and works once.\n\nIf this was not you, someone knows your password: change it and ignore this code.\n"},
		KindConfirmChange:                {"Confirm a change to your qinqin account", "Your code to confirm a change to your words.example.org account (such as a new access token, a passkey or deleting the account) is:\n\n123456\n\nIt is valid for 10 minutes and works once.\n\nIf you did not ask for it, someone is signed in to your account: sign out everywhere in Settings, Account, change your password and ignore this code.\n"},
		KindVerifyEmail:                  {"Confirm your email address for qinqin", "Confirm this email address for your words.example.org account with this code:\n\n123456\n\nIt is valid for 10 minutes.\n\nIf this was not you, ignore this message: the address stays unconfirmed.\n"},
		KindTest:                         {"qinqin test message", "This is a test message from words.example.org. Email delivery works.\n\nIf this was not you, ignore this message: it was sent by an administrator of the site.\n"},
		KindReminder:                     {"Your qinqin study reminder", "Hello from words.example.org.\n\n3 cards are due.\n\nOpen qinqin: https://words.example.org/reset#t=abc\n\nYou get this email because you turned on study reminders. Stop these emails with one click: https://words.example.org/u?t=T\n\nYou can also change them in Settings, Notifications.\n"},
		KindOffsiteFailed:                {"qinqin off-site backup failed", "The scheduled off-site backup of words.example.org failed.\n\nOpen Settings, Admin, Backup to see why and to start it again. Until a backup succeeds, the newest copy on the backup storage is older than planned.\n\nYou get this email because you are an administrator of words.example.org.\n"},
		KindAnnouncement:                 {"An announcement from words.example.org", "words.example.org has an announcement for you.\n\nMaintenance on Sunday\n\nThe server is down from 8 to 9.\nSee https://status.example.org\n\nOpen qinqin: https://words.example.org/reset#t=abc\n\nYou get this email because you have an account on words.example.org and an administrator sent this announcement by email.\n"},
		KindInactiveWarning:              {"Your words.example.org account will be removed if you do not sign in", "Hello alice,\n\nyour account on words.example.org has not been used for a long time. The administrators of words.example.org remove accounts that are not used.\n\n3 cards are due.\n\nTo keep your account, sign in before that date: https://words.example.org/reset#t=abc\nSigning in once is enough.\n\nIf you no longer need the account, you do not have to do anything.\n"},
		KindInactiveDisabled:             {"Your words.example.org account was disabled", "Hello alice,\n\nyour account on words.example.org was disabled because it was not used for a long time. You can no longer sign in with it.\n\n3 cards are due.\n\nTo use it again, ask an administrator of words.example.org to enable it.\n"},
		KindJournalActivity:              {"New activity on shared journal entries", "On words.example.org, someone shared a journal entry with you, or answered on one you shared or commented on.\n\nOpen qinqin: https://words.example.org/reset#t=abc\n\nYou get this email because email reminders are on. You can change them in Settings, Notifications.\n"},
		KindPasswordChangeRequired:       {"Choose a new qinqin password", "An administrator of words.example.org requires you to choose a new password.\n\nYou were signed out on every device, and your access tokens were revoked. The next time you sign in with your password, you will be asked to choose a new one. Passkeys keep working: if you sign in with a passkey, you choose the new password right after.\n\nIf you cannot sign in, use \"Forgot password?\" on the sign-in page or ask your administrator.\n"},
		KindSignedOut:                    {"You were signed out of qinqin", "An administrator of words.example.org signed you out on every device.\n\nSign in again to continue. Your password and passkeys did not change.\n\nIf you did not expect this, ask your administrator.\n"},
		KindSignedOutTokens:              {"You were signed out of qinqin", "An administrator of words.example.org signed you out on every device.\n\nYour access tokens were revoked too: scripts and tools that used one need a new token (Settings, Account).\n\nSign in again to continue. Your password and passkeys did not change.\n\nIf you did not expect this, ask your administrator.\n"},
		KindRegistrationWaiting:          {"A sign-up is waiting on qinqin", "Someone asked for an account on words.example.org.\n\nOpen Settings, Admin, Sign-ups to approve or deny it. A sign-up that nobody decides is deleted after 30 days.\n\nYou get this email because you are an administrator of words.example.org. You get at most one of these emails an hour.\n"},
		KindRegistrationApproved:         {"Your qinqin account was approved", "Your sign-up on words.example.org was approved. You can sign in now with the username and password you chose.\n\nIf you did not sign up, ignore this message.\n"},
		KindRegistrationApprovedProvider: {"Your qinqin account was approved", "Your sign-up on words.example.org was approved. Sign in now with Keycloak, as you did when you signed up.\n\nIf you did not sign up, ignore this message.\n"},
		KindRegistrationDenied:           {"Your qinqin sign-up was not approved", "Your sign-up on words.example.org was not approved, and what you entered was deleted.\n\nIf you did not sign up, ignore this message.\n"},
		KindEmailChangeConfirm:           {"Confirm the change of your qinqin email address", "Someone signed in to your words.example.org account asked to change its email address to:\n\nnew@example.org\n\nThe address changes only if you agree here. Open this link within 1 hour to confirm or cancel the change:\n\nhttps://words.example.org/reset#t=abc\n\nIf this was not you, open the link, cancel the change and then change your password: someone knows it.\n"},
		KindEmailRemoveConfirm:           {"Confirm the removal of your qinqin email address", "Someone signed in to your words.example.org account asked to remove its email address. Without an address, password reset links and sign-in codes can no longer be sent by email.\n\nThe address is removed only if you agree here. Open this link within 1 hour to confirm or cancel the removal:\n\nhttps://words.example.org/reset#t=abc\n\nIf this was not you, open the link, cancel the removal and then change your password: someone knows it.\n"},
		KindEmailRemoved:                 {"Your qinqin email address was removed", "The email address of your words.example.org account was removed.\n\nFrom now on, password reset links and sign-in codes can no longer be sent by email. Reset links that were still open were cancelled.\n\nIf this was not you, someone with access to your session removed it: sign in, review Settings, Account, and ask your administrator for help if you cannot.\n"},
		KindEmailChanged:                 {"Your qinqin email address was changed", "The email address of your words.example.org account was changed.\n\nFrom now on, password reset links and sign-in codes go to the new address. Reset links that were still open were cancelled.\n\nIf this was not you, someone with access to your session changed it: sign in, review Settings, Account, and ask your administrator for help if you cannot.\n"},
	}
	for _, k := range allKinds {
		m, err := Render(k, "en", d)
		if err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		if m.Subject != want[k][0] || m.Body != want[k][1] {
			t.Errorf("%s:\nsubject %q\nbody %q\nwant %q\n%q", k, m.Subject, m.Body, want[k][0], want[k][1])
		}
	}
	d.Hours = 2
	m, _ := Render(KindReset, "en", d)
	if !strings.Contains(m.Body, "within 2 hours to choose") {
		t.Errorf("reset plural: %q", m.Body)
	}
}

// The catalogue: one file per language under messages/, every key
// mail.<kind>.subject|body, every kind present in en, every message in the
// shared syntax, only the documented arguments, never a code or a link in a
// subject (lock screens show it); other languages a subset of en with the
// same arguments.
func TestMailCatalogue(t *testing.T) {
	files, err := filepath.Glob("messages/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no catalogue files (%v)", err)
	}
	allowed := map[string]bool{"site": true, "link": true, "code": true, "minutes": true, "hours": true, "count": true, "lines": true, "unsubscribe": true, "title": true, "text": true, "note": true, "message": true, "user": true, "date": true, "address": true, "provider": true}
	var en map[string]string
	for _, f := range files {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		var cat map[string]string
		if err := json.Unmarshal(raw, &cat); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		lang := strings.TrimSuffix(filepath.Base(f), ".json")
		if !i18n.IsLanguageSetting(lang) || lang == "" {
			t.Errorf("%s: not a language tag", f)
		}
		keys := make([]string, 0, len(cat))
		for k := range cat {
			keys = append(keys, k)
		}
		if !sort.StringsAreSorted(keysInFileOrder(t, raw)) {
			t.Errorf("%s: keys not sorted", f)
		}
		for _, k := range keys {
			parts := strings.Split(k, ".")
			isLine := false
			for _, lk := range lineKinds {
				isLine = isLine || catalogueKey(lk, "x") == "mail."+parts[1]+".x"
			}
			if len(parts) != 3 || parts[0] != "mail" || (parts[2] != "subject" && parts[2] != "body") || (kindOfKey(parts[1]) == "" && !isLine) || (isLine && parts[2] != "body") {
				t.Errorf("%s: key %q is not mail.<kind>.subject|body", f, k)
				continue
			}
			p, err := i18n.Parse(cat[k])
			if err != nil {
				t.Errorf("%s %s: %v", f, k, err)
				continue
			}
			for a := range p.Args() {
				if !allowed[a] {
					t.Errorf("%s %s: argument %q", f, k, a)
				}
				if parts[2] == "subject" && (a == "code" || a == "link" || a == "unsubscribe" || a == "lines" || a == "count" || a == "title" || a == "text" || a == "note" || a == "message" || a == "user" || a == "address" || a == "provider") {
					t.Errorf("%s %s: %s in a subject", f, k, a)
				}
			}
		}
		if lang == "en" {
			en = cat
		}
	}
	if en == nil {
		t.Fatal("no en catalogue")
	}
	for _, k := range allKinds {
		for _, part := range []string{"subject", "body"} {
			if _, ok := en[catalogueKey(k, part)]; !ok {
				t.Errorf("en lacks %s", catalogueKey(k, part))
			}
		}
	}
	for lang, cat := range catalogues {
		for k, v := range cat {
			ev, ok := en[k]
			if !ok {
				t.Errorf("%s: %s is not in en", lang, k)
				continue
			}
			pv, _ := i18n.Parse(v)
			pe, _ := i18n.Parse(ev)
			if pv != nil && pe != nil && !reflect.DeepEqual(pv.Args(), pe.Args()) {
				t.Errorf("%s %s: arguments %v, en has %v", lang, k, pv.Args(), pe.Args())
			}
		}
	}
	if got := Languages(); !reflect.DeepEqual(got, langsOf(files)) {
		t.Errorf("Languages() = %v, files %v", got, files)
	}
}

func keysInFileOrder(t *testing.T, raw []byte) []string {
	t.Helper()
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.Token()
	var out []string
	for dec.More() {
		k, _ := dec.Token()
		out = append(out, k.(string))
		var v string
		dec.Decode(&v)
	}
	return out
}

func kindOfKey(seg string) Kind {
	for _, k := range allKinds {
		if catalogueKey(k, "x") == "mail."+seg+".x" {
			return k
		}
	}
	return ""
}

func langsOf(files []string) []string {
	var out []string
	for _, f := range files {
		out = append(out, strings.TrimSuffix(filepath.Base(f), ".json"))
	}
	sort.Strings(out)
	return out
}

// withCatalogue installs a test-only language for the duration of the test.
// A real catalogue of that language comes back afterwards.
func withCatalogue(t *testing.T, lang string, cat map[string]string) {
	t.Helper()
	prev, had := catalogues[lang]
	catalogues[lang] = cat
	t.Cleanup(func() {
		if had {
			catalogues[lang] = prev
		} else {
			delete(catalogues, lang)
		}
	})
}

func TestLanguageChoice(t *testing.T) {
	withCatalogue(t, "de", map[string]string{"mail.test.subject": "qinqin Testnachricht"})
	for _, c := range []struct{ setting, header, want string }{
		{"", "", "en"},
		{"", "de-AT,en;q=0.5", "de"},
		{"en", "de", "en"},
		{"de", "", "de"},
		{"nl", "de", "en"},                 // a stored language without a catalogue: en, not the header
		{"", "nl, ja;q=0.5", "ja"},         // ja has a catalogue (#145)
		{"", "zh-CN, en;q=0.5", "zh-Hans"}, // zh-Hans has a catalogue (#146); a bare zh-CN gets its script
		{"", "zh-TW, en;q=0.5", "zh-Hant"}, // zh-Hant has a catalogue (#143); zh-TW gets its script
		{"", "es-MX, en;q=0.5", "es"},      // es has a catalogue
		{"", "hr-HR, de;q=0.5", "hr"},      // hr has a catalogue
		{"", "ko-KR, en;q=0.5", "ko"},      // ko has a catalogue
		{"", "lt-LT, en;q=0.5", "lt"},      // lt has a catalogue
		{"", "ms-MY, en;q=0.5", "ms"},      // ms has a catalogue
		{"", "id-ID, en;q=0.5", "en"},      // Indonesian is not Malay
		{"", "nl, sv;q=0.5", "en"},
		{"", "fr-FR, en;q=0.5", "fr"}, // fr has a catalogue
		{"", "it-IT, en;q=0.5", "it"}, // it has a catalogue
		{"", "pt-PT, en;q=0.5", "pt"}, // pt has a catalogue
		{"", "ru-RU, en;q=0.5", "ru"}, // ru has a catalogue
	} {
		if got := Language(c.setting, c.header); got != c.want {
			t.Errorf("Language(%q, %q) = %q, want %q", c.setting, c.header, got, c.want)
		}
	}
	d := TemplateData{Site: "s.example"}
	m, err := Render(KindTest, "de", d)
	if err != nil || m.Subject != "qinqin Testnachricht" {
		t.Errorf("de subject %q (%v)", m.Subject, err)
	}
	if !strings.HasPrefix(m.Body, "This is a test message") {
		t.Errorf("a key missing in de falls back to en: %q", m.Body)
	}
	if m, err := Render(KindTest, "xx", d); err != nil || m.Subject != "qinqin test message" {
		t.Errorf("unknown language: %q %v", m.Subject, err)
	}
	if _, err := Render("nope", "en", d); err == nil {
		t.Error("unknown kind rendered")
	}
}

// The worker picks the language when it sends: the recipient's stored
// setting, else the Accept-Language the triggering request carried, else en.
func TestQueuedMailUsesTheStoredSettingThenTheHeader(t *testing.T) {
	withCatalogue(t, "de", map[string]string{"mail.loginCode.subject": "Dein qinqin Anmeldecode"})
	fake, err := mailtest.New(mailtest.Options{})
	if err != nil {
		t.Fatal(err)
	}
	defer fake.Close()
	sink := &logSink{}
	s := svcFor(t, fake, sink)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go s.Run(ctx)
	db := s.Store.DB
	if _, err := db.Exec(`INSERT INTO users (id, username, hash, updated_at, interface_language) VALUES (1, 'a', 'h', 't', 'de'), (2, 'b', 'h', 't', 'en'), (3, 'c', 'h', 't', '')`); err != nil {
		t.Fatal(err)
	}
	send := func(uid int64, header string) string {
		t.Helper()
		n := len(fake.Messages())
		s.Enqueue(Job{Kind: KindLoginCode, UserID: uid, To: "bob@example.com", AcceptLanguage: header, Data: TemplateData{Code: "123456"}})
		wait(t, func() bool { return len(fake.Messages()) == n+1 })
		return fake.Messages()[n].Data
	}
	for _, c := range []struct {
		uid    int64
		header string
		german bool
	}{
		{1, "", true},      // stored de
		{2, "de", false},   // stored en wins over the header
		{3, "de-CH", true}, // browser default: the header
		{3, "fr", false},   // nothing matches: en
		{99, "de", true},   // no such user: the header
		{99, "", false},
	} {
		data := send(c.uid, c.header)
		if got := strings.Contains(data, "Anmeldecode"); got != c.german {
			t.Errorf("user %d header %q: german %v, want %v", c.uid, c.header, got, c.german)
		}
	}
}

// A registration decision mail carries the administrator's message only
// when there is one (#321), as written: braces in it are not syntax.
func TestRegistrationDecisionNote(t *testing.T) {
	d := TemplateData{Site: "words.example.org", Message: "Welcome to the {class}!\nSee you Monday."}
	for _, lang := range Languages() {
		m, err := Render(KindRegistrationDenied, lang, d)
		if err != nil {
			t.Fatalf("%s: %v", lang, err)
		}
		if !strings.Contains(m.Body, "Welcome to the {class}!\nSee you Monday.") {
			t.Errorf("%s: the message is missing: %q", lang, m.Body)
		}
	}
	m, _ := Render(KindRegistrationApproved, "en", d)
	want := "Your sign-up on words.example.org was approved. You can sign in now with the username and password you chose.\n\nA message from the administrator:\n\nWelcome to the {class}!\nSee you Monday.\n\nIf you did not sign up, ignore this message.\n"
	if m.Body != want {
		t.Errorf("approved with a note:\n%q\nwant\n%q", m.Body, want)
	}
}

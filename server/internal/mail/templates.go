package mail

import (
	"embed"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"

	"qinqin/internal/i18n"
)

// Kind names a mail.
type Kind string

const (
	KindReset     Kind = "reset"      // the password reset link
	KindLoginCode Kind = "login_code" // the code of a sign-in by email
	KindMFACode   Kind = "mfa_code"   // the two-step sign-in code
	// KindConfirmChange is the code that confirms a change to one's own
	// account from a signed-in session (#424): no password was asked for it.
	KindConfirmChange Kind = "confirm_change"
	KindVerifyEmail   Kind = "verify_email"  // the code that confirms an address
	KindTest          Kind = "test"          // the administrator's test message
	KindEmailChanged  Kind = "email_changed" // tells the old address it was replaced
	// KindEmailRemoved tells the old address that it was removed from the
	// account (#447), like KindEmailChanged for a change: no link, no code.
	KindEmailRemoved Kind = "email_removed"
	// A change (or the removal) of a confirmed address waits for the old
	// address's consent (#378): the link to confirm or cancel it, and the
	// address asked for (body only).
	KindEmailChangeConfirm Kind = "email_change_confirm"
	KindEmailRemoveConfirm Kind = "email_remove_confirm" // the removal's counterpart of KindEmailChangeConfirm
	KindReminder           Kind = "reminder"             // a study reminder (internal/reminders)
	// KindOffsiteFailed tells the administrators a scheduled off-site
	// backup failed (#233).
	KindOffsiteFailed Kind = "offsite_failed"
	// The registration approval queue (#321): the administrators are told
	// that sign-ups wait (naming nobody); the person is told the decision,
	// with the administrator's message when there is one.
	KindRegistrationWaiting  Kind = "registration_waiting"
	KindRegistrationApproved Kind = "registration_approved" // the sign-up was approved: sign in with the password
	KindRegistrationDenied   Kind = "registration_denied"   // the sign-up was refused
	// KindRegistrationApprovedProvider: the approval of a sign-up through a
	// sign-in provider (#379), which signs in there and has no password.
	KindRegistrationApprovedProvider Kind = "registration_approved_provider"
	// An administrator required a new password at the next sign-in, or
	// signed the person out everywhere (#316, bulk actions).
	KindPasswordChangeRequired Kind = "password_change_required"
	KindSignedOut              Kind = "signed_out"        // signed out everywhere
	KindSignedOutTokens        Kind = "signed_out_tokens" // signed out, and the access tokens revoked
	// KindAnnouncement is an administrator's announcement sent by email
	// (#320): the subject names only the site, the body carries the text.
	KindAnnouncement Kind = "announcement"
	// The inactive account policy (#341): the warning before any action,
	// naming the dates of the steps that follow, and the notice that the
	// account was disabled. Subjects name only the site.
	KindInactiveWarning  Kind = "inactive_warning"
	KindInactiveDisabled Kind = "inactive_disabled" // the account was disabled by the policy
	// KindJournalActivity tells a person that something is new on a shared
	// journal entry (#59), through the reminder channel: it names nobody
	// and no entry, only the site and the link.
	KindJournalActivity Kind = "journal_activity"
)

// The mail catalogue (docs/contracts/i18n/): one flat JSON file per
// language under messages/, keys mail.<kind>.subject and mail.<kind>.body
// (the kind in lower camelCase), values in the shared message syntax. A
// subject never names the code or the link (lock screens and notification
// previews show it; the catalogue test pins that). A key missing in a
// language falls back to en.
//
//go:embed messages/*.json
var messageFS embed.FS

// catalogues maps a language to its messages; tests may add one.
var catalogues = loadCatalogues()

func loadCatalogues() map[string]map[string]string {
	entries, err := messageFS.ReadDir("messages")
	if err != nil {
		panic(err)
	}
	out := map[string]map[string]string{}
	for _, e := range entries {
		raw, err := messageFS.ReadFile(path.Join("messages", e.Name()))
		if err != nil {
			panic(err)
		}
		var cat map[string]string
		if err := json.Unmarshal(raw, &cat); err != nil {
			panic(fmt.Sprintf("mail: catalogue %s: %v", e.Name(), err))
		}
		out[strings.TrimSuffix(e.Name(), ".json")] = cat
	}
	if out["en"] == nil {
		panic("mail: no en catalogue")
	}
	return out
}

// Languages lists the languages with a mail catalogue, sorted.
func Languages() []string {
	out := make([]string, 0, len(catalogues))
	for l := range catalogues {
		out = append(out, l)
	}
	sort.Strings(out)
	return out
}

// Language picks a mail's language: the stored interface language when
// set, else the triggering request's Accept-Language, negotiated against
// Languages(); en when nothing matches.
func Language(setting, acceptLanguage string) string {
	return i18n.Pick(setting, acceptLanguage, Languages())
}

// catalogueKey is the key of a kind's subject or body.
func catalogueKey(k Kind, part string) string {
	words := strings.Split(string(k), "_")
	for i := 1; i < len(words); i++ {
		if words[i] != "" {
			words[i] = strings.ToUpper(words[i][:1]) + words[i][1:]
		}
	}
	return "mail." + strings.Join(words, "") + "." + part
}

// TemplateData is what the messages may use.
type TemplateData struct {
	Site    string // host of the public URL
	Link    string // reset link
	Code    string // six-digit code
	Minutes int
	Hours   int

	// The reminder mail (#138): the lines (one per kind, counts only), the study
	// link and the one-click unsubscribe link.
	Lines       string
	Unsubscribe string

	// Message is an administrator's message in a registration decision
	// mail (#321); it reaches the body through the mail.registrationNote
	// line, and only when it is not empty.
	Message string

	// An announcement (#320): its title and plain text, in the body only.
	Title string
	Text  string

	// The inactive account policy (#341): the recipient's username (body
	// only) and, for its lines, a date (YYYY-MM-DD, UTC).
	User string
	Date string

	// Address is the new address of a pending address change (#378), in
	// the body of the mail to the old address only.
	Address string

	// Provider is the sign-in provider's name in the approval of a provider
	// sign-up (#379), body only.
	Provider string
}

func (d TemplateData) args() map[string]any {
	return map[string]any{"site": d.Site, "link": d.Link, "code": d.Code, "minutes": d.Minutes, "hours": d.Hours, "lines": d.Lines, "unsubscribe": d.Unsubscribe, "title": d.Title, "text": d.Text, "user": d.User, "date": d.Date, "address": d.Address, "provider": d.Provider, "note": ""}
}

// noteKey is the line that carries an administrator's message (#321).
const noteKey = "mail.registrationNote.body"

func lookup(lang, key string) (string, bool) {
	if m, ok := catalogues[lang][key]; ok {
		return m, true
	}
	m, ok := catalogues["en"][key]
	return m, ok
}

// Render formats the mail of kind in lang (an unknown language, or a key
// the language lacks, falls back to en). The recipient is set by the caller.
func Render(kind Kind, lang string, d TemplateData) (Message, error) {
	if _, ok := catalogues[lang]; !ok {
		lang = "en"
	}
	args := d.args()
	if d.Message != "" {
		msg, ok := lookup(lang, noteKey)
		if !ok {
			return Message{}, fmt.Errorf("mail: no %s", noteKey)
		}
		note, err := i18n.Format(msg, lang, map[string]any{"message": d.Message})
		if err != nil {
			return Message{}, fmt.Errorf("mail: note: %w", err)
		}
		args["note"] = note
	}
	var parts [2]string
	for i, part := range []string{"subject", "body"} {
		msg, ok := lookup(lang, catalogueKey(kind, part))
		if !ok {
			return Message{}, fmt.Errorf("mail: unknown kind %q", kind)
		}
		s, err := i18n.Format(msg, lang, args)
		if err != nil {
			return Message{}, fmt.Errorf("mail: %s %s: %w", kind, part, err)
		}
		parts[i] = s
	}
	return Message{Subject: parts[0], Body: parts[1]}, nil
}

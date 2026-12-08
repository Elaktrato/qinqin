// Package clienterror reads the web app's reports of an uncaught error in the browser (#490,
// docs/contracts/client-errors/): what broke and where, never who or what they were studying. The report is
// checked field by field, its message scrubbed again (the client already did), and it becomes one log line.
package clienterror

import (
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// MaxBytes caps a report's body.
const MaxBytes = 2 << 10

// MaxMessage is the most characters of a message a report carries (and the log line shows).
const MaxMessage = 300

// PerHour is how many reports one account may send in an hour.
const PerHour = 20

// Report is the body of POST /api/client-errors.
type Report struct {
	// Route is the SvelteKit route id ("/grammar/[...rest]"), never the address: no ids, no query.
	Route string `json:"route"`
	// Name is the error's name ("TypeError").
	Name string `json:"name"`
	// Message is the error's message, scrubbed and at most MaxMessage characters.
	Message string `json:"message"`
	// Version is the web app's build id.
	Version string `json:"version"`
	// Client is "web" or "android" (the web app inside the Android shell).
	Client string `json:"client"`
}

var (
	routeID = regexp.MustCompile(`^/[A-Za-z0-9_\-/\[\]().=]{0,199}$`)
	errName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]{0,63}$`)
	version = regexp.MustCompile(`^[A-Za-z0-9._+-]{1,64}$`)

	url    = regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://\S*`)
	email  = regexp.MustCompile(`[^\s@<>()"']+@[^\s@<>()"']+\.[^\s@<>()"']+`)
	digits = regexp.MustCompile(`[0-9]+`)
	spaces = regexp.MustCompile(`\s+`)
)

// Scrub is what a message may say: addresses become <url>, email addresses <email>, every run of digits #
// (ids, counts, times), every run of characters outside printable ASCII … (the learner's text: a sentence, a
// name), control characters and runs of white space one space; at most MaxMessage characters, trimmed. Scrubbing a
// scrubbed message changes nothing. docs/contracts/client-errors/scrub.json holds the cases both sides pass.
func Scrub(s string) string {
	s = strings.ToValidUTF8(s, "�")
	s = url.ReplaceAllString(s, "<url>")
	s = email.ReplaceAllString(s, "<email>")
	s = digits.ReplaceAllString(s, "#")
	var b strings.Builder
	inOther := false
	for _, r := range s {
		switch {
		case r == '\t' || r == '\n' || r == '\r':
			b.WriteByte(' ')
			inOther = false
		case r >= 0x20 && r < 0x7f:
			b.WriteRune(r)
			inOther = false
		default:
			if !inOther {
				b.WriteRune('…')
			}
			inOther = true
		}
	}
	s = strings.TrimSpace(spaces.ReplaceAllString(b.String(), " "))
	if utf8.RuneCountInString(s) > MaxMessage {
		s = strings.TrimSpace(string([]rune(s)[:MaxMessage]))
	}
	return s
}

// Valid reports whether every field of the report is in its form; a report that is not is refused whole.
func (r Report) Valid() bool {
	return routeID.MatchString(r.Route) &&
		errName.MatchString(r.Name) &&
		version.MatchString(r.Version) &&
		(r.Client == "web" || r.Client == "android") &&
		utf8.ValidString(r.Message) && utf8.RuneCountInString(r.Message) <= MaxMessage
}

// Line is the report's one log line: the route, the error's name and scrubbed message, the client and its
// version. Nothing else of the request (no address, no account) is in it.
func (r Report) Line() string {
	return fmt.Sprintf("client error: %s on %s (%s %s): %q", r.Name, r.Route, r.Client, r.Version, Scrub(r.Message))
}

package problemreports

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"time"
	"unicode/utf8"

	"qinqin/internal/clienterror"
)

// MaxErrors is the most recent errors a report carries.
const MaxErrors = 10

// MaxDiagnosticsBytes is the most the stored JSON of the diagnostics may take (the table's CHECK).
const MaxDiagnosticsBytes = 8192

// Diagnostics are the facts about the app a person may attach to a report (docs/contracts/problem-reports/): what
// runs where, never who or what they were studying. Each field is in a closed form; the error messages are scrubbed
// on the server again (clienterror.Scrub), whatever the client sent.
type Diagnostics struct {
	// Version is the web app's build id.
	Version string `json:"version"`
	// Client is "web" or "android" (the web app inside the Android app).
	Client string `json:"client"`
	// Platform is the browser and system in a few words ("Chrome 131 on Android"); "" when unknown.
	Platform string `json:"platform"`
	// Screen is the window's size in CSS pixels ("390x844"); "" when unknown.
	Screen string `json:"screen"`
	// Language is the interface language ("en", "zh-Hans").
	Language string `json:"language"`
	// StudyLanguage is the open workspace's language; "" without one.
	StudyLanguage string `json:"studyLanguage"`
	// Online is whether the device had a connection when the report was written.
	Online bool `json:"online"`
	// Installed is whether the app runs installed (a home screen app or the Android app).
	Installed bool `json:"installed"`
	// Errors are the last errors this tab saw, oldest first, at most MaxErrors.
	Errors []RecentError `json:"errors"`
}

// RecentError is one error the app saw before the report, in the form of a client error report (#490).
type RecentError struct {
	// At is when it happened (RFC 3339, UTC).
	At string `json:"at"`
	// Route is the SvelteKit route id, never the address.
	Route string `json:"route"`
	// Name is the error's name ("TypeError").
	Name string `json:"name"`
	// Message is the error's message, scrubbed.
	Message string `json:"message"`
}

var (
	platformForm = regexp.MustCompile(`^[A-Za-z0-9 ._()/-]{0,64}$`)
	screenForm   = regexp.MustCompile(`^([0-9]{1,5}x[0-9]{1,5})?$`)
	languageForm = regexp.MustCompile(`^([a-z]{2,3}(-[A-Za-z0-9]{2,8}){0,2})?$`)
)

// check reports the first field of d out of its form, and scrubs the error messages again.
func (d *Diagnostics) check() error {
	base := clienterror.Report{Route: "/", Name: "Error", Version: d.Version, Client: d.Client}
	switch {
	case !base.Valid():
		return bad("the diagnostics' version or client is not in its form")
	case !platformForm.MatchString(d.Platform):
		return bad("the diagnostics' platform is not in its form")
	case !screenForm.MatchString(d.Screen):
		return bad("the diagnostics' screen is not in its form")
	case d.Language == "" || !languageForm.MatchString(d.Language):
		return bad("the diagnostics' language is not in its form")
	case !languageForm.MatchString(d.StudyLanguage):
		return bad("the diagnostics' study language is not in its form")
	case len(d.Errors) > MaxErrors:
		return bad("at most %d recent errors", MaxErrors)
	}
	if d.Errors == nil {
		d.Errors = []RecentError{}
	}
	for i, e := range d.Errors {
		r := clienterror.Report{Route: e.Route, Name: e.Name, Message: e.Message, Version: d.Version, Client: d.Client}
		if !r.Valid() {
			return bad("recent error %d is not in its form", i+1)
		}
		at, err := time.Parse(time.RFC3339, e.At)
		if err != nil || !utf8.ValidString(e.At) || len(e.At) > 40 {
			return bad("recent error %d has no time", i+1)
		}
		d.Errors[i].At = at.UTC().Format(time.RFC3339)
		d.Errors[i].Message = clienterror.Scrub(e.Message)
	}
	return nil
}

// encodeDiagnostics is the stored JSON of d (nil: none). Errors that each pass their own check can still add up to
// more than MaxDiagnosticsBytes; the oldest are dropped until the rest fit, so a report is never refused for them.
func encodeDiagnostics(d *Diagnostics) (any, error) {
	if d == nil {
		return nil, nil
	}
	for {
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false) // < and > of a scrubbed message stay one byte each
		if err := enc.Encode(d); err != nil {
			return nil, fmt.Errorf("encode diagnostics: %w", err)
		}
		out := bytes.TrimSpace(buf.Bytes())
		if len(out) <= MaxDiagnosticsBytes {
			return string(out), nil
		}
		if len(d.Errors) == 0 {
			return nil, bad("the diagnostics are longer than %d bytes", MaxDiagnosticsBytes)
		}
		d.Errors = d.Errors[1:]
	}
}

// decodeDiagnostics reads stored JSON back; a row that does not decode shows none.
func decodeDiagnostics(s *string) *Diagnostics {
	if s == nil {
		return nil
	}
	var d Diagnostics
	if json.Unmarshal([]byte(*s), &d) != nil {
		return nil
	}
	if d.Errors == nil {
		d.Errors = []RecentError{}
	}
	return &d
}

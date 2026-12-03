package secheaders

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// ReportLinesPerMinute caps the log lines CSP reports may write: anyone can
// post one, so a flood is counted, not logged.
const ReportLinesPerMinute = 30

// ReportMaxBytes caps a report body.
const ReportMaxBytes = 16 << 10

// The fields read from a report: the `report-uri` form
// ({"csp-report": {...}}) and the Reporting API form ([{type, body}]).
type cspReport struct {
	DocumentURI        string `json:"document-uri"`
	EffectiveDirective string `json:"effective-directive"`
	ViolatedDirective  string `json:"violated-directive"`
	BlockedURI         string `json:"blocked-uri"`
	Disposition        string `json:"disposition"`
}

type reportingAPIReport struct {
	Type string `json:"type"`
	Body struct {
		DocumentURL        string `json:"documentURL"`
		EffectiveDirective string `json:"effectiveDirective"`
		BlockedURL         string `json:"blockedURL"`
		Disposition        string `json:"disposition"`
	} `json:"body"`
}

var (
	directiveWord = regexp.MustCompile(`^[a-z][a-z-]{0,39}$`)
	safeHost      = regexp.MustCompile(`^[A-Za-z0-9.\-\[\]:]{1,255}$`)
	safeSegment   = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)
)

// blockedKeywords are the non-URL values browsers put in blocked-uri.
var blockedKeywords = map[string]bool{
	"inline": true, "eval": true, "wasm-eval": true, "self": true,
	"trusted-types-policy": true, "trusted-types-sink": true,
}

// ReportLine turns a violation report into one log line: the directive, what
// was refused (a keyword, a scheme, or a URL's origin) and the first segment
// of the page's path, never a query, fragment, login, sample or full path
// (download tickets and ids live in paths; reports may quote secrets). false:
// the body is not a CSP report.
func ReportLine(body []byte) (string, bool) {
	var r cspReport
	var wrapped struct {
		Report *cspReport `json:"csp-report"`
	}
	var list []reportingAPIReport
	switch {
	case json.Unmarshal(body, &wrapped) == nil && wrapped.Report != nil:
		r = *wrapped.Report
	case json.Unmarshal(body, &list) == nil && len(list) > 0 && list[0].Type == "csp-violation":
		b := list[0].Body
		r = cspReport{DocumentURI: b.DocumentURL, EffectiveDirective: b.EffectiveDirective, BlockedURI: b.BlockedURL, Disposition: b.Disposition}
	default:
		return "", false
	}
	directive := r.EffectiveDirective
	if directive == "" {
		directive, _, _ = strings.Cut(r.ViolatedDirective, " ")
	}
	if !directiveWord.MatchString(directive) {
		directive = "unknown"
	}
	line := directive + " refused " + blockedOrigin(r.BlockedURI) + " on " + pageSection(r.DocumentURI)
	if r.Disposition == "enforce" || r.Disposition == "report" {
		line += " (" + r.Disposition + ")"
	}
	return line, true
}

func blockedOrigin(raw string) string {
	if blockedKeywords[raw] {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "other"
	}
	switch strings.ToLower(u.Scheme) {
	case "data", "blob", "filesystem", "javascript":
		return strings.ToLower(u.Scheme)
	case "http", "https", "ws", "wss", "chrome-extension", "moz-extension":
		if safeHost.MatchString(u.Host) {
			return strings.ToLower(u.Scheme) + "://" + u.Host
		}
	}
	return "other"
}

func pageSection(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "?"
	}
	first, _, _ := strings.Cut(strings.TrimPrefix(u.Path, "/"), "/")
	if first == "" {
		return "/"
	}
	if !safeSegment.MatchString(first) {
		return "?"
	}
	return "/" + first
}

// Reports logs violation reports, at most ReportLinesPerMinute lines a
// minute; the reports over the cap are counted into the next minute's
// first line.
type Reports struct {
	Now  func() time.Time
	Logf func(string, ...any)

	mu      sync.Mutex
	window  time.Time
	lines   int
	dropped int
}

// Record logs one report body (nothing for a body that is not a report).
func (r *Reports) Record(body []byte) {
	line, ok := ReportLine(body)
	if !ok {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	now := r.Now()
	if r.window.IsZero() || now.Sub(r.window) >= time.Minute {
		if r.dropped > 0 {
			r.Logf("csp: %d more reports in the last minute not logged", r.dropped)
		}
		r.window, r.lines, r.dropped = now, 0, 0
	}
	if r.lines >= ReportLinesPerMinute {
		r.dropped++
		return
	}
	r.lines++
	r.Logf("csp: %s", line)
}

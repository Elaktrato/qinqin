// Package httpcache holds the small HTTP caching and content-coding helpers
// the API handlers and the embedded web app share: If-None-Match matching and
// Accept-Encoding negotiation.
package httpcache

import (
	"strconv"
	"strings"
)

// ETagMatches reports whether an If-None-Match header value matches etag by
// weak comparison (RFC 9110 13.1.2): "*", or any listed tag whose opaque
// part equals etag's, W/ prefixes ignored on both sides.
func ETagMatches(header, etag string) bool {
	want := strings.TrimPrefix(etag, "W/")
	for _, tag := range strings.Split(header, ",") {
		tag = strings.TrimSpace(tag)
		if tag == "*" || (tag != "" && strings.TrimPrefix(tag, "W/") == want) {
			return true
		}
	}
	return false
}

// Quality returns the q value an Accept-Encoding header value gives coding
// (RFC 9110 12.5.3): the coding's own entry, else the "*" entry, else 0. A
// malformed q counts as 0. Coding names compare case-insensitively.
func Quality(header, coding string) float64 {
	codingQ, starQ := -1.0, -1.0
	for _, part := range strings.Split(header, ",") {
		name, params, _ := strings.Cut(part, ";")
		q := 1.0
		for _, param := range strings.Split(params, ";") {
			k, v, ok := strings.Cut(strings.TrimSpace(param), "=")
			if ok && strings.EqualFold(strings.TrimSpace(k), "q") {
				parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
				if err != nil {
					parsed = 0
				}
				q = parsed
			}
		}
		switch name = strings.TrimSpace(name); {
		case strings.EqualFold(name, coding):
			codingQ = q
		case name == "*":
			starQ = q
		}
	}
	if codingQ >= 0 {
		return codingQ
	}
	if starQ > 0 {
		return starQ
	}
	return 0
}

// Accepts reports whether an Accept-Encoding header value allows coding: a
// non-zero q value for it, or for "*" when it is not listed.
func Accepts(header, coding string) bool {
	return Quality(header, coding) > 0
}

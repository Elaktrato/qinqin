package api

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"qinqin/internal/metrics"
)

// CORS for the browser add-on (#58, docs/contracts/addon/). The add-on's
// frame page calls the learner's server from its own extension origin with
// a personal access token. Only an allowed origin, and only on a route that
// takes an access token, gets CORS headers: the session-only routes (sign-in,
// account, admin) stay closed to it. The server has no cookies, so no
// credentials are allowed: a request carries its bearer token or nothing.

// DefaultExtensionOrigins is the add-on's Chromium origin, fixed by the
// public key in apps/extension/manifest.json. QINQIN_EXTENSION_ORIGINS
// overrides it.
var DefaultExtensionOrigins = []string{"chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg"}

var extensionOrigin = regexp.MustCompile(`^(chrome-extension://[a-p]{32}|moz-extension://[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})$`)

// ParseExtensionOrigins parses QINQIN_EXTENSION_ORIGINS: "" gives
// DefaultExtensionOrigins, "none" an empty set, otherwise a comma list of
// exact add-on origins (duplicates once, in first order). An error names the
// bad item.
func ParseExtensionOrigins(v string) ([]string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return append([]string(nil), DefaultExtensionOrigins...), nil
	}
	if strings.EqualFold(v, "none") {
		return []string{}, nil
	}
	out := []string{}
	seen := map[string]bool{}
	for _, item := range strings.Split(v, ",") {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if !extensionOrigin.MatchString(item) {
			return nil, fmt.Errorf("extension origins: bad item %q: want chrome-extension://<id> or moz-extension://<uuid>", item)
		}
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("extension origins: no origins in %q (use \"none\" to disable)", v)
	}
	return out, nil
}

// WithExtensionOrigins sets the add-on origins CORS allows; nil keeps
// DefaultExtensionOrigins, an empty set allows none.
func WithExtensionOrigins(origins []string) Option {
	return func(s *server) {
		s.extOrigins = map[string]bool{}
		for _, o := range origins {
			s.extOrigins[o] = true
		}
		if origins == nil {
			s.extOrigins = nil
		}
	}
}

const (
	corsAllowHeaders  = "Authorization, Content-Type"
	corsMaxAge        = "600"
	corsExposeHeaders = "Retry-After"
)

// cors answers the add-on's preflights and marks its requests, in front of
// the mux. rules maps each route pattern to its token rule; a pattern the
// mux matches whose rule is noTok, or no pattern, gets no CORS header.
func (s *server) cors(mux *http.ServeMux, rules map[string]tokenRule, next http.Handler) http.Handler {
	allowed := s.extOrigins
	if allowed == nil {
		allowed = map[string]bool{}
		for _, o := range DefaultExtensionOrigins {
			allowed[o] = true
		}
	}
	tokenPattern := func(r *http.Request) (string, bool) {
		_, pattern := mux.Handler(r)
		rule, ok := rules[pattern]
		return pattern, ok && rule.scope != tokNone
	}
	apps := s.appOrigins
	if apps == nil {
		apps = map[string]bool{}
		for _, o := range DefaultAppOrigins {
			apps[o] = true
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if appOriginAllowed(apps, origin) {
			s.appCORS(mux, origin, w, r, next)
			return
		}
		if origin == "" || !allowed[origin] {
			next.ServeHTTP(w, r)
			return
		}
		h := w.Header()
		h.Add("Vary", "Origin")
		if method := r.Header.Get("Access-Control-Request-Method"); r.Method == http.MethodOptions && method != "" {
			probe := r.Clone(r.Context())
			probe.Method = method
			pattern, ok := tokenPattern(probe)
			if !ok {
				next.ServeHTTP(w, r)
				return
			}
			// Answered here, before codedUnmatched: note the route the
			// preflight asks about for the metrics.
			metrics.NoteRoute(r.Context(), pattern)
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Methods", method)
			h.Set("Access-Control-Allow-Headers", corsAllowHeaders)
			h.Set("Access-Control-Max-Age", corsMaxAge)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if _, ok := tokenPattern(r); ok {
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Expose-Headers", corsExposeHeaders)
		}
		next.ServeHTTP(w, r)
	})
}

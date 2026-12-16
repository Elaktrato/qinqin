package api

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"qinqin/internal/metrics"
)

// CORS for the Android app's bundled web app (#456, docs/contracts/app-origin/).
// On a server reached over plain http the Android app runs the web app built
// into the APK at its own origin (http://localhost), because a plain-http
// origin gets no service worker and so no offline use. That web app calls this
// server cross-origin, with the session token as a bearer: the whole API is
// its API, so every API route (and the public font and stroke files) answers
// an allowed app origin. No credentials are allowed: the token is the only
// credential, so an allowed origin without one is an anonymous caller, and the
// session cookie never counts for it (a cross-site request, cookieToken).

// DefaultAppOrigins is the origin the Android app serves its bundled web app
// from (Capacitor's local server, scheme http). QINQIN_APP_ORIGINS overrides it.
var DefaultAppOrigins = []string{"http://localhost"}

// ParseAppOrigins parses QINQIN_APP_ORIGINS: "" gives DefaultAppOrigins,
// "none" an empty set, otherwise a comma list of origins: http or https, a
// host and an optional port, nothing else (no path, query, user or trailing
// slash); duplicates once, in first order. An error names the bad item.
func ParseAppOrigins(v string) ([]string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return append([]string(nil), DefaultAppOrigins...), nil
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
		if !isPlainOrigin(item) {
			return nil, fmt.Errorf("app origins: bad item %q: want http://host[:port] or https://host[:port]", item)
		}
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("app origins: no origins in %q (use \"none\" to disable)", v)
	}
	return out, nil
}

// isPlainOrigin: s is exactly an origin as a browser sends it in Origin.
func isPlainOrigin(s string) bool {
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Hostname() == "" {
		return false
	}
	return u.User == nil && u.Path == "" && u.RawQuery == "" && u.Fragment == "" && !u.ForceQuery &&
		u.Opaque == "" && s == u.Scheme+"://"+u.Host && strings.ToLower(s) == s
}

// WithAppOrigins sets the app origins CORS allows; nil keeps
// DefaultAppOrigins, an empty set allows none.
func WithAppOrigins(origins []string) Option {
	return func(s *server) {
		s.appOrigins = map[string]bool{}
		for _, o := range origins {
			s.appOrigins[o] = true
		}
		if origins == nil {
			s.appOrigins = nil
		}
	}
}

const (
	appAllowHeaders  = "Authorization, Content-Type"
	appExposeHeaders = "Content-Disposition, Retry-After"
)

// appRoutePrefixes are the route paths the bundled web app calls: the API and
// the public font and stroke files it fetches.
var appRoutePrefixes = []string{"/api/", "/fonts/", "/hanzi/"}

// appPattern is the route pattern r matches when it is one the bundled web app
// may call, else "".
func appPattern(mux *http.ServeMux, r *http.Request) string {
	_, pattern := mux.Handler(r)
	_, path, ok := strings.Cut(pattern, " ")
	if !ok {
		return ""
	}
	for _, p := range appRoutePrefixes {
		if strings.HasPrefix(path, p) {
			return pattern
		}
	}
	return ""
}

// appCORS answers a request from an allowed app origin: a preflight for one of
// its routes is 204 with the requested method; a real request to one carries
// Allow-Origin and the exposed headers, whatever its status. Anything else gets
// no Access-Control-* header (the browser refuses it).
func (s *server) appCORS(mux *http.ServeMux, origin string, w http.ResponseWriter, r *http.Request, next http.Handler) {
	h := w.Header()
	h.Add("Vary", "Origin")
	if method := r.Header.Get("Access-Control-Request-Method"); r.Method == http.MethodOptions && method != "" {
		probe := r.Clone(r.Context())
		probe.Method = method
		pattern := appPattern(mux, probe)
		if pattern == "" {
			next.ServeHTTP(w, r)
			return
		}
		metrics.NoteRoute(r.Context(), pattern)
		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Access-Control-Allow-Methods", method)
		h.Set("Access-Control-Allow-Headers", appAllowHeaders)
		h.Set("Access-Control-Max-Age", corsMaxAge)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if appPattern(mux, r) != "" {
		h.Set("Access-Control-Allow-Origin", origin)
		h.Set("Access-Control-Expose-Headers", appExposeHeaders)
	}
	next.ServeHTTP(w, r)
}

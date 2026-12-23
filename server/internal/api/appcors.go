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
// into the APK at an origin of its own, because a plain-http origin gets no
// service worker and so no offline use. That origin is one name under
// localhost per server (http://s<hash>.localhost, a secure context), so two
// servers never share the device's storage. That web app calls this
// server cross-origin, with the session token as a bearer: the whole API is
// its API, so every API route (and the public font and stroke files) answers
// an allowed app origin. No credentials are allowed: the token is the only
// credential, so an allowed origin without one is an anonymous caller, and the
// session cookie never counts for it (a cross-site request, cookieToken).

// DefaultAppOrigins are the origins the Android app serves its bundled web app
// from (Capacitor's local server, scheme http, one name under localhost per
// server). QINQIN_APP_ORIGINS overrides them.
var DefaultAppOrigins = []string{"http://*.localhost"}

// ParseAppOrigins parses QINQIN_APP_ORIGINS: "" gives DefaultAppOrigins,
// "none" an empty set, otherwise a comma list of origins: http or https, a
// host and an optional port, nothing else (no path, query, user or trailing
// slash), where the host may start with "*." for any one name in front of the
// rest (appOriginAllowed); duplicates once, in first order. An error names the
// bad item.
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
		if !isPlainOrigin(item) && !isWildcardOrigin(item) {
			return nil, fmt.Errorf("app origins: bad item %q: want http(s)://host[:port] or http(s)://*.host[:port]", item)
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
		u.Opaque == "" && s == u.Scheme+"://"+u.Host && strings.ToLower(s) == s && !strings.Contains(s, "*")
}

// isWildcardOrigin: s is scheme://*.rest where scheme://x.rest is a plain
// origin and rest holds no other "*".
func isWildcardOrigin(s string) bool {
	scheme, rest, ok := strings.Cut(s, "://*.")
	return ok && rest != "" && rest[0] != '.' && rest[0] != ':' && !strings.Contains(rest, "*") &&
		isPlainOrigin(scheme+"://x."+rest)
}

// appOriginAllowed: origin is one of origins, or matches a wildcard entry
// scheme://*.rest with exactly one DNS label (lower-case letters, digits and
// inner hyphens, at most 63) in place of the "*".
func appOriginAllowed(origins map[string]bool, origin string) bool {
	if origin == "" || origins[origin] {
		return origin != ""
	}
	scheme, host, ok := strings.Cut(origin, "://")
	if !ok {
		return false
	}
	label, rest, ok := strings.Cut(host, ".")
	return ok && isDNSLabel(label) && origins[scheme+"://*."+rest]
}

func isDNSLabel(l string) bool {
	if l == "" || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
		return false
	}
	for _, c := range l {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			return false
		}
	}
	return true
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

// varyOrigin adds Origin to Vary once. Every answer to an app origin varies on
// it, and so does a public, cacheable file the bundled web app also fetches
// (fonts, stroke data, the logo): the server's own page fetches the same URL
// without Origin, and a cached copy without Access-Control-Allow-Origin must
// not be reused for the app's CORS request after the Android app switches.
func varyOrigin(h http.Header) {
	for _, v := range h.Values("Vary") {
		for _, part := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(part), "Origin") {
				return
			}
		}
	}
	h.Add("Vary", "Origin")
}

// appCORS answers a request from an allowed app origin: a preflight for one of
// its routes is 204 with the requested method; a real request to one carries
// Allow-Origin and the exposed headers, whatever its status. Anything else gets
// no Access-Control-* header (the browser refuses it).
func (s *server) appCORS(mux *http.ServeMux, origin string, w http.ResponseWriter, r *http.Request, next http.Handler) {
	h := w.Header()
	varyOrigin(h)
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

package api

import (
	"crypto/subtle"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"qinqin/internal/auth"
)

// The web app's session cookie (#377, docs/contracts/auth/session-cookie.json).
//
// The cookie carries the session token, HttpOnly, so no page script can read
// it. It authenticates a request only together with the session's key (a
// hash of the token the page keeps instead) in X-Qinqin-Csrf, and only when
// the browser does not say the request came from another site: a forged
// request cannot send a custom header (CORS never allows this one) nor know
// the key, so it runs as an anonymous one. A request with an Authorization
// header never reads the cookie.

const (
	// csrfHeader carries the session key; on a sign-in it asks for cookie mode.
	csrfHeader = "X-Qinqin-Csrf"
	// sessionCookie is the cookie on a plain-http site; secureSessionCookie
	// on an https one (the __Host- prefix: Secure, Path=/, no Domain, so no
	// sibling subdomain can set or shadow it).
	sessionCookie       = "qinqin_session"
	secureSessionCookie = "__Host-qinqin_session"
)

// wantsCookie reports whether a sign-in asked for cookie mode: the web app
// sends X-Qinqin-Csrf on every request (its key, or "-" while signed out).
func wantsCookie(r *http.Request) bool { return r.Header.Get(csrfHeader) != "" }

// cookieToken is the session token of the request's cookie when the request
// may use it: no Authorization header, the browser does not mark it as coming
// from another site, and X-Qinqin-Csrf holds that token's key. "" otherwise.
func cookieToken(r *http.Request) string {
	if r.Header.Get("Authorization") != "" {
		return ""
	}
	key := r.Header.Get(csrfHeader)
	if len(key) != 64 {
		return ""
	}
	switch r.Header.Get("Sec-Fetch-Site") {
	case "", "same-origin", "none":
	default:
		return ""
	}
	for _, c := range r.Cookies() {
		if c.Name != sessionCookie && c.Name != secureSessionCookie {
			continue
		}
		if subtle.ConstantTimeCompare([]byte(auth.SessionKey(c.Value)), []byte(key)) == 1 {
			return c.Value
		}
	}
	return ""
}

// cookieGate puts the token of a usable session cookie in the request
// context (auth.Authenticate reads it there) and watches the answer: a 401,
// or a state-changing request that ended its own session, clears the cookie.
func (s *server) cookieGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := cookieToken(r)
		if tok == "" {
			next.ServeHTTP(w, r)
			return
		}
		cw := &cookieWriter{ResponseWriter: w, s: s, r: r, token: tok}
		next.ServeHTTP(cw, r.WithContext(auth.WithCookieToken(r.Context(), tok)))
	})
}

// cookieWriter decides, once, just before the answer's headers go out,
// whether the answer clears the session cookie.
type cookieWriter struct {
	http.ResponseWriter
	s       *server
	r       *http.Request
	token   string
	decided bool
}

func (c *cookieWriter) decide(status int) {
	if c.decided {
		return
	}
	c.decided = true
	switch {
	case status == http.StatusUnauthorized:
		c.s.clearSessionCookie(c.ResponseWriter, c.r)
	case status < 400 && isStateChanging(c.r.Method):
		// Logout, revoking the current session, signing out everywhere,
		// deleting the account: the session this cookie names is gone.
		alive, err := auth.SessionAlive(c.r.Context(), c.s.db, c.token)
		if err != nil {
			log.Printf("auth: session cookie: liveness not checked: %v", err)
			return
		}
		if !alive {
			c.s.clearSessionCookie(c.ResponseWriter, c.r)
		}
	}
}

func (c *cookieWriter) WriteHeader(status int) {
	c.decide(status)
	c.ResponseWriter.WriteHeader(status)
}

func (c *cookieWriter) Write(b []byte) (int, error) {
	c.decide(http.StatusOK)
	return c.ResponseWriter.Write(b)
}

func (c *cookieWriter) ReadFrom(src io.Reader) (int64, error) {
	c.decide(http.StatusOK)
	if rf, ok := c.ResponseWriter.(io.ReaderFrom); ok {
		return rf.ReadFrom(src)
	}
	return io.Copy(struct{ io.Writer }{c.ResponseWriter}, src)
}

// Unwrap lets http.ResponseController reach the connection.
func (c *cookieWriter) Unwrap() http.ResponseWriter { return c.ResponseWriter }

func isStateChanging(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return false
	}
	return true
}

// cookieSecure reports whether the site is reached over https: an https
// QINQIN_PUBLIC_URL, a TLS connection, or a trusted proxy's
// X-Forwarded-Proto: https. A plain-http site (localhost, a LAN address)
// gets a cookie without Secure, which a browser would not store there.
func (s *server) cookieSecure(r *http.Request) bool {
	if u, err := url.Parse(s.publicURL); err == nil && strings.EqualFold(u.Scheme, "https") && u.Host != "" {
		return true
	}
	if r.TLS != nil {
		return true
	}
	if !strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
		return false
	}
	var peer netip.Addr
	if ap, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		peer = ap.Addr()
	} else if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		peer, _ = netip.ParseAddr(host)
	}
	return peer.IsValid() && s.isTrusted(normAddr(peer))
}

// setSessionCookie writes the session cookie for token, valid until the
// session's absolute end (created + auth.SessionMaxAge).
func (s *server) setSessionCookie(w http.ResponseWriter, r *http.Request, token string, created time.Time) {
	secure := s.cookieSecure(r)
	name := sessionCookie
	if secure {
		name = secureSessionCookie
	}
	maxAge := int(created.Add(auth.SessionMaxAge).Sub(s.now()).Seconds())
	if maxAge < 1 {
		maxAge = 1
	}
	http.SetCookie(w, &http.Cookie{Name: name, Value: token, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: secure, SameSite: http.SameSiteStrictMode})
}

// clearSessionCookie expires both cookie names, unless the answer already
// sets a session cookie (a new sign-in over a dead cookie keeps the new one).
func (s *server) clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	for _, line := range w.Header().Values("Set-Cookie") {
		if strings.HasPrefix(line, sessionCookie+"=") || strings.HasPrefix(line, secureSessionCookie+"=") {
			return
		}
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Path: "/", MaxAge: -1, HttpOnly: true,
		Secure: s.cookieSecure(r), SameSite: http.SameSiteStrictMode})
	http.SetCookie(w, &http.Cookie{Name: secureSessionCookie, Path: "/", MaxAge: -1, HttpOnly: true,
		Secure: true, SameSite: http.SameSiteStrictMode})
}

// sessionAnswer is the session part of a sign-in answer: in cookie mode the
// cookie is set and the body names the session's key; otherwise the body
// carries the bearer token as before.
func (s *server) sessionAnswer(w http.ResponseWriter, r *http.Request, body map[string]any, token string) {
	if !wantsCookie(r) {
		body["token"] = token
		return
	}
	s.setSessionCookie(w, r, token, s.now())
	body["session"] = auth.SessionKey(token)
}

// handleSessionCookie serves POST /api/auth/session/cookie: a session that
// signs in with a bearer token (the web app before #377) moves to the
// cookie. The token is replaced in place (the same session row, so its
// lifetime and restriction stay), the cookie set and the key answered; the
// old token stops working.
func (s *server) handleSessionCookie(w http.ResponseWriter, r *http.Request) {
	p := s.requirePrincipal(w, r, restrictionPasswordChange, restrictionMFAEnrollment)
	if p == nil {
		return
	}
	old := ""
	if r.Header.Get("Authorization") != "" {
		old = bearerOf(r)
	}
	if old == "" || !wantsCookie(r) {
		writeError(w, http.StatusBadRequest, "bad_request", "Only a bearer session can move to the session cookie, and only on a cookie request.")
		return
	}
	fresh, created, err := auth.RotateSession(r.Context(), s.db, p.SessionID, old)
	if err == auth.ErrSessionGone {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Sign in to continue.")
		return
	}
	if err != nil {
		writeInternal(w, r)
		return
	}
	s.setSessionCookie(w, r, fresh, created)
	writeJSON(w, http.StatusOK, map[string]any{"session": auth.SessionKey(fresh)})
}

// bearerOf is the value of an "Authorization: Bearer <x>" header, or "".
func bearerOf(r *http.Request) string {
	scheme, rest, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(rest)
}

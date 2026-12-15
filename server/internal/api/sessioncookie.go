package api

import (
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strings"
	"time"

	"qinqin/internal/auth"
)

// The web app's session cookie (#377, docs/contracts/auth/session-cookie.json).
//
// The session token is split in two (auth.SplitSession): the cookie, HttpOnly,
// carries the first half, so no page script can read it; the page keeps the
// second half, the session key, and sends it in X-Qinqin-Csrf. Only both
// together are the session, so neither a service on another port of the same
// host (it sees the cookie) nor a page script (it sees the key) holds a
// credential. The cookie counts only when the browser does not say the
// request came from another site: a forged request cannot send a custom
// header (CORS never allows this one) nor know the key, so it runs as an
// anonymous one. A request with an Authorization header never reads the
// cookie.

const (
	// csrfHeader carries the session key; on a sign-in it asks for cookie mode.
	csrfHeader = "X-Qinqin-Csrf"
	// sessionCookie is the cookie on a plain-http site; secureSessionCookie
	// on an https one (the __Host- prefix: Secure, Path=/, no Domain, so no
	// sibling subdomain can set or shadow it).
	sessionCookie       = "qinqin_session"
	secureSessionCookie = "__Host-qinqin_session"
)

// maxCookieCandidates bounds the session cookies one request may try (a
// browser sends every cookie of that name a service on the host has set).
const maxCookieCandidates = 16

// wantsCookie reports whether a sign-in answers in cookie mode: the web app
// sends X-Qinqin-Csrf on every request (its key, or "-" while signed out),
// and a browser marks every request of a page to its own site
// Sec-Fetch-Site: same-origin, which no page script can drop, so a script
// that signs in never gets a bearer token in the body.
func wantsCookie(r *http.Request) bool {
	return r.Header.Get(csrfHeader) != "" || r.Header.Get("Sec-Fetch-Site") == "same-origin"
}

// cookieToken is the session token of the request's cookie and key when the
// request may use them: no Authorization header, the browser does not mark it
// as coming from another site, and a session cookie joined with
// X-Qinqin-Csrf makes a token. With several session cookies (one planted by
// another service on the host), the one whose token is a live session. ""
// otherwise.
func (s *server) cookieToken(r *http.Request) string {
	if r.Header.Get("Authorization") != "" {
		return ""
	}
	key := r.Header.Get(csrfHeader)
	if len(key) != auth.SessionHalf {
		return ""
	}
	switch r.Header.Get("Sec-Fetch-Site") {
	case "", "same-origin", "none":
	default:
		return ""
	}
	// The __Host- cookie first (only one can exist, and no other site can set
	// it): cookies planted with longer paths come first in the header and must
	// not crowd it out.
	var tokens []string
	add := func(value string) {
		if tok := auth.JoinSession(value, key); tok != "" && !slices.Contains(tokens, tok) && len(tokens) < maxCookieCandidates {
			tokens = append(tokens, tok)
		}
	}
	if c, err := r.Cookie(secureSessionCookie); err == nil {
		add(c.Value)
	}
	for _, c := range r.Cookies() {
		if c.Name == sessionCookie {
			add(c.Value)
		}
	}
	switch len(tokens) {
	case 0:
		return ""
	case 1:
		return tokens[0]
	}
	tok, err := auth.LiveSession(r.Context(), s.db, tokens)
	if err != nil {
		log.Printf("auth: session cookie: not checked: %v", err)
		return ""
	}
	return tok
}

// cookieGate puts the token of a usable session cookie in the request
// context (auth.Authenticate reads it there) and watches the answer: it is
// private to the browser, and a state-changing request that ended its own
// session clears the cookie. A 401 does not: a dead pair cannot tell a stale
// key (another tab signed in anew and set a new cookie) from a dead cookie,
// and a cookie without its key is nothing.
func (s *server) cookieGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := s.cookieToken(r)
		if tok == "" {
			next.ServeHTTP(w, r)
			return
		}
		cw := &cookieWriter{ResponseWriter: w, s: s, r: r, token: tok}
		next.ServeHTTP(cw, r.WithContext(auth.WithCookieToken(r.Context(), tok)))
	})
}

// cookieWriter decides, once, just before the answer's headers go out, its
// cache headers and whether it clears the session cookie.
type cookieWriter struct {
	http.ResponseWriter
	s       *server
	r       *http.Request
	token   string
	decided bool
}

func (c *cookieWriter) decide(status int) {
	if c.decided || status < 200 {
		return
	}
	c.decided = true
	// Before #377 every authenticated request carried Authorization, which
	// keeps a shared cache from storing its answer; a cookie does not.
	h := c.Header()
	switch cc := strings.ToLower(h.Get("Cache-Control")); {
	case cc == "":
		h.Set("Cache-Control", "private")
	case !strings.Contains(cc, "public") && !strings.Contains(cc, "private") && !strings.Contains(cc, "no-store"):
		h.Set("Cache-Control", "private, "+h.Get("Cache-Control"))
	}
	h.Add("Vary", "Cookie")
	h.Add("Vary", csrfHeader)
	if status < 400 && isStateChanging(c.r.Method) {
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

// Flush passes a flush on (streamed answers); the headers go out with it.
func (c *cookieWriter) Flush() {
	c.decide(http.StatusOK)
	// Through the controller: the writer below is a wrapper (recorded) that
	// reaches the connection's Flush only by Unwrap.
	_ = http.NewResponseController(c.ResponseWriter).Flush()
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

// cookieSecure reports whether this request reached the site over https: a
// TLS connection, a trusted proxy's X-Forwarded-Proto: https, the browser's
// Origin (its scheme decides when present), or, without one, a Host that is
// the host of an https QINQIN_PUBLIC_URL. A request over plain http (a
// localhost or LAN address, even of a site with an https public URL) gets a
// cookie without Secure, which a browser would not store there.
func (s *server) cookieSecure(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	if strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
		var peer netip.Addr
		if ap, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
			peer = ap.Addr()
		} else if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
			peer, _ = netip.ParseAddr(host)
		}
		if peer.IsValid() && s.isTrusted(normAddr(peer)) {
			return true
		}
	}
	if o, err := url.Parse(r.Header.Get("Origin")); err == nil && o.Host != "" {
		return strings.EqualFold(o.Scheme, "https")
	}
	u, err := url.Parse(s.publicURL)
	return err == nil && strings.EqualFold(u.Scheme, "https") && u.Host != "" && strings.EqualFold(u.Host, r.Host)
}

// setSessionCookie writes the session cookie (the token's first half), valid
// until the session's absolute end (created + auth.SessionMaxAge).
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
	half, _ := auth.SplitSession(token)
	http.SetCookie(w, &http.Cookie{Name: name, Value: half, Path: "/", MaxAge: maxAge,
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
// cookie is set and the body names the session's key (the token's second
// half); otherwise the body
// carries the bearer token as before.
func (s *server) sessionAnswer(w http.ResponseWriter, r *http.Request, body map[string]any, token string) {
	if !wantsCookie(r) {
		body["token"] = token
		return
	}
	s.setSessionCookie(w, r, token, s.now())
	_, body["session"] = auth.SplitSession(token)
}

// handleSessionCookie serves POST /api/auth/session/cookie: a session that
// signs in with a bearer token (the web app before #377) moves to the
// cookie. The token is replaced in place (the same session row, so its
// lifetime and restriction stay), the cookie set and the key answered. The
// old token keeps working as a bearer, and may move again (an answer that was
// lost), until the new cookie's first request retires it (auth.RotateSession,
// auth.Authenticate).
func (s *server) handleSessionCookie(w http.ResponseWriter, r *http.Request) {
	p := principalOf(r)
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
	_, key := auth.SplitSession(fresh)
	writeJSON(w, http.StatusOK, map[string]any{"session": key})
}

// bearerOf is the value of an "Authorization: Bearer <x>" header, or "".
func bearerOf(r *http.Request) string {
	scheme, rest, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(rest)
}

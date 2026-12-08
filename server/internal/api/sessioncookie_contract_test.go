package api

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"qinqin/internal/auth"
)

// docs/contracts/auth/session-cookie.json (#377) against the server.
type sessionCookieContract struct {
	Names struct {
		Cookie       string `json:"cookie"`
		SecureCookie string `json:"secureCookie"`
		CSRFHeader   string `json:"csrfHeader"`
		SignedOut    string `json:"signedOut"`
	} `json:"names"`
	Split struct {
		Examples []struct {
			Token  string `json:"token"`
			Cookie string `json:"cookie"`
			Key    string `json:"key"`
		} `json:"examples"`
	} `json:"split"`
	SetCookie struct {
		HTTP  string `json:"http"`
		HTTPS string `json:"https"`
	} `json:"setCookie"`
	Secure struct {
		Cases []struct {
			Name      string            `json:"name"`
			PublicURL string            `json:"publicURL"`
			Host      string            `json:"host"`
			Remote    string            `json:"remote"`
			TLS       bool              `json:"tls"`
			Headers   map[string]string `json:"headers"`
			Secure    bool              `json:"secure"`
		} `json:"cases"`
	} `json:"secure"`
	ClearCookie struct {
		HTTP []string `json:"http"`
	} `json:"clearCookie"`
	CacheHeaders struct {
		CacheControl string   `json:"cacheControl"`
		Vary         []string `json:"vary"`
	} `json:"cacheHeaders"`
	SignIn struct {
		Modes []struct {
			Headers map[string]string `json:"headers"`
			Cookie  bool              `json:"cookie"`
		} `json:"modes"`
		Body map[string]any `json:"body"`
	} `json:"signIn"`
	Requests struct {
		Cases []struct {
			Name    string            `json:"name"`
			Headers map[string]string `json:"headers"`
			Session bool              `json:"session"`
		} `json:"cases"`
	} `json:"requests"`
}

func TestSessionCookieContract(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/contracts/auth/session-cookie.json")
	if err != nil {
		t.Fatal(err)
	}
	var c sessionCookieContract
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	if c.Names.Cookie != sessionCookie || c.Names.SecureCookie != secureSessionCookie || c.Names.CSRFHeader != csrfHeader || c.Names.SignedOut != "-" {
		t.Errorf("names %+v", c.Names)
	}
	for _, e := range c.Split.Examples {
		if ck, k := auth.SplitSession(e.Token); ck != e.Cookie || k != e.Key || auth.JoinSession(e.Cookie, e.Key) != e.Token {
			t.Errorf("split of %s… = %s… %s…", e.Token[:6], ck[:6], k[:6])
		}
	}
	ex := c.Split.Examples[0]

	// The cookie lines, plain and https, for a session made now.
	s := &server{test: testHooks{clock: func() time.Time { return time.Unix(1_800_000_000, 0) }}}
	for _, tc := range []struct {
		tls  bool
		want string
	}{{false, c.SetCookie.HTTP}, {true, c.SetCookie.HTTPS}} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/api/auth/login", nil)
		if tc.tls {
			r.TLS = &tls.ConnectionState{}
		}
		s.setSessionCookie(w, r, ex.Token, s.now())
		if got := w.Header().Get("Set-Cookie"); got != tc.want {
			t.Errorf("Set-Cookie (tls %v) = %q, contract %q", tc.tls, got, tc.want)
		}
	}
	w := httptest.NewRecorder()
	s.clearSessionCookie(w, httptest.NewRequest("POST", "/api/auth/logout", nil))
	if got := w.Header().Values("Set-Cookie"); strings.Join(got, "\n") != strings.Join(c.ClearCookie.HTTP, "\n") {
		t.Errorf("clear = %q, contract %q", got, c.ClearCookie.HTTP)
	}

	// When the cookie is Secure.
	for _, tc := range c.Secure.Cases {
		srv := newServer(nil, t.TempDir(), nil, WithPublicURL(tc.PublicURL))
		r := httptest.NewRequest("POST", "/api/auth/login", nil)
		r.Host = tc.Host
		if tc.Remote != "" {
			r.RemoteAddr = tc.Remote
		}
		if tc.TLS {
			r.TLS = &tls.ConnectionState{}
		}
		for k, v := range tc.Headers {
			r.Header.Set(k, v)
		}
		if got := srv.cookieSecure(r); got != tc.Secure {
			t.Errorf("secure %q = %v, contract %v", tc.Name, got, tc.Secure)
		}
	}

	// The decision table, against a live session whose token is the example's.
	cw := newCookieWorld(t)
	if _, err := auth.NewSession(context.Background(), cw.s.db, cw.id, auth.LoginOptions{}); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256([]byte(ex.Token))
	if _, err := cw.s.db.Exec(`UPDATE sessions SET token_hash = ?`, hex.EncodeToString(sum[:])); err != nil {
		t.Fatal(err)
	}
	for _, tc := range c.Requests.Cases {
		rec := cw.call("GET", "/api/auth/me", "", func(r *http.Request) {
			r.AddCookie(&http.Cookie{Name: sessionCookie, Value: ex.Cookie})
			for k, v := range tc.Headers {
				r.Header.Set(k, v)
			}
		})
		if got := rec.Code == http.StatusOK; got != tc.Session {
			t.Errorf("%s: me = %d, contract session %v", tc.Name, rec.Code, tc.Session)
		}
	}

	// Sign-in mode.
	for _, m := range c.SignIn.Modes {
		r := httptest.NewRequest("POST", "/api/auth/login", nil)
		for k, v := range m.Headers {
			r.Header.Set(k, v)
		}
		if got := wantsCookie(r); got != m.Cookie {
			t.Errorf("sign-in with %v: cookie mode %v, contract %v", m.Headers, got, m.Cookie)
		}
	}

	// Cache headers of a cookie-authenticated answer.
	rec := httptest.NewRecorder()
	wr := &cookieWriter{ResponseWriter: rec, s: s, r: httptest.NewRequest("GET", "/api/auth/me", nil), token: ex.Token}
	wr.WriteHeader(http.StatusOK)
	if got := rec.Header().Get("Cache-Control"); got != c.CacheHeaders.CacheControl {
		t.Errorf("Cache-Control %q, contract %q", got, c.CacheHeaders.CacheControl)
	}
	if got := rec.Header().Values("Vary"); strings.Join(got, ",") != strings.Join(c.CacheHeaders.Vary, ",") {
		t.Errorf("Vary %q, contract %q", got, c.CacheHeaders.Vary)
	}

	// The sign-in body: the key, never the token.
	if _, has := c.SignIn.Body["token"]; has || c.SignIn.Body["session"] != ex.Key {
		t.Errorf("sign-in body %v", c.SignIn.Body)
	}
}

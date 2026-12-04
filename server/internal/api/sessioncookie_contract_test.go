package api

import (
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
	KeyLabel string `json:"keyLabel"`
	Keys     []struct {
		Token string `json:"token"`
		Key   string `json:"key"`
	} `json:"keys"`
	SetCookie struct {
		HTTP  string `json:"http"`
		HTTPS string `json:"https"`
	} `json:"setCookie"`
	ClearCookie struct {
		HTTP []string `json:"http"`
	} `json:"clearCookie"`
	SignIn struct {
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
	if c.KeyLabel != "qinqin session key v1\x00" {
		t.Errorf("key label %q", c.KeyLabel)
	}
	for _, k := range c.Keys {
		if auth.SessionKey(k.Token) != k.Key {
			t.Errorf("key of %s… = %s, contract %s", k.Token[:6], auth.SessionKey(k.Token), k.Key)
		}
	}
	tok := c.Keys[0].Token

	// The cookie lines, plain and https, for a session made now.
	s := &server{clock: func() time.Time { return time.Unix(1_800_000_000, 0) }}
	for _, tc := range []struct {
		public, want string
	}{{"", c.SetCookie.HTTP}, {"https://qinqin.example.org", c.SetCookie.HTTPS}} {
		s.publicURL = tc.public
		w := httptest.NewRecorder()
		s.setSessionCookie(w, httptest.NewRequest("POST", "/api/auth/login", nil), tok, s.now())
		if got := w.Header().Get("Set-Cookie"); got != tc.want {
			t.Errorf("Set-Cookie (public %q) = %q, contract %q", tc.public, got, tc.want)
		}
	}
	s.publicURL = ""
	w := httptest.NewRecorder()
	s.clearSessionCookie(w, httptest.NewRequest("POST", "/api/auth/logout", nil))
	if got := w.Header().Values("Set-Cookie"); strings.Join(got, "\n") != strings.Join(c.ClearCookie.HTTP, "\n") {
		t.Errorf("clear = %q, contract %q", got, c.ClearCookie.HTTP)
	}

	// The decision table.
	for _, tc := range c.Requests.Cases {
		r := httptest.NewRequest("GET", "/api/auth/me", nil)
		r.AddCookie(&http.Cookie{Name: sessionCookie, Value: tok})
		for k, v := range tc.Headers {
			r.Header.Set(k, v)
		}
		if got := cookieToken(r) != ""; got != tc.Session {
			t.Errorf("%s: session = %v, contract %v", tc.Name, got, tc.Session)
		}
	}

	// The sign-in body: the key, never the token.
	if _, has := c.SignIn.Body["token"]; has || c.SignIn.Body["session"] != c.Keys[0].Key {
		t.Errorf("sign-in body %v", c.SignIn.Body)
	}
}

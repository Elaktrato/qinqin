package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
)

// docs/contracts/app-origin/: the Android app's bundled web app (#456).

func readAppOriginFixture(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/app-origin/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func TestAppOriginsContract(t *testing.T) {
	var fx struct {
		Default []string     `json:"default"`
		Cases   []originCase `json:"cases"`
	}
	readAppOriginFixture(t, "origins.json", &fx)
	if !reflect.DeepEqual(fx.Default, DefaultAppOrigins) {
		t.Errorf("default = %v, code has %v", fx.Default, DefaultAppOrigins)
	}
	if len(fx.Cases) < 10 {
		t.Fatalf("only %d cases", len(fx.Cases))
	}
	for _, c := range fx.Cases {
		got, err := ParseAppOrigins(c.Value)
		if c.Error {
			if err == nil {
				t.Errorf("%s: %q parsed to %v, want an error", c.Name, c.Value, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%s: %q: %v", c.Name, c.Value, err)
			continue
		}
		if got == nil || !reflect.DeepEqual(got, c.Origins) {
			t.Errorf("%s: %q = %#v, want %#v", c.Name, c.Value, got, c.Origins)
		}
	}
}

func TestAppCORSContract(t *testing.T) {
	var fx struct {
		Origins []string `json:"origins"`
		Headers struct {
			AllowHeaders  string `json:"allowHeaders"`
			MaxAge        string `json:"maxAge"`
			ExposeHeaders string `json:"exposeHeaders"`
		} `json:"headers"`
		Cases []corsCase `json:"cases"`
	}
	readAppOriginFixture(t, "cors.json", &fx)
	_, h, _, _, _ := newGateServerFresh(t, WithAppOrigins(fx.Origins))
	if len(fx.Cases) < 10 {
		t.Fatalf("only %d cases", len(fx.Cases))
	}
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			var r *http.Request
			if c.Preflight {
				r = httptest.NewRequest(http.MethodOptions, c.Path, nil)
				r.Header.Set("Access-Control-Request-Method", c.Method)
				r.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
			} else {
				r = httptest.NewRequest(c.Method, c.Path, nil)
			}
			r.RemoteAddr = "192.0.2.21:1234"
			r.Header.Set("Origin", c.Origin)
			r.Header.Set("Sec-Fetch-Site", "cross-site")
			if c.Bearer != "" {
				r.Header.Set("Authorization", "Bearer "+c.Bearer)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			hd := w.Header()
			if c.Status != 0 && w.Code != c.Status {
				t.Errorf("status %d, want %d (%s)", w.Code, c.Status, strings.TrimSpace(w.Body.String()))
			}
			if hd.Get("Access-Control-Allow-Credentials") != "" {
				t.Error("Access-Control-Allow-Credentials is never sent")
			}
			origins := map[string]bool{}
			for _, o := range fx.Origins {
				origins[o] = true
			}
			if appOriginAllowed(origins, c.Origin) && !strings.Contains(strings.Join(hd.Values("Vary"), ","), "Origin") {
				t.Error("an answer to an allowed origin varies on Origin")
			}
			if c.AllowOrigin == nil {
				for k := range hd {
					if strings.HasPrefix(k, "Access-Control-") {
						t.Errorf("unexpected %s: %q", k, hd.Get(k))
					}
				}
				if c.Preflight && w.Code == http.StatusNoContent {
					t.Error("a refused preflight is never 204")
				}
				return
			}
			if got := hd.Get("Access-Control-Allow-Origin"); got != *c.AllowOrigin {
				t.Errorf("Allow-Origin %q, want %q", got, *c.AllowOrigin)
			}
			if c.Preflight {
				if got := hd.Get("Access-Control-Allow-Methods"); got != c.Method {
					t.Errorf("Allow-Methods %q, want %q", got, c.Method)
				}
				if got := hd.Get("Access-Control-Allow-Headers"); got != fx.Headers.AllowHeaders {
					t.Errorf("Allow-Headers %q, want %q", got, fx.Headers.AllowHeaders)
				}
				if got := hd.Get("Access-Control-Max-Age"); got != fx.Headers.MaxAge {
					t.Errorf("Max-Age %q, want %q", got, fx.Headers.MaxAge)
				}
				return
			}
			if got := hd.Get("Access-Control-Expose-Headers"); got != fx.Headers.ExposeHeaders {
				t.Errorf("Expose-Headers %q, want %q", got, fx.Headers.ExposeHeaders)
			}
		})
	}
}

// Without WithAppOrigins the server allows the default origin; an empty set
// allows none. The add-on's origins are not app origins.
func TestAppCORSDefaultAndNone(t *testing.T) {
	probe := func(h http.Handler, origin string) string {
		r := httptest.NewRequest(http.MethodOptions, "/api/auth/me", nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("Access-Control-Request-Method", "GET")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Header().Get("Access-Control-Allow-Origin")
	}
	const app = "http://s0123456789abcdef.localhost" // a name under DefaultAppOrigins' http://*.localhost
	_, def, _, _, _ := newGateServerFresh(t)
	if got := probe(def, app); got != app {
		t.Errorf("default server: Allow-Origin %q", got)
	}
	if got := probe(def, DefaultExtensionOrigins[0]); got != "" {
		t.Errorf("the add-on on a session-only route: Allow-Origin %q", got)
	}
	_, none, _, _, _ := newGateServerFresh(t, WithAppOrigins([]string{}))
	if got := probe(none, app); got != "" {
		t.Errorf("no origins: Allow-Origin %q", got)
	}
}

// A sign-in from the app origin answers a bearer token in its body and sets no
// cookie: the request is cross-site and carries no X-Qinqin-Csrf (wantsCookie).
func TestAppOriginSignInAnswersToken(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/api/auth/login", nil)
	r.Header.Set("Origin", "http://s0123456789abcdef.localhost")
	r.Header.Set("Sec-Fetch-Site", "cross-site")
	if wantsCookie(r) {
		t.Fatal("a cross-site sign-in without X-Qinqin-Csrf asks for cookie mode")
	}
	r.Header.Set(csrfHeader, "x")
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: strings.Repeat("a", 22)})
	if tok := (&server{}).cookieToken(r); tok != "" {
		t.Fatalf("a cross-site request used the session cookie: %q", tok)
	}
}

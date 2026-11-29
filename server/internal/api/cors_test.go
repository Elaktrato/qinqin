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

// docs/contracts/addon/: the add-on's origins and the CORS layer (#58).

type originCase struct {
	Name    string   `json:"name"`
	Value   string   `json:"value"`
	Origins []string `json:"origins"`
	Error   bool     `json:"error"`
}

func readAddonFixture(t *testing.T, name string, v any) {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/addon/" + name)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func TestExtensionOriginsContract(t *testing.T) {
	var fx struct {
		Default []string     `json:"default"`
		Cases   []originCase `json:"cases"`
	}
	readAddonFixture(t, "origins.json", &fx)
	if !reflect.DeepEqual(fx.Default, DefaultExtensionOrigins) {
		t.Errorf("default = %v, code has %v", fx.Default, DefaultExtensionOrigins)
	}
	if len(fx.Cases) < 10 {
		t.Fatalf("only %d cases", len(fx.Cases))
	}
	for _, c := range fx.Cases {
		got, err := ParseExtensionOrigins(c.Value)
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

type corsCase struct {
	Name        string  `json:"name"`
	Preflight   bool    `json:"preflight"`
	Origin      string  `json:"origin"`
	Method      string  `json:"method"`
	Path        string  `json:"path"`
	Bearer      string  `json:"bearer"`
	Status      int     `json:"status"`
	AllowOrigin *string `json:"allowOrigin"`
}

func TestCORSContract(t *testing.T) {
	var fx struct {
		Origins []string `json:"origins"`
		Headers struct {
			AllowHeaders  string `json:"allowHeaders"`
			MaxAge        string `json:"maxAge"`
			ExposeHeaders string `json:"exposeHeaders"`
		} `json:"headers"`
		Cases []corsCase `json:"cases"`
	}
	readAddonFixture(t, "cors.json", &fx)
	_, h, _, _, _ := newGateServerFresh(t, WithExtensionOrigins(fx.Origins))
	for _, c := range fx.Cases {
		t.Run(c.Name, func(t *testing.T) {
			var r *http.Request
			if c.Preflight {
				r = httptest.NewRequest(http.MethodOptions, c.Path, nil)
				r.Header.Set("Access-Control-Request-Method", c.Method)
				r.Header.Set("Access-Control-Request-Headers", "authorization")
			} else {
				r = httptest.NewRequest(c.Method, c.Path, nil)
			}
			r.RemoteAddr = "192.0.2.20:1234"
			if c.Origin != "" {
				r.Header.Set("Origin", c.Origin)
			}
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
			allowed := false
			for _, o := range fx.Origins {
				allowed = allowed || o == c.Origin
			}
			if allowed && !strings.Contains(strings.Join(hd.Values("Vary"), ","), "Origin") {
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

// Without WithExtensionOrigins the server allows the default origin; an
// empty set allows none.
func TestCORSDefaultAndNone(t *testing.T) {
	probe := func(h http.Handler, origin string) string {
		r := httptest.NewRequest(http.MethodOptions, "/api/lookup", nil)
		r.Header.Set("Origin", origin)
		r.Header.Set("Access-Control-Request-Method", "GET")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Header().Get("Access-Control-Allow-Origin")
	}
	_, def, _, _, _ := newGateServerFresh(t)
	if got := probe(def, DefaultExtensionOrigins[0]); got != DefaultExtensionOrigins[0] {
		t.Errorf("default server: Allow-Origin %q", got)
	}
	_, none, _, _, _ := newGateServerFresh(t, WithExtensionOrigins([]string{}))
	if got := probe(none, DefaultExtensionOrigins[0]); got != "" {
		t.Errorf("no origins: Allow-Origin %q", got)
	}
}

// Every route the add-on calls (docs/contracts/addon/routes.json) is a
// route that takes an access token, so CORS opens it.
func TestAddonRoutesTakeTokens(t *testing.T) {
	var fx struct {
		Routes []struct {
			Pattern string `json:"pattern"`
			Scope   string `json:"scope"`
		} `json:"routes"`
	}
	readAddonFixture(t, "routes.json", &fx)
	s, _, _, _ := newGateServer(t)
	rules := map[string]tokenRule{}
	for _, rt := range s.routes() {
		rules[rt.pattern] = rt.token
	}
	if len(fx.Routes) == 0 {
		t.Fatal("no routes")
	}
	for _, r := range fx.Routes {
		rule, ok := rules[r.Pattern]
		if !ok {
			t.Errorf("%s: no such route", r.Pattern)
			continue
		}
		want := map[string]tokenScope{"read": tokRead, "write": tokWrite}[r.Scope]
		if rule.scope == tokNone || rule.scope != want {
			t.Errorf("%s: token scope %d, fixture says %q", r.Pattern, rule.scope, r.Scope)
		}
	}
}

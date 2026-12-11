package main

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"qinqin/internal/config"
	"qinqin/internal/secheaders"
)

// TestRootMuxKeepsAPI proves that mounting the SPA at / does not swallow
// the API and health routes.
func TestRootMuxKeepsAPI(t *testing.T) {
	web := fstest.MapFS{
		"index.html": &fstest.MapFile{
			Data: []byte("<!doctype html><title>qinqin spa</title>"),
		},
		"hanzi/U597D.json": &fstest.MapFile{Data: []byte(`{"from":"the web build"}`)},
	}
	// A stub stands in for the API: it names the route it was given, so a
	// precedence regression fails with a readable message instead of a nil
	// database panic, and no API validation order can change the outcome.
	stub := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Stub-API", "1")
		io.WriteString(w, "stub-api "+r.Method+" "+r.URL.Path)
	})
	h := rootHandler(web, stub, secheaders.Config{})
	srv := httptest.NewServer(h)
	defer srv.Close()

	reach := func(t *testing.T, method, path string) (*http.Response, string) {
		t.Helper()
		req, err := http.NewRequest(method, srv.URL+path, strings.NewReader(""))
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		return resp, string(body)
	}

	t.Run("api routes reach the API", func(t *testing.T) {
		for _, c := range []struct{ method, path string }{
			{"POST", "/api/auth/login"}, {"GET", "/api/entries/5"}, {"GET", "/healthz"},
			// Stroke files are served by the API from the installed strokes
			// pack, even when an old web build still carries hanzi/ files.
			{"GET", "/hanzi/U597D.json"}, {"GET", "/hanzi/nope"},
			// Font slices are served by the API from the installed font packs.
			{"GET", "/fonts/" + strings.Repeat("a", 64) + ".woff2"}, {"GET", "/fonts/nope"},
		} {
			resp, body := reach(t, c.method, c.path)
			if resp.Header.Get("X-Stub-API") != "1" || body != "stub-api "+c.method+" "+c.path {
				t.Errorf("%s %s = %d %q, want the API handler", c.method, c.path, resp.StatusCode, body)
			}
		}
	})

	t.Run("healthz with a trailing slash redirects to the API route", func(t *testing.T) {
		client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		resp, err := client.Get(srv.URL + "/healthz/")
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusPermanentRedirect || resp.Header.Get("Location") != "/healthz" {
			t.Errorf("GET /healthz/ = %d Location %q, want 308 /healthz", resp.StatusCode, resp.Header.Get("Location"))
		}
		resp, body := reach(t, "GET", "/healthz/")
		if resp.Header.Get("X-Stub-API") != "1" || body != "stub-api GET /healthz" {
			t.Errorf("following the redirect = %d %q, want the API handler", resp.StatusCode, body)
		}
	})

	t.Run("unknown path serves the SPA", func(t *testing.T) {
		resp, err := http.Get(srv.URL + "/entry/5")
		if err != nil {
			t.Fatalf("GET /entry/5: %v", err)
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("read body: %v", err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Errorf("status = %d, want %d", resp.StatusCode, http.StatusOK)
		}
		if !strings.Contains(string(body), "<!doctype html>") {
			t.Errorf("body = %q, want the SPA index", body)
		}
	})
}

// A bad QINQIN_TRUSTED_PROXIES stops startup before anything is opened
// or listened on.
func TestServeRejectsBadTrustedProxies(t *testing.T) {
	t.Setenv("QINQIN_TRUSTED_PROXIES", "10.0.0.0/33")
	err := serveCmd([]string{"--addr", "127.0.0.1:0", "--data", t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "QINQIN_TRUSTED_PROXIES") || !strings.Contains(err.Error(), "10.0.0.0/33") {
		t.Fatalf("serveCmd error = %v, want one naming QINQIN_TRUSTED_PROXIES and the item", err)
	}
}

// A bad QINQIN_EXTENSION_ORIGINS (a web origin, a wildcard) stops startup
// too: CORS never opens wider than the add-on's origins (#58).
func TestServeRejectsBadExtensionOrigins(t *testing.T) {
	t.Setenv("QINQIN_EXTENSION_ORIGINS", "https://example.com")
	err := serveCmd([]string{"--addr", "127.0.0.1:0", "--data", t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "QINQIN_EXTENSION_ORIGINS") || !strings.Contains(err.Error(), "https://example.com") {
		t.Fatalf("serveCmd error = %v, want one naming QINQIN_EXTENSION_ORIGINS and the item", err)
	}
}

// Every response, API or static, carries the browser headers of contract
// 86 (docs/contracts/headers/policy.json, #326): the web app's responses
// the app policy with the hash of each inline script of index.html, the
// API's the API policy unless the handler sets its own; HSTS only when the
// public address is https.
func TestRootHandlerSetsBrowserHeaders(t *testing.T) {
	var fx struct {
		App   [][]string        `json:"app"`
		API   [][]string        `json:"api"`
		Every map[string]string `json:"every"`
		HSTS  struct{ Header, Value string }
	}
	raw, err := os.ReadFile("../../../docs/contracts/headers/policy.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	boot := "\n\t\t\t{ __sveltekit_x = {}; }\n\t\t"
	sum := sha256.Sum256([]byte(boot))
	hash := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"
	join := func(dirs [][]string) string {
		var parts []string
		for _, d := range dirs {
			parts = append(parts, strings.ReplaceAll(strings.Join(d, " "), "{inline-script-hashes}", hash))
		}
		return strings.Join(parts, "; ")
	}
	appPolicy, apiPolicy := join(fx.App), join(fx.API)
	if !strings.Contains(appPolicy, "script-src 'self' "+hash+";") {
		t.Fatalf("app policy without the bootstrap hash: %s", appPolicy)
	}

	web := fstest.MapFS{
		"index.html":        &fstest.MapFile{Data: []byte("<!doctype html><script src=\"/boot/theme.js\"></script><div id=\"qq-root\"><script>" + boot + "</script></div>")},
		"boot/theme.js":     &fstest.MapFile{Data: []byte("(function () {})();")},
		"service-worker.js": &fstest.MapFile{Data: []byte("self.x = 1;")},
	}
	stub := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/own-policy" {
			w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
		}
		io.WriteString(w, "api")
	})
	for _, hsts := range []bool{false, true} {
		srv := httptest.NewServer(rootHandler(web, stub, secheaders.Config{HSTS: hsts}))
		for _, c := range []struct{ path, csp string }{
			{"/", appPolicy}, {"/register", appPolicy}, {"/index.html", appPolicy}, {"/missing.js", appPolicy},
			{"/boot/theme.js", appPolicy}, {"/service-worker.js", appPolicy},
			{"/api/auth/options", apiPolicy}, {"/healthz", apiPolicy}, {"/hanzi/U597D.json", apiPolicy},
			{"/fonts/x.woff2", apiPolicy}, {"/api/own-policy", "default-src 'none'; sandbox"},
		} {
			resp, err := http.Get(srv.URL + c.path)
			if err != nil {
				t.Fatal(err)
			}
			resp.Body.Close()
			if got := resp.Header.Values("Content-Security-Policy"); len(got) != 1 || got[0] != c.csp {
				t.Errorf("%s: CSP = %q, want %q", c.path, got, c.csp)
			}
			for k, v := range fx.Every {
				if got := resp.Header.Get(k); got != v {
					t.Errorf("%s: %s = %q, want %q", c.path, k, got, v)
				}
			}
			got := resp.Header.Get(fx.HSTS.Header)
			if (hsts && got != fx.HSTS.Value) || (!hsts && got != "") {
				t.Errorf("%s (hsts %v): %s = %q", c.path, hsts, fx.HSTS.Header, got)
			}
		}
		srv.Close()
	}
}

// QINQIN_PUBLIC_URL decides HSTS (owner decision, 2026-11-27): https on,
// anything else off.
func TestHeaderConfigFromPublicURL(t *testing.T) {
	for _, v := range []string{"", "http://qinqin.lan:8080", "https://qinqin.example.org"} {
		t.Setenv("QINQIN_PUBLIC_URL", v)
		cfg, err := config.Load(os.Getenv, os.ReadFile)
		if err != nil {
			t.Fatal(err)
		}
		u := cfg.PublicURL
		if got, want := headerConfig(u).HSTS, strings.HasPrefix(v, "https://"); got != want {
			t.Errorf("QINQIN_PUBLIC_URL=%q: HSTS %v, want %v", v, got, want)
		}
	}
}

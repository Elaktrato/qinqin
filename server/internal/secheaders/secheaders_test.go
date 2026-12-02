package secheaders

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// fixture is docs/contracts/headers/policy.json (contract 87).
type fixture struct {
	App   [][]string        `json:"app"`
	API   [][]string        `json:"api"`
	Every map[string]string `json:"every"`
	HSTS  struct {
		Header string `json:"header"`
		Value  string `json:"value"`
	} `json:"hsts"`
	TrustedTypesPolicies []string `json:"trustedTypesPolicies"`
	Report               struct {
		Route             string `json:"route"`
		Status            int    `json:"status"`
		MaxBytes          int    `json:"maxBytes"`
		LogLinesPerMinute int    `json:"logLinesPerMinute"`
	} `json:"report"`
}

func loadFixture(t *testing.T) fixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/headers/policy.json")
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	if err := dec.Decode(&f); err != nil {
		t.Fatal(err)
	}
	if len(f.App) == 0 || len(f.API) == 0 || len(f.Every) == 0 || f.HSTS.Value == "" {
		t.Fatal("fixture decoded empty")
	}
	return f
}

// join builds a policy from the fixture's directive lists, replacing the
// hash placeholder.
func join(dirs [][]string, hashes []string) string {
	parts := make([]string, 0, len(dirs))
	for _, d := range dirs {
		var words []string
		for _, w := range d {
			if w == "{inline-script-hashes}" {
				words = append(words, hashes...)
				continue
			}
			words = append(words, w)
		}
		parts = append(parts, strings.Join(words, " "))
	}
	return strings.Join(parts, "; ")
}

func TestAppPolicyIsTheContract(t *testing.T) {
	f := loadFixture(t)
	for _, hashes := range [][]string{nil, {"'sha256-AAAA'"}, {"'sha256-AAAA'", "'sha256-BBBB'"}} {
		if got, want := AppPolicy(hashes), join(f.App, hashes); got != want {
			t.Errorf("AppPolicy(%v) =\n%s\nwant\n%s", hashes, got, want)
		}
	}
	if !strings.Contains(AppPolicy(nil), "trusted-types "+strings.Join(f.TrustedTypesPolicies, " ")+";") {
		t.Errorf("trusted-types does not list %v", f.TrustedTypesPolicies)
	}
	if !strings.Contains(AppPolicy(nil), "report-uri "+strings.TrimPrefix(f.Report.Route, "POST ")) || f.Report.Route != "POST "+ReportPath {
		t.Errorf("report-uri is not %s", f.Report.Route)
	}
	if f.Report.MaxBytes != ReportMaxBytes || f.Report.LogLinesPerMinute != ReportLinesPerMinute || f.Report.Status != http.StatusNoContent {
		t.Errorf("report = %+v, want %d bytes, %d lines, 204", f.Report, ReportMaxBytes, ReportLinesPerMinute)
	}
}

// Nothing in the app policy may allow inline or evaluated script, inline
// style, or another origin (owner decision, 2026-11-27).
func TestAppPolicyAllowsNoInlineOrForeignSource(t *testing.T) {
	p := AppPolicy([]string{"'sha256-AAAA'"})
	// 'unsafe-hashes' is allowed in style-src-attr only (the announcer).
	if n := strings.Count(p, "'unsafe-hashes'"); n != 1 || !strings.Contains(p, "; style-src-attr 'unsafe-hashes' "+AnnouncerStyleHash+";") {
		t.Errorf("'unsafe-hashes' outside style-src-attr: %s", p)
	}
	p = strings.Replace(p, "'unsafe-hashes'", "", 1)
	for _, bad := range []string{"unsafe-inline", "unsafe-eval", "unsafe-hashes", "strict-dynamic", "data:", "*", "http:", "https:", "'nonce-"} {
		if strings.Contains(p, bad) {
			t.Errorf("app policy contains %q: %s", bad, p)
		}
	}
}

func TestAPIPolicyIsTheContract(t *testing.T) {
	f := loadFixture(t)
	if want := join(f.API, nil); APIPolicy != want {
		t.Errorf("APIPolicy = %q, want %q", APIPolicy, want)
	}
}

func TestEverySetsTheContractHeaders(t *testing.T) {
	f := loadFixture(t)
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) })
	for _, hsts := range []bool{false, true} {
		rec := httptest.NewRecorder()
		Every(Config{HSTS: hsts}, inner).ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
		for k, v := range f.Every {
			if got := rec.Header().Get(k); got != v {
				t.Errorf("hsts=%v: %s = %q, want %q", hsts, k, got, v)
			}
		}
		got := rec.Header().Get(f.HSTS.Header)
		if hsts && got != f.HSTS.Value {
			t.Errorf("HSTS on: %s = %q, want %q", f.HSTS.Header, got, f.HSTS.Value)
		}
		if !hsts && got != "" {
			t.Errorf("HSTS off: %s = %q, want none", f.HSTS.Header, got)
		}
		if rec.Header().Get("Content-Security-Policy") != "" {
			t.Errorf("Every sets a CSP of its own")
		}
	}
}

// A handler that sets its own policy (an upload, the unsubscribe page) keeps
// it; one that sets none gets the wrapper's.
func TestHandlerPolicyWins(t *testing.T) {
	own := "default-src 'none'; sandbox"
	for _, wrap := range []func(http.Handler) http.Handler{API, func(h http.Handler) http.Handler { return App(nil, h) }} {
		rec := httptest.NewRecorder()
		wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Security-Policy", own)
		})).ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
		if got := rec.Header().Values("Content-Security-Policy"); len(got) != 1 || got[0] != own {
			t.Errorf("CSP = %q, want only the handler's", got)
		}
	}
	rec := httptest.NewRecorder()
	API(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
	if got := rec.Header().Get("Content-Security-Policy"); got != APIPolicy {
		t.Errorf("API CSP = %q", got)
	}
	rec = httptest.NewRecorder()
	App([]string{"'sha256-AAAA'"}, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
	if got := rec.Header().Get("Content-Security-Policy"); got != AppPolicy([]string{"'sha256-AAAA'"}) {
		t.Errorf("App CSP = %q", got)
	}
}

func TestHSTSFromPublicURL(t *testing.T) {
	for raw, want := range map[string]bool{
		"":                              false,
		"http://qinqin.example.org":     false,
		"https://qinqin.example.org":    true,
		"HTTPS://qinqin.example.org/":   true,
		"  https://qinqin.example.org ": true,
		"https:":                        false,
		"https://":                      false,
		"qinqin.example.org":            false,
		"ftp://qinqin.example.org":      false,
		"https//qinqin.example.org":     false,
	} {
		if got := HSTSFromPublicURL(raw); got != want {
			t.Errorf("HSTSFromPublicURL(%q) = %v, want %v", raw, got, want)
		}
	}
}

package api

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"qinqin/internal/dbtest"
)

// POST /api/csp-report (#326, docs/contracts/headers/): anyone may post a
// report (browsers send no credentials); 204; one sanitised log line; a body
// over 16 KiB is 413; the route never answers CORS, even to the add-on.
func TestCSPReport(t *testing.T) {
	s := newServer(dbtest.Open(t), t.TempDir(), nil)
	var mu sync.Mutex
	var lines []string
	s.cspReports.Logf = func(f string, a ...any) {
		mu.Lock()
		defer mu.Unlock()
		lines = append(lines, fmt.Sprintf(f, a...))
	}
	ts := httptest.NewServer(s.handler())
	defer ts.Close()

	post := func(body, ctype string, header map[string]string) *http.Response {
		t.Helper()
		req, _ := http.NewRequest("POST", ts.URL+"/api/csp-report", strings.NewReader(body))
		req.Header.Set("Content-Type", ctype)
		for k, v := range header {
			req.Header.Set(k, v)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp
	}
	report := `{"csp-report":{"document-uri":"http://x/entry/77?ticket=s3cret","effective-directive":"script-src-elem","blocked-uri":"inline","disposition":"enforce","script-sample":"s3cret"}}`
	if resp := post(report, "application/csp-report", nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("report: %d, want 204", resp.StatusCode)
	}
	if resp := post("not json", "application/csp-report", nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("garbage: %d, want 204", resp.StatusCode)
	}
	if resp := post(`{"csp-report":{"x":"`+strings.Repeat("a", 17<<10)+`"}}`, "application/csp-report", nil); resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("17 KiB: %d, want 413", resp.StatusCode)
	}
	mu.Lock()
	got := strings.Join(lines, "\n")
	mu.Unlock()
	if got != "csp: script-src-elem refused inline on /entry (enforce)" || strings.Contains(got, "s3cret") {
		t.Errorf("log = %q", got)
	}
	resp := post(report, "application/csp-report", map[string]string{"Origin": DefaultExtensionOrigins[0]})
	if v := resp.Header.Get("Access-Control-Allow-Origin"); v != "" {
		t.Errorf("CORS on the report route: %q", v)
	}
	req, _ := http.NewRequest("OPTIONS", ts.URL+"/api/csp-report", nil)
	req.Header.Set("Origin", DefaultExtensionOrigins[0])
	req.Header.Set("Access-Control-Request-Method", "POST")
	pre, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	pre.Body.Close()
	if v := pre.Header.Get("Access-Control-Allow-Origin"); v != "" {
		t.Errorf("preflight allowed: %q", v)
	}
	// Only POST.
	g, err := http.Get(ts.URL + "/api/csp-report")
	if err != nil {
		t.Fatal(err)
	}
	g.Body.Close()
	if g.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("GET: %d, want 405", g.StatusCode)
	}
}

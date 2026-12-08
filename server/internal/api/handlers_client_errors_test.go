package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"qinqin/internal/clienterror"
)

type clientErrorFixture struct {
	Accepted []struct {
		Name string          `json:"name"`
		Body json.RawMessage `json:"body"`
		Line string          `json:"line"`
	} `json:"accepted"`
	Refused []struct {
		Name string          `json:"name"`
		Body json.RawMessage `json:"body"`
	} `json:"refused"`
}

// POST /api/client-errors (#490, docs/contracts/client-errors/reports.json): a full session; each accepted
// report is 204 and exactly its one line; each refused one 400 with no line; over 2 KiB 413; a message over 300
// characters 400; the 21st logged report in an hour 429 with Retry-After (refused bodies do not count); the line
// never carries the account or the address the request came from.
func TestClientErrorReports(t *testing.T) {
	s, h, a, _ := newGateServer(t)
	var mu sync.Mutex
	var lines []string
	s.clientErrorLog = func(f string, args ...any) {
		mu.Lock()
		defer mu.Unlock()
		lines = append(lines, fmt.Sprintf(f, args...))
	}
	took := func() []string {
		mu.Lock()
		defer mu.Unlock()
		out := lines
		lines = nil
		return out
	}
	post := func(token, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, "/api/client-errors", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		r.RemoteAddr = "192.0.2.10:1"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	raw, err := os.ReadFile("../../../docs/contracts/client-errors/reports.json")
	if err != nil {
		t.Fatal(err)
	}
	var fx clientErrorFixture
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatal(err)
	}
	if len(fx.Accepted) == 0 || len(fx.Refused) == 0 {
		t.Fatal("empty fixture")
	}
	sent := 0

	good := string(fx.Accepted[0].Body)
	if w := post("", good); w.Code != http.StatusUnauthorized {
		t.Errorf("signed out: %d %s, want 401", w.Code, w.Body)
	}
	if w := post(a.pwc, good); w.Code != http.StatusForbidden {
		t.Errorf("restricted session: %d %s, want 403", w.Code, w.Body)
	}
	if got := took(); len(got) != 0 {
		t.Errorf("lines without a full session: %q", got)
	}

	for _, c := range fx.Accepted {
		w := post(a.user, string(c.Body))
		sent++
		if w.Code != http.StatusNoContent || w.Body.Len() != 0 {
			t.Errorf("%s: %d %q, want 204", c.Name, w.Code, w.Body)
		}
		if got := took(); len(got) != 1 || got[0] != c.Line {
			t.Errorf("%s: lines %q, want [%q]", c.Name, got, c.Line)
		}
	}
	// Refused bodies are not counted against the hour.
	for _, c := range fx.Refused {
		w := post(a.user, string(c.Body))
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), `"bad_request"`) {
			t.Errorf("%s: %d %s, want 400 bad_request", c.Name, w.Code, w.Body)
		}
		if got := took(); len(got) != 0 {
			t.Errorf("%s: logged %q", c.Name, got)
		}
	}
	long := fmt.Sprintf(`{"route":"/","name":"Error","message":%q,"version":"1","client":"web"}`, strings.Repeat("x", clienterror.MaxMessage+1))
	if w := post(a.user, long); w.Code != http.StatusBadRequest {
		t.Errorf("301 characters: %d, want 400", w.Code)
	}
	huge := fmt.Sprintf(`{"route":"/","name":"Error","message":%q,"version":"1","client":"web"}`, strings.Repeat("x", clienterror.MaxBytes))
	if w := post(a.user, huge); w.Code != http.StatusRequestEntityTooLarge || !strings.Contains(w.Body.String(), `"too_large"`) {
		t.Errorf("over 2 KiB: %d %s, want 413 too_large", w.Code, w.Body)
	}
	if w := post(a.user, good+`{}`); w.Code != http.StatusBadRequest {
		t.Errorf("trailing data: %d, want 400", w.Code)
	}
	if got := took(); len(got) != 0 {
		t.Errorf("refused bodies logged %q", got)
	}

	for ; sent < clienterror.PerHour; sent++ {
		if w := post(a.user, good); w.Code != http.StatusNoContent {
			t.Fatalf("report %d: %d, want 204", sent+1, w.Code)
		}
	}
	w := post(a.user, good)
	if w.Code != http.StatusTooManyRequests || w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), `"rate_limited"`) {
		t.Errorf("report %d: %d %s (Retry-After %q), want 429 rate_limited", sent+1, w.Code, w.Body, w.Header().Get("Retry-After"))
	}
	// Another account has its own hour.
	if w := post(a.admin, good); w.Code != http.StatusNoContent {
		t.Errorf("another account: %d, want 204", w.Code)
	}
	for _, line := range took() {
		if strings.Contains(line, "gate-") || strings.Contains(line, "192.0.2.10") {
			t.Errorf("line names the account or the address: %q", line)
		}
	}
}

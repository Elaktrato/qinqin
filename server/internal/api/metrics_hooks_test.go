package api_test

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"qinqin/internal/api"
	"qinqin/internal/dbtest"
	"qinqin/internal/metrics"
)

// The sync handlers count their rounds by direction and result (#158).
func TestMetricsSyncRounds(t *testing.T) {
	sqlDB := dbtest.Open(t)
	ts := newTestServer(sqlDB, api.New(sqlDB, t.TempDir(), nil))
	defer ts.Close()
	tok := registerUser(t, ts.URL, "metricsuser", "")

	val := func(dir, res string) float64 {
		return metrics.Value("qinqin_sync_rounds_total", map[string]string{"direction": dir, "result": res})
	}
	pushOK, pushBad, pullOK, pullBad := val("push", "ok"), val("push", "client_error"), val("pull", "ok"), val("pull", "client_error")
	items := metrics.Value("qinqin_sync_pushed_items_total", nil)

	resp := doJSON(t, http.MethodPost, ts.URL, "/api/sync/push", tok, map[string]any{
		"rows": []map[string]any{{"key": "metrics-test", "data": map[string]int{"a": 1}, "updatedAt": "2026-12-01T10:00:00Z"}},
	})
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("push = %d", resp.StatusCode)
	}
	resp = doJSON(t, http.MethodPost, ts.URL, "/api/sync/push", tok, map[string]any{"events": "not a list"})
	io.Copy(io.Discard, resp.Body)
	resp = doJSON(t, http.MethodGet, ts.URL, "/api/sync/pull?v=2", tok, nil)
	io.Copy(io.Discard, resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("pull = %d", resp.StatusCode)
	}
	resp = doJSON(t, http.MethodGet, ts.URL, "/api/sync/pull?v=2&page=garbage", tok, nil)
	io.Copy(io.Discard, resp.Body)

	if got := val("push", "ok"); got < pushOK+1 {
		t.Errorf("push ok = %v, want at least %v", got, pushOK+1)
	}
	if got := val("push", "client_error"); got < pushBad+1 {
		t.Errorf("push client_error = %v, want at least %v", got, pushBad+1)
	}
	if got := val("pull", "ok"); got < pullOK+1 {
		t.Errorf("pull ok = %v, want at least %v", got, pullOK+1)
	}
	if got := val("pull", "client_error"); got < pullBad+1 {
		t.Errorf("pull client_error = %v, want at least %v", got, pullBad+1)
	}
	if got := metrics.Value("qinqin_sync_pushed_items_total", nil); got < items+1 {
		t.Errorf("pushed items = %v, want at least %v", got, items+1)
	}
}

// A wrong password counts as a sign-in failure; a throttled one counts by
// the throttle's name (#158).
func TestMetricsSignInFailuresAndThrottles(t *testing.T) {
	ts, _, _ := newLimitServer(t)
	registerUser(t, ts.URL, "metricsadmin", "")
	failures := metrics.Value("qinqin_auth_login_failures_total", nil)
	pair := metrics.Value("qinqin_auth_throttled_total", map[string]string{"layer": "pair"})
	for range 12 {
		authCall(t, ts, "/api/auth/login", "198.51.100.9", "metricsadmin", "wrong-password")
	}
	if got := metrics.Value("qinqin_auth_login_failures_total", nil); got < failures+1 {
		t.Errorf("login failures = %v, want at least %v", got, failures+1)
	}
	if got := metrics.Value("qinqin_auth_throttled_total", map[string]string{"layer": "pair"}); got < pair+1 {
		t.Errorf("pair throttles = %v, want at least %v", got, pair+1)
	}
}

// Every throttle name the server passes to logThrottled (directly or through
// codeBudgetNamed) is one the metrics report by name, so a new throttle is
// not silently counted as "other".
func TestMetricsKnowEveryThrottleName(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	direct := regexp.MustCompile(`logThrottled\("([^"]+)"\)`)
	named := regexp.MustCompile(`codeBudgetNamed\([^)]*?"([^"]+)",\s*"([^"]+)"\)`)
	seen := 0
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range direct.FindAllStringSubmatch(string(b), -1) {
			seen++
			if !metrics.KnownThrottle(m[1]) {
				t.Errorf("%s: throttle %q is not in internal/metrics' throttleNames", f, m[1])
			}
		}
		for _, m := range named.FindAllStringSubmatch(string(b), -1) {
			for _, name := range m[1:] {
				seen++
				if !metrics.KnownThrottle(name) {
					t.Errorf("%s: throttle %q is not in internal/metrics' throttleNames", f, name)
				}
			}
		}
	}
	if seen < 10 {
		t.Fatalf("found only %d throttle names; the patterns are stale", seen)
	}
}

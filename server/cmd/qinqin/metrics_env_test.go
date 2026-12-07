package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
)

const testMetricsToken = "metrics-token-0123456789abcdefghijklmnop"

func envOf(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

// A bad metrics configuration stops startup before anything is opened.
func TestServeRejectsMetricsOnAllInterfacesWithoutToken(t *testing.T) {
	t.Setenv("QINQIN_METRICS_ADDR", ":9090")
	data := t.TempDir()
	err := serveCmd([]string{"--addr", "127.0.0.1:0", "--data", data})
	if err == nil || !strings.Contains(err.Error(), "QINQIN_METRICS_TOKEN") {
		t.Fatalf("serveCmd error = %v, want one asking for QINQIN_METRICS_TOKEN", err)
	}
	if _, err := os.Stat(filepath.Join(data, "qinqin.db")); err == nil {
		t.Error("the database was opened before the configuration was checked")
	}
}

// startMetricsServe runs serve on a loopback port and returns the main address,
// the metrics address ("" when off) and a stop function.
func startMetricsServe(t *testing.T) (mainAddr, metricsAddr string, stop func()) {
	t.Helper()
	quietServeEnv(t)
	captureLog(t)
	ctx, cancel := context.WithCancel(context.Background())
	addrCh := make(chan string, 1)
	metricsCh := make(chan string, 1)
	prev := metricsListening
	metricsListening = func(a net.Addr) { metricsCh <- a.String() }
	listen := func() (net.Listener, error) {
		ln, err := net.Listen("tcp", "127.0.0.1:0")
		if err == nil {
			addrCh <- ln.Addr().String()
		}
		return ln, err
	}
	done := make(chan error, 1)
	go func() { done <- serve(ctx, t.TempDir(), listen) }()
	select {
	case mainAddr = <-addrCh:
	case err := <-done:
		t.Fatalf("serve returned before listening: %v", err)
	case <-time.After(60 * time.Second):
		t.Fatal("serve did not listen")
	}
	if os.Getenv("QINQIN_METRICS_ADDR") != "" {
		select {
		case metricsAddr = <-metricsCh:
		case <-time.After(10 * time.Second):
		}
	} else {
		select {
		case metricsAddr = <-metricsCh:
		case <-time.After(200 * time.Millisecond): // it would have started right after the main listener
		}
	}
	return mainAddr, metricsAddr, func() {
		cancel()
		select {
		case <-done:
		case <-time.After(30 * time.Second):
			t.Error("serve did not stop")
		}
		metricsListening = prev
	}
}

func get(t *testing.T, url, token string) (int, string) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, url, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// Off by default: no metrics listener, and the public port never has
// /metrics (the web app's fallback answers, never the exposition).
func TestServeMetricsOffByDefault(t *testing.T) {
	mainAddr, metricsAddr, stop := startMetricsServe(t)
	defer stop()
	if metricsAddr != "" {
		t.Fatalf("a metrics listener started at %s with metrics off", metricsAddr)
	}
	_, body := get(t, "http://"+mainAddr+"/metrics", "")
	if strings.Contains(body, "qinqin_http_requests_total") || strings.Contains(body, "go_goroutines") {
		t.Error("the main port serves metrics")
	}
}

// On: a separate listener serves the exposition (it parses), the main port
// still has no /metrics, a token is enforced, and real requests carrying a
// user name, an email and a search term leave none of them in the output.
func TestServeMetricsOnSeparateListener(t *testing.T) {
	t.Setenv("QINQIN_METRICS_ADDR", "127.0.0.1:0")
	t.Setenv("QINQIN_METRICS_TOKEN", testMetricsToken)
	mainAddr, metricsAddr, stop := startMetricsServe(t)
	defer stop()
	if metricsAddr == "" {
		t.Fatal("no metrics listener")
	}
	if metricsAddr == mainAddr {
		t.Fatal("metrics share the main port")
	}
	_, body := get(t, "http://"+mainAddr+"/metrics", testMetricsToken)
	if strings.Contains(body, "qinqin_http_requests_total") {
		t.Error("the main port serves metrics even with the token")
	}
	// Requests with personal data in the path, query and headers.
	get(t, "http://"+mainAddr+"/healthz", "")
	req, _ := http.NewRequest(http.MethodPost, "http://"+mainAddr+"/api/auth/login", strings.NewReader(`{"username":"zqalice","password":"zqsecret-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "zqagent/1.0")
	if resp, err := http.DefaultClient.Do(req); err == nil {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}
	get(t, "http://"+mainAddr+"/api/search?q=zqterm", "")
	get(t, "http://"+mainAddr+"/api/admin/backup/zqticket", "")
	get(t, "http://"+mainAddr+"/api/account/zqbob@example.com", "")

	if code, _ := get(t, "http://"+metricsAddr+"/metrics", ""); code != http.StatusUnauthorized {
		t.Errorf("scrape without the token = %d, want 401", code)
	}
	if code, _ := get(t, "http://"+metricsAddr+"/metrics", strings.Repeat("y", len(testMetricsToken))); code != http.StatusUnauthorized {
		t.Errorf("scrape with a wrong token = %d, want 401", code)
	}
	if code, _ := get(t, "http://"+metricsAddr+"/api/version", testMetricsToken); code != http.StatusNotFound {
		t.Errorf("the metrics listener serves /api/version: %d", code)
	}
	code, expo := get(t, "http://"+metricsAddr+"/metrics", testMetricsToken)
	if code != http.StatusOK {
		t.Fatalf("scrape = %d", code)
	}
	parser := expfmt.NewTextParser(model.UTF8Validation)
	fams, err := parser.TextToMetricFamilies(strings.NewReader(expo))
	if err != nil {
		t.Fatalf("exposition does not parse: %v", err)
	}
	for _, name := range []string{"qinqin_http_requests_total", "qinqin_http_request_duration_seconds", "qinqin_db_file_bytes", "qinqin_build_info", "go_goroutines", "qinqin_auth_login_failures_total"} {
		if fams[name] == nil {
			t.Errorf("%s missing", name)
		}
	}
	for _, want := range []string{`route="/healthz"`, `route="/api/auth/login"`, `route="/api/admin/backup/{ticket}"`} {
		if !strings.Contains(expo, want) {
			t.Errorf("exposition lacks %s", want)
		}
	}
	for _, leak := range []string{"zqalice", "zqsecret", "zqagent", "zqterm", "zqticket", "zqbob", "example.com", "127.0.0.1", testMetricsToken} {
		if strings.Contains(expo, leak) {
			t.Errorf("the exposition contains %q", leak)
		}
	}
}

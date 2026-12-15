package metrics

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	dto "github.com/prometheus/client_model/go"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
)

// scrape serves reg's /metrics with token and parses the answer as the
// Prometheus text format: a body that does not parse fails the test.
func scrape(t *testing.T, h http.Handler, token string) (string, map[string]*dto.MetricFamily) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("scrape: status %d, body %q", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	p := expfmt.NewTextParser(model.UTF8Validation)
	fams, err := p.TextToMetricFamilies(strings.NewReader(body))
	if err != nil {
		t.Fatalf("exposition does not parse: %v\n%s", err, body)
	}
	return body, fams
}

// find returns the sample of fam whose labels equal want, or nil.
func find(fam *dto.MetricFamily, want map[string]string) *dto.Metric {
	if fam == nil {
		return nil
	}
	for _, m := range fam.Metric {
		got := map[string]string{}
		for _, l := range m.Label {
			got[l.GetName()] = l.GetValue()
		}
		if len(got) != len(want) {
			continue
		}
		match := true
		for k, v := range want {
			if got[k] != v {
				match = false
			}
		}
		if match {
			return m
		}
	}
	return nil
}

func counterOf(fam *dto.MetricFamily, labels map[string]string) float64 {
	m := find(fam, labels)
	if m == nil || m.Counter == nil {
		return 0
	}
	return m.Counter.GetValue()
}

func newTestRegistry(t *testing.T) (*Registry, http.Handler) {
	t.Helper()
	reg := NewRegistry(Options{})
	return reg, reg.Handler("")
}

func TestInstrumentUsesRoutePatternNeverThePath(t *testing.T) {
	reg, h := newTestRegistry(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/items/{id}", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "hello") })
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {})
	srv := reg.Instrument(mux)

	for _, target := range []string{
		"/api/items/alice@example.com?q=%E6%BC%A2%E5%AD%97",
		"/api/items/4711",
		"/healthz",
		"/nowhere/bob-secret-ticket",
	} {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.Header.Set("User-Agent", "carol-agent/1.0")
		req.Header.Set("Authorization", "Bearer dave-token-value")
		req.RemoteAddr = "203.0.113.77:5555"
		srv.ServeHTTP(httptest.NewRecorder(), req)
	}
	brew := httptest.NewRequest("BREW", "/api/items/1", nil)
	srv.ServeHTTP(httptest.NewRecorder(), brew)

	body, fams := scrape(t, h, "")
	req := fams["qinqin_http_requests_total"]
	if got := counterOf(req, map[string]string{"route": "/api/items/{id}", "method": "GET", "code": "2xx"}); got != 2 {
		t.Errorf("GET /api/items/{id} 2xx = %v, want 2\n%s", got, body)
	}
	if got := counterOf(req, map[string]string{"route": "/healthz", "method": "GET", "code": "2xx"}); got != 1 {
		t.Errorf("/healthz = %v, want 1", got)
	}
	if got := counterOf(req, map[string]string{"route": "unmatched", "method": "GET", "code": "4xx"}); got != 1 {
		t.Errorf("unmatched 4xx = %v, want 1\n%s", got, body)
	}
	if got := counterOf(req, map[string]string{"route": "unmatched", "method": "other", "code": "4xx"}); got != 1 {
		t.Errorf("BREW = %v, want method other\n%s", got, body)
	}
	if got := counterOf(fams["qinqin_http_response_bytes_total"], map[string]string{"route": "/api/items/{id}", "method": "GET", "code": "2xx"}); got != 10 {
		t.Errorf("response bytes = %v, want 10", got)
	}
	if find(fams["qinqin_http_request_duration_seconds"], map[string]string{"route": "/api/items/{id}", "method": "GET", "code": "2xx"}) == nil {
		t.Errorf("no duration histogram for the route\n%s", body)
	}
	// Only names, help texts and labels can carry request data; the sample
	// values are runtime numbers (go_memstats_mallocs_total 847115) that hold
	// a digit run like "4711" by chance, so they are left out of the check.
	text := exposedText(fams)
	for _, leak := range []string{"alice", "example.com", "4711", "bob-secret", "carol", "dave-token", "203.0.113", "漢字", "%E6"} {
		if strings.Contains(text, leak) {
			t.Errorf("the exposition contains %q", leak)
		}
	}
}

// exposedText joins every family's name and help text and every label name
// and value of every sample: all of the exposition but the numbers.
func exposedText(fams map[string]*dto.MetricFamily) string {
	var b strings.Builder
	for name, fam := range fams {
		b.WriteString(name + "\n" + fam.GetHelp() + "\n")
		for _, m := range fam.Metric {
			for _, l := range m.Label {
				b.WriteString(l.GetName() + "=" + l.GetValue() + "\n")
			}
		}
	}
	return b.String()
}

func TestInstrumentStatusClasses(t *testing.T) {
	reg, h := newTestRegistry(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /a", func(w http.ResponseWriter, r *http.Request) {}) // nothing written: 200
	mux.HandleFunc("GET /b", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) })
	mux.HandleFunc("GET /c", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusEarlyHints) // informational first, then the real answer
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	mux.HandleFunc("GET /d", func(w http.ResponseWriter, r *http.Request) { panic(http.ErrAbortHandler) })
	mux.HandleFunc("GET /e", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusFound) })
	srv := reg.Instrument(mux)
	for _, p := range []string{"/a", "/b", "/c", "/e"} {
		srv.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, p, nil))
	}
	func() {
		defer func() {
			if p := recover(); p != http.ErrAbortHandler {
				t.Errorf("the panic was not passed on: %v", p)
			}
		}()
		srv.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/d", nil))
	}()
	_, fams := scrape(t, h, "")
	for route, code := range map[string]string{"/a": "2xx", "/b": "4xx", "/c": "5xx", "/d": "5xx", "/e": "3xx"} {
		if got := counterOf(fams["qinqin_http_requests_total"], map[string]string{"route": route, "method": "GET", "code": code}); got != 1 {
			t.Errorf("%s %s = %v, want 1", route, code, got)
		}
	}
	if g := fams["qinqin_http_requests_in_flight"]; g == nil || g.Metric[0].Gauge.GetValue() != 0 {
		t.Errorf("in flight after the requests = %v, want 0", g)
	}
}

func TestInstrumentCountsInFlight(t *testing.T) {
	reg, h := newTestRegistry(t)
	entered, release := make(chan struct{}), make(chan struct{})
	srv := reg.Instrument(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entered <- struct{}{}
		<-release
	}))
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			srv.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
		}()
	}
	<-entered
	<-entered
	_, fams := scrape(t, h, "")
	if got := fams["qinqin_http_requests_in_flight"].Metric[0].Gauge.GetValue(); got != 2 {
		t.Errorf("in flight = %v, want 2", got)
	}
	close(release)
	wg.Wait()
}

// flushRecorder notes Flush calls and deadlines like a real connection.
type flushRecorder struct {
	*httptest.ResponseRecorder
	deadline time.Time
}

func (f *flushRecorder) SetWriteDeadline(t time.Time) error { f.deadline = t; return nil }

func TestInstrumentKeepsTheResponseController(t *testing.T) {
	reg, _ := newTestRegistry(t)
	var flushErr, deadlineErr error
	var readFrom bool
	srv := reg.Instrument(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rc := http.NewResponseController(w)
		deadlineErr = rc.SetWriteDeadline(time.Unix(42, 0))
		io.WriteString(w, "a")
		flushErr = rc.Flush()
		_, readFrom = w.(io.ReaderFrom)
		io.Copy(w, bytes.NewReader([]byte("bcd")))
	}))
	rec := &flushRecorder{ResponseRecorder: httptest.NewRecorder()}
	srv.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if deadlineErr != nil || !rec.deadline.Equal(time.Unix(42, 0)) {
		t.Errorf("SetWriteDeadline did not reach the connection: %v", deadlineErr)
	}
	if flushErr != nil || !rec.Flushed {
		t.Errorf("Flush did not reach the connection: %v", flushErr)
	}
	if !readFrom {
		t.Error("the wrapper hides io.ReaderFrom (sendfile)")
	}
	if rec.Body.String() != "abcd" {
		t.Errorf("body %q", rec.Body.String())
	}
}

func TestRouteLabel(t *testing.T) {
	for in, want := range map[string]string{
		"":                          "unmatched",
		"/":                         "/",
		"/api/":                     "/api/",
		"GET /api/version":          "/api/version",
		"DELETE /api/x/{id}":        "/api/x/{id}",
		"GET example.com/a/{b...}":  "/a/{b...}",
		"/healthz/{$}":              "/healthz/{$}",
		"GET  /api/two-spaces/{id}": "/api/two-spaces/{id}",
		"no slash at all":           "unmatched",
	} {
		if got := routeLabel(in); got != want {
			t.Errorf("routeLabel(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestLabelSets pins every metric's label names: a new label is a decision
// (privacy and cardinality, docs/wiki/Admin-metrics.md), not an accident.
func TestLabelSets(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "qinqin.db"), []byte("12345"), 0o600)
	reg := NewRegistry(Options{
		DataDir:       dir,
		MailQueue:     func() int { return 3 },
		SchemaVersion: func() (int, bool) { return 79, true },
		Build:         Build{Version: "1.2.3", Commit: "abc123"},
	})
	// Touch every labelled family so it shows up in the exposition.
	srv := reg.Instrument(http.NotFoundHandler())
	srv.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	SyncRound("push", "ok", 2)
	SyncRound("pull", "error", 0)
	LoginFailed()
	Throttled("pair")
	SetPackTypes([]string{"dict"})
	PackImported("dict", true, time.Second)
	BackupFinished("server", true, time.Second)
	MailDelivered("sent")
	AICall("anthropic", true)
	UpdateChecked("ok")

	_, fams := scrape(t, reg.Handler(""), "")
	want := map[string][]string{
		"qinqin_http_requests_total":                   {"code", "method", "route"},
		"qinqin_http_request_duration_seconds":         {"code", "method", "route"},
		"qinqin_http_response_bytes_total":             {"code", "method", "route"},
		"qinqin_http_requests_in_flight":               {},
		"qinqin_sync_rounds_total":                     {"direction", "result"},
		"qinqin_sync_pushed_items_total":               {},
		"qinqin_auth_login_failures_total":             {},
		"qinqin_auth_throttled_total":                  {"layer"},
		"qinqin_pack_import_duration_seconds":          {"result", "type"},
		"qinqin_backup_runs_total":                     {"kind", "result"},
		"qinqin_backup_duration_seconds":               {"kind", "result"},
		"qinqin_backup_last_success_timestamp_seconds": {"kind"},
		"qinqin_mail_deliveries_total":                 {"result"},
		"qinqin_mail_queue_length":                     {},
		"qinqin_ai_calls_total":                        {"provider", "result"},
		"qinqin_update_checks_total":                   {"result"},
		"qinqin_db_file_bytes":                         {"file"},
		"qinqin_db_schema_version":                     {},
		"qinqin_build_info":                            {"commit", "goversion", "version"},
	}
	for name, labels := range want {
		fam := fams[name]
		if fam == nil {
			t.Errorf("%s is missing", name)
			continue
		}
		for _, m := range fam.Metric {
			var got []string
			for _, l := range m.Label {
				got = append(got, l.GetName())
			}
			sort.Strings(got)
			if strings.Join(got, ",") != strings.Join(labels, ",") {
				t.Errorf("%s labels = %v, want %v", name, got, labels)
			}
		}
	}
	for name := range fams {
		if strings.HasPrefix(name, "qinqin_") {
			if _, ok := want[name]; !ok {
				t.Errorf("%s is not in the pinned list (add it here and to docs/wiki/Admin-metrics.md)", name)
			}
		} else if !strings.HasPrefix(name, "go_") && !strings.HasPrefix(name, "process_") && !strings.HasPrefix(name, "promhttp_") {
			t.Errorf("unexpected metric family %s", name)
		}
	}
	if _, ok := fams["go_goroutines"]; !ok {
		t.Error("the Go runtime collector is missing")
	}
	if m := find(fams["qinqin_db_file_bytes"], map[string]string{"file": "db"}); m == nil || m.Gauge.GetValue() != 5 {
		t.Errorf("db file bytes = %v, want 5", m)
	}
	if m := find(fams["qinqin_db_file_bytes"], map[string]string{"file": "wal"}); m == nil || m.Gauge.GetValue() != 0 {
		t.Errorf("a missing WAL file should read 0, got %v", m)
	}
	if v := fams["qinqin_mail_queue_length"].Metric[0].Gauge.GetValue(); v != 3 {
		t.Errorf("mail queue = %v", v)
	}
	if v := fams["qinqin_db_schema_version"].Metric[0].Gauge.GetValue(); v != 79 {
		t.Errorf("schema version = %v", v)
	}
}

// TestDomainLabelsAreBounded feeds values a request could choose into every
// domain hook: each lands on a fixed word.
func TestDomainLabelsAreBounded(t *testing.T) {
	reg := NewRegistry(Options{})
	Throttled("evezq@example.com")
	PackImported("../../etc/passwdzq", false, time.Millisecond)
	BackupFinished("frankzq's backup", false, time.Millisecond)
	MailDelivered("gracezq@example.com")
	AICall("custom-heidizq-endpoint", false)
	AICall("https://ivanzq.example/v1", true)
	UpdateChecked("judyzq")
	SyncRound("sidewayszq", "malloryzq", 0)
	body, fams := scrape(t, reg.Handler(""), "")
	for _, leak := range []string{"evezq", "passwdzq", "frankzq", "gracezq", "heidizq", "ivanzq", "judyzq", "sidewayszq", "malloryzq"} {
		if strings.Contains(body, leak) {
			t.Errorf("the exposition contains %q", leak)
		}
	}
	if counterOf(fams["qinqin_ai_calls_total"], map[string]string{"provider": "custom", "result": "error"}) < 1 {
		t.Error("a custom endpoint id is not labelled custom")
	}
	if counterOf(fams["qinqin_ai_calls_total"], map[string]string{"provider": "other", "result": "ok"}) < 1 {
		t.Error("an unknown provider is not labelled other")
	}
	if counterOf(fams["qinqin_auth_throttled_total"], map[string]string{"layer": "other"}) < 1 {
		t.Error("an unknown throttle layer is not labelled other")
	}
}

func TestHandlerServesOnlyMetrics(t *testing.T) {
	reg := NewRegistry(Options{})
	h := reg.Handler("")
	for _, tc := range []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/metrics", 200},
		{http.MethodHead, "/metrics", 200},
		{http.MethodPost, "/metrics", 405},
		{http.MethodGet, "/", 404},
		{http.MethodGet, "/metrics/x", 404},
		{http.MethodGet, "/api/version", 404},
		{http.MethodGet, "/debug/pprof/", 404},
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != tc.want {
			t.Errorf("%s %s = %d, want %d", tc.method, tc.path, rec.Code, tc.want)
		}
	}
}

func TestHandlerBearerToken(t *testing.T) {
	const token = "0123456789abcdef0123456789abcdef-metrics"
	reg := NewRegistry(Options{})
	h := reg.Handler(token)
	for _, tc := range []struct {
		name, auth string
		want       int
	}{
		{"none", "", 401},
		{"wrong", "Bearer " + strings.Repeat("x", len(token)), 401},
		{"prefix", "Bearer " + token[:10], 401},
		{"longer", "Bearer " + token + "x", 401},
		{"basic", "Basic " + token, 401},
		{"lowercase scheme", "bearer " + token, 200},
		{"right", "Bearer " + token, 200},
	} {
		req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
		if tc.auth != "" {
			req.Header.Set("Authorization", tc.auth)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s: status %d, want %d", tc.name, rec.Code, tc.want)
		}
		if tc.want == 401 {
			if rec.Header().Get("WWW-Authenticate") != `Bearer realm="metrics"` {
				t.Errorf("%s: WWW-Authenticate = %q", tc.name, rec.Header().Get("WWW-Authenticate"))
			}
			if strings.Contains(rec.Body.String(), "qinqin_") {
				t.Errorf("%s: a refused scrape got metrics", tc.name)
			}
		}
	}
	scrape(t, h, token)
}

// BenchmarkInstrument measures what the middleware adds to a request; compare
// with BenchmarkBare (the same handler without it).
func BenchmarkInstrument(b *testing.B) {
	reg := NewRegistry(Options{})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/items/{id}", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
	h := reg.Instrument(mux)
	req := httptest.NewRequest(http.MethodGet, "/api/items/1", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		h.ServeHTTP(discard{}, req)
	}
}

func BenchmarkBare(b *testing.B) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/items/{id}", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
	req := httptest.NewRequest(http.MethodGet, "/api/items/1", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		mux.ServeHTTP(discard{}, req)
	}
}

func BenchmarkInstrumentParallel(b *testing.B) {
	reg := NewRegistry(Options{})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/items/{id}", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
	h := reg.Instrument(mux)
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		req := httptest.NewRequest(http.MethodGet, "/api/items/1", nil)
		for pb.Next() {
			h.ServeHTTP(discard{}, req)
		}
	})
}

type discard struct{}

func (discard) Header() http.Header         { return http.Header{} }
func (discard) Write(b []byte) (int, error) { return len(b), nil }
func (discard) WriteHeader(int)             {}

func TestValueReadsDomainCounters(t *testing.T) {
	before := Value("qinqin_update_checks_total", map[string]string{"result": "offline"})
	UpdateChecked("offline")
	if got := Value("qinqin_update_checks_total", map[string]string{"result": "offline"}); got != before+1 {
		t.Errorf("Value = %v, want %v", got, before+1)
	}
	SetPackTypes([]string{"dict"})
	n := Value("qinqin_pack_import_duration_seconds", map[string]string{"type": "dict", "result": "error"})
	PackImported("dict", false, time.Second)
	if got := Value("qinqin_pack_import_duration_seconds", map[string]string{"type": "dict", "result": "error"}); got != n+1 {
		t.Errorf("histogram count = %v, want %v", got, n+1)
	}
}

// Sum adds a family's samples whose labels include the given ones (#338:
// the dashboard's counters since start, the same numbers /metrics shows).
func TestSumAddsMatchingSamples(t *testing.T) {
	errs := Sum("qinqin_ai_calls_total", map[string]string{"result": "error"})
	all := Sum("qinqin_ai_calls_total", nil)
	AICall("openai", false)
	AICall("anthropic", false)
	AICall("openai", true)
	if got := Sum("qinqin_ai_calls_total", map[string]string{"result": "error"}); got != errs+2 {
		t.Errorf("errors = %v, want %v", got, errs+2)
	}
	if got := Sum("qinqin_ai_calls_total", nil); got != all+3 {
		t.Errorf("all = %v, want %v", got, all+3)
	}
	if got := Sum("qinqin_no_such_total", nil); got != 0 {
		t.Errorf("unknown family = %v", got)
	}
}

// A middleware between the outer mux and a nested one may hand the nested
// one a copy of the request; the route the nested router notes still names
// the request, and a nested router that matched nothing makes it unmatched.
func TestInstrumentUsesTheNestedRouteThroughACopiedRequest(t *testing.T) {
	reg, h := newTestRegistry(t)
	inner := http.NewServeMux()
	inner.HandleFunc("GET /api/items/{id}", func(w http.ResponseWriter, r *http.Request) {})
	root := http.NewServeMux()
	root.Handle("/api/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r = r.WithContext(r.Context()) // a copy, as a gate that adds to the context makes
		_, pattern := inner.Handler(r)
		NoteRoute(r.Context(), pattern)
		inner.ServeHTTP(w, r)
	}))
	srv := reg.Instrument(root)
	for _, target := range []string{"/api/items/1", "/api/items/2", "/api/nothing"} {
		srv.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, target, nil))
	}
	body, fams := scrape(t, h, "")
	req := fams["qinqin_http_requests_total"]
	if got := counterOf(req, map[string]string{"route": "/api/items/{id}", "method": "GET", "code": "2xx"}); got != 2 {
		t.Errorf("nested route = %v, want 2\n%s", got, body)
	}
	if got := counterOf(req, map[string]string{"route": "unmatched", "method": "GET", "code": "4xx"}); got != 1 {
		t.Errorf("nested unmatched = %v, want 1\n%s", got, body)
	}
	if strings.Contains(body, `route="/api/"`) {
		t.Errorf("labelled with the outer mount point\n%s", body)
	}
}

func TestRoutePatternWithoutASlotIsTheRequestPattern(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/x", nil)
	r.Pattern = "GET /x"
	NoteRoute(r.Context(), "GET /y") // no slot: nothing to note
	if got := RoutePattern(r); got != "GET /x" {
		t.Errorf("RoutePattern = %q, want the request's own", got)
	}
	r2 := WithRouteSlot(r)
	if WithRouteSlot(r2) != r2 {
		t.Error("a request with a slot gets no second one")
	}
	if got := RoutePattern(r2); got != "GET /x" {
		t.Errorf("before a note = %q, want the request's own", got)
	}
	NoteRoute(r2.WithContext(r2.Context()).Context(), "GET /y")
	if got := RoutePattern(r2); got != "GET /y" {
		t.Errorf("after a note on a copy = %q, want GET /y", got)
	}
}

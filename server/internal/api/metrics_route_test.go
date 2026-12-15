package api

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"qinqin/internal/metrics"
)

// routeTestRoutes mounts a route that flushes its answer and one that
// panics, both for a signed-in caller.
func routeTestRoutes(s *server) {
	s.test.routes = append(s.test.routes,
		route{"GET /api/test-flush/{id}", func(w http.ResponseWriter, r *http.Request) {
			if s.requireUser(w, r) == nil {
				return
			}
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
		}, accUser, nil, noTok, ownSelf},
		route{"GET /api/test-panic/{id}", func(w http.ResponseWriter, r *http.Request) {
			if s.requireUser(w, r) == nil {
				return
			}
			panic("test panic")
		}, accUser, nil, noTok, ownSelf},
	)
}

// The metrics label a request by the route the API matched, whether it
// came with the session cookie or a bearer token: the cookie gate hands the
// API mux a copy of the request, so the pattern travels in the route slot.
func TestMetricsLabelCookieRequestsByTheirRoute(t *testing.T) {
	w := newCookieWorld(t, routeTestRoutes)
	c, key := w.loginCookie(t, nil)
	bearer := w.legacyBearer(t)

	reg := metrics.NewRegistry(metrics.Options{})
	root := http.NewServeMux()
	root.Handle("/api/", w.h) // as cmd/qinqin mounts the API
	srv := reg.Instrument(root)
	serve := func(path string, prep func(r *http.Request)) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.RemoteAddr = "192.0.2.10:1234"
		prep(r)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, r)
		return rec
	}

	if rec := serve("/api/auth/me", withCookie(c, key)); rec.Code != 200 {
		t.Fatalf("me with cookie = %d %s", rec.Code, rec.Body)
	}
	if rec := serve("/api/auth/me", asBearer(bearer)); rec.Code != 200 {
		t.Fatalf("me with bearer = %d %s", rec.Code, rec.Body)
	}
	if rec := serve("/api/no-such-route", withCookie(c, key)); rec.Code != 404 {
		t.Fatalf("unknown route with cookie = %d", rec.Code)
	}
	rec := serve("/api/test-flush/7", withCookie(c, key))
	if rec.Code != 200 || !rec.Flushed {
		t.Errorf("flush with cookie: code %d, flushed %v; the flush must reach the connection", rec.Code, rec.Flushed)
	}

	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	if rec := serve("/api/test-panic/7", withCookie(c, key)); rec.Code != 500 {
		t.Errorf("panic with cookie = %d", rec.Code)
	}
	if !strings.Contains(logs.String(), `api: panic in "GET /api/test-panic/{id}"`) {
		t.Errorf("the panic log names the route pattern:\n%s", logs.String())
	}

	scrape := httptest.NewRecorder()
	reg.Handler("").ServeHTTP(scrape, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := scrape.Body.String()
	for _, want := range []string{
		`qinqin_http_requests_total{code="2xx",method="GET",route="/api/auth/me"} 2`,
		`qinqin_http_requests_total{code="4xx",method="GET",route="unmatched"} 1`,
		`qinqin_http_requests_total{code="2xx",method="GET",route="/api/test-flush/{id}"} 1`,
		`qinqin_http_requests_total{code="5xx",method="GET",route="/api/test-panic/{id}"} 1`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(body, `route="/api/"`) {
		t.Errorf("a request is labelled with the mount point /api/ instead of its route:\n%s", grepLines(body, "qinqin_http_requests_total"))
	}
}

// Without the metrics middleware the panic log still names the API route.
func TestPanicLogNamesTheRouteOfACookieRequest(t *testing.T) {
	w := newCookieWorld(t, routeTestRoutes)
	c, key := w.loginCookie(t, nil)
	root := http.NewServeMux()
	root.Handle("/api/", w.h)
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	r := httptest.NewRequest(http.MethodGet, "/api/test-panic/7", nil)
	r.RemoteAddr = "192.0.2.10:1234"
	withCookie(c, key)(r)
	rec := httptest.NewRecorder()
	root.ServeHTTP(rec, r)
	if rec.Code != 500 || !strings.Contains(logs.String(), `api: panic in "GET /api/test-panic/{id}"`) {
		t.Errorf("code %d, log:\n%s", rec.Code, logs.String())
	}
}

func grepLines(s, sub string) string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if strings.Contains(l, sub) {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

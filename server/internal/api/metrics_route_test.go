package api

import (
	"bytes"
	"errors"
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
		route{"GET /api/test-flush-panic/{id}", func(w http.ResponseWriter, r *http.Request) {
			if s.requireUser(w, r) == nil {
				return
			}
			w.(http.Flusher).Flush()
			panic("test panic after flush")
		}, accUser, nil, noTok, ownSelf},
	)
}

// The metrics label a request by the route the API matched, whether it
// came with the session cookie or a bearer token: the cookie gate hands the
// API mux a copy of the request, so the pattern travels in the route slot.
func TestMetricsLabelCookieRequestsByTheirRoute(t *testing.T) {
	w := newCookieWorld(t, routeTestRoutes, WithExtensionOrigins(DefaultExtensionOrigins))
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
	for name, prep := range map[string]func(*http.Request){"cookie": withCookie(c, key), "bearer": asBearer(bearer)} {
		rec := serve("/api/test-flush/7", prep)
		if rec.Code != 200 || !rec.Flushed {
			t.Errorf("flush with %s: code %d, flushed %v; the flush must reach the connection", name, rec.Code, rec.Flushed)
		}
	}
	preflight := func(r *http.Request) {
		r.Method = http.MethodOptions
		r.Header.Set("Origin", DefaultExtensionOrigins[0])
		r.Header.Set("Access-Control-Request-Method", http.MethodGet)
	}
	if rec := serve("/api/lookup", preflight); rec.Code != http.StatusNoContent {
		t.Errorf("preflight = %d", rec.Code)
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
	// A panic after a flush: the answer has started, so no error is
	// written into it.
	for name, prep := range map[string]func(*http.Request){"cookie": withCookie(c, key), "bearer": asBearer(bearer)} {
		if rec := serve("/api/test-flush-panic/7", prep); rec.Code != 200 || rec.Body.Len() != 0 {
			t.Errorf("panic after flush with %s = %d %q, want 200 and no body", name, rec.Code, rec.Body)
		}
	}

	scrape := httptest.NewRecorder()
	reg.Handler("").ServeHTTP(scrape, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := scrape.Body.String()
	for _, want := range []string{
		`qinqin_http_requests_total{code="2xx",method="GET",route="/api/auth/me"} 2`,
		`qinqin_http_requests_total{code="4xx",method="GET",route="unmatched"} 1`,
		`qinqin_http_requests_total{code="2xx",method="GET",route="/api/test-flush/{id}"} 2`,
		`qinqin_http_requests_total{code="2xx",method="OPTIONS",route="/api/lookup"} 1`,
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

// trackWriter passes a flush on through a wrapper that offers Flush only by
// Unwrap.
func TestTrackWriterFlushReachesTheConnection(t *testing.T) {
	rec := httptest.NewRecorder()
	tw := &trackWriter{ResponseWriter: &unwrapOnly{rec}}
	tw.Flush()
	if !rec.Flushed {
		t.Error("the flush did not reach the connection")
	}
	if !tw.wrote {
		t.Error("a flush must count as having written")
	}
}

// A flush that fails may have sent the headers already: the wrappers count
// it as written. Only a writer that cannot flush leaves them unwritten.
func TestFlushMarksTheAnswerStarted(t *testing.T) {
	failing := &failingFlush{httptest.NewRecorder()}
	noFlush := struct{ http.ResponseWriter }{httptest.NewRecorder()}

	tw := &trackWriter{ResponseWriter: failing}
	tw.Flush()
	rw := &recorded{ResponseWriter: failing}
	rw.Flush()
	if !tw.wrote || !rw.wrote {
		t.Errorf("failed flush: trackWriter wrote %v, recorded wrote %v; want both true", tw.wrote, rw.wrote)
	}

	tw = &trackWriter{ResponseWriter: noFlush}
	tw.Flush()
	rw = &recorded{ResponseWriter: noFlush}
	rw.Flush()
	if tw.wrote || rw.wrote {
		t.Errorf("unsupported flush: trackWriter wrote %v, recorded wrote %v; want both false", tw.wrote, rw.wrote)
	}
}

// recorded hands the flush's error to a ResponseController over it.
func TestRecordedFlushErrorReturnsTheFlushError(t *testing.T) {
	rw := &recorded{ResponseWriter: &failingFlush{httptest.NewRecorder()}}
	if err := http.NewResponseController(rw).Flush(); err == nil || err.Error() != "connection gone" {
		t.Errorf("Flush through a ResponseController = %v, want the underlying error", err)
	}
	if !rw.wrote {
		t.Error("a failed flush must count as having written")
	}
	rw = &recorded{ResponseWriter: struct{ http.ResponseWriter }{httptest.NewRecorder()}}
	if err := rw.FlushError(); !errors.Is(err, http.ErrNotSupported) || rw.wrote {
		t.Errorf("unsupported flush: err %v, wrote %v; want ErrNotSupported and false", err, rw.wrote)
	}
}

type failingFlush struct{ http.ResponseWriter }

func (f *failingFlush) FlushError() error { return errors.New("connection gone") }

type unwrapOnly struct{ http.ResponseWriter }

func (u *unwrapOnly) Unwrap() http.ResponseWriter { return u.ResponseWriter }

func grepLines(s, sub string) string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if strings.Contains(l, sub) {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

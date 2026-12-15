package metrics

import (
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// Instrument counts and times every request next serves, by route pattern,
// method and status class, and tracks the requests in flight. It reads
// nothing of the request but its method and the pattern the ServeMux matched
// (the one a nested router noted with NoteRoute, else r.Pattern), never the
// path, the query, a header or the body.
func (r *Registry) Instrument(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		req = WithRouteSlot(req)
		r.inFlight.Inc()
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w}
		done := false
		defer func() {
			r.inFlight.Dec()
			status := sw.status
			switch {
			case !done && status == 0:
				status = http.StatusInternalServerError // the handler panicked before answering
			case status == 0:
				status = http.StatusOK
			}
			c := r.children.get(r, labels{route: routeLabel(RoutePattern(req)), method: methodLabel(req.Method), code: codeLabel(status)})
			c.requests.Inc()
			c.duration.Observe(time.Since(start).Seconds())
			if sw.bytes > 0 {
				c.bytes.Add(float64(sw.bytes))
			}
		}()
		next.ServeHTTP(sw, req)
		done = true
	})
}

type labels struct{ route, method, code string }

type children struct {
	requests prometheus.Counter
	duration prometheus.Observer
	bytes    prometheus.Counter
}

// childCache keeps the labelled collectors per label set, so a request costs
// one lock-free map read instead of three label hashes. The key set is
// bounded by the route table × methods × status classes.
type childCache struct{ m sync.Map }

func (cc *childCache) get(r *Registry, l labels) *children {
	if c, ok := cc.m.Load(l); ok {
		return c.(*children)
	}
	c := &children{
		requests: r.requests.WithLabelValues(l.route, l.method, l.code),
		duration: r.duration.WithLabelValues(l.route, l.method, l.code),
		bytes:    r.bytes.WithLabelValues(l.route, l.method, l.code),
	}
	actual, _ := cc.m.LoadOrStore(l, c)
	return actual.(*children)
}

// routeLabel is the path part of a ServeMux pattern ("GET /api/x/{id}" ->
// "/api/x/{id}"): the method is its own label, and a host part is dropped.
// No pattern (nothing matched) is "unmatched".
func routeLabel(pattern string) string {
	i := strings.IndexByte(pattern, '/')
	if i < 0 {
		return "unmatched"
	}
	return pattern[i:]
}

// methodLabel is the request method when it is a standard one, else "other"
// (the client chooses the method, so it cannot pass through as is).
func methodLabel(m string) string {
	switch m {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut,
		http.MethodPatch, http.MethodDelete, http.MethodOptions:
		return m
	}
	return "other"
}

var codeLabels = [...]string{"other", "1xx", "2xx", "3xx", "4xx", "5xx"}

// codeLabel is the status class ("2xx").
func codeLabel(status int) string {
	c := status / 100
	if c < 1 || c > 5 {
		return "other"
	}
	return codeLabels[c]
}

// statusWriter notes the final status and the body bytes. It keeps the
// optional interfaces the handlers rely on: Unwrap (http.ResponseController:
// deadlines, Flush), Flush and ReadFrom (sendfile for static files).
type statusWriter struct {
	http.ResponseWriter
	status int
	bytes  int64
}

func (w *statusWriter) WriteHeader(code int) {
	if w.status == 0 && code >= 200 {
		w.status = code // 1xx answers are informational; the final one counts
	}
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	n, err := w.ResponseWriter.Write(b)
	w.bytes += int64(n)
	return n, err
}

func (w *statusWriter) ReadFrom(src io.Reader) (int64, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	var n int64
	var err error
	if rf, ok := w.ResponseWriter.(io.ReaderFrom); ok {
		n, err = rf.ReadFrom(src)
	} else {
		n, err = io.Copy(struct{ io.Writer }{w.ResponseWriter}, src)
	}
	w.bytes += n
	return n, err
}

func (w *statusWriter) Flush() {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	_ = http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *statusWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

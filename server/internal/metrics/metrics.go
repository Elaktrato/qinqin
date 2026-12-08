// Package metrics is qinqin's Prometheus instrumentation (#158): the HTTP
// middleware, the domain counters other packages bump, and the /metrics
// handler of the separate metrics listener (cmd/qinqin, QINQIN_METRICS_ADDR).
//
// Privacy and cardinality: no label ever carries a user id, a name, an email,
// an address, a user agent, a path, a query, a title or a search term. The HTTP
// route label is the ServeMux pattern; every domain label is a fixed word from
// this package, and a value outside its fixed set becomes "other". The list of
// metrics and labels is pinned by TestLabelSets and documented in
// docs/wiki/Admin-metrics.md.
package metrics

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	dto "github.com/prometheus/client_model/go"
)

// The domain collectors are package-wide: the packages that bump them do not
// need a handle, and a bump costs the same whether metrics are served or not
// (an atomic add). Each Registry registers them; the HTTP collectors belong to
// one Registry.
var (
	syncRounds = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "qinqin_sync_rounds_total",
		Help: "Sync requests by direction (push, pull) and result (ok, client_error, error).",
	}, []string{"direction", "result"})
	syncPushedItems = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "qinqin_sync_pushed_items_total",
		Help: "Events, keyed rows and typed study rows in accepted sync pushes.",
	})
	loginFailures = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "qinqin_auth_login_failures_total",
		Help: "Password sign-ins refused for a wrong username or password.",
	})
	throttled = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "qinqin_auth_throttled_total",
		Help: "Requests refused by a sign-in or abuse throttle, by the throttle's name.",
	}, []string{"layer"})
	packImports = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "qinqin_pack_import_duration_seconds",
		Help:    "Duration of uploaded pack imports by pack type and result.",
		Buckets: []float64{0.1, 0.5, 1, 5, 15, 30, 60, 120, 300, 600, 1800},
	}, []string{"type", "result"})
	backupRuns = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "qinqin_backup_runs_total",
		Help: "Server backups by kind and result.",
	}, []string{"kind", "result"})
	backupDuration = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "qinqin_backup_duration_seconds",
		Help:    "Duration of server backups by kind and result.",
		Buckets: []float64{1, 5, 15, 30, 60, 120, 300, 600, 1800, 3600},
	}, []string{"kind", "result"})
	backupLastSuccess = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "qinqin_backup_last_success_timestamp_seconds",
		Help: "Unix time of the last successful server backup by kind (absent until one succeeded since the start).",
	}, []string{"kind"})
	mailDeliveries = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "qinqin_mail_deliveries_total",
		Help: "Queued mails by outcome (sent, failed, dropped by the hourly cap).",
	}, []string{"result"})
	aiCalls = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "qinqin_ai_calls_total",
		Help: "AI provider calls by provider (a built-in id, custom or other) and result.",
	}, []string{"provider", "result"})
	updateChecks = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "qinqin_update_checks_total",
		Help: "Release checks against GitHub by result.",
	}, []string{"result"})
)

// startedAt is when this process began counting: every domain counter
// starts at zero then.
var startedAt = time.Now()

// StartedAt is when the domain counters began (the process start).
func StartedAt() time.Time { return startedAt }

// The fixed label values. A value outside its set is reported as "other".
var (
	directions    = set("push", "pull")
	syncResults   = set("ok", "client_error", "error")
	throttleNames = set("client", "pair", "account", "reauth", "reauth-code", "reauth-code-day", "mfa", "mfa-day",
		"mailcode", "smtp-test", "ident", "reset", "mailreq", "pat-create", "passkey-begin", "admin-bulk",
		// The social actions' daily budgets (#329): one generic name per action.
		"social-friend-request", "social-nudge", "social-comment", "social-share", "social-publish", "social-report", "social-suggest", "social-rate", "social-challenge",
		"signup", "signup-all", "oidc-start",
		// Changes of a confirmed address (#378): requests per user, link routes per client.
		"email-change", "email-change-link")
	backupKinds  = set("server", "offsite")
	mailResults  = set("sent", "failed", "dropped")
	updateResult = set("ok", "offline", "rate_limited", "bad_response")
	// aiProviders are the built-in provider ids (ai.Builtins); an admin's
	// custom endpoint ("custom-…") is "custom".
	aiProviders = set("anthropic", "openai", "gemini", "deepseek", "mistral", "xai", "groq", "openrouter", "fake")
	// packTypes are the pack types of internal/pack, set by serve
	// (SetPackTypes(pack.Types())); until then every type is "other".
	packTypes atomic.Pointer[map[string]bool]
)

func set(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

func pick(allowed map[string]bool, v string) string {
	if allowed[v] {
		return v
	}
	return "other"
}

func result(ok bool) string {
	if ok {
		return "ok"
	}
	return "error"
}

// SetPackTypes declares the pack types PackImported may report (pack.Types).
func SetPackTypes(types []string) {
	m := set(types...)
	packTypes.Store(&m)
}

// SyncRound counts one sync request: direction push or pull, result ok,
// client_error (4xx) or error (5xx); items are the accepted items of a push.
func SyncRound(direction, res string, items int) {
	syncRounds.WithLabelValues(pick(directions, direction), pick(syncResults, res)).Inc()
	if items > 0 {
		syncPushedItems.Add(float64(items))
	}
}

// LoginFailed counts a password sign-in refused for wrong credentials.
func LoginFailed() { loginFailures.Inc() }

// Throttled counts a request a named throttle refused.
func Throttled(layer string) { throttled.WithLabelValues(pick(throttleNames, layer)).Inc() }

// PackImported records an uploaded pack's import.
func PackImported(typ string, ok bool, d time.Duration) {
	t := "other"
	if m := packTypes.Load(); m != nil {
		t = pick(*m, typ)
	}
	packImports.WithLabelValues(t, result(ok)).Observe(d.Seconds())
}

// BackupFinished records a finished server backup of the given kind
// ("server": the admin's download; "offsite": #233's scheduled copies).
func BackupFinished(kind string, ok bool, d time.Duration) {
	k := pick(backupKinds, kind)
	backupRuns.WithLabelValues(k, result(ok)).Inc()
	backupDuration.WithLabelValues(k, result(ok)).Observe(d.Seconds())
	if ok {
		backupLastSuccess.WithLabelValues(k).SetToCurrentTime()
	}
}

// MailDelivered counts a queued mail's outcome: sent, failed or dropped.
func MailDelivered(res string) { mailDeliveries.WithLabelValues(pick(mailResults, res)).Inc() }

// AICall counts one AI provider call.
func AICall(provider string, ok bool) {
	p := pick(aiProviders, provider)
	if strings.HasPrefix(provider, "custom-") {
		p = "custom"
	}
	aiCalls.WithLabelValues(p, result(ok)).Inc()
}

// UpdateChecked counts a release check: ok or the check's error kind.
func UpdateChecked(res string) { updateChecks.WithLabelValues(pick(updateResult, res)).Inc() }

// Build is the binary's version and commit for qinqin_build_info.
type Build struct {
	Version string
	Commit  string
}

// Options are the instance-specific sources of a Registry. Each is optional.
type Options struct {
	// DataDir holds qinqin.db and its -wal and -shm files (sizes read at
	// scrape time).
	DataDir string
	// MailQueue reports the mails waiting in the queue.
	MailQueue func() int
	// SchemaVersion reports the newest applied migration.
	SchemaVersion func() (int, bool)
	Build         Build
}

// Registry is one server's metrics: its own Prometheus registry (never the
// global default one, so nothing a dependency registers there is exposed)
// and its HTTP collectors.
type Registry struct {
	reg      *prometheus.Registry
	requests *prometheus.CounterVec
	duration *prometheus.HistogramVec
	bytes    *prometheus.CounterVec
	inFlight prometheus.Gauge
	children childCache
}

// NewRegistry builds a Registry with the Go runtime and process collectors,
// the HTTP collectors, the domain collectors and the instance gauges of o.
func NewRegistry(o Options) *Registry {
	r := &Registry{
		reg: prometheus.NewRegistry(),
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "qinqin_http_requests_total",
			Help: "HTTP requests by route pattern, method and status class.",
		}, []string{"route", "method", "code"}),
		duration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "qinqin_http_request_duration_seconds",
			Help:    "HTTP request duration by route pattern, method and status class.",
			Buckets: prometheus.DefBuckets,
		}, []string{"route", "method", "code"}),
		bytes: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "qinqin_http_response_bytes_total",
			Help: "HTTP response body bytes by route pattern, method and status class.",
		}, []string{"route", "method", "code"}),
		inFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "qinqin_http_requests_in_flight",
			Help: "HTTP requests being served.",
		}),
	}
	r.reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		r.requests, r.duration, r.bytes, r.inFlight,
		syncRounds, syncPushedItems, loginFailures, throttled, packImports,
		backupRuns, backupDuration, backupLastSuccess, mailDeliveries, aiCalls, updateChecks,
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "qinqin_mail_queue_length",
			Help: "Mails waiting in the queue.",
		}, func() float64 {
			if o.MailQueue == nil {
				return 0
			}
			return float64(o.MailQueue())
		}),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "qinqin_db_schema_version",
			Help: "The newest applied database migration.",
		}, func() float64 {
			if o.SchemaVersion == nil {
				return 0
			}
			v, _ := o.SchemaVersion()
			return float64(v)
		}),
		dbFiles{dir: o.DataDir},
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{
			Name: "qinqin_build_info",
			Help: "Always 1; the labels name this binary's version and commit.",
			ConstLabels: prometheus.Labels{
				"version":   orDev(o.Build.Version),
				"commit":    o.Build.Commit,
				"goversion": runtime.Version(),
			},
		}, func() float64 { return 1 }),
	)
	return r
}

func orDev(v string) string {
	if v == "" {
		return "dev"
	}
	return v
}

// dbFiles reports the sizes of qinqin.db, its WAL and its shared-memory file
// at scrape time (a missing file is 0).
type dbFiles struct{ dir string }

var dbFileDesc = prometheus.NewDesc("qinqin_db_file_bytes",
	"Size of the SQLite database file (db), its write-ahead log (wal) and shared-memory index (shm).",
	[]string{"file"}, nil)

func (d dbFiles) Describe(ch chan<- *prometheus.Desc) { ch <- dbFileDesc }

func (d dbFiles) Collect(ch chan<- prometheus.Metric) {
	for _, f := range []struct{ label, suffix string }{{"db", ""}, {"wal", "-wal"}, {"shm", "-shm"}} {
		var size float64
		if d.dir != "" {
			if fi, err := os.Stat(filepath.Join(d.dir, "qinqin.db"+f.suffix)); err == nil {
				size = float64(fi.Size())
			}
		}
		ch <- prometheus.MustNewConstMetric(dbFileDesc, prometheus.GaugeValue, size, f.label)
	}
}

// Handler serves GET and HEAD /metrics in the Prometheus text format and
// nothing else (404; another method 405). With a token, a scrape must send
// "Authorization: Bearer <token>"; the comparison takes the same time
// whatever the sent value (digests of both, compared in constant time).
func (r *Registry) Handler(token string) http.Handler {
	expo := promhttp.HandlerFor(r.reg, promhttp.HandlerOpts{
		ErrorHandling:       promhttp.ContinueOnError,
		MaxRequestsInFlight: 2,
		Timeout:             10 * time.Second,
	})
	want := sha256.Sum256([]byte(token))
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if req.URL.Path != "/metrics" {
			http.NotFound(w, req)
			return
		}
		if req.Method != http.MethodGet && req.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if token != "" {
			got := sha256.Sum256([]byte(bearer(req.Header.Get("Authorization"))))
			if subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
				w.Header().Set("WWW-Authenticate", `Bearer realm="metrics"`)
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
		}
		expo.ServeHTTP(w, req)
	})
}

// bearer is the credential of an "Authorization: Bearer <x>" header (the
// scheme is case-insensitive), or "" for any other header.
func bearer(h string) string {
	const scheme = "bearer "
	if len(h) <= len(scheme) || !strings.EqualFold(h[:len(scheme)], scheme) {
		return ""
	}
	return h[len(scheme):]
}

// Value reads the current value of a domain counter or histogram (its sample
// count) by family name and labels, without a registry: for tests of the
// packages that bump them. 0 when no such sample exists yet.
func Value(name string, labels map[string]string) float64 {
	v := 0.0
	each(name, func(m *dto.Metric) {
		if len(m.Label) != len(labels) {
			return
		}
		for _, l := range m.Label {
			if labels[l.GetName()] != l.GetValue() {
				return
			}
		}
		v = sample(m)
	})
	return v
}

// Sum adds the samples of a domain family whose labels include all of
// labels (nil: every sample): the in-process reading of the counters since
// start (the server dashboard, #338), the same numbers /metrics shows.
func Sum(name string, labels map[string]string) float64 {
	total := 0.0
	each(name, func(m *dto.Metric) {
		have := map[string]string{}
		for _, l := range m.Label {
			have[l.GetName()] = l.GetValue()
		}
		for k, v := range labels {
			if have[k] != v {
				return
			}
		}
		total += sample(m)
	})
	return total
}

// each hands every sample of the domain family name to fn.
func each(name string, fn func(*dto.Metric)) {
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(syncRounds, syncPushedItems, loginFailures, throttled, packImports,
		backupRuns, backupDuration, backupLastSuccess, mailDeliveries, aiCalls, updateChecks)
	fams, err := reg.Gather()
	if err != nil {
		return
	}
	for _, f := range fams {
		if f.GetName() == name {
			for _, m := range f.Metric {
				fn(m)
			}
		}
	}
}

// sample is a counter's or gauge's value, or a histogram's sample count.
func sample(m *dto.Metric) float64 {
	switch {
	case m.Counter != nil:
		return m.Counter.GetValue()
	case m.Histogram != nil:
		return float64(m.Histogram.GetSampleCount())
	case m.Gauge != nil:
		return m.Gauge.GetValue()
	}
	return 0
}

// KnownThrottle reports whether layer is one of the throttle names
// Throttled reports by name (others are "other"); the api tests keep every
// throttle the server names in this list.
func KnownThrottle(layer string) bool { return throttleNames[layer] }

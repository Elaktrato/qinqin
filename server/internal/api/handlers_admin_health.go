package api

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"qinqin/internal/doctor"
	"qinqin/internal/periodic"
)

// healthState serializes the health checks (one run at a time; a second
// caller waits for the first), keeps the counts of the last run for the
// dashboard and tracks the repairs running in the background (#309).
type healthState struct {
	run       sync.Mutex
	mu        sync.Mutex
	repairing map[string]bool
	last      healthCounts
	// slow are the findings of the slow checks of the last full run, shown
	// again (with their time) instead of reading the whole database at every
	// visit.
	slow keptSlow
	// gen counts the repairs that ended or began: a run that saw another
	// generation keeps no counts (they may predate the repair).
	gen uint64
}

// healthCounts is the summary of a quick run: when it ran and the view of
// the request it ran for (the public URL check reads it).
type healthCounts struct {
	at      time.Time
	view    doctor.RequestView
	summary doctor.Summary
	kicks   uint64 // the package builder's Kicks when it ran
}

// keptSlow is what a full run's slow checks (doctor.SlowChecks) found and
// when, under the repair generation and the builder's kicks it ran with.
type keptSlow struct {
	at         time.Time
	findings   []doctor.Finding
	gen, kicks uint64
}

// slowChecksFresh is how long a page shows the kept findings of the slow
// checks instead of running them again: they read the whole database
// (seconds on a large server, minutes with a cold cache) and what they look
// for (a damaged page, a dangling row, pack rows without their pack) seldom
// changes. "Run the checks" on the page asks for a fresh run (fresh=1).
const slowChecksFresh = 24 * time.Hour

// dashboardHealthFresh is how long the dashboard shows the counts of the
// last quick run instead of running the checks again: on a server with every
// language installed a run reads the whole database (about 10 s), and the
// dashboard asked for one at every visit.
const dashboardHealthFresh = 5 * time.Minute

// quick runs the quick checks for the request r and keeps their counts.
func (s *adminAPI) quickHealth(r *http.Request, dial func(ctx context.Context, network, addr string) (net.Conn, error)) *doctor.Report {
	view := s.requestView(r)
	st := &s.health
	st.run.Lock()
	defer st.run.Unlock()
	st.mu.Lock()
	gen := st.gen
	st.mu.Unlock()
	building, kicks := s.packagesBusy(), s.packageKicks()
	started := s.now()
	rep := doctor.Run(r.Context(), doctor.Env{DB: s.db, DataDir: s.dataDir, Roots: s.packRoots, Settings: s.doctorSet,
		Now: s.now, Mode: doctor.Quick, Request: view, Dial: dial})
	// Counts taken while the package builder works (a rebuild repair returns
	// before its builds end) are not kept: they change when it is done.
	if r.Context().Err() == nil && !building && !s.packagesBusy() && s.packageKicks() == kicks {
		st.mu.Lock()
		if st.gen == gen {
			st.last = healthCounts{at: s.now(), view: *view, summary: rep.Summary, kicks: kicks}
			// The slow checks' time is when they began: what a page shows as their age.
			st.slow = keptSlow{at: started, findings: rep.SlowFindings(), gen: gen, kicks: kicks}
		}
		st.mu.Unlock()
	}
	return rep
}

// keptHealth answers a full run from the fast checks, run now, and the kept
// findings of the slow checks when they are younger than slowChecksFresh,
// no repair ran and no pack changed since, and the builder is idle; it
// returns the time the slow checks ran, or false when a full run is due.
// The counts are kept for the dashboard as a full run's.
func (s *adminAPI) keptHealth(r *http.Request, dial func(ctx context.Context, network, addr string) (net.Conn, error)) (*doctor.Report, time.Time, bool) {
	if s.packagesBusy() {
		return nil, time.Time{}, false
	}
	kicks := s.packageKicks()
	st := &s.health
	st.mu.Lock()
	k, gen := st.slow, st.gen
	st.mu.Unlock()
	now := s.now()
	if k.at.IsZero() || k.gen != gen || k.kicks != kicks || now.Sub(k.at) >= slowChecksFresh || now.Before(k.at) {
		return nil, time.Time{}, false
	}
	view := s.requestView(r)
	rep := doctor.Run(r.Context(), doctor.Env{DB: s.db, DataDir: s.dataDir, Roots: s.packRoots, Settings: s.doctorSet,
		Now: s.now, Mode: doctor.Quick, Request: view, Dial: dial, Fast: true}).WithSlowFindings(k.findings)
	if r.Context().Err() == nil && !s.packagesBusy() && s.packageKicks() == kicks {
		st.mu.Lock()
		if st.gen == gen {
			st.last = healthCounts{at: s.now(), view: *view, summary: rep.Summary, kicks: kicks}
		}
		st.mu.Unlock()
	}
	return rep, k.at, true
}

// runHealthRefresh is the background refresh of the slow checks: every
// healthRefreshEvery (the first after one interval, not at start-up) it runs
// them when the kept findings are missing or would expire before its next
// look, and the builder is idle and maintenance mode off.
func (s *adminAPI) runHealthRefresh() {
	every := s.healthRefreshEvery
	periodic.Job{Name: "health: slow checks", Every: every, Delay: true, Pass: func(ctx context.Context) {
		s.refreshSlowHealth(ctx, every)
	}}.Run(s.bg)
}

// refreshSlowHealth runs the slow checks and keeps their findings when the
// kept ones are missing or older than slowChecksFresh less two intervals of
// `every`. It reports whether it ran them.
func (s *adminAPI) refreshSlowHealth(ctx context.Context, every time.Duration) bool {
	if s.packagesBusy() || (s.maint != nil && s.maint.sw.Active(ctx)) {
		return false
	}
	st := &s.health
	st.run.Lock()
	defer st.run.Unlock()
	st.mu.Lock()
	k, gen := st.slow, st.gen
	st.mu.Unlock()
	kicks := s.packageKicks()
	now := s.now()
	if !k.at.IsZero() && k.gen == gen && k.kicks == kicks && now.Sub(k.at) < slowChecksFresh-2*every && !now.Before(k.at) {
		return false
	}
	rep := doctor.Run(ctx, doctor.Env{DB: s.db, DataDir: s.dataDir, Roots: s.packRoots, Settings: s.doctorSet,
		Now: s.now, Mode: doctor.Quick, SlowOnly: true})
	if ctx.Err() != nil || s.packagesBusy() || s.packageKicks() != kicks {
		return false
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.gen != gen {
		return false
	}
	st.slow = keptSlow{at: now, findings: rep.SlowFindings(), gen: gen, kicks: kicks}
	return true
}

// fastHealth runs the quick checks but the slow ones for the request r. It
// does not wait for a full run (it reads little) and keeps no counts (they
// lack the slow checks').
func (s *adminAPI) fastHealth(r *http.Request, dial func(ctx context.Context, network, addr string) (net.Conn, error)) *doctor.Report {
	return doctor.Run(r.Context(), doctor.Env{DB: s.db, DataDir: s.dataDir, Roots: s.packRoots, Settings: s.doctorSet,
		Now: s.now, Mode: doctor.Quick, Request: s.requestView(r), Dial: dial, Fast: true})
}

// packagesBusy reports whether the package builder has work queued or
// running.
func (s *adminAPI) packagesBusy() bool { return s.packages != nil && s.packages.Busy() }

// packageKicks is the package builder's Kicks (0 without a builder).
func (s *adminAPI) packageKicks() uint64 {
	if s.packages == nil {
		return 0
	}
	return s.packages.Kicks()
}

// recentCounts returns the counts of a quick run for the same view within
// dashboardHealthFresh of now, when no pack changed since (the builder's
// kicks) and the builder is idle.
func (s *adminAPI) recentCounts(view doctor.RequestView, now time.Time) (doctor.Summary, bool) {
	if s.packagesBusy() {
		return doctor.Summary{}, false
	}
	kicks := s.packageKicks()
	st := &s.health
	st.mu.Lock()
	defer st.mu.Unlock()
	l := st.last
	if l.at.IsZero() || l.view != view || l.kicks != kicks || now.Sub(l.at) >= dashboardHealthFresh || now.Before(l.at) {
		return doctor.Summary{}, false
	}
	return l.summary, true
}

// forget drops the kept counts and slow findings, and those of a run going on now: a repair
// changes what the checks find. A repair calls it when it starts and when it
// ends.
func (st *healthState) forget() {
	st.mu.Lock()
	st.forgetLocked()
	st.mu.Unlock()
}

func (st *healthState) forgetLocked() {
	st.last = healthCounts{}
	st.slow = keptSlow{}
	st.gen++
}

// WithPackRoots names the seed roots (QINQIN_PACKS or plugins/data and its
// siblings) the health checks compare the installed packs with.
func WithPackRoots(roots []string) Option { return func(s *server) { s.adminArea.packRoots = roots } }

// requestView is what the request showed the server: the origin it was
// reached as (after a trusted proxy's forwarded headers), whether it came
// with forwarded headers and whether its peer is a trusted proxy.
func (s *adminAPI) requestView(r *http.Request) *doctor.RequestView {
	v := &doctor.RequestView{}
	h := r.Header
	v.Forwarded = h.Get("X-Forwarded-For") != "" || h.Get("X-Forwarded-Proto") != "" || h.Get("X-Forwarded-Host") != ""
	var peer netip.Addr
	if ap, err := netip.ParseAddrPort(r.RemoteAddr); err == nil {
		peer = ap.Addr()
	} else if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		peer, _ = netip.ParseAddr(host)
	}
	v.PeerTrusted = peer.IsValid() && s.isTrusted(normAddr(peer))
	scheme, host := "http", r.Host
	if r.TLS != nil {
		scheme = "https"
	}
	if v.PeerTrusted {
		if p := firstValue(h.Get("X-Forwarded-Proto")); p == "http" || p == "https" {
			scheme = p
		}
		if fh := firstValue(h.Get("X-Forwarded-Host")); fh != "" {
			host = fh
		}
	}
	if host != "" {
		v.Origin = scheme + "://" + strings.ToLower(host)
	}
	return v
}

// firstValue is the first of a comma-separated header value, trimmed.
func firstValue(v string) string {
	first, _, _ := strings.Cut(v, ",")
	return strings.ToLower(strings.TrimSpace(first))
}

// repairing lists the repairs running in the background, sorted.
func (st *healthState) list() []string {
	st.mu.Lock()
	defer st.mu.Unlock()
	out := []string{}
	for name := range st.repairing {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

// handleAdminHealth serves GET /api/admin/health (and ?fast=1, ?fresh=1):
// the quick checks, run now with this request's view
// (docs/contracts/health/), and the repairs still running; with fast=1 all
// but the slow checks, which pending names (a page shows that at once and
// asks again without fast). Without fast, the slow checks' findings of a
// run in the last slowChecksFresh are shown again unless fresh=1;
// slowCheckedAt says when they ran. Administrators only (anonymous 401,
// others 403), no tokens.
func (s *adminAPI) handleAdminHealth(w http.ResponseWriter, r *http.Request) {
	var rep *doctor.Report
	pending := []string{}
	checkedAt := ""
	q := r.URL.Query()
	switch {
	case q.Get("fast") == "1":
		rep = s.fastHealth(r, s.test.healthDial)
		pending = append(pending, doctor.SlowChecks...)
	default:
		var at time.Time
		ok := false
		if q.Get("fresh") != "1" {
			rep, at, ok = s.keptHealth(r, s.test.healthDial)
		}
		if ok {
			checkedAt = at.UTC().Format(time.RFC3339)
		} else {
			rep = s.quickHealth(r, s.test.healthDial)
			checkedAt = rep.StartedAt // the slow checks ran now
		}
	}
	if r.Context().Err() != nil {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"report": *rep, "repairing": s.health.list(), "pending": pending, "slowCheckedAt": checkedAt})
}

// handleAdminHealthRepair serves POST /api/admin/health/repair
// {"repair": "checkpoint" | "rebuildPackages" | "reindexSearch"}: the
// checkpoint runs at once (200), the package rebuild (through the server's
// builder) and the reindex in the background (202). Each is audited
// health_repair; none deletes user data.
func (s *adminAPI) handleAdminHealthRepair(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	var in struct {
		Repair string `json:"repair"`
	}
	if !decodeBody(w, r, &in, 1<<10, true) {
		return
	}
	if !slices.Contains(doctor.Repairs, in.Repair) {
		writeError(w, http.StatusBadRequest, "bad_request", `repair must be "checkpoint", "rebuildPackages" or "reindexSearch".`)
		return
	}
	rp := doctor.Repairer{DB: s.db, DataDir: s.dataDir, ActorID: admin.ID, Logf: log.Printf}
	if s.packages != nil {
		b := s.packages
		rp.Reconcile = func(context.Context) error { b.KickReconcile(); return nil }
	}
	s.health.forget()
	if in.Repair == doctor.RepairCheckpoint {
		out, err := rp.Run(r.Context(), in.Repair)
		s.health.forget()
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"repair": out.Repair, "count": out.Count, "running": false})
		return
	}
	st := &s.health
	st.mu.Lock()
	if st.repairing == nil {
		st.repairing = map[string]bool{}
	}
	if st.repairing[in.Repair] {
		st.mu.Unlock()
		writeError(w, http.StatusConflict, "repair_running", "This repair is already running.")
		return
	}
	st.repairing[in.Repair] = true
	st.mu.Unlock()
	name := in.Repair
	s.goBackground(func() {
		err := periodic.Call("health: repair "+name, log.Printf, func() error {
			_, err := rp.Run(s.bg, name)
			return err
		})
		if err != nil && !errors.Is(err, context.Canceled) {
			log.Printf("health: repair %s: %v", name, err)
		}
		st.mu.Lock()
		delete(st.repairing, name)
		st.forgetLocked()
		done := s.test.healthDone
		st.mu.Unlock()
		if done != nil {
			done <- name
		}
	})
	writeJSON(w, http.StatusAccepted, map[string]any{"repair": name, "count": 0, "running": true})
}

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
	// gen counts the repairs that ended or began: a run that saw another
	// generation keeps no counts (they may predate the repair).
	gen uint64
	// kept counts the runs whose counts were kept: a caller that waited for
	// the run lock while another run was kept answers that run's report.
	kept uint64
}

// healthCounts is the summary of a quick run: when it ran and the view of
// the request it ran for (the public URL check reads it).
type healthCounts struct {
	at      time.Time
	view    doctor.RequestView
	summary doctor.Summary
	kicks   uint64         // the package builder's Kicks when it ran
	report  *doctor.Report // the run's report
}

// dashboardHealthFresh is how long the dashboard shows the counts of the
// last quick run instead of running the checks again: on a server with every
// language installed a run reads the whole database (about 10 s), and the
// dashboard asked for one at every visit.
const dashboardHealthFresh = 5 * time.Minute

// quick runs the quick checks for the request r and keeps their counts.
func (s *adminAPI) quickHealth(r *http.Request, dial func(ctx context.Context, network, addr string) (net.Conn, error)) *doctor.Report {
	view := s.requestView(r)
	st := &s.health
	st.mu.Lock()
	kept := st.kept
	st.mu.Unlock()
	st.run.Lock()
	defer st.run.Unlock()
	// A run kept while this caller waited (the admin home's, before the Health
	// page's) is as fresh as one run now: answer it rather than run again.
	if rep, ok := s.keptSince(kept, *view); ok {
		return rep
	}
	st.mu.Lock()
	gen := st.gen
	st.mu.Unlock()
	building, kicks := s.packagesBusy(), s.packageKicks()
	rep := doctor.Run(r.Context(), doctor.Env{DB: s.db, DataDir: s.dataDir, Roots: s.packRoots, Settings: s.doctorSet,
		Now: s.now, Mode: doctor.Quick, Request: view, Dial: dial})
	// Counts taken while the package builder works (a rebuild repair returns
	// before its builds end) are not kept: they change when it is done.
	if r.Context().Err() == nil && !building && !s.packagesBusy() && s.packageKicks() == kicks {
		st.mu.Lock()
		if st.gen == gen {
			st.last = healthCounts{at: s.now(), view: *view, summary: rep.Summary, kicks: kicks, report: rep}
			st.kept++
		}
		st.mu.Unlock()
	}
	return rep
}

// keptSince answers the report of a run kept after the caller's count
// kept, for the same view, while it is still recent.
func (s *adminAPI) keptSince(kept uint64, view doctor.RequestView) (*doctor.Report, bool) {
	if _, ok := s.recentCounts(view, s.now()); !ok {
		return nil, false
	}
	st := &s.health
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.kept == kept || st.last.report == nil {
		return nil, false
	}
	return st.last.report, true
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

// forget drops the kept counts, and those of a run going on now: a repair
// changes what the checks find. A repair calls it when it starts and when it
// ends.
func (st *healthState) forget() {
	st.mu.Lock()
	st.forgetLocked()
	st.mu.Unlock()
}

func (st *healthState) forgetLocked() {
	st.last = healthCounts{}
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

// handleAdminHealth serves GET /api/admin/health?fast=1: the quick checks,
// run now with this request's view (docs/contracts/health/), and the repairs
// still running; with fast=1 without the slow checks, which pending names (a
// page shows the rest at once and asks again without fast). Administrators
// only (anonymous 401, others 403), no tokens.
func (s *adminAPI) handleAdminHealth(w http.ResponseWriter, r *http.Request) {
	var rep *doctor.Report
	pending := []string{}
	if r.URL.Query().Get("fast") == "1" {
		rep = s.fastHealth(r, s.test.healthDial)
		pending = append(pending, doctor.SlowChecks...)
	} else {
		rep = s.quickHealth(r, s.test.healthDial)
	}
	if r.Context().Err() != nil {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"report": *rep, "repairing": s.health.list(), "pending": pending})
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

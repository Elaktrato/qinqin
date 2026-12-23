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

	"qinqin/internal/doctor"
	"qinqin/internal/periodic"
)

// healthState serializes the health checks (one run at a time; a second
// caller waits for the first) and tracks the repairs running in the
// background (#309).
type healthState struct {
	run       sync.Mutex
	mu        sync.Mutex
	repairing map[string]bool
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

// handleAdminHealth serves GET /api/admin/health: the quick checks, run now
// with this request's view (docs/contracts/health/), and the repairs still
// running. Administrators only (anonymous 401, others 403), no tokens.
func (s *adminAPI) handleAdminHealth(w http.ResponseWriter, r *http.Request) {
	s.health.run.Lock()
	rep := doctor.Run(r.Context(), doctor.Env{DB: s.db, DataDir: s.dataDir, Roots: s.packRoots, Settings: s.doctorSet,
		Now: s.now, Mode: doctor.Quick, Request: s.requestView(r), Dial: s.test.healthDial})
	s.health.run.Unlock()
	if r.Context().Err() != nil {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"report": *rep, "repairing": s.health.list()})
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
	if in.Repair == doctor.RepairCheckpoint {
		out, err := rp.Run(r.Context(), in.Repair)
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
		done := s.test.healthDone
		st.mu.Unlock()
		if done != nil {
			done <- name
		}
	})
	writeJSON(w, http.StatusAccepted, map[string]any{"repair": name, "count": 0, "running": true})
}

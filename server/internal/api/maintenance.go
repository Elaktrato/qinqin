package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/maintenance"
	"qinqin/internal/model"
)

// Maintenance mode (#340, docs/contracts/maintenance/): while it is on,
// every route classified mWrite (maintenance_routes.go) answers 503
// maintenance before its handler runs; reads, the allowed routes and an
// administrator's sign-in go on.

// maintState is the server's maintenance switch and its count of writes in
// flight (shown to the admin, who waits for it to reach 0).
type maintState struct {
	sw       *maintenance.Switch
	inFlight atomic.Int64
}

// WithMaintenance hands over the environment's switch (QINQIN_MAINTENANCE);
// nil: the database row alone decides.
func WithMaintenance(forced *maintenance.Forced) Option {
	return func(s *server) { s.maintForced = forced }
}

// initMaintenance builds the switch on the server's database and clock.
func (s *server) initMaintenance() {
	s.maint = &maintState{sw: &maintenance.Switch{DB: s.db, Forced: s.maintForced, Now: s.now}}
}

// errMaintenance: a session for a non-admin is refused during maintenance.
var errMaintenance = errors.New("maintenance")

// maintenanceGate wraps a route's handler with the gate of its class. An
// unclassified pattern is a write (fail closed; a test keeps the table
// whole).
func (s *server) maintenanceGate(pattern string, next http.HandlerFunc) http.HandlerFunc {
	class, ok := maintenanceClasses[pattern]
	if !ok {
		class = mWrite
	}
	if class != mWrite {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		s.maint.inFlight.Add(1)
		defer s.maint.inFlight.Add(-1)
		st, err := s.maint.sw.State(r.Context())
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		if st.Active {
			s.writeMaintenance(w, st)
			return
		}
		next(w, r)
	}
}

// writeMaintenance answers 503 maintenance with the administrator's message
// and the expected end (Retry-After when it is known and ahead).
func (s *server) writeMaintenance(w http.ResponseWriter, st maintenance.State) {
	if sec, ok := st.RetryAfter(s.now()); ok {
		w.Header().Set("Retry-After", strconv.Itoa(sec))
	}
	w.Header().Set("Cache-Control", "no-store")
	writeError(w, http.StatusServiceUnavailable, "maintenance",
		"The server is in maintenance: changes are paused. Try again later.",
		map[string]any{"maintenance": publicMaintenance(st)})
}

// maintenanceView is the public answer (GET /api/maintenance and the 503
// body's maintenance member).
type maintenanceView struct {
	Active  bool    `json:"active"`
	Message string  `json:"message"`
	Until   *string `json:"until"`
}

func publicMaintenance(st maintenance.State) maintenanceView {
	return maintenanceView{Active: st.Active, Message: st.Message, Until: timeView(st.Until)}
}

func timeView(t time.Time) *string {
	if t.IsZero() {
		return nil
	}
	v := t.UTC().Format(time.RFC3339)
	return &v
}

// signInRefused: maintenance is on and u is not an administrator.
func (s *server) signInRefused(ctx context.Context, u model.User) (bool, error) {
	if u.Admin {
		return false, nil
	}
	st, err := s.maint.sw.State(ctx)
	if err != nil {
		return false, err
	}
	return st.Active, nil
}

// newSession is auth.NewSession behind the maintenance rule: during
// maintenance only an administrator gets a session (errMaintenance).
func (s *server) newSession(ctx context.Context, u model.User, o auth.LoginOptions) (string, error) {
	if refused, err := s.signInRefused(ctx, u); err != nil {
		return "", err
	} else if refused {
		return "", errMaintenance
	}
	return auth.NewSession(ctx, s.db, u.ID, o)
}

// writeSignInMaintenance answers a refused sign-in with the current state.
func (s *server) writeSignInMaintenance(w http.ResponseWriter, r *http.Request) {
	st, err := s.maint.sw.State(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	s.writeMaintenance(w, st)
}

// handleGetMaintenance serves GET /api/maintenance: public, never cached;
// the banner every page shows (also on the sign-in page).
func (s *adminAPI) handleGetMaintenance(w http.ResponseWriter, r *http.Request) {
	st, err := s.maint.sw.State(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, publicMaintenance(st))
}

// adminMaintenanceView adds what only the administrator sees.
type adminMaintenanceView struct {
	maintenanceView
	Since    *string `json:"since"`
	Forced   bool    `json:"forced"`
	InFlight int64   `json:"writesInFlight"`
}

func (s *server) adminMaintenance(st maintenance.State) adminMaintenanceView {
	n := s.maint.inFlight.Load()
	if n < 0 {
		n = 0
	}
	return adminMaintenanceView{maintenanceView: publicMaintenance(st), Since: timeView(st.Since), Forced: st.Forced, InFlight: n}
}

// handleGetAdminMaintenance serves GET /api/admin/maintenance: whether maintenance mode is on, its
// message, since and until when, whether it was forced and how many writes are still running; never
// cached.
func (s *adminAPI) handleGetAdminMaintenance(w http.ResponseWriter, r *http.Request) {
	st, err := s.maint.sw.State(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, s.adminMaintenance(st))
}

// handlePutAdminMaintenance serves PUT /api/admin/maintenance {active,
// message, until}: switches maintenance on, changes its message or end, or
// ends it; audited (maintenance_started, _updated, _ended).
func (s *adminAPI) handlePutAdminMaintenance(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	var req struct {
		Active  *bool   `json:"active"`
		Message string  `json:"message"`
		Until   *string `json:"until"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	if req.Active == nil {
		writeError(w, http.StatusBadRequest, "bad_request", "active is required.")
		return
	}
	c := maintenance.Change{Active: *req.Active, Message: req.Message}
	if req.Until != nil && *req.Until != "" {
		t, err := time.Parse(time.RFC3339, *req.Until)
		if err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "until must be an RFC 3339 time.")
			return
		}
		c.Until = t
	}
	before, err := s.maint.sw.State(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	st, err := s.maint.sw.Set(r.Context(), maintenance.Actor{ID: admin.ID}, c)
	switch {
	case errors.Is(err, maintenance.ErrForced):
		writeError(w, http.StatusConflict, "maintenance_forced", "QINQIN_MAINTENANCE keeps the server in maintenance: remove it and restart.")
		return
	case errors.Is(err, maintenance.ErrInvalid):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "The message must be at most 500 characters and the expected end within the next 30 days.")
		return
	case err != nil:
		writeInternal(w, r, err)
		return
	}
	if before.Active && !st.Active && s.packages != nil {
		s.packages.Wake() // the paused package builds go on now
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, s.adminMaintenance(st))
}

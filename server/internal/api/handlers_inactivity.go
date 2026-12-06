package api

import (
	"errors"
	"net/http"
	"time"

	"qinqin/internal/inactivity"
)

// The inactive account policy (#341, docs/contracts/inactivity/): the
// administrators' settings, its dry run and per-account exemptions. The
// hourly run is inactivity.Runner (WithInactivity).

// inactivityPolicyBody is a draft policy (the save adds re-authentication).
type inactivityPolicyBody struct {
	Enabled            bool    `json:"enabled"`
	WarnMonths         int     `json:"warnMonths"`
	DisableMonths      int     `json:"disableMonths"`
	DeleteMonths       int     `json:"deleteMonths"`
	ExemptTokenHolders bool    `json:"exemptTokenHolders"`
	ExemptGroups       []int64 `json:"exemptGroups"`
}

func (b inactivityPolicyBody) policy() inactivity.Policy {
	groups := b.ExemptGroups
	if groups == nil {
		groups = []int64{}
	}
	return inactivity.Policy{Enabled: b.Enabled, WarnMonths: b.WarnMonths, DisableMonths: b.DisableMonths, DeleteMonths: b.DeleteMonths,
		ExemptTokenHolders: b.ExemptTokenHolders, ExemptGroups: groups}
}

// writeInactivityError answers a draft that breaks a rule; false for any
// other error.
func writeInactivityError(w http.ResponseWriter, err error) bool {
	var verr *inactivity.ValidationError
	switch {
	case errors.As(err, &verr):
		writeError(w, http.StatusUnprocessableEntity, "invalid_inactivity_policy", "The policy breaks a rule: a warning first (1 to 120 months), at least one later step, each later than the one before.", map[string]any{"rule": verr.Code})
	case errors.Is(err, inactivity.ErrUnknownGroup):
		writeError(w, http.StatusUnprocessableEntity, "invalid_inactivity_policy", "An exempt group does not exist.", map[string]any{"rule": "groups"})
	default:
		return false
	}
	return true
}

// inactivityView is the answer of GET and PUT /api/admin/inactivity.
type inactivityView struct {
	Policy    inactivity.Policy          `json:"policy"`
	Suggested inactivity.Policy          `json:"suggested"`
	Mail      bool                       `json:"mail"`
	Exempt    []inactivity.ExemptAccount `json:"exemptAccounts"`
}

func (s *server) writeInactivity(w http.ResponseWriter, r *http.Request) {
	p, err := inactivity.Load(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	exempt, err := inactivity.MarkedExempt(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	mailOK, err := inactivity.MailState(r.Context(), s.db, s.mailConfigured(r.Context()))
	if err != nil {
		writeInternal(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, inactivityView{Policy: p, Suggested: inactivity.Suggested(), Mail: mailOK, Exempt: exempt})
}

// handleAdminInactivity serves GET /api/admin/inactivity.
func (s *server) handleAdminInactivity(w http.ResponseWriter, r *http.Request) {
	if s.requireAdminPrincipal(w, r) == nil {
		return
	}
	s.writeInactivity(w, r)
}

// handleAdminSaveInactivity serves PUT /api/admin/inactivity: the draft is
// checked first (a refusal spends no attempt); a policy that is on after the
// save needs the administrator's strong re-authentication (it can delete
// accounts); switching it off does not.
func (s *server) handleAdminSaveInactivity(w http.ResponseWriter, r *http.Request) {
	ap := s.requireAdminPrincipal(w, r)
	if ap == nil {
		return
	}
	var req struct {
		inactivityPolicyBody
		CurrentPassword     string `json:"currentPassword"`
		Code                string `json:"code"`
		PasskeyConfirmation string `json:"passkeyConfirmation"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	p := req.policy()
	if verr := p.Validate(); verr != nil {
		writeInactivityError(w, verr)
		return
	}
	if p.Enabled && !s.requireAdminReauth(w, r, ap.User.ID, req.CurrentPassword, req.Code, req.PasskeyConfirmation) {
		return
	}
	if _, err := inactivity.Save(r.Context(), s.db, ap.User.ID, p, time.Now()); err != nil {
		if !writeInactivityError(w, err) {
			writeInternal(w, r)
		}
		return
	}
	s.writeInactivity(w, r)
}

// handleAdminInactivityPreview serves POST /api/admin/inactivity/preview: the
// dry run of a draft (switched on as of now when the stored policy is off).
// It changes nothing.
func (s *server) handleAdminInactivityPreview(w http.ResponseWriter, r *http.Request) {
	if s.requireAdminPrincipal(w, r) == nil {
		return
	}
	var req inactivityPolicyBody
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	p := req.policy()
	if verr := p.Validate(); verr != nil {
		writeInactivityError(w, verr)
		return
	}
	pv, err := inactivity.PreviewOf(r.Context(), s.db, p, s.mailConfigured(r.Context()), time.Now())
	if err != nil {
		if !writeInactivityError(w, err) {
			writeInternal(w, r)
		}
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, pv)
}

// handleAdminInactivityExempt serves PUT /api/admin/users/{id}/inactivity-exempt
// {exempt}: mark an account exempt from the policy or remove the mark.
func (s *server) handleAdminInactivityExempt(w http.ResponseWriter, r *http.Request) {
	ap := s.requireAdminPrincipal(w, r)
	if ap == nil {
		return
	}
	id, ok := userTarget(w, r)
	if !ok {
		return
	}
	var req struct {
		Exempt *bool `json:"exempt"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	if req.Exempt == nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "Say whether the account is exempt.")
		return
	}
	if err := inactivity.SetExempt(r.Context(), s.db, ap.User.ID, id, *req.Exempt, time.Now()); err != nil {
		if !writeUserError(w, err) {
			writeInternal(w, r)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"userId": id, "exempt": *req.Exempt})
}

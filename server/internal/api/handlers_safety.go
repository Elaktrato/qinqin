package api

import (
	"errors"
	"net/http"

	"qinqin/internal/safety"
)

// Safety (#329, docs/contracts/safety/): blocking, reports, warnings and
// the moderation queues of server admins and group admins. No route takes
// an access token; the service worker caches none. The social guard every
// later social route passes is in safety_social.go.

// safetyFail maps the store's errors to responses.
func (s *server) safetyFail(w http.ResponseWriter, r *http.Request, err error, what string) {
	switch {
	case errors.Is(err, safety.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such "+what+".")
	case errors.Is(err, safety.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	case errors.Is(err, safety.ErrNotAllowed):
		writeError(w, http.StatusForbidden, "forbidden", "Your role cannot take this action.")
	default:
		writeInternal(w, r)
	}
}

// ---- blocking (the caller's own list) ----

// handleListBlocks serves GET /api/safety/blocks: the people the caller
// blocked, by username.
func (s *server) handleListBlocks(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	list, err := s.safetyStore().Blocks(r.Context(), u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"blocks": list})
}

// handleBlock serves POST /api/safety/blocks {userId}: 204; 404 for a
// person the caller does not know (or no such account); 422 for oneself.
func (s *server) handleBlock(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	var in struct {
		UserID int64 `json:"userId"`
	}
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	if err := s.safetyStore().Block(r.Context(), u.ID, in.UserID); err != nil {
		s.safetyFail(w, r, err, "person")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleUnblock serves DELETE /api/safety/blocks/{userId}: 204, also when
// there was no block (it only ever touches the caller's own rows).
func (s *server) handleUnblock(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "userId", "person")
	if !ok {
		return
	}
	if err := s.safetyStore().Unblock(r.Context(), u.ID, id); err != nil {
		writeInternal(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- reports ----

// handleReport serves POST /api/safety/reports {target: {kind, id}, reason,
// note?, groupId?}: 202 with an empty object whether or not the report was
// stored (a report never confirms that an id exists); 422 for an unknown
// kind or reason or a bad note; 429 past the daily budget.
func (s *server) handleReport(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	var in safety.ReportInput
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	if !s.socialBudget(w, u.ID, "report") {
		return
	}
	if _, err := s.safetyStore().Report(r.Context(), u.ID, in); err != nil {
		s.safetyFail(w, r, err, "target")
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{})
}

// ---- warnings (the warned person) ----

// handleListWarnings serves GET /api/safety/warnings: the caller's unseen
// warnings (never who reported).
func (s *server) handleListWarnings(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	list, err := s.safetyStore().Warnings(r.Context(), u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"warnings": list})
}

// handleSeeWarning serves POST /api/safety/warnings/{id}/seen: 204; 404
// for another's or an unknown warning.
func (s *server) handleSeeWarning(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "warning")
	if !ok {
		return
	}
	if err := s.safetyStore().SeeWarning(r.Context(), u.ID, id); err != nil {
		s.safetyFail(w, r, err, "warning")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- the queues ----

func (s *server) listReports(w http.ResponseWriter, r *http.Request, sc safety.Scope) {
	list, err := s.safetyStore().List(r.Context(), sc, r.URL.Query().Get("status"))
	if err != nil {
		s.safetyFail(w, r, err, "report")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reports": list})
}

func (s *server) actOnReport(w http.ResponseWriter, r *http.Request, actorID int64, sc safety.Scope, id int64) {
	var in struct {
		Action  string `json:"action"`
		Message string `json:"message"`
	}
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	s.actOnReportWith(w, r, actorID, sc, id, in.Action, in.Message)
}

func (s *server) actOnReportWith(w http.ResponseWriter, r *http.Request, actorID int64, sc safety.Scope, id int64, action, message string) {
	in := struct{ Action, Message string }{action, message}
	rep, err := s.safetyStore().Act(r.Context(), actorID, sc, id, in.Action, in.Message)
	if err != nil {
		s.safetyFail(w, r, err, "report")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"report": rep})
}

// handleAdminReports serves GET /api/admin/reports?status=open|closed: the
// server's queue, with the reporter.
func (s *server) handleAdminReports(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	s.listReports(w, r, safety.ServerScope())
}

// handleAdminReportAction serves POST /api/admin/reports/{id}/actions
// {action, message?}: dismiss, hide, unhide, warn or suspend. Suspending
// disables the account: the acting administrator re-authenticates with the
// proof in the same body (#367).
func (s *server) handleAdminReportAction(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "report")
	if !ok {
		return
	}
	var in struct {
		Action  string `json:"action"`
		Message string `json:"message"`
		adminProof
	}
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	if in.Action == safety.ActionSuspend && !s.requireAdminReauth(w, r, u.ID, in.adminProof) {
		return
	}
	s.actOnReportWith(w, r, u.ID, safety.ServerScope(), id, in.Action, in.Message)
}

// handleGroupReports serves GET /api/groups/{id}/reports: the reports filed
// in the group, without the reporter and never one about the caller.
func (s *server) handleGroupReports(w http.ResponseWriter, r *http.Request) {
	u, gid, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	s.listReports(w, r, safety.GroupScope(gid, u.ID))
}

// handleGroupReportAction serves POST
// /api/groups/{id}/reports/{reportId}/actions: dismiss, hide, unhide or
// warn (suspending is the server admins').
func (s *server) handleGroupReportAction(w http.ResponseWriter, r *http.Request) {
	u, gid, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	id, ok := groupPathID(w, r, "reportId", "report")
	if !ok {
		return
	}
	s.actOnReport(w, r, u.ID, safety.GroupScope(gid, u.ID), id)
}

package api

import (
	"errors"
	"net/http"

	"qinqin/internal/announcements"
)

// Announcements (#320, docs/contracts/announcements/). Four route families:
//
//   - GET /api/announcements and POST /api/announcements/{id}/dismiss: what
//     the caller sees, resolved now from their active memberships; an
//     announcement they do not see answers 404 like an unknown id.
//   - GET /api/announcements/public: the sign-in page's (active, important,
//     to everyone).
//   - /api/groups/{id}/announcements...: the group's own, for its group
//     admins (access class group-admin).
//   - /api/admin/announcements...: the server admin, for every announcement.
//
// No route takes an access token; the service worker caches none.

func (s *server) announcementStore() *announcements.Store {
	return &announcements.Store{DB: s.db, Now: s.test.clock}
}

func writeNoAnnouncement(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "not_found", "No such announcement.")
}

// announcementFail maps the store's errors to responses.
func (s *server) announcementFail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, announcements.ErrNotFound):
		writeNoAnnouncement(w)
	case errors.Is(err, announcements.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	case errors.Is(err, announcements.ErrLimit):
		writeError(w, http.StatusConflict, "announcement_limit", "There are as many announcements as can be kept; delete old ones first.")
	default:
		writeInternal(w, r)
	}
}

// mailReady refuses an email request while mail is not configured
// (409 mail_unavailable); true when the request may go on.
func (s *server) mailReady(w http.ResponseWriter, r *http.Request, email bool) bool {
	if email && !s.mail.Configured(r.Context()) {
		writeError(w, http.StatusConflict, "mail_unavailable", "Email cannot be sent: no mail server is configured.")
		return false
	}
	return true
}

// ---- readers ----

// handleListAnnouncements serves GET /api/announcements: what the caller
// sees now, current and past (newest first), with active and dismissed.
func (s *server) handleListAnnouncements(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	list, err := announcements.Visible(r.Context(), s.db, u.ID, s.now())
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"announcements": list})
}

// handlePublicAnnouncements serves GET /api/announcements/public: the
// active, important announcements to everyone, for the sign-in page.
func (s *server) handlePublicAnnouncements(w http.ResponseWriter, r *http.Request) {
	list, err := announcements.Public(r.Context(), s.db, s.now())
	if err != nil {
		writeInternal(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"announcements": list})
}

// handleDismissAnnouncement serves POST /api/announcements/{id}/dismiss:
// 204; 404 for an announcement the caller does not see.
func (s *server) handleDismissAnnouncement(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "announcement")
	if !ok {
		return
	}
	if err := s.announcementStore().Dismiss(r.Context(), u.ID, id); err != nil {
		s.announcementFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- a group's own (group admins) ----

// handleGroupAnnouncements serves GET /api/groups/{id}/announcements.
func (s *server) handleGroupAnnouncements(w http.ResponseWriter, r *http.Request) {
	_, gid, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	list, err := s.announcementStore().List(r.Context(), announcements.GroupScope(gid))
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"announcements": list})
}

// handleCreateGroupAnnouncement serves POST /api/groups/{id}/announcements:
// the audience is the group; no email.
func (s *server) handleCreateGroupAnnouncement(w http.ResponseWriter, r *http.Request) {
	u, gid, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	var in announcements.Input
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	a, err := s.announcementStore().Create(r.Context(), u.ID, announcements.GroupScope(gid), in)
	if err != nil {
		s.announcementFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"announcement": a})
}

// handlePatchGroupAnnouncement serves PATCH
// /api/groups/{id}/announcements/{announcementId}.
func (s *server) handlePatchGroupAnnouncement(w http.ResponseWriter, r *http.Request) {
	u, gid, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	id, ok := groupPathID(w, r, "announcementId", "announcement")
	if !ok {
		return
	}
	var p announcements.Patch
	if !decodeBody(w, r, &p, maxAuthBody, true) {
		return
	}
	a, err := s.announcementStore().Update(r.Context(), u.ID, announcements.GroupScope(gid), id, p)
	if err != nil {
		s.announcementFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"announcement": a})
}

// handleDeleteGroupAnnouncement serves DELETE
// /api/groups/{id}/announcements/{announcementId}: 204.
func (s *server) handleDeleteGroupAnnouncement(w http.ResponseWriter, r *http.Request) {
	u, gid, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	id, ok := groupPathID(w, r, "announcementId", "announcement")
	if !ok {
		return
	}
	if err := s.announcementStore().Delete(r.Context(), u.ID, announcements.GroupScope(gid), id); err != nil {
		s.announcementFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- server admin ----

// handleAdminAnnouncements serves GET /api/admin/announcements: every
// announcement, the groups' own included.
func (s *server) handleAdminAnnouncements(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	list, err := s.announcementStore().List(r.Context(), announcements.ServerScope)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"announcements": list, "mail": s.mail.Configured(r.Context())})
}

// handleAdminCreateAnnouncement serves POST /api/admin/announcements.
func (s *server) handleAdminCreateAnnouncement(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var in announcements.Input
	if !decodeBody(w, r, &in, maxAuthBody, true) {
		return
	}
	if !s.mailReady(w, r, in.Email) {
		return
	}
	a, err := s.announcementStore().Create(r.Context(), admin.ID, announcements.ServerScope, in)
	if err != nil {
		s.announcementFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"announcement": a})
}

// handleAdminPatchAnnouncement serves PATCH /api/admin/announcements/{id}.
func (s *server) handleAdminPatchAnnouncement(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "announcement")
	if !ok {
		return
	}
	var p announcements.Patch
	if !decodeBody(w, r, &p, maxAuthBody, true) {
		return
	}
	if !s.mailReady(w, r, p.Email != nil && *p.Email) {
		return
	}
	a, err := s.announcementStore().Update(r.Context(), admin.ID, announcements.ServerScope, id, p)
	if err != nil {
		s.announcementFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"announcement": a})
}

// handleAdminDeleteAnnouncement serves DELETE /api/admin/announcements/{id}: 204.
func (s *server) handleAdminDeleteAnnouncement(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "announcement")
	if !ok {
		return
	}
	if err := s.announcementStore().Delete(r.Context(), admin.ID, announcements.ServerScope, id); err != nil {
		s.announcementFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

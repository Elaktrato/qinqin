package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"qinqin/internal/auth"
)

// handleCreateInvite serves POST /api/admin/invites. expiresInDays absent
// means 7 days; every invite expires within 90 (an explicit null is refused,
// #321).
// groupId makes a group invite (#313): it adds its user to the group and,
// made by a server admin, may create accounts whatever the group allows.
func (s *adminAPI) handleCreateInvite(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	var req struct {
		MaxUses       *int            `json:"maxUses"`
		ExpiresInDays json.RawMessage `json:"expiresInDays"`
		Note          string          `json:"note"`
		GroupID       *int64          `json:"groupId"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	maxUses := 1
	if req.MaxUses != nil {
		maxUses = *req.MaxUses
	}
	days := new(int)
	*days = 7
	if req.ExpiresInDays != nil {
		if string(req.ExpiresInDays) == "null" {
			days = nil
		} else if err := json.Unmarshal(req.ExpiresInDays, days); err != nil {
			writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
			return
		}
	}
	inv, token, err := auth.CreateInviteFor(r.Context(), s.db, admin.ID, auth.InviteRequest{MaxUses: maxUses, ExpiresInDays: days, Note: req.Note, GroupID: req.GroupID})
	if errors.Is(err, auth.ErrInviteInput) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_invite", err.Error())
		return
	}
	if errors.Is(err, auth.ErrGroupNotFound) {
		writeNoGroup(w)
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if req.GroupID != nil {
		s.writeGroupInvite(w, r, inv, token, *req.GroupID, true)
		return
	}
	if set, err := auth.LoadSettings(r.Context(), s.db); err == nil && set.Registration == "closed" {
		inv.State = "inactive"
	}
	writeJSON(w, http.StatusCreated, map[string]any{"invite": inv, "token": token, "path": "/register#invite=" + token})
}

// handleListInvites serves GET /api/admin/invites: every invite link on the server ({invites}) with
// its uses, expiry and state, for the administrator; never with an access token.
func (s *adminAPI) handleListInvites(w http.ResponseWriter, r *http.Request) {
	set, err := auth.LoadSettings(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	list, err := auth.ListInvites(r.Context(), s.db, set.Registration)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"invites": list})
}

// handleRevokeInvite serves DELETE /api/admin/invites/{id}: an administrator revokes an invite link
// so it can no longer be used; 404 for an unknown one.
func (s *adminAPI) handleRevokeInvite(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "No such invite.")
		return
	}
	ok, err := auth.RevokeInvite(r.Context(), s.db, admin.ID, id)
	switch {
	case err != nil:
		writeInternal(w, r, err)
	case !ok:
		writeError(w, http.StatusNotFound, "not_found", "No such invite.")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// handleCheckInvite serves POST /api/auth/invite/check: the register page
// asks whether a link is still usable. One 403 invite_invalid for every
// kind of bad token (and for any token while registration is closed).
func (s *adminAPI) handleCheckInvite(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.clientTake(w, r, "attempts"); !ok {
		return
	}
	var req struct {
		Invite string `json:"invite"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	set, err := auth.LoadSettings(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	var expires *string
	if set.Registration != "closed" && req.Invite != "" {
		expires, err = auth.CheckInvite(r.Context(), s.db, req.Invite)
	} else {
		err = auth.ErrInviteInvalid
	}
	switch {
	case errors.Is(err, auth.ErrInviteInvalid):
		writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
	case err != nil:
		writeInternal(w, r, err)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"expiresAt": expires, "emailPolicy": set.EmailPolicy})
	}
}

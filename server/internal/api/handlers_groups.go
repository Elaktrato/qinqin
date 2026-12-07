package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"qinqin/internal/auth"
	"qinqin/internal/groups"
	"qinqin/internal/model"
)

// User groups (#313, docs/contracts/groups/). Three route families:
//
//   - /api/groups...: the caller's own groups. A group the caller is not in
//     (or only asked to join, where a route needs a member) answers 404
//     not_found exactly like an unknown id; a member on a group-admin route
//     answers 403 forbidden (they know the group exists).
//   - /api/groups/{id}/members|invites and PATCH /api/groups/{id}: the
//     group's group admins (access class group-admin).
//   - /api/admin/groups...: the server admin, for every group.
//
// Server admins get no shortcut on the first two: they manage groups
// through the admin routes. No group route takes an access token.

func (s *server) groupStore() *groups.Store { return &groups.Store{DB: s.db, Now: s.test.clock} }

// groupPathID parses a path wildcard as a positive id; false means a 404 was
// written (an id that cannot exist answers like an unknown one).
func groupPathID(w http.ResponseWriter, r *http.Request, name, what string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "not_found", "No such "+what+".")
		return 0, false
	}
	return id, true
}

func writeNoGroup(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "not_found", "No such group.")
}

// requireGroup is the authorization helper of the member routes: a full
// session (401, or the restriction's 403), then the caller's standing in
// the group {id}. Not in it, or only asked to join where allowPending is
// false: 404, the same as an unknown group. False: a response was written.
func (s *server) requireGroup(w http.ResponseWriter, r *http.Request, allowPending bool) (*model.User, int64, groups.Standing, bool) {
	u := s.requireUser(w, r)
	if u == nil {
		return nil, 0, groups.Standing{}, false
	}
	id, st, ok := s.groupStanding(w, r, u, allowPending)
	return u, id, st, ok
}

// groupStanding is the caller's standing in the group {id}: not in it, or
// only asked to join where allowPending is false, is 404 like an unknown
// group. False: a response was written.
func (s *server) groupStanding(w http.ResponseWriter, r *http.Request, u *model.User, allowPending bool) (int64, groups.Standing, bool) {
	id, ok := groupPathID(w, r, "id", "group")
	if !ok {
		return 0, groups.Standing{}, false
	}
	st, err := groups.StandingOf(r.Context(), s.db, id, u.ID)
	if err != nil {
		writeInternal(w, r)
		return 0, groups.Standing{}, false
	}
	if st.Status == "" || (st.Status == groups.StatusPending && !allowPending) {
		writeNoGroup(w)
		return 0, groups.Standing{}, false
	}
	return id, st, true
}

// requireGroupAdmin is requireGroup for the group-admin routes: a member
// who is not a group admin of {id} gets 403 forbidden.
func (s *server) requireGroupAdmin(w http.ResponseWriter, r *http.Request) (*model.User, int64, bool) {
	p, id, ok := s.groupAdminPrincipal(w, r)
	if !ok {
		return nil, 0, false
	}
	return &p.User, id, true
}

// groupAdminPrincipal is the access of the group-admin routes
// (enforceAccess, accGroupAdmin): a full session (401, or the restriction's
// 403), the caller's standing in the group {id} (404 when not in it), then a
// group admin of it (403 forbidden). It returns the principal and the group.
func (s *server) groupAdminPrincipal(w http.ResponseWriter, r *http.Request) (*auth.Principal, int64, bool) {
	p := s.requirePrincipal(w, r)
	if p == nil {
		return nil, 0, false
	}
	id, st, ok := s.groupStanding(w, r, &p.User, false)
	if !ok {
		return nil, 0, false
	}
	if !st.GroupAdmin() {
		writeError(w, http.StatusForbidden, "forbidden", "Only the group's group admins can do this.")
		return nil, 0, false
	}
	return p, id, true
}

// writeGroupError maps the groups errors to responses; false when err is
// none of them (the caller answers 500).
func writeGroupError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, groups.ErrNotFound):
		writeNoGroup(w)
	case errors.Is(err, groups.ErrNotMember):
		writeError(w, http.StatusNotFound, "not_found", "No such member.")
	case errors.Is(err, groups.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such user.")
	case errors.Is(err, groups.ErrNameTaken):
		writeError(w, http.StatusConflict, "group_name_taken", "Another group has this name.")
	case errors.Is(err, groups.ErrInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", err.Error())
	case errors.Is(err, groups.ErrLocked):
		writeError(w, http.StatusConflict, "group_locked", "This group is locked: members cannot leave it. Ask a group admin.")
	case errors.Is(err, groups.ErrLastGroupAdmin):
		writeError(w, http.StatusConflict, "last_group_admin", "You are the group's last group admin. Ask the server admin to name another one first.")
	case errors.Is(err, groups.ErrNotAllowed):
		writeError(w, http.StatusForbidden, "forbidden", "Only the server admin can remove a group admin.")
	case errors.Is(err, groups.ErrSelf):
		writeError(w, http.StatusConflict, "self_target", "Leave the group instead of removing yourself.")
	default:
		return false
	}
	return true
}

func (s *server) groupFail(w http.ResponseWriter, r *http.Request, err error) {
	if !writeGroupError(w, err) {
		writeInternal(w, r)
	}
}

// writeView answers 200 with the group as the caller sees it.
func (s *server) writeView(w http.ResponseWriter, r *http.Request, groupID, userID int64, extra map[string]any) {
	v, err := groups.ViewFor(r.Context(), s.db, groupID, userID)
	if err != nil {
		s.groupFail(w, r, err)
		return
	}
	body := map[string]any{"group": v}
	for k, x := range extra {
		body[k] = x
	}
	writeJSON(w, http.StatusOK, body)
}

// ---- member routes ----

// handleListMyGroups serves GET /api/groups: the caller's groups and the
// requests to join them, requests first.
func (s *server) handleListMyGroups(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	list, err := groups.MyGroups(r.Context(), s.db, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": list})
}

// readInvite reads {"invite": token} after the client throttle (every
// bad invite answers the same 403 invite_invalid).
func (s *server) readInvite(w http.ResponseWriter, r *http.Request) (string, bool) {
	if _, ok := s.clientTake(w, r, "attempts"); !ok {
		return "", false
	}
	var req struct {
		Invite string `json:"invite"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return "", false
	}
	if req.Invite == "" {
		writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
		return "", false
	}
	return req.Invite, true
}

// handleCheckGroupInvite serves POST /api/groups/join/check: which group a
// code adds the caller to, before they join. Nothing is spent.
func (s *server) handleCheckGroupInvite(w http.ResponseWriter, r *http.Request) {
	if s.requireUser(w, r) == nil {
		return
	}
	token, ok := s.readInvite(w, r)
	if !ok {
		return
	}
	g, err := auth.CheckGroupInvite(r.Context(), s.db, token)
	switch {
	case errors.Is(err, auth.ErrInviteInvalid):
		writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
	case err != nil:
		writeInternal(w, r)
	default:
		writeJSON(w, http.StatusOK, map[string]any{"group": g})
	}
}

// handleJoinGroup serves POST /api/groups/join: a group invite makes the
// caller an active member (the person chose to use it).
func (s *server) handleJoinGroup(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	token, ok := s.readInvite(w, r)
	if !ok {
		return
	}
	g, joined, err := auth.JoinWithInvite(r.Context(), s.db, token, u.ID)
	switch {
	case errors.Is(err, auth.ErrInviteInvalid):
		writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
	case err != nil:
		writeInternal(w, r)
	default:
		if joined {
			s.applyJoinedDefaults(r.Context(), u.ID, g.GroupID) // #314
		}
		s.writeView(w, r, g.GroupID, u.ID, map[string]any{"joined": joined})
	}
}

// handleGetGroup serves GET /api/groups/{id}: members and people asked to
// join see the group, never its member list.
func (s *server) handleGetGroup(w http.ResponseWriter, r *http.Request) {
	u, id, _, ok := s.requireGroup(w, r, true)
	if !ok {
		return
	}
	s.writeView(w, r, id, u.ID, nil)
}

// handleAcceptGroup serves POST /api/groups/{id}/accept.
func (s *server) handleAcceptGroup(w http.ResponseWriter, r *http.Request) {
	u, id, _, ok := s.requireGroup(w, r, true)
	if !ok {
		return
	}
	if err := s.groupStore().Accept(r.Context(), u.ID, id); err != nil {
		s.groupFail(w, r, err)
		return
	}
	s.applyJoinedDefaults(r.Context(), u.ID, id) // #314
	s.writeView(w, r, id, u.ID, nil)
}

// handleLeaveGroup serves POST /api/groups/{id}/leave: leave, or decline a
// request. 409 group_locked for a member of a locked group, 409
// last_group_admin for the last group admin.
func (s *server) handleLeaveGroup(w http.ResponseWriter, r *http.Request) {
	u, id, _, ok := s.requireGroup(w, r, true)
	if !ok {
		return
	}
	if err := s.groupStore().Leave(r.Context(), u.ID, id); err != nil {
		s.groupFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- group admin routes ----

// handlePatchGroup serves PATCH /api/groups/{id}: a group admin changes the
// description and the lock (renaming is the server admin's).
func (s *server) handlePatchGroup(w http.ResponseWriter, r *http.Request) {
	u, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	var req struct {
		Description *string `json:"description"`
		Locked      *bool   `json:"locked"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	if _, err := s.groupStore().Update(r.Context(), u.ID, id, groups.Patch{Description: req.Description, Locked: req.Locked}); err != nil {
		s.groupFail(w, r, err)
		return
	}
	s.writeView(w, r, id, u.ID, nil)
}

// handleGroupMembers serves GET /api/groups/{id}/members (group admins):
// usernames, roles, states and join dates; nothing of anyone's study data.
func (s *server) handleGroupMembers(w http.ResponseWriter, r *http.Request) {
	_, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	list, err := s.groupStore().Members(r.Context(), id)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"members": list})
}

// handleRequestGroupMember serves POST /api/groups/{id}/members {username}:
// asks an existing account to join (pending until they accept). 201 for a
// new request, 200 for someone already in the group; 404 for an unknown or
// disabled username. Throttled per client like invite checks.
func (s *server) handleRequestGroupMember(w http.ResponseWriter, r *http.Request) {
	u, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	if _, ok := s.clientTake(w, r, "attempts"); !ok {
		return
	}
	var req struct {
		Username string `json:"username"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	m, created, err := s.groupStore().Request(r.Context(), u.ID, id, req.Username)
	if err != nil {
		s.groupFail(w, r, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, map[string]any{"member": m})
}

// handleRemoveGroupMember serves DELETE /api/groups/{id}/members/{userId}:
// a group admin removes a member or withdraws a request; never another
// group admin (403) or themselves (409 self_target).
func (s *server) handleRemoveGroupMember(w http.ResponseWriter, r *http.Request) {
	u, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	target, ok := groupPathID(w, r, "userId", "member")
	if !ok {
		return
	}
	if err := s.groupStore().Remove(r.Context(), u.ID, id, target, true); err != nil {
		s.groupFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleGroupInvites serves GET /api/groups/{id}/invites (group admins).
func (s *server) handleGroupInvites(w http.ResponseWriter, r *http.Request) {
	_, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	set, err := auth.LoadSettings(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	list, err := auth.ListGroupInvites(r.Context(), s.db, set.Registration, id)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"invites": list})
}

// groupInviteDays reads expiresInDays for a group invite: absent is 7, a
// number is checked by CreateInviteFor (1-90), null is refused (a group
// invite must expire).
func groupInviteDays(raw json.RawMessage) (*int, bool) {
	days := 7
	if raw == nil {
		return &days, true
	}
	if string(raw) == "null" || json.Unmarshal(raw, &days) != nil {
		return nil, false
	}
	return &days, true
}

// writeGroupInvite answers a created group invite: the token once, the
// join link for people with an account and, when the invite can create
// accounts, the registration link.
func (s *server) writeGroupInvite(w http.ResponseWriter, r *http.Request, inv auth.Invite, token string, groupID int64, byServerAdmin bool) {
	newAccounts := byServerAdmin
	if !newAccounts {
		g, err := s.groupStore().Get(r.Context(), groupID)
		if err != nil {
			s.groupFail(w, r, err)
			return
		}
		newAccounts = g.AllowNewAccounts
	}
	var register any
	if newAccounts {
		register = "/register#invite=" + token
	}
	writeJSON(w, http.StatusCreated, map[string]any{"invite": inv, "token": token,
		"joinPath": "/groups#join=" + token, "registerPath": register, "newAccounts": newAccounts})
}

// handleCreateGroupInvite serves POST /api/groups/{id}/invites (group
// admins): {maxUses 1-100 (1), expiresInDays 1-90 (7; never null), note}.
func (s *server) handleCreateGroupInvite(w http.ResponseWriter, r *http.Request) {
	u, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	var req struct {
		MaxUses       *int            `json:"maxUses"`
		ExpiresInDays json.RawMessage `json:"expiresInDays"`
		Note          string          `json:"note"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	maxUses := 1
	if req.MaxUses != nil {
		maxUses = *req.MaxUses
	}
	days, ok := groupInviteDays(req.ExpiresInDays)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "invalid_invite", "A group invite must expire within 1 to 90 days.")
		return
	}
	inv, token, err := auth.CreateInviteFor(r.Context(), s.db, u.ID, auth.InviteRequest{MaxUses: maxUses, ExpiresInDays: days, Note: req.Note, GroupID: &id})
	switch {
	case errors.Is(err, auth.ErrInviteInput):
		writeError(w, http.StatusUnprocessableEntity, "invalid_invite", err.Error())
	case err != nil:
		s.groupFail(w, r, err)
	default:
		s.writeGroupInvite(w, r, inv, token, id, false)
	}
}

// handleRevokeGroupInvite serves DELETE /api/groups/{id}/invites/{inviteId}:
// only an invite of this group (another group's id answers 404).
func (s *server) handleRevokeGroupInvite(w http.ResponseWriter, r *http.Request) {
	u, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	inviteID, ok := groupPathID(w, r, "inviteId", "invite")
	if !ok {
		return
	}
	done, err := auth.RevokeGroupInvite(r.Context(), s.db, u.ID, id, inviteID)
	switch {
	case err != nil:
		writeInternal(w, r)
	case !done:
		writeError(w, http.StatusNotFound, "not_found", "No such invite.")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// ---- server admin routes ----

// handleAdminListGroups serves GET /api/admin/groups.
func (s *server) handleAdminListGroups(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	list, err := s.groupStore().List(r.Context())
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": list})
}

// handleAdminCreateGroup serves POST /api/admin/groups {name, description}.
func (s *server) handleAdminCreateGroup(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	g, err := s.groupStore().Create(r.Context(), admin.ID, req.Name, req.Description)
	if err != nil {
		s.groupFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"group": g})
}

// handleAdminGetGroup serves GET /api/admin/groups/{id}: the group and its
// members.
func (s *server) handleAdminGetGroup(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "group")
	if !ok {
		return
	}
	st := s.groupStore()
	g, err := st.Get(r.Context(), id)
	if err != nil {
		s.groupFail(w, r, err)
		return
	}
	members, err := st.Members(r.Context(), id)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"group": g, "members": members})
}

// groupPatchNeedsReauth: allowing new accounts (it opens registration to
// the group admins' links) asks the server admin to re-authenticate
// (docs/contracts/groups/reauth.json).
func groupPatchNeedsReauth(cur groups.Group, allowNewAccounts *bool) bool {
	return allowNewAccounts != nil && *allowNewAccounts && !cur.AllowNewAccounts
}

// groupMemberNeedsReauth: making someone a group admin raises their
// privilege and asks the server admin to re-authenticate.
func groupMemberNeedsReauth(role string) bool { return role == groups.RoleGroupAdmin }

// handleAdminPatchGroup serves PATCH /api/admin/groups/{id}.
func (s *server) handleAdminPatchGroup(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "group")
	if !ok {
		return
	}
	var req struct {
		Name             *string `json:"name"`
		Description      *string `json:"description"`
		Locked           *bool   `json:"locked"`
		AllowNewAccounts *bool   `json:"allowNewAccounts"`
		adminProof               // the acting administrator's re-authentication
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	st := s.groupStore()
	cur, err := st.Get(r.Context(), id)
	if err != nil {
		s.groupFail(w, r, err)
		return
	}
	if groupPatchNeedsReauth(cur, req.AllowNewAccounts) && !s.requireAdminReauth(w, r, admin.ID, req.adminProof) {
		return
	}
	g, err := st.Update(r.Context(), admin.ID, id, groups.Patch{Name: req.Name, Description: req.Description, Locked: req.Locked, AllowNewAccounts: req.AllowNewAccounts})
	if err != nil {
		s.groupFail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"group": g})
}

// handleAdminDeleteGroup serves DELETE /api/admin/groups/{id} {confirm (the
// group's name), currentPassword, code}: the group, its memberships and its
// invites go.
func (s *server) handleAdminDeleteGroup(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "group")
	if !ok {
		return
	}
	var req struct {
		Confirm    string `json:"confirm"`
		adminProof        // the acting administrator's re-authentication
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	st := s.groupStore()
	g, err := st.Get(r.Context(), id)
	if err != nil {
		s.groupFail(w, r, err)
		return
	}
	if req.Confirm != g.Name {
		writeError(w, http.StatusUnprocessableEntity, "confirm_mismatch", "Type the group's name exactly to confirm.")
		return
	}
	if !s.requireAdminReauth(w, r, admin.ID, req.adminProof) {
		return
	}
	if err := st.Delete(r.Context(), admin.ID, id); err != nil {
		s.groupFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleAdminSetGroupMember serves PUT /api/admin/groups/{id}/members/{userId}
// {role, currentPassword?, code?}: adds the user at once, accepts their
// request for them, or changes the role. Making a group admin
// re-authenticates. 201 for a new membership, else 200.
func (s *server) handleAdminSetGroupMember(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "group")
	if !ok {
		return
	}
	target, ok := groupPathID(w, r, "userId", "user")
	if !ok {
		return
	}
	var req struct {
		Role       string `json:"role"`
		adminProof        // the acting administrator's re-authentication
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	if !groups.ValidRole(req.Role) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "role must be member or groupAdmin.")
		return
	}
	st := s.groupStore()
	if _, err := st.Get(r.Context(), id); err != nil {
		s.groupFail(w, r, err)
		return
	}
	if groupMemberNeedsReauth(req.Role) && !s.requireAdminReauth(w, r, admin.ID, req.adminProof) {
		return
	}
	m, created, err := st.SetMember(r.Context(), admin.ID, id, target, req.Role)
	if err != nil {
		s.groupFail(w, r, err)
		return
	}
	s.applyJoinedDefaults(r.Context(), target, id) // #314: only open values, so a role change changes nothing chosen
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	writeJSON(w, status, map[string]any{"member": m})
}

// handleAdminRemoveGroupMember serves DELETE /api/admin/groups/{id}/members/{userId}:
// anyone, the last group admin included (the group then has none).
func (s *server) handleAdminRemoveGroupMember(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	id, ok := groupPathID(w, r, "id", "group")
	if !ok {
		return
	}
	target, ok := groupPathID(w, r, "userId", "member")
	if !ok {
		return
	}
	// Taking someone out of a group ends their access to it: the acting administrator re-authenticates (#367).
	proof, ok := readAdminProof(w, r)
	if !ok || !s.requireAdminReauth(w, r, admin.ID, proof) {
		return
	}
	if err := s.groupStore().Remove(r.Context(), admin.ID, id, target, false); err != nil {
		s.groupFail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleAdminUserGroups serves GET /api/admin/users/{id}/groups: the user
// overview's list of a user's groups and requests.
func (s *server) handleAdminUserGroups(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	id, ok := userTarget(w, r)
	if !ok {
		return
	}
	if _, err := s.users.GetUser(r.Context(), id, true); err != nil {
		if !writeUserError(w, err) {
			writeInternal(w, r)
		}
		return
	}
	list, err := groups.GroupsOfUser(r.Context(), s.db, id)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": list})
}

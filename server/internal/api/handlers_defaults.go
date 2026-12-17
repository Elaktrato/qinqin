package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"qinqin/internal/defaults"
)

// Defaults for new users and groups (#314, docs/contracts/defaults/). A
// default never overwrites a user's own choice; precedence is the user,
// then their groups in the order joined, then the server, then the app.
// Defaults are written when an account is created, when someone becomes
// an active member of a group, and when an admin applies them to existing
// members; never at read time.

func (s *server) defaultsStore() *defaults.Store { return &defaults.Store{DB: s.db, Now: s.test.clock} }

// applyNewAccountDefaults applies the defaults to an account just created.
// Best effort: the account stands whatever happens here.
func (s *server) applyNewAccountDefaults(ctx context.Context, userID int64) {
	if err := s.defaultsStore().ApplyNewAccount(ctx, userID); err != nil {
		log.Printf("defaults: applying to new account %d: %v", userID, err)
	}
}

// applyJoinedDefaults applies a group's defaults to a user who is now an
// active member. Best effort: the membership stands.
func (s *server) applyJoinedDefaults(ctx context.Context, userID, groupID int64) {
	if err := s.defaultsStore().ApplyJoined(ctx, userID, groupID); err != nil {
		log.Printf("defaults: applying group %d to user %d: %v", groupID, userID, err)
	}
}

const maxDefaultsBody = defaults.MaxProfile + 1<<10

type defaultsOut struct {
	Profile  defaults.Profile `json:"profile"`
	Fields   []string         `json:"fields"`
	Settings []string         `json:"settingsKeys"`
}

func writeDefaults(w http.ResponseWriter, p defaults.Profile) {
	writeJSON(w, http.StatusOK, defaultsOut{Profile: p, Fields: defaults.Fields, Settings: defaults.SettingsKeys})
}

// readProfile reads a PUT body {profile: {...}}; false when a response was written (400 malformed,
// 422 invalid_request with the contract's code in problem).
func readProfile(w http.ResponseWriter, r *http.Request) (defaults.Profile, bool) {
	var in struct {
		Profile json.RawMessage `json:"profile"`
	}
	if !decodeBody(w, r, &in, maxDefaultsBody, true) {
		return defaults.Profile{}, false
	}
	if len(in.Profile) == 0 {
		writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
		return defaults.Profile{}, false
	}
	p, err := defaults.Parse(in.Profile)
	var pe *defaults.ProfileError
	if errors.As(err, &pe) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "This default profile is not valid.",
			map[string]any{"problem": pe.Code})
		return defaults.Profile{}, false
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
		return defaults.Profile{}, false
	}
	return p, true
}

// readApply reads an apply body {fields: [...], preview: bool}.
func readApply(w http.ResponseWriter, r *http.Request) ([]string, bool, bool) {
	var in struct {
		Fields  []string `json:"fields"`
		Preview bool     `json:"preview"`
	}
	if !decodeBody(w, r, &in, maxPermissionsBody, true) {
		return nil, false, false
	}
	if len(in.Fields) == 0 {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "Choose at least one field to apply.")
		return nil, false, false
	}
	for _, f := range in.Fields {
		if !defaults.ValidField(f) {
			writeError(w, http.StatusUnprocessableEntity, "invalid_request", "Unknown field.")
			return nil, false, false
		}
	}
	return in.Fields, in.Preview, true
}

// handleAdminGetDefaults serves GET /api/admin/defaults: the server's defaults profile for new
// accounts (#314, docs/contracts/defaults/).
func (s *studyAPI) handleAdminGetDefaults(w http.ResponseWriter, r *http.Request) {
	p, err := defaults.Server(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeDefaults(w, p)
}

// handleAdminPutDefaults serves PUT /api/admin/defaults {profile}: an administrator replaces the
// server's defaults for new accounts (422 invalid_request with the contract's problem code for an
// invalid profile); answers the stored profile.
func (s *studyAPI) handleAdminPutDefaults(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	p, ok := readProfile(w, r)
	if !ok {
		return
	}
	if err := s.defaultsStore().SetServer(r.Context(), u.ID, p); err != nil {
		writeInternal(w, r, err)
		return
	}
	writeDefaults(w, p)
}

// handleAdminApplyDefaults serves POST /api/admin/defaults/apply: the
// server profile to every active account, for the chosen fields.
func (s *studyAPI) handleAdminApplyDefaults(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	fields, preview, ok := readApply(w, r)
	if !ok {
		return
	}
	res, err := s.defaultsStore().ApplyExisting(r.Context(), u.ID, nil, fields, preview)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *server) writeGroupDefaults(w http.ResponseWriter, r *http.Request, groupID int64) {
	p, err := defaults.Group(r.Context(), s.db, groupID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeDefaults(w, p)
}

func (s *server) putGroupDefaults(w http.ResponseWriter, r *http.Request, actorID, groupID int64) {
	p, ok := readProfile(w, r)
	if !ok {
		return
	}
	if err := s.defaultsStore().SetGroup(r.Context(), actorID, groupID, p); err != nil {
		if errors.Is(err, defaults.ErrGroupNotFound) {
			writeNoGroup(w)
			return
		}
		writeInternal(w, r, err)
		return
	}
	writeDefaults(w, p)
}

func (s *server) applyGroupDefaults(w http.ResponseWriter, r *http.Request, actorID, groupID int64) {
	fields, preview, ok := readApply(w, r)
	if !ok {
		return
	}
	res, err := s.defaultsStore().ApplyExisting(r.Context(), actorID, &groupID, fields, preview)
	if err != nil {
		if errors.Is(err, defaults.ErrGroupNotFound) {
			writeNoGroup(w)
			return
		}
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// handleAdminGetGroupDefaults serves GET /api/admin/groups/{id}/defaults: the group's defaults
// profile, applied to members when they join (#314).
func (s *studyAPI) handleAdminGetGroupDefaults(w http.ResponseWriter, r *http.Request) {
	id, ok := s.adminGroupID(w, r)
	if !ok {
		return
	}
	s.writeGroupDefaults(w, r, id)
}

// handleAdminPutGroupDefaults serves PUT /api/admin/groups/{id}/defaults {profile}: an
// administrator replaces a group's defaults (422 invalid_request with the contract's problem code
// for an invalid profile); answers the stored profile. 404 for an unknown group.
func (s *studyAPI) handleAdminPutGroupDefaults(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := s.adminGroupID(w, r)
	if !ok {
		return
	}
	s.putGroupDefaults(w, r, u.ID, id)
}

// handleAdminApplyGroupDefaults serves POST /api/admin/groups/{id}/defaults/apply {fields,
// preview}: an administrator applies the group's defaults to its existing active members, only
// where a member has no choice of their own; with preview true it only counts what would change.
// 404 for an unknown group.
func (s *studyAPI) handleAdminApplyGroupDefaults(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	id, ok := s.adminGroupID(w, r)
	if !ok {
		return
	}
	s.applyGroupDefaults(w, r, u.ID, id)
}

// handleGroupDefaults serves GET /api/groups/{id}/defaults: the group's defaults profile, applied
// to members when they join (#314), for its group admins.
func (s *studyAPI) handleGroupDefaults(w http.ResponseWriter, r *http.Request) {
	id := groupOf(r)
	s.writeGroupDefaults(w, r, id)
}

// handlePutGroupDefaults serves PUT /api/groups/{id}/defaults {profile}: a group admin replaces the
// group's defaults (422 invalid_request with the contract's problem code for an invalid profile);
// answers the stored profile.
func (s *studyAPI) handlePutGroupDefaults(w http.ResponseWriter, r *http.Request) {
	u, id := userOf(r), groupOf(r)
	s.putGroupDefaults(w, r, u.ID, id)
}

// handleApplyGroupDefaults serves POST /api/groups/{id}/defaults/apply
// (group admins): their group's defaults to its active members.
func (s *studyAPI) handleApplyGroupDefaults(w http.ResponseWriter, r *http.Request) {
	u, id := userOf(r), groupOf(r)
	s.applyGroupDefaults(w, r, u.ID, id)
}

// handleMyDefaultDecks serves GET /api/account/default-decks: the decks a
// default granted the caller that their client has not copied yet.
func (s *studyAPI) handleMyDefaultDecks(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	list, err := defaults.PendingDecks(r.Context(), s.db, u.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"decks": list})
}

// handleDefaultDeckDone serves POST /api/account/default-decks/done
// {workspaceId, key}: the client copied the deck (or could not: the pack
// is not installed); it is not offered again. 404 for no such pending
// grant of the caller (another user's workspace included).
func (s *studyAPI) handleDefaultDeckDone(w http.ResponseWriter, r *http.Request) {
	u := userOf(r)
	var in struct {
		WorkspaceID int64  `json:"workspaceId"`
		Key         string `json:"key"`
	}
	if !decodeBody(w, r, &in, maxPermissionsBody, true) {
		return
	}
	if in.WorkspaceID <= 0 || in.Key == "" || len(in.Key) > 256 {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "workspaceId and key are required.")
		return
	}
	err := defaults.DeckDone(r.Context(), s.db, u.ID, in.WorkspaceID, in.Key)
	switch {
	case errors.Is(err, defaults.ErrNoGrant):
		writeError(w, http.StatusNotFound, "not_found", "No such pending deck.")
	case err != nil:
		writeInternal(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

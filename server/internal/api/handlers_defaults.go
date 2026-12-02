package api

import (
	"bytes"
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

func (s *server) defaultsStore() *defaults.Store { return &defaults.Store{DB: s.db, Now: s.clock} }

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

// readProfile reads a PUT body {profile: {...}}; false when a response was
// written (400 malformed, 422 invalid_profile with the contract's code).
func readProfile(w http.ResponseWriter, r *http.Request) (defaults.Profile, bool) {
	body, ok := readBody(w, r, maxDefaultsBody)
	if !ok {
		return defaults.Profile{}, false
	}
	var in struct {
		Profile json.RawMessage `json:"profile"`
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil || len(in.Profile) == 0 {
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
	if !decodeStrict(w, r, &in) {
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

// handleAdminGetDefaults serves GET /api/admin/defaults.
func (s *server) handleAdminGetDefaults(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	p, err := defaults.Server(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeDefaults(w, p)
}

// handleAdminPutDefaults serves PUT /api/admin/defaults {profile}.
func (s *server) handleAdminPutDefaults(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	p, ok := readProfile(w, r)
	if !ok {
		return
	}
	if err := s.defaultsStore().SetServer(r.Context(), u.ID, p); err != nil {
		writeInternal(w, r)
		return
	}
	writeDefaults(w, p)
}

// handleAdminApplyDefaults serves POST /api/admin/defaults/apply: the
// server profile to every active account, for the chosen fields.
func (s *server) handleAdminApplyDefaults(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	fields, preview, ok := readApply(w, r)
	if !ok {
		return
	}
	res, err := s.defaultsStore().ApplyExisting(r.Context(), u.ID, nil, fields, preview)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *server) writeGroupDefaults(w http.ResponseWriter, r *http.Request, groupID int64) {
	p, err := defaults.Group(r.Context(), s.db, groupID)
	if err != nil {
		writeInternal(w, r)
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
		writeInternal(w, r)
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
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// handleAdminGetGroupDefaults serves GET /api/admin/groups/{id}/defaults.
func (s *server) handleAdminGetGroupDefaults(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	id, ok := s.adminGroupID(w, r)
	if !ok {
		return
	}
	s.writeGroupDefaults(w, r, id)
}

// handleAdminPutGroupDefaults serves PUT /api/admin/groups/{id}/defaults.
func (s *server) handleAdminPutGroupDefaults(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	id, ok := s.adminGroupID(w, r)
	if !ok {
		return
	}
	s.putGroupDefaults(w, r, u.ID, id)
}

// handleAdminApplyGroupDefaults serves POST /api/admin/groups/{id}/defaults/apply.
func (s *server) handleAdminApplyGroupDefaults(w http.ResponseWriter, r *http.Request) {
	u := s.requireAdmin(w, r)
	if u == nil {
		return
	}
	id, ok := s.adminGroupID(w, r)
	if !ok {
		return
	}
	s.applyGroupDefaults(w, r, u.ID, id)
}

// handleGroupDefaults serves GET /api/groups/{id}/defaults (group admins).
func (s *server) handleGroupDefaults(w http.ResponseWriter, r *http.Request) {
	_, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	s.writeGroupDefaults(w, r, id)
}

// handlePutGroupDefaults serves PUT /api/groups/{id}/defaults (group admins).
func (s *server) handlePutGroupDefaults(w http.ResponseWriter, r *http.Request) {
	u, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	s.putGroupDefaults(w, r, u.ID, id)
}

// handleApplyGroupDefaults serves POST /api/groups/{id}/defaults/apply
// (group admins): their group's defaults to its active members.
func (s *server) handleApplyGroupDefaults(w http.ResponseWriter, r *http.Request) {
	u, id, ok := s.requireGroupAdmin(w, r)
	if !ok {
		return
	}
	s.applyGroupDefaults(w, r, u.ID, id)
}

// handleMyDefaultDecks serves GET /api/account/default-decks: the decks a
// default granted the caller that their client has not copied yet.
func (s *server) handleMyDefaultDecks(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	list, err := defaults.PendingDecks(r.Context(), s.db, u.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"decks": list})
}

// handleDefaultDeckDone serves POST /api/account/default-decks/done
// {workspaceId, key}: the client copied the deck (or could not: the pack
// is not installed); it is not offered again. 404 for no such pending
// grant of the caller (another user's workspace included).
func (s *server) handleDefaultDeckDone(w http.ResponseWriter, r *http.Request) {
	u := s.requireUser(w, r)
	if u == nil {
		return
	}
	var in struct {
		WorkspaceID int64  `json:"workspaceId"`
		Key         string `json:"key"`
	}
	if !decodeStrict(w, r, &in) {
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
		writeInternal(w, r)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"qinqin/internal/auth"
)

// The caller's own passkeys (#156): the list, renaming and removing one, and confirming a sensitive change with
// one.

// handleListPasskeys serves GET /api/account/passkeys: the caller's
// passkeys (never a credential id or key) and whether passkeys work here.
func (s *authAPI) handleListPasskeys(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r)
	if p == nil {
		return
	}
	list, err := auth.ListPasskeys(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	origin, rpID, reason := passkeyOrigin(s.passkeyAddress(r.Context()))
	body := map[string]any{"passkeys": list, "available": reason == "", "max": auth.MaxPasskeys}
	if reason == "" {
		body["rpId"], body["origin"] = rpID, origin
	} else {
		body["reason"] = reason
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, body)
}

// passkeyID reads the {id} of a passkey route; false: 404 written.
func passkeyID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "not_found", "No such passkey.")
		return 0, false
	}
	return id, true
}

// handleRenamePasskey serves PATCH /api/account/passkeys/{id} {name}: own
// passkeys only (404 for anyone else's).
func (s *authAPI) handleRenamePasskey(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r)
	if p == nil {
		return
	}
	id, ok := passkeyID(w, r)
	if !ok {
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	switch err := auth.RenamePasskey(r.Context(), s.db, p.User.ID, id, req.Name); {
	case errors.Is(err, auth.ErrPasskeyName):
		writeError(w, http.StatusUnprocessableEntity, "invalid_passkey_name", "Give the passkey a name of 1 to 64 characters.")
	case errors.Is(err, auth.ErrPasskeyNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such passkey.")
	case err != nil:
		writeInternal(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// handleRemovePasskey serves DELETE /api/account/passkeys/{id} {password?,
// code?, passkeyConfirmation?}: own passkeys only, re-authenticated. Under
// enforced two-step sign-in the last second step cannot go (409
// mfa_required); the password always stays, so a sign-in method remains.
func (s *authAPI) handleRemovePasskey(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r)
	if p == nil {
		return
	}
	id, ok := passkeyID(w, r)
	if !ok {
		return
	}
	var req ownProof
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	list, err := auth.ListPasskeys(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	found := false
	for _, pk := range list {
		found = found || pk.ID == id
	}
	if !found {
		writeError(w, http.StatusNotFound, "not_found", "No such passkey.")
		return
	}
	st, err := auth.LoadMFAState(r.Context(), s.db, p.User.ID)
	set, serr := auth.LoadSettings(r.Context(), s.db)
	if err != nil || serr != nil {
		writeInternal(w, r, fmt.Errorf("%w; %w", err, serr))
		return
	}
	after := st
	after.Passkeys--
	if s.mfaEnforcedEffective(r.Context(), set) && !s.otherMethodLeft(r.Context(), p.User, after, "") {
		writeError(w, http.StatusConflict, "mfa_required", "Two-step sign-in is required here: set up an authenticator or email codes before you remove your last passkey.")
		return
	}
	if !s.confirmOwn(w, r, p, req, true) {
		return
	}
	switch err := auth.RemovePasskey(r.Context(), s.db, p.User.ID, id); {
	case errors.Is(err, auth.ErrPasskeyNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such passkey.")
	case err != nil:
		writeInternal(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// handlePasskeyConfirmBegin serves POST /api/account/passkeys/confirm/begin
// {}: the options of a confirmation with one of the caller's passkeys.
func (s *authAPI) handlePasskeyConfirmBegin(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r, restrictionTerms) // a person held at the terms may still delete the account
	if p == nil {
		return
	}
	rp, ok := s.rp(w, r)
	if !ok {
		return
	}
	pu, err := s.loadPasskeyUser(r.Context(), p.User, false)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if len(pu.creds) == 0 {
		writeError(w, http.StatusConflict, "method_unavailable", "You have no passkey to confirm with.")
		return
	}
	assertion, data, err := rp.wa.BeginLogin(pu, webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	s.beginAnswer(w, r, passkeyCeremony{kind: ceremonyConfirm, userID: p.User.ID, sessionID: p.SessionID, data: *data}, assertion.Response)
}

// handlePasskeyConfirmFinish serves POST /api/account/passkeys/confirm/finish
// {ceremony, credential}: a verified assertion becomes a confirmation
// (single use, five minutes, this session only) that a sensitive action
// takes as passkeyConfirmation in place of the password and code. Wrong
// assertions spend the re-authentication budget.
func (s *authAPI) handlePasskeyConfirmFinish(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r, restrictionTerms) // a person held at the terms may still delete the account
	if p == nil {
		return
	}
	var req struct {
		Ceremony   string          `json:"ceremony"`
		Credential json.RawMessage `json:"credential"`
	}
	if !decodeBody(w, r, &req, maxPasskeyBody, true) {
		return
	}
	pc, ok := s.ceremonies.take(s.now(), req.Ceremony, ceremonyConfirm)
	if !ok || pc.userID != p.User.ID || pc.sessionID != p.SessionID {
		writePasskeyExpired(w)
		return
	}
	rp, ok := s.rp(w, r)
	if !ok {
		return
	}
	refund, ok := s.reauth(w, p.User.ID)
	if !ok {
		return
	}
	pu, err := s.loadPasskeyUser(r.Context(), p.User, false)
	if err != nil {
		refund()
		writeInternal(w, r, err)
		return
	}
	if err := s.verifyAssertion(r.Context(), rp, pu, p.User.ID, pc, req.Credential); err != nil {
		if errors.Is(err, errPasskeyRejected) {
			writeError(w, http.StatusForbidden, "passkey_rejected", "The passkey could not be verified. Try again.")
		} else {
			refund()
			writeInternal(w, r, err)
		}
		return
	}
	refund()
	token, err := s.ceremonies.put(s.now(), passkeyCeremony{kind: ceremonyConfirmed, userID: p.User.ID, sessionID: p.SessionID})
	if errors.Is(err, errCeremoniesFull) {
		writeBusy(w)
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"confirmation": token, "expiresAt": s.now().Add(passkeyCeremonyTTL).UTC().Format(time.RFC3339)})
}

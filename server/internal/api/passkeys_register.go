package api

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
	"github.com/go-webauthn/webauthn/webauthn"

	"qinqin/internal/auth"
)

// Registering a passkey on the caller's account (#156).

// handlePasskeyRegisterBegin serves POST /api/account/passkeys/register/begin
// {name, password?, code?, passkeyConfirmation?}: re-authentication (the
// password plus the account's second step, or a passkey confirmation), then
// the creation options. Only the session that began may finish.
func (s *authAPI) handlePasskeyRegisterBegin(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r)
	if p == nil {
		return
	}
	var req struct {
		Name string `json:"name"`
		ownProof
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	name, err := auth.CleanPasskeyName(req.Name)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "invalid_passkey_name", "Give the passkey a name of 1 to 64 characters.")
		return
	}
	rp, ok := s.rp(w, r)
	if !ok {
		return
	}
	if n, err := auth.CountPasskeys(r.Context(), s.db, p.User.ID); err != nil {
		writeInternal(w, r, err)
		return
	} else if n >= auth.MaxPasskeys {
		writeError(w, http.StatusConflict, "passkey_limit", "You already have 20 passkeys. Remove one first.")
		return
	}
	if !s.confirmOwn(w, r, p, req.ownProof, true) {
		return
	}
	pu, err := s.loadPasskeyUser(r.Context(), p.User, true)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	creation, data, err := rp.wa.BeginRegistration(pu,
		webauthn.WithExclusions(webauthn.Credentials(pu.creds).CredentialDescriptors()),
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation),
		webauthn.WithCredentialParameters(passkeyCredentialParameters()))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	s.beginAnswer(w, r, passkeyCeremony{kind: ceremonyRegister, userID: p.User.ID, sessionID: p.SessionID, name: name, data: *data}, creation.Response)
}

// handlePasskeyRegisterFinish serves POST /api/account/passkeys/register/finish
// {ceremony, credential}: verifies the attestation (challenge, origin, RP ID,
// user verification; attestation "none" is accepted) and stores the public
// key. 201 {passkey, recoveryCodes?} (the codes only with the account's
// first second step).
func (s *authAPI) handlePasskeyRegisterFinish(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r)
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
	pc, ok := s.ceremonies.take(s.now(), req.Ceremony, ceremonyRegister)
	if !ok || pc.userID != p.User.ID || pc.sessionID != p.SessionID {
		writePasskeyExpired(w)
		return
	}
	rp, ok := s.rp(w, r)
	if !ok {
		return
	}
	reject := func() {
		writeError(w, http.StatusForbidden, "passkey_rejected", "The passkey could not be verified. Try again; your device must ask for your PIN, fingerprint or face.")
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(req.Credential)
	if err != nil {
		reject()
		return
	}
	pu, err := s.loadPasskeyUser(r.Context(), p.User, true)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	cred, err := rp.wa.CreateCredential(pu, pc.data, parsed)
	if err != nil || !cred.Flags.UserVerified || !parsed.Response.AttestationObject.AuthData.Flags.HasUserVerified() {
		reject()
		return
	}
	pk, codes, err := auth.AddPasskey(r.Context(), s.db, p.User.ID, pc.name, *cred, s.now())
	switch {
	case errors.Is(err, auth.ErrPasskeyExists):
		writeError(w, http.StatusConflict, "passkey_exists", "This passkey is already registered.")
		return
	case errors.Is(err, auth.ErrPasskeyLimit):
		writeError(w, http.StatusConflict, "passkey_limit", "You already have 20 passkeys. Remove one first.")
		return
	case err != nil:
		writeInternal(w, r, err)
		return
	}
	body := map[string]any{"passkey": pk}
	if codes != nil {
		body["recoveryCodes"] = codes
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, body)
}

// passkeyCredentialParameters lists ML-DSA-44 and ML-DSA-65 first, so an
// authenticator that has one makes a post-quantum passkey, then the
// library's default list unchanged (ES256 first), so every authenticator
// that registered before still does (#423). ML-DSA-87 is left out: its
// public key (2,592 bytes) is over the passkeys table's 2,048-byte bound,
// so a device that picked it could never register.
func passkeyCredentialParameters() []protocol.CredentialParameter {
	pq := []protocol.CredentialParameter{}
	for _, p := range webauthn.CredentialParametersPQCRecommendedL3() {
		switch p.Algorithm {
		case webauthncose.AlgMLDSA44, webauthncose.AlgMLDSA65:
			pq = append(pq, p)
		}
	}
	return append(pq, webauthn.CredentialParametersDefault()...)
}

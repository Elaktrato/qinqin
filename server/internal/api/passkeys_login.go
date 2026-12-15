package api

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"qinqin/internal/auth"
)

// Signing in with a passkey (#156): the username-less sign-in and the passkey as the second step of a password
// sign-in.

// handlePasskeyLoginBegin serves POST /api/auth/passkey/begin {}: the
// options of a username-less sign-in (also used for the browser's autofill
// of passkeys, the conditional UI). Public; the passkey-begin bucket.
func (s *authAPI) handlePasskeyLoginBegin(w http.ResponseWriter, r *http.Request) {
	// Its own per-client bucket: the sign-in page asks for options on every
	// visit (the browser's autofill), which must not use up the password
	// sign-in's client bucket. Nothing is verified here; finish spends the
	// sign-in buckets.
	client := anonCeremonyClientKey(s.clientIP(r))
	if ok, retry := s.authLimiter("passkey-begin").Allow(client); !ok {
		s.logThrottled("passkey-begin")
		writeRateLimited(w, retry)
		return
	}
	rp, ok := s.rp(w, r)
	if !ok {
		return
	}
	assertion, data, err := rp.wa.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	s.beginAnswer(w, r, passkeyCeremony{kind: ceremonyLogin, client: client, data: *data}, assertion.Response)
}

// handlePasskeyLoginFinish serves POST /api/auth/passkey/finish {ceremony,
// credential, deviceName?}: a verified passkey is a complete sign-in (two
// factors), answered like a password sign-in that needed no second step.
// The client bucket, then the account bucket of the passkey's user (the
// password sign-in's L3), refunded on success.
func (s *authAPI) handlePasskeyLoginFinish(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.clientTake(w, r, "sign-in attempts"); !ok {
		return
	}
	var req struct {
		Ceremony   string          `json:"ceremony"`
		Credential json.RawMessage `json:"credential"`
		DeviceName string          `json:"deviceName"`
	}
	if !decodeBody(w, r, &req, maxPasskeyBody, true) {
		return
	}
	pc, ok := s.ceremonies.take(s.now(), req.Ceremony, ceremonyLogin)
	if !ok {
		writePasskeyExpired(w)
		return
	}
	rp, ok := s.rp(w, r)
	if !ok {
		return
	}
	reject := func() {
		writeError(w, http.StatusUnauthorized, "passkey_invalid", "That passkey was not accepted. Try again or sign in with your password.")
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(req.Credential)
	if err != nil {
		reject()
		return
	}
	uid, err := auth.UserByPasskeyHandle(r.Context(), s.db, parsed.Response.UserHandle)
	if errors.Is(err, auth.ErrPasskeyNotFound) {
		reject()
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	u, err := auth.LoadUser(r.Context(), s.db, uid)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	l := s.limits
	account := l.keyer.Key("account", u.Username)
	if ok, retry := l.account.Take(account, s.now()); !ok {
		s.logThrottled("account")
		writeRateLimited(w, retry)
		return
	}
	pu, err := s.loadPasskeyUser(r.Context(), u, false)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if err := s.verifyAssertion(r.Context(), rp, pu, u.ID, pc, req.Credential); err != nil {
		if errors.Is(err, errPasskeyRejected) {
			reject()
		} else {
			writeInternal(w, r, err)
		}
		return
	}
	l.account.Refund(account, s.now())
	if disabled, err := auth.Disabled(r.Context(), s.db, u.ID); err != nil {
		writeInternal(w, r, err)
		return
	} else if disabled {
		writeError(w, http.StatusForbidden, "account_disabled", "This account has been disabled. Ask an administrator.")
		return
	}
	device := req.DeviceName
	if device == "" {
		device = auth.DeviceLabel(r.UserAgent())
	}
	token, err := s.newSession(r.Context(), u, auth.LoginOptions{Device: device})
	if errors.Is(err, errMaintenance) {
		s.writeSignInMaintenance(w, r)
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	s.respondSignIn(w, r, u, signInPlan{}, token, device, factorPasskey)
}

// handleLoginMFAPasskeyBegin serves POST /api/auth/login/mfa/passkey/begin
// {challenge}: the options of the second step with a passkey, limited to the
// challenge user's passkeys.
func (s *authAPI) handleLoginMFAPasskeyBegin(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.clientTake(w, r, "attempts"); !ok {
		return
	}
	var req struct {
		Challenge string `json:"challenge"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	ch, u, ok := s.mfaChallenge(w, r, req.Challenge)
	if !ok {
		return
	}
	if !ch.HasMethod("passkey") {
		writeError(w, http.StatusConflict, "method_unavailable", "That method is not available for this sign-in.")
		return
	}
	rp, ok := s.rp(w, r)
	if !ok {
		return
	}
	pu, err := s.loadPasskeyUser(r.Context(), u, false)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if len(pu.creds) == 0 {
		writeError(w, http.StatusConflict, "method_unavailable", "That method is not available for this sign-in.")
		return
	}
	assertion, data, err := rp.wa.BeginLogin(pu, webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	s.beginAnswer(w, r, passkeyCeremony{kind: ceremonyMFA, userID: u.ID, challengeID: ch.ID, data: *data}, assertion.Response)
}

// handleLoginMFAPasskeyFinish serves POST /api/auth/login/mfa/passkey/finish
// {challenge, ceremony, credential}: the second step answered with a
// passkey. It spends one of the challenge's five attempts and the per-user
// code budget like a code; success creates the session.
func (s *authAPI) handleLoginMFAPasskeyFinish(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.clientTake(w, r, "attempts"); !ok {
		return
	}
	var req struct {
		Challenge  string          `json:"challenge"`
		Ceremony   string          `json:"ceremony"`
		Credential json.RawMessage `json:"credential"`
	}
	if !decodeBody(w, r, &req, maxPasskeyBody, true) {
		return
	}
	ch, u, ok := s.mfaChallenge(w, r, req.Challenge)
	if !ok {
		return
	}
	if !ch.HasMethod("passkey") {
		writeError(w, http.StatusConflict, "method_unavailable", "That method is not available for this sign-in.")
		return
	}
	pc, ok := s.ceremonies.take(s.now(), req.Ceremony, ceremonyMFA)
	if !ok || pc.challengeID != ch.ID || pc.userID != u.ID {
		writePasskeyExpired(w)
		return
	}
	rp, ok := s.rp(w, r)
	if !ok {
		return
	}
	refund, ok := s.codeBudget(w, u.ID)
	if !ok {
		return
	}
	spent, err := auth.SpendAttempt(r.Context(), s.db, req.Challenge, auth.ChallengeMFA)
	if err != nil {
		if !writeCodeError(w, err, false) {
			writeInternal(w, r, err)
		}
		return
	}
	pu, err := s.loadPasskeyUser(r.Context(), u, false)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if err := s.verifyAssertion(r.Context(), rp, pu, u.ID, pc, req.Credential); err != nil {
		if !errors.Is(err, errPasskeyRejected) {
			writeInternal(w, r, err)
			return
		}
		if spent.Attempts >= auth.MaxAttempts {
			if err := auth.ExhaustIfSpent(r.Context(), s.db, spent); err != nil {
				log.Printf("api: mark a spent sign-in challenge: %v", err)
			}
			writeCodeError(w, auth.ErrChallengeInvalid, false)
			return
		}
		writeError(w, http.StatusUnauthorized, "passkey_invalid", "That passkey was not accepted. Try again or use another method.", map[string]any{"attemptsLeft": spent.AttemptsLeft()})
		return
	}
	refund()
	if err := auth.DeleteChallenge(r.Context(), s.db, spent.ID); err != nil {
		writeInternal(w, r, err)
		return
	}
	token, err := s.newSession(r.Context(), u, auth.LoginOptions{Device: ch.Device})
	if errors.Is(err, errMaintenance) {
		s.writeSignInMaintenance(w, r)
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	s.respondSignIn(w, r, u, signInPlan{}, token, ch.Device, factorPassword)
}

package api

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"qinqin/internal/auth"
	"qinqin/internal/model"
)

// Passkeys (#156, docs/contracts/auth/passkeys.json). The relying party is
// the one public address (QINQIN_PUBLIC_URL, else Admin → Email's public
// address): its host is the RP ID and the address itself the only origin.
// Every ceremony requires user verification, so a passkey proves two
// factors. Challenges live in server memory for five minutes and are used
// once. Nothing here logs a challenge, a credential id or a library error's
// developer detail (which can quote both).

// Ceremony kinds.
const (
	ceremonyRegister  = "register"
	ceremonyLogin     = "login"
	ceremonyMFA       = "mfa"
	ceremonyConfirm   = "confirm"
	ceremonyConfirmed = "confirmed" // a finished confirmation, spent by a sensitive action
)

const (
	passkeyCeremonyTTL = 5 * time.Minute
	maxCeremonies      = 10000 // ceremonies bound to an account
	// Anonymous ceremonies (a username-less sign-in) have their own pool
	// (#330 review accounts-2): at most maxAnonPerClient per client
	// (anonCeremonyClientKey) and maxAnonCeremonies in all; a new one
	// replaces the client's (or, when the pool is full, everyone's) oldest
	// instead of being refused, and never displaces an account's ceremony.
	maxAnonCeremonies = 2000
	maxAnonPerClient  = 8
	// An account keeps at most this many open ceremonies and confirmations;
	// a new one replaces its oldest.
	maxCeremoniesPerUser = 16
	maxPasskeyBody       = 16 << 10
	passkeyRPName        = "qinqin"
)

// passkeyCeremony is one ceremony in flight (or a finished confirmation).
type passkeyCeremony struct {
	kind        string
	userID      int64  // 0 for a username-less sign-in
	client      string // a username-less sign-in: anonCeremonyClientKey of the caller
	sessionID   int64  // register, confirm, confirmed: the session that began it
	challengeID int64  // mfa: the second-step challenge it answers
	name        string
	data        webauthn.SessionData
	expires     time.Time
}

// ceremonyStore keeps ceremonies by the SHA-256 of their handle.
type ceremonyStore struct {
	mu sync.Mutex
	m  map[string]passkeyCeremony
}

var errCeremoniesFull = errors.New("too many passkey ceremonies")

func ceremonyKey(token string) string {
	sum := sha256.Sum256([]byte("qinqin passkey ceremony|" + token))
	return hex.EncodeToString(sum[:])
}

func (c *ceremonyStore) put(at time.Time, pc passkeyCeremony) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.m == nil {
		c.m = map[string]passkeyCeremony{}
	}
	var anon, bound, mine int
	var oldestAnon, oldestMine string
	var oldestAnonAt, oldestMineAt time.Time
	for k, v := range c.m {
		if !v.expires.After(at) {
			delete(c.m, k)
			continue
		}
		same := false
		if v.userID == 0 {
			anon++
			if oldestAnon == "" || v.expires.Before(oldestAnonAt) {
				oldestAnon, oldestAnonAt = k, v.expires
			}
			same = pc.userID == 0 && v.client == pc.client
		} else {
			bound++
			same = v.userID == pc.userID
		}
		if same {
			mine++
			if oldestMine == "" || v.expires.Before(oldestMineAt) {
				oldestMine, oldestMineAt = k, v.expires
			}
		}
	}
	switch {
	case pc.userID == 0 && mine >= maxAnonPerClient:
		delete(c.m, oldestMine)
	case pc.userID == 0 && anon >= maxAnonCeremonies:
		delete(c.m, oldestAnon)
	case pc.userID != 0 && mine >= maxCeremoniesPerUser:
		delete(c.m, oldestMine)
	case pc.userID != 0 && bound >= maxCeremonies:
		return "", errCeremoniesFull
	}
	token := auth.NewOpaqueToken()
	pc.expires = at.Add(passkeyCeremonyTTL)
	c.m[ceremonyKey(token)] = pc
	return token, nil
}

// take removes and returns the live ceremony of kind behind token; a
// ceremony of another kind is left alone.
func (c *ceremonyStore) take(at time.Time, token, kind string) (passkeyCeremony, bool) {
	if token == "" || len(token) > 256 {
		return passkeyCeremony{}, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	k := ceremonyKey(token)
	pc, ok := c.m[k]
	if !ok || pc.kind != kind {
		return passkeyCeremony{}, false
	}
	delete(c.m, k)
	if !pc.expires.After(at) {
		return passkeyCeremony{}, false
	}
	return pc, true
}

// dropUser forgets every ceremony and confirmation of a user (an
// administrator's reset, the account's deletion).
func (c *ceremonyStore) dropUser(userID int64) { c.dropUserExcept(userID, 0) }

// dropUserExcept forgets the user's ceremonies and confirmations but those
// of the session a revocation spares (0: none); it is the credential
// revocation hook (auth.WithRevokeHook).
func (c *ceremonyStore) dropUserExcept(userID, exceptSessionID int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range c.m {
		if v.userID == userID && (exceptSessionID == 0 || v.sessionID != exceptSessionID) {
			delete(c.m, k)
		}
	}
}

// passkeyRP is the relying party of the current public address.
type passkeyRP struct {
	wa     *webauthn.WebAuthn
	origin string
}

// passkeyAddress is the public address passkeys are bound to: the
// QINQIN_PUBLIC_URL of the start, else the mail settings' public address.
func (s *server) passkeyAddress(ctx context.Context) string {
	if s.publicURL != "" {
		return s.publicURL
	}
	if s.mail != nil {
		return s.mail.PublicURL(ctx)
	}
	return ""
}

// passkeyOrigin checks an address for passkeys: https with a domain name,
// or http(s)://localhost. It returns the origin and the RP ID, or a reason.
func passkeyOrigin(address string) (origin, rpID, reason string) {
	if address == "" {
		return "", "", "no_public_url"
	}
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" {
		return "", "", "no_public_url"
	}
	host := strings.ToLower(u.Hostname())
	switch {
	case host == "localhost":
	case net.ParseIP(host) != nil:
		return "", "", "ip_address"
	case u.Scheme != "https":
		return "", "", "not_https"
	case !strings.Contains(host, "."):
		return "", "", "not_a_domain"
	}
	return u.Scheme + "://" + strings.ToLower(u.Host), host, ""
}

// rp builds the relying party, or answers 409 passkeys_unavailable.
func (s *server) rp(w http.ResponseWriter, r *http.Request) (passkeyRP, bool) {
	origin, rpID, reason := passkeyOrigin(s.passkeyAddress(r.Context()))
	if reason != "" {
		writeError(w, http.StatusConflict, "passkeys_unavailable", "Passkeys need the server's public HTTPS address (QINQIN_PUBLIC_URL or the public address in the email settings).", map[string]any{"reason": reason})
		return passkeyRP{}, false
	}
	// A browser on another address could never finish the ceremony: say so.
	if got := r.Header.Get("Origin"); got != "" && !strings.EqualFold(got, origin) {
		writeError(w, http.StatusConflict, "passkey_origin_mismatch", "Passkeys work only at "+origin+". Open qinqin at that address to use them.", map[string]any{"origin": origin})
		return passkeyRP{}, false
	}
	uvRequired := protocol.VerificationRequired
	yes := true
	wa, err := webauthn.New(&webauthn.Config{
		RPID:                  rpID,
		RPDisplayName:         passkeyRPName,
		RPOrigins:             []string{origin},
		AttestationPreference: protocol.PreferNoAttestation,
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			RequireResidentKey: &yes,
			ResidentKey:        protocol.ResidentKeyRequirementRequired,
			UserVerification:   uvRequired,
		},
		Timeouts: webauthn.TimeoutsConfig{
			Login:        webauthn.TimeoutConfig{Enforce: true, Timeout: passkeyCeremonyTTL, TimeoutUVD: passkeyCeremonyTTL},
			Registration: webauthn.TimeoutConfig{Enforce: true, Timeout: passkeyCeremonyTTL, TimeoutUVD: passkeyCeremonyTTL},
		},
	})
	if err != nil {
		writeInternal(w, r)
		return passkeyRP{}, false
	}
	return passkeyRP{wa: wa, origin: origin}, true
}

// passkeysAvailable is the /api/auth/options switch.
func (s *server) passkeysAvailable(ctx context.Context) bool {
	_, _, reason := passkeyOrigin(s.passkeyAddress(ctx))
	return reason == ""
}

// passkeyUser adapts a user to the library.
type passkeyUser struct {
	handle []byte
	name   string
	creds  []webauthn.Credential
}

func (u *passkeyUser) WebAuthnID() []byte                         { return u.handle }
func (u *passkeyUser) WebAuthnName() string                       { return u.name }
func (u *passkeyUser) WebAuthnDisplayName() string                { return u.name }
func (u *passkeyUser) WebAuthnCredentials() []webauthn.Credential { return u.creds }

func (s *server) loadPasskeyUser(ctx context.Context, u model.User, create bool) (*passkeyUser, error) {
	h, err := auth.PasskeyHandle(ctx, s.db, u.ID, create)
	if err != nil {
		return nil, err
	}
	creds, err := auth.PasskeyCredentials(ctx, s.db, u.ID)
	if err != nil {
		return nil, err
	}
	return &passkeyUser{handle: h, name: u.Username, creds: creds}, nil
}

// readPasskeyBody reads a ceremony body (16 KiB: an attestation can be
// larger than the 4 KiB of the other account bodies).
func readPasskeyBody(w http.ResponseWriter, r *http.Request, v any) bool {
	body, err := readBodyErr(w, r, maxPasskeyBody)
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "too_large", "Request body too large.")
		} else {
			writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
		}
		return false
	}
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(v); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
		return false
	}
	return true
}

// beginAnswer writes a ceremony's options.
func (s *server) beginAnswer(w http.ResponseWriter, r *http.Request, pc passkeyCeremony, options any) {
	token, err := s.ceremonies.put(s.now(), pc)
	if errors.Is(err, errCeremoniesFull) {
		writeBusy(w)
		return
	}
	if err != nil {
		writeInternal(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"ceremony": token, "publicKey": options,
		"expiresAt": s.now().Add(passkeyCeremonyTTL).UTC().Format(time.RFC3339)})
}

func writePasskeyExpired(w http.ResponseWriter) {
	writeError(w, http.StatusConflict, "passkey_expired", "This passkey request has expired. Start again.")
}

// verifyAssertion checks an assertion against the user's passkeys and the
// ceremony: challenge, origin, RP ID, signature, user presence and
// verification (the library), the UV flag again, and the counter (a cloned
// authenticator is refused and audited). It records the use.
func (s *server) verifyAssertion(ctx context.Context, rp passkeyRP, pu *passkeyUser, userID int64, pc passkeyCeremony, raw json.RawMessage) error {
	parsed, err := protocol.ParseCredentialRequestResponseBytes(raw)
	if err != nil {
		return errPasskeyRejected
	}
	var cred *webauthn.Credential
	if len(pc.data.UserID) == 0 {
		// A username-less sign-in: the user handle in the assertion must be
		// the one the caller already resolved.
		_, cred, err = rp.wa.ValidatePasskeyLogin(func(_, handle []byte) (webauthn.User, error) {
			if !bytes.Equal(handle, pu.handle) {
				return nil, errPasskeyRejected
			}
			return pu, nil
		}, pc.data, parsed)
	} else {
		cred, err = rp.wa.ValidateLogin(pu, pc.data, parsed)
	}
	if err != nil {
		return errPasskeyRejected
	}
	if !parsed.Response.AuthenticatorData.Flags.HasUserVerified() {
		return errPasskeyRejected
	}
	if cred.Authenticator.CloneWarning {
		if aerr := auth.Audit(ctx, s.db, auth.AuditEvent{Action: "passkey_clone_warning", ActorID: userID, TargetID: &userID}); aerr != nil {
			return aerr
		}
		return errPasskeyRejected
	}
	return auth.RecordPasskeyUse(ctx, s.db, userID, *cred, s.now())
}

var errPasskeyRejected = errors.New("passkey rejected")

// ── Sign-in ─────────────────────────────────────────────────────────────

// handlePasskeyLoginBegin serves POST /api/auth/passkey/begin {}: the
// options of a username-less sign-in (also used for the browser's autofill
// of passkeys, the conditional UI). Public; the passkey-begin bucket.
func (s *server) handlePasskeyLoginBegin(w http.ResponseWriter, r *http.Request) {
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
		writeInternal(w, r)
		return
	}
	s.beginAnswer(w, r, passkeyCeremony{kind: ceremonyLogin, client: client, data: *data}, assertion.Response)
}

// handlePasskeyLoginFinish serves POST /api/auth/passkey/finish {ceremony,
// credential, deviceName?}: a verified passkey is a complete sign-in (two
// factors), answered like a password sign-in that needed no second step.
// The client bucket, then the account bucket of the passkey's user (the
// password sign-in's L3), refunded on success.
func (s *server) handlePasskeyLoginFinish(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.clientTake(w, r, "sign-in attempts"); !ok {
		return
	}
	var req struct {
		Ceremony   string          `json:"ceremony"`
		Credential json.RawMessage `json:"credential"`
		DeviceName string          `json:"deviceName"`
	}
	if !readPasskeyBody(w, r, &req) {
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
		writeInternal(w, r)
		return
	}
	u, err := auth.LoadUser(r.Context(), s.db, uid)
	if err != nil {
		writeInternal(w, r)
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
		writeInternal(w, r)
		return
	}
	if err := s.verifyAssertion(r.Context(), rp, pu, u.ID, pc, req.Credential); err != nil {
		if errors.Is(err, errPasskeyRejected) {
			reject()
		} else {
			writeInternal(w, r)
		}
		return
	}
	l.account.Refund(account, s.now())
	if disabled, err := auth.Disabled(r.Context(), s.db, u.ID); err != nil {
		writeInternal(w, r)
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
		writeInternal(w, r)
		return
	}
	s.respondSignIn(w, r, u, signInPlan{}, token, device, factorPasskey)
}

// handleLoginMFAPasskeyBegin serves POST /api/auth/login/mfa/passkey/begin
// {challenge}: the options of the second step with a passkey, limited to the
// challenge user's passkeys.
func (s *server) handleLoginMFAPasskeyBegin(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.clientTake(w, r, "attempts"); !ok {
		return
	}
	var req struct {
		Challenge string `json:"challenge"`
	}
	if !readAccountBody(w, r, &req) {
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
		writeInternal(w, r)
		return
	}
	if len(pu.creds) == 0 {
		writeError(w, http.StatusConflict, "method_unavailable", "That method is not available for this sign-in.")
		return
	}
	assertion, data, err := rp.wa.BeginLogin(pu, webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		writeInternal(w, r)
		return
	}
	s.beginAnswer(w, r, passkeyCeremony{kind: ceremonyMFA, userID: u.ID, challengeID: ch.ID, data: *data}, assertion.Response)
}

// handleLoginMFAPasskeyFinish serves POST /api/auth/login/mfa/passkey/finish
// {challenge, ceremony, credential}: the second step answered with a
// passkey. It spends one of the challenge's five attempts and the per-user
// code budget like a code; success creates the session.
func (s *server) handleLoginMFAPasskeyFinish(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.clientTake(w, r, "attempts"); !ok {
		return
	}
	var req struct {
		Challenge  string          `json:"challenge"`
		Ceremony   string          `json:"ceremony"`
		Credential json.RawMessage `json:"credential"`
	}
	if !readPasskeyBody(w, r, &req) {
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
			writeInternal(w, r)
		}
		return
	}
	pu, err := s.loadPasskeyUser(r.Context(), u, false)
	if err != nil {
		writeInternal(w, r)
		return
	}
	if err := s.verifyAssertion(r.Context(), rp, pu, u.ID, pc, req.Credential); err != nil {
		if !errors.Is(err, errPasskeyRejected) {
			writeInternal(w, r)
			return
		}
		if spent.Attempts >= auth.MaxAttempts {
			auth.ExhaustIfSpent(r.Context(), s.db, spent)
			writeCodeError(w, auth.ErrChallengeInvalid, false)
			return
		}
		writeError(w, http.StatusUnauthorized, "passkey_invalid", "That passkey was not accepted. Try again or use another method.", map[string]any{"attemptsLeft": spent.AttemptsLeft()})
		return
	}
	refund()
	if err := auth.DeleteChallenge(r.Context(), s.db, spent.ID); err != nil {
		writeInternal(w, r)
		return
	}
	token, err := s.newSession(r.Context(), u, auth.LoginOptions{Device: ch.Device})
	if errors.Is(err, errMaintenance) {
		s.writeSignInMaintenance(w, r)
		return
	}
	if err != nil {
		writeInternal(w, r)
		return
	}
	s.respondSignIn(w, r, u, signInPlan{}, token, ch.Device, factorPassword)
}

// ── Own passkeys ────────────────────────────────────────────────────────

// requirePasskeyOwner is the full session of a person (never an access
// token, never a restricted session).
func (s *server) requirePasskeyOwner(w http.ResponseWriter, r *http.Request) *auth.Principal {
	return s.requireTokenManager(w, r)
}

// handleListPasskeys serves GET /api/account/passkeys: the caller's
// passkeys (never a credential id or key) and whether passkeys work here.
func (s *server) handleListPasskeys(w http.ResponseWriter, r *http.Request) {
	p := s.requirePasskeyOwner(w, r)
	if p == nil {
		return
	}
	list, err := auth.ListPasskeys(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r)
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

// handlePasskeyRegisterBegin serves POST /api/account/passkeys/register/begin
// {name, password?, code?, passkeyConfirmation?}: re-authentication (the
// password plus the account's second step, or a passkey confirmation), then
// the creation options. Only the session that began may finish.
func (s *server) handlePasskeyRegisterBegin(w http.ResponseWriter, r *http.Request) {
	p := s.requirePasskeyOwner(w, r)
	if p == nil {
		return
	}
	var req struct {
		Name string `json:"name"`
		ownProof
	}
	if !readAccountBody(w, r, &req) {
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
		writeInternal(w, r)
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
		writeInternal(w, r)
		return
	}
	creation, data, err := rp.wa.BeginRegistration(pu,
		webauthn.WithExclusions(webauthn.Credentials(pu.creds).CredentialDescriptors()),
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementRequired),
		webauthn.WithConveyancePreference(protocol.PreferNoAttestation))
	if err != nil {
		writeInternal(w, r)
		return
	}
	s.beginAnswer(w, r, passkeyCeremony{kind: ceremonyRegister, userID: p.User.ID, sessionID: p.SessionID, name: name, data: *data}, creation.Response)
}

// handlePasskeyRegisterFinish serves POST /api/account/passkeys/register/finish
// {ceremony, credential}: verifies the attestation (challenge, origin, RP ID,
// user verification; attestation "none" is accepted) and stores the public
// key. 201 {passkey, recoveryCodes?} (the codes only with the account's
// first second step).
func (s *server) handlePasskeyRegisterFinish(w http.ResponseWriter, r *http.Request) {
	p := s.requirePasskeyOwner(w, r)
	if p == nil {
		return
	}
	var req struct {
		Ceremony   string          `json:"ceremony"`
		Credential json.RawMessage `json:"credential"`
	}
	if !readPasskeyBody(w, r, &req) {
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
		writeInternal(w, r)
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
		writeInternal(w, r)
		return
	}
	body := map[string]any{"passkey": pk}
	if codes != nil {
		body["recoveryCodes"] = codes
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, body)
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
func (s *server) handleRenamePasskey(w http.ResponseWriter, r *http.Request) {
	p := s.requirePasskeyOwner(w, r)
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
	if !readAccountBody(w, r, &req) {
		return
	}
	switch err := auth.RenamePasskey(r.Context(), s.db, p.User.ID, id, req.Name); {
	case errors.Is(err, auth.ErrPasskeyName):
		writeError(w, http.StatusUnprocessableEntity, "invalid_passkey_name", "Give the passkey a name of 1 to 64 characters.")
	case errors.Is(err, auth.ErrPasskeyNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such passkey.")
	case err != nil:
		writeInternal(w, r)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// handleRemovePasskey serves DELETE /api/account/passkeys/{id} {password?,
// code?, passkeyConfirmation?}: own passkeys only, re-authenticated. Under
// enforced two-step sign-in the last second step cannot go (409
// mfa_required); the password always stays, so a sign-in method remains.
func (s *server) handleRemovePasskey(w http.ResponseWriter, r *http.Request) {
	p := s.requirePasskeyOwner(w, r)
	if p == nil {
		return
	}
	id, ok := passkeyID(w, r)
	if !ok {
		return
	}
	var req ownProof
	if !readAccountBody(w, r, &req) {
		return
	}
	list, err := auth.ListPasskeys(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r)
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
		writeInternal(w, r)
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
		writeInternal(w, r)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// handlePasskeyConfirmBegin serves POST /api/account/passkeys/confirm/begin
// {}: the options of a confirmation with one of the caller's passkeys.
func (s *server) handlePasskeyConfirmBegin(w http.ResponseWriter, r *http.Request) {
	p := s.requirePasskeyOwner(w, r)
	if p == nil {
		return
	}
	rp, ok := s.rp(w, r)
	if !ok {
		return
	}
	pu, err := s.loadPasskeyUser(r.Context(), p.User, false)
	if err != nil {
		writeInternal(w, r)
		return
	}
	if len(pu.creds) == 0 {
		writeError(w, http.StatusConflict, "method_unavailable", "You have no passkey to confirm with.")
		return
	}
	assertion, data, err := rp.wa.BeginLogin(pu, webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		writeInternal(w, r)
		return
	}
	s.beginAnswer(w, r, passkeyCeremony{kind: ceremonyConfirm, userID: p.User.ID, sessionID: p.SessionID, data: *data}, assertion.Response)
}

// handlePasskeyConfirmFinish serves POST /api/account/passkeys/confirm/finish
// {ceremony, credential}: a verified assertion becomes a confirmation
// (single use, five minutes, this session only) that a sensitive action
// takes as passkeyConfirmation in place of the password and code. Wrong
// assertions spend the re-authentication budget.
func (s *server) handlePasskeyConfirmFinish(w http.ResponseWriter, r *http.Request) {
	p := s.requirePasskeyOwner(w, r)
	if p == nil {
		return
	}
	var req struct {
		Ceremony   string          `json:"ceremony"`
		Credential json.RawMessage `json:"credential"`
	}
	if !readPasskeyBody(w, r, &req) {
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
		writeInternal(w, r)
		return
	}
	if err := s.verifyAssertion(r.Context(), rp, pu, p.User.ID, pc, req.Credential); err != nil {
		if errors.Is(err, errPasskeyRejected) {
			writeError(w, http.StatusForbidden, "passkey_rejected", "The passkey could not be verified. Try again.")
		} else {
			refund()
			writeInternal(w, r)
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
		writeInternal(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"confirmation": token, "expiresAt": s.now().Add(passkeyCeremonyTTL).UTC().Format(time.RFC3339)})
}

// ── Re-authentication of sensitive changes ──────────────────────────────

// ownProof is what a sensitive change to the caller's own account carries:
// the password (+ code), or a passkey confirmation.
type ownProof struct {
	Password            string `json:"password"`
	Code                string `json:"code"`
	PasskeyConfirmation string `json:"passkeyConfirmation"`
	// ProviderConfirmation is a fresh sign-in at a linked provider (#337):
	// it stands in for the password, and for the code too only when the
	// provider is trusted for two-step sign-in.
	ProviderConfirmation string `json:"providerConfirmation"`
}

// takePasskeyConfirmation spends a confirmation of this user and session;
// false: 403 confirmation_invalid written.
func (s *server) takePasskeyConfirmation(w http.ResponseWriter, p *auth.Principal, token string) bool {
	pc, ok := s.ceremonies.take(s.now(), token, ceremonyConfirmed)
	if !ok || pc.userID != p.User.ID || pc.sessionID != p.SessionID {
		writeError(w, http.StatusForbidden, "confirmation_invalid", "The passkey confirmation has expired or was already used. Confirm again.")
		return false
	}
	return true
}

// confirmOwn re-authenticates a sensitive change: a passkey confirmation
// alone (a passkey with user verification is two factors), or the password
// and, when second is set, the account's second step: an authenticator or
// recovery code, or a recovery code for an account whose second step is a
// passkey. False: a response was written.
func (s *server) confirmOwn(w http.ResponseWriter, r *http.Request, p *auth.Principal, proof ownProof, second bool) bool {
	if proof.PasskeyConfirmation != "" {
		return s.takePasskeyConfirmation(w, p, proof.PasskeyConfirmation)
	}
	if proof.ProviderConfirmation != "" {
		twoFactor, ok := s.takeProviderConfirmation(w, p, proof.ProviderConfirmation)
		if !ok {
			return false
		}
		return !second || twoFactor || s.ownSecondStep(w, r, p.User.ID, proof.Code)
	}
	if !s.verifyOwnPassword(w, r, p.User.ID, proof.Password) {
		return false
	}
	if !second {
		return true
	}
	return s.ownSecondStep(w, r, p.User.ID, proof.Code)
}

// ownSecondStep checks the second step of an account that has one (the
// authenticator, or a recovery code when it has only passkeys). True for an
// account without a second step.
func (s *server) ownSecondStep(w http.ResponseWriter, r *http.Request, userID int64, code string) bool {
	st, err := auth.LoadMFAState(r.Context(), s.db, userID)
	if err != nil {
		writeInternal(w, r)
		return false
	}
	switch {
	case st.TOTP:
		return s.secondFactorOK(w, r, userID, code)
	case st.Passkeys > 0:
		refund, ok := s.codeBudget(w, userID)
		if !ok {
			return false
		}
		if err := auth.UseRecoveryCode(r.Context(), s.db, userID, code); err != nil {
			if errors.Is(err, auth.ErrRecoveryInvalid) {
				writeError(w, http.StatusForbidden, "code_invalid", "That code is not right.")
			} else {
				writeInternal(w, r)
			}
			return false
		}
		refund()
	}
	return true
}

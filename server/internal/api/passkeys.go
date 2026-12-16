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
	"regexp"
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
	// A registration carries the public key two or three times over (the
	// attestation object, authenticatorData, publicKey) and may carry a
	// self-attestation signature: with ML-DSA-87 (2,602-byte key, 4,627-byte
	// signature) and a long credential id that passes 16 KiB (#423).
	maxPasskeyRegisterBody = 64 << 10
	passkeyRPName          = "qinqin"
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
func (s *authAPI) passkeyAddress(ctx context.Context) string {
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
func (s *authAPI) rp(w http.ResponseWriter, r *http.Request) (passkeyRP, bool) {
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
		writeInternal(w, r, err)
		return passkeyRP{}, false
	}
	return passkeyRP{wa: wa, origin: origin}, true
}

// passkeysAvailable is the /api/auth/options switch.
func (s *authAPI) passkeysAvailable(ctx context.Context) bool {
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

func (s *authAPI) loadPasskeyUser(ctx context.Context, u model.User, create bool) (*passkeyUser, error) {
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

// beginAnswer writes a ceremony's options.
func (s *authAPI) beginAnswer(w http.ResponseWriter, r *http.Request, pc passkeyCeremony, options any) {
	token, err := s.ceremonies.put(s.now(), pc)
	if errors.Is(err, errCeremoniesFull) {
		writeBusy(w)
		return
	}
	if err != nil {
		writeInternal(w, r, err)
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
func (s *authAPI) verifyAssertion(ctx context.Context, rp passkeyRP, pu *passkeyUser, userID int64, pc passkeyCeremony, raw json.RawMessage) error {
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
	pc, ok := s.authArea.ceremonies.take(s.now(), token, ceremonyConfirmed)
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
func (s *authAPI) confirmOwn(w http.ResponseWriter, r *http.Request, p *auth.Principal, proof ownProof, second bool) bool {
	if proof.PasskeyConfirmation != "" {
		return s.takePasskeyConfirmation(w, p, proof.PasskeyConfirmation)
	}
	if proof.ProviderConfirmation != "" {
		twoFactor, ok := s.takeProviderConfirmation(w, p, proof.ProviderConfirmation)
		if !ok {
			return false
		}
		return !second || twoFactor || s.ownSecondStep(w, r, p.User, proof.Code)
	}
	if !s.verifyOwnPassword(w, r, p.User.ID, proof.Password) {
		return false
	}
	if !second {
		return true
	}
	return s.ownSecondStep(w, r, p.User, proof.Code)
}

// ownSecondStep checks the second step of an account that has one: the
// authenticator, a recovery code when it has only passkeys, or a code mailed
// by POST /api/account/confirm/code (or a recovery code) when its sign-in
// asks for an emailed code (#424). True for an account without a second step.
func (s *authAPI) ownSecondStep(w http.ResponseWriter, r *http.Request, u model.User, code string) bool {
	userID := u.ID
	st, err := auth.LoadMFAState(r.Context(), s.db, userID)
	if err != nil {
		writeInternal(w, r, err)
		return false
	}
	switch {
	case st.TOTP:
		return s.secondFactorOK(w, r, userID, code)
	case st.Passkeys > 0:
		return s.ownRecoveryCode(w, r, userID, code)
	}
	emailed, err := s.emailSecondStep(r.Context(), u, st)
	if err != nil {
		writeInternal(w, r, err)
		return false
	}
	if !emailed {
		// An account whose second step would be email while mail does not
		// work cannot sign in (planSignIn's mail outage), and its changes
		// wait too: never the password alone. (It holds no recovery codes:
		// they go with the last authenticator or passkey.)
		outage, err := s.emailStepWithoutMail(r.Context(), u, st)
		if err != nil {
			writeInternal(w, r, err)
			return false
		}
		if !outage {
			return true
		}
		s.writeMailOutage(w)
		return false
	}
	if !emailedCodeShape.MatchString(code) {
		if code == "" {
			writeError(w, http.StatusForbidden, "code_required", "Confirm with the code we email you.")
			return false
		}
		return s.ownRecoveryCode(w, r, userID, code)
	}
	refund, ok := s.codeBudget(w, userID)
	if !ok {
		return false
	}
	if _, err := auth.VerifyUserCode(r.Context(), s.db, userID, auth.ChallengeReauth, code); err != nil {
		if !writeCodeError(w, err, true) {
			writeInternal(w, r, err)
		}
		return false
	}
	refund()
	return true
}

// emailedCodeShape is a mailed one-time code; anything else is read as a
// recovery code.
var emailedCodeShape = regexp.MustCompile(`^[0-9]{6}$`)

// emailSecondStep reports whether u's password sign-in asks for an emailed
// code (planSignIn): no authenticator and no passkey, and the email method on
// or two-step sign-in enforced, with an address mail can reach.
func (s *authAPI) emailSecondStep(ctx context.Context, u model.User, st auth.MFAState) (bool, error) {
	if st.SecondStep() {
		return false, nil
	}
	set, err := auth.LoadSettings(ctx, s.db)
	if err != nil {
		return false, err
	}
	return s.emailMethodUsable(ctx, u, set) && (st.Email || s.mfaEnforcedEffective(ctx, set)), nil
}

// emailStepWithoutMail reports whether u would have an emailed second step
// if mail worked, and mail does not (planSignIn's dependent && !usable).
func (s *authAPI) emailStepWithoutMail(ctx context.Context, u model.User, st auth.MFAState) (bool, error) {
	if st.SecondStep() {
		return false, nil
	}
	set, err := auth.LoadSettings(ctx, s.db)
	if err != nil {
		return false, err
	}
	addr := u.Email != nil && u.EmailVerified && set.EmailPolicy != "off"
	dependent := st.Email || (set.MFAEnforced && addr)
	return dependent && !s.emailMethodUsable(ctx, u, set), nil
}

// ownRecoveryCode spends one of the user's recovery codes; false: a response
// was written.
func (s *authAPI) ownRecoveryCode(w http.ResponseWriter, r *http.Request, userID int64, code string) bool {
	refund, ok := s.codeBudget(w, userID)
	if !ok {
		return false
	}
	if err := auth.UseRecoveryCode(r.Context(), s.db, userID, code); err != nil {
		if errors.Is(err, auth.ErrRecoveryInvalid) {
			writeError(w, http.StatusForbidden, "code_invalid", "That code is not right.")
		} else {
			writeInternal(w, r, err)
		}
		return false
	}
	refund()
	return true
}

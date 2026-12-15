package api

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"qinqin/internal/auth"
	"qinqin/internal/model"
)

// Sign-in with OpenID Connect providers and linked sign-in accounts (#337,
// docs/contracts/auth/oidc.json). Authorization code flow with PKCE (S256),
// state and nonce; the redirect URI is QINQIN_PUBLIC_URL's. A flow lives in
// memory for ten minutes and is taken once by its state; the callback turns
// it into a handoff (two minutes, once) that only the client holding the
// flow's binding secret can complete. No token of a provider is stored.

const (
	oidcFlowTTL        = 10 * time.Minute
	oidcHandoffTTL     = 2 * time.Minute
	oidcConfirmTTL     = 5 * time.Minute
	oidcAuthTimeWindow = 10 * time.Minute
	oidcClockSkew      = 2 * time.Minute
	maxOIDCEntries     = 10000 // entries bound to an account
	// Anonymous entries (a sign-in's flow and handoff) have their own pool,
	// as the passkey ceremonies do (#330 review accounts-2): at most
	// maxOIDCAnonPerClient per client and maxOIDCAnon in all, a new one
	// replacing the oldest instead of being refused.
	maxOIDCAnon          = 2000
	maxOIDCAnonPerClient = 8
	maxOIDCPerUser       = 16
)

// Purposes of a flow.
const (
	oidcLogin   = "login"
	oidcLink    = "link"
	oidcConfirm = "confirm"
)

// Entry kinds of the store.
const (
	oidcKindFlow      = "flow"
	oidcKindHandoff   = "handoff"
	oidcKindConfirmed = "confirmed"
)

// oidcEntry is a flow, a handoff or a finished confirmation.
type oidcEntry struct {
	kind       string
	purpose    string
	providerID int64
	userID     int64  // link, confirm: the account; a sign-in's handoff: 0
	client     string // a sign-in (userID 0): anonCeremonyClientKey of the caller
	sessionID  int64  // link, confirm: the session that began
	binding    string
	invite     string
	appReturn  bool
	// flow
	nonce, verifier string
	started         time.Time
	// handoff
	subject, email, username string
	emailVerified            bool
	// confirmed
	twoFactor bool
	expires   time.Time
}

type oidcStore struct {
	mu sync.Mutex
	m  map[string]oidcEntry
}

var errOIDCStoreFull = errors.New("too many sign-ins in flight")

func oidcKey(kind, token string) string {
	sum := sha256.Sum256([]byte("qinqin oidc " + kind + "|" + token))
	return hex.EncodeToString(sum[:])
}

func (st *oidcStore) put(at time.Time, token string, e oidcEntry, ttl time.Duration) error {
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.m == nil {
		st.m = map[string]oidcEntry{}
	}
	var anon, bound, mine int
	var oldestAnon, oldestMine string
	var oldestAnonAt, oldestMineAt time.Time
	for k, v := range st.m {
		if !v.expires.After(at) {
			delete(st.m, k)
			continue
		}
		same := false
		if v.userID == 0 {
			anon++
			if oldestAnon == "" || v.expires.Before(oldestAnonAt) {
				oldestAnon, oldestAnonAt = k, v.expires
			}
			same = e.userID == 0 && v.client == e.client
		} else {
			bound++
			same = v.userID == e.userID
		}
		if same {
			mine++
			if oldestMine == "" || v.expires.Before(oldestMineAt) {
				oldestMine, oldestMineAt = k, v.expires
			}
		}
	}
	switch {
	case e.userID == 0 && mine >= maxOIDCAnonPerClient:
		delete(st.m, oldestMine)
	case e.userID == 0 && anon >= maxOIDCAnon:
		delete(st.m, oldestAnon)
	case e.userID != 0 && mine >= maxOIDCPerUser:
		delete(st.m, oldestMine)
	case e.userID != 0 && bound >= maxOIDCEntries:
		return errOIDCStoreFull
	}
	e.expires = at.Add(ttl)
	st.m[oidcKey(e.kind, token)] = e
	return nil
}

// take removes and returns the live entry of kind behind token.
func (st *oidcStore) take(at time.Time, kind, token string) (oidcEntry, bool) {
	if token == "" || len(token) > 256 {
		return oidcEntry{}, false
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	k := oidcKey(kind, token)
	e, ok := st.m[k]
	if !ok {
		return oidcEntry{}, false
	}
	delete(st.m, k)
	if e.kind != kind || !e.expires.After(at) {
		return oidcEntry{}, false
	}
	return e, true
}

// dropUserExcept forgets a user's link and confirm flows, handoffs and
// confirmations, but those of the session a revocation spares.
func (st *oidcStore) dropUserExcept(userID, exceptSessionID int64) {
	st.mu.Lock()
	defer st.mu.Unlock()
	for k, v := range st.m {
		if v.userID == userID && (exceptSessionID == 0 || v.sessionID != exceptSessionID) {
			delete(st.m, k)
		}
	}
}

func hashBinding(b string) string {
	sum := sha256.Sum256([]byte("qinqin oidc binding|" + b))
	return hex.EncodeToString(sum[:])
}

// providers is the provider store of this server.
func (s *authAPI) providers() *auth.OIDCProviders {
	return &auth.OIDCProviders{DB: s.db, Current: s.sealCur, Previous: s.sealPrev}
}

// oidcAvailable reports whether provider sign-ins can be offered at all.
func (s *authAPI) oidcAvailable() bool { return s.oidcRedirectURI() != "" }

// publicProviders is what the sign-in page shows: the enabled providers.
type publicProvider struct {
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func (s *authAPI) publicProviders(ctx context.Context) ([]publicProvider, error) {
	out := []publicProvider{}
	if !s.oidcAvailable() {
		return out, nil
	}
	list, err := s.providers().List(ctx)
	if err != nil {
		return nil, err
	}
	for _, p := range list {
		if p.Enabled {
			out = append(out, publicProvider{Slug: p.Slug, Name: p.Name})
		}
	}
	return out, nil
}

func writeOIDCUnavailable(w http.ResponseWriter) {
	writeError(w, http.StatusConflict, "oidc_unavailable", "Sign-in providers need the server's public HTTPS address in QINQIN_PUBLIC_URL.")
}

// enabledProvider loads the enabled provider of the {slug} path value;
// false: 404 or 409 written.
func (s *authAPI) enabledProvider(w http.ResponseWriter, r *http.Request) (auth.OIDCProvider, bool) {
	p, err := s.providers().BySlug(r.Context(), r.PathValue("slug"))
	if errors.Is(err, auth.ErrOIDCProviderNotFound) || (err == nil && !p.Enabled) {
		writeError(w, http.StatusNotFound, "not_found", "No such sign-in provider.")
		return auth.OIDCProvider{}, false
	}
	if err != nil {
		writeInternal(w, r, err)
		return auth.OIDCProvider{}, false
	}
	if !s.oidcAvailable() {
		writeOIDCUnavailable(w)
		return auth.OIDCProvider{}, false
	}
	return p, true
}

// beginFlow discovers the provider and answers the authorization URL and
// the binding secret.
func (s *authAPI) beginFlow(w http.ResponseWriter, r *http.Request, p auth.OIDCProvider, e oidcEntry) {
	rt, err := s.discover(r.Context(), p)
	if err != nil {
		log.Printf("oidc: discovery of provider %q failed: %s", p.Slug, discoveryKind(err))
		writeError(w, http.StatusBadGateway, "provider_unavailable", "The sign-in provider could not be reached. Try again later or ask an administrator.")
		return
	}
	state := auth.NewOpaqueToken()
	binding := auth.NewOpaqueToken()
	e.kind = oidcKindFlow
	e.providerID = p.ID
	e.nonce = auth.NewOpaqueToken()
	e.verifier = oauth2.GenerateVerifier()
	e.binding = hashBinding(binding)
	e.started = s.now()
	if err := s.oidcFlows.put(s.now(), state, e, oidcFlowTTL); errors.Is(err, errOIDCStoreFull) {
		writeBusy(w)
		return
	} else if err != nil {
		writeInternal(w, r, err)
		return
	}
	opts := []oauth2.AuthCodeOption{oauth2.S256ChallengeOption(e.verifier), oidc.Nonce(e.nonce)}
	if e.purpose == oidcConfirm {
		// A confirmation is a fresh sign-in at the provider.
		opts = append(opts, oauth2.SetAuthURLParam("prompt", "login"), oauth2.SetAuthURLParam("max_age", "0"))
	}
	authURL := s.oauthConfig(p, rt, "").AuthCodeURL(state, opts...)
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"url": authURL, "binding": binding,
		"expiresAt": s.now().Add(oidcFlowTTL).UTC().Format(time.RFC3339)})
}

// handleOIDCStart serves POST /api/auth/oidc/{slug}/start {invite?,
// return?}: a sign-in (or sign-up) with the provider. Public; the
// oidc-start bucket.
func (s *authAPI) handleOIDCStart(w http.ResponseWriter, r *http.Request) {
	client := anonCeremonyClientKey(s.clientIP(r))
	if !s.oidcStartAllowed(w, client) {
		return
	}
	var req struct {
		Invite string `json:"invite"`
		Return string `json:"return"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	if req.Return != "" && req.Return != "web" && req.Return != "app" {
		writeError(w, http.StatusBadRequest, "bad_request", "return must be web or app.")
		return
	}
	p, ok := s.enabledProvider(w, r)
	if !ok {
		return
	}
	if req.Invite != "" {
		if _, err := auth.CheckInvite(r.Context(), s.db, req.Invite); errors.Is(err, auth.ErrInviteInvalid) {
			writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
			return
		} else if err != nil {
			writeInternal(w, r, err)
			return
		}
	}
	s.beginFlow(w, r, p, oidcEntry{purpose: oidcLogin, client: client, invite: req.Invite, appReturn: req.Return == "app"})
}

func (s *authAPI) oidcStartAllowed(w http.ResponseWriter, key string) bool {
	if ok, retry := s.authLimiter("oidc-start").Allow(key); !ok {
		s.logThrottled("oidc-start")
		writeRateLimited(w, retry)
		return false
	}
	return true
}

// handleOIDCLinkStart serves POST /api/account/oidc/{slug}/link {password?,
// code?, passkeyConfirmation?, providerConfirmation?}: re-authentication,
// then a flow that links the provider account to the caller.
func (s *authAPI) handleOIDCLinkStart(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r)
	if p == nil {
		return
	}
	var req ownProof
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	prov, ok := s.enabledProvider(w, r)
	if !ok {
		return
	}
	links, err := auth.ListOIDCLinks(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	for _, l := range links {
		if l.ProviderID == prov.ID {
			writeError(w, http.StatusConflict, "oidc_already_linked", "Your account is already linked to this provider.")
			return
		}
	}
	if !s.confirmOwn(w, r, p, req, true) {
		return
	}
	s.beginFlow(w, r, prov, oidcEntry{purpose: oidcLink, userID: p.User.ID, sessionID: p.SessionID})
}

// handleOIDCConfirmStart serves POST /api/account/oidc/{slug}/confirm {}: a
// fresh sign-in at a provider linked to the caller, which becomes a
// confirmation of a sensitive action.
func (s *authAPI) handleOIDCConfirmStart(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r)
	if p == nil {
		return
	}
	if !s.oidcStartAllowed(w, "user:"+int64Key(p.User.ID)) {
		return
	}
	prov, ok := s.enabledProvider(w, r)
	if !ok {
		return
	}
	if _, err := s.linkOf(r.Context(), p.User.ID, prov.ID); errors.Is(err, auth.ErrOIDCLinkNotFound) {
		writeError(w, http.StatusForbidden, "oidc_not_linked", "Your account is not linked to this provider.")
		return
	} else if err != nil {
		writeInternal(w, r, err)
		return
	}
	s.beginFlow(w, r, prov, oidcEntry{purpose: oidcConfirm, userID: p.User.ID, sessionID: p.SessionID})
}

func (s *authAPI) linkOf(ctx context.Context, userID, providerID int64) (auth.OIDCLink, error) {
	links, err := auth.ListOIDCLinks(ctx, s.db, userID)
	if err != nil {
		return auth.OIDCLink{}, err
	}
	for _, l := range links {
		if l.ProviderID == providerID {
			return l, nil
		}
	}
	return auth.OIDCLink{}, auth.ErrOIDCLinkNotFound
}

// oidcClaims are the ID token claims the server reads.
type oidcClaims struct {
	Email             string   `json:"email"`
	EmailVerified     any      `json:"email_verified"`
	PreferredUsername string   `json:"preferred_username"`
	Azp               string   `json:"azp"`
	AuthTime          *float64 `json:"auth_time"`
}

// verified reads email_verified, which some providers send as a string.
func (c oidcClaims) verified() bool {
	switch v := c.EmailVerified.(type) {
	case bool:
		return v
	case string:
		return v == "true"
	}
	return false
}

// handleOIDCCallback serves GET /api/auth/oidc/callback?state&code: the
// provider's redirect. It answers with a redirect to the web app: the
// handoff (or an error code) in the fragment, which no server sees.
func (s *authAPI) handleOIDCCallback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	base := strings.TrimRight(s.publicURL, "/")
	fail := func(dest, code string) {
		s.redirectFragment(w, dest+"#oidc-error="+code)
	}
	if !s.oidcAvailable() {
		writeOIDCUnavailable(w)
		return
	}
	// No bucket here: an unknown state is a map lookup, and every state
	// that leads to a token exchange was paid for at start.
	flow, ok := s.oidcFlows.take(s.now(), oidcKindFlow, q.Get("state"))
	if !ok {
		fail(base+"/login", "flow_expired")
		return
	}
	dest := base + "/login"
	if flow.purpose != oidcLogin {
		dest = base + "/settings?tab=account"
	}
	if flow.appReturn {
		dest = oidcAppReturnBase
	}
	if e := q.Get("error"); e != "" {
		if e == "access_denied" {
			fail(dest, "cancelled")
		} else {
			fail(dest, "provider_error")
		}
		return
	}
	code := q.Get("code")
	if code == "" || len(code) > 4096 {
		fail(dest, "provider_error")
		return
	}
	prov, err := s.providers().Get(r.Context(), flow.providerID)
	if err != nil || !prov.Enabled {
		fail(dest, "flow_expired")
		return
	}
	h, kind := s.finishCode(r.Context(), prov, flow, code)
	if kind != "" {
		log.Printf("oidc: a sign-in with provider %q was refused: %s", prov.Slug, kind)
		fail(dest, "token_invalid")
		return
	}
	handoff := auth.NewOpaqueToken()
	if err := s.oidcFlows.put(s.now(), handoff, h, oidcHandoffTTL); err != nil {
		fail(dest, "busy")
		return
	}
	s.redirectFragment(w, dest+"#oidc="+url.QueryEscape(handoff))
}

func (s *authAPI) redirectFragment(w http.ResponseWriter, to string) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Location", to)
	w.WriteHeader(http.StatusSeeOther)
}

// finishCode exchanges the code (with the PKCE verifier) and verifies the
// ID token: signature, issuer, audience, expiry (go-oidc), the authorized
// party, the nonce, and for a confirmation a fresh auth_time. It returns
// the handoff, or a failure kind for the log (never a token or a claim).
func (s *authAPI) finishCode(ctx context.Context, prov auth.OIDCProvider, flow oidcEntry, code string) (oidcEntry, string) {
	rt, err := s.discover(ctx, prov)
	if err != nil {
		return oidcEntry{}, "discovery"
	}
	secret, err := s.providers().ClientSecret(ctx, prov.ID)
	if err != nil {
		return oidcEntry{}, "secret"
	}
	cctx := context.WithValue(ctx, oauth2.HTTPClient, s.oidcHTTPClient())
	tok, err := s.oauthConfig(prov, rt, secret).Exchange(cctx, code, oauth2.VerifierOption(flow.verifier))
	if err != nil {
		return oidcEntry{}, "exchange"
	}
	raw, _ := tok.Extra("id_token").(string)
	if raw == "" {
		return oidcEntry{}, "no_id_token"
	}
	verifier := rt.provider.Verifier(&oidc.Config{ClientID: prov.ClientID, Now: s.now})
	idt, err := verifier.Verify(cctx, raw)
	if err != nil {
		return oidcEntry{}, "id_token_" + oidcErrorKind(err)
	}
	if subtle.ConstantTimeCompare([]byte(idt.Nonce), []byte(flow.nonce)) != 1 {
		return oidcEntry{}, "nonce"
	}
	var c oidcClaims
	if err := idt.Claims(&c); err != nil {
		return oidcEntry{}, "claims"
	}
	if len(idt.Audience) > 1 && c.Azp != prov.ClientID {
		return oidcEntry{}, "azp"
	}
	if c.Azp != "" && c.Azp != prov.ClientID {
		return oidcEntry{}, "azp"
	}
	if idt.Subject == "" || len(idt.Subject) > 255 {
		return oidcEntry{}, "subject"
	}
	if flow.purpose == oidcConfirm {
		// max_age=0 was asked: auth_time is required and must be fresh.
		if c.AuthTime == nil {
			return oidcEntry{}, "no_auth_time"
		}
		at := time.Unix(int64(*c.AuthTime), 0)
		if at.Before(flow.started.Add(-oidcClockSkew)) || s.now().Sub(at) > oidcAuthTimeWindow {
			return oidcEntry{}, "stale_auth_time"
		}
	}
	h := flow
	h.kind = oidcKindHandoff
	h.nonce, h.verifier = "", ""
	h.subject = idt.Subject
	h.email = strings.TrimSpace(c.Email)
	h.emailVerified = c.verified()
	h.username = c.PreferredUsername
	return h, ""
}

// handleOIDCComplete serves POST /api/auth/oidc/complete {handoff, binding,
// deviceName?}: the client that started the flow finishes it. A sign-in
// answers like a password sign-in; a link {status: "linked"}; a
// confirmation {status: "confirmed", confirmation}.
func (s *authAPI) handleOIDCComplete(w http.ResponseWriter, r *http.Request) {
	if _, ok := s.clientTake(w, r, "sign-in attempts"); !ok {
		return
	}
	var req struct {
		Handoff    string `json:"handoff"`
		Binding    string `json:"binding"`
		DeviceName string `json:"deviceName"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	invalid := func() {
		writeError(w, http.StatusConflict, "oidc_handoff_invalid", "This sign-in has expired or was started elsewhere. Start again.")
	}
	h, ok := s.oidcFlows.take(s.now(), oidcKindHandoff, req.Handoff)
	if !ok || req.Binding == "" || subtle.ConstantTimeCompare([]byte(hashBinding(req.Binding)), []byte(h.binding)) != 1 {
		invalid()
		return
	}
	prov, err := s.providers().Get(r.Context(), h.providerID)
	if errors.Is(err, auth.ErrOIDCProviderNotFound) || (err == nil && !prov.Enabled) {
		invalid()
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	switch h.purpose {
	case oidcLogin:
		s.completeLogin(w, r, prov, h, req.DeviceName)
	case oidcLink, oidcConfirm:
		p := s.requireTokenManager(w, r)
		if p == nil {
			return
		}
		if p.User.ID != h.userID || p.SessionID != h.sessionID {
			invalid()
			return
		}
		if h.purpose == oidcLink {
			s.completeLink(w, r, p, prov, h)
		} else {
			s.completeConfirm(w, r, p, prov, h)
		}
	default:
		invalid()
	}
}

func (s *authAPI) completeLink(w http.ResponseWriter, r *http.Request, p *auth.Principal, prov auth.OIDCProvider, h oidcEntry) {
	// complete is a sign-in step for maintenance (#340); a link is a write.
	if refused, err := s.signInRefused(r.Context(), p.User); err != nil {
		writeInternal(w, r, err)
		return
	} else if refused {
		s.writeSignInMaintenance(w, r)
		return
	}
	var email *string
	if h.email != "" {
		email = &h.email
	}
	link, err := auth.AddOIDCLink(r.Context(), s.db, p.User.ID, prov.ID, h.subject, email)
	switch {
	case errors.Is(err, auth.ErrOIDCSubjectTaken):
		writeError(w, http.StatusConflict, "oidc_subject_taken", "This provider account is already linked to another qinqin account.")
	case errors.Is(err, auth.ErrOIDCAlreadyLinked):
		writeError(w, http.StatusConflict, "oidc_already_linked", "Your account is already linked to this provider.")
	case err != nil:
		writeInternal(w, r, err)
	default:
		w.Header().Set("Cache-Control", "no-store")
		writeJSON(w, http.StatusOK, map[string]any{"status": "linked", "link": link})
	}
}

func (s *authAPI) completeConfirm(w http.ResponseWriter, r *http.Request, p *auth.Principal, prov auth.OIDCProvider, h oidcEntry) {
	uid, _, err := auth.OIDCLinkBySubject(r.Context(), s.db, prov.ID, h.subject)
	if errors.Is(err, auth.ErrOIDCLinkNotFound) || (err == nil && uid != p.User.ID) {
		writeError(w, http.StatusForbidden, "oidc_wrong_account", "Confirm with the provider account that is linked to your qinqin account.")
		return
	}
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	token := auth.NewOpaqueToken()
	if err := s.oidcFlows.put(s.now(), token, oidcEntry{kind: oidcKindConfirmed, userID: p.User.ID, sessionID: p.SessionID,
		providerID: prov.ID, twoFactor: prov.TrustMFA}, oidcConfirmTTL); errors.Is(err, errOIDCStoreFull) {
		writeBusy(w)
		return
	} else if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"status": "confirmed", "confirmation": token,
		"expiresAt": s.now().Add(oidcConfirmTTL).UTC().Format(time.RFC3339)})
}

// takeProviderConfirmation spends a provider confirmation of this user and
// session; false: 403 confirmation_invalid written. twoFactor: the provider
// is trusted for two-step sign-in.
func (s *server) takeProviderConfirmation(w http.ResponseWriter, p *auth.Principal, token string) (twoFactor, ok bool) {
	e, ok := s.authArea.oidcFlows.take(s.now(), oidcKindConfirmed, token)
	if !ok || e.userID != p.User.ID || e.sessionID != p.SessionID {
		writeError(w, http.StatusForbidden, "confirmation_invalid", "The confirmation has expired or was already used. Confirm again.")
		return false, false
	}
	return e.twoFactor, true
}

// completeLogin signs in the linked account, or creates one when the
// registration mode and the provider allow it. An email never finds an
// account.
func (s *authAPI) completeLogin(w http.ResponseWriter, r *http.Request, prov auth.OIDCProvider, h oidcEntry, deviceName string) {
	device := deviceName
	if device == "" {
		device = auth.DeviceLabel(r.UserAgent())
	}
	uid, linkID, err := auth.OIDCLinkBySubject(r.Context(), s.db, prov.ID, h.subject)
	if errors.Is(err, auth.ErrOIDCLinkNotFound) {
		s.oidcSignUp(w, r, prov, h, device)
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
	l.account.Refund(account, s.now()) // the provider proved the first factor
	if disabled, err := auth.Disabled(r.Context(), s.db, u.ID); err != nil {
		writeInternal(w, r, err)
		return
	} else if disabled {
		writeError(w, http.StatusForbidden, "account_disabled", "This account has been disabled. Ask an administrator.")
		return
	}
	if err := auth.TouchOIDCLink(r.Context(), s.db, linkID, s.now()); err != nil {
		writeInternal(w, r, err)
		return
	}
	s.oidcSession(w, r, prov, u, device)
}

// oidcSession answers a provider sign-in of u: complete when the provider
// is trusted for two-step sign-in, else qinqin's own plan.
func (s *authAPI) oidcSession(w http.ResponseWriter, r *http.Request, prov auth.OIDCProvider, u model.User, device string) {
	plan := signInPlan{}
	if !prov.TrustMFA {
		var err error
		plan, err = s.planSignIn(r.Context(), u, factorProvider)
		switch {
		case errors.Is(err, errPasswordRequired):
			writeError(w, http.StatusForbidden, "password_login_required", "Two-step sign-in is required here: sign in with your password.")
			return
		case errors.Is(err, errMailUnavailable):
			s.writeMailOutage(w)
			return
		case err != nil:
			writeInternal(w, r, err)
			return
		}
	}
	if err := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "oidc_sign_in", ActorID: u.ID, TargetID: &u.ID,
		Detail: map[string]any{"provider": prov.Slug}}); err != nil {
		writeInternal(w, r, err)
		return
	}
	token := ""
	if !plan.challenge() {
		var err error
		// During maintenance (#340) only an administrator gets a session.
		token, err = s.newSession(r.Context(), u, auth.LoginOptions{Device: device, Level: plan.sessionPlan().Level})
		if errors.Is(err, errMaintenance) {
			s.writeSignInMaintenance(w, r)
			return
		}
		if err != nil {
			writeInternal(w, r, err)
			return
		}
	}
	s.respondSignIn(w, r, u, plan, token, device, factorProvider)
}

// newAccountHold is the hook of #321's approval queue: whether a new
// account from source ("register", "oidc") waits for an administrator.
// It never holds: oidcSignUp makes accounts only in the open and invite
// modes, so #321's approval mode refuses a provider sign-up with
// oidc_not_linked and makes nothing (plan Ruling: a queued request would
// need the provider's subject stored for the link at approval, a new
// column and an approval path for links; refusing is the smaller safe
// change). Wiring it later: submit through auth.SubmitRegistration here.
func (s *authAPI) newAccountHold(ctx context.Context, source string) (bool, error) {
	return false, nil
}

// oidcSignUp creates an account for an unlinked provider subject when the
// instance and the provider allow new accounts.
func (s *authAPI) oidcSignUp(w http.ResponseWriter, r *http.Request, prov auth.OIDCProvider, h oidcEntry, device string) {
	notLinked := func() {
		writeError(w, http.StatusForbidden, "oidc_not_linked", "No qinqin account is linked to this provider account. Sign in another way and link it under Settings, Account.")
	}
	set, err := auth.LoadSettings(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	users, err := auth.CountUsers(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	switch {
	case users == 0, !prov.AllowSignup, set.Registration == "closed":
		notLinked()
		return
	case set.Registration == "invite" && h.invite == "":
		notLinked()
		return
	case set.Registration != "invite" && set.Registration != "open":
		notLinked()
		return
	}
	// The verified-email case (plan Ruling): told, never linked. Only where a
	// new account could be made (#330 accounts review): elsewhere the answer
	// is the same oidc_not_linked as for any unlinked provider account, so a
	// provider that marks unproven addresses verified cannot probe them.
	if h.emailVerified && h.email != "" {
		if _, norm, err := auth.ApplyEmailPolicy("optional", &h.email); err == nil && norm != nil {
			taken, err := auth.EmailTaken(r.Context(), s.db, *norm, 0)
			if err != nil {
				writeInternal(w, r, err)
				return
			}
			if taken {
				writeError(w, http.StatusConflict, "provider_account_exists", "An account with this email address already exists. Sign in to it and link this provider under Settings, Account.")
				return
			}
		}
	}
	// No new account during maintenance (#340): it would be a write.
	if refused, err := s.signInRefused(r.Context(), model.User{}); err != nil {
		writeInternal(w, r, err)
		return
	} else if refused {
		s.writeSignInMaintenance(w, r)
		return
	}
	if held, err := s.newAccountHold(r.Context(), "oidc"); err != nil {
		writeInternal(w, r, err)
		return
	} else if held {
		notLinked()
		return
	}
	nu := auth.NewUser{}
	if set.EmailPolicy != "off" && h.email != "" {
		if disp, norm, err := auth.ApplyEmailPolicy(set.EmailPolicy, &h.email); err == nil {
			nu.Email, nu.EmailNorm = disp, norm
		}
	}
	if set.EmailPolicy == "required" && nu.Email == nil {
		writeError(w, http.StatusUnprocessableEntity, "email_required", "An email address is required, and the provider did not send a usable one.")
		return
	}
	var email *string
	if h.email != "" {
		email = &h.email
	}
	invite := ""
	if set.Registration == "invite" || h.invite != "" {
		invite = h.invite
	}
	var u model.User
	for i, name := range oidcUsernames(h.username, h.email) {
		if i >= 20 {
			break
		}
		if err := auth.CheckNewUsername(r.Context(), s.db, name); err != nil {
			continue
		}
		nu.Username = name
		u, err = auth.CreateOIDCUser(r.Context(), s.db, invite, nu, prov.ID, h.subject, email)
		if errors.Is(err, auth.ErrUsernameTaken) {
			continue
		}
		break
	}
	switch {
	case errors.Is(err, auth.ErrInviteInvalid):
		writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
		return
	case errors.Is(err, auth.ErrOIDCSubjectTaken):
		writeError(w, http.StatusConflict, "oidc_subject_taken", "This provider account is already linked to another qinqin account.")
		return
	case err != nil:
		writeInternal(w, r, err)
		return
	case u.ID == 0:
		writeInternal(w, r, errors.New("oidc: the sign-in resolved no account"))
		return
	}
	// The administrator's defaults for new accounts (#314).
	s.applyNewAccountDefaults(r.Context(), u.ID)
	s.oidcSession(w, r, prov, u, device)
}

// oidcUsernames proposes usernames for a new provider account: the
// preferred username, else the email's local part, else "user", cleaned to
// the username alphabet, then numbered variants.
func oidcUsernames(preferred, email string) []string {
	clean := func(s string) string {
		var b strings.Builder
		for _, r := range strings.TrimSpace(s) {
			switch {
			case r < 0x80 && (unicode.IsLetter(r) || unicode.IsDigit(r)), r == '.', r == '_', r == '-':
				b.WriteRune(unicode.ToLower(r))
			case unicode.IsLetter(r) || unicode.IsDigit(r):
				b.WriteRune(r)
			}
		}
		out := []rune(strings.Trim(b.String(), ".-_"))
		if len(out) > 24 {
			out = out[:24]
		}
		return string(out)
	}
	base := clean(preferred)
	if len([]rune(base)) < 3 {
		local, _, _ := strings.Cut(email, "@")
		base = clean(local)
	}
	if len([]rune(base)) < 3 {
		base = "user"
	}
	out := []string{base}
	for i := 2; i <= 20; i++ {
		out = append(out, base+strconv.Itoa(i))
	}
	return out
}

package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"qinqin/internal/auth"
)

// The caller's linked accounts and the administrator's provider settings
// (#337, docs/contracts/auth/oidc.json).

// handleListOIDC serves GET /api/account/oidc: the providers the caller can
// link, the caller's links (also to a disabled provider) and whether the
// account has a password.
func (s *authAPI) handleListOIDC(w http.ResponseWriter, r *http.Request) {
	p := principalOf(r)
	providers, err := s.publicProviders(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	links, err := auth.ListOIDCLinks(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	has, err := auth.HasPassword(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	n, err := auth.CountPasskeys(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{"available": s.oidcAvailable(), "providers": providers, "links": links,
		"hasPassword": has, "passkeys": n})
}

func oidcPathID(w http.ResponseWriter, r *http.Request, what string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "not_found", "No such "+what+".")
		return 0, false
	}
	return id, true
}

// handleUnlinkOIDC serves DELETE /api/account/oidc/links/{id} {password?,
// code?, passkeyConfirmation?, providerConfirmation?}: own links only (404
// otherwise), never the last way to sign in (409 last_sign_in_method,
// checked before the re-authentication spends anything).
func (s *authAPI) handleUnlinkOIDC(w http.ResponseWriter, r *http.Request) {
	p := principalOf(r)
	id, ok := oidcPathID(w, r, "linked account")
	if !ok {
		return
	}
	var req ownProof
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	links, err := auth.ListOIDCLinks(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	found := false
	for _, l := range links {
		found = found || l.ID == id
	}
	if !found {
		writeError(w, http.StatusNotFound, "not_found", "No such linked account.")
		return
	}
	has, err := auth.HasPassword(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	n, err := auth.CountPasskeys(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	if !has && n == 0 && len(links) == 1 {
		writeLastMethod(w)
		return
	}
	if !s.confirmOwn(w, r, p, req, true) {
		return
	}
	switch err := auth.RemoveOIDCLink(r.Context(), s.db, p.User.ID, id); {
	case errors.Is(err, auth.ErrOIDCLinkNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such linked account.")
	case errors.Is(err, auth.ErrLastSignInMethod):
		writeLastMethod(w)
	case err != nil:
		writeInternal(w, r, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func writeLastMethod(w http.ResponseWriter) {
	writeError(w, http.StatusConflict, "last_sign_in_method", "This is your only way to sign in. Set a password, add a passkey or link another provider first.")
}

// ── Admin ───────────────────────────────────────────────────────────────

// adminOIDCBody is the body of POST and PUT /api/admin/oidc/providers. PUT
// ignores slug and issuer (they never change) and changes what is present.
type adminOIDCBody struct {
	Slug   string  `json:"slug"`
	Name   *string `json:"name"`
	Issuer string  `json:"issuer"`
	// Kind is "oidc" (the default) or an adapter (#343); POST only.
	Kind         string  `json:"kind"`
	ClientID     *string `json:"clientId"`
	ClientSecret *string `json:"clientSecret"`
	Scopes       *string `json:"scopes"`
	Enabled      *bool   `json:"enabled"`
	AllowSignup  *bool   `json:"allowSignup"`
	TrustMFA     *bool   `json:"trustMfa"`
	// #379: the groups claim and its rules (present: replaces them all).
	GroupsClaim *string                    `json:"groupsClaim"`
	GroupRules  *[]auth.OIDCGroupRuleInput `json:"groupRules"`
	// The acting administrator's re-authentication.
	adminProof // the acting administrator's re-authentication
}

// oidcUpdateNeedsReauth: a change that opens a way in or lowers a
// protection (docs/contracts/auth/admin-reauth.json "oidcProvider"):
// enabling, allowing sign-ups, trusting the provider's two-step sign-in,
// a new client ID or secret, and a changed groups claim or group rules
// (#379: they decide who joins which group, and who becomes an
// administrator). Turning things off, renaming and scopes do not.
func oidcUpdateNeedsReauth(cur auth.OIDCProvider, b adminOIDCBody) bool {
	on := func(v *bool, was bool) bool { return v != nil && *v && !was }
	switch {
	case on(b.Enabled, cur.Enabled), on(b.AllowSignup, cur.AllowSignup), on(b.TrustMFA, cur.TrustMFA):
		return true
	case b.ClientSecret != nil:
		return true
	case b.ClientID != nil && *b.ClientID != cur.ClientID:
		return true
	case b.GroupsClaim != nil && *b.GroupsClaim != cur.GroupsClaim:
		return true
	case b.GroupRules != nil && !sameGroupRules(cur.GroupRules, *b.GroupRules):
		return true
	}
	return false
}

// sameGroupRules: the rules sent are the stored ones, in the same order.
func sameGroupRules(cur []auth.OIDCGroupRule, next []auth.OIDCGroupRuleInput) bool {
	if len(cur) != len(next) {
		return false
	}
	for i, c := range cur {
		n := next[i]
		if c.Value != n.Value || c.Admin != n.Admin || (c.Group == nil) != (n.GroupID == nil) ||
			(c.Group != nil && c.Group.ID != *n.GroupID) {
			return false
		}
	}
	return true
}

// adminOIDCList is the answer of the admin routes: the providers, the
// callback URL to register at each, and whether sign-ins can work; false
// when an error was written.
func (s *authAPI) adminOIDCList(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	list, err := s.providers().List(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return nil, false
	}
	body := map[string]any{"providers": list, "available": s.oidcAvailable(), "secretsAvailable": s.sealCur != nil}
	if uri := s.oidcRedirectURI(); uri != "" {
		body["callbackUrl"] = uri
	} else {
		_, _, reason := s.oidcAddress()
		body["reason"] = reason
	}
	w.Header().Set("Cache-Control", "no-store")
	return body, true
}

// handleAdminListOIDC serves GET /api/admin/oidc/providers: the configured OpenID Connect
// providers, the callback URL to register at each and whether sign-ins through them can work.
func (s *authAPI) handleAdminListOIDC(w http.ResponseWriter, r *http.Request) {
	if body, ok := s.adminOIDCList(w, r); ok {
		writeJSON(w, http.StatusOK, body)
	}
}

// writeOIDCInputError maps a provider validation error.
func writeOIDCInputError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, auth.ErrOIDCSlug):
		writeError(w, http.StatusUnprocessableEntity, "invalid_provider", "The short name must be 1 to 32 lower-case letters, digits or hyphens.", map[string]any{"field": "slug"})
	case errors.Is(err, auth.ErrOIDCName):
		writeError(w, http.StatusUnprocessableEntity, "invalid_provider", "The button name must be 1 to 64 characters.", map[string]any{"field": "name"})
	case errors.Is(err, auth.ErrOIDCIssuer):
		writeError(w, http.StatusUnprocessableEntity, "invalid_provider", "The issuer must be an https:// address without a query or fragment.", map[string]any{"field": "issuer"})
	case errors.Is(err, auth.ErrOIDCClientID):
		writeError(w, http.StatusUnprocessableEntity, "invalid_provider", "Enter the client ID (and a secret of at most 1024 characters).", map[string]any{"field": "clientId"})
	case errors.Is(err, auth.ErrOIDCScopes):
		writeError(w, http.StatusUnprocessableEntity, "invalid_provider", "Scopes are words separated by spaces.", map[string]any{"field": "scopes"})
	case errors.Is(err, auth.ErrOIDCGroupsClaim):
		writeError(w, http.StatusUnprocessableEntity, "invalid_provider", "The groups claim is the name of a claim: at most 64 characters, no spaces.", map[string]any{"field": "groupsClaim"})
	case errors.Is(err, auth.ErrOIDCGroupRule):
		writeError(w, http.StatusUnprocessableEntity, "invalid_provider", "Each group rule needs a value of at most 256 characters and either a group or the administrator role, once.", map[string]any{"field": "groupRules"})
	case errors.Is(err, auth.ErrGroupNotFound):
		writeError(w, http.StatusUnprocessableEntity, "invalid_provider", "A group rule names a group that does not exist.", map[string]any{"field": "groupRules"})
	case errors.Is(err, auth.ErrOIDCKind):
		writeError(w, http.StatusUnprocessableEntity, "invalid_provider", "The kind must be oidc, github, discord or x; only OpenID Connect providers have group rules.", map[string]any{"field": "kind"})
	case errors.Is(err, auth.ErrOIDCSecretRequired):
		writeError(w, http.StatusUnprocessableEntity, "invalid_provider", "GitHub needs the client secret of the app.", map[string]any{"field": "clientSecret"})
	case errors.Is(err, auth.ErrOIDCSlugTaken):
		writeError(w, http.StatusConflict, "provider_slug_taken", "Another provider already uses this short name.")
	case errors.Is(err, auth.ErrNoSealer):
		writeError(w, http.StatusConflict, "secret_unavailable", "Storing a client secret needs QINQIN_SECRET.")
	case errors.Is(err, auth.ErrOIDCProviderNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such sign-in provider.")
	default:
		writeInternal(w, r, err)
	}
}

// checkDiscovery refuses to enable a provider that cannot be discovered.
func (s *authAPI) checkDiscovery(w http.ResponseWriter, r *http.Request, p auth.OIDCProvider) bool {
	if !p.Enabled || isOAuthKind(p) {
		return true
	}
	if _, err := s.discover(r.Context(), p); err != nil {
		kind := discoveryKind(err)
		log.Printf("oidc: discovery of provider %q failed: %s", p.Slug, kind)
		writeError(w, http.StatusUnprocessableEntity, "provider_discovery_failed", "The provider's settings could not be read from the issuer (it must answer over HTTPS with the same issuer). Check the issuer URL, or save the provider disabled.", map[string]any{"reason": kind})
		return false
	}
	return true
}

// handleAdminCreateOIDC serves POST /api/admin/oidc/providers: always
// re-authenticated; an enabled provider must be discoverable.
func (s *authAPI) handleAdminCreateOIDC(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	var b adminOIDCBody
	if !decodeBody(w, r, &b, maxAuthBody, true) {
		return
	}
	in := auth.OIDCProviderInput{Slug: b.Slug, Kind: b.Kind, Issuer: b.Issuer, ClientSecret: b.ClientSecret}
	if b.Name != nil {
		in.Name = *b.Name
	}
	if b.ClientID != nil {
		in.ClientID = *b.ClientID
	}
	if b.Scopes != nil {
		in.Scopes = *b.Scopes
	}
	in.Enabled = b.Enabled != nil && *b.Enabled
	in.AllowSignup = b.AllowSignup != nil && *b.AllowSignup
	in.TrustMFA = b.TrustMFA != nil && *b.TrustMFA
	if b.GroupsClaim != nil {
		in.GroupsClaim = *b.GroupsClaim
	}
	if b.GroupRules != nil {
		in.GroupRules = *b.GroupRules
	}
	if !s.requireAdminReauth(w, r, admin.ID, b.adminProof) {
		return
	}
	// Validate (and discover) before storing: a dry run on a disabled copy.
	probe, err := auth.ProbeProvider(in)
	if err != nil {
		writeOIDCInputError(w, r, err)
		return
	}
	if !s.checkDiscovery(w, r, probe) {
		return
	}
	p, err := s.providers().Create(r.Context(), in)
	if err != nil {
		writeOIDCInputError(w, r, err)
		return
	}
	s.auditOIDC(r, admin.ID, "oidc_provider_created", p)
	if body, ok := s.adminOIDCList(w, r); ok {
		writeJSON(w, http.StatusCreated, body)
	}
}

// handleAdminUpdateOIDC serves PUT /api/admin/oidc/providers/{id}: an administrator changes an
// OpenID Connect provider's settings, re-authenticating when the change needs it; 422
// invalid_provider names the bad field, 422 provider_discovery_failed when the issuer cannot be
// read, 404 for an unknown provider.
func (s *authAPI) handleAdminUpdateOIDC(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	id, ok := oidcPathID(w, r, "sign-in provider")
	if !ok {
		return
	}
	var b adminOIDCBody
	if !decodeBody(w, r, &b, maxAuthBody, true) {
		return
	}
	cur, err := s.providers().Get(r.Context(), id)
	if err != nil {
		writeOIDCInputError(w, r, err)
		return
	}
	if b.Kind != "" && b.Kind != cur.Kind {
		writeError(w, http.StatusUnprocessableEntity, "invalid_provider", "The service cannot change. Add a new provider instead.", map[string]any{"field": "kind"})
		return
	}
	if (b.Issuer != "" && b.Issuer != cur.Issuer) || (b.Slug != "" && b.Slug != cur.Slug) {
		writeError(w, http.StatusUnprocessableEntity, "invalid_provider", "The issuer and the short name cannot change. Add a new provider instead.", map[string]any{"field": "issuer"})
		return
	}
	if oidcUpdateNeedsReauth(cur, b) && !s.requireAdminReauth(w, r, admin.ID, b.adminProof) {
		return
	}
	next := cur
	if b.Enabled != nil {
		next.Enabled = *b.Enabled
	}
	if b.ClientID != nil {
		next.ClientID = *b.ClientID
	}
	next.UpdatedAt = "probe"
	if !s.checkDiscovery(w, r, next) {
		return
	}
	p, err := s.providers().Update(r.Context(), id, auth.OIDCProviderUpdate{Name: b.Name, ClientID: b.ClientID, ClientSecret: b.ClientSecret,
		Scopes: b.Scopes, Enabled: b.Enabled, AllowSignup: b.AllowSignup, TrustMFA: b.TrustMFA,
		GroupsClaim: b.GroupsClaim, GroupRules: b.GroupRules})
	if err != nil {
		writeOIDCInputError(w, r, err)
		return
	}
	s.auditOIDC(r, admin.ID, "oidc_provider_updated", p)
	if body, ok := s.adminOIDCList(w, r); ok {
		writeJSON(w, http.StatusOK, body)
	}
}

// handleAdminDeleteOIDC serves DELETE /api/admin/oidc/providers/{id}
// {currentPassword, code?}: re-authenticated; refused while accounts are
// linked (409 provider_has_links).
func (s *authAPI) handleAdminDeleteOIDC(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	id, ok := oidcPathID(w, r, "sign-in provider")
	if !ok {
		return
	}
	var b adminOIDCBody
	if !decodeBody(w, r, &b, maxAuthBody, true) {
		return
	}
	cur, err := s.providers().Get(r.Context(), id)
	if err != nil {
		writeOIDCInputError(w, r, err)
		return
	}
	if cur.Links > 0 {
		writeError(w, http.StatusConflict, "provider_has_links", "Accounts are still linked to this provider. Disable it instead.", map[string]any{"links": cur.Links})
		return
	}
	if !s.requireAdminReauth(w, r, admin.ID, b.adminProof) {
		return
	}
	switch err := s.providers().Delete(r.Context(), id); {
	case errors.Is(err, auth.ErrOIDCProviderHasLinks):
		writeError(w, http.StatusConflict, "provider_has_links", "Accounts are still linked to this provider. Disable it instead.")
		return
	case err != nil:
		writeOIDCInputError(w, r, err)
		return
	}
	s.oidcRuntimes.mu.Lock()
	delete(s.oidcRuntimes.m, id)
	s.oidcRuntimes.mu.Unlock()
	s.auditOIDC(r, admin.ID, "oidc_provider_deleted", cur)
	w.WriteHeader(http.StatusNoContent)
}

func (s *authAPI) auditOIDC(r *http.Request, actorID int64, action string, p auth.OIDCProvider) {
	if err := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: action, ActorID: actorID,
		Detail: map[string]any{"provider": p.Slug, "kind": p.Kind}}); err != nil {
		log.Printf("auth: audit %s failed: %v", action, err)
	}
}

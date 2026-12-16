package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/oauth2"

	"qinqin/internal/auth"
)

// Sign-in with GitHub, Discord and X (#343): OAuth 2.0 adapters for
// providers without OpenID Connect. The flow is the one of oidc.go (state,
// PKCE S256, the exact redirect URI, the handoff), with fixed endpoints in
// place of discovery and the provider's user API in place of an ID token.
// The access token only reads the identity and is revoked right after; no
// token is kept. What each provider gives: an id always; GitHub the primary
// address of /user/emails and whether it is verified; Discord the account's
// address and its verified flag; X confirmed_email (only with the extra
// scope users.email), which X confirmed.

// OAuthEndpoints are an adapter's addresses.
type OAuthEndpoints struct {
	Auth, Token string
	// API is the base of the user API; Revoke the token revocation address
	// (GitHub's is under API).
	API, Revoke string
}

var builtinOAuthEndpoints = map[string]OAuthEndpoints{
	auth.KindGitHub: {Auth: "https://github.com/login/oauth/authorize", Token: "https://github.com/login/oauth/access_token",
		API: "https://api.github.com"},
	// Discord's API version is pinned: an unversioned /api is the deprecated v6.
	auth.KindDiscord: {Auth: "https://discord.com/oauth2/authorize", Token: "https://discord.com/api/v10/oauth2/token",
		API: "https://discord.com/api/v10", Revoke: "https://discord.com/api/v10/oauth2/token/revoke"},
	auth.KindX: {Auth: "https://x.com/i/oauth2/authorize", Token: "https://api.x.com/2/oauth2/token",
		API: "https://api.x.com", Revoke: "https://api.x.com/2/oauth2/revoke"},
}

// WithOAuthEndpoints replaces the endpoints of built-in adapters (tests).
func WithOAuthEndpoints(m map[string]OAuthEndpoints) Option {
	return func(s *server) { s.authArea.oauthEndpoints = m }
}

func (s *authAPI) endpointsOf(kind string) OAuthEndpoints {
	if e, ok := s.oauthEndpoints[kind]; ok {
		return e
	}
	return builtinOAuthEndpoints[kind]
}

// isOAuthKind: the provider is a built-in adapter, not OpenID Connect.
func isOAuthKind(p auth.OIDCProvider) bool {
	_, ok := auth.OAuthKinds[p.Kind]
	return ok
}

// adapterConfig is the authorization code configuration of an adapter.
func (s *authAPI) adapterConfig(p auth.OIDCProvider, secret string) *oauth2.Config {
	e := s.endpointsOf(p.Kind)
	style := oauth2.AuthStyleInHeader
	if p.Kind == auth.KindGitHub || secret == "" {
		// GitHub takes the client in the body; a public client has no
		// secret to send in a header.
		style = oauth2.AuthStyleInParams
	}
	return &oauth2.Config{
		ClientID:     p.ClientID,
		ClientSecret: secret,
		Endpoint:     oauth2.Endpoint{AuthURL: e.Auth, TokenURL: e.Token, AuthStyle: style},
		RedirectURL:  s.oidcRedirectURI(),
		Scopes:       providerScopes(p),
	}
}

// providerScopes are the scopes asked of p: its kind's, then the extra ones.
func providerScopes(p auth.OIDCProvider) []string {
	return append(slices.Clone(auth.AlwaysScopes(p.Kind)), strings.Fields(p.Scopes)...)
}

// adapterConfirmParams ask the provider to show itself again for a
// confirmation. None of the three reports when the person signed in, so a
// confirmation through an adapter proves control of the provider account
// in this browser, not a fresh sign-in (docs/wiki/Admin-email-and-security.md).
func adapterConfirmParams(kind string) []oauth2.AuthCodeOption {
	switch kind {
	case auth.KindGitHub:
		return []oauth2.AuthCodeOption{oauth2.SetAuthURLParam("prompt", "select_account")}
	case auth.KindDiscord:
		return []oauth2.AuthCodeOption{oauth2.SetAuthURLParam("prompt", "consent")}
	}
	return nil // X asks every time
}

// oauthIdentity is what an adapter read of the account.
type oauthIdentity struct {
	subject, email, username string
	verified                 bool
}

// errIdentity: the user API answered nothing usable.
var errIdentity = errors.New("provider identity unusable")

// apiStatusError is a user API answer other than 200.
type apiStatusError struct{ status int }

func (e apiStatusError) Error() string {
	return fmt.Sprintf("provider identity unusable: status %d", e.status)
}
func (e apiStatusError) Is(target error) bool { return target == errIdentity }

// notGranted: the user API refused the request for lack of a scope (403,
// 404), as GitHub's /user/emails does without user:email.
func notGranted(err error) bool {
	var se apiStatusError
	return errors.As(err, &se) && (se.status == http.StatusForbidden || se.status == http.StatusNotFound)
}

// finishAdapter exchanges the code (with the PKCE verifier), reads the
// identity and revokes the token. It returns the handoff, or a failure kind
// for the log (never a token or a provider's text).
func (s *authAPI) finishAdapter(ctx context.Context, prov auth.OIDCProvider, flow oidcEntry, code string) (oidcEntry, string) {
	secret, err := s.providers().ClientSecret(ctx, prov.ID)
	if err != nil {
		return oidcEntry{}, "secret"
	}
	cfg := s.adapterConfig(prov, secret)
	cctx := context.WithValue(ctx, oauth2.HTTPClient, s.oidcHTTPClient())
	tok, err := cfg.Exchange(cctx, code, oauth2.VerifierOption(flow.verifier))
	if err != nil || tok.AccessToken == "" {
		return oidcEntry{}, "exchange"
	}
	id, err := s.readIdentity(ctx, prov, tok.AccessToken)
	// One deadline for every revocation: a slow provider delays the
	// sign-in by oauthRevokeTimeout at most.
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), oauthRevokeTimeout)
	defer cancel()
	s.revokeToken(rctx, prov, secret, tok.AccessToken, "access_token")
	if tok.RefreshToken != "" {
		// offline.access (X) or an expiring GitHub App token: forget it too.
		s.revokeToken(rctx, prov, secret, tok.RefreshToken, "refresh_token")
	}
	if err != nil {
		return oidcEntry{}, "identity"
	}
	if id.subject == "" || len(id.subject) > 255 {
		return oidcEntry{}, "subject"
	}
	h := flow
	h.kind = oidcKindHandoff
	h.nonce, h.verifier = "", ""
	h.subject = id.subject
	h.email = strings.TrimSpace(id.email)
	h.emailVerified = id.verified && h.email != ""
	h.username = id.username
	return h, ""
}

// apiGet reads one JSON answer of the provider's user API into v.
func (s *authAPI) apiGet(ctx context.Context, kind, path, token string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.endpointsOf(kind).API+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "qinqin")
	if kind == auth.KindGitHub {
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	}
	resp, err := s.oidcHTTPClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, resp.Body)
		return apiStatusError{resp.StatusCode}
	}
	dec := json.NewDecoder(resp.Body)
	dec.UseNumber()
	return dec.Decode(v)
}

// idString reads an id the provider sends as a number (GitHub) or a
// string (Discord, X): digits only.
func idString(v any) string {
	var s string
	switch x := v.(type) {
	case json.Number:
		s = x.String()
	case string:
		s = x
	default:
		return ""
	}
	if s == "" || strings.TrimLeft(s, "0123456789") != "" {
		return ""
	}
	return s
}

func (s *authAPI) readIdentity(ctx context.Context, prov auth.OIDCProvider, token string) (oauthIdentity, error) {
	switch prov.Kind {
	case auth.KindGitHub:
		var u struct {
			ID    any    `json:"id"`
			Login string `json:"login"`
		}
		if err := s.apiGet(ctx, prov.Kind, "/user", token, &u); err != nil {
			return oauthIdentity{}, err
		}
		id := oauthIdentity{subject: idString(u.ID), username: u.Login}
		var emails []struct {
			Email    string `json:"email"`
			Primary  bool   `json:"primary"`
			Verified bool   `json:"verified"`
		}
		// Without user:email the account has no address here (an e-mail is
		// optional); any other failure fails the sign-in rather than drop
		// the address. One page of 100 holds any real account's addresses.
		switch err := s.apiGet(ctx, prov.Kind, "/user/emails?per_page=100", token, &emails); {
		case notGranted(err):
		case err != nil:
			return oauthIdentity{}, err
		}
		for _, e := range emails {
			if e.Primary {
				id.email, id.verified = e.Email, e.Verified
			}
		}
		return id, nil
	case auth.KindDiscord:
		var u struct {
			ID       any     `json:"id"`
			Username string  `json:"username"`
			Email    *string `json:"email"`
			Verified bool    `json:"verified"`
		}
		if err := s.apiGet(ctx, prov.Kind, "/users/@me", token, &u); err != nil {
			return oauthIdentity{}, err
		}
		id := oauthIdentity{subject: idString(u.ID), username: u.Username}
		if u.Email != nil {
			id.email, id.verified = *u.Email, u.Verified
		}
		return id, nil
	case auth.KindX:
		path := "/2/users/me"
		if slices.Contains(strings.Fields(prov.Scopes), "users.email") {
			path += "?user.fields=confirmed_email"
		}
		var u struct {
			Data struct {
				ID             any    `json:"id"`
				Username       string `json:"username"`
				ConfirmedEmail string `json:"confirmed_email"`
			} `json:"data"`
		}
		if err := s.apiGet(ctx, prov.Kind, path, token, &u); err != nil {
			return oauthIdentity{}, err
		}
		// X sends only an address its owner confirmed.
		return oauthIdentity{subject: idString(u.Data.ID), username: u.Data.Username, email: u.Data.ConfirmedEmail,
			verified: u.Data.ConfirmedEmail != ""}, nil
	}
	return oauthIdentity{}, errIdentity
}

// oauthRevokeTimeout bounds the revocations of one sign-in together.
const oauthRevokeTimeout = 3 * time.Second

// revokeToken asks the provider to forget the access token (best effort:
// the token was only used to read the identity, and the server never
// stores it).
func (s *authAPI) revokeToken(ctx context.Context, prov auth.OIDCProvider, secret, token, hint string) {
	e := s.endpointsOf(prov.Kind)
	var req *http.Request
	var err error
	switch prov.Kind {
	case auth.KindGitHub:
		// DELETE /applications/{client_id}/token, the app's own credentials
		// (it takes access tokens only; a refresh token dies with them).
		if secret == "" || hint != "access_token" {
			return
		}
		body, _ := json.Marshal(map[string]string{"access_token": token})
		req, err = http.NewRequestWithContext(ctx, http.MethodDelete,
			e.API+"/applications/"+url.PathEscape(prov.ClientID)+"/token", bytes.NewReader(body))
		if err == nil {
			req.Header.Set("Accept", "application/vnd.github+json")
			req.Header.Set("Content-Type", "application/json")
			req.SetBasicAuth(prov.ClientID, secret)
		}
	case auth.KindDiscord, auth.KindX:
		form := url.Values{"token": {token}, "token_type_hint": {hint}}
		if secret == "" {
			form.Set("client_id", prov.ClientID)
		}
		req, err = http.NewRequestWithContext(ctx, http.MethodPost, e.Revoke, strings.NewReader(form.Encode()))
		if err == nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if secret != "" {
				req.SetBasicAuth(url.QueryEscape(prov.ClientID), url.QueryEscape(secret))
			}
		}
	default:
		return
	}
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "qinqin")
	resp, err := s.oidcHTTPClient().Do(req)
	if err != nil {
		return
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}

package api

import (
	"errors"
	"net/http"
	"strconv"

	"qinqin/internal/auth"
)

// Personal access token management (docs/contracts/auth/tokens.json). Every
// route needs a full session: the rows carry no token rule, so tokenGate
// answers an access token 403 token_not_allowed first (a token never mints
// or lists tokens). Nothing here logs; the token string leaves the server
// once, in the create answer.

// requireTokenManager is the caller of the routes that manage credentials
// (tokens, passkeys, linked accounts): a person's full session, never an
// access token. Behind the router it reads the principal the route's access
// let through and refuses a token itself, whatever the row's token rule
// says (the token gate refuses one first on these noTok rows); the public
// provider completion calls it for its link and confirm steps, where it
// also answers 401 or the restriction's 403. allow names the restrictions the
// route lets through, as its row does.
func (s *authAPI) requireTokenManager(w http.ResponseWriter, r *http.Request, allow ...string) *auth.Principal {
	p := s.requirePrincipal(w, r, allow...)
	if p != nil && p.ViaToken() {
		writeError(w, http.StatusForbidden, "token_not_allowed", "Access tokens cannot be used on this route.")
		return nil
	}
	return p
}

// tokenCreateBody is the body of POST /api/account/tokens.
type tokenCreateBody struct {
	Name            string `json:"name"`
	Scope           string `json:"scope"`
	WorkspaceID     *int64 `json:"workspaceId"`
	ExpiresInDays   *int   `json:"expiresInDays"` // absent or null: the server's default lifetime
	CurrentPassword string `json:"currentPassword"`
	// Code is a current authenticator or recovery code, required from a user
	// who has an authenticator (#325).
	Code string `json:"code"`
	// PasskeyConfirmation replaces the password (#156).
	PasskeyConfirmation string `json:"passkeyConfirmation"`
}

// handleCreateToken mints a token: the form is checked (422
// invalid_token_request), the current password is required (403
// current_password_required / wrong_password, counted in reauth), then a
// current code from a user with an authenticator (403 code_invalid), creations
// spend the pat-create budget, and the answer is 201 {token, accessToken}
// with Cache-Control: no-store.
func (s *authAPI) handleCreateToken(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r)
	if p == nil {
		return
	}
	var req tokenCreateBody
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	life := s.tokenLifetime()
	days := life.DefaultDays
	if req.ExpiresInDays != nil {
		days = *req.ExpiresInDays
	}
	treq := auth.TokenRequest{Name: req.Name, Scope: req.Scope, WorkspaceID: req.WorkspaceID, ExpiresInDays: days, MaxDays: life.MaxDays}
	if !writeTokenRequestError(w, auth.ValidateTokenRequest(treq)) {
		return
	}
	if req.CurrentPassword == "" && req.PasskeyConfirmation == "" {
		writeError(w, http.StatusForbidden, "current_password_required", "Enter your current password to continue.")
		return
	}
	if ok, retry := s.authLimiter("pat-create").Allow(int64Key(p.User.ID)); !ok {
		s.logThrottled("pat-create")
		writeRateLimitedAs(w, retry, "new access tokens")
		return
	}
	if req.PasskeyConfirmation != "" {
		if !s.takePasskeyConfirmation(w, p, req.PasskeyConfirmation) {
			return
		}
		s.createToken(w, r, p, treq)
		return
	}
	refund, ok := s.reauth(w, p.User.ID)
	if !ok {
		return
	}
	var good bool
	err := s.withHashGate(r.Context(), func() error {
		var e error
		good, e = auth.VerifyUserPassword(r.Context(), s.db, p.User.ID, req.CurrentPassword)
		return e
	})
	switch {
	case err != nil && r.Context().Err() != nil:
		writeClientGone(w)
		return
	case errors.Is(err, errHashBusy):
		refund()
		writeBusy(w)
		return
	case err != nil:
		refund()
		writeInternal(w, r, err)
		return
	case !good:
		writeError(w, http.StatusForbidden, "wrong_password", "The current password is wrong.")
		return
	}
	refund()
	// A token outlives the session that made it: whoever holds a session and
	// the password must not mint one without the second factor (#325): an
	// authenticator code, or a recovery code when the second step is a
	// passkey (#156). A passkey confirmation above stands for both.
	if !s.ownSecondStep(w, r, p.User, req.Code) {
		return
	}
	s.createToken(w, r, p, treq)
}

// createToken mints the token once the caller is re-authenticated.
func (s *authAPI) createToken(w http.ResponseWriter, r *http.Request, p *auth.Principal, treq auth.TokenRequest) {
	token, info, err := auth.CreateToken(r.Context(), s.db, p.User.ID, treq)
	switch {
	case errors.Is(err, auth.ErrWorkspaceNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such workspace.")
		return
	case errors.Is(err, auth.ErrTokenLimit):
		writeError(w, http.StatusConflict, "token_limit", "You already have 20 access tokens. Revoke one first.")
		return
	case errors.Is(err, auth.ErrTokenRequest):
		writeTokenRequestError(w, err)
		return
	case err != nil:
		writeInternal(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, struct {
		Token       string         `json:"token"`
		AccessToken auth.TokenInfo `json:"accessToken"`
	}{token, info})
}

// writeTokenRequestError answers a *TokenRequestError as 422 and reports
// false; nil reports true.
func writeTokenRequestError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return true
	}
	var re *auth.TokenRequestError
	msg := "The access token request is invalid."
	if errors.As(err, &re) {
		msg = re.Message
	}
	writeError(w, http.StatusUnprocessableEntity, "invalid_token_request", msg)
	return false
}

// handleListTokens serves GET /api/account/tokens: the caller's tokens,
// newest first, never a token or a hash, with the server's token lifetime
// (defaultDays, maxDays) for the create form.
func (s *authAPI) handleListTokens(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r)
	if p == nil {
		return
	}
	list, err := auth.ListTokens(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	life := s.tokenLifetime()
	writeJSON(w, http.StatusOK, map[string]any{"accessTokens": list, "defaultDays": life.DefaultDays, "maxDays": life.MaxDays})
}

// handleRevokeToken serves DELETE /api/account/tokens/{id} (204); unknown
// and other users' ids are 404.
func (s *authAPI) handleRevokeToken(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r)
	if p == nil {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err == nil {
		err = auth.RevokeToken(r.Context(), s.db, p.User.ID, id)
	} else {
		err = auth.ErrTokenNotFound
	}
	switch {
	case errors.Is(err, auth.ErrTokenNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such access token.")
		return
	case err != nil:
		writeInternal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleRevokeAllTokens serves DELETE /api/account/tokens: revokes every personal access token of
// the caller at once; answers how many, {revoked: n}.
func (s *authAPI) handleRevokeAllTokens(w http.ResponseWriter, r *http.Request) {
	p := s.requireTokenManager(w, r)
	if p == nil {
		return
	}
	n, err := auth.RevokeAllTokens(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"revoked": n})
}

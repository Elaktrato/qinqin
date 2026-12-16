package api

import (
	"net/http"
	"sync"

	"qinqin/internal/netguard"
)

// authAPI is the sign-in and account security area: sign-in and its second step, passkeys, sign-in providers (OIDC), the
// account's password, sessions, two-step settings, access tokens, e-mail address and password reset
// (#417). It embeds the server for the state the areas share and owns its
// routes.
type authAPI struct {
	*server
	// ceremonies holds the passkey ceremonies in flight (#156).
	ceremonies ceremonyStore
	// oidcFlows holds the provider sign-ins in flight, their handoffs and
	// provider confirmations (#337); oidcRuntimes the discovered providers;
	// oidcPolicy guards the provider client (QINQIN_OIDC_ALLOW_PRIVATE).
	oidcFlows      oidcStore
	oidcRuntimes   oidcCache
	oidcPolicy     netguard.GuardPolicy
	oidcClientOnce sync.Once
	oidcClient     *http.Client
	// oauthEndpoints replaces the built-in adapters' endpoints (#343; tests
	// point them at a fake provider).
	oauthEndpoints map[string]OAuthEndpoints
	mailDownLog    sync.Once // logs the mail-outage sign-in refusal once per start
}

// routes is the area's part of the route table (server.routes).
func (s *authAPI) routes() []route {
	return []route{
		{"POST /api/auth/register", s.handleRegister, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/login", s.handleLogin, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/login/mfa", s.handleLoginMFA, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/login/mfa/email", s.handleLoginMFAEmail, accPublic, nil, noTok, ownServer},
		// Passkeys (#156, docs/contracts/auth/passkeys.json): sign-in and the
		// second step are public (client bucket; the finish also spends the
		// account bucket or the challenge's attempts); the account routes need
		// a full session of a person, never a token; own rows only (another
		// user's passkey id answers 404).
		{"POST /api/auth/passkey/begin", s.handlePasskeyLoginBegin, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/passkey/finish", s.handlePasskeyLoginFinish, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/login/mfa/passkey/begin", s.handleLoginMFAPasskeyBegin, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/login/mfa/passkey/finish", s.handleLoginMFAPasskeyFinish, accPublic, nil, noTok, ownServer},
		{"GET /api/account/passkeys", s.handleListPasskeys, accUser, nil, noTok, ownSelf},
		{"POST /api/account/passkeys/register/begin", s.handlePasskeyRegisterBegin, accUser, nil, noTok, ownSelf},
		{"POST /api/account/passkeys/register/finish", s.handlePasskeyRegisterFinish, accUser, nil, noTok, ownSelf},
		{"PATCH /api/account/passkeys/{id}", s.handleRenamePasskey, accUser, nil, noTok, ownObject},
		{"DELETE /api/account/passkeys/{id}", s.handleRemovePasskey, accUser, nil, noTok, ownObject},
		{"POST /api/account/passkeys/confirm/begin", s.handlePasskeyConfirmBegin, accSession, []string{restrictionTerms}, noTok, ownSelf},
		{"POST /api/account/passkeys/confirm/finish", s.handlePasskeyConfirmFinish, accSession, []string{restrictionTerms}, noTok, ownSelf},
		// Sign-in providers (#337, docs/contracts/auth/oidc.json): the flow,
		// the caller's linked accounts (another user's link answers 404) and
		// the administrator's provider settings.
		{"POST /api/auth/oidc/{slug}/start", s.handleOIDCStart, accPublic, nil, noTok, ownServer},
		{"GET /api/auth/oidc/callback", s.handleOIDCCallback, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/oidc/complete", s.handleOIDCComplete, accPublic, nil, noTok, ownServer},
		{"GET /api/account/oidc", s.handleListOIDC, accUser, nil, noTok, ownSelf},
		{"POST /api/account/oidc/{slug}/link", s.handleOIDCLinkStart, accUser, nil, noTok, ownSelf},
		{"POST /api/account/oidc/{slug}/confirm", s.handleOIDCConfirmStart, accUser, nil, noTok, ownSelf},
		{"DELETE /api/account/oidc/links/{id}", s.handleUnlinkOIDC, accUser, nil, noTok, ownObject},
		{"GET /api/admin/oidc/providers", s.handleAdminListOIDC, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/admin/oidc/providers", s.handleAdminCreateOIDC, accAdmin, nil, noTok, ownAdmin},
		{"PUT /api/admin/oidc/providers/{id}", s.handleAdminUpdateOIDC, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/oidc/providers/{id}", s.handleAdminDeleteOIDC, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/auth/email-login/start", s.handleEmailLoginStart, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/email-login/verify", s.handleEmailLoginVerify, accPublic, nil, noTok, ownServer},
		{"POST /api/auth/logout", s.handleLogout, accSession, []string{restrictionPasswordChange, restrictionMFAEnrollment, restrictionTerms}, noTok, ownSelf},
		{"POST /api/account/password", s.handleChangePassword, accSession, []string{restrictionPasswordChange}, noTok, ownSelf},
		{"GET /api/account/sessions", s.handleListSessions, accUser, nil, noTok, ownSelf},
		{"DELETE /api/account/sessions/{id}", s.handleRevokeSession, accUser, nil, noTok, ownObject},
		{"POST /api/account/sessions/revoke", s.handleRevokeSessions, accUser, nil, noTok, ownSelf},
		{"GET /api/account/tokens", s.handleListTokens, accUser, nil, noTok, ownSelf},
		{"POST /api/account/tokens", s.handleCreateToken, accUser, nil, noTok, ownWorkspace},
		{"DELETE /api/account/tokens", s.handleRevokeAllTokens, accUser, nil, noTok, ownSelf},
		{"DELETE /api/account/tokens/{id}", s.handleRevokeToken, accUser, nil, noTok, ownObject},
		{"GET /api/auth/options", s.handleAuthOptions, accPublic, nil, noTok, ownServer},
		{"POST /api/admin/users/{id}/reset-link", s.handleAdminResetLink, accAdmin, nil, noTok, ownAdmin},
		{"DELETE /api/admin/users/{id}/reset-link", s.handleAdminRevokeResetLink, accAdmin, nil, noTok, ownAdmin},
		{"POST /api/auth/reset/check", s.handleResetCheck, accPublic, nil, noTok, ownTicket},
		{"POST /api/auth/reset", s.handleReset, accPublic, nil, noTok, ownTicket},
		{"POST /api/auth/reset-request", s.handleResetRequest, accPublic, nil, noTok, ownServer},
		{"PUT /api/account/email", s.handlePutEmail, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"POST /api/account/email/verify", s.handleEmailVerify, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"POST /api/account/email/resend", s.handleEmailResend, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		// A pending change of a confirmed address (#378): the session reads
		// and cancels its own; the old address's link confirms or cancels.
		{"GET /api/account/email/change", s.handleGetEmailChange, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"DELETE /api/account/email/change", s.handleDeleteEmailChange, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"POST /api/auth/email-change/confirm", s.handleEmailChangeConfirm, accPublic, nil, noTok, ownTicket},
		{"POST /api/auth/email-change/cancel", s.handleEmailChangeCancel, accPublic, nil, noTok, ownTicket},
		{"GET /api/account/deletion-preview", s.handleAccountDeletionPreview, accSession, []string{restrictionTerms}, noTok, ownSelf},
		{"DELETE /api/account", s.handleDeleteAccount, accSession, []string{restrictionTerms}, noTok, ownSelf},
		{"POST /api/account/mfa/totp/setup", s.handleTOTPSetup, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"POST /api/account/mfa/totp/confirm", s.handleTOTPConfirm, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"DELETE /api/account/mfa/totp", s.handleTOTPDisable, accUser, nil, noTok, ownSelf},
		{"POST /api/account/mfa/recovery-codes", s.handleRecoveryCodes, accUser, nil, noTok, ownSelf},
		{"POST /api/account/mfa/email", s.handleMFAEmail, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"POST /api/account/mfa/email/confirm", s.handleMFAEmailConfirm, accSession, []string{restrictionMFAEnrollment}, noTok, ownSelf},
		{"POST /api/account/confirm/code", s.handleConfirmCode, accSession, []string{restrictionTerms}, noTok, ownSelf},
		{"GET /api/auth/me", s.handleMe, accSession, []string{restrictionPasswordChange, restrictionMFAEnrollment, restrictionTerms}, noTok, ownSelf},
		// The terms of use (#339): the account accepts the current version; a
		// session the terms restrict may, and is freed by it.
		{"POST /api/account/terms", s.handleAcceptTerms, accSession, []string{restrictionTerms}, noTok, ownSelf},
	}
}

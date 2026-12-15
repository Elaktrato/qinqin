package api

import (
	"errors"
	"net/http"

	"qinqin/internal/auth"
	"qinqin/internal/mail"
	"qinqin/internal/model"
)

// A provider sign-up: an unlinked provider account becomes a qinqin account
// (#337), or waits for an administrator in the approval mode (#379).

// oidcSignUp creates an account for an unlinked provider subject when the
// instance and the provider allow new accounts (auth.OIDCSignUpAdmit), or
// queues it in the approval mode. A provider account whose sign-up waits is
// told so (403 account_pending), whatever the mode is now.
func (s *authAPI) oidcSignUp(w http.ResponseWriter, r *http.Request, prov auth.OIDCProvider, h oidcEntry, device string) {
	notLinked := func() {
		writeError(w, http.StatusForbidden, "oidc_not_linked", "No qinqin account is linked to this provider account. Sign in another way and link it under Settings, Account.")
	}
	if waiting, err := auth.OIDCRequestWaiting(r.Context(), s.db, prov.ID, h.subject); err != nil {
		writeInternal(w, r, err)
		return
	} else if waiting {
		writeAccountPending(w)
		return
	}
	su := auth.OIDCSignUp{ProviderID: prov.ID, AllowSignup: prov.AllowSignup, Subject: h.subject,
		Username: h.username, Email: h.email, EmailVerified: h.emailVerified, Invite: h.invite, Groups: h.groups}
	adm, err := auth.OIDCSignUpAdmit(r.Context(), s.db, su)
	switch {
	case errors.Is(err, auth.ErrOIDCNotLinked):
		notLinked()
		return
	case errors.Is(err, auth.ErrOIDCAccountExists):
		writeError(w, http.StatusConflict, "provider_account_exists", "An account with this email address already exists. Sign in to it and link this provider under Settings, Account.")
		return
	case errors.Is(err, auth.ErrInviteInvalid):
		writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
		return
	case err != nil:
		writeInternal(w, r, err)
		return
	}
	// No new account or request during maintenance (#340): it would be a write.
	if refused, err := s.signInRefused(r.Context(), model.User{}); err != nil {
		writeInternal(w, r, err)
		return
	} else if refused {
		s.writeSignInMaintenance(w, r)
		return
	}
	if adm.Queue {
		s.queueOIDCSignUp(w, r, adm.Settings, su)
		return
	}
	u, err := auth.CreateOIDCSignUp(r.Context(), s.db, adm.Settings, su)
	if !writeOIDCSignUpError(w, r, err) {
		return
	}
	// The administrator's defaults for new accounts (#314).
	s.applyNewAccountDefaults(r.Context(), u.ID)
	s.oidcSession(w, r, prov, u, device)
}

// queueOIDCSignUp puts an admitted provider sign-up into the approval
// queue (#321) behind the same sign-up throttles as a password one, and
// answers 403 account_pending like a sign-in of a waiting sign-up.
func (s *authAPI) queueOIDCSignUp(w http.ResponseWriter, r *http.Request, set auth.Settings, su auth.OIDCSignUp) {
	if ok, retry := s.authLimiter("signup").Allow(clientKeyString(s.clientIP(r))); !ok {
		s.logThrottled("signup")
		writeRateLimitedAs(w, retry, "sign-ups")
		return
	}
	if ok, retry := s.authLimiter("signup-all").Allow("server"); !ok {
		s.logThrottled("signup-all")
		writeRateLimitedAs(w, retry, "sign-ups")
		return
	}
	err := auth.SubmitOIDCRegistration(r.Context(), s.db, set, su, mail.Language("", r.Header.Get("Accept-Language")))
	switch {
	case errors.Is(err, auth.ErrAccountPending):
		writeAccountPending(w)
	case errors.Is(err, auth.ErrQueueFull):
		writeError(w, http.StatusServiceUnavailable, "queue_full", queueFullMessage)
	case writeOIDCSignUpError(w, r, err):
		s.notifyRegistrationWaiting(r)
		writeAccountPending(w)
	}
}

// writeOIDCSignUpError answers the refusals a provider sign-up shares; true
// when err is nil and nothing was written.
func writeOIDCSignUpError(w http.ResponseWriter, r *http.Request, err error) bool {
	switch {
	case err == nil:
		return true
	case errors.Is(err, auth.ErrOIDCNotLinked):
		writeError(w, http.StatusForbidden, "oidc_not_linked", "No qinqin account is linked to this provider account. Sign in another way and link it under Settings, Account.")
	case errors.Is(err, auth.ErrOIDCEmailRequired):
		writeError(w, http.StatusUnprocessableEntity, "email_required", "An email address is required, and the provider did not send a usable one.")
	case errors.Is(err, auth.ErrInviteInvalid):
		writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
	case errors.Is(err, auth.ErrOIDCSubjectTaken):
		writeError(w, http.StatusConflict, "oidc_subject_taken", "This provider account is already linked to another qinqin account.")
	case errors.Is(err, auth.ErrUsernameTaken):
		writeError(w, http.StatusConflict, "username_taken", "That username is taken.")
	default:
		writeInternal(w, r, err)
	}
	return false
}

func writeAccountPending(w http.ResponseWriter) {
	writeError(w, http.StatusForbidden, "account_pending", accountPendingMessage)
}

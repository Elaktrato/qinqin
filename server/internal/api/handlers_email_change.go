package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"qinqin/internal/auth"
	"qinqin/internal/mail"
)

// Changing a confirmed address (#378, docs/contracts/auth/email-change.json):
// PUT /api/account/email starts a pending change; the old address consents
// through the link mailed to it (POST /api/auth/email-change/confirm, or
// cancels with /cancel), the new address is proven with the code mailed to
// it (POST /api/account/email/verify). The change applies when both agree.

const emailRemovalNowRequired = "This server now requires an email address, so it cannot be removed. The removal was cancelled."

const emailChangeLinkInvalid = "This link is not valid any more. If the change is still wanted, it has to be asked for again."

// emailChangeView is the pending change as the API shows it. NewEmail nil:
// the address is being removed.
type emailChangeView struct {
	NewEmail     *string `json:"newEmail"`
	NewConfirmed bool    `json:"newConfirmed"`
	OldConfirmed bool    `json:"oldConfirmed"`
	CreatedAt    string  `json:"createdAt"`
	ExpiresAt    string  `json:"expiresAt"`
}

func viewEmailChange(ch auth.EmailChange) *emailChangeView {
	return &emailChangeView{NewEmail: ch.NewEmail, NewConfirmed: ch.NewConfirmed, OldConfirmed: ch.OldConfirmed,
		CreatedAt: ch.CreatedAt.UTC().Format(time.RFC3339), ExpiresAt: ch.ExpiresAt.UTC().Format(time.RFC3339)}
}

// loadEmailChangeView is the user's pending change, nil when there is none.
func (s *server) loadEmailChangeView(ctx context.Context, userID int64) (*emailChangeView, error) {
	ch, err := auth.LoadEmailChange(ctx, s.db, userID)
	if errors.Is(err, auth.ErrNoEmailChange) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return viewEmailChange(ch), nil
}

// startEmailChange is the confirmed-address branch of PUT /api/account/email,
// after the re-authentication: without mail nothing can be asked, so nothing
// changes (409 mail_unavailable); at most three requests an hour per user
// (each mails the old address); then the change is stored, the old address
// gets the link and the new one its code.
func (s *server) startEmailChange(w http.ResponseWriter, r *http.Request, userID int64, oldEmail string, newEmail, newNorm *string) {
	ctx := r.Context()
	if !s.mailConfigured(ctx) {
		writeError(w, http.StatusConflict, "mail_unavailable", "A confirmed email address can only be changed when this server can send email. Ask an administrator.")
		return
	}
	if ok, retry := s.authLimiter("email-change").Allow(int64Key(userID)); !ok {
		s.logThrottled("email-change")
		writeRateLimitedAs(w, retry, "requests")
		return
	}
	token, ch, err := auth.StartEmailChange(ctx, s.db, userID, newEmail, newNorm)
	if err != nil {
		if !writeUserError(w, err) {
			writeInternal(w, r)
		}
		return
	}
	lang := r.Header.Get("Accept-Language")
	kind, address := mail.KindEmailRemoveConfirm, ""
	if newEmail != nil {
		kind, address = mail.KindEmailChangeConfirm, *newEmail
	}
	hours := int(auth.EmailChangeTTL / time.Hour)
	s.mail.Enqueue(mail.Job{Kind: kind, UserID: userID, To: oldEmail, AcceptLanguage: lang,
		Build: func(_ context.Context, cfg mail.Config) (mail.TemplateData, bool) {
			return mail.TemplateData{Link: cfg.PublicURL + "/email-change#t=" + token, Hours: hours, Address: address}, true
		}})
	verification := "none"
	if newEmail != nil {
		if err := s.startEmailVerification(ctx, userID, *newEmail, newNorm, lang); err != nil {
			writeInternal(w, r)
			return
		}
		verification = "sent"
	}
	writeJSON(w, http.StatusOK, map[string]any{"email": oldEmail, "emailVerified": true, "verification": verification, "emailChange": viewEmailChange(ch)})
}

// notifyEmailChanged tells the old address that a change was applied.
func (s *server) notifyEmailChanged(r *http.Request, out auth.EmailChangeOutcome) {
	if out.Completed && out.OldEmail != "" {
		s.notifyOldAddress(r, out.UserID, out.OldEmail, out.NewEmail == nil)
	}
}

// notifyOldAddress mails the address an account no longer has that it was
// changed, or removed (#447): no link, no code, no new address. Only when
// mail is configured.
func (s *server) notifyOldAddress(r *http.Request, userID int64, oldEmail string, removed bool) {
	if !s.mailConfigured(r.Context()) {
		return
	}
	kind := mail.KindEmailChanged
	if removed {
		kind = mail.KindEmailRemoved
	}
	s.mail.Enqueue(mail.Job{Kind: kind, UserID: userID, To: oldEmail, AcceptLanguage: r.Header.Get("Accept-Language")})
}

// handleGetEmailChange serves GET /api/account/email/change:
// {emailChange: {newEmail, newConfirmed, oldConfirmed, createdAt, expiresAt} | null}.
func (s *server) handleGetEmailChange(w http.ResponseWriter, r *http.Request) {
	p := s.requirePrincipal(w, r, restrictionMFAEnrollment)
	if p == nil {
		return
	}
	v, err := s.loadEmailChangeView(r.Context(), p.User.ID)
	if err != nil {
		writeInternal(w, r)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"emailChange": v})
}

// handleDeleteEmailChange serves DELETE /api/account/email/change: the
// session cancels its pending change (204, also when there is none).
func (s *server) handleDeleteEmailChange(w http.ResponseWriter, r *http.Request) {
	p := s.requirePrincipal(w, r, restrictionMFAEnrollment)
	if p == nil {
		return
	}
	if _, err := auth.CancelEmailChange(r.Context(), s.db, p.User.ID); err != nil {
		writeInternal(w, r)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// emailChangeLinkThrottle bounds the link routes per client (the tokens are
// 256-bit; the budget only bounds noise).
func (s *server) emailChangeLinkThrottle(w http.ResponseWriter, r *http.Request) bool {
	if ok, retry := s.authLimiter("email-change-link").Allow(clientKeyString(s.clientIP(r))); !ok {
		s.logThrottled("email-change-link")
		writeRateLimitedAs(w, retry, "attempts")
		return false
	}
	return true
}

// handleEmailChangeConfirm serves POST /api/auth/email-change/confirm
// {token}: the old address consents (once). 200 {status: "confirmed"} while
// the new address is still to be proven, {status: "changed"} when the
// change was applied; 400 token_invalid; 409 email_taken when another
// account proved the new address first (the change is dropped); 422
// email_required when a removal is no longer allowed because the email
// policy became "required" since it was asked for (#448: the change is
// dropped).
func (s *server) handleEmailChangeConfirm(w http.ResponseWriter, r *http.Request) {
	if !s.emailChangeLinkThrottle(w, r) {
		return
	}
	var req struct {
		Token string `json:"token"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	out, err := auth.ConfirmEmailChangeOld(r.Context(), s.db, req.Token)
	switch {
	case errors.Is(err, auth.ErrTokenInvalid), errors.Is(err, auth.ErrNoEmailChange):
		writeError(w, http.StatusBadRequest, "token_invalid", emailChangeLinkInvalid)
	case errors.Is(err, auth.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email_taken", "That email address is already in use.")
	case errors.Is(err, auth.ErrEmailRequired):
		writeError(w, http.StatusUnprocessableEntity, "email_required", emailRemovalNowRequired)
	case err != nil:
		writeInternal(w, r)
	case out.Completed:
		s.notifyEmailChanged(r, out)
		writeJSON(w, http.StatusOK, map[string]string{"status": "changed"})
	default:
		writeJSON(w, http.StatusOK, map[string]string{"status": "confirmed"})
	}
}

// handleEmailChangeCancel serves POST /api/auth/email-change/cancel {token}:
// the old address cancels the change (also after confirming it, until it
// is applied). 200 {status: "cancelled"}; 400 token_invalid.
func (s *server) handleEmailChangeCancel(w http.ResponseWriter, r *http.Request) {
	if !s.emailChangeLinkThrottle(w, r) {
		return
	}
	var req struct {
		Token string `json:"token"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	_, err := auth.CancelEmailChangeByToken(r.Context(), s.db, req.Token)
	switch {
	case errors.Is(err, auth.ErrTokenInvalid):
		writeError(w, http.StatusBadRequest, "token_invalid", emailChangeLinkInvalid)
	case err != nil:
		writeInternal(w, r)
	default:
		writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
	}
}

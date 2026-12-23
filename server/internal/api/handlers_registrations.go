package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"qinqin/internal/auth"
	"qinqin/internal/mail"
	"qinqin/internal/offsite"
)

// The registration approval queue (#321, docs/contracts/auth/registrations.json).

const queueFullMessage = "Too many sign-ups are waiting for approval. Try again later."

// queueRegistration finishes a sign-up in approval mode once the mode, the
// invite, the username, the password policy and the address format have
// passed: the honeypot, the sign-up throttles, the hash, the queue. It always
// answers 202 {"status":"pending"} on success, and the same for a bot that
// filled the honeypot (nothing is stored then).
func (s *server) queueRegistration(w http.ResponseWriter, r *http.Request, req credentials, nu auth.NewUser) {
	pending := func() { writeJSON(w, http.StatusAccepted, map[string]string{"status": "pending"}) }
	if req.Website != "" {
		pending()
		return
	}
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
	// A non-empty invite here is one InviteQueues sent to the queue (a
	// group admin's): it is spent with the insert.
	err := s.withHashGate(r.Context(), func() error {
		nu.Hash = s.hash.hash(req.Password)
		return nil
	})
	if err == nil {
		err = auth.SubmitRegistration(r.Context(), s.db, nu, mail.Language("", r.Header.Get("Accept-Language")), req.Invite)
	}
	switch {
	case err != nil && r.Context().Err() != nil:
		writeClientGone(w)
	case errors.Is(err, errHashBusy):
		writeBusy(w)
	case errors.Is(err, auth.ErrUsernameTaken):
		writeError(w, http.StatusConflict, "username_taken", "That username is taken.")
	case errors.Is(err, auth.ErrInviteInvalid):
		writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
	case errors.Is(err, auth.ErrQueueFull):
		writeError(w, http.StatusServiceUnavailable, "queue_full", queueFullMessage)
	case err != nil:
		writeInternal(w, r, err)
	default:
		s.notifyRegistrationWaiting(r)
		pending()
	}
}

// notifyRegistrationWaiting mails the active administrators with a
// confirmed address that sign-ups wait, naming nobody, at most once an hour
// for the server (the signup-notify bucket); the app shows the count anyway.
func (s *server) notifyRegistrationWaiting(r *http.Request) {
	ctx := r.Context()
	if !s.mailConfigured(ctx) {
		return
	}
	if ok, _ := s.authLimiter("signup-notify").Allow("server"); !ok {
		return
	}
	to, err := offsite.AdminRecipients(ctx, s.db)
	if err != nil {
		log.Printf("registration: admin notice: %v", err)
		return
	}
	for _, a := range to {
		s.mail.Enqueue(mail.Job{Kind: mail.KindRegistrationWaiting, UserID: a.UserID, To: a.Email})
	}
}

// handleListRegistrations serves GET /api/admin/registrations: the sign-ups waiting for an
// administrator's approval ({requests}) and how many may wait at once ({max}).
func (s *adminAPI) handleListRegistrations(w http.ResponseWriter, r *http.Request) {
	list, err := auth.ListRegistrations(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"requests": list, "max": auth.MaxWaitingRegistrations})
}

// decisionMessage cleans an administrator's message: CRLF to LF, trimmed,
// at most MaxDecisionMessageRunes, no control characters but line breaks
// and tabs. false means a 422 invalid_message was written.
func decisionMessage(w http.ResponseWriter, raw string) (string, bool) {
	msg := strings.TrimSpace(strings.ReplaceAll(raw, "\r\n", "\n"))
	ok := utf8.ValidString(msg) && utf8.RuneCountInString(msg) <= auth.MaxDecisionMessageRunes
	for _, c := range msg {
		if unicode.IsControl(c) && c != '\n' && c != '\t' {
			ok = false
		}
	}
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, "invalid_message", "The message is limited to 500 characters of plain text.")
		return "", false
	}
	return msg, true
}

func registrationID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeNoRegistration(w)
		return 0, false
	}
	return id, true
}

func writeNoRegistration(w http.ResponseWriter) {
	writeError(w, http.StatusNotFound, "not_found", "No such sign-up.")
}

// sendDecision queues the decision mail when one is due.
func (s *adminAPI) sendDecision(kind mail.Kind, userID int64, dec auth.Decision, message string) {
	if !dec.Notified || dec.Email == nil {
		return
	}
	if kind == mail.KindRegistrationApproved && dec.Provider != "" {
		kind = mail.KindRegistrationApprovedProvider
	}
	s.mail.Enqueue(mail.Job{Kind: kind, UserID: userID, To: *dec.Email, AcceptLanguage: dec.Language,
		Data: mail.TemplateData{Message: message, Provider: dec.Provider}})
}

// handleApproveRegistration serves POST /api/admin/registrations/{id}/approve {groupIds?,
// message?}: an administrator approves a pending sign-up, which creates the account, adds it to the
// given groups and, when mail works, tells the person; 201 {user, notified}.
func (s *adminAPI) handleApproveRegistration(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	id, ok := registrationID(w, r)
	if !ok {
		return
	}
	var req struct {
		GroupIDs []int64 `json:"groupIds"`
		Message  string  `json:"message"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	msg, ok := decisionMessage(w, req.Message)
	if !ok {
		return
	}
	u, dec, err := auth.ApproveRegistration(r.Context(), s.db, admin.ID, id, req.GroupIDs, s.mailConfigured(r.Context()))
	switch {
	case errors.Is(err, auth.ErrRequestNotFound):
		writeNoRegistration(w)
	case errors.Is(err, auth.ErrGroupNotFound):
		writeNoGroup(w)
	case errors.Is(err, auth.ErrUsernameTaken):
		writeError(w, http.StatusConflict, "username_taken", "That username is taken.")
	case errors.Is(err, auth.ErrOIDCProviderDisabled):
		writeError(w, http.StatusConflict, "oidc_provider_disabled", "The sign-in provider of this sign-up is turned off, so the account could not sign in. Turn it on again, or deny the sign-up.")
	case errors.Is(err, auth.ErrOIDCProviderNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such sign-in provider.")
	case errors.Is(err, auth.ErrOIDCSubjectTaken):
		writeError(w, http.StatusConflict, "oidc_subject_taken", "This provider account is already linked to another qinqin account.")
	case err != nil:
		writeInternal(w, r, err)
	default:
		s.sendDecision(mail.KindRegistrationApproved, u.ID, dec, msg)
		writeJSON(w, http.StatusCreated, map[string]any{"user": u, "notified": dec.Notified})
	}
}

// handleDenyRegistration serves POST /api/admin/registrations/{id}/deny
// {message?}: 200 {notified}; the request is deleted.
func (s *adminAPI) handleDenyRegistration(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	id, ok := registrationID(w, r)
	if !ok {
		return
	}
	var req struct {
		Message string `json:"message"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	msg, ok := decisionMessage(w, req.Message)
	if !ok {
		return
	}
	dec, err := auth.DenyRegistration(r.Context(), s.db, admin.ID, id, s.mailConfigured(r.Context()))
	switch {
	case errors.Is(err, auth.ErrRequestNotFound):
		writeNoRegistration(w)
	case err != nil:
		writeInternal(w, r, err)
	default:
		s.sendDecision(mail.KindRegistrationDenied, 0, dec, msg)
		writeJSON(w, http.StatusOK, map[string]any{"notified": dec.Notified})
	}
}

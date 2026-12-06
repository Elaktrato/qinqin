package api

import (
	"errors"
	"net/http"
	"strconv"

	"qinqin/internal/auth"
	"qinqin/internal/mail"
)

// Bulk account actions (#316, docs/contracts/auth/admin-bulk.json): require a
// password change at the next sign-in and/or sign people out, for every
// account ("sign everyone out") or a selection.

// bulkScopeBody is the scope of a bulk request: {"all": true},
// {"userIds": [...]} or {"groupId": n} (the group's active members, #313).
type bulkScopeBody struct {
	All     bool    `json:"all"`
	UserIDs []int64 `json:"userIds"`
	GroupID int64   `json:"groupId"`
}

func (b bulkScopeBody) scope() auth.BulkScope {
	return auth.BulkScope{All: b.All, UserIDs: b.UserIDs, GroupID: b.GroupID}
}

// writeBulkScopeError answers a scope that cannot be resolved; false for
// any other error.
func writeBulkScopeError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, auth.ErrBulkSelection):
		writeError(w, http.StatusUnprocessableEntity, "invalid_selection", "Choose all accounts, 1 to 1000 different accounts or a group with members, and at least one action.")
	case errors.Is(err, auth.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such user.")
	case errors.Is(err, auth.ErrBulkGroupNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such group.")
	default:
		return false
	}
	return true
}

// handleAdminBulkPreview serves POST /api/admin/users/bulk/preview {scope}:
// what a bulk action would reach, for the confirmation. It changes nothing.
func (s *server) handleAdminBulkPreview(w http.ResponseWriter, r *http.Request) {
	ap := s.requireAdminPrincipal(w, r)
	if ap == nil {
		return
	}
	var req struct {
		Scope bulkScopeBody `json:"scope"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	p, err := auth.PreviewBulk(r.Context(), s.db, ap.User.ID, ap.SessionID, req.Scope.scope())
	if err != nil {
		if !writeBulkScopeError(w, err) {
			writeInternal(w, r)
		}
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, struct {
		auth.BulkPreview
		Mail mailView `json:"mail"`
	}{p, mailView{s.mailConfigured(r.Context())}})
}

// handleAdminBulk serves POST /api/admin/users/bulk: {scope,
// requirePasswordChange, signOut, revokeTokens, notify} plus the acting
// administrator's re-authentication. The scope is checked before the
// re-authentication (a refusal spends no attempt); then the per-admin
// admin-bulk budget; then one transaction.
func (s *server) handleAdminBulk(w http.ResponseWriter, r *http.Request) {
	ap := s.requireAdminPrincipal(w, r)
	if ap == nil {
		return
	}
	var req struct {
		Scope                 bulkScopeBody `json:"scope"`
		RequirePasswordChange bool          `json:"requirePasswordChange"`
		SignOut               bool          `json:"signOut"`
		RevokeTokens          bool          `json:"revokeTokens"`
		Notify                bool          `json:"notify"`
		CurrentPassword       string        `json:"currentPassword"`
		Code                  string        `json:"code"`
		PasskeyConfirmation   string        `json:"passkeyConfirmation"`
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	if !req.RequirePasswordChange && !req.SignOut {
		writeBulkScopeError(w, auth.ErrBulkSelection)
		return
	}
	scope := req.Scope.scope()
	if _, err := auth.ResolveBulkTargets(r.Context(), s.db, scope); err != nil {
		if !writeBulkScopeError(w, err) {
			writeInternal(w, r)
		}
		return
	}
	if !s.requireAdminReauth(w, r, ap.User.ID, req.CurrentPassword, req.Code, req.PasskeyConfirmation) {
		return
	}
	l := s.authLimiter("admin-bulk")
	if allowed, retry := l.Allow(strconv.FormatInt(ap.User.ID, 10)); !allowed {
		s.logThrottled("admin-bulk")
		writeRateLimitedAs(w, retry, "bulk actions")
		return
	}
	res, err := s.users.Bulk(r.Context(), ap.User.ID, ap.SessionID, scope, auth.BulkAction{
		RequireChange: req.RequirePasswordChange, SignOut: req.SignOut || req.RequirePasswordChange, RevokeTokens: req.RevokeTokens})
	if err != nil {
		if !writeBulkScopeError(w, err) {
			writeInternal(w, r)
		}
		return
	}
	queued := 0
	if req.Notify && s.mailConfigured(r.Context()) && len(res.Notify) > 0 {
		queued = len(res.Notify)
		s.notifyBulk(res.Notify, req.RequirePasswordChange, req.RevokeTokens || req.RequirePasswordChange, r.Header.Get("Accept-Language"))
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"users": res.Users, "sessions": res.Sessions, "tokens": res.Tokens,
		"skippedSelf": res.SkippedSelf, "skippedPasswordless": res.SkippedPasswordless, "emailsQueued": queued,
	})
}

// notifyBulk queues the notification mails in the background: the queue
// holds 100 mails, so a large action waits for room instead of dropping
// them; the mail service's hourly cap still applies (dropped and logged
// without addresses). Never blocks the request.
func (s *server) notifyBulk(targets []auth.MailTarget, requireChange, tokens bool, acceptLanguage string) {
	kind := mail.KindSignedOut
	switch {
	case requireChange:
		kind = mail.KindPasswordChangeRequired
	case tokens:
		kind = mail.KindSignedOutTokens
	}
	s.goBackground(func() {
		for _, t := range targets {
			if !s.mail.EnqueueWait(s.bg, mail.Job{Kind: kind, UserID: t.UserID, To: t.Email, AcceptLanguage: acceptLanguage}) {
				return
			}
		}
	})
}

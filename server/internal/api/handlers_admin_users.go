package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"qinqin/internal/auth"
	"qinqin/internal/model"
)

// userTarget parses {id}; false means a 404 was written.
func userTarget(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusNotFound, "not_found", "No such user.")
		return 0, false
	}
	return id, true
}

// writeUserError maps the admin user errors to responses; false when err
// is none of them (the caller answers 500).
func writeUserError(w http.ResponseWriter, err error) bool {
	switch {
	case errors.Is(err, auth.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "not_found", "No such user.")
	case errors.Is(err, auth.ErrLastAdmin):
		writeError(w, http.StatusConflict, "last_admin", "The last administrator cannot be removed. Make someone else an administrator first.")
	case errors.Is(err, auth.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email_taken", "That email address is already in use.")
	default:
		return false
	}
	return true
}

// adminProof is the acting administrator's re-authentication, embedded in the
// body of every re-authenticated admin route: a passkey confirmation; or the
// password plus the second step as code; or (#367, design §12) a fresh
// sign-in at the administrator's linked account plus the same code unless
// that provider is trusted for two-step sign-in.
type adminProof struct {
	CurrentPassword      string `json:"currentPassword"`
	Code                 string `json:"code"` // authenticator or recovery code, for admins who have one
	PasskeyConfirmation  string `json:"passkeyConfirmation"`
	ProviderConfirmation string `json:"providerConfirmation"`
}

// readAdminProof reads a body that carries nothing but the proof; an empty
// body is no proof (422 password_required follows), a malformed one (an
// unknown member too) a 400, decoded as decodeBody does (#411).
func readAdminProof(w http.ResponseWriter, r *http.Request) (adminProof, bool) {
	var proof adminProof
	body, ok := readBody(w, r, maxAuthBody)
	if !ok {
		return proof, false
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return proof, true
	}
	return proof, decodeJSON(w, body, &proof, true)
}

// requireAdminReauthBody reads a body that carries nothing but the proof and
// re-authenticates the acting administrator with it (requireAdminReauth).
func (s *server) requireAdminReauthBody(w http.ResponseWriter, r *http.Request, adminID int64) bool {
	proof, ok := readAdminProof(w, r)
	return ok && s.requireAdminReauth(w, r, adminID, proof)
}

// auditPackID is a pack id or language code as an activity-log value: an
// id chosen by whoever built the pack, cut to the log's value limit.
func auditPackID(id string) string {
	if len(id) > 64 {
		return id[:64]
	}
	return id
}

// auditUninstall writes the pack_uninstalled row of an uninstall (#367).
func (s *server) auditUninstall(r *http.Request, adminID int64, kind, packID string) error {
	return auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "pack_uninstalled", ActorID: adminID,
		Detail: map[string]any{"kind": kind, "packId": auditPackID(packID)}})
}

// auditInstall writes the pack_installed row of an install (#583): an
// upload, a staged upload or a fetched catalogue pack. packID is the
// registry id, the one an uninstall names. It runs once the import
// committed; when the row fails the pack stays installed, and the caller
// says so where it can: the upload route answers 500 (as the uninstall
// does), a staged install shows a warning, a fetch logs it (its progress
// has no place for one). An import whose data committed but whose licence
// texts failed (packs.Import's error after the commit) is reported as a
// failure and not audited; the next install of the pack writes the row.
func (s *server) auditInstall(ctx context.Context, adminID int64, kind, packID string) error {
	return auth.Audit(ctx, s.db, auth.AuditEvent{Action: "pack_installed", ActorID: adminID,
		Detail: map[string]any{"kind": kind, "packId": auditPackID(packID)}})
}

// requireAdminReauth re-authenticates the acting administrator before a
// destructive action (granting admin, creating an administrator, deleting
// another user, disabling an account, requiring a new password, signing an
// account out, removing a picture or a group member, issuing a reset link,
// resetting another user's two-step sign-in, a server backup, the bulk
// actions): a stolen admin session alone, or with a phished password, cannot
// do these. A passkey confirmation of this session (403
// confirmation_invalid); or a linked-account confirmation of this session
// (403 confirmation_invalid), with the second step below unless the provider
// is trusted for two-step sign-in; or first the password: empty is 422
// password_required (nothing counted), wrong is 403 wrong_password through
// the reauth limiter, which a right password refunds. Then the account's
// second step, whatever it is (#330 review accounts-1): for an administrator
// with an authenticator a current authenticator or unused recovery code, for
// one whose second step is a passkey an unused recovery code (403
// code_invalid, both through the per-user "reauth-code" budget, separate from
// the sign-in code budget). An administrator whose only second step is the
// emailed code, or who has none, gives the password alone (sending a code
// here would make the mailbox the proof). False: a response was written.
func (s *server) requireAdminReauth(w http.ResponseWriter, r *http.Request, adminID int64, proof adminProof) bool {
	if proof.PasskeyConfirmation != "" || proof.ProviderConfirmation != "" {
		p := principalOf(r)
		if p.User.ID != adminID {
			writeError(w, http.StatusForbidden, "confirmation_invalid", "The confirmation has expired or was already used. Confirm again.")
			return false
		}
		if proof.PasskeyConfirmation != "" {
			return s.takePasskeyConfirmation(w, p, proof.PasskeyConfirmation)
		}
		twoFactor, ok := s.takeProviderConfirmation(w, p, proof.ProviderConfirmation)
		if !ok {
			return false
		}
		return twoFactor || s.adminSecondStep(w, r, adminID, proof.Code)
	}
	if !s.requireAdminPassword(w, r, adminID, proof.CurrentPassword) {
		return false
	}
	return s.adminSecondStep(w, r, adminID, proof.Code)
}

// adminSecondStep is the second step of requireAdminReauth: true for an
// administrator without an authenticator or passkey.
func (s *server) adminSecondStep(w http.ResponseWriter, r *http.Request, adminID int64, code string) bool {
	st, err := auth.LoadMFAState(r.Context(), s.db, adminID)
	if err != nil {
		writeInternal(w, r, err)
		return false
	}
	switch {
	case st.TOTP:
		return s.adminReauthCodeOK(w, r, adminID, code)
	case st.Passkeys > 0:
		refund, ok := s.codeBudgetNamed(w, int64Key(adminID), "reauth-code", "reauth-code-day")
		if !ok {
			return false
		}
		if err := auth.UseRecoveryCode(r.Context(), s.db, adminID, code); err != nil {
			if errors.Is(err, auth.ErrRecoveryInvalid) {
				writeError(w, http.StatusForbidden, "code_invalid", "That code is not right.")
			} else {
				writeInternal(w, r, err)
			}
			return false
		}
		refund()
	}
	return true
}

// requireAdminPassword is the password step of requireAdminReauth.
func (s *server) requireAdminPassword(w http.ResponseWriter, r *http.Request, adminID int64, password string) bool {
	if password == "" {
		writeError(w, http.StatusUnprocessableEntity, "password_required", "Enter your own password to confirm this action.")
		return false
	}
	refund, ok := s.reauth(w, adminID)
	if !ok {
		return false
	}
	var good bool
	err := s.withHashGate(r.Context(), func() error {
		var e error
		good, e = auth.VerifyUserPassword(r.Context(), s.db, adminID, password)
		return e
	})
	switch {
	case err != nil && r.Context().Err() != nil:
		writeClientGone(w)
		return false
	case errors.Is(err, errHashBusy):
		refund()
		writeBusy(w)
		return false
	case err != nil:
		refund()
		writeInternal(w, r, err)
		return false
	case !good:
		writeError(w, http.StatusForbidden, "wrong_password", "Your password is wrong.")
		return false
	}
	refund()
	return true
}

func (s *adminAPI) hideStoredEmail(r *http.Request) bool {
	set, err := auth.LoadSettings(r.Context(), s.db)
	return err == nil && set.EmailPolicy == "off"
}

// handleAdminListUsers serves GET /api/admin/users: every account ({users}) for the administrator's
// user list; stored email addresses are left out while the server's email policy is off.
func (s *adminAPI) handleAdminListUsers(w http.ResponseWriter, r *http.Request) {
	list, err := s.users.ListUsers(r.Context(), s.hideStoredEmail(r))
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": list})
}

// handleAdminGetUser serves GET /api/admin/users/{id}: one account as the user list shows it, for
// the administrator's user page; 404 for an unknown user.
func (s *adminAPI) handleAdminGetUser(w http.ResponseWriter, r *http.Request) {
	id, ok := userTarget(w, r)
	if !ok {
		return
	}
	u, err := s.users.GetUser(r.Context(), id, s.hideStoredEmail(r))
	if err != nil {
		if !writeUserError(w, err) {
			writeInternal(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// handleAdminCreateUser serves POST /api/admin/users: the new account has a
// temporary password and must change it at the first sign-in; an email an
// administrator entered counts as verified. Creating an administrator
// (admin: true) is granting admin and needs requireAdminReauth.
func (s *adminAPI) handleAdminCreateUser(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	var req struct {
		Username string  `json:"username"`
		Password string  `json:"password"`
		Email    *string `json:"email"`
		Admin    bool    `json:"admin"`
		// Creating an administrator is granting admin: re-authentication.
		adminProof // the acting administrator's re-authentication
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	req.Username = auth.NormalizeUsername(req.Username)
	if req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "Username and password are required.")
		return
	}
	if err := auth.CheckNewUsername(r.Context(), s.db, req.Username); err != nil {
		switch {
		case errors.Is(err, auth.ErrInvalidUsername):
			writeError(w, http.StatusUnprocessableEntity, "invalid_username", auth.PolicyReason(err))
		case errors.Is(err, auth.ErrUsernameTaken):
			writeError(w, http.StatusConflict, "username_taken", "That username is taken.")
		default:
			writeInternal(w, r, err)
		}
		return
	}
	if !s.checkNewPassword(w, r, req.Username, req.Password) {
		return
	}
	if req.Admin && !s.requireAdminReauth(w, r, admin.ID, req.adminProof) {
		return
	}
	set, err := auth.LoadSettings(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	nu := auth.NewUser{Username: req.Username, Admin: req.Admin, MustChange: true, EmailVerified: true}
	if !s.applyEmail(w, r, set.EmailPolicy, req.Email, &nu, 0) {
		return
	}
	err = s.withHashGate(r.Context(), func() error {
		nu.Hash = s.hash.hash(req.Password)
		return nil
	})
	var created model.User
	if err == nil {
		created, err = s.users.Create(r.Context(), admin.ID, nu)
	}
	switch {
	case err != nil && r.Context().Err() != nil:
		writeClientGone(w)
	case errors.Is(err, errHashBusy):
		writeBusy(w)
	case errors.Is(err, auth.ErrUsernameTaken):
		writeError(w, http.StatusConflict, "username_taken", "That username is taken.")
	case err != nil && writeUserError(w, err):
	case err != nil:
		writeInternal(w, r, err)
	default:
		s.applyNewAccountDefaults(r.Context(), created.ID) // #314
		u, gerr := s.users.GetUser(r.Context(), created.ID, false)
		if gerr != nil {
			writeInternal(w, r, gerr)
			return
		}
		writeJSON(w, http.StatusCreated, u)
	}
}

// handleAdminPatchUser serves PATCH /api/admin/users/{id} with any of
// admin, disabled, email (string or null) and mustChangePassword (true only).
func (s *adminAPI) handleAdminPatchUser(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	id, ok := userTarget(w, r)
	if !ok {
		return
	}
	var req struct {
		Admin              *bool           `json:"admin"`
		Disabled           *bool           `json:"disabled"`
		Email              json.RawMessage `json:"email"`
		MustChangePassword *bool           `json:"mustChangePassword"`
		adminProof                         // the acting administrator's re-authentication
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	ctx := r.Context()
	if req.MustChangePassword != nil && !*req.MustChangePassword {
		writeError(w, http.StatusUnprocessableEntity, "invalid_request", "A password change can be required, not cancelled.")
		return
	}
	if req.Disabled != nil && *req.Disabled && id == admin.ID {
		writeError(w, http.StatusConflict, "self_target", "You cannot disable your own account.")
		return
	}
	target, err := s.users.GetUser(ctx, id, false)
	if err != nil {
		if !writeUserError(w, err) {
			writeInternal(w, r, err)
		}
		return
	}
	var email, emailNorm *string
	setEmail := req.Email != nil
	if setEmail {
		set, err := auth.LoadSettings(ctx, s.db)
		if err != nil {
			writeInternal(w, r, err)
			return
		}
		var given *string
		if string(req.Email) != "null" {
			given = new(string)
			if err := json.Unmarshal(req.Email, given); err != nil {
				writeError(w, http.StatusBadRequest, "bad_request", "Malformed request body.")
				return
			}
		}
		var nu auth.NewUser
		if !s.applyEmail(w, r, set.EmailPolicy, given, &nu, id) {
			return
		}
		email, emailNorm = nu.Email, nu.EmailNorm
	}
	fail := func(err error) {
		if !writeUserError(w, err) {
			writeInternal(w, r, err)
		}
	}
	if userPatchNeedsReauth(target.Admin, id == admin.ID, userPatchChange{Admin: req.Admin, Disabled: req.Disabled, SetEmail: setEmail,
		ForceReset: req.MustChangePassword != nil && *req.MustChangePassword}) &&
		!s.requireAdminReauth(w, r, admin.ID, req.adminProof) {
		return
	}
	// Every field in one transaction: a refusal changes nothing.
	if err := s.users.Patch(ctx, admin.ID, id, auth.UserPatch{
		Admin: req.Admin, Disabled: req.Disabled, SetEmail: setEmail, Email: email, EmailNorm: emailNorm,
		ForceReset: req.MustChangePassword != nil && *req.MustChangePassword}); err != nil {
		fail(err)
		return
	}
	u, err := s.users.GetUser(ctx, id, s.hideStoredEmail(r))
	if err != nil {
		fail(err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// handleAdminRevokeSessions serves POST /api/admin/users/{id}/sessions/revoke
// {adminProof}: signing an account out everywhere re-authenticates the acting
// administrator (#367, design §12), like every action that signs someone out.
func (s *adminAPI) handleAdminRevokeSessions(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	id, ok := userTarget(w, r)
	if !ok {
		return
	}
	proof, ok := readAdminProof(w, r)
	if !ok || !s.requireAdminReauth(w, r, admin.ID, proof) {
		return
	}
	n, err := s.users.RevokeAllSessions(r.Context(), admin.ID, id)
	if err != nil {
		if !writeUserError(w, err) {
			writeInternal(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"revoked": n})
}

// handleAdminResetMFA serves POST /api/admin/users/{id}/mfa/reset
// {currentPassword, code?}: the lockout recovery for a user who lost their
// authenticator and recovery codes. It needs the administrator's own password
// like every destructive admin action and, from an administrator who has an
// authenticator, a current authenticator or recovery code too (403
// code_invalid), as the server backup does: removing someone's second step
// must not need less than a stolen session and a password. Not for oneself
// (Settings, Account does that with the user's own factors).
func (s *adminAPI) handleAdminResetMFA(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	id, ok := userTarget(w, r)
	if !ok {
		return
	}
	var req struct {
		adminProof // the acting administrator's re-authentication
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	if id == admin.ID {
		writeError(w, http.StatusConflict, "self_target", "You cannot reset your own two-factor authentication here. Use Settings, Account.")
		return
	}
	if !s.requireAdminReauth(w, r, admin.ID, req.adminProof) {
		return
	}
	if err := s.users.ResetUserMFA(r.Context(), admin.ID, id); err != nil {
		if !writeUserError(w, err) {
			writeInternal(w, r, err)
		}
		return
	}
	s.authArea.ceremonies.dropUser(id) // passkey ceremonies and confirmations in flight die with the reset
	w.WriteHeader(http.StatusNoContent)
}

// handleAdminDeletionPreview serves GET /api/admin/users/{id}/deletion-preview: what deleting the
// user would remove (counts of their data), shown to the administrator before they confirm.
func (s *adminAPI) handleAdminDeletionPreview(w http.ResponseWriter, r *http.Request) {
	id, ok := userTarget(w, r)
	if !ok {
		return
	}
	s.writePreview(w, r, id)
}

func (s *server) writePreview(w http.ResponseWriter, r *http.Request, id int64) {
	p, err := auth.DeletionPreview(r.Context(), s.db, id)
	if err != nil {
		if !writeUserError(w, err) {
			writeInternal(w, r, err)
		}
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// handleAdminDeleteUser serves DELETE /api/admin/users/{id} {confirm: the username, and the
// administrator's re-authentication}: an administrator deletes the account and all its data; 204.
// 422 confirm_mismatch unless confirm is the exact username, the re-authentication's refusals
// (adminProof), 404 for an unknown user, 409 last_admin for the last administrator; an
// administrator cannot delete themselves here (409 self_target: Settings -> Account does that, with
// re-authentication).
func (s *adminAPI) handleAdminDeleteUser(w http.ResponseWriter, r *http.Request) {
	admin := userOf(r)
	id, ok := userTarget(w, r)
	if !ok {
		return
	}
	var req struct {
		Confirm    string `json:"confirm"`
		adminProof        // the acting administrator's re-authentication
	}
	if !decodeBody(w, r, &req, maxAuthBody, true) {
		return
	}
	target, err := s.users.GetUser(r.Context(), id, false)
	if err != nil {
		if !writeUserError(w, err) {
			writeInternal(w, r, err)
		}
		return
	}
	if id == admin.ID {
		writeError(w, http.StatusConflict, "self_target", "You cannot delete your own account here. Use Settings, Account.")
		return
	}
	if req.Confirm != target.Username {
		writeError(w, http.StatusUnprocessableEntity, "confirm_mismatch", "Type the username exactly to confirm.")
		return
	}
	if !s.requireAdminReauth(w, r, admin.ID, req.adminProof) {
		return
	}
	if err := s.users.DeleteUser(r.Context(), admin.ID, id, s.dataDir); err != nil {
		if !writeUserError(w, err) {
			writeInternal(w, r, err)
		}
		return
	}
	s.restores.discardUser(id)
	s.authArea.ceremonies.dropUser(id)
	s.offlineSweep() // the personal dictionaries' offline files leave the disk (#455)
	w.WriteHeader(http.StatusNoContent)
}

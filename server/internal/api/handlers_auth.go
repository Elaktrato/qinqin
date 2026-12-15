package api

import (
	"context"
	"errors"
	"log"
	"net/http"
	"slices"

	"qinqin/internal/auth"
	"qinqin/internal/metrics"
	"qinqin/internal/model"
)

// credentials is the request body of /api/auth/register and /api/auth/login.
type credentials struct {
	Username   string  `json:"username"`
	Password   string  `json:"password"`
	DeviceName string  `json:"deviceName"` // login only; a client's own label for the session
	Email      *string `json:"email"`      // register only
	Invite     string  `json:"invite"`     // register only: the token from an invite link
	// Website is a honeypot (register only, #321): the form hides it from
	// people, so a filled one is a bot. It answers like a queued sign-up and
	// stores nothing.
	Website string `json:"website"`
}

// handleRegister creates a user (registration spec section 2). Order: the
// admin bearer check (an equality lookup, no hash), the client bucket for
// everyone else, the legacy admin path (a valid unrestricted admin creates
// a non-admin with the given password), then the instance mode: closed refuses,
// invite needs a valid invite, open takes anyone (an invite supplied in
// either mode is spent and must be valid), approval queues the sign-up for an
// administrator (#321: 202 pending, no account until approved; a server
// admin's invite skips the queue, a group admin's is spent and queued). Registering never makes an
// administrator: serve bootstraps the first one before the port opens, or
// the operator creates it with `qinqin adduser --admin` (#211); an empty
// instance is closed whatever its stored mode. Every password hash runs behind
// the gate and before any transaction opens.
func (s *authAPI) handleRegister(w http.ResponseWriter, r *http.Request) {
	body, ok := readBody(w, r, maxAuthBody)
	if !ok {
		return
	}
	// An administrator's token is checked first (an equality lookup, no
	// hash): bulk creation is then never counted against the client
	// bucket, however many run in parallel. Everyone else pays one token.
	internal := func(err error) { writeInternal(w, r, err) }
	caller, cerr := s.authenticate(r)
	if cerr != nil {
		internal(cerr)
		return
	}
	// A restricted admin session (forced password change) is no admin here;
	// a non-admin bearer is ignored and registers by the mode like anyone.
	isAdmin := caller != nil && caller.User.Admin && caller.Restriction() == ""
	if !isAdmin {
		if _, ok := s.clientTake(w, r, "attempts"); !ok {
			return
		}
	}
	var req credentials
	if !decodeJSON(w, body, &req, true) {
		return
	}
	req.Username = auth.NormalizeUsername(req.Username)
	if req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "Username and password are required.")
		return
	}
	set, err := auth.LoadSettings(r.Context(), s.db)
	if err != nil {
		internal(err)
		return
	}
	users, err := auth.CountUsers(r.Context(), s.db)
	if err != nil {
		internal(err)
		return
	}
	// Who may register decides before any policy or taken check, so an
	// outsider learns nothing about usernames or emails.
	useInvite := false
	switch {
	case isAdmin:
	case users == 0:
		// No administrator yet: closed whatever the stored mode (#211).
		writeError(w, http.StatusForbidden, "registration_closed", registrationClosedMessage)
		return
	case req.Invite != "":
		if set.Registration == "closed" {
			writeError(w, http.StatusForbidden, "registration_closed", registrationClosedMessage)
			return
		}
		useInvite = true
	case set.Registration == "closed":
		writeError(w, http.StatusForbidden, "registration_closed", registrationClosedMessage)
		return
	case set.Registration == "invite":
		writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
		return
	}
	queue := !isAdmin && set.Registration == "approval"
	if queue && useInvite {
		q, err := auth.InviteQueues(r.Context(), s.db, req.Invite)
		if errors.Is(err, auth.ErrInviteInvalid) {
			writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
			return
		} else if err != nil {
			internal(err)
			return
		}
		queue = q
	} else if useInvite {
		if _, err := auth.CheckInvite(r.Context(), s.db, req.Invite); errors.Is(err, auth.ErrInviteInvalid) {
			writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
			return
		} else if err != nil {
			internal(err)
			return
		}
	}
	if err := auth.CheckNewUsername(r.Context(), s.db, req.Username); err != nil {
		switch {
		case errors.Is(err, auth.ErrInvalidUsername):
			writeError(w, http.StatusUnprocessableEntity, "invalid_username", auth.PolicyReason(err))
		case errors.Is(err, auth.ErrUsernameTaken):
			writeError(w, http.StatusConflict, "username_taken", "That username is taken.")
		default:
			internal(err)
		}
		return
	}
	if !s.checkNewPassword(w, r, req.Username, req.Password) {
		return
	}
	nu := auth.NewUser{Username: req.Username, EmailVerified: isAdmin}
	// Whether an address is in use is never told to someone registering
	// (#325): their address is stored unverified, and only the account that
	// proves it owns it. An administrator's address counts as verified, and
	// they may learn that it is taken.
	if isAdmin && !s.applyEmail(w, r, set.EmailPolicy, req.Email, &nu, 0) {
		return
	}
	if !isAdmin && !s.applyEmailFormat(w, r, set.EmailPolicy, req.Email, &nu) {
		return
	}
	if queue {
		s.queueRegistration(w, r, req, nu)
		return
	}
	var u model.User
	switch {
	case isAdmin && req.Email == nil:
		err = s.withHashGate(r.Context(), func() error {
			var e error
			u, e = s.hash.createUser(r.Context(), s.db, req.Username, req.Password, false)
			return e
		})
	default:
		err = s.withHashGate(r.Context(), func() error {
			nu.Hash = s.hash.hash(req.Password)
			return nil
		})
		if err == nil {
			if useInvite {
				u, err = auth.RegisterWithInvite(r.Context(), s.db, req.Invite, nu)
			} else {
				u, err = auth.CreateUserWith(r.Context(), s.db, nu)
			}
		}
	}
	switch {
	case err != nil && r.Context().Err() != nil:
		writeClientGone(w)
	case errors.Is(err, auth.ErrUsernameTaken):
		writeError(w, http.StatusConflict, "username_taken", "That username is taken.")
	case errors.Is(err, auth.ErrEmailTaken):
		writeError(w, http.StatusConflict, "email_taken", "That email address is already in use.")
	case errors.Is(err, auth.ErrInviteInvalid):
		writeError(w, http.StatusForbidden, "invite_invalid", inviteInvalidMessage)
	case errors.Is(err, errHashBusy):
		writeBusy(w)
	case err != nil:
		internal(err)
	default:
		if isAdmin {
			// The legacy administrator path creates users too: it is audited
			// like the admin route (the row follows the insert).
			if aerr := auth.Audit(r.Context(), s.db, auth.AuditEvent{Action: "user_created", ActorID: caller.User.ID,
				TargetID: &u.ID, Detail: map[string]any{"forced": false}}); aerr != nil {
				log.Printf("auth: audit of a created user failed: %v", aerr)
			}
		}
		s.applyNewAccountDefaults(r.Context(), u.ID) // #314: its groups (an invite's), then the server
		writeJSON(w, http.StatusCreated, u)
	}
}

const (
	registrationClosedMessage = "Registration is closed. Ask an administrator for an invite link or an account."
	inviteInvalidMessage      = "This invite link is no longer valid."
	accountPendingMessage     = "Your sign-up is waiting for an administrator's approval."
)

// applyEmailFormat validates the request's email against the policy and
// fills nu (no database lookup); false means an error response was written.
func (s *server) applyEmailFormat(w http.ResponseWriter, r *http.Request, policy string, email *string, nu *auth.NewUser) bool {
	disp, norm, err := auth.ApplyEmailPolicy(policy, email)
	switch {
	case errors.Is(err, auth.ErrEmailRequired):
		writeError(w, http.StatusUnprocessableEntity, "email_required", "An email address is required.")
		return false
	case errors.Is(err, auth.ErrEmailDisabled):
		writeError(w, http.StatusUnprocessableEntity, "email_disabled", "This instance does not use email addresses.")
		return false
	case errors.Is(err, auth.ErrEmailLocalNotASCII):
		writeError(w, http.StatusUnprocessableEntity, "invalid_email", "Use an address whose part before the @ has only ASCII letters, digits and symbols (internationalised mailbox names are not supported yet).")
		return false
	case errors.Is(err, auth.ErrInvalidEmail):
		writeError(w, http.StatusUnprocessableEntity, "invalid_email", "Enter a valid email address.")
		return false
	case err != nil:
		writeInternal(w, r, err)
		return false
	}
	nu.Email, nu.EmailNorm = disp, norm
	return true
}

// applyEmail is applyEmailFormat plus the "taken" lookup (administrators,
// who are allowed to learn it; their addresses count as verified).
func (s *server) applyEmail(w http.ResponseWriter, r *http.Request, policy string, email *string, nu *auth.NewUser, exceptID int64) bool {
	if !s.applyEmailFormat(w, r, policy, email, nu) {
		return false
	}
	if nu.EmailNorm != nil {
		taken, err := auth.EmailTaken(r.Context(), s.db, *nu.EmailNorm, exceptID)
		if err != nil {
			writeInternal(w, r, err)
			return false
		}
		if taken {
			writeError(w, http.StatusConflict, "email_taken", "That email address is already in use.")
			return false
		}
	}
	return true
}

// handleLogin verifies credentials and returns a fresh bearer session token.
// Order of checks (design spec "Policy"): body, client bucket (L1), decode,
// (client, username) backoff (L2), username bucket (L3) unless the pair is
// known-good, then the hash behind the gate (L4). A locked key is refused
// before the password is looked at; only auth.ErrBadCredentials counts as
// a failure. Unknown usernames take exactly the same path as known ones.
func (s *authAPI) handleLogin(w http.ResponseWriter, r *http.Request) {
	body, ok := readBody(w, r, maxAuthBody)
	if !ok {
		return
	}
	l := s.limits
	client := clientKeyString(s.clientIP(r))
	if _, ok := s.clientTake(w, r, "sign-in attempts"); !ok {
		return
	}
	var req credentials
	if !decodeJSON(w, body, &req, true) {
		return
	}
	if req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "bad_request", "Username and password are required.")
		return
	}
	now := s.now()
	pair := l.keyer.Key("pair", client, req.Username)
	account := l.keyer.Key("account", req.Username)
	if ok, retry := l.pair.Begin(pair, now); !ok {
		s.logThrottled("pair")
		writeRateLimited(w, retry)
		return
	}
	tookAccount := false
	if !l.pair.KnownGood(pair, now) {
		if ok, retry := l.account.Take(account, now); !ok {
			l.pair.Abort(pair)
			s.logThrottled("account")
			writeRateLimited(w, retry)
			return
		}
		tookAccount = true
	}
	refund := func() {
		if tookAccount {
			l.account.Refund(account, s.now())
		}
	}
	device := req.DeviceName
	if device == "" {
		device = auth.DeviceLabel(r.UserAgent())
	}
	var res auth.LoginResult
	var plan signInPlan
	err := s.withHashGate(r.Context(), func() error {
		var err error
		res, err = s.hash.login(r.Context(), s.db, req.Username, req.Password, auth.LoginOptions{Device: device,
			Gate: func(ctx context.Context, u model.User) (auth.SessionPlan, error) {
				var perr error
				plan, perr = s.planSignIn(ctx, u, factorPassword)
				return plan.sessionPlan(), perr
			}})
		return err
	})
	switch {
	case errors.Is(err, auth.ErrAccountDisabled):
		// The password was right, so this is not a failure to count.
		l.pair.Succeed(pair, s.now())
		refund()
		writeError(w, http.StatusForbidden, "account_disabled", "This account has been disabled. Ask an administrator.")
	case errors.Is(err, auth.ErrAccountPending):
		// The right password of a waiting sign-up (#321): told, no session.
		l.pair.Succeed(pair, s.now())
		refund()
		writeError(w, http.StatusForbidden, "account_pending", accountPendingMessage)
	case errors.Is(err, errMailUnavailable):
		l.pair.Succeed(pair, s.now()) // the password was right
		refund()
		s.writeMailOutage(w)
	case errors.Is(err, errMaintenance):
		l.pair.Succeed(pair, s.now()) // the password was right
		refund()
		s.writeSignInMaintenance(w, r)
	case errors.Is(err, auth.ErrBadCredentials):
		l.pair.Fail(pair, s.now()) // the account token stays spent
		metrics.LoginFailed()
		writeError(w, http.StatusUnauthorized, "bad_credentials", "Wrong username or password.")
	case err != nil && r.Context().Err() != nil:
		l.pair.Abort(pair) // the client went away: nothing to count, nothing to say
		refund()
		writeClientGone(w)
	case errors.Is(err, errHashBusy):
		l.pair.Abort(pair)
		refund()
		writeBusy(w)
	case err != nil:
		l.pair.Abort(pair)
		refund()
		writeError(w, http.StatusInternalServerError, "internal", "Internal error.")
	default:
		l.pair.Succeed(pair, s.now())
		refund()
		s.respondSignIn(w, r, res.User, plan, res.Token, device, factorPassword)
	}
}

// hideEmailWhenOff blanks a stored email in the user object while the
// instance email policy is off: nothing personal is shown for a feature
// that is switched off (the address is kept and returns with the policy).
func (s *authAPI) hideEmailWhenOff(r *http.Request, u *model.User) {
	if u.Email == nil {
		return
	}
	if set, err := auth.LoadSettings(r.Context(), s.db); err == nil && set.EmailPolicy == "off" {
		u.Email, u.EmailVerified = nil, false
	}
}

// handleAuthOptions serves GET /api/auth/options: the instance-level
// switches the sign-in and register pages need
// before anyone is signed in. Public, never cached.
func (s *authAPI) handleAuthOptions(w http.ResponseWriter, r *http.Request) {
	set, err := auth.LoadSettings(r.Context(), s.db)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	mail := s.mailConfigured(r.Context())
	providers, err := s.publicProviders(r.Context())
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	set.Password.Common = s.common
	policy := set.Password.View()
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, map[string]any{
		"registration":      set.Registration,
		"emailPolicy":       set.EmailPolicy,
		"passwordReset":     mail,
		"emailCodeLogin":    mail && set.EmailCodeLogin,
		"passwordMinLength": policy.MinLength,
		"passwordPolicy":    policy,
		"totpAvailable":     s.mfa.Available(),
		"mfaEnforced":       mail && set.MFAEnforced,
		"passkeys":          s.passkeysAvailable(r.Context()),
		"providers":         providers,
	})
}

// handleLogout deletes the session the request came in on (204). A
// restricted session may log out: it is the way out of a forced change.
func (s *authAPI) handleLogout(w http.ResponseWriter, r *http.Request) {
	p := principalOf(r)
	if _, err := auth.RevokeSession(r.Context(), s.db, p.User.ID, p.SessionID); err != nil {
		writeInternal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleMe returns the authenticated user.
func (s *authAPI) handleMe(w http.ResponseWriter, r *http.Request) {
	p := principalOf(r)
	s.hideEmailWhenOff(r, &p.User)
	// me is the user object plus what the session may do: "restriction" is
	// "", "password_change" or "mfa_enrollment".
	st, err := auth.LoadMFAState(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	lang, err := auth.InterfaceLanguage(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	avatarURL, err := s.avatarURLOf(r.Context(), p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	hasPassword, err := auth.HasPassword(r.Context(), s.db, p.User.ID)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	emailStep, err := s.emailSecondStep(r.Context(), p.User, st)
	if err != nil {
		writeInternal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		model.User
		MFA         auth.MFAState `json:"mfa"`
		Restriction string        `json:"restriction"`
		// EmailStep: the account's sign-in asks for an emailed code, so a
		// sensitive change is confirmed with one too, mailed by POST
		// /api/account/confirm/code (#424).
		EmailStep bool `json:"emailStep"`
		// NeedsCurrentPassword tells the change-password form whether to ask
		// for the current password up front (everything but the session born
		// from the temporary-password login).
		NeedsCurrentPassword bool `json:"needsCurrentPassword"`
		// InterfaceLanguage is the stored interface language, '' = follow
		// the browser/device (PUT /api/me/interface-language).
		InterfaceLanguage string `json:"interfaceLanguage"`
		// AvatarURL is the profile picture (#189, auth/avatar.json), null for none.
		AvatarURL *string `json:"avatarUrl"`
		// HasPassword is false for an account made through a sign-in
		// provider until a password is set (#337).
		HasPassword bool `json:"hasPassword"`
	}{p.User, st, p.Restriction(), emailStep, !p.TemporarySession && hasPassword, lang, avatarURL, hasPassword})
}

// The access gate. Every handler reaches a session through one of the
// helpers below; handlers_auth.go is the only file allowed to call
// auth.Authenticate (gate_static_test.go enforces it). A session restricted
// by a forced password change or an MFA enrolment is refused by default:
// only routes that list the restriction in requirePrincipal accept it.

const (
	restrictionPasswordChange = "password_change"
	restrictionMFAEnrollment  = "mfa_enrollment"
)

// restrictionError maps a restriction to its 403 code and sentence.
func restrictionError(restriction string) (code, message string) {
	if restriction == restrictionPasswordChange {
		return "password_change_required", "You must choose a new password before you continue."
	}
	return "mfa_enrollment_required", "You must set up two-factor authentication before you continue."
}

// writeInternal answers 500 internal and logs err once with the request's
// method and route pattern. The pattern, never the path: some paths carry a
// ticket or a name. err stays in the log; the body is the fixed sentence. A
// request whose client is gone gets writeClientGone and no log line.
func writeInternal(w http.ResponseWriter, r *http.Request, err error) {
	if r.Context().Err() != nil {
		writeClientGone(w)
		return
	}
	log.Printf("api: internal error on %s %q: %v", r.Method, r.Pattern, err)
	writeError(w, http.StatusInternalServerError, "internal", "Internal error.")
}

// authenticate resolves the session of r: nil with no error is anonymous.
// An access token resolves only through tokenGate, which puts its principal
// in the request context; a qq_pat_ bearer without one (a handler reached
// some other way) is anonymous.
func (s *server) authenticate(r *http.Request) (*auth.Principal, error) {
	if p := gatePrincipal(r); p != nil {
		return p, nil
	}
	if _, ok := auth.TokenFromRequest(r); ok {
		return nil, nil
	}
	return auth.Authenticate(r, s.db)
}

// resolvePrincipal is the principal the router already resolved for r
// (enforceAccess), else authenticate's: a gate helper called behind the
// router does not authenticate the request a second time.
func (s *server) resolvePrincipal(r *http.Request) (*auth.Principal, error) {
	if c := callerOf(r); c != nil {
		return c.p, nil
	}
	return s.authenticate(r)
}

// requirePrincipal resolves the session behind r, writing 401 for an
// anonymous caller and 403 password_change_required / mfa_enrollment_required
// for a restricted session whose restriction is not in allow. It returns nil
// after writing.
func (s *server) requirePrincipal(w http.ResponseWriter, r *http.Request, allow ...string) *auth.Principal {
	p, err := s.resolvePrincipal(r)
	if err != nil {
		writeInternal(w, r, err)
		return nil
	}
	if p == nil {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Sign in to continue.")
		return nil
	}
	if res := p.Restriction(); res != "" && !slices.Contains(allow, res) {
		code, msg := restrictionError(res)
		writeError(w, http.StatusForbidden, code, msg)
		return nil
	}
	return p
}

// requireUser resolves the user behind the request's bearer token for a
// full session, writing 401 for an anonymous caller and 403 for a restricted
// one. It returns nil after writing.
func (s *server) requireUser(w http.ResponseWriter, r *http.Request) *model.User {
	p := s.requirePrincipal(w, r)
	if p == nil {
		return nil
	}
	return &p.User
}

// requireAdmin resolves an administrator's full session. Anonymous and
// non-admin callers get 403 forbidden (either way the caller may not act as
// admin); a restricted session gets its restriction code, checked before the
// admin bit.
func (s *server) requireAdmin(w http.ResponseWriter, r *http.Request) *model.User {
	p := s.requireAdminPrincipal(w, r)
	if p == nil {
		return nil
	}
	return &p.User
}

// requireAdminPrincipal is requireAdmin that also returns the session (the
// acting administrator's current session is spared by "sign everyone out").
func (s *server) requireAdminPrincipal(w http.ResponseWriter, r *http.Request) *auth.Principal {
	p, err := s.resolvePrincipal(r)
	if err != nil {
		writeInternal(w, r, err)
		return nil
	}
	// No admin route takes an access token, even if its row were marked.
	if p != nil && p.ViaToken() {
		writeError(w, http.StatusForbidden, "token_not_allowed", "Access tokens cannot be used on this route.")
		return nil
	}
	if p != nil {
		if res := p.Restriction(); res != "" {
			code, msg := restrictionError(res)
			writeError(w, http.StatusForbidden, code, msg)
			return nil
		}
	}
	if p == nil || !p.User.Admin {
		writeError(w, http.StatusForbidden, "forbidden", "Administrator access is required.")
		return nil
	}
	return p
}

// optionalUser is the signed-in user of a full session, nil for anonymous
// callers and for restricted sessions (they see what anyone sees).
func (s *server) optionalUser(r *http.Request) *model.User {
	p, err := s.authenticate(r)
	if err != nil || p == nil || p.Restriction() != "" {
		return nil
	}
	return &p.User
}

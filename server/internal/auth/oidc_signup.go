package auth

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"unicode"

	"qinqin/internal/model"
)

// Errors of a provider sign-up (OIDCSignUpAdmit, CreateOIDCSignUp).
var (
	// ErrOIDCNotLinked: no account may be made for an unlinked provider
	// account here, so it is told only that it is not linked.
	ErrOIDCNotLinked = errors.New("oidc: provider account not linked")
	// ErrOIDCAccountExists: the provider's verified email belongs to an
	// account already; it is told, never linked.
	ErrOIDCAccountExists = errors.New("oidc: an account has the provider's email")
	// ErrOIDCEmailRequired: the email policy requires an address and the
	// provider sent no usable one.
	ErrOIDCEmailRequired = errors.New("oidc: email required")
)

// OIDCSignUp is a provider account the instance has no account for.
type OIDCSignUp struct {
	ProviderID int64
	// AllowSignup is the provider's switch for new accounts.
	AllowSignup bool
	Subject     string
	// Username is the provider's preferred username; Email its address,
	// EmailVerified whether it says the address is proven.
	Username, Email string
	EmailVerified   bool
	Invite          string
	// Groups are the values of the provider's groups claim (#379).
	Groups []string
}

// OIDCAdmission is what OIDCSignUpAdmit decided: the settings the account
// is made under, and whether it waits for an administrator (#379).
type OIDCAdmission struct {
	Settings Settings
	Queue    bool
}

// OIDCSignUpAdmit decides whether an account may be made for an unlinked
// provider account, under which settings, and whether it waits for an
// administrator. The open and invite modes make one (invite mode with an
// invite), and the approval mode (#321) queues it like a password sign-up
// (#379): a server admin's invite makes the account at once, a group
// admin's queues it (ErrInviteInvalid for a bad invite there). Only on an
// instance that has users, and only when the provider allows sign-ups;
// everywhere else ErrOIDCNotLinked. Where an account could be made, a
// verified email that an account already has is ErrOIDCAccountExists (plan
// Ruling, #330 accounts review): told only there, so a provider that marks
// unproven addresses verified cannot probe them.
func OIDCSignUpAdmit(ctx context.Context, sqlDB *sql.DB, su OIDCSignUp) (OIDCAdmission, error) {
	set, err := LoadSettings(ctx, sqlDB)
	a := OIDCAdmission{Settings: set}
	if err != nil {
		return a, err
	}
	users, err := CountUsers(ctx, sqlDB)
	if err != nil {
		return a, err
	}
	switch {
	case users == 0, !su.AllowSignup, set.Registration == "closed":
		return a, ErrOIDCNotLinked
	case set.Registration == "invite" && su.Invite == "":
		return a, ErrOIDCNotLinked
	case set.Registration == "approval":
		a.Queue = true
		if su.Invite != "" {
			if a.Queue, err = InviteQueues(ctx, sqlDB, su.Invite); err != nil {
				return a, err
			}
		}
	case set.Registration != "invite" && set.Registration != "open":
		return a, ErrOIDCNotLinked
	}
	if su.EmailVerified && su.Email != "" {
		email := su.Email
		if _, norm, err := ApplyEmailPolicy("optional", &email); err == nil && norm != nil {
			taken, err := EmailTaken(ctx, sqlDB, *norm, 0)
			if err != nil {
				return a, err
			}
			if taken {
				return a, ErrOIDCAccountExists
			}
		}
	}
	return a, nil
}

// oidcNewUser is the account a provider sign-up asks for, before its name:
// the email kept as the policy allows (ErrOIDCEmailRequired when it
// requires one and none is usable).
func oidcNewUser(set Settings, su OIDCSignUp) (NewUser, error) {
	nu := NewUser{}
	if set.EmailPolicy != "off" && su.Email != "" {
		email := su.Email
		if disp, norm, err := ApplyEmailPolicy(set.EmailPolicy, &email); err == nil {
			nu.Email, nu.EmailNorm = disp, norm
		}
	}
	if set.EmailPolicy == "required" && nu.Email == nil {
		return nu, ErrOIDCEmailRequired
	}
	return nu, nil
}

// eachOIDCUsername calls try with each free name of OIDCUsernames until
// it answers anything but ErrUsernameTaken.
func eachOIDCUsername(ctx context.Context, sqlDB *sql.DB, su OIDCSignUp, try func(name string) error) error {
	err := ErrUsernameTaken
	for _, name := range OIDCUsernames(su.Username, su.Email) {
		if CheckNewUsername(ctx, sqlDB, name) != nil {
			continue
		}
		if err = try(name); !errors.Is(err, ErrUsernameTaken) {
			return err
		}
	}
	return err
}

// SubmitOIDCRegistration queues an admitted provider sign-up (#379): the
// first free name, no password, the email as the policy allows, the groups
// its claim maps to (pre-selected on approval) and whether it maps to the
// admin role (shown, never applied by an approval). The invite, when set,
// is a group admin's: spent with the insert. ErrAccountPending when the
// provider account already waits (nothing is stored), ErrQueueFull,
// ErrInviteInvalid, ErrOIDCEmailRequired, ErrUsernameTaken (no free name).
func SubmitOIDCRegistration(ctx context.Context, sqlDB *sql.DB, set Settings, su OIDCSignUp, language string) error {
	nu, err := oidcNewUser(set, su)
	if err != nil {
		return err
	}
	grant, err := MapOIDCGroups(ctx, sqlDB, su.ProviderID, su.Groups)
	if err != nil {
		return err
	}
	o := &oidcRequest{providerID: su.ProviderID, subject: su.Subject, email: cleanLinkEmail(&su.Email), grant: grant}
	return eachOIDCUsername(ctx, sqlDB, su, func(name string) error {
		nu.Username = name
		return submitRegistration(ctx, sqlDB, nu, language, su.Invite, o)
	})
}

// OIDCRequestWaiting reports whether the provider account has a sign-up
// waiting for approval.
func OIDCRequestWaiting(ctx context.Context, sqlDB *sql.DB, providerID int64, subject string) (bool, error) {
	var one int
	err := sqlDB.QueryRowContext(ctx, `SELECT 1 FROM registration_requests WHERE oidc_provider_id = ? AND oidc_subject = ? AND expires_at > ?`,
		providerID, subject, now()).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// CreateOIDCSignUp makes the account for an admitted provider sign-up
// (OIDCSignUpAdmit) under set, linked to the provider subject: the email
// kept as the policy allows (ErrOIDCEmailRequired when it requires one and
// none is usable), the first free name of OIDCUsernames, and the invite
// spent (ErrInviteInvalid), and what its groups claim maps to applied
// (#379). ErrOIDCSubjectTaken if another account took the
// subject meanwhile.
func CreateOIDCSignUp(ctx context.Context, sqlDB *sql.DB, set Settings, su OIDCSignUp) (model.User, error) {
	nu, err := oidcNewUser(set, su)
	if err != nil {
		return model.User{}, err
	}
	var email *string
	if su.Email != "" {
		email = &su.Email
	}
	grant, err := MapOIDCGroups(ctx, sqlDB, su.ProviderID, su.Groups)
	if err != nil {
		return model.User{}, err
	}
	var u model.User
	err = eachOIDCUsername(ctx, sqlDB, su, func(name string) error {
		nu.Username = name
		var e error
		u, e = CreateOIDCUser(ctx, sqlDB, su.Invite, nu, su.ProviderID, su.Subject, email, grant)
		return e
	})
	if err == nil && u.ID == 0 {
		err = errors.New("oidc: the sign-up resolved no account")
	}
	return u, err
}

// OIDCUsernames proposes usernames for a new provider account: the
// preferred username, else the email's local part, else "user", cleaned to
// the username alphabet, then numbered variants (20 in all).
func OIDCUsernames(preferred, email string) []string {
	clean := func(s string) string {
		var b strings.Builder
		for _, r := range strings.TrimSpace(s) {
			switch {
			case r < 0x80 && (unicode.IsLetter(r) || unicode.IsDigit(r)), r == '.', r == '_', r == '-':
				b.WriteRune(unicode.ToLower(r))
			case unicode.IsLetter(r) || unicode.IsDigit(r):
				b.WriteRune(r)
			}
		}
		out := []rune(strings.Trim(b.String(), ".-_"))
		if len(out) > 24 {
			out = out[:24]
		}
		return string(out)
	}
	base := clean(preferred)
	if len([]rune(base)) < 3 {
		local, _, _ := strings.Cut(email, "@")
		base = clean(local)
	}
	if len([]rune(base)) < 3 {
		base = "user"
	}
	out := []string{base}
	for i := 2; i <= 20; i++ {
		out = append(out, base+strconv.Itoa(i))
	}
	return out
}

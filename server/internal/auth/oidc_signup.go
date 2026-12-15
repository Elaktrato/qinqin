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
}

// OIDCSignUpAdmit decides whether an account may be made for an unlinked
// provider account and returns the settings it is made under. Only the open
// and invite modes make one (invite mode with an invite), on an instance
// that has users, and only when the provider allows sign-ups; everywhere
// else ErrOIDCNotLinked. #321's approval mode refuses too: a queued request
// would need the provider's subject stored for the link at approval.
// Where an account could be made, a verified email that an account already
// has is ErrOIDCAccountExists (plan Ruling, #330 accounts review): told only
// there, so a provider that marks unproven addresses verified cannot probe
// them.
func OIDCSignUpAdmit(ctx context.Context, sqlDB *sql.DB, su OIDCSignUp) (Settings, error) {
	set, err := LoadSettings(ctx, sqlDB)
	if err != nil {
		return set, err
	}
	users, err := CountUsers(ctx, sqlDB)
	if err != nil {
		return set, err
	}
	switch {
	case users == 0, !su.AllowSignup, set.Registration == "closed":
		return set, ErrOIDCNotLinked
	case set.Registration == "invite" && su.Invite == "":
		return set, ErrOIDCNotLinked
	case set.Registration != "invite" && set.Registration != "open":
		return set, ErrOIDCNotLinked
	}
	if su.EmailVerified && su.Email != "" {
		email := su.Email
		if _, norm, err := ApplyEmailPolicy("optional", &email); err == nil && norm != nil {
			taken, err := EmailTaken(ctx, sqlDB, *norm, 0)
			if err != nil {
				return set, err
			}
			if taken {
				return set, ErrOIDCAccountExists
			}
		}
	}
	return set, nil
}

// CreateOIDCSignUp makes the account for an admitted provider sign-up
// (OIDCSignUpAdmit) under set, linked to the provider subject: the email
// kept as the policy allows (ErrOIDCEmailRequired when it requires one and
// none is usable), the first free name of OIDCUsernames, and the invite
// spent (ErrInviteInvalid). ErrOIDCSubjectTaken if another account took the
// subject meanwhile.
func CreateOIDCSignUp(ctx context.Context, sqlDB *sql.DB, set Settings, su OIDCSignUp) (model.User, error) {
	nu := NewUser{}
	if set.EmailPolicy != "off" && su.Email != "" {
		email := su.Email
		if disp, norm, err := ApplyEmailPolicy(set.EmailPolicy, &email); err == nil {
			nu.Email, nu.EmailNorm = disp, norm
		}
	}
	if set.EmailPolicy == "required" && nu.Email == nil {
		return model.User{}, ErrOIDCEmailRequired
	}
	var email *string
	if su.Email != "" {
		email = &su.Email
	}
	var (
		u   model.User
		err error
	)
	for _, name := range OIDCUsernames(su.Username, su.Email) {
		if CheckNewUsername(ctx, sqlDB, name) != nil {
			continue
		}
		nu.Username = name
		u, err = CreateOIDCUser(ctx, sqlDB, su.Invite, nu, su.ProviderID, su.Subject, email)
		if errors.Is(err, ErrUsernameTaken) {
			continue
		}
		break
	}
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

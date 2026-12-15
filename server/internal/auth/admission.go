package auth

import (
	"context"
	"database/sql"
	"errors"
)

// ErrRegistrationClosed reports a sign-up the instance takes from no one
// now: registration is closed, or no administrator exists yet (#211).
var ErrRegistrationClosed = errors.New("registration closed")

// Admission is how a sign-up may proceed (registration spec section 2).
type Admission struct {
	// Settings are the instance's registration settings (its email policy
	// applies to the sign-up).
	Settings Settings
	// UseInvite spends the invite given: it must be valid when the account
	// is made.
	UseInvite bool
	// Queue sends the sign-up to the administrators' approval queue (#321)
	// instead of making the account.
	Queue bool
}

// Admit decides whether a sign-up may proceed and how, before any policy
// or taken check, so an outsider learns nothing about usernames or emails.
// An unrestricted administrator (byAdmin) always may and is never queued.
// Anyone else: an instance without users is closed whatever its stored mode
// (#211); closed refuses (ErrRegistrationClosed), with or without an
// invite; invite mode needs an invite (ErrInviteInvalid without one); open
// and approval take anyone. Their invite, when supplied, is spent and must
// be valid (ErrInviteInvalid); an administrator's is ignored. In approval
// mode the sign-up is queued unless its invite is a server admin's
// (InviteQueues).
func Admit(ctx context.Context, sqlDB *sql.DB, byAdmin bool, invite string) (Admission, error) {
	set, err := LoadSettings(ctx, sqlDB)
	if err != nil {
		return Admission{}, err
	}
	users, err := CountUsers(ctx, sqlDB)
	if err != nil {
		return Admission{}, err
	}
	a := Admission{Settings: set}
	switch {
	case byAdmin:
	case users == 0:
		return a, ErrRegistrationClosed
	case set.Registration == "closed":
		return a, ErrRegistrationClosed
	case invite != "":
		a.UseInvite = true
	case set.Registration == "invite":
		return a, ErrInviteInvalid
	}
	a.Queue = !byAdmin && set.Registration == "approval"
	switch {
	case a.Queue && a.UseInvite:
		a.Queue, err = InviteQueues(ctx, sqlDB, invite)
	case a.UseInvite:
		_, err = CheckInvite(ctx, sqlDB, invite)
	}
	if err != nil {
		return a, err
	}
	return a, nil
}

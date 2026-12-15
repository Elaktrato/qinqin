package auth

import (
	"database/sql"

	"qinqin/internal/model"
)

// Principal is an authenticated request: the user, the session it came
// in on, and how far that session may go.
type Principal struct {
	User      model.User
	SessionID int64
	Level     string // "full" or "enroll"

	// TemporarySession is true when the user must change the password and
	// this session was created after the change was forced (its id is above
	// the user's watermark): it came from the login with the temporary
	// password, so it may skip the current one. A session that existed
	// before the flag, or a flag with no watermark, is not.
	TemporarySession bool

	// TermsPending is the version of the terms of use the user must accept
	// before using the server (#339, internal/branding); 0 when none.
	TermsPending int

	// Access token principals (SessionID is 0): the token's row id, its
	// scope ("read" or "write") and the one workspace it is limited to (nil:
	// all of the owner's). Only the API's token gate creates them.
	TokenID        int64
	TokenScope     string
	TokenWorkspace *int64
	tokenLastUsed  sql.NullString // as read by AuthenticateToken, for TouchToken
}

// ViaToken reports whether the request came in on a personal access token
// rather than a session.
func (p *Principal) ViaToken() bool { return p.TokenID != 0 }

// Restriction names why the session may not use the whole API: "" (no
// restriction), "password_change", "mfa_enrollment" or "terms_acceptance".
// The temporary password goes first, so password_change wins; the terms
// come last, once the account is secured.
func (p *Principal) Restriction() string {
	switch {
	case p.User.MustChangePassword:
		return "password_change"
	case p.Level == LevelEnroll:
		return "mfa_enrollment"
	case p.TermsPending > 0:
		return "terms_acceptance"
	}
	return ""
}

// termsPendingSQL is the column of the principal queries that answers the
// version of the terms the user (users.id) has yet to accept: the published
// version while acceptance is required and the user has not accepted it, 0
// otherwise (#339; the tables are internal/branding's, migration 130).
const termsPendingSQL = `COALESCE((SELECT b.terms_version FROM branding b
		WHERE b.id = 1 AND b.terms_required = 1 AND b.terms_version > 0
		  AND NOT EXISTS (SELECT 1 FROM terms_acceptances ta WHERE ta.user_id = users.id AND ta.version = b.terms_version)), 0)`

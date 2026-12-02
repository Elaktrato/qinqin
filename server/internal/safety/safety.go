// Package safety is the protection every social feature builds on (#329,
// docs/contracts/safety/): blocking, the one interaction decision
// (CanInteract), reports with their moderation queue and actions, hidden
// content, warnings, and the registry of reportable content kinds.
//
// A later social feature (friends #236, shared decks #142, journal sharing
// #59, shared books #322, shared notes #332, corrections #333, challenges
// #334, the activity feed #335) must:
//
//   - call CanInteract (through the API's requireInteract or blockedPeers)
//     before one person reaches or sees another; the API's social guard and
//     its probe test fail a route that does not;
//   - leave out hidden content (NotHiddenSQL or IsHidden) for everyone but
//     its owner and moderators, and call ForgetContent when it deletes
//     content;
//   - register its content kind (RegisterKind) so it can be reported.
package safety

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	// ErrNotFound: no such report, warning or person, or one the caller may
	// not reach (the API answers 404 for all).
	ErrNotFound = errors.New("not found")
	// ErrInput: a value out of its range; the message names it.
	ErrInput = errors.New("invalid safety input")
	// ErrNotAllowed: an action the caller's role may not take.
	ErrNotAllowed = errors.New("not allowed")
)

// Queryer reads (a *sql.DB or a *sql.Tx).
type Queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// Execer writes (a *sql.DB or a *sql.Tx).
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Acquaintance is a later feature's source of people a user knows (friends,
// people whose shared content they saw): whether a may know b.
type Acquaintance func(ctx context.Context, q Queryer, a, b int64) (bool, error)

// Store reads and changes the safety data of one database.
type Store struct {
	DB *sql.DB
	// Now is the clock (tests set it); nil: time.Now.
	Now func() time.Time
	// Acquaintances are the later features' sources of known people
	// (Knows); the group rule is built in.
	Acquaintances []Acquaintance
	// Contact reports whether a user's groups allow direct contact with
	// other members (#319, key directContact); nil: everyone may.
	Contact func(ctx context.Context, q Queryer, userID int64) (bool, error)
	// Suspend disables an account (auth.Users.SetDisabled); the API sets it.
	Suspend func(ctx context.Context, actorID, userID int64) error
}

func (s *Store) now() string {
	f := s.Now
	if f == nil {
		f = time.Now
	}
	return f().UTC().Format(time.RFC3339)
}

// cleanText checks a user's or a moderator's text: at most max characters,
// line breaks and tabs allowed, no other control characters. CRLF becomes LF.
func cleanText(field, s string, max int) (string, error) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if !utf8.ValidString(s) {
		return "", fmt.Errorf("%w: %s is not valid text", ErrInput, field)
	}
	if utf8.RuneCountInString(s) > max {
		return "", fmt.Errorf("%w: %s is longer than %d characters", ErrInput, field, max)
	}
	for _, r := range s {
		if r != '\n' && r != '\t' && (unicode.IsControl(r) || r == '\u2028' || r == '\u2029') {
			return "", fmt.Errorf("%w: %s holds a control character", ErrInput, field)
		}
	}
	return strings.TrimSpace(s), nil
}

// accountState is whether an account exists and whether it is an active
// administrator; ok false for an unknown or disabled account.
func accountState(ctx context.Context, q Queryer, id int64) (ok, admin bool, err error) {
	var disabled bool
	err = q.QueryRowContext(ctx, `SELECT disabled_at IS NOT NULL, admin FROM users WHERE id = ?`, id).Scan(&disabled, &admin)
	if errors.Is(err, sql.ErrNoRows) {
		return false, false, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("read account: %w", err)
	}
	return !disabled, admin && !disabled, nil
}

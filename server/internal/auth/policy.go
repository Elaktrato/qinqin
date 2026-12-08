package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"golang.org/x/text/unicode/norm"
	"qinqin/internal/dbx"
	"qinqin/internal/model"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrWeakPassword marks a password the policy rejects; PolicyReason has
// the sentence for the person.
var ErrWeakPassword = errors.New("weak password")

// ErrInvalidUsername marks a username the policy rejects.
var ErrInvalidUsername = errors.New("invalid username")

type policyError struct {
	kind   error
	reason string
	rules  []string // the failed password rules (password_policy.go)
}

func (e *policyError) Error() string { return e.kind.Error() + ": " + e.reason }
func (e *policyError) Unwrap() error { return e.kind }

// PolicyReason is the English sentence behind an ErrWeakPassword or
// ErrInvalidUsername, "" for any other error.
func PolicyReason(err error) string {
	var pe *policyError
	if errors.As(err, &pe) {
		return pe.reason
	}
	return ""
}

// PolicyRules lists the failed password rules of an ErrWeakPassword, nil
// for any other error.
func PolicyRules(err error) []string {
	var pe *policyError
	if errors.As(err, &pe) {
		return pe.rules
	}
	return nil
}

// CheckNewPassword applies the stored policy, with the installed
// common-password list (nil: none), to a new password (register, admin
// create, change, reset, CLI). Existing passwords are grandfathered.
func CheckNewPassword(ctx context.Context, ex dbx.Querier, common *CommonPasswords, username, password string) error {
	p, err := LoadPasswordPolicy(ctx, ex)
	if err != nil {
		return err
	}
	p.Common = common
	return p.Check(username, password)
}

// Username length bounds, in runes.
const (
	minUsernameRunes = 3
	maxUsernameRunes = 32
)

// NormalizeUsername trims the name and puts it in Unicode NFC, so the same
// visible name always has the same bytes. Call it before CheckNewUsername
// and before storing.
func NormalizeUsername(name string) string {
	return norm.NFC.String(strings.TrimSpace(name))
}

// scriptOf names the confusable-prone script of a letter, "" for the rest.
func scriptOf(r rune) string {
	switch {
	case unicode.Is(unicode.Latin, r):
		return "latin"
	case unicode.Is(unicode.Cyrillic, r):
		return "cyrillic"
	case unicode.Is(unicode.Greek, r):
		return "greek"
	}
	return ""
}

// CheckNewUsername applies the policy for new usernames: 3-32 runes of
// letters, digits, ".", "_" and "-" (no "@", so "username or email" fields
// stay unambiguous), free case-insensitively. Existing usernames are
// grandfathered at login.
func CheckNewUsername(ctx context.Context, sqlDB *sql.DB, name string) error {
	n := utf8.RuneCountInString(name)
	if n < minUsernameRunes || n > maxUsernameRunes {
		return &policyError{kind: ErrInvalidUsername, reason: fmt.Sprintf("Use %d to %d characters.", minUsernameRunes, maxUsernameRunes)}
	}
	scripts := map[string]bool{}
	for _, r := range name {
		if sc := scriptOf(r); sc != "" {
			scripts[sc] = true
		}
		if !(unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || r == '.' || r == '_' || r == '-') {
			return &policyError{kind: ErrInvalidUsername, reason: "Use letters, digits, dots, underscores and hyphens only."}
		}
	}
	if len(scripts) > 1 {
		return &policyError{kind: ErrInvalidUsername, reason: "Do not mix Latin, Cyrillic and Greek letters in one name."}
	}
	var one int
	// Taken by key (NFKC + case fold), or by the older ASCII-case rule for
	// legacy names that have no key.
	err := sqlDB.QueryRowContext(ctx, `SELECT 1 FROM users WHERE username_key = ? OR username = ? COLLATE NOCASE`,
		model.UsernameKey(name), name).Scan(&one)
	if err == nil {
		return ErrUsernameTaken
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("check username: %w", err)
	}
	// A waiting sign-up holds its name until it is decided or expires (#321).
	if waiting, err := usernameWaiting(ctx, sqlDB, name); err != nil {
		return fmt.Errorf("check username: %w", err)
	} else if waiting {
		return ErrUsernameTaken
	}
	return nil
}

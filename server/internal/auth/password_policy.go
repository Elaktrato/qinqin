package auth

import (
	"bufio"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

// The password policy (#316, docs/contracts/auth/password-policy.json). The
// owner's rules are a floor: an administrator may raise the minimum length
// (PasswordLengthFloor..PasswordLengthCeiling) and set a maximum age, never
// switch a rule off.
const (
	PasswordLengthFloor   = 12
	PasswordLengthCeiling = 128
	PasswordMaxAgeCeiling = 3650 // days
	MaxPasswordRunes      = 256
)

// The rule ids, in the order a client shows them and a refusal lists them.
const (
	RuleLength      = "length"
	RuleMaxLength   = "maxLength"
	RuleDigit       = "digit"
	RuleUpper       = "upper"
	RuleLower       = "lower"
	RuleSpecial     = "special"
	RuleNotUsername = "notUsername"
	RuleNotCommon   = "notCommon"
)

var ruleOrder = []string{RuleLength, RuleMaxLength, RuleDigit, RuleUpper, RuleLower, RuleSpecial, RuleNotUsername, RuleNotCommon}

// PasswordRuleOrder returns the rule ids in their fixed order.
func PasswordRuleOrder() []string { return append([]string(nil), ruleOrder...) }

// PasswordPolicy is the stored, adjustable part of the policy.
type PasswordPolicy struct {
	MinLength  int // runes, PasswordLengthFloor..PasswordLengthCeiling
	MaxAgeDays int // 0: no expiry
	// Common is the installed common-password list; nil: none, and the
	// notCommon rule is skipped. Not stored: it comes from the server's start.
	Common *CommonPasswords
}

// DefaultPasswordPolicy is the owner's default: 12 characters, no expiry.
func DefaultPasswordPolicy() PasswordPolicy {
	return PasswordPolicy{MinLength: PasswordLengthFloor}
}

// Validate refuses a policy outside the limits (ErrInvalidSetting).
func (p PasswordPolicy) Validate() error {
	if p.MinLength < PasswordLengthFloor || p.MinLength > PasswordLengthCeiling {
		return fmt.Errorf("%w: the minimum password length must be %d to %d", ErrInvalidSetting, PasswordLengthFloor, PasswordLengthCeiling)
	}
	if p.MaxAgeDays < 0 || p.MaxAgeDays > PasswordMaxAgeCeiling {
		return fmt.Errorf("%w: the maximum password age must be 0 (off) to %d days", ErrInvalidSetting, PasswordMaxAgeCeiling)
	}
	return nil
}

// minLength is MinLength, never below the floor (a zero policy is the default).
func (p PasswordPolicy) minLength() int {
	return max(p.MinLength, PasswordLengthFloor)
}

// PasswordPolicyView is the policy as GET /api/auth/options shows it: what a
// password form checks before submit.
type PasswordPolicyView struct {
	MinLength   int  `json:"minLength"`
	MaxLength   int  `json:"maxLength"`
	Digit       bool `json:"digit"`
	Upper       bool `json:"upper"`
	Lower       bool `json:"lower"`
	Special     bool `json:"special"`
	NotUsername bool `json:"notUsername"`
	NotCommon   bool `json:"notCommon"`
}

// View is the client's copy of the policy.
func (p PasswordPolicy) View() PasswordPolicyView {
	return PasswordPolicyView{MinLength: p.minLength(), MaxLength: MaxPasswordRunes,
		Digit: true, Upper: true, Lower: true, Special: true, NotUsername: true, NotCommon: p.Common.Len() > 0}
}

// isSpecial: not a letter, a combining mark or a decimal digit.
func isSpecial(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r)
}

// Failed lists the rules password fails, in rule order (empty: it passes).
func (p PasswordPolicy) Failed(username, password string) []string {
	var digit, upper, lower, special bool
	for _, r := range password {
		switch {
		case unicode.IsDigit(r):
			digit = true
		case unicode.IsUpper(r) || unicode.IsTitle(r):
			upper = true
		case unicode.IsLower(r):
			lower = true
		case isSpecial(r):
			special = true
		}
	}
	n := utf8.RuneCountInString(password)
	var out []string
	add := func(failed bool, id string) {
		if failed {
			out = append(out, id)
		}
	}
	add(n < p.minLength(), RuleLength)
	add(n > MaxPasswordRunes, RuleMaxLength)
	add(!digit, RuleDigit)
	add(!upper, RuleUpper)
	add(!lower, RuleLower)
	add(!special, RuleSpecial)
	add(password != "" && strings.EqualFold(password, username), RuleNotUsername)
	add(password != "" && p.Common.Contains(password), RuleNotCommon)
	return out
}

var ruleReason = map[string]string{
	RuleMaxLength:   fmt.Sprintf("Use at most %d characters.", MaxPasswordRunes),
	RuleDigit:       "Use at least one number.",
	RuleUpper:       "Use at least one uppercase letter.",
	RuleLower:       "Use at least one lowercase letter.",
	RuleSpecial:     "Use at least one special character, such as ! or %.",
	RuleNotUsername: "The password must differ from the username.",
	RuleNotCommon:   "This password is too common. Choose another one.",
}

// Check applies the policy to a new password: nil, or an ErrWeakPassword
// whose PolicyReason is the first failed rule's sentence and PolicyRules
// every failed rule.
func (p PasswordPolicy) Check(username, password string) error {
	failed := p.Failed(username, password)
	if len(failed) == 0 {
		return nil
	}
	reason := ruleReason[failed[0]]
	if failed[0] == RuleLength {
		reason = fmt.Sprintf("Use at least %d characters.", p.minLength())
	}
	return &policyError{kind: ErrWeakPassword, reason: reason, rules: failed}
}

// ── The common-password list ──────────────────────────────────────────────
//
// The list is not bundled (the owner, 2026-12-02: the licence of the 2015 data
// it comes from is not confirmed). An administrator may install one with
// QINQIN_COMMON_PASSWORDS_FILE (plain text or gzip, one password per line;
// scripts/passwords/build-common.mjs builds the reviewed one); without a list
// the notCommon rule is skipped and GET /api/auth/options says so.

// CommonPasswords is a loaded list; a nil list holds nothing.
type CommonPasswords struct {
	set map[string]struct{}
}

// Limits of a list file: at most 64 MiB of text and 5 million entries.
const (
	maxCommonBytes   = 64 << 20
	maxCommonEntries = 5_000_000
)

// LoadCommonPasswords reads a list (gzip is detected) and keeps each line
// lower-cased (after NFKC). An empty list is an error: a configured list
// that checks nothing would look like protection.
func LoadCommonPasswords(r io.Reader) (*CommonPasswords, error) {
	br := bufio.NewReader(r)
	var src io.Reader = br
	if magic, err := br.Peek(2); err == nil && magic[0] == 0x1f && magic[1] == 0x8b {
		zr, err := gzip.NewReader(br)
		if err != nil {
			return nil, fmt.Errorf("common-password list: %w", err)
		}
		defer zr.Close()
		src = zr
	}
	lr := &io.LimitedReader{R: src, N: maxCommonBytes + 1}
	set := make(map[string]struct{})
	sc := bufio.NewScanner(lr)
	sc.Buffer(make([]byte, 0, 4096), 4096)
	for sc.Scan() {
		line := strings.ToLower(norm.NFKC.String(strings.TrimSpace(sc.Text())))
		if line == "" {
			continue
		}
		if len(set) >= maxCommonEntries {
			return nil, fmt.Errorf("common-password list: more than %d entries", maxCommonEntries)
		}
		set[line] = struct{}{}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("common-password list: %w", err)
	}
	if lr.N <= 0 {
		return nil, fmt.Errorf("common-password list: larger than %d bytes", maxCommonBytes)
	}
	if len(set) == 0 {
		return nil, errors.New("common-password list: no entries")
	}
	return &CommonPasswords{set: set}, nil
}

// LoadCommonPasswordsFile opens path and loads it.
func LoadCommonPasswordsFile(path string) (*CommonPasswords, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("common-password list: %w", err)
	}
	defer f.Close()
	return LoadCommonPasswords(f)
}

// CommonPasswordsFromEnv loads QINQIN_COMMON_PASSWORDS_FILE; nil, nil when it
// is unset. A set but unreadable file is an error (the server refuses to
// start rather than run without the check it was told to make).
func CommonPasswordsFromEnv(getenv func(string) string) (*CommonPasswords, error) {
	path := strings.TrimSpace(getenv("QINQIN_COMMON_PASSWORDS_FILE"))
	if path == "" {
		return nil, nil
	}
	c, err := LoadCommonPasswordsFile(path)
	if err != nil {
		return nil, fmt.Errorf("QINQIN_COMMON_PASSWORDS_FILE: %w", err)
	}
	return c, nil
}

// Len is the number of entries (0 for nil).
func (c *CommonPasswords) Len() int {
	if c == nil {
		return 0
	}
	return len(c.set)
}

// Contains reports whether password, lower-cased (after NFKC), or that form
// without its trailing special characters, is on the list.
func (c *CommonPasswords) Contains(password string) bool {
	if c.Len() == 0 {
		return false
	}
	low := strings.ToLower(norm.NFKC.String(password))
	if _, ok := c.set[low]; ok {
		return true
	}
	stripped := strings.TrimRightFunc(low, isSpecial)
	if stripped == "" || stripped == low {
		return false
	}
	_, ok := c.set[stripped]
	return ok
}

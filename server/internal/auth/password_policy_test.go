package auth_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"qinqin/internal/auth"
)

type policyFixture struct {
	RuleOrder []string `json:"ruleOrder"`
	Defaults  struct {
		MinLength  int `json:"minLength"`
		MaxLength  int `json:"maxLength"`
		MaxAgeDays int `json:"maxAgeDays"`
	} `json:"defaults"`
	Limits struct {
		MinLengthFloor    int `json:"minLengthFloor"`
		MinLengthCeiling  int `json:"minLengthCeiling"`
		MaxAgeDaysCeiling int `json:"maxAgeDaysCeiling"`
	} `json:"limits"`
	Options struct {
		PasswordMinLength int                     `json:"passwordMinLength"`
		PasswordPolicy    auth.PasswordPolicyView `json:"passwordPolicy"`
	} `json:"options"`
	TestList []string `json:"testList"`
	Cases    []struct {
		Name       string   `json:"name"`
		Username   string   `json:"username"`
		MinLength  int      `json:"minLength"`
		Password   string   `json:"password"`
		Failed     []string `json:"failed"`
		ServerOnly []string `json:"serverOnly"`
	} `json:"cases"`
}

func readPolicyFixture(t *testing.T) policyFixture {
	t.Helper()
	raw, err := os.ReadFile("../../../docs/contracts/auth/password-policy.json")
	if err != nil {
		t.Fatal(err)
	}
	var f policyFixture
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestPasswordPolicyFixtureMatchesTheServer(t *testing.T) {
	f := readPolicyFixture(t)
	if !reflect.DeepEqual(f.RuleOrder, auth.PasswordRuleOrder()) {
		t.Errorf("ruleOrder = %v, server %v", f.RuleOrder, auth.PasswordRuleOrder())
	}
	def := auth.DefaultPasswordPolicy()
	if f.Defaults.MinLength != def.MinLength || f.Defaults.MaxAgeDays != def.MaxAgeDays || f.Defaults.MaxLength != auth.MaxPasswordRunes {
		t.Errorf("defaults = %+v, server %+v", f.Defaults, def)
	}
	if f.Limits.MinLengthFloor != auth.PasswordLengthFloor || f.Limits.MinLengthCeiling != auth.PasswordLengthCeiling || f.Limits.MaxAgeDaysCeiling != auth.PasswordMaxAgeCeiling {
		t.Errorf("limits = %+v", f.Limits)
	}
	if got := def.View(); got != f.Options.PasswordPolicy {
		t.Errorf("options view = %+v, fixture %+v", got, f.Options.PasswordPolicy)
	}
	if f.Options.PasswordMinLength != def.MinLength {
		t.Errorf("passwordMinLength = %d", f.Options.PasswordMinLength)
	}
	list, err := auth.LoadCommonPasswords(strings.NewReader(strings.Join(f.TestList, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	if got := (auth.PasswordPolicy{MinLength: 12, Common: list}).View(); !got.NotCommon {
		t.Error("with a list, the view does not say notCommon")
	}
	for _, c := range f.Cases {
		// Without a list the server-only rule is skipped.
		bare := (auth.PasswordPolicy{MinLength: c.MinLength}).Failed(c.Username, c.Password)
		if want := without(c.Failed, c.ServerOnly); !reflect.DeepEqual(bare, want) && !(len(bare) == 0 && len(want) == 0) {
			t.Errorf("%s without a list: failed = %v, want %v", c.Name, bare, want)
		}
		p := auth.PasswordPolicy{MinLength: c.MinLength, Common: list}
		got := p.Failed(c.Username, c.Password)
		if len(got) == 0 && len(c.Failed) == 0 {
			if err := p.Check(c.Username, c.Password); err != nil {
				t.Errorf("%s: Check = %v, want nil", c.Name, err)
			}
			continue
		}
		if !reflect.DeepEqual(got, c.Failed) {
			t.Errorf("%s: failed = %v, want %v", c.Name, got, c.Failed)
			continue
		}
		err := p.Check(c.Username, c.Password)
		if !errors.Is(err, auth.ErrWeakPassword) || auth.PolicyReason(err) == "" {
			t.Errorf("%s: Check = %v, want a weak password with a reason", c.Name, err)
		}
		if !reflect.DeepEqual(auth.PolicyRules(err), c.Failed) {
			t.Errorf("%s: PolicyRules = %v", c.Name, auth.PolicyRules(err))
		}
	}
}

func TestPasswordPolicyMaxLength(t *testing.T) {
	p := auth.DefaultPasswordPolicy()
	ok := "Aa1!" + strings.Repeat("x", auth.MaxPasswordRunes-4)
	if got := p.Failed("alice", ok); len(got) != 0 {
		t.Errorf("256 runes: %v", got)
	}
	if got := p.Failed("alice", ok+"x"); !reflect.DeepEqual(got, []string{"maxLength"}) {
		t.Errorf("257 runes: %v", got)
	}
}

func without(ids, drop []string) []string {
	var out []string
	for _, id := range ids {
		if !slices.Contains(drop, id) {
			out = append(out, id)
		}
	}
	return out
}

// The list is optional (not bundled): plain text or gzip, lower-cased, never
// empty; a nil list holds nothing.
func TestCommonPasswordLoading(t *testing.T) {
	var none *auth.CommonPasswords
	if none.Len() != 0 || none.Contains("password1234") {
		t.Error("a nil list holds something")
	}
	plain, err := auth.LoadCommonPasswords(strings.NewReader("Password1234\n\n  qwerty123456 \n"))
	if err != nil || plain.Len() != 2 {
		t.Fatalf("plain = %v, %v", plain.Len(), err)
	}
	for _, pw := range []string{"password1234", "PASSWORD1234", "Password1234!!", "Qwerty123456"} {
		if !plain.Contains(pw) {
			t.Errorf("%q is not common", pw)
		}
	}
	if plain.Contains("Correct-Horse-7") || plain.Contains("Pass!word1234") {
		t.Error("an unlisted password is common")
	}
	var gz bytes.Buffer
	zw := gzip.NewWriter(&gz)
	zw.Write([]byte("password1234\n"))
	zw.Close()
	if z, err := auth.LoadCommonPasswords(&gz); err != nil || !z.Contains("password1234") {
		t.Errorf("gzip = %v", err)
	}
	if _, err := auth.LoadCommonPasswords(strings.NewReader("\n \n")); err == nil {
		t.Error("an empty list loaded")
	}
	if c, err := auth.CommonPasswordsFromEnv(func(string) string { return "" }); c != nil || err != nil {
		t.Errorf("unset = %v, %v", c, err)
	}
	if _, err := auth.CommonPasswordsFromEnv(func(string) string { return "/nonexistent/list.txt" }); err == nil {
		t.Error("a missing file loaded")
	}
	path := t.TempDir() + "/list.txt"
	os.WriteFile(path, []byte("password1234\n"), 0o600)
	if c, err := auth.CommonPasswordsFromEnv(func(string) string { return path }); err != nil || c.Len() != 1 {
		t.Errorf("file = %v, %v", c.Len(), err)
	}
}

func TestPasswordPolicyValidate(t *testing.T) {
	cases := []struct {
		p  auth.PasswordPolicy
		ok bool
	}{
		{auth.PasswordPolicy{MinLength: 12}, true},
		{auth.PasswordPolicy{MinLength: 11}, false},
		{auth.PasswordPolicy{MinLength: 128}, true},
		{auth.PasswordPolicy{MinLength: 129}, false},
		{auth.PasswordPolicy{MinLength: 12, MaxAgeDays: 3650}, true},
		{auth.PasswordPolicy{MinLength: 12, MaxAgeDays: 3651}, false},
		{auth.PasswordPolicy{MinLength: 12, MaxAgeDays: -1}, false},
	}
	for _, c := range cases {
		err := c.p.Validate()
		if (err == nil) != c.ok || (err != nil && !errors.Is(err, auth.ErrInvalidSetting)) {
			t.Errorf("Validate(%+v) = %v, want ok %v", c.p, err, c.ok)
		}
	}
}

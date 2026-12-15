package auth_test

import (
	"errors"
	"reflect"
	"testing"

	"qinqin/internal/auth"
)

// PlanSignIn follows the smtp-mfa spec section 5 for the password, emailed
// code, reset and provider first factors (a passkey sign-in never asks).
func TestPlanSignIn(t *testing.T) {
	totp := auth.MFAState{TOTP: true, Email: true}
	email := auth.MFAState{Email: true}
	none := auth.MFAState{}
	on := auth.Settings{EmailPolicy: "optional"}
	enforced := auth.Settings{EmailPolicy: "optional", MFAEnforced: true}
	pw := func(has bool) func() (bool, error) { return func() (bool, error) { return has, nil } }
	for _, c := range []struct {
		name    string
		f       auth.SignInFacts
		want    auth.SignInPlan
		wantErr error
	}{
		{"authenticator after a password offers email too",
			auth.SignInFacts{Factor: auth.FactorPassword, MFA: totp, Settings: on, VerifiedEmail: true, MailWorks: true},
			auth.SignInPlan{Kind: auth.PlanChallenge, Methods: []string{"totp", "recovery", "email"}}, nil},
		{"authenticator after an emailed code offers no email",
			auth.SignInFacts{Factor: auth.FactorEmailCode, MFA: totp, Settings: on, VerifiedEmail: true, MailWorks: true},
			auth.SignInPlan{Kind: auth.PlanChallenge, Methods: []string{"totp", "recovery"}}, nil},
		{"authenticator while mail is down offers no email",
			auth.SignInFacts{Factor: auth.FactorPassword, MFA: totp, Settings: on, VerifiedEmail: true},
			auth.SignInPlan{Kind: auth.PlanChallenge, Methods: []string{"totp", "recovery"}}, nil},
		{"authenticator with the email policy off offers no email",
			auth.SignInFacts{Factor: auth.FactorPassword, MFA: totp, Settings: auth.Settings{EmailPolicy: "off"}, VerifiedEmail: true, MailWorks: true},
			auth.SignInPlan{Kind: auth.PlanChallenge, Methods: []string{"totp", "recovery"}}, nil},
		{"authenticator without the email method offers no email",
			auth.SignInFacts{Factor: auth.FactorPassword, MFA: auth.MFAState{TOTP: true}, Settings: on, VerifiedEmail: true, MailWorks: true},
			auth.SignInPlan{Kind: auth.PlanChallenge, Methods: []string{"totp", "recovery"}}, nil},
		{"passkey only",
			auth.SignInFacts{Factor: auth.FactorPassword, MFA: auth.MFAState{Passkeys: 1}, Settings: on},
			auth.SignInPlan{Kind: auth.PlanChallenge, Methods: []string{"passkey", "recovery"}}, nil},
		{"email step after a password",
			auth.SignInFacts{Factor: auth.FactorPassword, MFA: email, Settings: on, VerifiedEmail: true, MailWorks: true},
			auth.SignInPlan{Kind: auth.PlanChallenge, Methods: []string{"email"}}, nil},
		{"email step while mail is down fails closed",
			auth.SignInFacts{Factor: auth.FactorPassword, MFA: email, Settings: on, VerifiedEmail: true},
			auth.SignInPlan{}, auth.ErrMailUnavailable},
		{"email step after an emailed code needs the password",
			auth.SignInFacts{Factor: auth.FactorEmailCode, MFA: email, Settings: on, VerifiedEmail: true, MailWorks: true},
			auth.SignInPlan{}, auth.ErrPasswordRequired},
		{"email step after a reset: sign in with the new password",
			auth.SignInFacts{Factor: auth.FactorReset, MFA: email, Settings: on, VerifiedEmail: true, MailWorks: true},
			auth.SignInPlan{Kind: auth.PlanChanged}, nil},
		{"email step after a provider with a password",
			auth.SignInFacts{Factor: auth.FactorProvider, MFA: email, Settings: on, VerifiedEmail: true, MailWorks: true, HasPassword: pw(true)},
			auth.SignInPlan{}, auth.ErrPasswordRequired},
		{"email step after a provider without a password enrols",
			auth.SignInFacts{Factor: auth.FactorProvider, MFA: email, Settings: on, VerifiedEmail: true, MailWorks: true, TOTPAvailable: true, HasPassword: pw(false)},
			auth.SignInPlan{Kind: auth.PlanEnroll, Methods: []string{"totp", "email"}}, nil},
		{"enforced with a verified address asks for email",
			auth.SignInFacts{Factor: auth.FactorPassword, MFA: none, Settings: enforced, VerifiedEmail: true, MailWorks: true},
			auth.SignInPlan{Kind: auth.PlanChallenge, Methods: []string{"email"}}, nil},
		{"enforced without an address enrols",
			auth.SignInFacts{Factor: auth.FactorPassword, MFA: none, Settings: enforced, MailWorks: true, TOTPAvailable: true},
			auth.SignInPlan{Kind: auth.PlanEnroll, Methods: []string{"totp", "email"}}, nil},
		{"enforcement counts only while mail works, but a verified address still fails closed",
			auth.SignInFacts{Factor: auth.FactorPassword, MFA: none, Settings: enforced, VerifiedEmail: true},
			auth.SignInPlan{}, auth.ErrMailUnavailable},
		{"enforcement off while mail is down",
			auth.SignInFacts{Factor: auth.FactorPassword, MFA: none, Settings: enforced},
			auth.SignInPlan{}, nil},
		{"enforced after a reset enrols",
			auth.SignInFacts{Factor: auth.FactorReset, MFA: none, Settings: enforced, MailWorks: true, TOTPAvailable: true},
			auth.SignInPlan{Kind: auth.PlanEnroll, Methods: []string{"totp", "email"}}, nil},
		{"enforced after an emailed code needs the password",
			auth.SignInFacts{Factor: auth.FactorEmailCode, MFA: none, Settings: enforced, MailWorks: true},
			auth.SignInPlan{}, auth.ErrPasswordRequired},
		{"enforced after a provider enrols",
			auth.SignInFacts{Factor: auth.FactorProvider, MFA: none, Settings: enforced, MailWorks: true},
			auth.SignInPlan{Kind: auth.PlanEnroll, Methods: []string{"email"}}, nil},
		{"nothing set up",
			auth.SignInFacts{Factor: auth.FactorPassword, MFA: none, Settings: on, VerifiedEmail: true, MailWorks: true},
			auth.SignInPlan{}, nil},
		{"provider with nothing set up",
			auth.SignInFacts{Factor: auth.FactorProvider, MFA: none, Settings: on},
			auth.SignInPlan{}, nil},
	} {
		got, err := auth.PlanSignIn(c.f)
		if !errors.Is(err, c.wantErr) || (err == nil && c.wantErr != nil) || !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, %v; want %+v, %v", c.name, got, err, c.want, c.wantErr)
		}
	}
}

package auth

import "errors"

// First factors: what proved the person before the second step.
const (
	FactorPassword  = "password"
	FactorEmailCode = "email_code" // an emailed sign-in code
	FactorReset     = "reset"      // a reset link
	FactorPasskey   = "passkey"    // a passkey with user verification: both factors at once (#156)
	FactorProvider  = "provider"   // a sign-in provider (#337): one factor unless the admin trusts its two-step sign-in
)

// Kinds of SignInPlan.
const (
	PlanNone      = ""
	PlanChallenge = "challenge" // a second step
	PlanEnroll    = "enroll"    // a restricted enrolment session
	PlanChanged   = "changed"   // a reset: sign in with the new password
)

var (
	// ErrPasswordRequired: an emailed code alone is one factor, so a user
	// whose only second step is email must use the password.
	ErrPasswordRequired = errors.New("password required")
	// ErrMailUnavailable: the account's second step is an emailed code and
	// mail does not work. Sign-in fails closed instead of skipping the step.
	ErrMailUnavailable = errors.New("mail unavailable")
)

// SignInPlan is what follows a proven first factor: nothing, a second step
// (Methods: "totp", "passkey", "recovery", "email"), an enrolment session
// (Methods: what can be enrolled), or, after a reset, a password sign-in.
type SignInPlan struct {
	Kind    string
	Methods []string
}

// SignInFacts are what PlanSignIn decides on.
type SignInFacts struct {
	// Factor is the first factor proven (Factor*).
	Factor   string
	MFA      MFAState
	Settings Settings
	// VerifiedEmail: the account has a verified address.
	VerifiedEmail bool
	// MailWorks: the server can send mail.
	MailWorks bool
	// TOTPAvailable: authenticators can be enrolled.
	TOTPAvailable bool
	// HasPassword reports whether the account has a password; asked only
	// after a provider sign-in of an account whose second step is or would
	// be an emailed code (its email method, or enforcement with a verified
	// address).
	HasPassword func() (bool, error)
}

// EmailMethodUsable reports whether an emailed code can be a second step
// for the account: the address is verified, the policy uses addresses and
// mail works.
func (f SignInFacts) EmailMethodUsable() bool {
	return f.VerifiedEmail && f.Settings.EmailPolicy != "off" && f.MailWorks
}

// PlanSignIn applies the rules of the smtp-mfa spec section 5 after a first
// factor was proven:
//  1. an authenticator or a passkey -> second step (totp and/or passkey,
//     recovery, + email when that method is on and usable);
//  2. the email method on and usable -> email;
//  3. enforced (and mail works) with a verified address -> email;
//  4. enforced -> an enrolment session;
//  5. nothing.
//
// The email method is offered only after a PASSWORD: a reset link or an
// emailed sign-in code already proved the mailbox, and the mailbox must not
// also be the second factor. After those, an authenticator is asked for; a
// user without one whose second step is email gets no session (a reset
// answers PlanChanged: sign in with the new password; an emailed code
// answers ErrPasswordRequired). A user whose only second step is email is
// mailbox-only by construction and fails closed (ErrMailUnavailable) while
// mail is down. Enforcement counts only while mail works.
func PlanSignIn(f SignInFacts) (SignInPlan, error) {
	st, set := f.MFA, f.Settings
	enforced := set.MFAEnforced && f.MailWorks
	usable := f.EmailMethodUsable()
	addr := f.VerifiedEmail && set.EmailPolicy != "off"
	// Would this account have an email second step if mail worked?
	dependent := !st.SecondStep() && (st.Email || (set.MFAEnforced && addr))
	enroll := func() SignInPlan {
		var methods []string
		if f.TOTPAvailable {
			methods = append(methods, "totp")
		}
		if f.MailWorks && set.EmailPolicy != "off" {
			methods = append(methods, "email")
		}
		return SignInPlan{Kind: PlanEnroll, Methods: methods}
	}
	switch {
	case st.SecondStep():
		// An authenticator or a passkey (#156): either answers, as does a
		// recovery code.
		var methods []string
		if st.TOTP {
			methods = append(methods, "totp")
		}
		if st.Passkeys > 0 {
			methods = append(methods, "passkey")
		}
		methods = append(methods, "recovery")
		if f.Factor == FactorPassword && st.Email && usable {
			methods = append(methods, "email")
		}
		return SignInPlan{Kind: PlanChallenge, Methods: methods}, nil
	case f.Factor == FactorProvider:
		// Like an emailed code, a provider is not followed by an emailed
		// code (the mailbox may be the provider's own account): an account
		// whose second step is email signs in with its password; one
		// without a password (made through a provider) enrols instead.
		if dependent {
			has, err := f.HasPassword()
			if err != nil {
				return SignInPlan{}, err
			}
			if has {
				return SignInPlan{}, ErrPasswordRequired
			}
			return enroll(), nil
		}
		if enforced {
			return enroll(), nil
		}
		return SignInPlan{}, nil
	case f.Factor == FactorEmailCode:
		if dependent || enforced {
			return SignInPlan{}, ErrPasswordRequired
		}
		return SignInPlan{}, nil
	case f.Factor == FactorReset:
		switch {
		case dependent:
			return SignInPlan{Kind: PlanChanged}, nil
		case enforced:
			return enroll(), nil
		}
		return SignInPlan{}, nil
	case dependent && !usable:
		return SignInPlan{}, ErrMailUnavailable
	case st.Email && usable, enforced && usable:
		return SignInPlan{Kind: PlanChallenge, Methods: []string{"email"}}, nil
	case enforced:
		return enroll(), nil
	}
	return SignInPlan{}, nil
}

package auth

import (
	"errors"
	"strings"
)

// Provider kinds (#343): OpenID Connect, or one of the built-in OAuth 2.0
// adapters for providers without OpenID Connect. An adapter has fixed
// endpoints (in the api package) and a fixed issuer, which keeps a subject
// unique per issuer as for OpenID Connect.

// The kinds of a provider.
const (
	KindOIDC    = "oidc"
	KindGitHub  = "github"
	KindDiscord = "discord"
	KindX       = "x"
)

// ErrOIDCKind: an unknown provider kind, or a setting the kind cannot have.
var ErrOIDCKind = errors.New("oidc provider kind invalid")

// OAuthKind is what qinqin knows of a built-in adapter.
type OAuthKind struct {
	// Issuer is the fixed address stored as the provider's issuer.
	Issuer string
	// Scopes are always asked for (the extra scopes come after them).
	Scopes []string
}

// OAuthKinds are the built-in adapters. GitHub: the account and its
// e-mail addresses; Discord: the account and its e-mail; X: the account
// (its e-mail only when the extra scope users.email is added and the app
// may ask for it).
var OAuthKinds = map[string]OAuthKind{
	// GitHub: /user needs no scope; user:email reads the addresses.
	KindGitHub:  {Issuer: "https://github.com", Scopes: []string{"user:email"}},
	KindDiscord: {Issuer: "https://discord.com", Scopes: []string{"identify", "email"}},
	KindX:       {Issuer: "https://x.com", Scopes: []string{"users.read", "tweet.read"}},
}

// oidcAlwaysScopes are asked of every OpenID Connect provider.
var oidcAlwaysScopes = []string{"openid", "email", "profile"}

// AlwaysScopes are the scopes asked of every provider of kind.
func AlwaysScopes(kind string) []string {
	if k, ok := OAuthKinds[kind]; ok {
		return k.Scopes
	}
	return oidcAlwaysScopes
}

// cleanOIDCKind checks a kind; "" is OpenID Connect.
func cleanOIDCKind(kind string) (string, error) {
	if kind == "" || kind == KindOIDC {
		return KindOIDC, nil
	}
	if _, ok := OAuthKinds[kind]; ok {
		return kind, nil
	}
	return "", ErrOIDCKind
}

// kindIssuer is the issuer a provider of kind stores: the one given for
// OpenID Connect, the fixed one of an adapter ("" or exactly it may be
// given).
func kindIssuer(kind, issuer string) (string, error) {
	k, ok := OAuthKinds[kind]
	if !ok {
		return issuer, CheckIssuerURL(issuer)
	}
	if issuer != "" && issuer != k.Issuer {
		return "", ErrOIDCIssuer
	}
	return k.Issuer, nil
}

// cleanOIDCScopes keeps the extra scopes: space-separated tokens of
// printable ASCII without quotes or backslashes (RFC 6749 3.3), without
// those that are always asked of the kind.
func cleanOIDCScopes(kind, scopes string) (string, error) {
	if len(scopes) > maxOIDCScopes {
		return "", ErrOIDCScopes
	}
	var out []string
	seen := map[string]bool{}
	for _, s := range AlwaysScopes(kind) {
		seen[s] = true
	}
	for _, tok := range strings.Fields(scopes) {
		for _, r := range tok {
			if r < 0x21 || r > 0x7e || r == '"' || r == '\\' {
				return "", ErrOIDCScopes
			}
		}
		if !seen[tok] {
			seen[tok] = true
			out = append(out, tok)
		}
	}
	return strings.Join(out, " "), nil
}

// checkKindGroups refuses group rules for an adapter: only an OpenID
// Connect ID token carries a groups claim (#379).
func checkKindGroups(kind, claim string, rules int) error {
	if kind != KindOIDC && (claim != "" || rules > 0) {
		return ErrOIDCKind
	}
	return nil
}

// ProbeProvider is the disabled-in-store copy of a provider to create that
// the api discovers before storing it: the kind and the issuer checked.
func ProbeProvider(in OIDCProviderInput) (OIDCProvider, error) {
	kind, err := cleanOIDCKind(in.Kind)
	if err != nil {
		return OIDCProvider{}, err
	}
	issuer, err := kindIssuer(kind, in.Issuer)
	if err != nil {
		return OIDCProvider{}, err
	}
	return OIDCProvider{Slug: in.Slug, Kind: kind, Issuer: issuer, ClientID: in.ClientID, Enabled: in.Enabled, UpdatedAt: "probe"}, nil
}

// ErrOIDCSecretRequired: GitHub has no public clients; its token endpoint
// wants the client secret even with PKCE.
var ErrOIDCSecretRequired = errors.New("oidc client secret required")

// checkKindSecret refuses a GitHub provider without a client secret.
func checkKindSecret(kind string, none bool) error {
	if kind == KindGitHub && none {
		return ErrOIDCSecretRequired
	}
	return nil
}

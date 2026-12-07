package api

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"qinqin/internal/auth"
	"qinqin/internal/netguard"
)

// The provider side of OpenID Connect (#337): discovery, the key set and
// the token exchange, all through one guarded HTTP client. Nothing here
// logs a code, a token, a nonce or a provider's error text.

const (
	oidcHTTPTimeout   = 10 * time.Second
	oidcMaxBody       = 1 << 20
	oidcDiscoveryTTL  = time.Hour
	oidcCallbackPath  = "/api/auth/oidc/callback"
	oidcScopesAlways  = "openid email profile"
	oidcAppReturnBase = "qinqin://oidc"
)

// WithOIDCPolicy sets the network guard of the provider client
// (QINQIN_OIDC_ALLOW_PRIVATE admits private addresses; tests use it for
// their loopback provider).
func WithOIDCPolicy(p netguard.GuardPolicy) Option {
	return func(s *server) { s.authArea.oidcPolicy = p }
}

// limitedBody caps what the client reads of one answer.
type limitedBody struct {
	io.Reader
	io.Closer
}

type limitTransport struct{ next http.RoundTripper }

func (t limitTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	resp, err := t.next.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	resp.Body = limitedBody{Reader: io.LimitReader(resp.Body, oidcMaxBody), Closer: resp.Body}
	return resp, nil
}

// errOIDCInsecure: an endpoint that is not https (or loopback http).
var errOIDCInsecure = errors.New("oidc endpoint is not https")

// schemeTransport refuses every request that is not https or loopback http,
// whatever discovery said.
type schemeTransport struct{ next http.RoundTripper }

func (t schemeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	if !oidcEndpointOK(r.URL) {
		return nil, errOIDCInsecure
	}
	return t.next.RoundTrip(r)
}

func oidcEndpointOK(u *url.URL) bool {
	if u == nil || u.Host == "" || u.User != nil {
		return false
	}
	switch u.Scheme {
	case "https":
		return true
	case "http":
		return auth.IsLoopbackHost(u.Hostname())
	}
	return false
}

// oidcHTTPClient is the client of every provider request: a guarded dialer
// (netguard), no proxy, no redirects, a timeout and a body cap.
func (s *authAPI) oidcHTTPClient() *http.Client {
	s.oidcClientOnce.Do(func() {
		tr := &http.Transport{
			Proxy:                 nil,
			DialContext:           netguard.DialContext(s.oidcPolicy, net.DefaultResolver),
			ForceAttemptHTTP2:     true,
			TLSHandshakeTimeout:   oidcHTTPTimeout,
			ResponseHeaderTimeout: oidcHTTPTimeout,
			MaxIdleConns:          10,
			IdleConnTimeout:       90 * time.Second,
		}
		s.oidcClient = &http.Client{
			Timeout:   oidcHTTPTimeout,
			Transport: schemeTransport{limitTransport{tr}},
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	})
	return s.oidcClient
}

// oidcRuntime is a discovered provider: its endpoints and ID token verifier.
type oidcRuntime struct {
	key      string
	provider *oidc.Provider
	at       time.Time
}

type oidcCache struct {
	mu sync.Mutex
	m  map[int64]oidcRuntime
}

func oidcCacheKey(p auth.OIDCProvider) string {
	return p.Issuer + "|" + p.ClientID + "|" + p.UpdatedAt
}

// errOIDCDiscovery: the provider could not be discovered (unreachable, not
// https, a mismatched issuer, a bad document).
var errOIDCDiscovery = errors.New("oidc discovery failed")

// discoveryError carries the failure kind (never the provider's text).
type discoveryError struct{ kind string }

func (e discoveryError) Error() string        { return "oidc discovery failed: " + e.kind }
func (e discoveryError) Is(target error) bool { return target == errOIDCDiscovery }

// discoveryKind is the kind of a discover error, "failed" for any other.
func discoveryKind(err error) string {
	var de discoveryError
	if errors.As(err, &de) {
		return de.kind
	}
	return "failed"
}

// discover returns the provider's runtime, from the cache when fresh. The
// discovered issuer must equal the configured one (go-oidc), and every
// endpoint must be https (or loopback http).
func (s *authAPI) discover(ctx context.Context, p auth.OIDCProvider) (oidcRuntime, error) {
	key := oidcCacheKey(p)
	s.oidcRuntimes.mu.Lock()
	rt, ok := s.oidcRuntimes.m[p.ID]
	s.oidcRuntimes.mu.Unlock()
	if ok && rt.key == key && s.now().Sub(rt.at) < oidcDiscoveryTTL {
		return rt, nil
	}
	if err := auth.CheckIssuerURL(p.Issuer); err != nil {
		return oidcRuntime{}, discoveryError{"insecure"}
	}
	// The provider keeps this context for its key fetches: no deadline of
	// the request, only the client (which has its own timeout).
	cctx := oidc.ClientContext(context.WithoutCancel(ctx), s.oidcHTTPClient())
	prov, err := oidc.NewProvider(cctx, p.Issuer)
	if err != nil {
		return oidcRuntime{}, discoveryError{oidcErrorKind(err)}
	}
	var meta struct {
		Auth    string   `json:"authorization_endpoint"`
		Token   string   `json:"token_endpoint"`
		JWKS    string   `json:"jwks_uri"`
		Methods []string `json:"code_challenge_methods_supported"`
	}
	if err := prov.Claims(&meta); err != nil {
		return oidcRuntime{}, discoveryError{"document"}
	}
	for _, raw := range []string{meta.Auth, meta.Token, meta.JWKS} {
		u, err := url.Parse(raw)
		if err != nil || !oidcEndpointOK(u) {
			return oidcRuntime{}, discoveryError{"insecure"}
		}
	}
	if len(meta.Methods) > 0 {
		s256 := false
		for _, m := range meta.Methods {
			s256 = s256 || m == "S256"
		}
		if !s256 {
			return oidcRuntime{}, discoveryError{"no_pkce"}
		}
	}
	rt = oidcRuntime{key: key, provider: prov, at: s.now()}
	s.oidcRuntimes.mu.Lock()
	if s.oidcRuntimes.m == nil {
		s.oidcRuntimes.m = map[int64]oidcRuntime{}
	}
	s.oidcRuntimes.m[p.ID] = rt
	s.oidcRuntimes.mu.Unlock()
	return rt, nil
}

// oidcErrorKind names a provider failure without its text (which can quote
// a URL or a provider message).
func oidcErrorKind(err error) string {
	var mismatch *oidc.IssuerMismatchError
	var expired *oidc.TokenExpiredError
	switch {
	case errors.As(err, &mismatch):
		return "issuer_mismatch"
	case errors.As(err, &expired):
		return "expired"
	case errors.Is(err, errOIDCInsecure):
		return "insecure"
	case errors.Is(err, netguard.ErrBlocked):
		return "blocked"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	}
	return "failed"
}

// oauthConfig is the authorization code configuration of a provider.
func (s *authAPI) oauthConfig(p auth.OIDCProvider, rt oidcRuntime, secret string) *oauth2.Config {
	scopes := strings.Fields(oidcScopesAlways + " " + p.Scopes)
	return &oauth2.Config{
		ClientID:     p.ClientID,
		ClientSecret: secret,
		Endpoint:     rt.provider.Endpoint(),
		RedirectURL:  s.oidcRedirectURI(),
		Scopes:       scopes,
	}
}

// oidcRedirectURI is QINQIN_PUBLIC_URL + the callback path, "" when the
// public address cannot carry provider sign-ins.
func (s *authAPI) oidcRedirectURI() string {
	if _, _, reason := s.oidcAddress(); reason != "" {
		return ""
	}
	return strings.TrimRight(s.publicURL, "/") + oidcCallbackPath
}

// oidcAddress checks QINQIN_PUBLIC_URL for provider sign-ins (the mail
// settings' address is never used: the redirect URI is registered at the
// provider and must not move at run time). Same rule as passkeys.
func (s *authAPI) oidcAddress() (origin, host, reason string) {
	if s.publicURL == "" {
		return "", "", "no_public_url"
	}
	return passkeyOrigin(s.publicURL)
}

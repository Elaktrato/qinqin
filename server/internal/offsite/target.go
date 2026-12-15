package offsite

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"qinqin/internal/netguard"
)

// Target is where backups go. Names are bare object names (names.go); a
// target adds its own folder or prefix.
type Target interface {
	// Prepare checks the target is reachable and creates its folder where
	// that is the target's way (WebDAV).
	Prepare(ctx context.Context) error
	// Put stores size bytes of body under name; sha256 is their hex digest.
	Put(ctx context.Context, name string, body io.Reader, size int64, sha256 string) error
	Get(ctx context.Context, name string) (io.ReadCloser, error)
	Delete(ctx context.Context, name string) error
	// List names the objects directly in the target's folder or prefix.
	List(ctx context.Context) ([]string, error)
}

// MaxObject is the largest backup one PUT can store (S3's limit).
const MaxObject = 5 << 30

// Net is how a target's HTTP client is made: the network policy, and in
// tests a certificate pool and a resolver.
type Net struct {
	Policy   netguard.GuardPolicy
	RootCAs  *x509.CertPool
	Resolver *net.Resolver
}

// client is an HTTP client for one target: the netguard dialer (checked at
// dial time, after DNS), no environment proxy (it would bypass the guard),
// TLS 1.2 or newer, redirects never followed.
func (n Net) client() *http.Client {
	tr := &http.Transport{
		Proxy:                 nil,
		DialContext:           netguard.DialContext(n.Policy, n.Resolver),
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: n.RootCAs},
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 2 * time.Minute,
		ExpectContinueTimeout: 5 * time.Second,
		MaxIdleConns:          2,
		IdleConnTimeout:       30 * time.Second,
	}
	return &http.Client{Transport: tr, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

// ErrURL means a configured URL is not an https URL the policy admits.
var ErrURL = errors.New("offsite: the address must be an https URL without credentials, query or fragment")

// ParseHTTPS validates a configured endpoint or folder URL: https, a host
// the policy admits, no user info, query or fragment.
func ParseHTTPS(raw string, p netguard.GuardPolicy) (*url.URL, error) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" ||
		u.ForceQuery || u.Fragment != "" || strings.Contains(raw, "#") || u.Opaque != "" || len(raw) > 2048 {
		return nil, ErrURL
	}
	for _, r := range raw {
		if r <= ' ' || r > '~' {
			return nil, ErrURL
		}
	}
	if err := netguard.CheckHost(u.Hostname(), p); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrURL, err)
	}
	return u, nil
}

// statusError maps an HTTP answer of a target to a coded error. The status
// alone is kept: a body may echo a request detail.
func statusError(op string, status int) error {
	err := fmt.Errorf("offsite: %s: HTTP %d", op, status)
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return fail(CodeDenied, err)
	case status == http.StatusNotFound:
		return fail(CodeNotFound, err)
	case status == http.StatusRequestEntityTooLarge || status == http.StatusInsufficientStorage:
		return fail(CodeTooLarge, err)
	}
	return fail(CodeTarget, err)
}

// netError codes a transport failure; the URL is cut out (url.Error names
// it, and an S3 query or a WebDAV path is configuration, not for a log).
func netError(op string, err error) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		err = ue.Err
	}
	return fail(classifyNet(err), fmt.Errorf("offsite: %s: %w", op, err))
}

// drain discards a bounded rest of a body so the connection can be reused.
func drain(r io.ReadCloser) {
	_, _ = io.Copy(io.Discard, io.LimitReader(r, 64<<10))
	r.Close()
}

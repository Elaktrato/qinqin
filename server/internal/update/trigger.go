package update

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unicode"

	"qinqin/internal/netguard"
)

// Limits of a provider call.
const (
	// TriggerLimit bounds a whole provider request; Watchtower answers only
	// once it has pulled the image.
	TriggerLimit = 10 * time.Minute
	probeLimit   = 10 * time.Second
	maxReply     = 64 << 10
	maxStatus    = 4 << 10
	maxMessage   = 200
)

// TriggerRequest is what an update asks of the provider.
type TriggerRequest struct {
	AttemptID int64
	Nonce     string // pairs the host agent's status with this request
	Image     Image
	Target    string // the release version, without v
}

// Provider calls the configured deployment provider. Its client follows no
// redirect, uses no proxy and dials only addresses the guard allows.
type Provider struct {
	cfg    ProviderConfig
	roots  *x509.CertPool // tests: the fake server's certificate
	client *http.Client
}

// NewProvider wraps a configuration.
func NewProvider(c ProviderConfig) *Provider { return &Provider{cfg: c} }

// Config is the provider's configuration.
func (p *Provider) Config() ProviderConfig { return p.cfg }

// SetRootsForTest trusts a test server's certificate.
func (p *Provider) SetRootsForTest(roots *x509.CertPool) { p.roots, p.client = roots, nil }

// dialControl refuses any address the guard refuses and, for plain http, any
// address that is not private: a token never crosses a public route in
// clear text.
func dialControl(scheme string, allowPrivate bool) func(network, address string, _ syscall.RawConn) error {
	policy := netguard.GuardPolicy{AllowPrivate: allowPrivate}
	return func(_, address string, _ syscall.RawConn) error {
		ap, err := netip.ParseAddrPort(address)
		if err != nil {
			return netguard.Blocked("address")
		}
		a := ap.Addr().Unmap()
		if !netguard.AllowedAddr(a, policy) {
			return netguard.Blocked("address")
		}
		if scheme != "https" && !netguard.PrivateClass(a) {
			return netguard.Blocked("plain http to a public address")
		}
		return nil
	}
}

func (p *Provider) dialer() *net.Dialer {
	return &net.Dialer{Timeout: netguard.DialTimeout, Control: dialControl(p.cfg.url.Scheme, p.cfg.AllowPrivate)}
}

func (p *Provider) httpClient() *http.Client {
	if p.client != nil {
		return p.client
	}
	tr := &http.Transport{
		Proxy:                  nil,
		DialContext:            p.dialer().DialContext,
		TLSClientConfig:        &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: p.roots},
		TLSHandshakeTimeout:    probeLimit,
		DisableKeepAlives:      true,
		MaxResponseHeaderBytes: maxReply,
	}
	p.client = &http.Client{
		Transport: tr,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	return p.client
}

// classify maps a transport error to a kind. The error itself is dropped: its
// text carries the URL.
func classify(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, netguard.ErrBlocked):
		return fail(FailBlocked)
	case errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil:
		return fail(FailTimeout)
	}
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return fail(FailTimeout)
	}
	return fail(FailUnreachable)
}

// Trigger asks the provider to pull the new image and recreate qinqin. A nil
// error means the provider accepted the request; a *ProviderError names why
// not. ctx bounds the call (the caller adds TriggerLimit).
func (p *Provider) Trigger(ctx context.Context, r TriggerRequest) error {
	switch p.cfg.Kind {
	case KindAgent:
		return p.writeAgentRequest(r)
	case KindPortainer, KindWatchtower:
	default:
		return fail(FailRejected)
	}
	if !p.cfg.Configured() {
		return fail(FailRejected)
	}
	u := *p.cfg.url
	method := http.MethodPost
	if p.cfg.Kind == KindWatchtower {
		// UNVERIFIED 2026-12-01: Watchtower's HTTP API (`--http-api-update`)
		// serves /v1/update for any method, and `image` limits the update to
		// those repositories.
		u.Path = strings.TrimRight(u.Path, "/") + "/v1/update"
		q := u.Query()
		if r.Image.Repo != "" {
			q.Set("image", r.Image.Repo)
		}
		u.RawQuery = q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, u.String(), http.NoBody)
	if err != nil {
		return fail(FailRejected)
	}
	req.Header.Set("User-Agent", "qinqin-update")
	if p.cfg.Kind == KindWatchtower {
		req.Header.Set("Authorization", "Bearer "+p.cfg.token)
	}
	resp, err := p.httpClient().Do(req)
	if err != nil {
		return classify(ctx, err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxReply))
	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return nil
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return fail(FailUnauthorized)
	}
	return fail(FailRejected)
}

// Probe checks that the provider can be reached without asking it for
// anything: a connection (and a TLS handshake for https) to its host for the
// HTTP providers, a written and removed probe file for the agent.
func (p *Provider) Probe(ctx context.Context) error {
	if !p.cfg.Configured() {
		return fail(FailRejected)
	}
	if p.cfg.Kind == KindAgent {
		if err := os.MkdirAll(p.cfg.agentDir, 0o700); err != nil {
			return fail(FailNotWritable)
		}
		f, err := os.CreateTemp(p.cfg.agentDir, ".probe-*")
		if err != nil {
			return fail(FailNotWritable)
		}
		name := f.Name()
		f.Close()
		os.Remove(name)
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, probeLimit)
	defer cancel()
	u := p.cfg.url
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	conn, err := p.dialer().DialContext(ctx, "tcp", net.JoinHostPort(u.Hostname(), port))
	if err != nil {
		return classify(ctx, err)
	}
	defer conn.Close()
	if u.Scheme == "https" {
		tc := tls.Client(conn, &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: p.roots, ServerName: u.Hostname()})
		if err := tc.HandshakeContext(ctx); err != nil {
			return classify(ctx, err)
		}
		tc.Close()
	}
	return nil
}

// agentRequest is request.json (deploy/host-agent/qinqin-update.sh reads it).
// It names only a tag: the agent's own config fixes the repository.
type agentRequest struct {
	Version     int    `json:"version"`
	ID          int64  `json:"id"`
	Nonce       string `json:"nonce"`
	Tag         string `json:"tag"`
	RequestedAt string `json:"requestedAt"`
}

func (p *Provider) writeAgentRequest(r TriggerRequest) error {
	dir := p.cfg.agentDir
	if dir == "" {
		return fail(FailNotWritable)
	}
	b, err := json.Marshal(agentRequest{Version: 1, ID: r.AttemptID, Nonce: r.Nonce, Tag: r.Image.TargetTag(r.Target),
		RequestedAt: time.Now().UTC().Format(time.RFC3339)})
	if err != nil {
		return fail(FailRejected)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fail(FailNotWritable)
	}
	f, err := os.CreateTemp(dir, ".request-*")
	if err != nil {
		return fail(FailNotWritable)
	}
	tmp := f.Name()
	_, werr := f.Write(append(b, '\n'))
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(tmp, filepath.Join(dir, "request.json"))
	}
	if werr != nil {
		os.Remove(tmp)
		return fail(FailNotWritable)
	}
	return nil
}

// Agent states in status.json.
const (
	AgentRunning = "running"
	AgentDone    = "done"
	AgentFailed  = "failed"
)

// AgentStatus is status.json, as the host agent wrote it. Message is the
// agent's own text, capped and without control characters.
type AgentStatus struct {
	Nonce   string `json:"nonce"`
	State   string `json:"state"`
	At      string `json:"at"`
	Message string `json:"message,omitempty"`
}

// ReadAgentStatus reads status.json from dir; false when there is none or it
// is unreadable, oversized or names an unknown state.
func ReadAgentStatus(dir string) (AgentStatus, bool) {
	if dir == "" {
		return AgentStatus{}, false
	}
	f, err := os.Open(filepath.Join(dir, "status.json"))
	if err != nil {
		return AgentStatus{}, false
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxStatus+1))
	if err != nil || len(b) > maxStatus {
		return AgentStatus{}, false
	}
	var st AgentStatus
	if json.Unmarshal(b, &st) != nil {
		return AgentStatus{}, false
	}
	switch st.State {
	case AgentRunning, AgentDone, AgentFailed:
	default:
		return AgentStatus{}, false
	}
	if _, err := time.Parse(time.RFC3339, st.At); err != nil {
		st.At = ""
	}
	st.Nonce = clean(st.Nonce, 64)
	st.Message = clean(st.Message, maxMessage)
	return st, true
}

func clean(s string, max int) string {
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= max {
			break
		}
		if unicode.IsControl(r) {
			continue
		}
		b.WriteRune(r)
		n++
	}
	return b.String()
}

package fetchpack

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"sync"
	"syscall"
	"time"

	"qinqin/internal/netguard"
)

// UserAgent is the User-Agent of every fetch request.
const UserAgent = "qinqin-pack-fetch"

// MaxRedirects is the most redirects one download follows.
const MaxRedirects = 5

// The timeout of one download: a base plus the pinned size at a slow but
// steady rate, so a stalled transfer ends while a large one can finish.
const (
	baseTimeout = 2 * time.Minute
	minRate     = 128 << 10 // bytes per second
)

// The states of a fetch (fetch.json, progress.states).
const (
	StateIdle       = "idle"
	StateFetching   = "fetching"
	StateVerifying  = "verifying"
	StateInstalling = "installing"
	StateDone       = "done"
	StateFailed     = "failed"
)

// ErrBusy reports a fetch started while another one runs.
var ErrBusy = errors.New("fetchpack: a fetch is already running")

// ErrFailed reports a download, size, hash or archive failure
// (pack_fetch_failed). Nothing of the fetch is left behind.
var ErrFailed = errors.New("fetchpack: pack fetch failed")

// Progress is a fetch's state: Done of Total download bytes.
type Progress struct {
	State string
	Done  int64
	Total int64
}

// Fetcher runs one fetch at a time. The zero value is ready to use and
// reaches only public addresses over HTTPS.
type Fetcher struct {
	mu   sync.Mutex
	busy bool

	// Set by this package's tests only: admit loopback addresses, trust
	// these roots, and dial these host:port pairs at another address (the
	// dialled address is still checked).
	allowLoopback bool
	rootCAs       *x509.CertPool
	hosts         map[string]string
}

// acquire marks f busy, or returns ErrBusy.
func (f *Fetcher) acquire() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.busy {
		return ErrBusy
	}
	f.busy = true
	return nil
}

func (f *Fetcher) release() {
	f.mu.Lock()
	f.busy = false
	f.mu.Unlock()
}

// allowed reports whether a connection to a may be made: a public address
// (netguard, no private targets), or loopback in this package's tests.
func (f *Fetcher) allowed(a netip.Addr) bool {
	if f.allowLoopback && a.Unmap().IsLoopback() {
		return true
	}
	return netguard.AllowedAddr(a, netguard.GuardPolicy{})
}

// client is the guarded HTTP client of one fetch: the dialled address is
// checked after DNS, every redirect is HTTPS to an allowed host, no proxy
// is used and no compression is asked for (the bytes hashed are the bytes
// sent).
func (f *Fetcher) client() *http.Client {
	dialer := &net.Dialer{
		Timeout: netguard.DialTimeout,
		Control: func(_, address string, _ syscall.RawConn) error {
			ap, err := netip.ParseAddrPort(address)
			if err != nil {
				return netguard.Blocked("address")
			}
			if !f.allowed(ap.Addr()) {
				return netguard.Blocked("address " + ap.Addr().Unmap().String())
			}
			return nil
		},
	}
	dial := func(ctx context.Context, network, addr string) (net.Conn, error) {
		if to, ok := f.hosts[addr]; ok {
			addr = to
		}
		return dialer.DialContext(ctx, network, addr)
	}
	tr := &http.Transport{
		Proxy:                 nil,
		DialContext:           dial,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: f.rootCAs},
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 60 * time.Second,
		DisableCompression:    true,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          4,
		IdleConnTimeout:       30 * time.Second,
	}
	return &http.Client{Transport: tr, CheckRedirect: f.checkRedirect}
}

// checkRedirect follows at most MaxRedirects redirects, each to an HTTPS
// URL whose host is not refused already by its name or IP literal (the
// dialled address is checked again after DNS).
func (f *Fetcher) checkRedirect(req *http.Request, via []*http.Request) error {
	if len(via) > MaxRedirects {
		return fmt.Errorf("more than %d redirects", MaxRedirects)
	}
	if req.URL.Scheme != "https" {
		return errors.New("a redirect to a URL that is not HTTPS")
	}
	host := req.URL.Hostname()
	if a, err := netip.ParseAddr(host); err == nil {
		if !f.allowed(a) {
			return netguard.Blocked("address")
		}
		return nil
	}
	return netguard.CheckHost(host, netguard.GuardPolicy{AllowPrivate: f.allowLoopback})
}

// timeoutFor is the timeout of a download of n bytes.
func timeoutFor(n int64) time.Duration {
	return baseTimeout + time.Duration(n/minRate)*time.Second
}

// download fetches url into dest: through a reader capped at want+1 bytes,
// then a SHA-256 hasher, into dest.tmp, renamed to dest when the size and
// hash match. count gets each chunk's length.
func download(ctx context.Context, client *http.Client, url, dest string, want int64, sum string, count func(int64)) error {
	ctx, cancel := context.WithTimeout(ctx, timeoutFor(want))
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", UserAgent)
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP status %d", resp.StatusCode)
	}
	if resp.ContentLength >= 0 && resp.ContentLength != want {
		return fmt.Errorf("the server announces %d bytes, want %d", resp.ContentLength, want)
	}
	tmp := dest + ".tmp"
	out, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h, countWriter(count)), io.LimitReader(resp.Body, want+1))
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil && n != want {
		err = fmt.Errorf("got %s bytes, want %d", sizeWord(n, want), want)
	}
	if err == nil && hex.EncodeToString(h.Sum(nil)) != sum {
		err = errors.New("the SHA-256 does not match")
	}
	if err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dest)
}

// sizeWord says "more than want" when the cap was hit.
func sizeWord(n, want int64) string {
	if n > want {
		return fmt.Sprintf("more than %d", want)
	}
	return fmt.Sprint(n)
}

// countWriter passes each write's length to count.
type countWriter func(int64)

func (c countWriter) Write(p []byte) (int, error) {
	if c != nil {
		c(int64(len(p)))
	}
	return len(p), nil
}

// failed wraps a download or verification error as ErrFailed, unless the
// caller's ctx ended: then it is ctx's error (a cancellation, not a
// failure).
func failed(ctx context.Context, what string, err error) error {
	if ctx.Err() != nil {
		return fmt.Errorf("fetchpack: %s: %w", what, ctx.Err())
	}
	return fmt.Errorf("%w: %s: %v", ErrFailed, what, err)
}

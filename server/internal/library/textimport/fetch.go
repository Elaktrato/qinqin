package textimport

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"

	"qinqin/internal/netguard"
)

const (
	// FetchTimeout bounds a whole fetch, redirects and body included.
	FetchTimeout = 20 * time.Second
	// maxRedirects is how many redirects a fetch follows.
	maxRedirects = 5
	// maxURLLen caps the address.
	maxURLLen = 2048
)

// Fetcher fetches web pages under the network guard: every address
// actually dialled is checked after DNS (netguard.NewDialer), each
// redirect target is checked before it is followed, no proxy from the
// environment is used, and the time and size are bounded.
type Fetcher struct {
	Policy   netguard.GuardPolicy
	Resolver *net.Resolver // nil: the default resolver
	Timeout  time.Duration // 0: FetchTimeout
	MaxBytes int64         // 0: MaxBytes
	// Accept is the Accept header; "" asks for a web page.
	Accept string
}

// pageAccept is the Accept header of a page fetch.
const pageAccept = "text/html,application/xhtml+xml,text/plain;q=0.9,*/*;q=0.5"

// Page is a fetched page.
type Page struct {
	Body        []byte
	ContentType string
	URL         string // the final address, after redirects
}

// checkURL refuses anything but an absolute http(s) address without
// login whose host the policy allows (an IP literal or local name now;
// a name's addresses are checked when dialled).
func checkURL(u *url.URL, p netguard.GuardPolicy) error {
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("%w: scheme", ErrBlocked)
	}
	if u.User != nil || u.Hostname() == "" {
		return fmt.Errorf("%w: host", ErrBlocked)
	}
	if err := netguard.CheckHost(u.Hostname(), p); err != nil {
		return fmt.Errorf("%w: %w", ErrBlocked, err)
	}
	return nil
}

func (f *Fetcher) client() *http.Client {
	timeout := f.Timeout
	if timeout <= 0 {
		timeout = FetchTimeout
	}
	tr := &http.Transport{
		// Never a proxy: it would dial for us, past the guard.
		Proxy:                 nil,
		DialContext:           netguard.DialContext(f.Policy, f.Resolver),
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: timeout,
		DisableKeepAlives:     true,
		ForceAttemptHTTP2:     true,
	}
	return &http.Client{
		Transport: tr,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > maxRedirects {
				return fmt.Errorf("%w: too many redirects", ErrFetch)
			}
			return checkURL(req.URL, f.Policy)
		},
	}
}

// Fetch gets one page. ErrBlocked: the address (or a redirect's) is not
// allowed; ErrTooLarge: the body is over the cap; ErrFetch: anything
// else that went wrong (no answer, timeout, a status other than 2xx).
// Errors never carry the address.
func (f *Fetcher) Fetch(ctx context.Context, raw string) (Page, error) {
	if len(raw) > maxURLLen {
		return Page{}, fmt.Errorf("%w: too long", ErrBlocked)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return Page{}, fmt.Errorf("%w: not a URL", ErrBlocked)
	}
	if err := checkURL(u, f.Policy); err != nil {
		return Page{}, err
	}
	limit := f.MaxBytes
	if limit <= 0 {
		limit = MaxBytes
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return Page{}, fmt.Errorf("%w: request", ErrBlocked)
	}
	req.Header.Set("User-Agent", "qinqin-text-import/1")
	accept := f.Accept
	if accept == "" {
		accept = pageAccept
	}
	req.Header.Set("Accept", accept)
	resp, err := f.client().Do(req)
	if err != nil {
		switch {
		case errors.Is(err, ErrBlocked), errors.Is(err, netguard.ErrBlocked):
			return Page{}, fmt.Errorf("%w: address", ErrBlocked)
		}
		return Page{}, fmt.Errorf("%w: no answer", ErrFetch)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return Page{}, fmt.Errorf("%w: status %d", ErrFetch, resp.StatusCode)
	}
	if resp.ContentLength > limit {
		return Page{}, ErrTooLarge
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return Page{}, fmt.Errorf("%w: body", ErrFetch)
	}
	if int64(len(body)) > limit {
		return Page{}, ErrTooLarge
	}
	return Page{Body: body, ContentType: resp.Header.Get("Content-Type"), URL: resp.Request.URL.String()}, nil
}

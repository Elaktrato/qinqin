package textimport

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"qinqin/internal/netguard"
)

// The test servers listen on 127.0.0.1, a private address: the fetcher
// reaches them only with AllowPrivate. No test leaves the machine.
var private = netguard.GuardPolicy{AllowPrivate: true}

func TestFetchAllowedWithPrivatePolicy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") == "" {
			t.Error("no User-Agent")
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, "<p>你好</p>")
	}))
	defer srv.Close()
	page, err := (&Fetcher{Policy: private}).Fetch(context.Background(), srv.URL+"/a")
	if err != nil || string(page.Body) != "<p>你好</p>" || !strings.HasPrefix(page.ContentType, "text/html") || page.URL != srv.URL+"/a" {
		t.Fatalf("%+v %v", page, err)
	}
}

func TestFetchRefusesPrivateByDefault(t *testing.T) {
	hit := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hit = true }))
	defer srv.Close()
	_, err := (&Fetcher{}).Fetch(context.Background(), srv.URL)
	if !errors.Is(err, ErrBlocked) || hit {
		t.Fatalf("err %v, hit %v", err, hit)
	}
	// A name that resolves to loopback is refused when dialled.
	_, err = (&Fetcher{}).Fetch(context.Background(), strings.Replace(srv.URL, "127.0.0.1", "localhost", 1))
	if !errors.Is(err, ErrBlocked) || hit {
		t.Fatalf("localhost: err %v, hit %v", err, hit)
	}
}

func TestFetchRefusesBadAddresses(t *testing.T) {
	for _, raw := range []string{
		"ftp://example.com/a.txt",
		"file:///etc/passwd",
		"javascript:alert(1)",
		"http://user:pw@example.com/",
		"http:///nohost",
		"http://169.254.169.254/latest/meta-data/",
		"http://[fe80::1]/",
		"http://0.0.0.0/",
		"http://100.100.100.200/",
		"http://[::ffff:169.254.169.254]/",
		"http://2130706433/",
		"http://example.com/" + strings.Repeat("a", maxURLLen),
		"not a url at all",
	} {
		// Even with private targets allowed: link-local, metadata and
		// unspecified addresses are never reachable.
		_, err := (&Fetcher{Policy: private}).Fetch(context.Background(), raw)
		if raw == "http://2130706433/" {
			// 127.0.0.1 as a decimal: allowed only because the policy is private.
			_, err = (&Fetcher{}).Fetch(context.Background(), raw)
		}
		if !errors.Is(err, ErrBlocked) {
			t.Errorf("%.60s: %v", raw, err)
		}
		if err != nil && strings.Contains(err.Error(), "example.com") {
			t.Errorf("error carries the address: %v", err)
		}
	}
}

func TestFetchRechecksRedirects(t *testing.T) {
	for _, target := range []string{"http://169.254.169.254/", "ftp://example.com/", "http://[fe80::1]:8080/"} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, target, http.StatusFound)
		}))
		_, err := (&Fetcher{Policy: private}).Fetch(context.Background(), srv.URL)
		srv.Close()
		if !errors.Is(err, ErrBlocked) {
			t.Errorf("redirect to %s: %v", target, err)
		}
	}
}

func TestFetchFollowsAtMostFiveRedirects(t *testing.T) {
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var n int
		fmt.Sscanf(r.URL.Path, "/%d", &n)
		if n < 10 {
			http.Redirect(w, r, fmt.Sprintf("%s/%d", srv.URL, n+1), http.StatusFound)
			return
		}
		fmt.Fprint(w, "end")
	}))
	defer srv.Close()
	if _, err := (&Fetcher{Policy: private}).Fetch(context.Background(), srv.URL+"/5"); err != nil {
		t.Fatalf("five redirects: %v", err)
	}
	if _, err := (&Fetcher{Policy: private}).Fetch(context.Background(), srv.URL+"/4"); !errors.Is(err, ErrFetch) {
		t.Fatalf("six redirects: %v", err)
	}
}

func TestFetchSizeAndStatusAndTime(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/declared":
			w.Header().Set("Content-Length", "2000")
			w.Write([]byte(strings.Repeat("a", 2000)))
		case "/streamed":
			w.(http.Flusher).Flush() // chunked: no Content-Length
			w.Write([]byte(strings.Repeat("a", 2000)))
		case "/missing":
			http.NotFound(w, r)
		case "/slow":
			<-r.Context().Done()
		}
	}))
	defer srv.Close()
	f := &Fetcher{Policy: private, MaxBytes: 1000, Timeout: 200 * time.Millisecond}
	for path, want := range map[string]error{"/declared": ErrTooLarge, "/streamed": ErrTooLarge, "/missing": ErrFetch, "/slow": ErrFetch} {
		if _, err := f.Fetch(context.Background(), srv.URL+path); !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", path, err, want)
		}
	}
}

func TestFetchUsesNoProxy(t *testing.T) {
	t.Setenv("HTTP_PROXY", "http://proxy.invalid:3128")
	t.Setenv("HTTPS_PROXY", "http://proxy.invalid:3128")
	tr := (&Fetcher{}).client().Transport.(*http.Transport)
	if tr.Proxy != nil {
		t.Fatal("the fetcher's transport takes a proxy")
	}
}

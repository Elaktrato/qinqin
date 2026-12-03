package api

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"strings"
	"testing"
)

func req(peer string, xff ...string) *http.Request {
	r, _ := http.NewRequest(http.MethodPost, "/", nil)
	r.RemoteAddr = peer
	for _, v := range xff {
		r.Header.Add("X-Forwarded-For", v)
	}
	return r
}

func TestClientIP(t *testing.T) {
	long := strings.Repeat("10.0.0.7, ", 39) + "10.0.0.8"
	cases := []struct {
		name  string
		s     *server
		r     *http.Request
		want  string
		trust []netip.Prefix
	}{
		{"no header", &server{}, req("10.0.0.2:5000"), "10.0.0.2", nil},
		{"public peer forged header", &server{}, req("198.51.100.7:1", "1.2.3.4"), "198.51.100.7", nil},
		{"trusted peer with header", &server{}, req("10.0.0.2:5000", "203.0.113.9"), "203.0.113.9", nil},
		{"chain right to left", &server{}, req("10.0.0.2:5000", "198.51.100.1, 10.0.0.5"), "198.51.100.1", nil},
		{"spoofed left entry ignored", &server{}, req("10.0.0.2:5000", "9.9.9.9, 198.51.100.1"), "198.51.100.1", nil},
		{"two header lines joined", &server{}, req("10.0.0.2:5000", "9.9.9.9", "198.51.100.1, 10.0.0.5"), "198.51.100.1", nil},
		{"all trusted gives left-most", &server{}, req("10.0.0.2:5000", "10.0.0.9, 10.0.0.5"), "10.0.0.9", nil},
		{"garbage stops the walk", &server{}, req("10.0.0.2:5000", "203.0.113.9, nonsense, 10.0.0.5"), "10.0.0.5", nil},
		{"hop cap 32", &server{}, req("10.0.0.2:5000", "203.0.113.9, "+long), "10.0.0.7", nil},
		{"ipv6 /64 peer", &server{}, req("[2001:db8:1:2:aaaa::1]:80"), "2001:db8:1:2:aaaa::1", nil},
		{"v4-mapped peer", &server{}, req("[::ffff:10.0.0.2]:80", "203.0.113.9"), "203.0.113.9", nil},
		{"zoned peer", &server{}, req("[fe80::1%eth0]:80", "203.0.113.9"), "203.0.113.9", nil},
		{"none ignores header", &server{trusted: []netip.Prefix{}}, req("10.0.0.2:5000", "203.0.113.9"), "10.0.0.2", nil},
		{"custom set", &server{trusted: mustPrefixes("203.0.113.0/24")}, req("203.0.113.5:1", "198.51.100.1"), "198.51.100.1", nil},
		{"entry with port", &server{}, req("10.0.0.2:5000", "1.2.3.4:5678"), "1.2.3.4", nil},
		{"v6 entry with port", &server{}, req("10.0.0.2:5000", "[2001:db8::1]:443"), "2001:db8::1", nil},
		{"v6 entry in brackets", &server{}, req("10.0.0.2:5000", "[2001:db8::2]"), "2001:db8::2", nil},
		{"bare peer without port", &server{}, req("198.51.100.7"), "198.51.100.7", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.s.clientIP(c.r); got.String() != c.want {
				t.Fatalf("clientIP = %v, want %s", got, c.want)
			}
		})
	}
}

func TestClientIPUnreadablePeer(t *testing.T) {
	s := &server{}
	if a := s.clientIP(req("@")); a.IsValid() {
		t.Fatalf("got %v", a)
	}
	if clientKeyString(netip.Addr{}) != "unknown" {
		t.Fatal("zero addr key")
	}
}

func TestClientKeyString(t *testing.T) {
	a := netip.MustParseAddr
	if clientKeyString(a("203.0.113.9")) != "203.0.113.9" {
		t.Fatal("v4")
	}
	if clientKeyString(a("2001:db8:1:2:aaaa::1")) != clientKeyString(a("2001:db8:1:2:bbbb::9")) {
		t.Fatal("same /64 not grouped")
	}
	if clientKeyString(a("2001:db8:1:2::1")) == clientKeyString(a("2001:db8:1:3::1")) {
		t.Fatal("different /64 grouped")
	}
	if clientKeyString(a("::ffff:203.0.113.9")) != "203.0.113.9" {
		t.Fatal("mapped")
	}
}

func TestParseTrustedProxies(t *testing.T) {
	if p, err := ParseTrustedProxies(""); err != nil || len(p) != len(DefaultTrustedProxies) {
		t.Fatalf("default: %v %v", p, err)
	}
	if p, err := ParseTrustedProxies("none"); err != nil || p == nil || len(p) != 0 {
		t.Fatalf("none: %#v %v", p, err)
	}
	p, err := ParseTrustedProxies("10.0.0.0/8, 203.0.113.5 ,2001:db8::1")
	if err != nil || len(p) != 3 || p[1].Bits() != 32 || p[2].Bits() != 128 {
		t.Fatalf("list: %v %v", p, err)
	}
	for _, bad := range []string{"10.0.0.0/33", "10.0.0.0/8,nonsense", ","} {
		if _, err := ParseTrustedProxies(bad); err == nil {
			t.Fatalf("%q accepted", bad)
		}
	}
	if _, err := ParseTrustedProxies("10.0.0.0/8,nonsense"); err == nil || !strings.Contains(err.Error(), "nonsense") {
		t.Fatalf("error does not name the item: %v", err)
	}
}

func TestParseTrustedProxiesMapped(t *testing.T) {
	p, err := ParseTrustedProxies("::ffff:10.0.0.0/104")
	if err != nil || len(p) != 1 || p[0].String() != "10.0.0.0/8" {
		t.Fatalf("mapped prefix = %v %v, want 10.0.0.0/8", p, err)
	}
	p, err = ParseTrustedProxies("::ffff:203.0.113.5")
	if err != nil || len(p) != 1 || p[0].String() != "203.0.113.5/32" {
		t.Fatalf("mapped address = %v %v", p, err)
	}
	if _, err := ParseTrustedProxies("::ffff:0.0.0.0/80"); err == nil || !strings.Contains(err.Error(), "::ffff:0.0.0.0/80") {
		t.Fatalf("a prefix shorter than the mapped range must be rejected naming the item: %v", err)
	}
}

// #330 review (shared infra/accounts): "private" names the private networks
// explicitly, so an administrator behind a proxy on a Docker or LAN network
// can trust them when the compose file's default trusts nothing.
func TestParseTrustedProxiesPrivateKeyword(t *testing.T) {
	p, err := ParseTrustedProxies(" Private ")
	if err != nil || len(p) != len(DefaultTrustedProxies) {
		t.Fatalf("private: %v %v", p, err)
	}
	p, err = ParseTrustedProxies("private,203.0.113.5")
	if err != nil || len(p) != len(DefaultTrustedProxies)+1 {
		t.Fatalf("private plus an address: %v %v", p, err)
	}
}

// With no trusted proxy, a forwarded header from a private-network peer (a
// reverse proxy the administrator has not listed yet) is ignored, and the
// server says once how to trust it.
func TestUntrustedForwardedHeaderFromAPrivatePeerIsHintedOnce(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	s := &server{trusted: []netip.Prefix{}}
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "172.18.0.2:4000"
	r.Header.Set("X-Forwarded-For", "203.0.113.9")
	for i := 0; i < 3; i++ {
		if got := s.clientIP(r); got != netip.MustParseAddr("172.18.0.2") {
			t.Fatalf("clientIP = %v, want the peer", got)
		}
	}
	if n := strings.Count(buf.String(), "QINQIN_TRUSTED_PROXIES"); n != 1 {
		t.Errorf("hint logged %d times, want once: %q", n, buf.String())
	}
	if strings.Contains(buf.String(), "172.18") || strings.Contains(buf.String(), "203.0.113") {
		t.Errorf("the hint names an address: %q", buf.String())
	}
}

package sources

import (
	"errors"
	"net"
	"testing"
)

// #330 review infra-2: the sources client dials through netguard's policy,
// so the address classes netguard refuses (CGNAT, cloud metadata, NAT64 and
// 6to4 forms of loopback and link-local, benchmarking) are refused here too.
func TestSourcesDialRefusesWhatNetguardRefuses(t *testing.T) {
	c := NewHTTPClient(t.TempDir(), "test")
	for _, a := range []string{
		"100.100.100.200",    // Alibaba metadata (CGNAT)
		"100.64.0.1",         // CGNAT
		"192.0.0.192",        // Oracle Cloud metadata (192.0.0.0/24)
		"64:ff9b::a9fe:a9fe", // NAT64 of 169.254.169.254
		"64:ff9b::7f00:1",    // NAT64 of 127.0.0.1
		"2002:a9fe:a9fe::1",  // 6to4 of 169.254.169.254
		"fd00:ec2::254",      // AWS IPv6 metadata
		"198.18.0.1",         // benchmarking
		"127.0.0.1",
		"169.254.169.254",
	} {
		if err := c.control("tcp", net.JoinHostPort(a, "443"), nil); !errors.Is(err, ErrBlocked) {
			t.Errorf("dial %s: err = %v, want ErrBlocked", a, err)
		}
	}
	for _, a := range []string{"93.184.215.14", "2606:2800:21f:cb07:6820:80da:af6b:8b2c"} {
		if err := c.control("tcp", net.JoinHostPort(a, "443"), nil); err != nil {
			t.Errorf("dial %s: err = %v, want allowed", a, err)
		}
	}
	// AllowPrivate (tests, LAN mirrors) admits private and loopback, never metadata.
	c.AllowPrivate = true
	if err := c.control("tcp", "127.0.0.1:80", nil); err != nil {
		t.Errorf("AllowPrivate: loopback refused: %v", err)
	}
	if err := c.control("tcp", "100.100.100.200:80", nil); !errors.Is(err, ErrBlocked) {
		t.Errorf("AllowPrivate: metadata admitted: %v", err)
	}
}

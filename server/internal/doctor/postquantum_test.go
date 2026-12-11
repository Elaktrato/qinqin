package doctor_test

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"

	"qinqin/internal/doctor"
	"qinqin/internal/netguard"
)

// The post-quantum check (#449): a TLS handshake with the public address,
// with the server's own client settings, reads the negotiated key exchange.

// tlsServer starts an HTTPS test server whose TLS config cfg adjusts, and
// points the instance at it: QINQIN_PUBLIC_URL is https://example.com (a
// name its certificate holds), its certificate the only root, and the
// test-only dial hook connects to the server on loopback (the production
// path never connects to a loopback or private address). It returns the
// server's own address.
func (in *instance) tlsServer(cfg func(*tls.Config)) string {
	in.t.Helper()
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	ts.TLS = &tls.Config{MinVersion: tls.VersionTLS12}
	if cfg != nil {
		cfg(ts.TLS)
	}
	ts.StartTLS()
	in.t.Cleanup(ts.Close)
	roots := x509.NewCertPool()
	roots.AddCert(ts.Certificate())
	in.roots = roots
	addr := ts.Listener.Addr().String()
	in.dial = func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, addr)
	}
	in.env["QINQIN_PUBLIC_URL"] = "https://example.com"
	return addr
}

func pqFinding(t *testing.T, r *doctor.Report) doctor.Finding {
	t.Helper()
	for _, f := range r.Findings {
		if f.Check == doctor.CheckPostQuantum {
			return f
		}
	}
	t.Fatal("no settings.postQuantum finding")
	return doctor.Finding{}
}

const hardeningDocs = "Admin-hardening#post-quantum-key-exchange-at-the-proxy"

func TestPostQuantumNotCheckedWithoutAnHTTPSAddress(t *testing.T) {
	in := newInstance(t)
	expect(t, in.run(), doctor.CheckPostQuantum, "noPublicUrl:ok")

	in.env["QINQIN_PUBLIC_URL"] = "http://qq.example.org"
	expect(t, in.run(), doctor.CheckPostQuantum, "plainHttp:ok")

	// Without QINQIN_PUBLIC_URL, the public address of Admin → Email (as
	// passkeys use it).
	delete(in.env, "QINQIN_PUBLIC_URL")
	in.exec(`INSERT INTO smtp_settings (id, host, port, tls_mode, from_address, public_url, updated_at)
		VALUES (1, 'smtp.example.org', 587, 'starttls', 'qq@example.org', 'http://192.168.1.5:8080', ?)`, stamp)
	expect(t, in.run(), doctor.CheckPostQuantum, "plainHttp:ok")
}

func TestPostQuantumHybridKeyExchangeIsOK(t *testing.T) {
	in := newInstance(t)
	in.tlsServer(nil) // Go's defaults offer X25519MLKEM768
	r := in.run()
	expect(t, r, doctor.CheckPostQuantum, "ok:ok")
	f := pqFinding(t, r)
	if f.Params["group"] != "X25519MLKEM768" || f.Params["version"] != "TLS 1.3" || f.Params["host"] != "example.com" {
		t.Errorf("params %v", f.Params)
	}
}

func TestPostQuantumClassicalOnlyWarns(t *testing.T) {
	in := newInstance(t)
	in.tlsServer(func(c *tls.Config) { c.CurvePreferences = []tls.CurveID{tls.X25519, tls.CurveP256} })
	r := in.run()
	expect(t, r, doctor.CheckPostQuantum, "classical:warning")
	f := pqFinding(t, r)
	if f.Params["group"] != "X25519" || f.Params["version"] != "TLS 1.3" {
		t.Errorf("params %v", f.Params)
	}
	if f.Fix == nil || f.Fix.Docs != hardeningDocs {
		t.Errorf("fix %+v", f.Fix)
	}
}

func TestPostQuantumTLS12Warns(t *testing.T) {
	in := newInstance(t)
	in.tlsServer(func(c *tls.Config) { c.MaxVersion = tls.VersionTLS12 })
	r := in.run()
	expect(t, r, doctor.CheckPostQuantum, "oldTls:warning")
	f := pqFinding(t, r)
	if f.Params["version"] != "TLS 1.2" {
		t.Errorf("params %v", f.Params)
	}
	if f.Fix == nil || f.Fix.Docs != hardeningDocs {
		t.Errorf("fix %+v", f.Fix)
	}
}

func TestPostQuantumFromTheEmailSettingsAddress(t *testing.T) {
	in := newInstance(t)
	in.tlsServer(nil)
	delete(in.env, "QINQIN_PUBLIC_URL")
	in.exec(`INSERT INTO smtp_settings (id, host, port, tls_mode, from_address, public_url, updated_at)
		VALUES (1, 'smtp.example.org', 587, 'starttls', 'qq@example.org', 'https://example.com', ?)`, stamp)
	expect(t, in.run(), doctor.CheckPostQuantum, "ok:ok")
}

func TestPostQuantumConnectionFailuresWarn(t *testing.T) {
	in := newInstance(t)
	in.tlsServer(nil)

	// A certificate the server does not trust: no state is read.
	in.roots = x509.NewCertPool()
	r := in.run()
	expect(t, r, doctor.CheckPostQuantum, "unreachable:warning")
	if f := pqFinding(t, r); f.Params["reason"] != "certificate" || f.Params["host"] != "example.com" {
		t.Errorf("params %v", f.Params)
	}

	// Nothing listens. The dialer's own refusal, not a closed port: a port freed by Close can be taken by a test
	// in another package running at the same time, and the dial then reaches that server's handshake.
	in.dial = func(context.Context, string, string) (net.Conn, error) {
		return nil, &net.OpError{Op: "dial", Net: "tcp", Err: os.NewSyscallError("connect", syscall.ECONNREFUSED)}
	}
	r = in.run()
	expect(t, r, doctor.CheckPostQuantum, "unreachable:warning")
	if f := pqFinding(t, r); f.Params["reason"] != "refused" {
		t.Errorf("params %v", f.Params)
	}

	// The network guard refused the address it resolved to at dial time.
	in.dial = func(context.Context, string, string) (net.Conn, error) { return nil, netguard.Blocked("address") }
	r = in.run()
	expect(t, r, doctor.CheckPostQuantum, "unreachable:warning")
	if f := pqFinding(t, r); f.Params["reason"] != "blocked" {
		t.Errorf("params %v", f.Params)
	}
	// A failed handshake is no problem: qinqin doctor's exit code stays 0.
	if r.Summary.Problem != 0 {
		t.Errorf("summary %+v", r.Summary)
	}
}

// A public address on loopback, a private network, link-local or a metadata
// address is not checked, and nothing is dialled: the check goes through the
// network guard unchanged.
func TestPostQuantumNeverConnectsToAPrivateAddress(t *testing.T) {
	in := newInstance(t)
	var conns atomic.Int32
	ts := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	ts.Config.ConnState = func(_ net.Conn, s http.ConnState) {
		if s == http.StateNew {
			conns.Add(1)
		}
	}
	ts.StartTLS()
	defer ts.Close()
	roots := x509.NewCertPool()
	roots.AddCert(ts.Certificate())
	in.roots = roots
	in.dial = nil // the production path
	for _, u := range []string{ts.URL, "https://localhost", "https://app.localhost:8443", "https://[::1]", "https://10.0.0.5",
		"https://192.168.1.5:8443", "https://100.64.0.1", "https://[fd00::1]", "https://169.254.169.254", "https://[fe80::1]", "https://0.0.0.0"} {
		in.env["QINQIN_PUBLIC_URL"] = u
		r := in.run()
		expect(t, r, doctor.CheckPostQuantum, "privateAddress:ok")
		if f := pqFinding(t, r); f.Params["host"] == nil || f.Params["host"] == "" {
			t.Errorf("%s: params %v", u, f.Params)
		}
	}
	if n := conns.Load(); n != 0 {
		t.Errorf("%d connection(s) reached the loopback server", n)
	}
}

// The command line names the wiki page of a fix that is one.
func TestTextShowsTheDocsOfAFix(t *testing.T) {
	in := newInstance(t)
	in.tlsServer(func(c *tls.Config) { c.CurvePreferences = []tls.CurveID{tls.X25519} })
	var b strings.Builder
	doctor.WriteText(&b, in.run(), "qinqin doctor")
	if !strings.Contains(b.String(), "fix: see https://github.com/Elaktrato/qinqin/wiki/"+hardeningDocs) {
		t.Errorf("text:\n%s", b.String())
	}
}

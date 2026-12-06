package doctor_test

import (
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"qinqin/internal/doctor"
)

// The post-quantum check (#449): a TLS handshake with the public address,
// with the server's own client settings, reads the negotiated key exchange.

// tlsServer starts an HTTPS test server whose TLS config cfg adjusts, and
// points the instance at it: QINQIN_PUBLIC_URL is its address, its
// certificate the only root, the dial the server's guarded one.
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
	in.dial = nil
	in.env["QINQIN_PUBLIC_URL"] = ts.URL
	return strings.TrimPrefix(ts.URL, "https://")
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
	host := in.tlsServer(nil) // Go's defaults offer X25519MLKEM768
	r := in.run()
	expect(t, r, doctor.CheckPostQuantum, "ok:ok")
	f := pqFinding(t, r)
	if f.Params["group"] != "X25519MLKEM768" || f.Params["version"] != "TLS 1.3" || f.Params["host"] != host {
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
	host := in.tlsServer(nil)
	delete(in.env, "QINQIN_PUBLIC_URL")
	in.exec(`INSERT INTO smtp_settings (id, host, port, tls_mode, from_address, public_url, updated_at)
		VALUES (1, 'smtp.example.org', 587, 'starttls', 'qq@example.org', ?, ?)`, "https://"+host, stamp)
	expect(t, in.run(), doctor.CheckPostQuantum, "ok:ok")
}

func TestPostQuantumConnectionFailures(t *testing.T) {
	in := newInstance(t)
	in.tlsServer(nil)

	// A certificate the server does not trust: no state is read.
	in.roots = x509.NewCertPool()
	r := in.run()
	expect(t, r, doctor.CheckPostQuantum, "unreachable:problem")
	if f := pqFinding(t, r); f.Params["reason"] != "certificate" {
		t.Errorf("params %v", f.Params)
	}

	// Nothing listens.
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	in.env["QINQIN_PUBLIC_URL"] = "https://" + addr
	r = in.run()
	expect(t, r, doctor.CheckPostQuantum, "unreachable:problem")
	if f := pqFinding(t, r); f.Params["reason"] != "refused" || f.Params["host"] != addr {
		t.Errorf("params %v", f.Params)
	}

	// The network guard still holds: a metadata address is never dialled.
	in.env["QINQIN_PUBLIC_URL"] = "https://169.254.169.254"
	r = in.run()
	expect(t, r, doctor.CheckPostQuantum, "unreachable:problem")
	if f := pqFinding(t, r); f.Params["reason"] != "blocked" {
		t.Errorf("params %v", f.Params)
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

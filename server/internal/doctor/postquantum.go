package doctor

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"syscall"
	"time"

	"qinqin/internal/mail"
	"qinqin/internal/netguard"
)

// HardeningDocs is the wiki section on the proxy's post-quantum key exchange
// (docs/wiki/Admin-hardening.md), the fix of a classical-only handshake.
const HardeningDocs = "Admin-hardening#post-quantum-key-exchange-at-the-proxy"

// probeLimit bounds the whole handshake with the public address.
const probeLimit = 10 * time.Second

// pqGroups are the key exchanges that hold against a future quantum computer:
// the ML-KEM hybrids (and ML-KEM alone).
var pqGroups = map[tls.CurveID]bool{
	tls.X25519MLKEM768: true, tls.SecP256r1MLKEM768: true, tls.SecP384r1MLKEM1024: true, tls.MLKEM1024: true,
}

// publicAddress is the address people use: QINQIN_PUBLIC_URL when it is set
// and valid, else the public address of Admin → Email (stored), as passkeys
// pick it.
func publicAddress(env Env, stored string) string {
	if raw := env.getenv("QINQIN_PUBLIC_URL"); raw != "" {
		if u, err := mail.NormalisePublicURL(raw); err == nil {
			return u
		}
	}
	return stored
}

// checkPostQuantum (#449): a TLS handshake with the public https address,
// with the server's own client settings (Go's defaults: TLS 1.2 or 1.3, the
// hybrid X25519MLKEM768 offered first) through the network guard unchanged,
// reads the key exchange the reverse proxy chose. Nothing is sent after the
// handshake. A host on loopback, a private network, link-local or a metadata
// address is not checked and nothing is dialled; a failed handshake is a
// warning (the server may not reach its own public name from inside).
func checkPostQuantum(ctx context.Context, env Env, r *Report, stored string) {
	check(r, CheckPostQuantum, "", nil, func(c *collector) error {
		public := publicAddress(env, stored)
		if public == "" {
			c.add("noPublicUrl", OK, nil, nil,
				"Not checked: no public address is set (QINQIN_PUBLIC_URL or the public URL in the email settings), so the proxy's key exchange cannot be checked.")
			return nil
		}
		u, err := url.Parse(public)
		if err != nil {
			return err
		}
		if u.Scheme != "https" {
			c.add("plainHttp", OK, map[string]any{"configured": public}, nil,
				"Not checked: the public address %s is not https.", public)
			return nil
		}
		host := u.Host
		port := u.Port()
		if port == "" {
			port = "443"
		}
		state, err := handshake(ctx, env, u.Hostname(), port)
		if errors.Is(err, errPrivateAddress) {
			c.add("privateAddress", OK, map[string]any{"host": host}, nil,
				"Not checked: %s is on loopback, a private network or another address the server does not connect to.", host)
			return nil
		}
		if err != nil {
			c.add("unreachable", Warning, map[string]any{"host": host, "reason": failReason(err)}, nil,
				"The TLS handshake with %s failed (%s), so the proxy's key exchange could not be checked.", host, short(err.Error()))
			return nil
		}
		version := tls.VersionName(state.Version)
		group := "none"
		if state.CurveID != 0 {
			group = state.CurveID.String()
		}
		params := map[string]any{"host": host, "version": version, "group": group}
		fix := &Fix{Docs: HardeningDocs}
		switch {
		case state.Version < tls.VersionTLS13:
			c.add("oldTls", Warning, params, fix,
				"The proxy at %s answers with %s: browsers get a classical key exchange (%s), not a post-quantum one. Turn on TLS 1.3 and X25519MLKEM768 at the proxy.", host, version, group)
		case !pqGroups[state.CurveID]:
			c.add("classical", Warning, params, fix,
				"The proxy at %s chose the classical key exchange %s although X25519MLKEM768 was offered: traffic recorded today could be decrypted by a future quantum computer. Offer X25519MLKEM768 at the proxy.", host, group)
		default:
			c.add("ok", OK, params, nil, "The proxy at %s negotiates the post-quantum key exchange %s over %s.", host, group, version)
		}
		return nil
	})
}

// errPrivateAddress: the public host is, or resolves only to, addresses the
// network guard refuses without private targets allowed.
var errPrivateAddress = errors.New("private address")

// handshake connects to host:port and completes a TLS handshake for host.
// Without env.Dial (a test hook) the host is resolved first: when it is or
// resolves only to loopback, private, link-local or other refused addresses
// nothing is dialled (errPrivateAddress); otherwise the network guard's
// dialer, private targets not allowed, connects.
func handshake(ctx context.Context, env Env, host, port string) (tls.ConnectionState, error) {
	ctx, cancel := context.WithTimeout(ctx, probeLimit)
	defer cancel()
	dial := env.Dial
	if dial == nil {
		if err := publicHost(ctx, host); err != nil {
			return tls.ConnectionState{}, err
		}
		dial = netguard.DialContext(netguard.GuardPolicy{}, nil)
	}
	conn, err := dial(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		return tls.ConnectionState{}, err
	}
	defer conn.Close()
	tc := tls.Client(conn, &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: env.RootCAs, ServerName: host})
	if err := tc.HandshakeContext(ctx); err != nil {
		return tls.ConnectionState{}, err
	}
	defer tc.Close()
	return tc.ConnectionState(), nil
}

// publicHost reports errPrivateAddress when host is an address, a local name
// or a numeric form the guard refuses, or a name that resolves only to such
// addresses; a lookup failure is returned as it is.
func publicHost(ctx context.Context, host string) error {
	if a, err := netip.ParseAddr(host); err == nil {
		if !netguard.AllowedAddr(a.Unmap(), netguard.GuardPolicy{}) {
			return errPrivateAddress
		}
		return nil
	}
	if err := netguard.CheckHost(host, netguard.GuardPolicy{}); err != nil {
		return errPrivateAddress
	}
	addrs, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return err
	}
	for _, a := range addrs {
		if netguard.AllowedAddr(a.Unmap(), netguard.GuardPolicy{}) {
			return nil
		}
	}
	return errPrivateAddress
}

// failReason is a word for why the handshake failed: blocked (the network
// guard refused the address), dns, refused, timeout, certificate or
// handshake.
func failReason(err error) string {
	var dnsErr *net.DNSError
	var certErr *tls.CertificateVerificationError
	var unknownCA x509.UnknownAuthorityError
	var hostErr x509.HostnameError
	var invalid x509.CertificateInvalidError
	var netErr net.Error
	switch {
	case errors.Is(err, netguard.ErrBlocked):
		return "blocked"
	case errors.As(err, &dnsErr):
		return "dns"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "refused"
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &netErr) && netErr.Timeout():
		return "timeout"
	case errors.As(err, &certErr), errors.As(err, &unknownCA), errors.As(err, &hostErr), errors.As(err, &invalid):
		return "certificate"
	}
	return "handshake"
}

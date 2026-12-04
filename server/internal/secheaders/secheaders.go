// Package secheaders sets the browser security headers of every response
// (#326; the contract is docs/contracts/headers/, contract 95): the content
// security policy of the web app and of the API, and the headers every
// response carries (no sniffing, no Referer, no framing, a same-origin
// opener and resource policy, the permissions the app uses, and HSTS when
// the public address is https).
package secheaders

import (
	"net/http"
	"net/url"
	"strings"
)

// Config is what the deployment decides.
type Config struct {
	// HSTS adds Strict-Transport-Security to every response: on when
	// QINQIN_PUBLIC_URL is an https address (owner decision, 2026-11-27).
	HSTS bool
}

// HSTSValue is one year, this host only: sibling subdomains of a home
// domain may still serve plain HTTP, and the list is not asked to preload.
const HSTSValue = "max-age=31536000"

// PermissionsPolicy allows only what the app uses, and only to itself:
// the camera (the issue's journal photos; <input capture> itself needs no
// permission), the microphone (speaking practice, #213: the pitch is
// analysed on the device, nothing is uploaded), keeping the screen awake
// while studying, the clipboard (copy buttons), the share sheet, full screen
// and passkeys (#156).
// Everything else a page could ask for is off.
const PermissionsPolicy = "camera=(self), microphone=(self), geolocation=(), payment=(), usb=(), serial=(), hid=(), " +
	"midi=(), accelerometer=(), gyroscope=(), magnetometer=(), display-capture=(), screen-wake-lock=(self), " +
	"clipboard-write=(self), web-share=(self), fullscreen=(self), publickey-credentials-get=(self), " +
	"publickey-credentials-create=(self)"

// ReportPath is where browsers post CSP violation reports (api: POST
// /api/csp-report).
const ReportPath = "/api/csp-report"

// AnnouncerStyleHash is the hash of the one inline style attribute the app
// has: SvelteKit's route announcer (generated root.svelte, a visually
// hidden live region), which Svelte inserts from its template. Only that
// exact text is allowed as a style attribute ('unsafe-hashes' applies the
// hash to attributes); no <style> element and no other attribute is.
const AnnouncerStyleHash = "'sha256-S8qMpvofolR8Mpjy4kQvEm7m1q8clzU4dfDH0AmvZjo='"

// APIPolicy is the policy of every API response (/api/, /healthz, /hanzi/,
// /fonts/) whose handler sets none: a JSON answer, a picture or a stroke
// file opened on its own as a page runs nothing and loads nothing.
const APIPolicy = "default-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; sandbox"

// AppPolicy is the policy of the web app's responses. scriptHashes are the
// 'sha256-…' sources of the inline scripts of the built index.html
// (SvelteKit's bootstrap; webdist.InlineScriptHashes); nothing else inline
// runs. Styles come only from the build's files: Svelte writes styles
// through the CSSOM, which the policy does not restrict. Pictures, photos,
// avatars and audio clips are fetched with the token and shown from blob:
// URLs. Trusted Types guard every script sink: Svelte's own policy, the
// app's default one and its inert-parse one for DOMParser
// (apps/web/src/lib/security/trustedTypes.ts).
func AppPolicy(scriptHashes []string) string {
	script := append([]string{"'self'"}, scriptHashes...)
	return strings.Join([]string{
		"default-src 'self'",
		"script-src " + strings.Join(script, " "),
		"style-src 'self'",
		"style-src-attr 'unsafe-hashes' " + AnnouncerStyleHash,
		"img-src 'self' blob:",
		"media-src 'self' blob:",
		"font-src 'self'",
		"connect-src 'self'",
		"worker-src 'self'",
		"manifest-src 'self'",
		"frame-src 'none'",
		"object-src 'none'",
		"base-uri 'none'",
		"form-action 'self'",
		"frame-ancestors 'none'",
		"require-trusted-types-for 'script'",
		"trusted-types svelte-trusted-html default qinqin-inert-parse",
		"report-uri " + ReportPath,
	}, "; ")
}

// Every adds the headers every response carries, before next runs (a
// handler may still replace one).
func Every(cfg Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		// No Referer from a page of this app (reset and invite links keep
		// their secret in the fragment, but nothing should leak further).
		h.Set("Referrer-Policy", "no-referrer")
		// Older browsers' frame-ancestors 'none'.
		h.Set("X-Frame-Options", "DENY")
		h.Set("Cross-Origin-Opener-Policy", "same-origin")
		// CORS requests (the add-on) are not affected; no other site may
		// embed the server's files.
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		h.Set("Permissions-Policy", PermissionsPolicy)
		if cfg.HSTS {
			h.Set("Strict-Transport-Security", HSTSValue)
		}
		next.ServeHTTP(w, r)
	})
}

// App sets the web app's policy (with the given inline-script hashes) on
// every response of next that does not set its own.
func App(scriptHashes []string, next http.Handler) http.Handler {
	return withPolicy(AppPolicy(scriptHashes), next)
}

// API sets APIPolicy on every response of next that does not set its own.
func API(next http.Handler) http.Handler {
	return withPolicy(APIPolicy, next)
}

func withPolicy(policy string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", policy)
		next.ServeHTTP(w, r)
	})
}

// HSTSFromPublicURL reports whether QINQIN_PUBLIC_URL (raw) is an https
// address with a host. A malformed value is not https (and stops the start
// where the address itself is read).
func HSTSFromPublicURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && strings.EqualFold(u.Scheme, "https") && u.Host != ""
}

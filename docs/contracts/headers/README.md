# Browser security headers and the content security policy (#326)

Plan: `docs/superpowers/plans/2026-12-01-326-csp.md`. Fixture: `policy.json` — the web app's and the API's
`Content-Security-Policy`, the headers on every response, HSTS, the Trusted Types policies and the report route (Go:
`server/internal/secheaders/secheaders_test.go`, `server/cmd/qinqin/main_test.go`,
`server/internal/api/handlers_csp_report_internal_test.go`; web: `apps/web/src/lib/security/*.test.ts`, and
`apps/web/e2e/tests/csp.spec.ts` against the real server in Chromium).

## What a client must live with

The web app runs under a strict policy. Anything served by the server's web build (`index.html`, the SPA fallback,
every static file and the service worker script) carries the **app policy**; it is enforced, not report-only.

- **Scripts:** only files from the server (`'self'`). No inline script, no inline event handler, no `eval`, no
  `new Function`, no string timers. The one exception is SvelteKit's bootstrap in the built `index.html`, which
  adapter-static cannot move into a file: the server hashes every inline script of the embedded `index.html` at
  start and names those hashes (`'sha256-…'`) in `script-src`, so a rebuilt bootstrap is always allowed and nothing
  else is. The first-paint scripts that used to be inline in `app.html` are files: `static/boot/theme.js`,
  `reading.js` and `retry.js`, loaded as classic blocking scripts in `<head>` (`Cache-Control: no-cache`).
- **Styles:** only the build's stylesheets. No `<style>` element and no `style="…"` attribute in markup. Setting
  styles from script through the CSSOM (`el.style.setProperty`, `el.style.cssText`, Svelte's `style:` and
  `style={…}`, the theme editor's custom properties) is not restricted by CSP and is how the app styles at run time.
  The one inline style attribute allowed is SvelteKit's route announcer, by the hash of its exact text
  (`style-src-attr 'unsafe-hashes' 'sha256-…'`); `announcer.test.ts` recomputes it from the installed SvelteKit.
- **Trusted Types** (`require-trusted-types-for 'script'`): a string reaching an HTML, script or script-URL sink
  goes through a policy. Three may exist: Svelte's `svelte-trusted-html` (its compiled templates); the app's
  `default` (`apps/web/src/lib/security/trustedTypes.ts`, installed by `hooks.client.ts`), which passes only the
  empty string and SvelteKit's last-resort error page (`src/error.html`, no script or style, a status and an escaped
  message: what SvelteKit parses when the app cannot start) to an HTML sink and only this origin's `/_app/immutable/…/*.js` and `/service-worker.js` as script
  URLs (the optimizer worker, the worker registration; in the web app bundled in the Android app, #456, the worker's
  one query `?api=<encoded bare origin>`), and refuses script text; and `qinqin-inert-parse`, used only
  for `DOMParser.parseFromString` of pack pictures (`lib/api/svg.ts`), whose parsed document runs nothing and is
  walked against an allowlist into new nodes. No `{@html}`, no `innerHTML` of the app's own.
- **Images and media:** `'self'` and `blob:` (pictures, photos, avatars and audio clips are fetched with the token
  and shown from object URLs). No `data:` URLs.
- **Network:** `connect-src 'self'`. Every outbound call (AI, text sources, mail, push) is the server's; Web Push
  needs no `connect-src`.
- **Frames:** the app frames nothing (`frame-src 'none'`) and nothing may frame it (`frame-ancestors 'none'`,
  `X-Frame-Options: DENY`). `object-src 'none'`, `base-uri 'none'`, `form-action 'self'`.
- **Fonts, workers, manifest:** `'self'` (font packs are `FontFace`s on `/fonts/…`).

The API (`/api/`, `/healthz`, `/hanzi/`, `/fonts/`) answers with the **API policy** (`default-src 'none';
frame-ancestors 'none'; base-uri 'none'; form-action 'none'; sandbox`) unless a handler sets its own: an upload
(`default-src 'none'; sandbox`) and the reminder unsubscribe page (its own inline style and form).

## Every response

`X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`, `X-Frame-Options: DENY`,
`Cross-Origin-Opener-Policy: same-origin`, `Cross-Origin-Resource-Policy: same-origin` (CORS requests such as the
add-on's are not affected) and a `Permissions-Policy` that allows only the camera, the microphone (speaking
practice, #213), the screen wake lock, the clipboard, the share sheet, full screen and passkeys, each only to the app's own origin.

**HSTS:** `Strict-Transport-Security: max-age=31536000` on every response when `QINQIN_PUBLIC_URL` is an `https`
address (owner decision); never otherwise, so a plain-HTTP home server is unaffected. No `includeSubDomains`, no
`preload`.

## CORS

Unchanged (#58, `addon/`): closed by default; only the add-on's origins (`QINQIN_EXTENSION_ORIGINS`) on routes that
take an access token, without credentials. The report route never answers CORS.

## Violation reports

The app policy ends with `report-uri /api/csp-report`. `POST /api/csp-report` is public (browsers send reports
without credentials), takes no access token and reaches no user's data. It answers **204** to anything up to
**16 KiB** (413 `too_large` above) and writes at most one log line per report:
`csp: <directive> refused <keyword | scheme | origin> on /<first path segment> (<disposition>)` — never a query,
fragment, login, sample or full path. At most **30 lines a minute**; the rest are counted into the next minute's
first line. It accepts the `report-uri` form (`{"csp-report": {…}}`) and the Reporting API form.

## The Android shell and the add-on

- The shell loads the server's pages unchanged: it needs a WebView with document-start scripts, so Capacitor's
  bridge is a document-start script (not an inline script in the page) and the server's headers reach the WebView.
  Native calls into the page (`evaluateJavascript`) are not subject to the page's policy.
- The add-on's frame is an extension page with its own policy; it reaches the server only through CORS requests.

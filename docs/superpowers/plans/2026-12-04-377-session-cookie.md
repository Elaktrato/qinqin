# #377 — security: the session token moves to an HttpOnly cookie (2026-12-04)

Follow-up of #325 finding 8 and #326's ruling. The web app kept its session token in `localStorage`
(`qinqin.token`), readable by any script in the page. After this change the web app holds no credential that
works anywhere else: the token lives in an `HttpOnly` cookie, and the page keeps only a non-secret per-session
key that is useless without the cookie.

## Design

- **The cookie.** `qinqin_session` (`__Host-qinqin_session` when Secure), `HttpOnly`, `SameSite=Strict`,
  `Path=/`, `Max-Age` = the rest of the session's absolute lifetime (365 days, #325). Its value is the same
  64-hex session token as before (only its SHA-256 is stored; no schema change, no migration).
- **The session key (CSRF token).** `key = hex(SHA-256("qinqin session key v1" ‖ 0x00 ‖ token))`: derived, never
  stored, cannot be turned back into the token. The sign-in answer gives it to the page as `session`; the page keeps it
  in `localStorage` (`qinqin.sessionKey`) and sends it as `X-Qinqin-Csrf` on every API request. A cookie authenticates a
  request **only** with its key in that header (any method), and only when `Sec-Fetch-Site` is absent,
  `same-origin` or `none`. Otherwise the cookie is ignored: the request is anonymous. A forged request (another
  site, or a sibling subdomain of the same site) cannot set the header (a custom header needs a CORS preflight,
  which the server never grants for it) and cannot read the key.
- **Sign-in in cookie mode.** A sign-in answer (`respondSignIn`: password, second step, email code, passkey,
  provider, reset link) sets the cookie and answers `session` instead of `token` when the request carries
  `X-Qinqin-Csrf` (the web app sends `-` while signed out). Without the header the answer is unchanged
  (`token` in the body): API clients that sign in with a password keep a bearer session token. A forged
  cross-site sign-in cannot ask for cookie mode, so it cannot plant a session (login CSRF).
- **Bearer stays.** `Authorization: Bearer` (session tokens and `qq_pat_` access tokens) works as before; a request
  with an `Authorization` header never reads the cookie. The browser add-on and API clients use access tokens over
  CORS without credentials; the add-on transport strips `X-Qinqin-Csrf`.
- **Clearing.** An answer clears the cookie (both names, `Max-Age=0`) when a cookie-authenticated request (key
  matched) ends in 401 (the session is gone), or when a cookie-authenticated state-changing request ends with its own
  session gone (logout, revoking the current session, signing out everywhere, deleting the account, …): checked once
  by the cookie's hash before the answer's headers go out.
- **Migration.** `POST /api/auth/session/cookie` (bearer session token only, cookie mode): rotates the session's
  token in place (same row: id, level, device, creation time, so the absolute lifetime and the temporary-password
  watermark are kept), sets the cookie, answers `{session}`. The old token stops working. The web app calls it once
  at start when it finds a legacy `qinqin.token`; until then (offline) it keeps using the legacy bearer.
- **Service worker.** The partition of a request is the digest of its credential: `Authorization` when present (a
  not-yet-migrated session), else `Session <key>`; a request without either (or `X-Qinqin-Csrf: -`) is never cached.
  The page computes the same name (`ownPartition`). Same per-sign-in scoping as before.
- **Multi-tab.** The key in `localStorage` is shared; the `storage` event makes other tabs follow a sign-in,
  sign-out or switch as before. A 401 clears the stored key only when it is still the key the failed request used.

## Tasks

1. Plan (this file).
2. Server, test-first: `auth` (cookie token in the context, the key, in-place rotation), the cookie gate
   (`sessioncookie.go`), cookie-mode sign-in, the migration route, clearing; the route walk (every route: cookie +
   key ≡ bearer; cookie without key, with a wrong key, cross-site ≡ anonymous); permissions, routes fixture, api docs.
3. Contract 138: `docs/contracts/auth/session-cookie.json` + README section, login fixtures, CHANGELOG, version bump.
4. Web, test-first: client transport (key header, legacy bearer, guarded clear), auth store (cookie sign-in,
   migration, tabs), service worker partition, add-on transport strip; e2e fixtures sign the browser in with a real
   cookie; an e2e for the migration and for the cookie (HttpOnly, not in storage).
5. Android shell: flush cookies on pause. Wiki, NEXT.md.
6. Security review (subagent), fixes, gates.

## Rulings

- Ruling: `SameSite=Strict` — the cookie is only ever needed by the app's own fetches from its own pages; Strict also
  covers top-level cross-site navigations, which Lax lets through for GET — cost if wrong: none found; a future flow
  that needs the session on an incoming cross-site navigation would need Lax.
- Ruling: `Secure` whenever the site is reached over https (TLS, a trusted proxy's `X-Forwarded-Proto: https`, or an
  https `QINQIN_PUBLIC_URL`); plain-http setups (localhost, a LAN address, the Android shell on a home server) get a
  cookie without `Secure` — the request already travels in clear there, and a `Secure` cookie would not be stored at
  all, so sign-in would break for those setups — cost if wrong: on an https site reached without TLS information and
  without `QINQIN_PUBLIC_URL`, the cookie could travel over a plain-http request (documented: set the public URL).
- Ruling: `__Host-` prefix when Secure — a sibling subdomain cannot set or shadow it — cost if wrong: none.
- Ruling: the cookie without its key is ignored (anonymous), not refused with an error — a refusal would lock out a
  browser whose cookie outlived its key (a sign-out that could not reach the server), and every state-changing
  request on someone's behalf needs an authenticated session anyway — cost if wrong: a forged request runs as an
  anonymous one, which anyone can send.
- Ruling: the key is derived from the token (SHA-256, domain-separated), not stored — no schema change, nothing new
  to leak from a backup — cost if wrong: none (the token is 256 random bits).
- Ruling: migration rotates the token in place — a token that sat in `localStorage` may have been copied; the same row
  keeps the absolute lifetime and the forced-change watermark (a new row would count as created after a forced
  password change and could skip the current password) — cost if wrong: two tabs migrating at once, the second gets
  401 and follows the first through the `storage` event.
- Ruling: password sign-in without the header still answers a bearer session token — API clients and scripts that
  sign in with a password keep working; a page script cannot sign in without the password — cost if wrong: none new.
- Ruling: the web app keeps a not-yet-migrated session on the legacy bearer until the migration call reaches the
  server — an upgrade opened offline keeps its offline copies — cost if wrong: one more start with the old transport.

## Local follow-up

- Android shell on a real phone: sign in over `http://` on a LAN address and over https; kill the app right after
  signing in and reopen (the cookie must persist: `CookieManager.flush()` on pause, not built here); change server.
- The browser add-on against a real server: still signs in with its access token.
- An https deployment behind a reverse proxy: the cookie is `__Host-qinqin_session` with `Secure`.

## i18n: not reviewed

No new strings.

## Execution record

(filled in at the end)

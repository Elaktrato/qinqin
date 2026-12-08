# #377 — security: the session token moves to an HttpOnly cookie (2026-12-04)

Follow-up of #325 finding 8 and #326's ruling. The web app kept its session token in `localStorage`
(`qinqin.token`), readable by any script in the page. After this change the web app holds no credential that
works anywhere else: half of the token lives in an `HttpOnly` cookie, and the page keeps the other half, a
per-session key that is useless without the cookie (and the cookie without it).

## Design

- **The split.** In cookie mode the 64-hex session token T (unchanged: 256 random bits, only its SHA-256 stored; no
  schema change, no migration) is split: the cookie holds T[0:32], the page keeps T[32:64] as the session key. The
  server joins cookie + key and looks the token up as before. Neither half alone is a credential: cookies ignore the
  port, so another service on the same host sees the cookie (security review, finding 1); a page script sees the key.
- **The cookie.** `qinqin_session` (`__Host-qinqin_session` when Secure), `HttpOnly`, `SameSite=Strict`, `Path=/`,
  `Max-Age` = the rest of the session's absolute lifetime (365 days, #325). Secure when this request reached the site
  over https: TLS, a trusted proxy's `X-Forwarded-Proto`, an https `Origin`, or (no `Origin`) the host of an https
  `QINQIN_PUBLIC_URL`.
- **The session key (CSRF token).** The answer gives the key to the page as `session`; the page keeps it in
  `localStorage` (`qinqin.sessionKey`) and sends it as `X-Qinqin-Csrf` on every API request. A cookie authenticates a
  request **only** joined with that header (any method), and only when `Sec-Fetch-Site` is absent, `same-origin` or
  `none`. Otherwise the cookie is ignored: the request is anonymous. A forged request (another site, or a sibling
  subdomain of the same site) cannot set the header (a custom header needs a CORS preflight, which the server never
  grants for it) and cannot read the key. Of several session cookies, the one that makes a live session counts.
- **Sign-in in cookie mode.** A sign-in answer (`respondSignIn`: password, second step, email code, passkey,
  provider, reset link) sets the cookie and answers `session` instead of `token` when the request carries
  `X-Qinqin-Csrf` (the web app sends `-` while signed out) or `Sec-Fetch-Site: same-origin` (a page script cannot
  drop it). Otherwise the answer is unchanged (`token` in the body): API clients that sign in with a password keep a
  bearer session token. A forged cross-site sign-in cannot ask for cookie mode, so it cannot plant a session (login
  CSRF). The web app refuses a sign-in answer without `session`: it never stores a token.
- **Bearer stays.** `Authorization: Bearer` (session tokens and `qq_pat_` access tokens) works as before; a request
  with an `Authorization` header never reads the cookie. The browser add-on and API clients use access tokens over
  CORS without credentials; the add-on transport strips `X-Qinqin-Csrf`.
- **Clearing.** An answer clears the cookie (both names, `Max-Age=0`) when a cookie-authenticated state-changing
  request ends with its own session gone (logout, revoking the current session, signing out everywhere, deleting the
  account, …): checked once by the token's hash before the answer's headers go out. Cookie-authenticated answers are
  `Cache-Control: private` (unless set) with `Vary: Cookie, X-Qinqin-Csrf`.
- **Migration.** `POST /api/auth/session/cookie` (bearer session token only, cookie mode): rotates the session's
  token in place (same row: id, level, device, creation time, so the absolute lifetime and the temporary-password
  watermark are kept), sets the cookie half, answers `{session}` (the key half). The old token stops working. The web
  app calls it once at start when it finds a legacy `qinqin.token`, under a browser-wide lock (`navigator.locks`) so
  tabs take turns; until it succeeds (offline, maintenance) it keeps using the legacy bearer.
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
3. Contract 136 (renumbered at merge from 138): `docs/contracts/auth/session-cookie.json` + README section, login fixtures, CHANGELOG, version bump.
4. Web, test-first: client transport (key header, legacy bearer, guarded clear), auth store (cookie sign-in,
   migration, tabs), service worker partition, add-on transport strip; e2e fixtures sign the browser in with a real
   cookie; an e2e for the migration and for the cookie (HttpOnly, not in storage).
5. Android shell: flush cookies on pause. Wiki, NEXT.md.
6. Security review (subagent), fixes, gates.

## Rulings

- Ruling: `SameSite=Strict` — the cookie is only ever needed by the app's own fetches from its own pages; Strict also
  covers top-level cross-site navigations, which Lax lets through for GET — cost if wrong: none found; a future flow
  that needs the session on an incoming cross-site navigation would need Lax.
- Ruling: `Secure` whenever this request reached the site over https (TLS, a trusted proxy's
  `X-Forwarded-Proto: https`, an https `Origin`, or without an `Origin` the host of an https `QINQIN_PUBLIC_URL`);
  requests over plain http (localhost, a LAN address, the Android shell on a home server, also of a site whose public
  URL is https) get a cookie without `Secure` — the request already travels in clear there, and a `Secure` cookie
  would not be stored at all, so sign-in (and a migrated session) would break (review finding 2) — cost if wrong: an
  active attacker who gets a browser to sign in on an http page of an https site gets a cookie half without `Secure`
  (HSTS from the public URL prevents that; documented). Sign-ins and the move are POSTs, which always carry `Origin`.
- Ruling: `__Host-` prefix when Secure — a sibling subdomain cannot set or shadow it — cost if wrong: none.
- Ruling: the cookie without its key is ignored (anonymous), not refused with an error — a refusal would lock out a
  browser whose cookie outlived its key (a sign-out that could not reach the server), and every state-changing
  request on someone's behalf needs an authenticated session anyway — cost if wrong: a forged request runs as an
  anonymous one, which anyone can send.
- Ruling: the token is split into cookie and key halves (128 bits each), not a cookie holding the whole token with a
  derived key — cookies ignore the port, so with the whole token in the cookie any service on the same host would get
  a working bearer (review finding 1); with the split it gets half, and a failed sign-out leaves no usable credential
  in the cookie jar (finding 4) — no schema change, nothing new to store — cost if wrong: a 128-bit guess of the
  other half, not feasible.
- Ruling: a 401 does not clear the cookie — with a split token the server cannot tell a stale key (another tab
  signed in anew and set a new cookie) from a dead cookie, and clearing could sign that tab out; a cookie half
  without its key is nothing — cost if wrong: a dead cookie half stays in the jar until the next sign-in overwrites
  it or it expires.
- Ruling: a same-origin sign-in is always cookie mode (`Sec-Fetch-Site: same-origin`), header or not — a page script
  cannot drop that header, so an injected script that drives a sign-in (passkey, provider, email code) never gets a
  bearer token (finding 5) — cost if wrong: none; API clients do not send it.
- Ruling: both cookie names are read on any site, not only `__Host-` on https (finding 12) — the cookie half alone is
  nothing, so a planted unprefixed cookie can only make an anonymous request; a site moving from http to https keeps
  its sessions — cost if wrong: planted cookies could crowd the real one out (second review, finding 1), so the
  `__Host-` cookie is always tried first, up to 16 candidates are checked in one query, and a lockout needs a
  plain-http site where the planter already sees the traffic.
- Ruling: a cookie answer's `Cache-Control` gets `private` unless it already says `public`, `private` or `no-store`
  (a bare `no-cache` becomes `private, no-cache`) (second review, finding 2) — cost if wrong: none.
- Ruling: `Vary: Cookie, X-Qinqin-Csrf` only on cookie-authenticated answers, not on signed-out ones (second review,
  finding 7) — a browser serving a stored signed-out answer to a signed-in request is wrong content, not a leak, and
  every API answer already passes the service worker, which partitions by key — cost if wrong: a stale view until
  the next request.
- Ruling: a state-changing cookie request that succeeds costs one more indexed lookup (is its session still alive?)
  (finding 11) — it is how logout, revocation and account deletion clear the cookie without each handler knowing
  about cookies — cost if wrong: a small per-write cost.
- Ruling: the move is a maintenance write (`mWrite`, 503 during maintenance) (finding 13) — it rotates the token, which
  a restore could lose and sign the user out; the app keeps its bearer and retries next start — cost if wrong: an
  upgrade during maintenance moves later.
- Ruling: migration rotates the token in place — a token that sat in `localStorage` may have been copied; the same row
  keeps the absolute lifetime and the forced-change watermark (a new row would count as created after a forced
  password change and could skip the current password) — cost if wrong: two tabs migrating at once, the second gets
  401 and follows the first through the `storage` event.
- Ruling: a sign-in without the header and without `Sec-Fetch-Site: same-origin` still answers a bearer session token —
  API clients and scripts that sign in with a password keep working — cost if wrong: none new.
- Ruling: the web app keeps a not-yet-migrated session on the legacy bearer until the migration call reaches the
  server — an upgrade opened offline keeps its offline copies — cost if wrong: one more start with the old transport.
- Ruling: `navigator.locks` serialises the move where the browser has it; elsewhere two tabs can still race, and the
  loser follows the winner through the `storage` event after a moment signed out (finding 8) — cost if wrong: that
  moment, once, on browsers without the Web Locks API.

## Local follow-up

- Android shell on a real phone: sign in over `http://` on a LAN address and over https; kill the app right after
  signing in and reopen (the cookie must persist: `CookieManager.flush()` on pause, not built here); change server.
- The browser add-on against a real server: still signs in with its access token.
- An https deployment behind a reverse proxy: the cookie is `__Host-qinqin_session` with `Secure`.

## i18n: not reviewed

No new strings.

## Execution record

- Commits: plan; server (cookie gate, cookie-mode sign-in, move route, route walk); contract 138; web (client,
  store, worker, add-on, e2e plumbing); wiki + Android flush; reset page fix; token split + review fixes (server,
  contract); web follow-up (32-hex key, no stored token, locked move); docs; second-review fixes; e2e fix.
- Red phases seen: Go cookie tests and the route walk before the gate existed; 19 web failures against the old
  client; the reset DOM test against the old page; the split (compile failures in auth/api tests, then 2 contract
  cases); 6 web failures (32-hex partition, refused token answer, locked move, warned refusal). Not seen red: the
  second-review tests (crowded `__Host-` cookie, `private, no-cache`, `LiveSession`): they first ran after the fix,
  because the Go lock was busy.
- The route walk was checked by mutation (letting `same-site` through): 1567 failures.
- Security review 1 (14 findings, no critical or high): 1, 2, 3, 4, 5, 7, 8, 9, 10, 13, 14 fixed; 6 by the same change
  as 2; 11 and 12 ruled. Review 2 (7 findings, no critical or high): 1, 2, 3, 6 fixed; 4 release note; 5 by the
  single query; 7 ruled.
- Local follow-up stays: the Android shell was not built or run here.

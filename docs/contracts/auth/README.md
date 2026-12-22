# Auth: sessions, sign-in states, errors (contract)

For the server and the web app, which is also the Android app (the web app in a Capacitor shell,
`docs/superpowers/specs/2026-11-23-android-shell-design.md`). Fixtures in this folder are decoded and compared
with real server responses by `server/internal/api/contract_auth_test.go`; run it with
`go test -count=1` after editing a fixture (Go does not track files outside the module in its test
cache). Sign-in throttling has its own page: `throttling.md` and `throttle-responses.json`.
This file and `errors.json` are the one error contract; `throttle-responses.json` holds worked
examples of its throttling subset and a test checks that both agree on every code and status.

| File | What it fixes |
|---|---|
| `errors.json` | Every API error code (all routes, not only auth), its status and meaning. Bodies are always `{"error","message"}`, plus the extra members a meaning names |
| `login-responses.json` | The three answers of `POST /api/auth/login` that carry no throttle code |
| `me.json` | `GET /api/auth/me`: the user plus the session's `restriction`, the stored `interfaceLanguage` (`''` = follow the browser; set by `PUT /api/me/interface-language`, see `i18n/`) and `avatarUrl` (`avatar.json`) |
| `avatar.json` | Profile pictures (#189): upload, remove, the picture files (sizes, headers), an administrator's removal and every refusal (decoded by Go and web tests) |
| `sessions.json` | Logout, change password, the session list and revoke routes, and the restricted answer |
| `options.json` | `GET /api/auth/options` in the four modes (closed, invite, approval, open) |
| `invites.json` | Invite create (the token is shown once), list, revoke, check |
| `registrations.json` | The registration approval queue (#321): a sign-up that waits, `account_pending`, the administrators' list, approve, deny and the refusals (decoded by Go and web tests) |
| `admin-users.json` | `AdminUser` (with `avatarUrl`), create / patch, last-admin and self-target refusals, reset link, deletion preview and delete, the re-authentication refusals |
| `admin-settings.json` | Re-authentication of the Security and Email settings routes (PATCH settings/auth, PUT and DELETE settings/smtp) |
| `admin-settings-api.json` | The answers of the settings routes the web reads (#419): settings/auth, settings/smtp and its test, invites, the audit log (Go: `api/contract_dictionary_test.go`, a live server; web: `lib/api/adminSettings.contract.test.ts`) |
| `admin-reauth.json` | The rule for when PATCH users/{id} and PATCH settings/auth need re-authentication, as cases (decoded by Go and web tests) |
| `reauth-offer.json` | Which ways the confirm sheet offers to re-authenticate (#355): the route's accepted proofs crossed with the person's password, two-step state and linked accounts, and the Android shell (decoded by the web test `lib/account/reauthOffer.test.ts`) |
| `mfa-login.json` | `mfa_required`, the second step, `mfa_enrollment_required`, sign-in by emailed code |
| `mfa-setup.json` | Authenticator setup and confirm (secret and recovery codes shown once) |
| `passkeys.json` | Passkeys (WebAuthn, #156): sign-in, the second step, register, list, rename, remove, confirmation of sensitive actions and every refusal (decoded by Go and web tests) |
| `oidc.json` | Sign-in providers (OpenID Connect, #337): start, the callback's redirect, completion (sign-in, link, confirmation), linked accounts, unlinking, the admin provider routes and every refusal (decoded by Go and web tests) |
| `reset.json` | Reset link check and use (a login-shaped answer) |
| `email-change.json` | Changing or removing a confirmed address (#378): the pending change, the new address's code, the old address's confirm and cancel link, the session's cancel and the refusals (replayed by Go, decoded by the web test) |
| `tokens.json` | Personal access tokens: create (the token is shown once), list, revoke one / all, and every refusal of the token gate |
| `permissions.json` | GENERATED from the route table: the permission table (rule `auth/permissions`, below): every route with its access, the restrictions it accepts, its access token rule and the ownership it enforces |
| `tokens-routes.json` | GENERATED from the route table: every route an access token may use, its scope and how a workspace-limited token fares (`any`, `query`, `refused`) |
| `tokens-format.json` | The access token string: prefix, scanner regex, valid and invalid examples, hint, the stored SHA-256 of a fixed test string |
| `session-cookie.json` | The web app's session cookie (#377): names, how the token splits into cookie and key, when the cookie is Secure, the Set-Cookie lines, a cookie-mode sign-in, moving a bearer session to the cookie, and which requests the cookie authenticates |

## Tokens
- A bearer token is 64 hex characters, returned once by login. Treat it as opaque; never log it,
  never show it, keep it in secure storage. The web app holds no token at all: it signs in with the session
  cookie (below, #377).
- The server stores only its SHA-256. A session unused for 90 days stops working; each use refreshes
  it (at most one write per 5 minutes). A session ends 365 days after sign-in however often it is
  used (#325): the client then answers the 401 like any other and shows sign-in.
- Send `Authorization: Bearer <token>`. `POST /api/auth/logout` ends exactly that session (204).

## Personal access tokens
- For scripts. Created in Settings (`POST /api/account/tokens`, full session plus the current
  password, and `code` from a user with an authenticator: a current or recovery code, `403
  code_invalid`, #325); the string `qq_pat_` + 64 lowercase hex is shown once, in the create answer only
  (`Cache-Control: no-store`). The server keeps only its SHA-256 and a 6-character hint; the list
  (`GET /api/account/tokens`) never carries the token. Scanner regex: `qq_pat_[0-9a-f]{64}`.
- Send it like a session: `Authorization: Bearer qq_pat_...`. A bearer starting with `qq_pat_` is
  only ever looked up as an access token, anything else only as a session token.
- `scope` `read` or `write`; `workspaceId` `null` (all workspaces) or one workspace; `expiresInDays`
  1 to the server's `maxDays` (365 unless the operator lowered it); absent or `null` means the
  server's `defaultDays` (90 unless the operator changed it, #328). Every token expires. The list
  answer carries `defaultDays` and `maxDays`: offer lifetimes up to `maxDays` and preselect
  `defaultDays`. A lowered `maxDays` also shortens older tokens to `createdAt` + `maxDays`. Show a
  warning for a live token that expires within 7 days. At most 20 live tokens per user
  (`409 token_limit`).
- Only routes whose row declares token use accept one; every other route answers
  `403 token_not_allowed` before the token is looked up (account, sign-in, admin, backup, AI,
  journal, workspace management, the token routes themselves). The gate's order: not allowed (403)
  -> unknown, expired, revoked or owner disabled (401 `unauthorized`, one body) -> owner restricted
  (its 403) -> read token on a writing route (`403 token_read_only`) -> outside the token's
  workspace (`403 token_workspace`) -> per-user token rate limit (`429 rate_limited`).
- Every password change or reset, MFA reset, disable, session revocation by the user or an
  administrator, account deletion, and deleting the workspace a token is limited to revokes tokens.
  Tokens are never in a backup.

## 401 versus 403
- **401 `unauthorized`** means this session is gone (unknown, idle, revoked, user disabled or
  deleted). Drop the token and show sign-in. `401 bad_credentials` on `POST /api/auth/login` is the
  anonymous sign-in step, not a lost session.
- **403** never means "session gone". A wrong re-entered password is **403 `wrong_password`** so
  the client keeps its token. Branch on the `error` code, not on the message.

## The permission table (`permissions.json`, rule `auth/permissions`, #323)
Every route the server registers is one row, generated from the route table (`server/internal/api/api.go`,
`UPDATE_PERMISSIONS_FIXTURE=1`); a route missing from it fails CI. Per row:

- `access` — who may call it: `public` (anyone; a restricted session counts as anonymous), `user` (a full
  session), `session` (any session, also the restricted ones listed in `allow`: `password_change`,
  `mfa_enrollment`), `admin` (a full administrator session; anonymous and signed-in non-admins alike get 403
  `forbidden`), `admin-signed-in` (401 for anonymous, then 403 `forbidden` for non-admins), `group-admin` (#313: a
  full session of a group admin of the group in the path; a caller not in the group gets 404 `not_found`, a plain
  member 403 `forbidden`).
- `token` — `null`: an access token gets 403 `token_not_allowed`; else `{scope, workspace}` as in
  `tokens-routes.json` (`read` or `write`; `any`, `query` or `refused` for a token limited to one workspace).
- `owner` — whose data the route reaches and how it is found:
  - `server`: shared server data or a sign-in flow (dictionaries, packs, reference lists, sign-in); no
    user's own data.
  - `self`: the caller's own account or data, found from the session, never from an id in the request.
  - `object`: an object named by an id in the path that must be the caller's.
  - `workspace`: the caller's data in a workspace named in the query (`?workspace=`) or the body
    (`workspaceId`, `workspace`).
  - `ticket`: the request carries its own single-use credential (a download ticket in the path; a reset,
    invite or unsubscribe token); no session.
  - `shared`: another user's object any signed-in user may see by design (profile pictures).
  - `group`: a group named `/api/groups/{id}` that the caller must be in (#313, `groups/README.md`): with access
    `user` for its members (and, where the route says so, people asked to join), with `group-admin` for its group
    admins. Not in the group answers 404 `not_found` exactly like an unknown group; a server administrator who is
    not a member is no exception (they use `/api/admin/groups`).
  - `admin`: server settings or any user's account; administrators only.

**404, never 403, for another user's object or workspace.** An id or workspace that is not the caller's answers
exactly like one that does not exist (404 `not_found` or `workspace_not_found`), so an answer never confirms that
someone else's id exists. The same holds for access tokens. Where a request names another user's object inside a
body field that is checked with others (an own sentence's `source.bookId`), the answer is the field's validation
error (422), the same as for an id that does not exist.

A client must treat an unknown `owner` or `access` value as "not callable by me".

Walked by `server/internal/api/authz_matrix_test.go` (a second user with real objects; every `object` and
`workspace` route has a probe that names that user's object and must answer 404; every `group` route a probe at a
group the caller is not in (404) and every `group-admin` route one at a group the caller is a plain member of
(403)), together with the access walk
(`gate_test.go`) and the token walk (`tokengate_test.go`). A new route adds its row in the same change.

## Restrictions
`GET /api/auth/me` returns the user object plus `restriction`: `""` (full), `"password_change"`
(an administrator set a temporary password) or, from a later release, `"mfa_enrollment"`. A
restricted session may only call routes that accept it: `me`, `logout`, `POST /api/account/password`
(password change). Everything else answers **403 `password_change_required`** (or
`mfa_enrollment_required`); the token stays valid. Show the matching screen, reload `me` afterwards.
The restriction is checked before the administrator bit, so a restricted admin has no admin routes.
Unauthenticated-or-restricted callers get the same anonymous view on optional-auth routes
(`GET /api/entries/{id}`).

## Login (`POST /api/auth/login {username, password, deviceName?}`)
- `200 {"status":"ok"|"password_change_required","token","user"}`. Both statuses carry a usable
  token. `password_change_required` means: go to the change-password screen. A request with `X-Qinqin-Csrf` gets the
  session cookie and `session` instead of `token` (Session cookie, below); so does a browser's same-origin request.
- `401 bad_credentials` (unknown user, wrong password, and a disabled user with a wrong password),
  `403 account_disabled` (right password, disabled account), `403 account_pending` (right password of a sign-up
  that waits for approval, #321: no session), `429 rate_limited`, `503 busy`.
- Every branch spends exactly one password hash, so timing does not tell the cases apart.
- `deviceName` (max 64 characters, control characters dropped) names the session in the session list;
  send one such as "qinqin Android - Pixel 8". Without it the server derives a coarse label from the
  `User-Agent` ("Firefox on Linux", "Unknown device"); the raw User-Agent is never stored.

## Password and username policy
New passwords (#316, `password-policy.json`): at least `minLength` characters (12 by default; an administrator
may raise it up to 128, never lower it), at most 256, with a digit, an uppercase and a lowercase letter and a
special character, not the username (any letter case) and, when the administrator installed one (`QINQIN_COMMON_PASSWORDS_FILE`; none is bundled), not on the common-password list. Refused:
`422 weak_password` with `rules` (every failed rule id, in the fixture's order) and `message` (the first rule's
sentence). `GET /api/auth/options` carries the rules as `passwordPolicy` so a form can show each one as met before
submit; `notCommon` is checked by the server only. The policy applies to new passwords; existing ones are checked
only when an administrator requires a change (bulk actions, `admin-bulk.json`) or the optional maximum age
(`passwordMaxAgeDays`, off by default) passes: a sign-in after it answers `password_change_required` and that
session may set the new password without the old one. New usernames: 3-32 letters, digits, `.`, `_`, `-`
(no `@`), case-insensitively unique (`422 invalid_username`, `409 username_taken`).

## Change password (`POST /api/account/password`)
`{currentPassword, newPassword, signOutOthers?}` (`signOutOthers` defaults to true). A full session
must give the current password; `me.needsCurrentPassword` says whether to ask for it up front. An
empty one is `403 current_password_required` (nothing counted). Only the session born from the login
with the temporary password may omit it (a forced change deletes every other session of the user, and
the temporary session is recognised by a session-id watermark, not a timestamp). A forced change always
signs the other sessions out. Wrong current password: 403 `wrong_password`; repeated wrong ones:
429 (5 per 15 minutes, a right password gives its token back).

## Session cookie (#377, `session-cookie.json`)
In cookie mode the 64-hex session token is split in two: its first 32 characters are an `HttpOnly` cookie no page
script can read, its last 32 the **session key** the page keeps (`localStorage` key `qinqin.sessionKey`) and sends as
`X-Qinqin-Csrf` on every request. Only both together are the session: a service on another port of the same host
(cookies ignore the port) sees only the cookie, a page script only the key. The cookie is `qinqin_session`, or
`__Host-qinqin_session` with `Secure` when the request reached the site over https (TLS, a trusted proxy's
`X-Forwarded-Proto: https`, an `https://` `Origin`, or, without an `Origin`, the host of an https `QINQIN_PUBLIC_URL`;
a request over plain http, such as the Android shell on a LAN address of a site with an https public URL, gets no
`Secure`, which a browser would refuse to store there). `SameSite=Strict`, `Path=/`, `Max-Age` the rest of the
session's 365 days.
- **Cookie mode.** A sign-in that sends `X-Qinqin-Csrf` (any value; the web app sends `-` while signed out), or that a
  browser marks `Sec-Fetch-Site: same-origin`, gets the cookie, and its answer carries `session` (the key) instead of
  `token`: a script in the page never gets a bearer token. Other sign-ins answer the bearer token as before, so
  scripts that sign in with a password keep working.
- **Which requests the cookie authenticates.** Cookie + key, only when `Sec-Fetch-Site` is absent, `same-origin` or
  `none`; a request with any `Authorization` header never reads the cookie. Otherwise the cookie is ignored and the
  request is anonymous (never an error): a forged request from another site or a sibling subdomain can neither send
  the header (CORS never allows it) nor know the key, so it cannot act as the user, on reads or writes, and cannot
  plant a session (it cannot ask for cookie mode). Of several session cookies (one planted by another service on the
  host), the one that makes a live session with the key counts.
- **Cache.** A cookie-authenticated answer carries `Cache-Control: private` (unless the route sets its own) and
  `Vary: Cookie, X-Qinqin-Csrf`.
- **Clearing.** The answer clears the cookie (both names, `Max-Age=0`) when a cookie-authenticated state-changing
  request ended its own session (logout, revoking the current session, `scope: "all"`, deleting the account). A 401
  clears nothing: a dead pair cannot tell a stale key (another tab signed in anew) from a dead cookie, and a cookie
  without its key is nothing.
- **Moving a bearer session** (`POST /api/auth/session/cookie`, bearer session token, cookie mode): the server
  replaces the token in place by a fresh one (same session: id, level, device, creation time), sets its cookie half
  and answers `{session}` (its key half). The old token is retired on first use: it still works as a bearer (never
  as a cookie and key) until the first request with the new cookie, so a lost answer does not sign out; a second move
  with it meanwhile answers another fresh cookie and key and kills the one issued before. Ending the session, any
  credential revocation (signing out others included) and a password change end it too. Refused during maintenance (`503`). The web app does this once, at start, for a token an earlier version
  kept in `localStorage` (`qinqin.token`), one tab at a time; until it reaches the server it keeps using that token
  as a bearer. The web app never stores a token a sign-in answers.
- **Service worker.** A request's cache partition is the digest of its `Authorization` header or, for a cookie
  session, of `Session <key>`; a request with neither (or `-`) is never cached.
- Access tokens (the browser add-on, scripts) and bearer session tokens are unchanged; the add-on never sends
  `X-Qinqin-Csrf`.

## Sessions
`GET /api/account/sessions` -> `{"sessions":[{id,device,createdAt,lastUsedAt,current}]}` newest use
first, never a token or hash. `DELETE /api/account/sessions/{id}` (204; another user's id is 404),
`POST /api/account/sessions/revoke {scope:"others"|"all"}` -> `{"revoked":n}`; `all` ends the caller
too, so clear local state afterwards.

## Registration (`POST /api/auth/register`)
Read `GET /api/auth/options` first (public, uncached): `registration` (`closed` | `invite` | `approval` |
`open`), `emailPolicy` (`off` | `optional` | `required`), `passwordReset`, `emailCodeLogin` (the last two
are false while the server has no mail), `passwordMinLength`, `passwordPolicy` (`password-policy.json`). Body `{username, password, email?, invite?}`
answers `201` with the user; then sign in as usual. `403 registration_closed` (mode closed),
`403 invite_invalid` (one code and one body for an unknown, expired, used up or revoked invite, and for a
missing one in invite mode), `422 email_required | email_disabled | invalid_email`, `409 username_taken`,
`422 weak_password | invalid_username`. Whether an address is in use is never answered here (#325): the
address is stored unverified (see "Email addresses belong to whoever proves them"). An invite supplied in `open` mode is spent too and
must be valid. Registering never makes an administrator: the server creates the first one before it listens
(`QINQIN_BOOTSTRAP_ADMIN`, default `admin`), or the operator does with `qinqin adduser --admin`; an instance
with no users answers `403 registration_closed` whatever its mode, invite or not.
An invite arrives as a link `https://host/register#invite=<token>`: the web app (in the Android shell too) opens
it, calls `POST /api/auth/invite/check {invite}` (200 `{expiresAt, emailPolicy}` or 403) and registers with
the token. The token is in the fragment so it never reaches a server log.
Every invite expires within 1–90 days (#321; `expiresInDays: null` is `422 invalid_invite`).

**Approval mode (#321, `registrations.json`).** The body may also carry `website`, a honeypot the form hides
(filled: the same `202`, nothing stored). Without an invite, or with a group admin's invite (spent, the group
pre-selected), the sign-up waits: `202 {"status":"pending"}` and no account, session or token exists until an
administrator approves it in Settings → Admin → Sign-ups (`GET /api/admin/registrations`, `POST
/api/admin/registrations/{id}/approve|deny`). A server admin's invite makes the account at once (`201`). The name
of a waiting sign-up counts as taken; the address is never checked (#325). Throttles `signup` (3 an hour per
client) and `signup-all` (30 an hour), `503 queue_full` at 200 waiting. A sign-up that nobody decides is deleted
after 30 days.

## Reset links
An administrator issues one (`POST /api/admin/users/{id}/reset-link`, link `https://host/reset#t=<token>`,
valid 1 to 168 hours, default 24, one live link per user). The holder calls `POST /api/auth/reset/check
{token}` (`200 {username, expiresAt}` or `400 token_invalid`) and then `POST /api/auth/reset {token, password,
deviceName?}`: the password is set, a forced change is cleared, **every** session of the user is deleted, and
the answer is login-shaped (`{"status":"ok","token","user"}`). A weak password is `422 weak_password` and the
link stays usable. Plan 3 adds the two-factor branch (`mfa_required` instead of a session): a client must treat
an unknown `status` as "not signed in".

## Administration (web only in v0.4.0)
Email addresses are validated as: one `@`, an ASCII local part (non-ASCII is `422 invalid_email`), an IDNA domain
stored in punycode, at most 254 bytes. Administrator re-authentication (one rule for every route below, #330 review
accounts-1, contract 120): a `passkeyConfirmation` of this session (`403 confirmation_invalid`); or (#367, contract
149) a `providerConfirmation` from a fresh sign-in at the administrator's linked account (`POST
/api/account/oidc/{slug}/confirm`, #337; `403 confirmation_invalid` when spent, unknown or another session's) plus the
same second step as below unless that provider is trusted for two-step sign-in; or the acting
administrator's own `currentPassword` (`422 password_required`, `403 wrong_password`) plus the second step, whatever
it is: from an administrator with an authenticator a `code` (authenticator or unused recovery code), from one whose
second step is a passkey an unused recovery code as `code` (`403 code_invalid`, checked after the password, its own
per-user budget). An administrator whose only second step is the emailed code, or who has none, gives the password
alone. Exactly these actions need it:

| Route | When |
|---|---|
| `PATCH /api/admin/users/{id}` | `admin: true`; any `email` key (set or removed, also one's own); `disabled: true` and `mustChangePassword: true` on anyone (#367); `admin: false` on another administrator |
| `POST /api/admin/users/{id}/sessions/revoke` | always (#367) |
| `DELETE /api/admin/users/{id}/avatar` | always (#367) |
| `DELETE /api/admin/groups/{id}/members/{userId}` | always (#367) |
| `POST /api/admin/users` | `admin: true` |
| `DELETE /api/admin/users/{id}` | always |
| `POST /api/admin/users/{id}/reset-link` | always |
| `POST /api/admin/users/{id}/mfa/reset` | always |
| `PATCH /api/admin/settings/auth` | turning `mfaEnforced` off, `emailCodeLogin` on, opening `registration`, lowering `emailPolicy`, `signOutOthers: true`, a smaller `passwordMinLength`, a `passwordMaxAgeDays` turned off or made longer |
| `POST /api/admin/users/bulk` | always; see `admin-bulk.json` |
| `PUT` and `DELETE /api/admin/settings/smtp` | always (a new `publicUrl` also needs the stored mail password again) |
| `POST /api/admin/backup` | always |
| `DELETE /api/admin/packs/{type}/{packId}`, `DELETE /api/admin/dictionaries/{id}`, `DELETE /api/admin/schemes/{id}`, `DELETE /api/admin/sentences/{pack}` | always (#367, contract 149); the body is the proof alone; logged `pack_uninstalled` (`kind`, `packId`) |
| `DELETE /api/admin/languages/{code}` | always (#367); logged `language_removed` (`language`) |
| `POST /api/admin/storage/backups/prune`, `POST /api/admin/storage/orphans/remove` | always (#367); logged as before |
| `DELETE /api/admin/storage/users/{id}/ai-audio` | always (#367); logged `ai_audio_cleared` |
| `DELETE /api/admin/shared-decks/{id}` | always (#367); logged `shared_deck_removed`, also for one's own deck |
| `POST /api/admin/reports/{id}/actions` | `action: "suspend"` (#367), the proof beside `action` |
| `DELETE /api/ai/custom-providers/{id}` | always (#367); logged `ai_endpoint_removed` (`provider`: the endpoint's id) |
| `PUT /api/admin/ai/server`, `DELETE /api/admin/ai/server` | always (#342, contract 184); the proof beside `provider`, `key` and `model`; logged `settings_changed` (`field: "aiServerKey"`, `to`, `provider`) |
| `POST /api/admin/problem-reports/keys` | always (contract 259); the proof beside `name`; logged `problem_report_key_created` |

Changes that need no proof are audited too (#583): installing a pack (`pack_installed`, `kind` and `packId`, from an
upload, a staged upload or a fetched catalogue pack, for the administrator who confirmed it), a new data-only language
(`language_added`, `language`), creating and changing a shared AI endpoint (`ai_endpoint_created`,
`ai_endpoint_changed` with the changed members in `field`; `provider` is the endpoint's id, never its name or URL), the
speech switch (`settings_changed`, `field: "speech"`, `enabled`), a group admin removing a shared book from the group
(`group_book_removed`, the book's owner as the target, `groupId`, `bookId`) and adding or removing a group dictionary
(`group_dictionary_added`, `group_dictionary_removed`, `groupId`, `packId`, which for a Yomitan file is made from its title), and an AI budget (#342, `ai_budget_changed`, `scope`, `groupId` or the person as the target, `calls`, `tokens`). `server/internal/api/audit_sweep_test.go`
holds every write route declared admin or group-admin in the route table to a row, or to a reason it needs none (a
group admin's power inside a plain user route, such as removing a member's challenge, is not swept).

The proof is checked before the action: a missing or wrong proof leaves nothing changed (an unknown pack or language
is still `404` after the proof). The conditional rules are pinned as cases in `admin-reauth.json`; its `routes` lists
every always-re-authenticated route.

Bulk actions (#316, `admin-bulk.json`): `POST /api/admin/users/bulk/preview {scope}` counts what an action would
reach; `POST /api/admin/users/bulk` requires a password change at the next sign-in and/or signs people out (with
or without their access tokens) for every account (`{"all": true}`, "sign everyone out") or a selection
(`{"userIds": [...]}`) or the active members of a group (`{"groupId": n}`, #313). The acting administrator keeps the current session and is never
flagged.
`/api/admin/users`, `/api/admin/invites`, `/api/admin/settings/auth`, `/api/admin/audit` are used by the web
admin screens; an account's own settings use the routes above, `PUT /api/account/email`,
`GET /api/account/deletion-preview` and `DELETE /api/account` (self deletion: `{password, confirm}`; 409
`last_admin` for the last active administrator). Deleting an account removes its data in one transaction (the
exact list is on the wiki page `docs/wiki/Admin-users-and-registration.md`, "What deleting an account removes").

## Client rules
A sensitive action confirms in the confirm sheet (v0.11.0, #355) with the ways `reauth-offer.json` lists: the
password (+ an authenticator code, a recovery code when the second step is passkeys alone, or a code from
`POST /api/account/confirm/code` when the sign-in asks for an emailed code, #424), a passkey
confirmation, or a fresh sign-in at a linked provider where the route takes `providerConfirmation` (own-account
routes; administrator routes not yet, #367). One proof goes to the route in its own shape (`password` or
`currentPassword`).

Send `deviceName`; treat the token as opaque; on 401 drop the token (the web app: its session key, when it is still
the one the request sent) and show sign-in; on a 403 with a
restriction code show that screen; never retry a 429 or 503 automatically; never log tokens or passwords.


## Two-step sign-in and email codes (state machine)
credentials -> [mfa] -> [password change] -> [enrolment] -> full.
- `POST /api/auth/login` answers `mfa_required` (no token) when the account has an authenticator or
  the email method, or when the administrator requires two steps and the address is verified (then
  `methods` is `["email"]`). Answer with `POST /api/auth/login/mfa {challenge, method, code}`;
  `method` is `totp`, `recovery` (any case, spaces and dashes are ignored by the server) or `email`
  (ask for the mail first with `POST /api/auth/login/mfa/email`, 202 `{resendAfter: 60}`).
- Limits: 5 wrong codes per challenge (all methods together; resends do not reset them), challenge
  10 minutes, at most 3 mails per challenge 60 s apart, and per user 10 wrong codes / 15 min and 30 / day
  across fresh challenges (`429 rate_limited` with `Retry-After`). The steps are anonymous: bad
  codes are 401 (`code_invalid` + `attemptsLeft`, `challenge_expired`).
- Must-change-password comes after the second step: the second-step answer is
  `password_change_required` with a token. With two-step sign-in required and no verified address
  the login answer is `mfa_enrollment_required` WITH a token of a restricted session (`me.restriction`
  is `mfa_enrollment`); finish with `POST /api/account/mfa/totp/setup` + `confirm` or the email method.
- Sign in by emailed code (when `options.emailCodeLogin`): `POST /api/auth/email-login/start {login}`
  is always 202 with the same keys for any identifier; `verify {challenge, code}` answers like a login
  (`mfa_required` with `totp`/`recovery` for a user with an authenticator; `403 password_login_required`
  under enforcement without one). Resend = start again.
- Password reset by mail: `POST /api/auth/reset-request {login}` is always 202 `{}`;
  `409 mail_unavailable` when the server has no mail. Using a reset link for an account with two-step
  sign-in answers `mfa_required` (no session): sign in with the new password.
- `options.passwordReset` is true exactly when the server can send mail; `totpAvailable` is false
  without a usable `QINQIN_SECRET`; `mfaEnforced` is the effective switch.
- Email verification: `PUT /api/account/email` answers `verification`: `sent`, `unavailable` or
  `none`; `POST /api/account/email/verify {code}` (403 `code_invalid` / `challenge_expired`, `409
  email_taken` when another account proved the address first).
- **Email addresses belong to whoever proves them (#325).** Only verified addresses are unique (migration
  076). Registration and `PUT /api/account/email` never answer `email_taken`: an address another account
  uses is stored unverified on this one, exactly like a free address, so neither tells anyone whether an
  address has an account. The code goes to the mailbox; entering it is the moment the conflict is told
  (`409 email_taken`), to the owner of the mailbox. Reset links, sign-in codes and second-step codes only
  ever go to the account that verified the address. Administrators still see `409 email_taken` (an address
  they enter counts as verified). A client shows `email_taken` on the verify step as "this address is
  already in use on another account: use another address".
- **Changing a confirmed address (#378, `email-change.json`).** When the account's address is confirmed
  (verified), `PUT /api/account/email` with another address, or with `null`, does not replace it: after the
  usual re-authentication (password and the second step, a passkey confirmation, or a linked-account
  confirmation `providerConfirmation`) it starts a **pending change** and answers `200` with the unchanged
  `email`, `emailVerified: true`, `verification` (`sent`: a code went to the new address; `none` for a removal)
  and `emailChange`. The change applies only when **both** sides agree:
  - the **old address** consents: it gets a link `/email-change#t=<token>` (256-bit, only its SHA-256 stored,
    24 hours). The page posts `POST /api/auth/email-change/confirm {token}` (`200 {status: "confirmed"}` while
    the new address is still to be proven, `{status: "changed"}` when the change applied) or
    `POST /api/auth/email-change/cancel {token}` (`200 {status: "cancelled"}`). The link confirms once; it can
    still cancel until the change applies. Unknown, expired, replaced, cancelled or applied: `400
    token_invalid`. Both are public routes (no session), throttled per client like reset links. The token
    stays in the fragment, so it never reaches a server log or a mail scanner's request.
  - the **new address** is proven with the six-digit code mailed to it, entered in the session that asked
    (`POST /api/account/email/verify {code}`, the same challenge rules; answers `{emailVerified: true,
    emailChange}`; `409 email_taken` drops the change when another account proved the address first).
    `POST /api/account/email/resend` sends the pending address a new code. A removal needs no code.
  Until then the account keeps its old address for everything (reset links, sign-in and second-step codes).
  Completion stores the new address as verified (or removes it), drops pending reset links and mails the
  old address the "address changed" notice (for a removal the "address removed" notice, #447; neither carries a
  link or a code). A removal re-checks the email policy when it completes (#448): when an administrator made
  addresses required since it was asked for, it is not applied, the pending removal is cancelled and the link
  answers `422 email_required` ("the server now requires an address; the removal was cancelled"). `GET /api/account/email/change` answers `{emailChange: {newEmail,
  newConfirmed, oldConfirmed, createdAt, expiresAt} | null}` (`newEmail: null`: a removal); `DELETE` cancels
  the session's own change (`204`, also when there is none). One pending change per account: a new request
  replaces it (the old link stops working). It ends after 24 hours, and with every containment action
  (password change or reset, signing out, a two-step reset, disabling), when the address is set directly
  (an administrator, or saving the current address again) and with the account. **Without mail** a
  confirmed address does not change: `409 mail_unavailable` (an administrator can set it). At most three
  requests an hour per account (`429 rate_limited`). An unconfirmed or missing address still changes
  directly, as before. Audit actions (no address, no token): `email_change_requested` (`to`: an address or a
  removal), `email_change_new_confirmed`, `email_change_old_confirmed`, `email_changed` (`to`),
  `email_change_cancelled` (`reason`: `session`, `old_address`, `replaced`, `containment`, `address_set`,
  `taken`, `address_changed`, `policy`), `email_change_expired`.
- The client never computes TOTP and never stores a challenge beyond its screen.

## Passkeys (WebAuthn, #156; `passkeys.json`)

- **One relying party.** The RP ID is the host of the server's public address (`QINQIN_PUBLIC_URL`, else the public
  address of Admin → Email) and that address is the only accepted origin. It must be `https://` with a domain name,
  or `http://localhost[:port]`; otherwise `options.passkeys` is false and every ceremony answers 409
  `passkeys_unavailable` with `reason` (`no_public_url`, `not_https`, `ip_address`, `not_a_domain`). A ceremony
  started from another origin answers 409 `passkey_origin_mismatch` with the `origin` to open. No second origin, no
  `android:apk-key-hash:` origin, no related origins.
- **Ceremonies** are two calls: `begin` answers `{ceremony, publicKey, expiresAt}` (WebAuthn options JSON, binary
  values base64url without padding), `finish` takes `{ceremony, credential}` (the `PublicKeyCredential` as JSON,
  base64url). Five minutes, single use (409 `passkey_expired` otherwise). Register and confirm ceremonies belong to
  the session that began them, the second-step ceremony to its challenge.
- **Always user verification** (`userVerification: "required"`), discoverable credentials
  (`residentKey: "required"`), attestation `none`. A passkey therefore proves two factors.
- **Sign-in:** `POST /api/auth/passkey/begin {}` (its own per-client limit: 30, then one per 2 s; 429 `rate_limited`) and `/finish {ceremony, credential, deviceName?}` answer like a
  password sign-in that needed no second step (`ok` or `password_change_required` with a token); 401
  `passkey_invalid` for any refused assertion (signature, origin, RP ID, challenge, no UV, unknown or removed
  passkey, a counter that went back — the last is audited `passkey_clone_warning`), 403 `account_disabled`. The
  same options serve the browser's passkey autofill (`mediation: "conditional"`, a client choice).
- **Second step:** an account with a passkey is asked for a second step after its password: `mfa_required.methods`
  gains `passkey` (`["passkey", "recovery"]`, or `["totp", "passkey", "recovery"]` with an authenticator, plus
  `email` as before). Answer with `POST /api/auth/login/mfa/passkey/begin {challenge}` and
  `/finish {challenge, ceremony, credential}`; a refused assertion spends one of the challenge's five attempts (401
  `passkey_invalid` with `attemptsLeft`).
- **Own passkeys** (full session of a person; never an access token; own rows only, 404 otherwise):
  `GET /api/account/passkeys` → `{passkeys: [{id, name, createdAt, lastUsedAt, transports, backedUp}], available,
  max, rpId?, origin?, reason?}`. `POST /api/account/passkeys/register/begin {name, password, code?}` or
  `{name, passkeyConfirmation}` re-authenticates: the password plus the account's second step (an authenticator or
  recovery code; a recovery code when the account has only passkeys; a code from `POST /api/account/confirm/code`
  when the sign-in asks for an emailed code, else 403 `code_required`). `register/finish` answers 201
  `{passkey, recoveryCodes?}`: the account's FIRST second step issues ten recovery codes (shown once); 403
  `passkey_rejected`, 409 `passkey_exists`, `passkey_limit` (20), 422 `invalid_passkey_name` (1–64 characters).
  `PATCH /api/account/passkeys/{id} {name}` (204), `DELETE /api/account/passkeys/{id}` with the same
  re-authentication as registering (204; 409 `mfa_required` when two-step sign-in is required and it is the last
  second step). Removing the last passkey of an account without an authenticator also removes its recovery codes.
  The password always stays: passkeys never replace it (v0.10.0).
- **Confirmation:** `POST /api/account/passkeys/confirm/begin {}` and `/finish {ceremony, credential}` answer
  `{confirmation, expiresAt}`: single use, five minutes, this session only. It replaces the password (and code) as
  `passkeyConfirmation` on: passkey register/remove, `POST /api/account/tokens`, `POST /api/account/mfa/totp/setup` (a
  full session), `DELETE /api/account/mfa/totp`,
  `POST /api/account/mfa/recovery-codes` and `DELETE /api/account`. A spent, expired or foreign one is 403
  `confirmation_invalid`. Refused assertions here are 403 `passkey_rejected` and spend the re-authentication budget.
- **me and admin:** `me.mfa.passkeys` and `AdminUser.mfa.passkeys` count them; `recoveryCodesLeft` counts while the
  account has an authenticator or a passkey. The administrator's two-step reset removes every passkey (audit
  `mfa_reset` gains `passkeys`); the deletion preview counts `passkeys`.
- **Audit:** `passkey_added`, `passkey_renamed`, `passkey_removed` (detail `passkeyId`), `passkey_clone_warning`.
  Never a label, credential id, key or challenge.
- **Stored:** credential id, COSE public key, sign counter, transports, AAGUID, backup flags, attestation format, the
  label and dates, and a random 32-byte user handle per user. Deleted with the account; never in a personal export
  (security data, kept on a personal restore); in the server backup's database.

## Sign-in providers (OpenID Connect, #337; `oidc.json`)

- **Where.** Only with `QINQIN_PUBLIC_URL` (`https://` with a domain name, or `http://localhost`): the redirect URI is
  that address + `/api/auth/oidc/callback`, which the administrator registers at the provider. Without it
  `options.providers` is empty and the provider routes answer 409 `oidc_unavailable`.
- **The flow:** authorization code with PKCE (S256), `state` and `nonce`. Start (`POST /api/auth/oidc/{slug}/start
  {invite?, return?}`, its own per-client limit `oidc-start`: 20, then one per 3 s) answers `{url, binding,
  expiresAt}`; keep `binding` in `sessionStorage` and navigate to `url`. The callback answers 303 to `/login`, to
  `/settings?tab=account` (link, confirm) or to `qinqin://oidc` (`return: "app"`), with `#oidc=<handoff>` or
  `#oidc-error=<code>` in the fragment (`flow_expired`, `cancelled`, `provider_error`, `token_invalid`, `busy`).
  Clear the fragment, then `POST /api/auth/oidc/complete {handoff, binding, deviceName?}`. A flow lives 10 minutes, a
  handoff 2; each is used once; a wrong binding spends the handoff (409 `oidc_handoff_invalid`, never 401: a signed-in client keeps its session).
- **Checks** (server): discovery and keys over HTTPS only (http only for a loopback issuer), the discovered issuer
  equal to the configured one, `iss`, `aud` (and `azp` with several audiences), `exp`, the signature, the `nonce`; a
  confirmation also asks `prompt=login`, `max_age=0` and needs a fresh `auth_time`. No provider token is stored.
- **Sign-in:** an account is found only through a link (provider, subject); an email never finds one. Answers are
  those of `POST /api/auth/login`: `ok` with a token, `mfa_required` (qinqin's own second step; `email` is never a
  method after a provider), `mfa_enrollment_required`; 403 `password_login_required` when the account's only second
  step is email and it has a password. When the administrator trusts the provider's two-step sign-in (`trustMfa`),
  the sign-in is complete by itself. Refusals: 403 `oidc_not_linked`, 409 `provider_account_exists` (the provider
  vouches for an email verified on an account: nothing is made or linked; told only where this sign-in could
  otherwise make a new account, else 403 `oidc_not_linked`, contract 120), 403 `account_disabled`, `invite_invalid`,
  422 `email_required`.
- **New accounts** through a provider need the registration mode (`open`, or `invite` with `invite` given at start)
  AND the provider's `allowSignup`. They have no password (`me.hasPassword: false`, `needsCurrentPassword: false`),
  their email is stored unverified, the username comes from `preferred_username` (or the email), numbered when taken.
- **Linked accounts** (full session of a person; never an access token): `GET /api/account/oidc` → `{available,
  providers: [{slug, name}], links: [{id, providerId, slug, name, email, createdAt, lastUsedAt}], hasPassword,
  passkeys}`. `POST /api/account/oidc/{slug}/link {password, code?}` or `{passkeyConfirmation}` or
  `{providerConfirmation}` re-authenticates, then starts a flow (409 `oidc_already_linked`); its completion answers
  `{status: "linked", link}` or 409 `oidc_subject_taken`. `DELETE /api/account/oidc/links/{id}` with the same
  re-authentication (204; own links only, 404 otherwise; 409 `last_sign_in_method` when no password, passkey or other
  link would remain, checked first).
- **Provider confirmation:** `POST /api/account/oidc/{slug}/confirm {}` (403 `oidc_not_linked` for a provider the
  caller has not linked) starts a fresh sign-in; its completion answers `{status: "confirmed", confirmation,
  expiresAt}` (403 `oidc_wrong_account` for another provider account). `providerConfirmation` stands in for the
  password wherever `passkeyConfirmation` is taken, and for the code too only when the provider is trusted; it also
  sets the first password: `POST /api/account/password {newPassword, providerConfirmation, code?}` (403
  `password_not_set` without one). Single use, five minutes, this session; 403 `confirmation_invalid` otherwise.
- **Administration:** `GET /api/admin/oidc/providers` → `{providers: [{id, slug, name, issuer, clientId, secret
  (none|set|undecryptable), scopes, enabled, allowSignup, trustMfa, createdAt, updatedAt, links, onlyMethod}],
  available, secretsAvailable, callbackUrl?, reason?}`. `POST` (always re-authenticated) and `PUT
  /api/admin/oidc/providers/{id}` (re-authenticated as `admin-reauth.json` `oidcProvider` says) answer the list;
  the slug and the issuer never change; an enabled provider must be discoverable (422 `provider_discovery_failed`
  with `reason`); 422 `invalid_provider` with `field`, 409 `provider_slug_taken`, `secret_unavailable`.
  `DELETE` (re-authenticated) answers 204, or 409 `provider_has_links` with `links`. The client secret is sealed
  with `QINQIN_SECRET` and never returned.
- **Audit:** `oidc_provider_created`, `oidc_provider_updated`, `oidc_provider_deleted`, `oidc_linked`,
  `oidc_unlinked`, `oidc_user_created`, `oidc_sign_in`, detail `provider` (the slug). Never a subject, email or token.
  An account made through a provider's group rules (#379) also logs `group_member_added` (`groupId`, `provider`) and
  `admin_granted` (`provider`), the new account as actor and target.
- **Group claims and the approval queue (#379):** `groupsClaim` and `groupRules` on each provider (an allow-list of
  exact values, each giving a group or the admin role when an account is made through the provider); in the approval
  mode a provider sign-up waits in the registration queue (`registrations.json`) and `complete` answers 403
  `account_pending`. See `oidc.json`.
- **Stored:** the provider settings and group rules (server data, in the server backup) and the links (provider, subject, the email
  shown at linking, dates; deleted with the account, counted as `linkedAccounts` in the deletion preview, never in a
  personal export).

## Second-wave rules
- `mfa_required.methods` lists exactly what may be answered; `email` appears only after a password sign-in. After a
  reset link or an emailed sign-in code it is absent and `/login/mfa/email` answers 409 `method_unavailable`.
- `POST /api/auth/reset` may answer `{"status":"password_changed"}` (no token): the account's second step is email, so
  sign in with the new password.
- `POST /api/account/mfa/email {enabled:true}` in an enrolment session answers 202 `{confirm:true}` and mails a code;
  `POST /api/account/mfa/email/confirm {code}` finishes it (and only then ends the restriction).
- `POST /api/auth/login` may answer 503 `mail_outage` (second step by email while mail is down): retry later.
- `PUT /api/account/email` from a full session asks for the second step like the other own sensitive changes:
  `code` (authenticator or recovery code) for accounts with an authenticator, a recovery code for accounts whose
  second step is a passkey, the code from `POST /api/account/confirm/code` for accounts whose second step is an emailed
  code (contract 173), or `passkeyConfirmation` instead of password and code (contract 120).

## Changelog

- **#168 (pre-Android hardening):** every error answer of every route is `{"error", "message"}` with a code from
  `errors.json`, `Content-Type: application/json` and `X-Content-Type-Options: nosniff`; no route answers text
  any more. Status codes are unchanged, with one correction: a pack import that fails for a reason other than
  the pack is 500 `internal` (was 400 with a text). New codes: `conflict`, `method_not_allowed` (a known path
  with another method), `range_not_satisfiable`, `precondition_failed`, `not_implemented`,
  `workspace_not_found` (every workspace 404 that answered text; sync and token creation keep `not_found`),
  `workspace_exists`, `last_workspace`, `language_unknown`, `language_built_in`, `language_in_use`,
  `pack_invalid`, `pack_type_unsupported`, `pack_language_required`, `pack_staged`, `pack_import_running`, `import_busy`, `book_exists`,
  `bookmark_limit`, `highlight_limit`, `highlight_overlap` (with `existingId`), `epub_unreadable`,
  `language_mismatch` (with `workspaceLanguage`, `bookLanguage`), `source_unavailable`,
  `source_language_unavailable`, `licence_mismatch` (installing a staged pack with another
  licence than the review showed), and the existing time-zone codes `unknown_time_zone` and
  `too_many_changes` joined the catalogue. `language_in_use` carries `usage` counts. A handler panic answers 500
  `internal` in the same shape. `invalid_language` now also covers a malformed workspace or admin
  language code. `bad_request` (400) and `invalid_request` (422) are the generic codes of a malformed and an
  out-of-range request. An unknown API path is 404 `not_found`. Existing codes, the access-token refusals and
  the administrator re-authentication answers are unchanged. Server checks: `api/errors_static_test.go` (no
  other writer, every literal code catalogued with its status), `api/errors_walk_test.go` (every route as
  anonymous, user and admin with bad bodies, ids and queries answers this shape).

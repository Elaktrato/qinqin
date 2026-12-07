# #377 follow-up — the move to the cookie survives a lost answer (2026-12-07)

Branch `fix/377-cookie-move-race` from `develop` (1c76354aa). Unreleased (v0.11.0).

## The bug

`POST /api/auth/session/cookie` (`handleSessionCookie`, `server/internal/api/sessioncookie.go`) moves a legacy bearer
session to the cookie through `auth.RotateSession`, which replaces the token in place: the old bearer dies in the same
statement. When the answer is lost after the server committed (a reload, the app closed, a dropped connection), the web
app (`#moveToCookie` in `apps/web/src/lib/auth/auth.svelte.ts`) keeps the legacy bearer "for now", but that bearer is
already dead and the new key never arrived: the next request is a 401 and the user is signed out. The Android emulator
suite hit it: its sign-in sets `qinqin.token`, reloads, and reloads again while the move is in flight (log: `session:
the move to the cookie waits TypeError: Failed to fetch`, then /login without a token and a 401 from the API probe).

## Ruling: "retire on first use" (owner, 2026-12-07)

- The move keeps the session row (lifetime, level, device, forced-change watermark stay). The fresh token becomes the
  row's token; the old token's hash is kept on the row as its **pending old token**.
- A bearer request with the pending old token authenticates as that session (same idle and absolute limits, same
  disabled-user rule). Only as a bearer: a cookie and key that join to the old token are nothing.
- The first request authenticated by the new cookie clears the pending old token; from then on the old bearer is a 401.
  No time window.
- A repeated move with the pending old token (the first answer was lost) rotates again: a fresh token replaces the one
  that was never delivered (it dies), the pending old token stays, the cookie is set and the new key answered. So a
  retry always ends with exactly one live cookie token. A move with the old bearer after it was retired is a 401, as
  before.
- Only hashes are stored, exactly as `sessions.token_hash` (SHA-256 hex, `hashToken`); lookups are by hash in SQL as
  for the token itself (the existing session code has no in-process compare to make constant-time).

## Schema

Migration `119_session_old_token.sql`:

- `sessions.old_token_hash TEXT` (NULL: none pending), SHA-256 of the token the move replaced.
- `idx_sessions_old_token`: a unique index on `old_token_hash` where it is not NULL (the bearer lookup, and no two
  rows can claim one token).

Classified `Hashed` in `server/internal/atrest/inventory.go`. The schema wiki page regenerated with
`server/tools/schemadoc`.

## Code

- `auth.RotateSession(ctx, db, id, presented)`: one `UPDATE ... RETURNING` that matches either the row's token with
  nothing pending (sets `token_hash = fresh, old_token_hash = presented`) or the row's pending old token (sets
  `token_hash = fresh`, keeps `old_token_hash`). `ErrSessionGone` otherwise.
- `auth.Authenticate`: a bearer token matches `token_hash` or `old_token_hash`; a cookie token only `token_hash`. A
  cookie request on a row with a pending old token clears it (`UPDATE ... WHERE id = ? AND token_hash = ?`). A failed
  clear is logged and the request goes on: the next cookie request clears it (a pack import may hold the write lock
  for minutes, and failing every cookie request meanwhile would be worse than one more request with the old bearer
  alive; the session's own end still ends it).
- `SessionAlive` and `LiveSession` (the cookie gate) keep reading `token_hash` only: they answer for cookie tokens.
- Client: no change. After a network failure `#moveToCookie` keeps the bearer, which now still works (pending old
  token), and the next start moves again with it. A vitest pins that sequence.

## Every path that ends a session

The pending old token lives on the session row, so each path that deletes the row ends it with no extra code:

| Path | Code |
|---|---|
| Sign-out | `RevokeSession` (`handleLogout`) |
| Revoke one session (Settings → Sessions) | `RevokeSessionAudited` |
| Sign out others / everywhere | `RevokeOthersAudited` → `revokeCredentials` → `revokeSessionsOnly` |
| Password change (revoking others or forced), reset, recovery, MFA reset, disable, admin bulk sign-out | `revokeCredentials` / `revokeSessionsOnly` (`password.go`, `resets.go`, `recover.go`, `mfa.go`, `users.go`, `bulk.go`) |
| Admin: sign out everyone | `RevokeAllExcept` |
| Account deletion | `auth/delete.go` (`DELETE FROM sessions WHERE user_id`) |
| Idle 90 days, absolute 365 days | `Authenticate`'s `WHERE` (the same row limits apply to the old token); the janitor deletes the row |
| Disabled account | `Authenticate`'s `users.disabled_at IS NULL` |
| Personal restore (other devices) | `backup/restore.go` deletes the user's other rows |

Paths that keep a session alive but are credential events also retire pending old tokens, so a copied legacy token
cannot outlive them:

- `revokeSessionsOnly` (every containment and "sign out others") clears the pending old token of the session it
  spares, and so does `RevokeAllExcept`.
- A password change that keeps the other sessions (`ChangePassword` without `revokeOthers`) clears every pending old
  token of the user.

Cost: a client still on the old bearer (its move answer was lost and it has not restarted yet) that changes the
password or signs out others is signed out at its next request. That window is one page life.

Not changed: the personal restore keeps the restoring session's pending old token (a restore is not a credential
event, and the session is the same device).

## Contract

`docs/contracts/auth/session-cookie.json` (`move`) and `auth/README.md` describe the old token "stops working" and a
second move as 401. Both change: **contract 156** (`version.go`, `version/version.json`, CHANGELOG, the release notes'
contract line). `gen-api-docs --check` after.

## Tests

Red first:

- `internal/auth`: the old bearer authenticates after the rotation, a cookie context with the old token does not, and
  `SessionAlive`/`LiveSession` still name only the fresh token; a second rotation with the old token succeeds and the
  first fresh token is dead; the first cookie request clears the old token, after which the old bearer is nil and
  cannot rotate; every session-ending path above (sign-out, revoke one, revoke others from the session, password
  change with and without revoking others, admin sign-out of everyone, account deletion, idle expiry) ends it.
- `internal/api`: a move whose answer is lost keeps the old bearer (`me` 200); a second move 200 with a new cookie, the
  first cookie 401, the old bearer 200 until the new cookie's first request, then 401 and a third move 401; logout,
  session revocation and password change while one is pending make the old bearer 401.
  `TestBearerSessionMovesToTheCookie` follows the ruling (the old bearer works until the cookie's first use; the second
  move succeeds).
- Web: `authCookie.test.ts` "a move whose answer is lost keeps the bearer, and the next start moves it".
- Unchanged and green: `TestAuthorizationMatrix`, the route walk, the cookie gate tests, the containment tests.

## Execution record

- Red first: `internal/auth` (old bearer nil after the move, a repeated rotation `ErrSessionGone`, every ending path's
  precondition), `internal/api` (`TestLostMoveAnswerKeepsTheBearer`, `TestPendingOldTokenEndsWithTheSession`,
  `TestBearerSessionMovesToTheCookie`: the old bearer 401 right after the move). Not red: the first-cookie retirement
  (true before, since the old token died at once) and the web pin (the client already kept the bearer and moved again).
- The existing `TestRotateSessionKeepsTheRowAndKillsTheOldToken` (now `...RetiresTheOldToken`) and
  `TestBearerSessionMovesToTheCookie` follow the ruling: the old-bearer 401 and the second-move 401 are asserted after
  the cookie's first request instead of right after the move.
- Migration 119, contract 156; `Admin-secrets.md` lists the new hashed column (the at-rest inventory test requires it).

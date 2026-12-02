# Maintenance mode (#340)

Plan: `docs/superpowers/plans/2026-12-02-340-maintenance.md`. Before an update or a restore an administrator puts the
server into a read-only state, so nothing is lost or half-written.

Fixtures:

- `maintenance.json` — the public status (on, off), the refusal every write gets, the admin answers, the limits,
  the audit actions and the environment values (Go: `server/internal/api/maintenance_contract_test.go`; web:
  `apps/web/src/lib/maintenance/state.test.ts`).
- `routes.json` — GENERATED: the class of every route (Go: `server/internal/api/maintenance_test.go`, which fails on
  a route without a class).

## Switching it

| Where | How |
| --- | --- |
| Settings → Admin → Maintenance | `PUT /api/admin/maintenance {active, message, until}` (admin, no access token) |
| Command line, also with the web down | `qinqin maintenance on [--message <text>] [--until <RFC 3339> \| --for <duration>]`, `off`, `status` |
| Environment | `QINQIN_MAINTENANCE=on` (with `QINQIN_MAINTENANCE_MESSAGE`) forces it on from the start; any value other than on/1/true/off/0/false/empty stops the start |

- `message`: plain text, trimmed, CRLF folded to LF, no other control characters, at most **500 characters**. It is
  **public**: everyone sees it, also on the sign-in page. Shown as text, never HTML.
- `until`: the expected end (RFC 3339), optional, in the future and at most 30 days ahead. **Information only:
  maintenance never ends by itself.**
- Turning it off clears the message and the end. With `QINQIN_MAINTENANCE` set it cannot be turned off from the web
  (409 `maintenance_forced`) or the command line in the same environment.
- Every change is audited in the same transaction: `maintenance_started`, `maintenance_updated` (message or end
  changed while on), `maintenance_ended`; actor the administrator, or `cli`. Setting what is already set writes
  nothing.

## What the server does while it is on

Every route has one class (`routes.json`):

| Class | During maintenance |
| --- | --- |
| `read` | works: every GET, and a few POSTs that only compute an answer (segmentation, eligibility, look-ups) |
| `write` | **503 `maintenance`** before the handler runs, for everyone, administrators included |
| `allow` | works: ending maintenance, signing out, revoking one's sessions and access tokens (and an admin revoking a user's sessions), the passkey confirmation of an admin action, the update routes, server and off-site backups and the restore test, the health repairs, the storage rescan, blocking someone, reporting harm and a server administrator's moderation action (#329) |
| `sign-in` | the password and passkey sign-in steps: an administrator gets a session; anyone else gets 503 `maintenance` once the password (or passkey) is right — no session, no second-step challenge, no mail. A wrong password stays 401 `bad_credentials` |

Sign-in by emailed code, registration, password reset and invites are `write`.

The refusal: status 503, `Cache-Control: no-store`, `Retry-After` = whole seconds (rounded up) to `until` when it is
set and ahead (absent otherwise), body `{error: "maintenance", message, maintenance: {active, message, until}}`.
Nothing of the request was stored.

Writes that passed the gate before maintenance began finish; `writesInFlight` in the admin answer counts them.

Background jobs: the study reminders, the announcement mails (#320) and the data package builds pause and resume by themselves afterwards; the
scheduled off-site backups, the mail queue and the search index keep running.

## Routes

- `GET /api/maintenance` (public, no token, never cached by the service worker): `{active, message, until}`.
- `GET /api/admin/maintenance` (admin): adds `since`, `forced` and `writesInFlight`.
- `PUT /api/admin/maintenance` (admin): the switch; answers like the GET.

## What a client does

- A 503 `maintenance` is **transient**: keep what was queued (the review outbox, the lookup buffer) and send it
  after maintenance. Never drop it, never show it as a failure of the data.
- Show a banner with the message and the expected end while the status says `active`; read the status at start,
  every minute while on, every five minutes while off, and when the app comes back to the front or online.
- When maintenance ends, send what waited at once.
- The server is the authority: a client may disable write controls, but must handle the refusal anywhere.

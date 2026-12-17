# Applying an update from Settings (#153, #155)

Plan: `docs/superpowers/plans/2026-12-01-153-155-updates.md`. The release check itself (installed version, the
newest release, its notes) is [`version/`](../version/README.md) (#154).

Fixture: `apply.json` — the provider kinds, problems, blocked reasons, failure kinds, attempt states, what an attempt did with maintenance mode (#380), image
pinning, the image parse, the host agent's tag, the limits, the answer of `GET /api/admin/update/apply`, the 202 of
the apply, and the host agent's files (Go: `update/contract_test.go`, `api/handlers_update_apply_test.go`; web:
`lib/admin/updateApplyView.test.ts`).

## The provider

A running container cannot replace its own image: something outside it pulls the new image and recreates the
container. qinqin never holds the Docker socket. The administrator picks a provider **in the environment** (or in
files), never in the app:

| `QINQIN_UPDATE_PROVIDER` | On Update | Needs |
| --- | --- | --- |
| empty or `manual` (default) | nothing; the page shows the steps | — |
| `portainer` | `POST` to the stack webhook | `QINQIN_UPDATE_URL` or `QINQIN_UPDATE_URL_FILE` |
| `watchtower` | a request to `<url>/v1/update?image=<repository>` with `Authorization: Bearer <token>` | `QINQIN_UPDATE_URL`(`_FILE`), `QINQIN_UPDATE_PROVIDER_TOKEN`(`_FILE`) |
| `agent` | writes `request.json` into the agent directory | `QINQIN_UPDATE_AGENT_DIR` (default `<data>/updates`) |

A value and its `_FILE` form together are `ambiguous_secret`. A `_FILE` is read once at start, at most 4 KiB,
trimmed. A provider that is set but unusable has a `problem` (`apply.json` `problems`) and the server starts anyway.

**Secrets.** The URL (a Portainer webhook URL holds its token) and the token never leave the server: no answer, no
log line, no audit record, no error text holds them. An administrator sees `provider: {kind, configured,
problem?, allowPrivate}`.

**Outbound rules.** `https://` always; `http://` only with `QINQIN_UPDATE_ALLOW_PRIVATE=1` and only to a private
address (checked on the address actually dialled). Loopback, RFC 1918, CGNAT and ULA addresses need
`QINQIN_UPDATE_ALLOW_PRIVATE=1`; link-local, metadata, unspecified and multicast addresses are never reachable. No
proxy from the environment, no redirect (a 3xx is `rejected`), at most 64 KiB read, 10 minutes for the whole call. A call that runs out those 10 minutes without an answer is no refusal (the provider may
still be pulling): the attempt counts as `sent` and settles like any other (`completed`, or `timed_out` and held).

## The image

compose passes `QINQIN_IMAGE` into the container. `image: {ref, repo, tag, pinning}`; `pinning` is `moving`
(`latest` or no tag), `release` (a `v*` tag), `other` (a `sha-*` tag, a digest, another tag) or `unknown`
(not passed in, or not an image reference). Portainer and Watchtower redeploy the tag the stack names, so they
are refused for a `release` or `other` tag (`image_pinned`). The host agent is asked for `latest` when the tag is
moving and for `v<target>` otherwise (`agentTags`).

## Routes

All four: administrators only (anonymous 401 `unauthorized`, a signed-in non-admin 403 `forbidden`), never an
access token (403 `token_not_allowed`), `Cache-Control: no-store`, never cached by the service worker.

| Route | Access | Answer |
| --- | --- | --- |
| `GET /api/admin/update/apply` | admin-signed-in | `apply.json` `answer` |
| `POST /api/admin/update/apply` | admin-signed-in, re-authentication | 202 `applied` |
| `POST /api/admin/update/provider/test` | admin-signed-in | `{ok: true}` or `{ok: false, reason}` (a failure kind) |
| `POST /api/admin/update/seed` | admin-signed-in | 202 `{seed}` |

### `GET /api/admin/update/apply`

`installed` (this server's version), `target` (`{version, tag}` of the newest release the release check knows, or
`null`; this route never contacts GitHub), `blocked` (`""` or why an update cannot be applied now, in the order the
apply checks: `no_provider`, `provider_misconfigured`, `check_disabled`, `no_update`, `image_pinned`,
`update_running`), `backup` (`{lastAt, ageSeconds, fresh, maxAgeSeconds}`: the newest server backup that held the
database, from the audit log), `running` (the attempt under way, or `null`), `agent` (the host agent's status for
the newest attempt, only when its nonce matches), `attempts` (the newest 10, newest first), `seed`, `waitSeconds`.

Every read first **settles** the attempts still under way against the running version: newer → `completed`
(`resultVersion`), older → `older`, the same after 10 minutes → `timed_out`. A version that is not a semantic
version but differs counts as `completed`. The server settles them at start too.

### `POST /api/admin/update/apply`

Body `{target, confirm, currentPassword, code?, skipBackup?}`. The checks, in order:

1. `confirm: true`, else 422 `confirm_required`.
2. 409 `update_unavailable` with `reason`: `no_provider`, `provider_misconfigured`, `check_disabled` (the release
   check is off: the server would not know which version to expect), `no_update`, `image_pinned`, `target_changed`
   (`target` is not the newest release's version).
3. 409 `update_running` while an attempt is under way (within 10 minutes) or a provider call is running.
4. The backup gate: the newest server backup with the database at most 1 hour old, else 409 `backup_required`
   with `backup`; `skipBackup: true` passes it, and the attempt and its audit record say so.
5. Re-authentication: the administrator's password, and a code when they have an authenticator
   (`auth/admin-reauth.json`; `password_required`, `wrong_password`, `code_invalid`).
6. At most 3 applies an hour for the server (429 `rate_limited`).

Then the attempt is logged (`requested`, audited `update_requested` with `{provider, to, backupSkipped}`) and the
provider is called. An answer within 10 seconds decides: 2xx → `sent`, 202 `{attempt, waitSeconds}`; otherwise
502 `provider_failed` with `reason` (`failures`) and `attemptId`, the attempt `rejected` (audited `update_failed`
`{reason}`). No answer within 10 seconds counts as `sent` (Watchtower answers after its pull); a later refusal is
still recorded, unless this server is shutting down meanwhile (the update itself stops it).

**Maintenance (#380).** Right after the attempt is logged, maintenance mode goes on (`maintenance_started` by the
administrator) with the message `Updating to version <target>. Changes are paused for a few minutes.` and an
expected end `waitSeconds` ahead, and the apply waits up to 15 seconds for the writes in flight before it calls the
provider. The attempt's `maintenance` is then `on`. Maintenance that was already on (the administrator's, or forced
by `QINQIN_MAINTENANCE`) is left alone: `maintenance` stays `""`. Once the attempt settles, maintenance the update
switched on ends (`maintenance_ended` by `update`; `maintenance: "ended"`) when the attempt is `completed` (the new
version settles it as it starts) or `rejected`; when it is `timed_out` or `older` it stays on with the message `An
update did not finish. …` and no expected end (`maintenance: "held"`) until an administrator ends it, or the target comes up late after all:
the next attempt also takes a held maintenance over (its message becomes the new start message; the failed attempt
stays `held` until the retry completes, then becomes `ended`; a refused retry holds it again and is `held` too; an attempt that finds maintenance off, because an administrator
ended it, marks the earlier `held` attempts `ended`). Once no attempt is `on`, a settle brings `held` attempts in step:
`ended` when an administrator ended maintenance, `""` when they changed its message; a completed attempt that
ends maintenance marks every `held` attempt `ended`, and a late arrival is found past a refused retry; and when the newest attempt is `timed_out` and held and a newer version starts, it becomes `completed` and its held
maintenance ends as above (unless an administrator made it theirs). The two messages an update writes are fixed English (`Updating to
version X. Changes are paused for a few minutes.` and `An update did not finish. …`); the web shows them in the
interface's language. Maintenance an
administrator already ended stays off (`ended`). Maintenance an administrator switched on again, or whose message they
changed, during the update is theirs and is left as it is (`maintenance` back to `""`). While `QINQIN_MAINTENANCE`
forces maintenance, a completed update cannot end it: the attempt stays `on` and a later start without the variable
ends it. The attempts settle as the new version starts, whenever the update page is read, and by
themselves a minute after the wait, so a failed update's held message shows without anyone opening the page.

### After the 202

The client polls `GET /api/version` with the admin's session (only a signed-in answer names the version; one without
counts as not back yet) for up to `waitSeconds`; once a different version answers it reloads
the page, which shows the settled attempt (`update_completed {to}` or `update_failed {reason}` in the audit log).
Sessions are in the database and survive the restart; reviews made while the server is away wait in the app's
offline queue. Migrations are one-way: the way back is the pre-update backup with the previous image tag; there is
no rollback button.

### The provider test

Asks the provider for nothing: a TCP connection (and a TLS handshake for `https`) to the provider's host under the
outbound rules, or a probe file written and removed in the agent directory. 409 `update_unavailable` without a
usable provider. 3 tests at once per administrator, then one per 20 seconds.

### The seed after an update

`seed: {available, due, running, lastRunAt, lastCount, failed}`. `due` lists the installed bundled packs (never
the demo packs, never packs that are not installed) whose stored copy differs from the image's: another version,
other licence, attribution or notice, or licence texts never stored. `POST /api/admin/update/seed` reimports exactly
those in the background through the running package builder (202; 409 `nothing_to_seed`, 409 `seed_running`),
audited `packs_reseeded` with `{count}` (and `reason: "failed"` when it stopped). `available` is false when the
server has no seed roots.

## The attempt log

Table `update_attempts` (migrations 072, 125): `apply.json` `answer.attempts` shows a row as an administrator sees it.
`actor` is the username, `""` once that administrator was deleted. The newest 50 rows are kept. Not in a personal
export; kept on a personal restore; in a server backup with the database. No URL, token or other secret is stored.

## The host agent

`deploy/host-agent/` holds a systemd path unit, its service, the script and an example configuration. The server
writes `request.json` (`agentRequest`: `{version: 1, id, nonce, tag, requestedAt}`) atomically into the agent
directory. The script accepts only a tag matching `^v[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.]+)?$` or `latest`, takes the
image repository from its own configuration (never from the request), refuses a nonce it has seen, sets
`QINQIN_IMAGE` in the compose `.env`, runs `docker compose pull` and `up -d` for the qinqin service, and writes
`status.json` (`agentStatus`: `{nonce, state: running|done|failed, at, message?}`). The server shows a status only
for the newest attempt's nonce, its message capped at 200 characters without control characters.

## The release check

Since this contract the check is **off** on a fresh instance, and the upgrade switches it off unless an
administrator had switched it on themselves (an audit record `settings_changed {field: "update_check", to: true}`).
It contacts GitHub only while it is on.

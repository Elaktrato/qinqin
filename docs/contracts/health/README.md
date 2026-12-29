# Health checks (`qinqin doctor`, Settings → Admin → Health)

Issue #309. What is wrong with an instance and how to fix it: the database, the installed packs, the data packages, the
search index, the settings, the storage and the seed state. One set of checks
(`server/internal/doctor`) serves the command line and the admin page. Fixture: `report.json`.

## A report

```jsonc
{"mode": "full" | "quick", "startedAt": "<RFC 3339>", "durationMs": 840,
 "summary": {"ok": 18, "warning": 2, "problem": 1},
 "findings": [{"check": "packages.files", "code": "damaged", "level": "problem",
               "params": {"package": "lexicon.zh", "detail": "..."},
               "message": "The file of data package lexicon.zh is damaged (...); clients refuse it.",
               "fix": {"command": "", "settings": "", "repair": "rebuildPackages", "docs": ""}}]}
```

- `findings` are in check order (`report.json` `checks`). A check that found nothing gives one finding with level `ok`;
  otherwise one finding per thing it found, at most 20, then a finding with code `more` and `params.count`. A check
  that could not run gives code `error` (problem) with `params.error`.
- `code` is the check's stable outcome; `report.json` lists every code of every check with its level. A client words
  a finding from `check`, `code` and `params`; `message` is the server's English line (the command line's text) and
  the fallback for a code the client does not know.
- `params` holds numbers and short names (pack ids, package ids, table names, an SQLite or verification message): never
  a secret, a file's content or anything a user wrote.
- `fix` is `null`, or names how to fix it: `command` (run on the server, e.g. `qinqin seed`), `settings` (an Admin
  section: `email`, `backup`, `storage`, `health`), `repair` (one of the safe repairs below), `docs` (a page of the
  project wiki with its anchor, e.g. `Admin-hardening#post-quantum-key-exchange-at-the-proxy`: a client links
  `https://github.com/Elaktrato/qinqin/wiki/<docs>`; #449). Any may be `""`; a client that does not know `docs`
  ignores it.
- `summary` counts the findings by level (`more` findings count once).

## Modes

- `full` (the command line): `PRAGMA integrity_check`, every pack blob and package file hashed (the four verification
  steps of `../packages/README.md`), the seed roots' files against `UPSTREAM.sha256`.
- `quick` (the web): `PRAGMA quick_check`, sizes only, the pins `skipped`.

## The checks

| Check | What it reads |
| --- | --- |
| `database.integrity` | SQLite's `integrity_check` (full) or `quick_check` (quick) |
| `database.foreignKeys` | `PRAGMA foreign_key_check`, per table and parent; never repaired (foreign keys are declarative) |
| `database.migrations` | the applied migrations against the binary's: `pending` (start the server), `newer` (a newer qinqin wrote it) |
| `database.wal` | the size of `qinqin.db-wal` (warning above 256 MiB; repair `checkpoint`) |
| `packs.manifest` | the packs in the seed roots and the folders of uploaded packs: the manifest loads; the stored terms match it |
| `packs.licence` | the licence files of each installed pack are stored |
| `packs.files` | the audio clips and font slices of the live packs: present, of their size, (full) of their SHA-256 |
| `packs.orphans` | live rows of pack content whose pack is not installed (`../storage/`'s content tables) |
| `packages.state` | every planned data package is built, current format, up to date (the registry's reconcile rule) |
| `packages.files` | each ready package file passes the verification steps (full) or has its size (quick) |
| `search.index` | journal entries and own sentences that are neither indexed nor queued; FTS5's `integrity-check` (`params.ftsChecked` is false on a read-only database) |
| `settings.secret` | `QINQIN_SECRET` (and `_PREVIOUS`) parse; the sealed rows by fingerprint: `unsealable` (no secret opens them), `rotationPending` |
| `settings.mail` | the saved SMTP settings pass the save validation |
| `settings.push` | the web push key's fingerprint |
| `settings.publicUrl` | the public URL (`QINQIN_PUBLIC_URL`, else the public URL of the email settings, #578) is set; `fix.docs` `Admin-environment-variables` when it is missing or a mismatch comes from the variable, `fix.settings` `email` for a mismatch with the email settings' URL; from the web, the request's origin (after a trusted proxy's forwarded headers) is it |
| `settings.proxy` | from the web: forwarded headers from a peer outside `QINQIN_TRUSTED_PROXIES`; the command line says `cliOnly` |
| `settings.postQuantum` | a TLS handshake with the public address (`QINQIN_PUBLIC_URL`, else the public URL of the email settings) with the server's own client settings (TLS 1.2 or 1.3, X25519MLKEM768 offered first) through the network guard unchanged (no private targets), nothing sent after it (#449): `ok` (TLS 1.3 with an ML-KEM hybrid), `classical` (TLS 1.3, a classical group), `oldTls` (below TLS 1.3), `noPublicUrl` and `plainHttp` (not checked), `privateAddress` (not checked, nothing dialled: the host is, or resolves only to, a loopback, private, link-local or other address the guard refuses), `unreachable` (a warning: the handshake failed; `params.reason`: `blocked`, `dns`, `refused`, `timeout`, `certificate` or `handshake`). `params`: `host`, `version` (`TLS 1.3`), `group` (`X25519MLKEM768`, `none` without an ECDHE exchange). `classical` and `oldTls` have `fix.docs` |
| `storage.disk` | free space of the data volume: warning below 10 % or 2 GiB, problem below 2 % or 500 MiB |
| `storage.orphans` | folders of users who no longer exist (`orphans`); books and journal photos of live users that no row points to, older than an hour (`strays`, #317) |
| `storage.backup` | the last `server_backup_created` audit row: `none`, `old` (over 7 days); `qinqin backup` is not recorded |
| `seed.missing` | bundled packs (demo packs excepted) not installed or at another version; an unfinished first-start seed |
| `seed.pins` | the seed roots' `UPSTREAM.sha256` (full mode only) |

## Repairs

`checkpoint` (`PRAGMA wal_checkpoint(TRUNCATE)`), `rebuildPackages` (damaged package files are removed, every stale
package is built again), `reindexSearch` (the search index is rebuilt from the content). None deletes user data. Each
is logged and audited as `health_repair` with `detail.scope` = the repair and `detail.count`.

## Routes (administrators: anonymous 401, others 403 `forbidden`; never an access token; never cached offline)

- `GET /api/admin/health` → 200 `{"report": <quick report>, "repairing": ["reindexSearch"], "pending": []}`: the
  checks run now (one run at a time on the server; a cancelled request ends its run), with the request's view; `repairing` lists the repairs still
  running. `?fast=1` leaves out the slow checks (`report.json` `slowChecks`: `database.integrity`,
  `database.foreignKeys`, `packs.orphans`, which read the whole database) and names them in `pending`; its report and
  summary hold only the checks that ran, it does not wait for a full run, and the dashboard does not reuse its
  counts. A page shows it at once and asks again without `fast` for the rest.
  Without `fast`, the slow checks' findings of a full run of the last 24 hours are shown again in the report (in their
  place in check order, counted in `summary`) instead of reading the whole database once more, unless a repair ran or
  a pack changed since (the package builder's kicks) or the builder is busy; `?fresh=1` always runs them.
  `slowCheckedAt` (RFC 3339, UTC) is when they ran, `""` in a fast answer. A running server also refreshes them in the
  background (it looks every hour and runs them when they would expire within two hours; not while the package builder
  works or in maintenance mode). A page says how old they are and offers a
  fresh run (contract 329).
- `POST /api/admin/health/repair` `{"repair": "<repair>"}` → 200 `{"repair", "count", "running": false}` (checkpoint,
  at once) or 202 `{"repair", "count": 0, "running": true}` (the others, in the background); 400 `bad_request` for
  another value; 409 `repair_running` while the same repair runs.

## Command line

`qinqin doctor [--data <dir>] [--packs <roots>] [--json] [--quick] [--fix] [--remove-orphans]`: the full checks (or
`--quick`), text or `--json` (a report as above). Exit code 0 without a problem, 1 with one (after `--fix`, the
report after the repairs), 2 on a usage error. The database is never migrated; `--fix` and `--remove-orphans` write
only when its migrations are the binary's. `--remove-orphans` removes the folders of users who no longer exist (audited
`health_orphans_removed`): the only file removal, and only on that flag. It may run beside the server.

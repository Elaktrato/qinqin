# #233 — admin: scheduled off-site backups (S3-compatible storage, WebDAV, a local path) (2026-12-01)

Issue #233 (milestone v0.10.0). Owner decisions (2026-11-27): S3-compatible storage first, then WebDAV and a local path;
keep the last 7 daily backups by default; every backup encrypted with a passphrase the admin keeps (a well-known,
licensed library such as age). The milestone now carries the former v0.11.0 security issues: where in doubt, the more
secure option. Branch `feature/v0100-233-offsite-backups` from `feature/v0.10.0` at 87b82c27. **Contract 75, migration
071** (the orchestrator renumbers on merge).

## Inputs read

- The issue and its one comment (owner decisions above). The issue body also asks for: credentials sealed with
  `QINQIN_SECRET` like the SMTP password; status with last success and failure in Settings, an email to the admins on
  failure, a log entry; a restore test that downloads the latest backup and checks it would restore without touching
  live data; outbound connections only to the configured target under the existing network safeguards.
- `internal/backup/server.go` (`WriteServer`: a `VACUUM INTO` snapshot plus `avatars/`, `books/`, `packs/`, `audio/` and
  `BACKUP-INFO.json` with a SHA-256 per file; `CheckSpace`; the pictures lock), the admin backup routes
  (`handlers_admin_backup.go`: re-authentication, one server backup at a time, a 60 s ticket), the CLI `qinqin backup`,
  the offline restore in `docs/wiki/Admin-backup-and-recovery.md` (stop, empty the volume, `tar xzf`, start with the
  same `QINQIN_SECRET`).
- `internal/secretbox` (AES-256-GCM under a key derived from `QINQIN_SECRET`, AAD per use, fingerprints, `Rotator`),
  `internal/mail/settings.go` (the sealed SMTP password: state set/none/undecryptable, the re-entry rule when the
  target moves, `Rotate`), `internal/netguard` (the dial-time SSRF guard), `cmd/qinqin/secrets_env.go` (rotation at
  start).
- #310's storage overview (`internal/storage`, the `backups` category = pre-restore safety exports; server backups are
  streamed, never kept) and its table classification guard.
- Builder brief, the progress handoff's Lessons, plan §3/§5, `handoffs/2026-11-29-v090.md` §8, the #310 plan for the
  route and access patterns.

## Design

### Encryption: age, with a key the server cannot open

`filippo.io/age` v1.3.2 (BSD-3-Clause; its dependencies `filippo.io/edwards25519`, `filippo.io/hpke`,
`filippo.io/nistec`, `golang.org/x/crypto`, `golang.org/x/sys`, `golang.org/x/term` are BSD-3-Clause too). Released
2026-08-29, well past the two-week rule (v1.4.0 was released today and is not used).

- Setting the passphrase makes a new **backup key**: an age X25519 identity. The server keeps the **recipient**
  (public) and the identity **wrapped with the passphrase** (an age scrypt file, work factor 2^18). The passphrase
  itself is never stored, sealed or logged; the server can encrypt a backup unattended but cannot decrypt one.
- Each backup is a standard age file (`.tar.gz.age`) encrypted to the recipient. Beside the backups on the target the
  server keeps the wrapped key as `qinqin-backup-key-<keyid>.age` (it is useless without the passphrase). A restore on
  a new machine needs only the two files and the passphrase: `qinqin backup-decrypt`, or the stock `age` tool
  (`age -d key.age > id.txt; age -d -i id.txt backup.tar.gz.age | tar xz`).
- A new passphrase makes a new key (`keyid` = the first 16 hex digits of SHA-256 of the recipient); older backups stay
  readable with the older passphrase and key file.
- Passphrase: 12 to 1024 characters; the form asks twice.

### Targets

| Target | Configured in | Credentials |
| --- | --- | --- |
| `s3` | the admin form: endpoint (`https://…`), region, bucket, prefix, addressing (path or virtual-hosted), access key id | the secret access key, sealed |
| `webdav` | the admin form: folder URL (`https://…`), username | the password, sealed |
| `local` | the **environment** `QINQIN_BACKUP_LOCAL_DIR` (an absolute directory outside the data directory); the form only chooses it | none |

- S3: a small client in `internal/offsite` (PUT, GET, DELETE, ListObjectsV2) signed with AWS Signature Version 4,
  verified against AWS's published example signatures; a backup is one PUT with its SHA-256 as the signed payload hash
  (S3 caps one PUT at 5 GiB: a larger backup fails with `too_large`).
- WebDAV: PUT, GET, DELETE, PROPFIND (depth 1), MKCOL of the folder when missing; HTTP Basic over TLS.
- Both: **HTTPS only**, through the `netguard` dialer (no link-local or metadata addresses ever; loopback, RFC 1918,
  CGNAT and ULA only with `QINQIN_BACKUP_ALLOW_PRIVATE=1`), redirects never followed, answers bounded in size, timeouts.

### A run

1. One server backup at a time (shared with the manual download).
2. Free-space check: the database snapshot plus the archive (both on the data volume).
3. `WriteServer` (everything: database, books, packs, audio, avatars) → age → `<data>/tmp/offsite-<rand>.age` (0600),
   hashing as it writes.
4. The key file is uploaded when the target lacks it; then the backup, as
   `qinqin-backup-<YYYYMMDD>T<HHMMSS>Z-<keyid>.tar.gz.age`.
5. Retention: the target is listed and every backup name matching that exact pattern beyond the newest *keep* is
   deleted. Nothing else on the target is ever deleted (key files stay: they are small, and a kept backup may need an
   older one).
6. The run is recorded (`offsite_backup_runs`: status, error code, object, bytes); a failure is logged with its code and
   mailed to every administrator with an address when mail is configured. Error codes never carry a URL, host,
   header or credential.

### Schedule

Daily or weekly (a weekday) at a time of day in an IANA time zone (default UTC), keep 1 to 90 (default 7). A scheduler
goroutine checks every minute; the next run is the first scheduled time after the later of the last scheduled attempt
and the last settings change, so a run missed while the server was down happens once at the next start. "Run now" is
separate and does not move the schedule.

### Restore test

The admin enters the passphrase; the server downloads the newest backup **and its key file from the target** (so the
test proves the off-site copy is self-sufficient), unwraps the key, decrypts and unpacks the stream, checks every file
against `BACKUP-INFO.json`'s SHA-256, writes only `qinqin.db` to `<data>/tmp`, opens it read-only and runs
`PRAGMA quick_check` and reads its schema version, then removes it. Live data is never touched. The passphrase lives
in memory for that job only. The result is a run of kind `restore_test`.

The full restore (decrypt + the offline procedure) is the CLI `qinqin backup-decrypt --key <file> --in <file> --out
<file|->` (passphrase from `QINQIN_BACKUP_PASSPHRASE` or one line of standard input) followed by the existing `tar xzf`
steps; a Go test does exactly that end to end against a fake S3 and a WebDAV server and opens the restored database.

### Routes (all `admin-signed-in`: anonymous 401, signed-in non-admin 403; never an access token; never cached)

| Route | Access | Re-auth | Does |
| --- | --- | --- | --- |
| `GET /api/admin/offsite-backup` | admin-signed-in | no | settings (no secret, only its state), key id, local directory state, status, recent runs, next run |
| `PUT /api/admin/offsite-backup` | admin-signed-in | password (+ code) | saves the settings; the secret: absent keeps, `""` clears, a value replaces; moving the target needs the secret again |
| `POST /api/admin/offsite-backup/key` | admin-signed-in | password (+ code) | makes a new backup key from the passphrase |
| `POST /api/admin/offsite-backup/run` | admin-signed-in | no | starts a backup now (202); 409 `backup_running`; 409 `offsite_not_ready` |
| `POST /api/admin/offsite-backup/restore-test` | admin-signed-in | no (the passphrase is the check) | starts a restore test (202) |

Audited: `offsite_backup_configured` (detail `enabled`), `offsite_backup_key_created`, `offsite_backup_started`,
`offsite_backup_restore_tested`. Run and restore test are rate limited to one a minute.

### Stored data (migration 071)

- `offsite_backup_settings` (one row): the settings, the sealed secret (`secret_ct`, `secret_nonce`, `secret_fp`, AAD
  `qinqin/offsite/v1|<target>|secret`), the key (`key_id`, `key_recipient`, `key_wrapped`, `key_created_at`),
  `updated_at`, `updated_by` (set to NULL when that admin's account is deleted).
- `offsite_backup_runs`: the last 50 runs (kind, trigger, status, error code, object name, bytes, times, `by_user` set
  to NULL on account delete).
- Server tables: never in a personal export; in the server backup with the database (sealed secret included, like the
  SMTP password); classified `server` in #310's storage overview. Not user data, so no deletion-preview line.
- `QINQIN_SECRET_PREVIOUS` rotation re-seals the secret at start (with the SMTP password).

## Rulings

Ruling: the passphrase is never stored; the server keeps an age X25519 recipient and the identity wrapped by the
passphrase — scheduled runs need no passphrase, and a server compromise (database plus `QINQIN_SECRET`) cannot decrypt
any off-site backup — cost if wrong: a restore test needs the passphrase typed in each time (intended: it also proves the
admin still has it).

Ruling: the S3 secret key and the WebDAV password are sealed in the database with `QINQIN_SECRET` (secretbox, AAD bound
to the target kind, rotated with `QINQIN_SECRET_PREVIOUS`), never returned, never logged — the issue asks for it, it
matches the SMTP password, and #328 (secrets at rest) can take the column over through the same `secretbox.Column` —
cost if wrong: without `QINQIN_SECRET` S3 and WebDAV cannot be configured (the form says so; the local target still
works).

Ruling: the local target's directory comes only from `QINQIN_BACKUP_LOCAL_DIR` (absolute, existing, outside the data
directory), never from the form — a web form that writes files to any server path is a privilege an admin session
should not have; the path is an operator decision (a mount in compose) — cost if wrong: an admin without shell access
asks the operator to set it.

Ruling: HTTPS only for S3 and WebDAV, redirects not followed, `netguard` at dial time, private addresses only with
`QINQIN_BACKUP_ALLOW_PRIVATE` — credentials (WebDAV Basic) must not cross a network in clear, and a redirect could leak
them to another host — cost if wrong: a LAN MinIO without TLS needs a certificate (or the local target on a mount).

Ruling: a hand-written S3 client (SigV4, four operations) instead of minio-go or the AWS SDK — four requests do not
justify a dependency tree; the signer is checked against AWS's published examples — cost if wrong: a provider quirk
shows up only against real storage (local follow-up 1).

Ruling: one PUT per backup (5 GiB cap; `too_large` beyond) — multipart upload is more code against providers that
cannot be tested here — cost if wrong: an instance with more than 5 GiB of packs and audio needs multipart (a
follow-up), or the local target.

Ruling: every change of the settings and a new key need the admin's password (and code) — they decide where every
password hash and every user's data goes — cost if wrong: one more prompt per change.

Ruling: retention deletes only objects whose names match the backup pattern exactly, newest *keep* kept, key files never
deleted — a misconfigured prefix must not delete foreign files — cost if wrong: old key files (a few hundred bytes each)
accumulate.

Ruling: a missed scheduled run happens once at the next check after start, not once per missed day — "keep the last 7
daily" means 7 copies, and catching up several at once would push good older copies out — cost if wrong: none known.

Ruling: the scheduler is in-process (a goroutine checking every minute), state in the database — the issue and the
brief ask for it; nothing else runs the server's jobs — cost if wrong: with several replicas on one database (not
supported today) two would run.

Ruling: the restore test verifies every file's checksum and opens the database (`quick_check`, schema version) but
writes only the database to disk — a full extraction doubles the disk use for nothing more the checksums do not show —
cost if wrong: a file that hashes right but is unreadable by the app (impossible for the bytes it wrote).

Ruling: failure mails go to every active administrator with an address, one per failed run, in their interface
language — the issue asks for it; a run is daily at most — cost if wrong: a weekly mail too many during an outage.

Ruling: the off-site settings are part of the Backup section of Settings → Admin (below the download), not a new
section — one place for backups; the section exists in the phone-width check — cost if wrong: a long section.

Ruling: #310's storage overview needs no new category — the encrypted file is written to `tmp/` (already `temporary`)
and removed after the upload; the local target must be outside the data directory — cost if wrong: none.

## Tasks

1. Plan (this file).
2. `internal/offsite`: the key and the encryption (age), the naming and retention rule, the schedule; tests first.
3. Targets: S3 (SigV4 with AWS's examples, a fake S3 server), WebDAV (`golang.org/x/net/webdav` test server), local.
4. Migration 071, the settings store (sealing, re-entry, rotation), the run log; the runner and the restore test; the
   scheduler; the failure mail; the CLI `backup-decrypt`; the end-to-end restore test.
5. API: five routes, access, re-auth, audit, rate limits; 401/403 tests; routes fixture; API docs; serve wiring.
6. Contract 75 `docs/contracts/offsite-backup/` (README, fixture), ContractVersion, CHANGELOG; Go and web decode it.
7. Web: `lib/api/adminOffsite.ts`, `lib/admin/offsiteView.ts` (tests first), `OffsiteBackup.svelte` in the Backup
   section, audit labels.
8. Strings (en, de, ja, notes; the failure mail) and two teacher reviews per language.
9. e2e (local target), phone width; docs (wiki, environment variables, NEXT.md); gates.

## Local follow-up

1. A real S3 bucket (AWS or Backblaze B2 or Hetzner, and a MinIO) and a real WebDAV server (Nextcloud): configure, run
   now, a scheduled run overnight, retention after 8 runs, a restore test, and a full restore on a second machine with
   `qinqin backup-decrypt` and with the stock `age` tool.
2. A backup larger than a few GB against S3 (time, memory, the 5 GiB cap).
3. The Backup section on a phone at 360 px and in the Android WebView shell.
4. The failure mail with real SMTP.

## Execution record

(filled in as the tasks land)

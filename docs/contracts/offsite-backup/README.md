# Off-site backups (#233)

Scheduled whole-server backups, encrypted on the server and stored outside it: S3-compatible object storage, a WebDAV
folder, or a local directory (a mounted NAS share). Fixture: [`offsite-backup.json`](offsite-backup.json).

## What a backup is

The archive of `qinqin backup` (database snapshot, `avatars/`, `books/`, `packs/`, `audio/`, `BACKUP-INFO.json`; see
[Admin backup and recovery](../../wiki/Admin-backup-and-recovery.md)) encrypted with [age](https://age-encryption.org)
(`filippo.io/age` v1.3.2, BSD-3-Clause) to the server's **backup key**:

- The key is a hybrid post-quantum age identity (ML-KEM-768 + X25519, `age1pq1…`). The server keeps the public
  recipient and the identity encrypted with the administrator's **passphrase** (an age scrypt file, work factor 2^18).
  The passphrase is never stored, sealed, logged or answered. The server can encrypt but cannot decrypt.
- The wrapped key is stored on the target beside the backups. A restore needs the two files and the passphrase:
  `qinqin backup-decrypt --key <key file> --in <backup> --out <file|->` (passphrase from `QINQIN_BACKUP_PASSPHRASE` or
  one line of standard input), or the stock `age` tool, version 1.3 or newer:
  `age -d -o id.txt <key file>`, then `age -d -i id.txt <backup> > backup.tar.gz`. Then restore the tar.gz as any
  server backup.
- A new passphrase makes a new key. Older backups stay readable with the older passphrase and key file.
- Passphrase: 12 to 1024 characters (surrounding space does not count towards the 12).

## Object names

| Object | Name |
| --- | --- |
| a backup | `qinqin-backup-<YYYYMMDD>T<HHMMSS>Z-<keyId>.tar.gz.age` (UTC start time) |
| a key file | `qinqin-backup-key-<keyId>.age` |

`keyId` is the first 16 hex digits of the SHA-256 of the recipient string. Only names matching `names.pattern` exactly
count as backups: **retention** deletes every backup but the newest `keep` (default 7, 1 to 90) after each successful
upload, and nothing else on the target (key files and foreign files stay). The **restore test** picks the newest
backup by name.

## Targets

| Target | Fields | Credential |
| --- | --- | --- |
| `s3` | `endpoint` (https URL), `region`, `bucket`, `prefix` (folder, `""` or `a/b/`), `pathStyle`, `accessKeyId` | the secret access key |
| `webdav` | `url` (https folder URL, stored with a trailing `/`), `username` | the password |
| `local` | none: the directory is `QINQIN_BACKUP_LOCAL_DIR` (absolute, existing, outside the data directory) | none |

- HTTPS only; redirects are never followed; connections go through the server's network guard (never link-local or
  metadata addresses; loopback and private ranges only with `QINQIN_BACKUP_ALLOW_PRIVATE=1`).
- S3: AWS Signature Version 4; one PUT per backup with its SHA-256 as the signed payload hash, so a backup is at most
  5 GiB (`too_large` beyond). The prefix is listed with the delimiter `/`.
- WebDAV: PUT, GET, DELETE, PROPFIND (depth 1); the folder is created (MKCOL, one level) when missing.
- The credential is sealed with `QINQIN_SECRET` (AES-256-GCM, AAD `qinqin/offsite/v1|<target>|secret`), re-sealed
  at start after a rotation with `QINQIN_SECRET_PREVIOUS`, and never answered: `secret` says `set`, `none` or
  `undecryptable`. Changing the target kind, the endpoint, region, bucket, addressing or access key id (S3), or the
  URL or user name (WebDAV) needs the credential sent again (`secret_reentry_required`); the prefix does not. The local
  target drops a stored credential. Switching the target forgets the other target's fields.

## Schedule

`frequency` `daily` or `weekly` (`weekday` 0 = Sunday … 6; 0 for daily), `time` `HH:MM`, `timeZone` an IANA name
(`UTC` included; `Local` and `""` are refused). The next run is the first scheduled time strictly after the later of
the last **scheduled** run's start and the settings' `updatedAt`; a wall time in a daylight-saving gap moves forward
(Go's `time.Date`). A run missed while the server was down happens once at the next minute's check. A manual run does
not move the schedule. Scheduled backups need `enabled` and a key (`key_required` otherwise).

## Runs

A run is a backup or a restore test (`kind`), `schedule` or `manual` (`trigger`), `running`, `ok` or `failed`
(`status`) with an `error` code from `runErrors` (never a URL, host, header or credential), the `object` name (the
uploaded or the tested backup) and `bytes` (uploaded or downloaded). One job at a time, and a backup also waits for a
server backup download (`backup_running`). The server keeps the last 50 runs; GET answers 10. A run still `running`
at start is marked `failed` / `interrupted`.

**After a restore** (#579): every server backup (Settings, `qinqin backup`, off-site) changes its own copy of the
database, never the live one: scheduled off-site backups are turned off (`enabled` false) and the settings, when
there are any, marked paused by the restore (also with the schedule off: manual runs prune too), and runs still `running` at the snapshot (the off-site run that makes the backup among
them) are left out. A server restored from it answers `status.pausedByRestore: true` and logs it at start, so it does
not write to and prune the target of the server it was copied from; until saving the settings (`PUT`) clears it, a manual backup applies no retention (deletes nothing).

A failed **scheduled** backup (also one that could not start) mails every active administrator with a confirmed address
(mail kind `offsite_failed`, no reason in the mail) when mail is configured, and is logged with its code.

The restore test downloads the newest backup and its key file from the target, opens the key with the passphrase,
decrypts, checks every file's SHA-256 and size against `BACKUP-INFO.json` (which must list exactly the files present),
writes only `qinqin.db` to `<data>/tmp`, runs `PRAGMA quick_check` and reads its schema version, and removes it. Live
data is never touched.

## Routes

Every route is **admin-signed-in** with owner `admin` (`auth/permissions.json`, #323): anonymous 401, a signed-in non-administrator 403 `forbidden`, an access token 403
`token_not_allowed`. Never cached offline.

| Route | Re-authentication | Answer |
| --- | --- | --- |
| `GET /api/admin/offsite-backup` | no | 200 `answer` (`Cache-Control: no-store`) |
| `PUT /api/admin/offsite-backup` | `currentPassword` (+ `code`) | 200 `answer`; body: the settings fields, `secret` (absent or null keeps, `""` clears, a string replaces) |
| `POST /api/admin/offsite-backup/key` | `currentPassword` (+ `code`) | 200 `answer`; body `{passphrase}` |
| `POST /api/admin/offsite-backup/run` | no | 202 `{run}`; one a minute |
| `POST /api/admin/offsite-backup/restore-test` | no (the passphrase) | 202 `{run}`; body `{passphrase}`; one a minute |

Errors: 422 `invalid_offsite_setting` with `field` (one of `settingFields`), `secret_required`,
`secret_reentry_required`, `passphrase_invalid`; 409 `key_required`, `local_dir_unavailable`, `secret_unavailable`,
`backup_running`, `offsite_not_ready` with `reason` (a run error code); 429 `rate_limited`; the re-authentication
errors of the admin routes. Validation runs before the password check. Audited: `offsite_backup_configured`
(`enabled`), `offsite_backup_key_created`, `offsite_backup_started`, `offsite_backup_restore_tested`.

## Stored data

Migration 071: `offsite_backup_settings` (one row) and `offsite_backup_runs`. Server tables: in the server backup
(the sealed credential with it, like the SMTP password), never in a personal export; `updated_by` and `created_by`
become NULL when that account is deleted.

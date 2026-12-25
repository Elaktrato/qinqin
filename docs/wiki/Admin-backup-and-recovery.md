# Backup, recovery and the command line

## Two kinds of backup

- **Per user**, in the app: Settings → Account → Your data ([Your data](Your-data)). It holds one person's study data and never secrets, passwords or packs. A restore needs a proxy body limit of at least 130 MB, like pack uploads.
- **Whole server**, administrators only: Server admin → Backups, or `qinqin backup` from cron.
- **Off-site, on a schedule**: the whole-server backup, encrypted and sent to S3-compatible storage, WebDAV or a mounted directory ([below](#off-site-backups)).

Before a personal restore the server keeps a copy of the person's data in `backups/pre-restore/` (the newest three, and the oldest of the last 7 days). Server admin → [Storage](Admin-storage) shows their size and can remove all but each person's newest, the one they can download.

### Server backup in the app

Under **Server backup**, **Include** chooses the **Database**, **Books**, **Packs** and **Audio**; enter **Your password** (and an authenticator or recovery code if you use one), and **Create server backup**: a `qinqin-server-<date>.tar.gz` downloads. It holds `BACKUP-INFO.json` (checksums), `qinqin.db` (a consistent `VACUUM INTO` snapshot taken while the server runs, with the search index of the learners' own texts, #308) with `avatars/` (the profile pictures, which travel with the database), `books/`, `packs/` and `audio/`. It never holds `journal/`, `ai-speech/` (the AI voice clips, a cache made again on demand, #301), `packs/speech/` (the natural voice's Kokoro and Piper packs, fetched again), `speech-cache/` (the natural voice's clips, made again on demand), `cache/`, `tmp/`, `backups/`, `packages/` or `fonts/`.

- **Natural voice packs are fetched again, not backed up**: after a restore, the server marks each installed speech pack "Files missing: reinstall" at start and does not fetch it on its own. Reinstall it from Server admin → Packs → Available to install (or `qinqin packs fetch` and `qinqin seed --packs` without internet). The clip cache starts empty; its rows without files are dropped at start.

- **Data packages are rebuilt, not backed up**: after a restore the server builds them again at start, to the same revisions and content hashes, so clients keep the files they have.
- **Font packs**: their slices live in `/data/fonts`, which the archive does not include. The bundled reading fonts (Atkinson Hyperlegible, OpenDyslexic, and the Cyrillic PT Sans, PT Serif and Marck Script, and qinqin IPA for pronunciations) are written back from the image at the first start after a restore. Every other font pack (uploaded, or installed with `qinqin seed --packs` from your own folder): copy that folder too, or install them again after a restore ([Data packs on the server](Admin-data-packs)).
- The snapshot needs free space on the data volume of the database size plus 64 MiB. One backup at a time, at most one a minute.

**The archive contains password hashes, hashed session tokens, and the secrets sealed with `QINQIN_SECRET` (AI keys, the server's AI key, the SMTP password, authenticator secrets, sign-in services' client secrets and the off-site credential; [Secrets at rest](Admin-secrets)). Store it like the secret.**

### Scheduled backups with the CLI

`qinqin backup` opens the database read-only and never migrates, so it can run next to the server:

```sh
# --out is a path INSIDE the container; /data/backups is <your data volume or bind path>/backups on the host
docker exec <container> qinqin backup --out /data/backups/qinqin-$(date +%F).tar.gz
# host crontab, keep 14 days (/srv/qinqin/data is the host path mounted at /data):
0 3 * * * docker exec qinqin qinqin backup --out /data/backups/qinqin-$(date +\%F).tar.gz && find /srv/qinqin/data/backups -name 'qinqin-*.tar.gz' -mtime +14 -delete
```

- `--out -` writes to standard output; `--only db,books` limits the parts (`db`, `books`, `packs`, `audio`); `--data <dir>` names the data directory.
- When `--out` is on the data volume, the free-space check counts the archive as well as the snapshot (which is written to `/data/tmp` first).
- `/data/backups` is inside the data volume. Put it on a bind mount or its own volume if you want the archives outside it.

### Restoring a server backup (offline)

1. Stop the container.
2. Empty the data volume, then `tar xzf <file> -C /data`.
3. Give the restored files to the data directory's owner (`chown -R`): a server backup stores no owner (every entry
   says root), and `tar` run as root gives the files to root, which the server, running as uid 10001 (#574), cannot
   open (it refuses to start and names the `chown`). This holds for every server backup, old or new.
4. Start with the **same `QINQIN_SECRET`** and the same or a newer image.

With the compose file, in the folder that holds `docker-compose.yml` and its `.env` (the image's entry point is
`qinqin`, so a shell needs `--entrypoint sh`; the archive is `qinqin-server-….tar.gz` in the current folder):

```sh
docker compose down                       # on a new machine: docker compose create, which makes the empty volume
docker compose run --rm --no-deps -v "$PWD:/restore:ro" --entrypoint sh qinqin \
  -c 'find /data -mindepth 1 -delete && tar xzf /restore/qinqin-server-<date>.tar.gz -C /data && chown -R "$(stat -c %u:%g /data)" /data'
docker compose up -d
```

`docker compose run` mounts the same data volume as the service, named volume or bind mount alike. With
`QINQIN_DATA_VOLUME=./data` you can also empty `./data` and run `tar xzf <file> -C ./data` on the host, then
`chown -R` its contents to the owner of `./data`. The `chown` gives the files to whoever owns the data directory: uid
10001 on a volume the image made or handed over, root on one an older image still runs on.

Copying the whole volume of a stopped container also works, without the app. A book added while the backup ran may be left as an orphan file, a book deleted during it may lack its text.

Restoring without the same secret loses the sealed values (the start log counts them; see [Restoring with a
different `QINQIN_SECRET`](Admin-secrets#restoring-with-a-different-qinqin_secret)): users enter AI keys again, the admin re-enters the SMTP password, and **users with an authenticator can no longer pass the second step**: they sign in with a recovery code, or you reset their two-step sign-in (Settings → Server admin → Accounts).

**Off-site backups stay off after a restore** (#579). Every server backup turns scheduled off-site backups off in its
own copy of the database (the running server keeps its schedule), so a restored server, a restore test on a second
machine or a staging copy does not write to the same target as the server it came from, where both would delete each
other's backups. The start log and Server admin → Backups → Off-site backups say so, and until the off-site settings are saved there, **Back up now** deletes no older backup on the target. When the restored server replaces
the old one, turn the schedule on there and save; on a copy that runs beside the old server, leave it off or point it
at another target. A backup made by an older version carries the schedule as it was: turn it off on such a copy
yourself. A `qinqin backup` of a database the server has not yet migrated to this version turns the schedule off but
cannot mark it, so the page shows no notice and **Back up now** still deletes older backups on the target: on such a
copy, point the off-site settings at another target before you back up by hand.

A server backup is a copy of everything at that moment, so sessions and [access tokens](API-Access-tokens) revoked after it was taken come back with it. After restoring one, sign everyone out: in Settings → Server admin → Accounts choose **Sign out everywhere** for each user (it ends their sessions and revokes their access tokens), yourself last, then revoke the reader keys under Server admin → Problem reports; or turn on **Require two-factor authentication for everyone** with **Sign everyone else out now**, which ends every other session and revokes every access token (yours too) and every problem-report reader key in one step. People then sign in again and make new tokens.

## Off-site backups

Server admin → Backups → **Off-site backups** (#233) backs the whole server up on a schedule to storage outside the
machine, so a dead disk does not take the backups with it. A backup is the archive described above (database, avatars,
books, packs without the speech packs, audio), encrypted on the server before it leaves.

### The passphrase

Set a **Backup passphrase** first (**New passphrase**, **Repeat the passphrase**, **Set passphrase**; 12 to 1,024 characters; a sentence of several words is good). It makes a backup key
(an [age](https://age-encryption.org) key, hybrid post-quantum). The server keeps the public half and the private half
**encrypted with your passphrase**; it never stores the passphrase itself. It can encrypt backups unattended but not
decrypt them, and neither can anyone who steals the database and `QINQIN_SECRET`.

**Keep the passphrase somewhere safe and apart from the server** (a password manager). Without it no off-site backup
can be restored, and nobody can recover it. A new passphrase makes a new key: older backups still need the old
passphrase. Setting it asks for your own password (and code).

### Targets

| Target | What you enter | Notes |
|---|---|---|
| **S3-compatible storage** (AWS, Backblaze B2, MinIO, Hetzner, Wasabi…) | endpoint (`https://…`), region, bucket, optional folder, path-style addresses, access key ID, secret access key | MinIO and most non-AWS providers want path-style addresses. One backup is one upload of at most 5 GB |
| **WebDAV** (Nextcloud, ownCloud) | the folder URL (`https://cloud.example.org/remote.php/dav/files/<you>/qinqin/`), username, password | the folder is created when missing (its parent must exist). In Nextcloud use an app password |
| **A directory on the server** | nothing: the operator sets `QINQIN_BACKUP_LOCAL_DIR` | for a NAS share or second disk mounted into the container; it must be outside `/data` |

- The secret access key and the WebDAV password are sealed with `QINQIN_SECRET` like the SMTP password, never shown
  again, and re-sealed after a [rotation](#rotating-qinqin_secret). Changing the endpoint, bucket, region, access key,
  addressing, URL or username asks for them again.
- Connections use HTTPS only, never follow redirects, and never reach link-local or cloud-metadata addresses. A target on
  your LAN (a MinIO, a Nextcloud at home) needs `QINQIN_BACKUP_ALLOW_PRIVATE=1` and a certificate the container trusts.
- Saving the settings asks for your own password (and code): they decide where every user's data goes.

### Schedule, retention and status

- **Run backups on this schedule**, **Daily** or **Weekly** (a weekday) at a time in a time zone; **Backups to keep** is the newest 7 by default (1 to 90). After each
  successful backup older ones beyond that number are deleted from the target. Only files named like
  `qinqin-backup-20261201T020000Z-<key>.tar.gz.age` are ever deleted; the key files (`qinqin-backup-key-<key>.age`) and
  anything else in the folder stay.
- A run missed while the server was down happens once at the next start.
- **Back up now** runs one at once (not more than one a minute). One backup at a time: it also waits for a download
  from the section above.
- The page shows the last success, a newer failure and why, the last restore test, the next run and the recent runs.
  A failed scheduled backup is logged and mailed to every administrator with a confirmed address (when mail is set up).
- Each run needs free space on the data volume for the database snapshot plus the encrypted archive (both in
  `/data/tmp`, removed afterwards).

### Restore test

Enter the passphrase under **Restore test** and press **Test restore**: the server downloads the newest backup **and its key file from the target**,
decrypts it, checks every file against its checksum and opens the database it holds. Nothing on the server changes. Run
it after setting things up and now and then: it is the proof that the backups and your passphrase work.

### Restoring an off-site backup

On any machine with the qinqin binary or image (or the `age` tool, version 1.3 or newer):

1. Download the newest `qinqin-backup-…tar.gz.age` and the `qinqin-backup-key-<key>.age` whose `<key>` matches it
   (with your provider's console, `rclone`, `aws s3 cp`, the Nextcloud web page…).
2. Decrypt: `qinqin backup-decrypt --key qinqin-backup-key-<key>.age --in qinqin-backup-….tar.gz.age --out backup.tar.gz`
   (it asks for the passphrase; `QINQIN_BACKUP_PASSPHRASE` works for scripts). In Docker:
   `docker run --rm -it -v "$PWD:/work" -w /work <image> backup-decrypt …` (the image's entry point is already `qinqin`). Or with age:
   `age -d -o key.txt qinqin-backup-key-<key>.age` and `age -d -i key.txt -o backup.tar.gz qinqin-backup-….tar.gz.age`
   (delete `key.txt` afterwards).
3. Restore `backup.tar.gz` as in [Restoring a server backup](#restoring-a-server-backup-offline), with the same
   `QINQIN_SECRET`.

## Rotating `QINQIN_SECRET`

`qinqin secret rotate` re-seals every value in one transaction and changes nothing when a value opens with neither
secret; `qinqin secret status` shows what is sealed with which secret ([Secrets at rest, rotation and
backups](Admin-secrets#checking-and-rotating-qinqin_secret)). Or put the old value into `QINQIN_SECRET_PREVIOUS`, set
the new one in `QINQIN_SECRET`, and restart once. At start the AI keys, the server's AI key, the SMTP password, the off-site backup credential, the sign-in services' client secrets and the authenticator secrets sealed with the previous secret are re-encrypted with the new one (the log gives counts, for example `rotated 3 AI keys to the new QINQIN_SECRET`); then remove `QINQIN_SECRET_PREVIOUS`. A key sealed with a secret the server no longer knows shows as "enter it again" instead of failing. Keep the secret backed up separately from `/data`.

## The command line

Run these inside the container: `docker compose exec qinqin qinqin <command>`, or in the Portainer console (Containers, `qinqin`, Console, `/bin/sh`). They run as the server's user (uid 10001, [The server's user](Admin-hardening#the-container-and-the-host)), so the files they write belong to it. Every command takes `--data <dir>` (default `$QINQIN_DATA`, which the image sets to `/data`).

| Command | Use |
|---|---|
| `qinqin serve [--addr :8080]` | The server; the default command of the image |
| `qinqin seed [--packs <dir>[,<dir>...]] [--languages zh,ja\|all] [--meanings de]` | Installs the bundled packs of the server's languages (`--packs`: every pack of the roots named; `--languages all`: everything; [the auto-seed](Admin-deploying#the-auto-seed-on-the-first-start)) and builds their data packages. Idempotent: re-running replaces each pack's own rows only. Run it while the server is idle (a write waits at most 5 seconds). Under Docker it sees only the image's packs; mount extra folders and name all roots with `--packs` ([Deploying](Admin-deploying#what-qinqin-seed-does)). Run it again when an upgrade's log asks for it ([Upgrading](Admin-upgrading)) |
| `qinqin packs fetch <id> [--out <dir>] [--print-hashes]` | Downloads a speech pack of the natural voice (`kokoro-ja`, `kokoro-zh` or a Piper voice such as `piper-de-thorsten`) from its pinned sources with the same code as Server admin → Packs → Available to install, checks every file's size and SHA-256, and writes a complete pack folder to `--out` (default `plugins/data-speech/<id>`, which must not exist yet); nothing is installed and no database is opened, so it runs on any machine with internet. `--print-hashes` prints each fetched file's size and SHA-256. Install the folder on the server with `qinqin seed --packs <its parent folder>` ([the natural voice](Admin-data-packs#the-natural-voice-speech-packs)) |
| `qinqin adduser --username <name> [--admin]` | Creates a user. The password (the password policy, [Accounts and registration](Admin-users-and-registration)) comes from `QINQIN_PASSWORD` or else one line of standard input; a terminal echoes what is typed, so for a script prefer the variable or a pipe |
| `qinqin recover --username <name> [--enable] [--admin] [--reset-mfa]` | For a locked-out account: sets a new temporary password, which must be changed at the next sign-in, and ends every session of the account. The password comes from `QINQIN_PASSWORD` or one line of standard input; a terminal echoes what you type, so prefer the variable or a pipe. `--enable` re-enables a disabled account; `--admin` makes it an administrator (on a disabled account it needs `--enable`); `--reset-mfa` also removes the authenticator, the recovery codes and the email-code method. Pending reset links are cancelled |
| `qinqin backup --out <file or -> [--only db,books,packs,audio]` | The server archive, as above |
| `qinqin doctor [--json] [--quick] [--fix] [--remove-orphans] [--packs <dir>[,<dir>...]]` | The health checks: database, packs, download packages, search, settings, storage and bundled packs, with the fix for each finding; exit code 1 on a problem. `--fix` applies the safe repairs; never migrates. See [Health checks](Admin-health) |
| `qinqin maintenance on [--message <text>] [--until <RFC 3339 time> \| --for <duration>]`, `qinqin maintenance off`, `qinqin maintenance status` | Switches [maintenance mode](Admin-maintenance) on or off, or shows it, when the web is not reachable; the same switch and audit entry as Server admin → Announcements. `off` refuses while `QINQIN_MAINTENANCE=on` forces it |
| `qinqin secret status`, `qinqin secret rotate`, `qinqin secret forget-unreadable` | Counts the sealed values per secret; re-seals what `QINQIN_SECRET_PREVIOUS` sealed under `QINQIN_SECRET` in one transaction (nothing changes if anything opens with neither); clears values no secret opens. The secrets come from the two variables, never from arguments ([Secrets at rest](Admin-secrets)) |
| `qinqin backup-decrypt --key <key file> --in <backup> --out <file or ->` | Decrypts an [off-site backup](#restoring-an-off-site-backup) into the server archive. The passphrase comes from `QINQIN_BACKUP_PASSPHRASE` or one line of standard input (a terminal echoes it). Needs no data directory and no `QINQIN_SECRET` |

Example: `docker compose exec -e QINQIN_PASSWORD='a new temporary one' qinqin qinqin recover --username alice --reset-mfa`. An administrator without a prompt (a script or provisioning, with `QINQIN_BOOTSTRAP_ADMIN=off` so the server does not also create `admin`): `docker compose exec -e QINQIN_PASSWORD='a password that meets the policy' qinqin qinqin adduser --admin --username you`.

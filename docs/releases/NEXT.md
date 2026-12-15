# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.13.0's are in
[`v0.13.0.md`](v0.13.0.md).

## Upgrading

- **Docker:** the server now runs as a non-root user, and the host update agent can check image signatures. Both
  have upgrade steps, under Security below (#574, #582).
- **First start:** the update builds two database indexes once (#588, #589); on a large server it can take a few
  seconds.
- **From v0.12.x, tested end to end (#425):** an in-app update through the host agent and a manual one (new
  `QINQIN_IMAGE`, same compose file) keep accounts, sessions, cards, reviews, books, profile pictures and the off-site
  backups; the server then runs as uid 10001 (see *Non-root server* under Security). Nothing to do for a named volume
  or a bind mount root owns. A bind-mounted data directory your own account owns needs `chown -R` of what the old
  server wrote in it before the first start, or the container restarts with a log line naming the file and the `chown`.
- **The way back after an update** (previous image, pre-update server backup) now ends with a `chown`
  ([Backup, recovery and the command line](https://github.com/Elaktrato/qinqin/wiki/Admin-backup-and-recovery#restoring-a-server-backup-offline)):
  a server backup stores no owner, so one restored as root (any backup, old or new) leaves root's database in the
  directory uid 10001 owns, and the new image then refuses to
  start with a log line that names the file and the `chown` to run. After running an older image on the data, stop it
  and run that `chown -R` before you start the new one again: files the older image wrote as root are not all checked.
- **Servers upgraded from v0.12.x or earlier** lack the bundled pitch pack `wiktionary-pitch` (new in v0.13.0) until
  `qinqin seed` runs once (`docker compose exec qinqin qinqin seed`); Server admin → Health names it. **Run seed** on
  the Updates page refreshes installed packs only.

## Changed

- **Syncing applies all of a device's changes or none of them (#587).** When the server failed partway through a sync,
  part of what a phone or browser sent was saved and the rest was not. Now a sync is saved whole or not at all, and the
  device simply sends it again. Large syncs are also faster.
- **A restored server no longer takes over the old server's off-site backups (#579).** A server backup now turns
  scheduled off-site backups off in its copy of the database, so a restore on a second machine does not write to the
  same storage and delete the old server's backups. Server admin → Backups says so; turn the schedule on again there
  when the restored server replaces the old one.
- **`QINQIN_PUBLIC_URL` is the public address for everything (#578).** Links in mails and push reminders, and the
  Health page's public URL check, now use `QINQIN_PUBLIC_URL` when it is set, as passkeys already did; the public URL
  of the email settings is the fallback. A fresh server with `QINQIN_SECRET`, `QINQIN_PUBLIC_URL` and a first backup
  now shows a green Health page.
- **Faster database reads (#585).** The server now keeps the database statements it runs most often ready on each
  connection instead of preparing them again for every request. Small reads, which most requests are, take about a
  quarter of the time they did.
- **A faster friends page (#589).** The "new cards today" number a friend shares no longer reads their whole review
  history (about 160 ms at 100,000 reviews, now under 1 ms), and the friends list asks the database about a third
  less per friend. The update adds one database index, built once at the first start (it can take a few seconds on
  a large server).
- **Faster English search in the dictionary (#588).** Searching by meaning (an English word in a Japanese or
  Chinese dictionary) now looks the word up in a full-text index instead of reading every entry of the language: on
  the full JMdict a search such as "water" takes about 10 ms instead of 150 ms, and one with no match under 1 ms.
  The results and their order are the same. The update builds the index once at the first start (a second or two
  for the full JMdict) and it takes about 13 MB of disk for it.
- **A failing background job no longer stops the server (#596).** The janitors and the other jobs that run on a
  timer (session and photo clean-up, reminders, held pushes, announcement mails, the inactive account policy, the
  off-site backup schedule, the rule-table watch, the upload sweeper) now share one loop. If one pass of a job
  crashes, the server logs it with the details and the job runs again at its next interval, instead of the whole
  server exiting.
- **Deleting a group clears its accepted-correction notices (#591).** A member's inbox no longer keeps "your
  correction was accepted" items for a deleted group's corrections, which opened nothing and named the gone group.

## Security

- **Hardening from the threat model:**
  - *Android:* moving to a new phone no longer copies the app's data, the saved server and the signed-in session
    included (#581). From Android 12, turning off backups no longer covered device-to-device transfer. Sign in again
    on the new phone.
  - *Audit log:* installing a pack (uploaded, staged or fetched), adding a study language, adding or changing a shared
    AI endpoint, switching natural voices on or off, and a group admin removing a shared book or adding or removing a
    group dictionary are now in the audit log (#583). A test keeps every new admin route in it, or says why not.
  - *Host update agent:* with [cosign](https://docs.sigstore.dev/cosign/system_config/installation/) installed on the
    host, the agent checks the image's signature in the registry before it changes anything (a release tag must be
    signed by qinqin's release workflow at that tag, `latest` by a run on `main`), refuses one that fails, and pulls and
    starts the digest it checked (#582). `VERIFY_SIGNATURE=require` in `/etc/qinqin-update.conf` refuses updates without cosign.
    **Upgrading:** copy the new `qinqin-update.sh` to `/usr/local/sbin/`; with cosign installed the agent no longer
    goes back to a release before v0.11.0, which was not signed.
  - *Non-root server:* the server no longer runs as root in the container but as the user `qinqin` (uid 10001, #574).
    **Upgrading:** nothing to do for the data volume: at the first start the container gives `/data` to that user
    (and the directories `QINQIN_BACKUP_LOCAL_DIR` and the host agent's shared directory, with the `qinqin-backup-*`
    archives in the first), then drops to it; the log says how many entries it changed. Files you mount for the
    server, such as a `QINQIN_*_FILE` secret, must be readable by uid 10001 (on the first start the server stays on
    uid 0 until it is; the log names it). A directory mounted below `/data` is not changed; the log names it with the `chown` to run.
    `docker compose exec qinqin qinqin …` commands run as that user too. A `cap_drop` must keep `CHOWN`, `SETUID`
    and `SETGID`. Under rootless Docker or Podman set `QINQIN_RUN_AS=` (empty) before the first start of the new image, which keeps
    the old behaviour. A
    bind-mounted data directory that another non-root user owns (your own account, say) is left alone and the server
    runs as that user, so files the old root server wrote in it need `chown -R` to that user (or to `10001:10001`)
    on the host before the first start of the new image; the log names the first one; a
    backup or agent directory another user owns is left alone and the first start stays on uid 0; the log says which
    `chown` moves it to the new user.
  - *Text recognition as its own user:* Tesseract, which reads the photos sent for offline reading, runs as a second
    user, `qinqin-helper` (uid 10002, `QINQIN_HELPER_AS`), with no access to the data or the server, and gets the photo
    on standard input instead of a temporary file (#574). **Upgrading:** nothing to do with the image's own models. A
    `QINQIN_TESSERACT` or `TESSDATA_PREFIX` of your own (models in `/data`, say) must be usable by uid 10002; until it
    is, the log says so and Tesseract runs as the server's user as before.

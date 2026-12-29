# Upgrading

## The routine

1. **Back up first** ([Backup, recovery and the command line](Admin-backup-and-recovery)). Read the release notes of the new version on the repository's Releases page; Server admin → Updates shows them and tells you when a newer release exists ([Updates and the release check](Admin-updates)).
2. Change the tag in `QINQIN_IMAGE` (or pull `latest`) and redeploy; in Portainer enable *Pull latest image*. With a deployment provider set up, Server admin → Updates does this step for you ([Applying an update](Admin-updates#applying-an-update)).
3. Read the container log of the first start. It tells you when a `qinqin seed` is due; Server admin → Updates lists those packs and has **Run seed**. **Run seed** refreshes the packs you already have; a bundled pack that is new in a release is installed only by `qinqin seed` (Server admin → Health check names it).

Database migrations are embedded in the binary and run automatically at start (`server/internal/db`). They are one-way. **Downgrading is not supported**: that includes running an older image on an upgraded database. Going back needs the backup you took before the upgrade. From v0.14.0 on, a server refuses to start (and `qinqin seed` to run) on a database a newer version migrated, with the log line `the database was migrated by a newer qinqin: it has N migration(s) this binary does not know (up to <version>)`: restore the pre-upgrade backup, or run the newer image again. v0.13.0 and older do not check this and would start on it, so after going back to one of them, restore the backup before you start it.

## Log lines after an upgrade

| Log line | What to do |
|---|---|
| `pack <id>: stored license/attribution/notice differs from <manifest>; run "qinqin seed" to refresh` | The Sources page shows outdated pack terms. Run `qinqin seed` once. The check only reads; nothing changes until you seed, and the line goes away once the stored copies match. A pack it cannot read is skipped with a log line |
| `pack <id>: no licence texts stored; run "qinqin seed"` | The pack was installed before the server kept licence files, so its data package carries only the licence name and attribution. Run `qinqin seed` once: the package gets a new revision with the texts |
| `strokes: installed the bundled stroke data ...` | Normal on the first start of a release with data packages: the stroke-order data became a pack |
| `migration 056: N grammar lesson progress rows became grammar events, N unreadable rows were dropped` | Normal once, on the upgrade that turns grammar lesson progress into study events (#277): each lesson's best score became one run in the study history. Dropped rows were unreadable (bad ids or stamps); nothing to do |
| `WARNING: this database has N user edit(s) and N flashcard(s) ...` (printed by `qinqin seed`) | The database holds data that refers to entries by id; see "From v0.1.0" below |

In the Portainer console the seed is `qinqin seed`; with plain compose `docker compose exec qinqin qinqin seed`.

## Notes per release

### After v0.15.0 (the next release)

The release notes of the next release are collected in
[`docs/releases/NEXT.md`](https://github.com/Elaktrato/qinqin/blob/develop/docs/releases/NEXT.md) until it is cut.

### To v0.15.0

Full notes: [v0.15.0](https://github.com/Elaktrato/qinqin/releases/tag/v0.15.0). Nine migrations run on start (147 to
155); none deletes or rewrites your data, and 149 builds search indexes, which takes a few seconds on a server with
many dictionaries.

- **Run `qinqin seed` once** after the update (`docker compose exec qinqin qinqin seed`). It installs the bundled packs
  that are new in this release (phrasebooks, sayings, words that go together, word families, practice exams, courses
  and decks) and the new pictures of the picture packs; a server installs bundled packs only on its first start
  otherwise. Chinese characters take their everyday reading first only once CC-CEDICT is imported again (the seed, or
  reinstalling it under Server admin → Packs).
- **The new languages come as remote packs.** Korean, Spanish, Lithuanian, Malay, English, French and Italian bring
  their courses, grammar lessons, decks, Starter words, drills and exams with the server; their words, meanings, form
  indexes, frequency lists, levels and example sentences are zips on the `data-2026-12-23` to `data-2026-12-26`
  pre-releases. Server admin → Packs → **Languages on this server** installs a language with **Install**.
- **Updated meaning packs** of German, Spanish, Malay and Korean show as updates under Server admin → Packs; nothing
  changes until they are installed.
- **Natural voices** for German, English, Spanish, Portuguese and Russian (Piper, about 63 MB each) are fetched only
  when an administrator installs one (Server admin → Packs → **Available to install**).
- **The new APK** prints word lists, writing sheets and exam reports; the v0.14.0 APK keeps working and says it lacks
  printing.
- The code is now AGPL-3.0-or-later and qinqin's own content CC BY-SA 4.0 ([Data and licences](Data-and-licences#qinqins-own-licences)).

### To v0.14.0

Full notes: [v0.14.0](https://github.com/Elaktrato/qinqin/releases/tag/v0.14.0). Twenty migrations run on start (127
to 146). New packs are not installed on their own: Server admin → Packs → **Languages on this server** adds Russian,
Portuguese or German (remote packs) or meanings in another language, and Health names each missing bundled pack. The
steps that touch your host:

- **The server no longer runs as root** (#574): it runs as uid 10001 in the container. The first start gives `/data`
  (and `QINQIN_BACKUP_LOCAL_DIR` and the host agent's directory) to that user and logs what it changed; nothing to do
  for a named volume. A bind-mounted data directory your own account owns needs a `chown -R` of what the old server
  wrote in it before the first start; files you mount for the server (a `QINQIN_*_FILE` secret) must be readable by
  uid 10001; a `cap_drop` must keep `CHOWN`, `SETUID` and `SETGID`; under rootless Docker or Podman set
  `QINQIN_RUN_AS=` (empty). Details: [The server's user](Admin-hardening#the-container-and-the-host).
- **A restored server backup needs a `chown`** at the end of its restore, because a backup stores no owner
  ([Restoring a server backup](Admin-backup-and-recovery#restoring-a-server-backup-offline)). The same holds after you
  ran an older image on the data to go back: stop it and `chown -R` before you start the new one again.
- **The host update agent** checks image signatures when cosign is installed: copy the new `qinqin-update.sh` to
  `/usr/local/sbin/` ([The signature check](Admin-updates#the-host-agent)).
- **The first start builds two database indexes** once (#588, #589); on a large server it takes a few seconds.
- **Servers upgraded from v0.12.x or earlier** lack the pitch pack `wiktionary-pitch` (and get the new `glyph-forms`)
  only after `qinqin seed` runs once (`docker compose exec qinqin qinqin seed`).
- **A restored server backup turns scheduled off-site backups off** in its copy (#579): turn the schedule on again in
  Server admin → Backups when the restored server replaces the old one
  ([Off-site backups stay off after a restore](Admin-backup-and-recovery#restoring-a-server-backup-offline)).

### To v0.6.0

- **Read the release notes first** ([v0.6.0](https://github.com/Elaktrato/qinqin/releases/tag/v0.6.0)): this release wipes data that does not convert cleanly, and personal backups made before it no longer restore. Make a server backup before upgrading and a new personal backup after.
- Migrations 044 to 050 run at the first start. 048 to 050 only add tables and columns (conversations, AI examples, profile pictures).
- **Fresh installs only:** the first start creates the administrator `admin` and prints a one-time password in the log ([the bootstrap administrator](Admin-deploying#the-bootstrap-administrator)). An existing instance has users, so nothing is created. If `QINQIN_BOOTSTRAP_ADMIN` is set but empty in your stack, it now means `admin` rather than off; use `off` to switch it off.
- Server backups now include `avatars/` (profile pictures) with the database.
- **v0.3.x clients are no longer supported.** Before you upgrade, open the app online on every device (every browser and every installed copy) and let it finish syncing: a copy of the app from before v0.4.0 may hold reviews it cached offline and never sent, and the upgraded server no longer accepts them from that old copy. Afterwards nothing is lost.
- The old sync form (`GET /api/sync/pull` without `v=2`) is gone and answers 404; scripts use the paged pull ([API access tokens](API-Access-tokens)). The plugin-data routes no longer serve or accept cards, decks, deck settings, limits or FSRS sets under their old `qinqin-flashcards` keys.
- Every installed grammar pack now shows on the Grammar page (manage packs in Server admin → Packs).
- **There are no plugins any more (#199).** Migrations 044 to 047 move the journal's entries, reviews, topic ideas and settings, grammar progress and the core's settings rows into their own tables and the four features' switches into `feature_switches`, then drop `plugin_data`, `plugin_states` and `plugin_registry`. What does not convert cleanly is wiped: admin-registered plugins, the plugin order, rows of other plugins, journal and grammar rows that do not decode, the plugin origin of copied decks. The plugin routes are gone (`/api/plugins…`, `POST /api/admin/plugins`).
- Personal backups made before this release no longer restore (backup format 2): make a new one after upgrading.
- Flashcards rows that a v0.3 binary run on an upgraded database wrote are no longer taken over at start (running an older binary on a newer database stays unsupported).
- `GET /api/admin/packs` (Server admin → Packs) no longer lists sentences imported before v0.2.0 without a registry row. If removing a language answers 409 "sentences from an older pack", the message names each such pack: remove it with `DELETE /api/admin/sentences/<pack>`.

### To v0.5.0

- No database migrations.
- Run `qinqin seed` once to install the new Chinese (≈ HSK) and Japanese (≈ JLPT) grammar packs: the first-start auto-seed runs only on a fresh instance. The old `zh-grammar-demo` pack stays installed until you uninstall it in Server admin → Packs ([Data packs on the server](Admin-data-packs)).
- An open tab of the old app counts both reviews of a changed grade until it is reloaded.

### To v0.4.0

- **Migration 038** moves the flashcards data (cards, decks, deck settings, daily limits, FSRS parameter sets and the active set) from plugin data into typed tables, keeping every card id, review, setting, version and stamp. Nothing is lost; a row no v0.3 client could read stays where it was. Open tabs of a cached v0.3 app keep reading and writing their cards until they are reloaded. Old `/p/flashcards` and `/p/reader` links redirect to `/flashcards` and `/reader`.
- A v0.3 personal backup restores on v0.4, and a v0.4 backup restores on v0.3: that is the way back for a user. Running the v0.3 binary on the upgraded database is unsupported; if it happened, the flashcards rows it wrote are taken over at the next v0.4 start, except changes to rows v0.4 already holds.
- **Migration 039 (data packages).** At the first start the server installs the image's stroke-order pack, then builds the data packages into `/data/packages` in the background: about a minute for Chinese and Japanese on a full seed; the app works meanwhile and Server admin → Packs says "Packages are being built". Plan disk space for them ([Data packs on the server](Admin-data-packs)). Packs installed before this release have no licence files stored: run `qinqin seed` once.
- **The sync pull no longer carries dictionary data.** Scripts that read the lexicon collections (`entries`, `links`, `senses`, `levelMembers`, `dictionaries`, `schemes`, `levels`) from `GET /api/sync/pull` now get 400 `sync_collection_moved` and must download the data packages instead ([API access tokens](API-Access-tokens)).
- **Migration 040** adds each user's interface language (empty: follow the browser).

### Migration 032 (hashed session tokens)

The database now stores only SHA-256 hashes of session tokens and zeroes the pages that held the old plaintext ones (including the write-ahead log once it is checkpointed). Nobody is signed out by it: idle sessions count as used at the upgrade time. **A backup taken before this upgrade still contains the plaintext tokens of that moment**: keep it as private as the database, and delete it once the upgrade is confirmed.

### Migration 024 (pack notices)

Adds a `notice` column to dictionaries, frequency packs and level schemes, empty for every installed pack. The Sources page shows a pack's longer caveats (the HSK lists' terms, the approximate JLPT levels, the Jiten note) from that stored copy, so they stay missing until you seed once after upgrading. The re-seed rewrites only the registry rows whose terms changed.

### The learner time zone (study day)

The release that introduced each account's time zone recomputes XP totals and best streaks from the review log with local days instead of UTC dates, so they can change once by a few points or days; the upgrade day may record one extra `session` event. The first time a user signs in afterwards the web app sends the browser's zone as the default, and that first zone applies to the whole history ([Settings tour](Settings-tour#daily-study)).

### Migrations 018 to 023 (workspaces and the reader)

They run in place and keep all data. 018 rebuilds `workspaces` with an optional `name` and `UNIQUE(user_id, language, name)` (ids unchanged, so events and plugin data still point at their workspace). 019 adds `library_books.workspace_id`: each existing book is linked to its user's oldest workspace of the book's language, and one is created when the user has none. 020 adds bookmarks, 021 highlights. 022 and 023 rebuild `workspaces` and `library_books` with `AUTOINCREMENT`, so the id of a deleted workspace or book is never handed out again (a stale browser tab gets a 404 instead of writing into someone else's new workspace or book).

### From v0.1.0 or an early development database

Entry ids changed with the dictionary rebuild (migration 017 drops the legacy tables and moves no data). There is **no upgrade path for entry data**: start from a fresh data directory (or at least delete `qinqin.db`) and seed again. On an old database the restart and seed succeed without an error, but user edits and flashcards created before keep their old entry ids and point at different entries.

## Related

[Deploying with Docker or Portainer](Admin-deploying), [Troubleshooting](Troubleshooting).

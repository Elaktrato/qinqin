# Architecture overview

How qinqin fits together, for a new contributor: the parts, where each lives and which page or record says more. It describes the code on `develop`. What lives in which folder is on [Project layout](Project-layout); how to build and test is on [Development](Development). The rules of the code's structure are the [architecture records](https://github.com/Elaktrato/qinqin/tree/develop/docs/architecture) (cited below as record 0001 to 0012); the rules every client shares are the [contracts](https://github.com/Elaktrato/qinqin/tree/develop/docs/contracts). Older specs and plans in `docs/superpowers/` are history, not the current state ([its README](https://github.com/Elaktrato/qinqin/blob/develop/docs/superpowers/README.md)).

## The big picture

qinqin is one Go binary with the web app embedded in it, one SQLite database and a data directory. Every client is the web app or talks to the same API.

```text
 Browser / installed PWA      Android shell (apps/android)      Browser add-on (apps/extension)
   web app + service worker     loads the web app from             lookup popup on any page,
            |                   the user's own server              access token, CORS
            |                            |                                 |
            +----------------------------+---------------------------------+
                                         |  HTTPS, /api/...
                         qinqin serve (server/cmd/qinqin)
                  webdist (the embedded SPA)  +  api (the route table)
                                         |
                        domain packages under server/internal
                                         |
             SQLite database (data/qinqin.db)  +  data directory (packs, books, audio, ...)
```

## The server

### The command

`server/cmd/qinqin` is the `qinqin` command: `serve` (the default), `seed`, `adduser`, `recover`, `backup`, `backup-decrypt`, `doctor`, `secret` and `maintenance` ([Backup and recovery](Admin-backup-and-recovery), [Health checks](Admin-health), [Maintenance mode](Admin-maintenance)). `serve` reads its settings from the environment ([Environment variables](Admin-environment-variables)), opens and migrates the database, seeds the bundled packs on a first start, starts the background jobs, builds the API handler (`api.New`) and serves it behind the embedded web app (`server/internal/webdist`). On a signal it stops in order: the HTTP server, the mail queue, the package builder, the API's background jobs, the other workers, and last the database.

### Packages by area

The packages under [`server/internal`](https://github.com/Elaktrato/qinqin/tree/develop/server/internal) own their area's SQL; the `api` package decodes, authorises, calls them and answers, with no SQL of its own (record 0003). The main ones:

| Area | Packages |
|---|---|
| HTTP and security | `api` (routes, handlers, the gates), `secheaders` (browser security headers and the CSP), `intake` (the one way an upload enters), `netguard` (outbound address guard), `ratelimit`, `metrics`, `clienterror` (the web app's reports of uncaught errors), `config` (every `QINQIN_*` variable, read once at start), `randx` (random tokens and ids) |
| Accounts and secrets | `auth` (passwords, sessions, tokens, two-step sign-in), `secretbox` and `atrest` (secrets sealed with `QINQIN_SECRET`), `avatar`, `profiles`, `inactivity`, `defaults`, `branding` (the server's name, logo and legal pages) |
| Groups and community | `groups`, `permissions`, `classes`, `friends`, `safety` (blocking and the interaction check every social route passes), `challenges`, `groupboard` (the weekly group board), `activityfeed`, `journalshare`, `libraryshare`, `shareddecks`, `sharednotes`, `corrections`, `announcements` |
| Study data | `study` (typed study rows), `events` (the append-only study events), `keyed` (the keyed rows store), `studyday`, `stats`, `stages`, `eligibility`, `drills`, `features` (the per-user feature switches, record 0006), `workspaces` |
| Dictionaries and lookup | `lexicon` (the entries), `lookup`, `segment`, `lemma`, `overlay` (a user's edits of shared entries), `search`, `radicals`, `components`, `pinyin`, `pitch`, `conjugation`, `counters`, `origins`, `glyphforms` (ancient script forms), `families` (word families), `sayings` (sayings and idioms), `collocations` (words that go together), `sentences`, `offlinedict` (the offline dictionary files), `recognize` (text from a photo for a lookup) |
| Data packs | `pack` (the manifest and the pack-type table), `packs` (install, uninstall, list), the importers `dict`, `freq`, `levels`, `grammar`, `courses`, `deckpacks` (ready-made decks), `exampacks` (practice exams), `phrasebooks`, `strokes`, `audio`, `images`, `fonts`, `themes`, `lemmapack`, `yomitan`, and `datapkg` (the data packages clients download) |
| Reading and writing | `library` (books, with its text sources in `library/sources`), `readnext`, `journal`, `ai`, `aibudget` (monthly budgets of the server's AI key), `comprehension` (checks the AI's reading questions), `story` (checks an AI story from your due words), `explain` (saved sentence explanations), `hearing` (was a recording understood), `aispeech`, `ankiimport`, `deckexport`, `starter`, `topics` |
| Server administration | `backup`, `offsite`, `doctor`, `storage`, `dashboard`, `overview`, `maintenance`, `update`, `mail`, `i18n`, `helperproc` (runs Tesseract and the speech engine as their own user), `periodic` (the background jobs on an interval), `imaging` (EXIF and resizing for uploads) |
| Database | `db` (open and migrate), `dbx` (shared helpers), `dbtest` (test databases, record 0005), `realdict` (the shipped dictionaries cut down for tests), `model` (domain types shared across packages), `reqmemo` (values remembered for one request), `writehold` (keeps the sync cursor behind long writes) |
| Notifications | `reminders`, `notify` (the inbox), `webpush` |

The one-line description of each package is its `// Package` comment.

### Routes and access

All routes are registered in one place, the route table `routes()` in [`server/internal/api/api.go`](https://github.com/Elaktrato/qinqin/blob/develop/server/internal/api/api.go); a static test fails on any other registration. Each row names the pattern, the handler, its **access** (`public`, `user`, `admin`, `admin-signed-in`, `session`, `group-admin`), its **token rule** (whether an [access token](API-Access-tokens) may call it) and its **ownership**: whose data it reaches (`server`, `self`, `object`, `workspace`, `ticket`, `shared`, `admin`, `group`). Another user's object answers 404, never 403. Around each handler sit the maintenance gate, the group permission gate (the routes in `gatedRoutes`, `permissions.go`), the social guard (`socialRoutes`, `safety_social.go`) and the token gate.

The table is generated into the permission table [`docs/contracts/auth/permissions.json`](https://github.com/Elaktrato/qinqin/blob/develop/docs/contracts/auth/permissions.json), and tests walk it: `gate_test.go` checks each declared access against the handler, `authz_matrix_test.go` calls each route with a second user's real objects. Errors are one coded answer, shown by code (record 0001). The generated pages [API routes](API-Routes) and [API errors](API-Errors) list them all; [API reference](API-Reference) describes them by area, and [Development](Development#when-you-add-a-route) says what to do when you add one.

### Database and migrations

SQLite through the pure-Go driver `modernc.org/sqlite`. The schema is built by the numbered migrations embedded from [`server/internal/db/migrations`](https://github.com/Elaktrato/qinqin/tree/develop/server/internal/db/migrations) (a few with a Go step); every command that opens the database for writing applies the pending ones first. How to add one is in that folder's README. The schema they lead to is the generated [Database schema](Database-schema) page.

Every read-write handle opens with the settings of `db.Params` ([`server/internal/db/db.go`](https://github.com/Elaktrato/qinqin/blob/develop/server/internal/db/db.go)): WAL, a 5 s busy timeout, and `_txlock=immediate`, so every transaction not begun read-only (`sql.TxOptions{ReadOnly: true}`) holds the write lock from its `BEGIN`. Writers take turns at the start of a transaction instead of failing with `SQLITE_BUSY` when one read before it wrote; a transaction that only reads, such as the personal backup export, is begun read-only so it never waits for or blocks writers. `dbx.BeginWrite` takes the lock on any handle and closes the connection when a commit fails; pack imports (record 0008) and other write paths use it. The pool keeps `db.IdleConns()` idle connections (at least 8, 2 per CPU) so bursts of parallel requests reuse their connections, and closes a connection after `db.ConnIdleTime` (5 minutes) unused; the number of open connections is not capped. The handles of `db.Open`, `db.OpenForSeed` and `db.OpenThrough` keep, per connection, the `db.StmtCacheSize` (128) statements they ran most recently, prepared, keyed by their SQL text and kept from their second run on (a text run once, such as one carrying the viewer's id, never pushes a kept one out) (`server/internal/db/stmtcache.go`): a repeated query skips SQLite's parse and plan, which was most of the cost of a small read. Scripts, transaction control, PRAGMA, schema changes and statements with more than `db.StmtCacheMaxParams` (32) parameters (the IN lists and multi-row inserts built per number of values) are never kept, and a statement whose rows are still open is not reused.

### Background jobs and push

`serve` runs its workers under one background context that ends after the HTTP server stops: the mail queue, the session and AI-call janitors, the study reminders (`reminders.Scheduler`), the inbox's held pushes (`notify.Pusher`), the announcement mails, the data package builder and the scheduled off-site backups. The API runs its own background jobs on the same context: the upload stage sweeper, the inactive-account policy, and the long actions a request starts (restores, pack installs, health repairs, updates). Maintenance mode pauses the reminders, the pushes, the announcement mails and the package builds.

Reminders follow record 0011: clients publish facts (`PUT /api/reminders/facts`), the server plans (`reminders.Plan`), and each channel delivers: email through `mail`, web push through `webpush` (VAPID, no third-party SDK), and on Android local notifications scheduled by the shell. See [Reminders](Reminders) and [Notifications](Notifications).

The natural voice follows record 0012: the Go server stays pure Go, and the optional Rust sidecar `qinqin-speech` ([`speech-engine/`](https://github.com/Elaktrato/qinqin/tree/develop/speech-engine)) runs the Kokoro models and the Piper voices through Alpine's ONNX Runtime (and reads the Piper languages' text into phonemes with Alpine's espeak-ng), started per language on first use by the manager in `server/internal/speech/engine` and spoken to over stdin/stdout only. The front ends, the clip cache and the limits are Go (`server/internal/speech`); the packs are fetched from pinned sources by `server/internal/fetchpack` when an administrator installs them. See [Data packs on the server](Admin-data-packs#the-natural-voice-speech-packs).

## The web app

[`apps/web`](https://github.com/Elaktrato/qinqin/tree/develop/apps/web) is a SvelteKit single-page app (adapter-static, `ssr = false`), built into `apps/web/build` and embedded in the binary. The folder rules of `src/lib` (record 0004) are on [Project layout](Project-layout).

### Routing and the feature router

Ordinary pages are SvelteKit routes under `src/routes` (`stats`, `settings`, `entry`, `search`, ...). The core features with a page of their own (flashcards, reader, journal, grammar, scripts, practice, courses) each have one catch-all route, `src/routes/<feature>/[...rest]/+page.svelte`, that renders `FeaturePage` (`src/lib/features/FeaturePage.svelte`) with the feature's page component and the rest of the path. The route imports that page itself, so a feature's code loads with its route only. `FeaturePage` wraps the feature's own page in `FeatureGate`, which shows a notice when the user switched the feature off; the feature's page then parses `rest` itself into its views. The features are listed in `src/lib/features/index.ts` (record 0006), which holds only what the navigation needs, because the root layout's imports are in every first load (`tests/repo/firstLoad.test.ts` keeps feature pages, drills, widgets and the admin console out of it); their widgets and credits are in `src/lib/features/defs.ts`. Settings loads each of its sub-screens on demand: the route's load (`src/routes/settings/+page.ts`) imports the open screen's chunk, so the navigation waits for it and SvelteKit's scroll restore and `#fragment` focus find the screen; Stats is a feature with ordinary routes under `/stats`, and the mistake notebook uses a catch-all route without `FeaturePage`.

`src/lib/routing` holds the rest of the routing: `routeAccess.ts` (which paths need a sign-in, which are open, which are for signed-out visitors), `legacyRoutes.ts` (old URLs such as `/p/<plugin>/...` and where they land now), `pageTitle.ts` and `here.ts`. The page manifest `src/lib/ui/lint/pages.ts` lists every route and the files that make it up; its test fails when a route is added or removed without it.

### API client and state

`src/lib/api` is the client of the server's API: `client.ts` (the session cookie and key, the one observer, coded errors) and one module per area, decoded against the contracts. State follows record 0009: shared state is a runes class built with its dependencies; one app context per tab (`AppContext`, `src/lib/context/app.svelte.ts`) and one session context per signed-in session (`Session`, `src/lib/context/session.svelte.ts`) own every cache, so nothing per-user outlives a sign-out. The study core `src/lib/studycore` holds the study cache, the read model, FSRS and the review outbox.

### Tokens, components, frame and themes

The look is the v0.11.0 redesign. Components paint with theme **tokens** (colour, size, radius and spacing variables) set on `:root` by `src/lib/theme/apply.ts`; the token list and the derived tokens are in [`docs/contracts/themes/`](https://github.com/Elaktrato/qinqin/blob/develop/docs/contracts/themes/README.md). `src/lib/ui` is the component library (every export has a gallery entry, `src/lib/ui/testing/Gallery.svelte`), with lints in `src/lib/ui/lint` that fail on a literal colour or size. `src/lib/frame` is the app chrome: the top bar, the phone bar, the navigation drawer, the workspace and account menus. Themes are data: built-in theme packs embedded in the server (`server/internal/themes/builtin`), packs of type `theme` an administrator installs, and a person's own themes from the theme editor; `src/lib/theme/fallback.ts` is the compiled-in qinqin Day and Night. See [Appearance and themes](Appearance-and-themes).

## Sync and offline

The server is the source of truth; clients keep a copy and send their work back:

- **Pull:** `GET /api/sync/pull?v=2` pages every row changed since a cursor, tombstones included (`server/internal/sync`, `src/lib/sync/pager.ts`). A row a client cannot read is skipped and reported, never the page (record 0002).
- **Push:** study events go to `POST /api/events/batch`, idempotent by their ULID; typed study rows and keyed rows go to `POST /api/sync/push`, last write wins on the edit time (`src/lib/sync/push.ts`).
- **Offline:** the service worker (`src/service-worker/index.ts`, all logic in `src/lib/pwa/sw/`) caches the shell (of the interface catalogues only those of the languages the device used, `shellLanguages.ts`) and the routes `classify.ts` allows, in a partition per credential, so another session finds an empty one; `src/lib/pwa/prepareOffline.ts` fetches what today's session needs; reviews made offline wait in the review outbox (IndexedDB) until they can be sent.

The rules are in the contracts `sync/`, `events/`, `study/`, `keyed/` and `pwa/`, summed up in [the contracts overview](https://github.com/Elaktrato/qinqin/blob/develop/docs/contracts/overview.md#sync-model). For users: [Install and offline](Install-and-offline).

## Data packs and dictionaries

Data is not code: dictionaries, frequency lists, level lists, grammar, courses, sentences, strokes, audio, pictures, fonts, themes and lemmatizer rules arrive as **packs**, each a folder or zip with a `manifest.json` (type, format, language, licence, attribution, notice). One pack-type table (`pack.All`, `server/internal/pack`) and one install path (`server/internal/packs`) handle every type (record 0008). The bundled packs are in `plugins/data/` and are seeded on the first start; administrators install and remove packs on [Data packs](Admin-data-packs). The server also builds **data packages**, versioned zips of a language's lexicon or a pack type that clients download for offline use (`server/internal/datapkg`, `GET /api/packages`). Formats: [Data pack format](Data-pack-format), [Dictionary data model](Dictionary-data-model), the contracts `packages/` and `yomitan/`.

Licences are recorded in four places that tests keep in step: [`LICENSING.md`](https://github.com/Elaktrato/qinqin/blob/develop/LICENSING.md) (the project's licence rules), [`docs/sources.md`](https://github.com/Elaktrato/qinqin/blob/develop/docs/sources.md) (every source and its licence decision), each pack's manifest and `ATTRIBUTION.md`, and the app's Sources page (`/sources`, open to everyone), built from the manifests of the packs a server has installed. Packs with unclear or restrictive licences stay local and gitignored (`plugins/data-local/`). See [Data and licences](Data-and-licences).

## The Android shell and the browser add-on

**Android** ([`apps/android`](https://github.com/Elaktrato/qinqin/tree/develop/apps/android), record 0010) is a Capacitor shell. It bundles only the first-run "Server address" screen and loads the web app from the user's own server, so the app is always the server's version. Native code is added only where a WebView falls short, as Capacitor plugins in `apps/android/android/app/src/main/java/qinqin/shell/`: `QinqinShell` (the server address and system bars), `QinqinNotifications` (local reminders), `QinqinSpeech`, `QinqinFiles`, `QinqinShare` and `QinqinPrint`. The web app reaches them only through `src/lib/native`, and its bridge level is part of `GET /api/version`. See [The Android app](Android).

**The browser add-on** ([`apps/extension`](https://github.com/Elaktrato/qinqin/tree/develop/apps/extension)) is a Manifest V3 extension for Chromium and Firefox with the reader's lookup popup. Its pages and scripts hold only wiring; its logic lives in `apps/web/src/lib/features/reader/addon/`, which it may import only through that folder's `index.ts` (a folder rule checks this), and `scripts/build-extension.mjs` bundles it with the web app's toolchain. It signs in with an access token and reaches the server through CORS on the token routes (contract `addon/`). See [Browser add-on](Browser-Add-on).

## Contracts and how CI keeps the docs honest

[`docs/contracts/`](https://github.com/Elaktrato/qinqin/tree/develop/docs/contracts) holds one folder per area: a README with the rules and JSON fixtures that both the Go and the web tests decode, so a second client can be built from them alone. Start with [`overview.md`](https://github.com/Elaktrato/qinqin/blob/develop/docs/contracts/overview.md). Every change to a contract adds an entry to `docs/contracts/CHANGELOG.md` and raises `ContractVersion` (`server/internal/api/version.go`, served by `GET /api/version`); a Go test fails when the two disagree. See also [API overview](API-Overview#contracts-for-client-implementers).

The workflow `.github/workflows/build.yml` runs the checks that keep the docs true to the code:

- `node scripts/check-sources.mjs`: the pack manifests and `docs/sources.md` agree;
- `node --test scripts/*.test.mjs`: the script tests, among them `scripts/workflows.test.mjs`, the supply-chain rules of the workflows themselves;
- `npm test` in `apps/web`, which runs the repository checks in `apps/web/tests/repo/`: the wiki (every page in the sidebar, every link and anchor resolves, and `node scripts/gen-api-docs.mjs --check`, so [API routes](API-Routes) and [API errors](API-Errors) are current), the README, the architecture records (template, index, and that the paths and names a record cites exist), the contracts (a README row per folder, every fixture decoded by a test, every folder in the overview's read order), the shipped licence texts and the web folder rules;
- `go test ./...`, which includes the route, permission and contract-version fixtures, and `go run ./tools/schemadoc --check`, so [Database schema](Database-schema) is current;
- `go run ./tools/apitypes --check`, so the TypeScript API types generated from the route table (`apps/web/src/lib/api/generated/apiTypes.ts`, #458) are current.

`.github/workflows/security.yml` runs `node scripts/check-licences.mjs` on the npm and Go dependencies against the licence rule of `LICENSING.md`. The jobs are described on [Development](Development#ci).

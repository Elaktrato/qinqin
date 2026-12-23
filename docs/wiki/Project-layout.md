# Project layout

Where things live in the repository ([github.com/Elaktrato/qinqin](https://github.com/Elaktrato/qinqin)). How to build and test: [Development](Development). How the parts fit together: [Architecture overview](Architecture-overview).

| Path | Contents |
|---|---|
| `server/` | The Go server: the `qinqin` command (`cmd/qinqin`: `serve`, `seed`, `adduser`, `recover`, `backup`) and its packages under `internal/` |
| `server/internal/api` | HTTP routes and handlers: they decode, authorise, call a domain package and answer (no SQL here); the route table is in `api.go` |
| `server/internal/workspaces`, `lang` | Workspaces (create, list, rename, delete with everything in them); the language rules and the language registry |
| `server/internal/db` | SQLite access and the embedded migrations: how they are numbered and applied, and how to add one, in [`migrations/README.md`](https://github.com/Elaktrato/qinqin/blob/develop/server/internal/db/migrations/README.md); the schema they build is on [Database schema](Database-schema) |
| `server/internal/pack`, `dict`, `freq`, `packs`, `lexicon` | Pack manifests and the pack-type table, importers (dictionaries, frequency lists, the per-type dispatch), the lexicon store |
| `server/internal/lookup`, `segment` | The lookup engine and the tokenizer |
| `server/internal/datapkg`, `sync` | Data packages (ids, writers, builder, registry) and the paged sync pull |
| `server/internal/auth`, `ratelimit`, `secretbox`, `netguard` | Accounts, sessions, two-step sign-in and tokens; throttling; sealing with `QINQIN_SECRET`; the outbound address guard |
| `server/internal/reqmemo` | Values a request reads over and over (the permission defaults), read once per request and forgotten when it ends |
| `server/internal/periodic` | The one loop every background job on a timer runs in (janitors, reminders, watches): its schedule, its stop, and panic recovery per pass |
| `server/internal/ai`, `journal`, `mail`, `i18n` | AI providers, the journal's storage, photos and OCR, the mail queue and its catalogue (`mail/messages/`), the Go message formatter |
| `server/internal/features`, `keyed`, `grammar` | The feature switches, the keyed rows store, grammar packs and the `grammar` lesson-run event |
| `server/internal/lang` | Language code packs, the language registry and the language profiles (`profile.go`) |
| `server/internal/deckpacks`, `lemmaforms`, `seedchoice` | Ready-made theme decks from deck packs (resolved against the installed dictionaries when asked for); the form index of inflected words (`lemma-forms` packs: Russian, Portuguese, Malay); the study and meaning languages a server installs (Setup, `QINQIN_SEED_LANGUAGES`, the image build's `DATA_LANGUAGES`) |
| `server/internal/groupboard`, `socialmilestones`, `problemreports` | A group's weekly board (computed from the event log; only who is on it is stored); the days the community achievements count; problem reports, the administrators' inbox and its reader keys |
| `server/internal/writehold` | Holds the start of a long writer's stamps so a sync round that begins meanwhile does not skip its rows |
| `server/internal/webdist`, `httpcache` | The embedded web app (strong ETags, the build's precompressed brotli and gzip copies); the shared `If-None-Match` and `Accept-Encoding` helpers |
| `server/internal/speech`, `speechpack`, `fetchpack` | The natural voice ([record 0012](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0012-server-speech-engine.md)): the speech service with its clip cache and limits, the sidecar's manager (`speech/engine`), the Japanese and Chinese front ends (`speech/frontend`, ported from misaki, Apache-2.0), Kokoro tokens and WAV (`speech/kokoro`); the speech pack store; the pinned, checksummed pack downloads (`fetchpack/recipes.json`) |
| `speech-engine/` | The Rust speech sidecar `qinqin-speech` the server starts for the natural voice: jpreprocess NJD for Japanese and Kokoro synthesis through the system's ONNX Runtime (loaded at run time), over stdin/stdout only; the protocol is `docs/contracts/speech/engine.json` ([its README](https://github.com/Elaktrato/qinqin/blob/develop/speech-engine/README.md)) |
| `apps/web/` | The SvelteKit web app (adapter-static, a single-page app); catalogue in `src/lib/i18n/messages/`, the service worker in `src/lib/pwa/sw/`, settings screens in `src/lib/settings/`, the rules of which pages need a sign-in in `src/lib/routing/routeAccess.ts`, core features (flashcards, reader, journal, grammar) in `src/lib/features/`, the language profiles in `src/lib/languages/profiles.ts`, the app and session contexts that hold the app's state in `src/lib/context/` |
| `apps/web/src/lib/` | Folders by owner ([record 0004](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0004-web-folder-rules.md)): `ui/` the generic building blocks, `frame/` the app chrome, `features/<feature>/` the four switchable core features, the other feature folders beside them (`entry/`, `stats/`, `settings/`, `widgets/`, `workspace/`, ...), `components/` only the widgets two or more features share, and logic-only layers with no component (`api/`, `studycore/` (the shared study core: the study cache and read model, events, FSRS schedules, mastery, the study day; it never imports flashcards), `exercises/` (cloze, word salad, tones, writing), `sync/`, `events/`, `routing/`, `auth/`, `languages/`, `i18n/`, `context/`, `native/` (the one door to the Android shell), ...). Nothing loose at the top of `lib/` |
| `apps/android/` | The Android shell: a Capacitor project that loads the web app from the user's own server. `src/firstrun/` is the bundled first-run screen (address rules and verification as tested TypeScript; its colours and en/de/ja/zh-Hans/es/hr/ko/ms words are generated from the web app's fallback theme and catalogue at build time, #405), `android/app/src/main/java/qinqin/shell/` the native side (saved address, the config built at start, the `QinqinShell` plugin) |
| `apps/extension/` | The browser add-on (#58): the Manifest V3 template with its Chromium and Firefox parts, the three entry points (content script, frame page, options page) and their HTML. Its logic lives in `apps/web/src/lib/features/reader/addon/`, which it imports through that folder's `index.ts` only (#406); `scripts/build-extension.mjs` builds it with apps/web's toolchain ([Browser add-on](Browser-Add-on)) |
| `apps/web/tests/repo/` | The checks of the repository itself: the docs, the README, the wiki, the shipped licence texts, the bundle size, the folder rules (`folderRules.test.ts`), the paths `AGENTS.md` names (`agentsDoc.test.ts`) and the file-size budget (`fileSize.test.ts`) |
| `plugins/data/` | Bundled seed packs (dictionaries, the Jiten frequency list, the level lists, the KanjiVG component index, the demos) with their licences and attribution notices; `plugins/data/README.md` documents the formats. The large ones are remote packs, not in git: `remote-packs.tsv` pins them and `make data` downloads them here (gitignored) |
| `plugins/data-local/` | Gitignored: local-only packs with unclear or restrictive licences |
| `plugins/data-strokes/`, `plugins/data-audio/`, `plugins/data-fonts/` | Gitignored: the built stroke pack, fetched audio packs and built font packs |
| `plugins/samples/` | Hand-written samples, not seeded by default: dictionaries `zh-mini` and `ja-mini`, level packs `hsk-mini` and `jlpt-mini` (`qinqin seed --packs plugins/samples`) |
| `docs/contracts/` | The client contracts with their JSON fixtures ([API overview](API-Overview#contracts-for-client-implementers)) |
| `docs/architecture/` | The [architecture records](https://github.com/Elaktrato/qinqin/tree/develop/docs/architecture): the rules of the code's structure and how each is enforced ([Development](Development#architecture-records)) |
| `docs/sources.md` | The data sources and licence decisions |
| `docs/wiki/` | The source of this wiki |
| `docs/releases/` | Release notes, used as the GitHub Release text of each tag |
| `docs/git-flow.md`, `docs/release-checklist.md`, `docs/ROADMAP.md` | Branching, the pre-release browser checklist, the roadmap |
| `docs/superpowers/` | Dated design specs, plans and handoffs of past work: history, not the current state ([its README](https://github.com/Elaktrato/qinqin/blob/develop/docs/superpowers/README.md) lists the latest per version) |
| `Makefile`, `CONTRIBUTING.md`, `CHANGELOG.md`, `.nvmrc` | The check and build targets ([Development](Development#the-makefile)), how to contribute, a pointer to the release notes, the Node version |
| `docker-compose.yml`, `Dockerfile` | The one compose file (plain compose and Portainer) and the image build |
| `.github/workflows/` | `build.yml` (tests, image, release), `codeql.yml`, `security.yml`, `fuzz.yml` and `race.yml` (nightly `go test -race`), the Android checks (`android-unit.yml`, `android-emulator.yml`), `addon-sign.yml`, the build stages (`audio-stage.yml`, `images-stage.yml`, `tessdata-stage.yml` for the vertical Japanese OCR model, `speech-engine.yml`), the pack builds run by hand or by a PR label (`gloss-packs.yml`, `german-packs.yml`, `russian-packs.yml`, `portuguese-packs.yml`, `korean-packs.yml`, `glyph-forms.yml`) and `data-release.yml` for the remote packs, `render-screenshots.yml`, `dependabot-automerge.yml` and `wiki.yml` (publishes `docs/wiki/` to the wiki) |

## Scripts

| Script | Use |
|---|---|
| `scripts/fetch-seeds.sh` | Refreshes the bundled upstream dictionaries (and, through `fetch-jiten-frequency.sh`, the Jiten list: a manual, licence-checked step) |
| `scripts/fetch-kanjivg-components.sh` | Rebuilds the bundled KanjiVG component index from the pinned KanjiVG tag (manual, licence-checked) |
| `scripts/prepare-ids-components.mjs` | Prepares a local-only Chinese components pack from an IDS file |
| `scripts/prepare-level-packs.mjs` | Rebuilds the approximate JLPT kanji pack from Waller's lists in a pinned OpenJLPT clone (kept outside the repository) and the bundled KANJIDIC2 (`--calibrate` prints the evaluation of its gap-fill thresholds) |
| `scripts/prepare-jlpt-words.mjs` | Rebuilds the JLPT word pack `jlpt-words` from Waller's word levels in a pinned OpenJLPT clone (`--openjlpt <dir>`), the bundled Jiten ranks, JMdict, JLPT kanji levels and jōyō kanji and the project lists in `scripts/jlpt-words/` (core words, grammar pieces, anchors; `--calibrate` prints the fits, their agreement with Waller's levels and the checks) |
| `scripts/build-openjlpt-words.mjs` | Builds `ja-sentences-openjlpt` (OpenJLPT's Tatoeba sentences per word) and `ja-glosses-openjlpt` (Waller's short meanings) from the pinned OpenJLPT vocabulary files (`--openjlpt <dir>`, `--check` for staleness; #373) |
| `scripts/prepare-standard-levels.mjs` | Regenerates `joyo-grades` and `tgh-chars` from the bundled KANJIDIC2 and Unihan (no network) |
| `scripts/prepare-kanken-levels.mjs` | Rebuilds the Kanji Kentei pack `kanken-kanji` from the pinned Rust crate `kanji` 2.0.0 (kept outside the repository) and the bundled KANJIDIC2 |
| `scripts/prepare-hsk-syllabus.mjs` | Rebuilds `hsk-words` and `hsk-chars` from the official syllabus PDF's `pdftotext -tsv` output (steps in its header; the inputs are never committed) |
| `scripts/prepare-strokes-pack.mjs` | Builds the stroke-order pack from the pinned `hanzi-writer-data` package |
| `scripts/fetch-kanjivg-strokes.sh`, `scripts/prepare-kanjivg-strokes.mjs` | Build the Japanese stroke pack `kanjivg-strokes` from the pinned KanjiVG checkout |
| `scripts/prepare-font-pack.mjs` | Builds a hanzi/kanji font pack from a pinned upstream face (needs `npm --prefix scripts/fonts ci`) |
| `server/tools/tatoeba` | Builds the example sentence packs `zh-sentences-tatoeba` and `ja-sentences-tatoeba` from a pinned Tatoeba export (`go run ./tools/tatoeba pin`, then `build`, from `server/`; rules in `rules.json`; see [Data and licences](Data-and-licences#example-sentences-tatoeba)) |
| `server/tools/wiktionary` | Converts kaikki.org (wiktextract) extracts of English Wiktionary: the character-origin pack `han-origins-wiktionary` (`go run ./tools/wiktionary pin`, then `origins`, from `server/`) and, for local use, a dictionary pack from any language's extract (`dictionary`); rules in `docs/contracts/origins/`; see [Data and licences](Data-and-licences#character-origins-wiktionary) |
| `server/tools/glosspacks` | Builds the dictionaries in other meaning languages: `jmdict-es` and `jmdict-de` from the multilingual JMdict, `handedict` from HanDeDict (`go run ./tools/glosspacks jmdict` or `handedict`, from `server/`; run by the `gloss-packs` workflow; see [Data and licences](Data-and-licences#dictionaries-in-other-meaning-languages)) |
| `server/tools/germanpacks` | Builds German for Croatian speakers (`dewiktionary-hr`, `de-hr-ai`, `de-frequency`, `de-sentences-tatoeba-hr`) with the inflection tables; run by the `german-packs` workflow ([Data and licences](Data-and-licences#german-for-croatian-speakers)) |
| `server/tools/russianpacks` | Builds the Russian packs (`ru-words` with stress, the English and German meanings, `ru-forms`, `ru-levels`, the theme decks); run by the `russian-packs` workflow ([Data and licences](Data-and-licences#russian)) |
| `server/tools/portuguesepacks`, `server/tools/ptfrequency` | Build the European Portuguese packs (`pt-words`, the meanings, `pt-forms`, the theme decks) and `pt-frequency` with `pt-levels`; run by the `portuguese-packs` workflow ([Data and licences](Data-and-licences#portuguese)) |
| `server/tools/koreanpacks` | Builds the Korean packs (`ko-words`, `krdict-en`, `krdict-es`, the Wiktionary fill-ins, `ko-frequency`, `ko-levels`, the Unihan-built `ko-hanja-chars` and `ko-hanja`) and the `ko-lemma` rule table; run by the `korean-packs` workflow ([Data and licences](Data-and-licences#korean)) |
| `server/tools/datapacks` | The remote packs: `fetch` downloads and checks the pinned zips (`make data`, by study and meaning language), `pack` builds and pins them, `check` rebuilds and compares ([Data and licences](Data-and-licences#remote-packs-release-assets)) |
| `server/tools/apitypes`, `server/tools/schemadoc` | Generate the web app's API types and `docs/api/openapi.json` from the route table (fails on a handler without a doc comment), and the [Database schema](Database-schema) page from the real migrations |
| `server/tools/fakeai` | A local stand-in for an AI provider with canned answers and failures, for trying the AI features without a key (`go run ./tools/fakeai -addr :9000`) |
| `scripts/fetch-audio-kanjialive.sh`, `prepare-audio-kanjialive.mjs`, `fetch-audio-commons.mjs` | The Kanji alive audio pack (used by the image build) and local-only Commons audio |
| `scripts/check-sources.mjs` | Checks that pack manifests (`license`, `attribution`, `notice`) and `docs/sources.md` agree; run in CI |
| `scripts/check-archives.sh` | Checks that the committed seed archives are readable and match the checksum manifest |
| `scripts/gen-api-docs.mjs` | Generates the wiki's [API routes](API-Routes), [API errors](API-Errors), [API endpoints](API-Endpoints) and [API types](API-Types) pages (`--check` fails when they are stale) |
| `scripts/smoke-embed.sh` | Builds the real binary with the real web app and checks it through HTTP (CI) |
| `scripts/smtp-sink.py` | A local mail sink for testing |

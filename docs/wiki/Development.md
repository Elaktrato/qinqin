# Development

Working on qinqin itself: running it from a checkout, the checks CI runs, branches and releases. The repository layout is on [Project layout](Project-layout).

## Prerequisites

Go 1.27.5 or newer (the version in `server/go.mod`; pure Go, no CGO) and Node.js 26 (`.nvmrc`; the `engines` field of each `package.json` says the same, and CI and the Dockerfile use it). Optional: `tesseract` with its language models for offline photo reading (the photo lookup's end-to-end specs need it, with `chi_sim`, `chi_tra`, `jpn` and `jpn_vert`), `python3` for `scripts/smtp-sink.py` and the Jiten conversion.

## Running from a checkout

First get the remote packs, the dictionaries, sentences, frequency and pitch data that are not in git (#421): from
the repository root, `make data` downloads them (about 43 MB, once) into `plugins/data` and checks each by its pinned
SHA-256 ([Remote packs](Data-and-licences#remote-packs-release-assets)). `make install`, `make test` and `make lint`
run it too, and the first start's auto-seed and `seed` warn when a pack is missing.

Run the API; it also serves the embedded web app when one has been built:

```sh
cd server
go run ./cmd/qinqin
```

The first start on an empty data directory creates the administrator `admin` and prints its password once (`bootstrap: initial password (shown once, never again): ...`); sign in with it and choose your own. `QINQIN_BOOTSTRAP_ADMIN=you go run ./cmd/qinqin` picks the name instead (add `QINQIN_BOOTSTRAP_PASSWORD` to choose the password too). To create the admin yourself, start with `QINQIN_BOOTSTRAP_ADMIN=off` and run `go run ./cmd/qinqin adduser --admin --username you` (without `off`, `adduser` adds a second administrator). See [Deploying](Admin-deploying#the-bootstrap-administrator).

The demo and local packs, in a second terminal:

```sh
cd server
go run ./cmd/qinqin seed --packs ../plugins/data
```

Japanese stroke order (and the kana Write mode) needs `scripts/fetch-kanjivg-strokes.sh` (git and Node; it writes `plugins/data-strokes/kanjivg-strokes`). Stroke animations need the stroke pack, which is not committed: `npm --prefix apps/web ci`, then `node scripts/prepare-strokes-pack.mjs --out plugins/data-strokes/hanzi-writer-strokes`, and seed with `--packs ../plugins/data,../plugins/data-strokes` (from `server/`; without `--packs`, run from the repository root, `seed` picks up `plugins/data-strokes`, `plugins/data-audio` and `plugins/data-local` when they exist).

To work on the web app, start its hot-reload dev server in another terminal; Vite proxies `/api` to the Go server on `127.0.0.1:8080`:

```sh
npm --prefix apps/web install
npm --prefix apps/web run dev
```

Speaking feedback (#213, `apps/web/src/lib/speaking/`): `npm --prefix apps/web run speaking-lab` serves a page on its own (no server needed) to record yourself and see the pitch line, the Mandarin tone verdicts or the Japanese downstep; give it a model clip to compare with. localhost counts as secure, so the browser offers the microphone; nothing leaves the page. The lab never enters the app build.

Mail: `python3 scripts/smtp-sink.py --port 2525 --dir ./mail` ([Email, two-step sign-in and security](Admin-email-and-security)). AI without a key: `QINQIN_AI_PROVIDER=fake` (a deterministic test provider that never leaves the server). Without `tesseract` offline OCR shows as unavailable, which is normal.

## Gates

```sh
npm --prefix apps/web run check
npm --prefix apps/web test
npm --prefix apps/web run build
cd server && go vet ./... && go test ./... && go run ./tools/schemadoc --check
node scripts/check-sources.mjs && node --test scripts/*.test.mjs
npm --prefix apps/web run e2e
make lint-web     # ESLint and the Prettier check besides the type checks
make lint-go      # gofmt and golangci-lint besides go vet
make test-race    # go test with the race detector
```

Code style (#410): Prettier formats the web app, the browser add-on and the Android shell's TypeScript and scripts
(`/.prettierrc.json`: tabs, single quotes, no trailing commas, width 120; `prettier-plugin-svelte` for `.svelte`;
`/.prettierignore` leaves out JSON, Markdown, lockfiles, fixtures, screenshot baselines and generated files).
`make format` writes it, `make format-check` checks it. ESLint runs the recommended rules of ESLint,
typescript-eslint and eslint-plugin-svelte (`apps/web/eslint.config.js`, `apps/android/eslint.config.mjs`); the few
left off are listed with their reasons in the config. Go is checked by `gofmt` and by golangci-lint at the version the
`Makefile` pins with `server/.golangci.yml` (errcheck, ineffassign, staticcheck, unused; test files are left to
errcheck's eye). `.editorconfig` sets the basics for every editor. The one commit that formatted the whole tree is in
`.git-blame-ignore-revs`: `git config blame.ignoreRevsFile .git-blame-ignore-revs` makes a local `git blame` skip it.

- A slow opt-in test seeds the real bundled packs and checks lookups against them: `QINQIN_REAL_DATA_TESTS=1 go test ./cmd/qinqin -run RealPacks -v` (from `server/`). The suggested news feeds (`server/internal/library/feeds/suggested.json`) are fetched from the internet by `QINQIN_FEED_CHECK=1 go test ./internal/library/feeds -run SuggestedLive -v` (from `server/`; each must be a feed with items). Other test-only switches: `QINQIN_REQUIRE_TESSERACT=1` (the OCR test fails instead of skipping when the binary is missing; CI sets it), `QINQIN_BIG_TESTS`, `QINQIN_PERF_BUDGET_MS`. `QINQIN_SEGMENT_PREFETCH_DB` and `QINQIN_SEGMENT_PREFETCH_ZH_DB` name databases with the whole shipped Japanese or Chinese dictionaries (the ones `QINQIN_SEGMENT_BENCH_DB` / `_ZH_DB` keep) for the segmenter's batched-versus-unbatched comparison and `go test ./internal/segment -bench BenchmarkSegment`; without them both run on the dictionaries cut down to the text.
- The other slow opt-in tests check real data that is not in git. Each is skipped unless its variable is set; most
  want a database seeded with the bundled packs (`go run ./cmd/qinqin seed --packs ../plugins/data` into a scratch
  data directory, then pass its `qinqin.db`):

  | Variable | Test (from `server/`) | What it checks |
  |---|---|---|
  | `QINQIN_COURSE_DB` (`QINQIN_COURSE_PACKS` another packs root, `QINQIN_COURSE_DUMP` a directory for the filled courses) | `go test ./internal/courses -run 'TestBundledCoursesRealFill\|TestSpecialCoursesRealFill' -v` | The shipped courses fill from the real dictionaries and level lists; every reading text stays within the words its unit reached; every word a specialised course lists is in the dictionary |
  | `QINQIN_GRADED_DB` (`QINQIN_GRADED_DUMP` a directory for the results) | `go test ./internal/library/sources/graded -v` | The graded readers' levels against the full dictionaries and the frequency pack |
  | `QINQIN_STARTER_DB` | `go test ./internal/starter -v` | Every Starter word resolves to its own entry; logs each first meaning for review |
  | `QINQIN_IMAGES_PACKS` (comma list of directories `scripts/prepare-images-pack.mjs` built; `QINQIN_IMAGES_PACKAGES_OUT` copies the packages for the web test `imagesPackage.real.test.ts`) | `go test ./internal/images ./internal/datapkg -v` | Every picture passes the SVG check, every pack imports, the packages stay within their size budget |
  | `QINQIN_OFFLINE_FILES_OUT` (a directory) | `go test ./internal/offlinedict -run TestRealPackSizes -v` | Writes the offline dictionary files for the web's device-size test `deviceSize.real.test.ts` |
  | `QINQIN_SEARCH_BENCH` (`QINQIN_SEARCH_BENCH_DB_ZH` / `_JA` keep the imported dictionaries) | `go test ./internal/search -run Bench -v` | Search import and query times on the full dictionaries |
  | `QINQIN_SEGMENT_BENCH` (`QINQIN_SEGMENT_BENCH_DB` / `_ZH_DB` keep the databases, `QINQIN_SEGMENT_BENCH_DUMP` writes the tokens) | `go test ./internal/segment -run BenchLongChapter -v` | The segmenter's speed and token counts on real text |

  `QINQIN_TEST_DROP_CHILD` and `QINQIN_TEST_HELPER_BIN` are internal to the run-as tests of `cmd/qinqin`, which
  re-run the test binary as a child; never set them yourself.
- Repository checks, in `apps/web/tests/repo/` (the docs, the README, the wiki, the shipped licence texts, the bundle size, the web folder rules of [record 0004](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0004-web-folder-rules.md) in `folderRules.test.ts`, `AGENTS.md` (every path, link and `make` target it names exists, `agentsDoc.test.ts`), the file-size budget of 800 lines per non-test source file in `fileSize.test.ts` (the files over it are allow-listed in `fileSize.allow.json` with a ceiling that may only go down); `npm test` runs them with the unit tests): `cd apps/web && npx vitest run tests/repo/` and `node scripts/gen-api-docs.mjs --check` (every wiki page is in `_Sidebar.md`, every link resolves, the generated API pages are current; every wiki link in `README.md` points at an existing `docs/wiki` page and heading; every architecture record follows the template of `docs/architecture/README.md` and is in its index).
- Test helpers ([record 0005](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0005-test-conventions.md)): a Go test takes its database from `dbtest.Open(t)` (`server/internal/dbtest`; `OpenPath` also returns the file, `File` writes one where the code under test opens it), a copy of a template migrated once per test process; `dbtest.User`, `dbtest.Workspace` and `dbtest.DictPack` are the shared fixtures, and `dbtest.Counting` counts the SQL statements of a performance test. The api tests hash passwords at a lowered argon2id cost (`auth.SetHashCostForTests` in their `TestMain`). Web state lives in one app context per tab and one session per signed-in session ([record 0009](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0009-web-state-model.md), `apps/web/src/lib/context/`): components read it with `useApp()` / `useSession()`, and a web test builds a fresh context from fakes with `apps/web/src/lib/testing/context.ts` (`testContext()`, then `render(Component, { props, context: ctx.context })`); there are no global resets, and `stateModel.lint.test.ts` fails on a `svelte/store` import, an exported `…ForTests` or module-level state outside its allow-list. Web tests build cards, reviews and histories with `apps/web/src/lib/testing/study.ts`; the other test support (the legacy codec mirror, fake caches, DOM setup, a fake study server `studyServer.ts` that counts the requests a read or a write costs, wire keyed rows `keyed.ts`) is in `apps/web/src/lib/testing/` too. No unit test asserts a wall-clock time: performance tests count operations, and a guard test (`noWallClock.test.ts`) fails on a measured duration.
- Concurrent builds in one worktree clobber `.svelte-kit`.

## The Makefile

The root `Makefile` runs the gates above in groups; each target runs the same commands as CI and adds no check of
its own (`make help` lists them). `make quick` is the one target CI does not run: the fast loop while iterating.

| Target | Runs |
|---|---|
| `make install` | `npm ci` in `apps/web`, `apps/android` and `scripts/fonts` |
| `make test` | `node --test scripts/*.test.mjs`, the web and Android unit tests (`npm test`), the font pack script test, `go test ./...` |
| `make quick` | `scripts/quick.sh`: for the files changed against `origin/develop` (committed, uncommitted and new), `npx vitest related --run` on the changed `apps/web` files, `go vet` and `go test` for the packages holding a changed `.go` file, `node --test` for the changed `scripts/*.test.mjs` and the test beside each changed `scripts/*.mjs`; it says what it skipped (`QUICK_BASE=<ref>` compares with another ref) |
| `make test-race` | `go test -race -timeout 60m ./...` (the nightly `race` workflow runs it, `.github/workflows/race.yml`, not every pull request; under the race detector the pure-Go SQLite engine is instrumented too, so the binaries that import whole dictionaries take far longer than the default 10 minutes, about 65 minutes in all) |
| `make lint` | `scripts/check-archives.sh`, `make lint-web` and `make lint-go` |
| `make lint-web` | `make format-check`, `npm run check` in `apps/web` (svelte-check, then `tsc` on the service worker, the e2e suite and the browser add-on's `apps/extension/tsconfig.json`) and `apps/android`, ESLint with no warnings allowed on `apps/web` and `apps/extension` (apps/web's install) and on `apps/android` |
| `make lint-go` | `go mod verify`, `go vet ./...`, the toolchain's `gofmt -l` (fails on any file it lists), golangci-lint at the pinned version (`go run`, built with the toolchain of `server/go.mod`) |
| `make format` / `make format-check` | Prettier writes or checks `apps/web` and `apps/extension` (apps/web's install, with the Svelte plugin) and `apps/android` |
| `make docs-check` | `node scripts/check-sources.mjs`, `node scripts/gen-api-docs.mjs --check`, `go run ./tools/schemadoc --check`, `go run ./tools/apitypes --check`, the repository checks (`npx vitest run tests/repo/`) |
| `make e2e` | The web build, then `npm run e2e` with `QINQIN_E2E_REUSE_BUILD=1` (below; Chromium must be installed) |
| `make build` | The web build and the browser add-on (`node scripts/build-extension.mjs --out dist/addon`) |

CI's `e2e` jobs call `make e2e E2E_ARGS="--shard=<n>/6 --grep-invert=axe.spec.ts"` (one shard each) and
`make e2e E2E_ARGS=axe.spec.ts`; `E2E_ARGS` passes anything to Playwright, so
`make e2e E2E_ARGS=study` runs one spec file. The `test` job calls `make lint-web` and the `go` job `make lint-go`; the
nightly `race` workflow calls `make test-race` (with `QINQIN_REQUIRE_TESSERACT=1`); their other steps run directly, since they split the commands
differently (the `test` job interleaves them with the installs and names the add-on after a release tag). `make test` without Tesseract skips the OCR test that CI requires.

## Browser end-to-end tests

A Playwright suite in `apps/web/e2e/` drives Chromium against the real binary with the built SPA embedded
([record 0007](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0007-browser-end-to-end-tests.md)).
It needs Go and Node, and `npm --prefix apps/web ci` once:

```sh
cd apps/web
npx playwright install chromium   # once per Playwright version; CI adds --with-deps
npm run e2e                        # builds the SPA and the binary, then runs the suite
npm run e2e -- study               # one spec file
npm run e2e -- --headed --debug    # watch and step through
```

- The global setup runs `npm run build`, copies `server/` to a scratch directory, embeds `apps/web/build` and
  runs `go build` (your checkout is not modified), then seeds a template data directory from the tiny packs in
  `apps/web/e2e/fixtures/packs` and adds an admin. The tests take about 20 s with 2 workers; the web build and
  the first Go build add to that. `QINQIN_E2E_REUSE_BUILD=1` reuses the existing `apps/web/build` instead of
  building it (CI sets it after its own web build); `QINQIN_E2E_BINARY=/path/to/qinqin` skips both builds and
  runs that binary (a build with a deliberate mutation, for example).
- Each worker runs its own server on a free loopback port over a copy of the template, with
  `QINQIN_AUTO_SEED=0` and no mail or other network; the AI is the fake provider (`QINQIN_AI_PROVIDER=fake` with a
  throw-away `QINQIN_SECRET`), which never leaves the server. Each test signs in as a new user of its own.
- The natural voice's specs (`tests/natural-voice.spec.ts`, `screenshots/natural-voice.spec.ts`) start servers of
  their own with the fake speech engine (`server/cmd/qinqin-speech-fake`, built by the global setup;
  `QINQIN_E2E_SPEECH_ENGINE=/path` uses another build): it speaks the sidecar's protocol and answers every clip with
  a 0.5 s sine. `e2e/support/speechPack.ts` writes a fake Japanese speech pack of a few text files at test time,
  installed with `qinqin seed --packs` before the server starts; no model, no download, no test-only route. Every
  other server has no speech engine.
- A browser other than the one the pinned `@playwright/test` version installs:
  `QINQIN_E2E_CHROMIUM=/path/to/chrome npm run e2e`.
- On a failure the trace, screenshot and video are kept in `apps/web/e2e/test-results/` (open a trace with
  `npx playwright show-trace <file>`), with each worker's server log (`server-w<N>.log`). `--trace off` skips
  the traces locally.
- The rules: role and text locators, no fixed sleeps (wait for a condition), no retries, data written through
  the API, no network but the local server (a request to any other host fails the test);
  `tests/conventions.spec.ts` checks the sleeps and the retries. `npm run check` type-checks the suite.
- Accessibility (#369): `tests/axe.spec.ts` audits every route as it loads, `tests/axe-states.spec.ts` the states a
  page load never shows (both sides of the cards, the study window, the lookup popup and sheet, menus),
  `tests/axe-packs.spec.ts` the screens that need a real bundled pack (courses overview, phrasebook, a practice exam
  from start to report), and `tests/browser-addon.spec.ts` the add-on's pages. All use `support/axe.ts`: WCAG 2.0/2.1/2.2 A and AA, axe's best
  practices and label-in-name; any finding fails. A new route goes into `axe.spec.ts`'s list, a new dialog, sheet or
  card side into `axe-states.spec.ts`.
- A failure's trace holds the learner's session token and, in the sign-in tests, the password typed: they
  belong to the throw-away instance and die with it, but do not reuse those names or passwords anywhere.

### Phone width

Every screen fits a 360 px phone without scrolling sideways (#296). The guard is
`expectNoSidewaysScroll(page, where)` in `apps/web/e2e/support/layout.ts` (`PHONE` is the 360 × 740 viewport;
`sidewaysOverflow(page)` returns the measurements): it fails when the page widened the phone's viewport, when
`document.documentElement.scrollWidth` (or the body's) is wider than the screen, or when any rendered element or
text reaches past the screen's left or right edge. Content inside a box that scrolls or clips sideways is
bounded by that box (an absolutely positioned element only by its containing block), so a wide table in its own
scroller is fine; the page root's `overflow-x: hidden` does not hide anything. `tests/phone-width.spec.ts` runs
it over every main page, every Settings tab and Admin section, the sign-in pages and Settings → Dictionaries and packs with a
pack whose id, attribution and package line are 120 characters without a space, and shows that a planted
overflow fails it.

The same pages are checked for wrapped action labels (#489): `expectNoWrappedActions(page, where)` (also in
`layout.ts`) fails when a button, link, tab or menu item whose text is at most 12 characters (`SHORT_ACTION`)
renders on more than one line, which in Japanese and Chinese happens between any two characters (変 / 更) when a
long title beside it takes the room. In a flex row the title takes the room the action leaves (`flex: 1;
min-width: 0`, as `PageHead` does) and wraps, so the action keeps its one line.
Only a label squeezed by what sits beside it counts: one that would fit on a line in its container's room (a link in
running text and a label wider than its own grid cell, a tile's, are left out). The same guard fails when a word of a
spaced script (Latin, Greek, Cyrillic, Hangul) in an action or a labelled mark breaks between two letters without
hyphenation although it is narrower than the phone's text column ("Gramma / tik" on the course path); a label that
may have to break a word uses `hyphens: auto` (the page's `lang` picks the dictionary).

- **A new screen adds its path** to `tests/phone-width.spec.ts` (with the data that makes it long or wide), or
  calls `expectNoSidewaysScroll` in its own spec at `test.use({ viewport: PHONE, hasTouch: true, isMobile: true })`.
- Long ids, URLs and other strings without spaces get `overflow-wrap: anywhere`; a flex or grid child that holds
  one gets `min-width: 0`.
- A table sits directly in `<div class="ui-table-scroll" tabindex="0" role="region" aria-label=…>` (`app.css`):
  it scrolls sideways inside it and the box is positioned, so a visually hidden label cannot escape it.
  `src/lib/ui/lint/tableScroll.test.ts` fails on a `.ui-table` without one.

### Screenshot baselines

`apps/web/e2e/screenshots/baselines.spec.ts` (#402, the Playwright project `screenshots`) photographs the core
screens (Home, Study, Cards, Read, Search, an entry, Journal, Progress with Characters, Forecast, Goals, Milestones,
Your week and Your year, Your plan, Community and Friends, Settings → Appearance and layout, the courses overview and a
course, Grammar, Practice, Scripts, the mistake notebook, Sayings, Lookup history, Groups, Profile, Notifications,
Sources, Setup, Server admin as the administrator, and the signed-out sign-in page) in qinqin Day and
Night, and Home in every other theme of the qinqin pack and the first theme of each other bundled pack, at the
360 × 740 phone and at 1280 × 800, and compares each with its PNG in
`apps/web/e2e/screenshots/baselines/<theme>/<screen>.<width>.png`. `npm run e2e` runs them with the rest; CI's
**e2e** jobs fail on a difference and upload the expected, actual and diff images in `e2e-failure-<shard>`.

The shots are deterministic: one learner per worker named `mei`, the theme set through the appearance row, the page
clock started at 2026-12-01 09:30 UTC, `Math.random` seeded, reduced motion, no service worker, the content security policy bypassed (Playwright's capture styles are inline;
every other spec still checks the policy), the web font loaded;
at capture animations stop, the caret is hidden, and `screenshots/capture.css` pins the Chinese, Japanese and emoji
fallbacks to the fonts Playwright's Linux dependencies install, so the same commit gives the same pixels in CI and in
a cloud container. `screenshots/offline.spec.ts` (the offline search, entry, Reader lookup and Settings' "Offline
dictionaries", as `offline-<screen>.<width>.png`) alone lets the service worker run, because an offline page load is
served by it. `screenshots/natural-voice.spec.ts` (Settings' "Natural voice (from the server)", Server admin →
Speech, Available to install and Say it with the natural voice's model wave, as `natural-<screen>.<width>.png`) runs
on a server with the fake speech engine and pack (below), with a stand-in recorder whose take is a fixed WAV. A shot may differ in at most 0.1 % of its pixels (per pixel the default colour distance), room for
font rendering, not for a changed word or colour. deviceScaleFactor 1 keeps the PNGs small.

**A PR that changes a screen on purpose** updates its baselines in the same PR:

```bash
cd apps/web
npm run build                  # the shots are of the built app
npm run e2e:baselines          # rewrites only the baselines that differ (--update-snapshots=changed)
git add e2e/screenshots/baselines
```

and its description names the screens whose baselines changed and why. A changed baseline nobody asked for is a
bug in the PR, not a new baseline. A new bundled theme pack gets a Home baseline the same way (the spec reads the
packs). Only Linux baselines exist: update them in CI's image (Ubuntu with `npx playwright install-deps chromium`)
or a cloud container, never on macOS or Windows.

**Rendering screenshots in CI.** `.github/workflows/render-screenshots.yml` renders on CI's runner, with the same
setup as the **e2e** job, so nobody has to run Playwright on their own machine. Push a branch named
`render-screenshots/<name>` (for example from the PR branch: `git push origin HEAD:render-screenshots/my-screen`);
Run workflow by hand works only once the file is on the default branch. The job commits nothing and has read-only
permissions. It uploads one artifact, `rendered-screenshots`:

- `readme/`: the 13 README gallery images (`<screen>-<width>-qinqin-night.png`), from the Playwright project
  `readme` (`e2e/readme/gallery.spec.ts`). The project exists only with `QINQIN_E2E_README=1`, so `npm run e2e`
  never runs it. The README gallery uses qinqin Night with its default accent, cyan (owner decision, 2026-12-07).
  Its server holds only the bundled CC-CEDICT, Unihan and 通用规范汉字表 packs, none of the test fixtures, and
  `e2e/readme/demo.ts` gives a made-up learner ten weeks of history counted back from the pinned page clock
  (18 November 2026): cards, a second deck and reviews through the sync push, the journal and the book through a
  personal backup restore, which keeps their dates, and three sentences saved from the book. A dozen cards were
  forgotten a few days before, so the session has a queue. The journal's shot has no AI controls: the demo has no
  key (so the AI features are left out), and a fake one is not demo data.
- `baselines/` and `new-baselines.txt`: the baselines that did not exist yet, at their repository paths. They come
  from `--update-snapshots=missing` only, so an existing baseline is never rewritten; the last step fails if one
  changed anyway, and a baseline that differs fails the screenshots step as in the e2e job.

Copy the files you asked for into the branch and commit them yourself; delete the `render-screenshots/` branch
afterwards.

Covered: signing in and out (and a wrong password); registration in open mode; search and adding a word to
study; switching the workspace; a study session mixing two card types (#132) and changing grades with Z and
Back (#131), with the reviews the server stores; the reader popup on hover (desktop; the longest match first,
no stale lookup) and from a selection (phone sheet), and on a phone a long entry in a sheet capped at 60 % of the screen that scrolls
inside, with the word above it; offline study after the service worker cached the app and
today's cards (a deck's reverse cards included), and the sync of each review exactly once, with its grade and
grading time, when back online and after a reload; the phone bottom bar at 360 px (the five places, the Study place and its tiles, on the bottom edge while a
long page scrolls), the top bar's logo link to Home on every page in bottom-bar mode with the page's one h1, and the side menu option of the home page's edit mode (Bottom bar; the old Settings address leads there), kept for the account, and back; a
journal conversation with the fake AI partner (its opening, the lookup popup on a reply, corrections in the
margin, saving it as an entry); AI example sentences on an entry with the fake provider (generating them, the
one without the word left out, keeping one, reporting one, the AI-written mark after a reload); no sideways
scroll at 360 px on every main page, Settings tab and Admin section (above); the first sign-in on a phone with the
CPU slowed down 4x (`tests/first-sign-in.spec.ts`, #352: Home goes quiet within 45 s and stays under 200 API
requests, no main-thread task of 1.5 s, a route change in 5 s and "Offline: ready" in 30 s; the failure message
names the requests or the long tasks), and a long session in the same spec (four rounds over fourteen routes in one
page: event listeners after a garbage collection and live timers do not grow, Home goes quiet afterwards); a first
import that fails at start reloads the page instead of leaving it blank (`tests/boot-retry.spec.ts`, the boot retry
`static/boot/retry.js` loaded by `src/app.html`), also when it is the interface catalogue the root layout loads and
SvelteKit caught the failure (the client hook `handleError` hands it over), and also after earlier pages of the same
tab recovered from one (the retry counts failed starts in a row; a start that worked ends the count, #444).

Not covered, still checked by hand: Firefox and Safari (WebKit), real phones and the installed app (install
prompt, home-screen app, the on-screen keyboard; safe areas are checked by `safe-area.spec.ts` with an emulated
navigation bar, #483), the update bar after a new version, the stroke
animations, writing, tone, sentence and cloze cards, Japanese deinflection in the reader (the fixture has no
rule-table pack), audio, the journal, grammar lessons, Settings → Server admin (users, packs, backup) and the account
backup download, two-step sign-in and email, and anything that looks wrong without failing (layout, colours,
themes) beyond the screens the screenshot baselines cover.

## How the build fits together

`npm --prefix apps/web run build` writes the SPA to `apps/web/build`, with a brotli (`.br`) and a gzip (`.gz`) copy beside each text file (adapter-static's `precompress`) that the server sends to browsers accepting them (`server/internal/webdist/files.go`; the copies add about 5 MB to the binary); the Dockerfile copies that directory into the Go binary (`//go:embed` in `server/internal/webdist`) before compiling. The build also writes `build/service-worker.js` (hand-written, no Workbox; the logic lives in `apps/web/src/lib/pwa/sw/`; its version is `QINQIN_BUILD_ID` or the git hash plus the build time; the Docker image has no `.git`, so its web stage takes the hash from the `COMMIT` build argument, and a build with neither is `nogit`). The app icons are generated by `node apps/web/scripts/make-icons.mjs` and committed. Set the version, commit and build date the binary reports (`GET /api/version` to signed-in users, the text sources' user agent) with `go build -ldflags "-X main.version=1.2.3 -X main.commit=<sha> -X main.buildDate=<RFC 3339>" ./cmd/qinqin` (default `dev`; without the flags commit and date come from the Go VCS stamps when present). The Dockerfile takes them as `ARG VERSION`, `COMMIT`, `BUILD_DATE`; the image job passes the tag without its `v` (`dev` for a build that is not a tag), `github.sha` and the commit date in UTC. The release check reads the GitHub Releases the `release` job creates, so a tag must parse as a semantic version (`v0.7.0`, `v0.7.0-rc1`); the image job fails on a `v*` tag that does not (it would otherwise report `dev`). The Dockerfile quotes each `-X` value, so a value with spaces survives.

The Dockerfile has eight stages: `web` (the SPA and the stroke pack), `build` (the static Go binary), `audio` (the Kanji alive pack; `--build-arg WITH_AUDIO=0` skips it, and `KANJIALIVE_*` build arguments override the pins in `scripts/fetch-audio-kanjialive.sh`), `images` (the picture packs), `kanjivg` (the Japanese stroke pack; `--build-arg WITH_KANJIVG=0` skips it), `tessdata` (the vertical Japanese OCR model; follows `WITH_OCR`), `speech` (the natural voice's speech engine `qinqin-speech`, built from `speech-engine/` with Alpine's Rust 1.100.1 and `cargo build --locked`; `--build-arg WITH_SPEECH=0` skips it) and the Alpine runtime (Tesseract unless `--build-arg WITH_OCR=0`; Alpine's `onnxruntime` and the speech engine at `/usr/libexec/qinqin/qinqin-speech`, with its licence texts in `/usr/share/licenses/qinqin-speech/`, unless `--build-arg WITH_SPEECH=0`; Alpine, not scratch, because the healthcheck needs `wget`). `WITH_SPEECH` is on by default as long as CI's image scan (`security.yml`, which builds with the default) finds no unfixed HIGH or CRITICAL issue in it. Outside Docker, `make speech-engine` builds the engine (Rust 1.100.1; running it needs a system ONNX Runtime 1.30, see `speech-engine/README.md`) and `QINQIN_SPEECH_ENGINE` points the server at it. The image has no `USER`, sets `QINQIN_DATA=/data` and `QINQIN_PACKS`, and runs `qinqin serve`.

**Mascot art.** The flashcards mascot looks for `/mascot/<stage>-<mood>.svg` (stages 1 to 4, moods `sleepy`, `happy`, `proud`, `cheering`) and draws a built-in placeholder when the file is missing. No art is bundled; a build that adds the files under `apps/web/static/mascot/` shows them (the files are embedded in the binary, so they cannot be dropped into a running container).

## Architecture records

The rules of the code's structure (what the API layer may do, where web code lives, how errors are answered and
shown, how unreadable sync rows are handled, test conventions, browser end-to-end tests, core features instead
of code plugins, the natural voice in a sidecar process instead of cgo or the browser) are
written down as architecture records in [`docs/architecture/`](https://github.com/Elaktrato/qinqin/tree/develop/docs/architecture),
each with how it is enforced. The data rules every client shares are the contracts in `docs/contracts/`. Read
the record before changing the structure it covers; an issue that changes a rule updates its record.

## When you add a route

1. Register it in the route table in `server/internal/api/api.go` with its access class, token rule (`noTok` by default) and ownership (`ownSelf`, `ownObject`, `ownWorkspace`, …; the permission table, `docs/contracts/auth/README.md`). Another user's object or workspace answers 404, never 403.
2. Regenerate the fixtures: `UPDATE_ROUTES_FIXTURE=1 go test -run 'RoutesFixture|PermissionsFixture' ./internal/api/` (from `server/`; it writes the service worker's route list and `docs/contracts/auth/permissions.json`); for token rules `UPDATE_TOKEN_ROUTES_FIXTURE=1 go test -run TokenRoutesFixture ./internal/api/` (it writes `docs/contracts/auth/tokens-routes.json`). A route that names an object or a workspace also needs a probe in `authzProbes` (`server/internal/api/authz_matrix_test.go`): a request that names another user's object, which must answer 404. A group route (`ownGroup`, `/api/groups/{id}…`, access `user` or `group-admin`; `requireGroup` / `requireGroupAdmin`) needs a probe at a group the caller is not in (404) and, for a `group-admin` route, one at a group the caller is a plain member of (403).
3. Decide in `apps/web/src/lib/pwa/sw/classify.ts` whether the service worker may cache it offline (default: no).
4. Run `go run ./tools/apitypes` from `server/` (#458). It walks the route table and each handler's source and writes the TypeScript type of every route's 2xx JSON answer and of its JSON request body to `apps/web/src/lib/api/generated/apiTypes.ts` (`ApiAnswers`, `ApiBodies`; routes answering a file or a stream are listed in `ApiOtherRoutes`). `go test ./tools/apitypes`, `make docs-check` and CI fail while the file is stale. A web call names its route as `api()`'s second type argument, `api<Answer, 'GET /api/x/{id}'>(...)`, and the type check then holds `Answer` to the Go answer: it may read less than Go sends, but not a member Go does not always send, nor a non-null value Go can send as null; the type error names the members that differ. `apps/web/tests/repo/apiRoutes.test.ts` fails when a call does not name its route, or names one its method and path do not reach (#593). Only a call that reads the answer as `unknown` and decodes it, or reaches a route of `ApiOtherRoutes`, names none; a call that names a route sends a literal path and a literal method, so a path that depends on a scope (the server's or a group's) is one call per route. A Go type with its own `MarshalJSON` needs its JSON form in `overrides` (`server/tools/apitypes/ts.go`); the tool says so. The same run writes the OpenAPI 3.1 document `docs/api/openapi.json`: the shapes, the route's access, token and owner columns, and the handler's doc comment as its description. The doc comment is required: it starts `handleX serves METHOD /path` (with `?query=` parameters written after the path, which become the query parameters) and then says in at least a few words what the route does, takes and answers; the tool fails on a route whose handler has none.
5. An admin or group-admin route that changes something writes an audit row (`auth.Audit`, with keys from the detail vocabulary in `server/internal/auth/audit.go`), or gets an entry with its reason in `unauditedAdminWrites` (`server/internal/api/audit_sweep_test.go`, #583); `go test` fails until it does one or the other.
6. Run `node scripts/gen-api-docs.mjs` to refresh [API routes](API-Routes), [API endpoints](API-Endpoints), [API types](API-Types) and [API errors](API-Errors) (the endpoints and types pages are rendered from `docs/api/openapi.json`); add finer rules the doc comment cannot hold to [API reference](API-Reference). A new error code goes into `docs/contracts/auth/errors.json` and gets an `apiError.<code>` key in the catalogue.

## When you add a feature or a language

There are no plugins ([record 0006](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0006-core-features-instead-of-code-plugins.md)).
A feature is core code with a switch: its id in `server/internal/features/features.go` (the only list the server
checks; `feature_switches` has no list of ids since migration 055), `docs/contracts/features/switches.json` and
`apps/web/src/lib/features/index.ts`, and its `DEFS` entry (widgets, credits) in `apps/web/src/lib/features/defs.ts`.
A feature with a page gets its route `apps/web/src/routes/<slug>/[...rest]/+page.svelte`, which imports the page
and passes it to `FeaturePage` (`page={XPage}`), so the page loads with its route and not with the first page.
Its data gets typed storage in its own package with a contract. Content is a data pack
([Data pack format](Data-pack-format)).

Web code goes in the folder of its owner ([record 0004](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0004-web-folder-rules.md),
[Project layout](Project-layout)): a feature's components and logic in its feature folder, generic building
blocks in `apps/web/src/lib/ui/`, a widget in `apps/web/src/lib/components/` only once a second feature uses
it, no component in a logic folder and nothing loose at the top of `lib/`. A new route folder names its
feature in `ROUTE_FEATURES` (`apps/web/tests/repo/folderRules.ts`); `folderRules.test.ts` checks the rest.
What every feature reads of studying (the study cache and read model, the event log, the derived FSRS schedules,
mastery and known words, the learner's day, EXP, vacations, levels) is the study core in
`apps/web/src/lib/studycore/`; the exercise rules flashcards share with grammar and the drills (cloze, word salad,
tones, writing) are in `apps/web/src/lib/exercises/`. Flashcard-only code (sessions, queues, grading, hints, the
setup, the optimizer, the card and deck commands) is in `apps/web/src/lib/features/flashcards/`. The core never
imports flashcards (`studyCoreImportFindings`); a new feature such as a drill reads the core and adds its own folder.

Interface text comes from the catalogue (`apps/web/src/lib/i18n/messages/`, [Translating qinqin](Translating-qinqin)),
stored as one file per key area and language (#477): a new key `<area>.part.name` goes into `en/<area>.json`,
`de/<area>.json`, `es/<area>.json`, `hr/<area>.json`, `ja/<area>.json`, `ko/<area>.json`, `lt/<area>.json`, `ms/<area>.json`, `fr/<area>.json`, `it/<area>.json`, `pt/<area>.json`, `ru/<area>.json`, `zh-Hans/<area>.json` and `zh-Hant/<area>.json` with its full name, keys sorted, and a translator note, if it needs one, into
`notes/<area>.json`. A new key area is also added to the closed list in `docs/contracts/i18n/README.md` and
`lib/i18n/keys.ts`, and its English file imported in `messages/en/index.ts`. `npx vitest run src/lib/i18n` checks the
rest (the area of every key, parity with English, no retired key, every key used). Node tools read a whole language
with `readLanguage` from `apps/web/scripts/catalogue.mjs`.

Pages show held data first and refresh it behind (#290). The study cache (`lib/studycore/cache.ts`) answers a
loaded workspace at once and reads a delta round in the background; only a first load, `force`, `full`, a slot
marked stale and a `current` read (`planningView`, `loadRawStudyData`, `loadStudyData`: a write and a page that
schedules plan against the newest rows) wait. The event log (`EventLog.load`) does the same after its 8 s or a
post. A change that the refresh brings reaches the page through `onStudyChange` and `session.events.onChange`, so a
widget that reads either listens to both. A widget loads through `WidgetLoad`
(`lib/widgets/widgetLoad.svelte.ts`): its last value per workspace is held in the session (`SessionCaches.held`),
the loading line is only for a first load, and a failed refresh keeps the value with the quiet `stale` line of
`WidgetCard`. A failed background refresh is in the session's `RefreshReport` (`session.study.refresh`). Home's
layout and widget options are held by `lib/widgets/homeData.ts`, with a device copy per user id that the sign-out
removes. The rule clients follow is "Serving held rows" in `docs/contracts/sync/README.md`.

### Drills

A drill (the conjugation trainer, counters, tone pairs, look-alikes) plugs into the Practice feature
(`apps/web/src/lib/features/practice/`): its definition (`DrillDef` in `types.ts`: title, description, the languages
it applies to, its candidate items, a label per item, its question component, optionally an overview on the Practice
list) goes into `DRILLS` in `drills.ts`, and its languages into `DRILL_LANGUAGES` in `applies.ts` (the navigation reads
them without loading the drills; the definition takes `appliesTo` from there); its id into `DRILL_IDS`
(`apps/web/src/lib/studycore/drills.ts`), Go `drills.IDs` (`server/internal/drills/drills.go`) and the contract's
`registry` (`docs/contracts/drills/drills.json`), and its activity words into `DRILL_WORDS` in
`apps/web/src/lib/activity/sources.ts` (checklist: `docs/contracts/drills/README.md`, "Adding a drill"). The framework
does the rest: the list, the rounds and the weakest round, the `drill.<id>` events through the outbox, the FSRS
schedule of each item, EXP, the streak and the activity rule. A question component is not remounted between items (a
typed answer keeps focus and the phone keyboard), calls `onAnswer({mode, grade})` once per item, and shows readings only
through the romanisation helpers. The tone-pair drill (`practice/tonePairs/`, #180) is the first registered one;
the measure-word and counter drills (`practice/counters/`, #179) are three drills over one question component and
two routes, with their rules in `docs/contracts/counters/`; the look-alike drill (`practice/lookAlikes/`, #228) bundles its
sets as web data (a lazy chunk) and adds its own payload members after the grade (`onAnswer({mode, grade, extra})`);
the sample drill (`practice/sample/`) is the test harness: set
`localStorage["qinqin.dev.drills"] = "sample"` in a browser to see Practice with it (`e2e/tests/practice.spec.ts`);
its events count nowhere on the server. `schedule.json` and `pick.json` are written by
`node scripts/contracts/gen-drills-fixtures.mjs` (`--check` in the web tests).

A language is a profile: a row in `docs/contracts/languages/profiles.json` and the same row in
`server/internal/lang/profile.go` and `apps/web/src/lib/languages/profiles.ts`, then its data packs, and reading
code only when the profile names something new (`docs/contracts/languages/README.md`, "How to add a language").
Availability checks ask the profile (`docs/contracts/languages/README.md` says which member decides what), not `language === 'zh'`; what remains language code is reading code (pinyin, kana, fonts, audio, the online-library sources) and the Chinese-only data notes.

**Readings and hidden romanisation (#284).** A learner may hide romaji, pinyin or bopomofo per workspace
(`settings/README.md`, key `romanisation`; one rule, `isReadingShown`, in `apps/web/src/lib/languages/romanisation.ts`).
Every screen that shows a reading follows it, new screens included (drills, course lessons, sentence cards, the
browser add-on): render a typed reading through `ReadingText` (or the flashcards' `ReadingTable`), which hide a
hidden type, and ask `useRomanisation()` (`apps/web/src/lib/languages/useRomanisation.ts`) for anything else:
`roman.shown(readings)` for a list, `roman.shows(type)` for one, `roman.text(value, language)` for a plain reading
string (typed by its script). While the first workspace list is loading (`workspaces.loading`), `useRomanisation()`
shows no romanisation at all, so a page that paints first never shows a reading the learner hid. A hidden reading the learner asks for is a hint (on a card, the `romanisation` hint
kind). The guard `apps/web/src/lib/languages/romanisation.lint.test.ts` scans the markup of every component for the
known reading fields: a new component that prints one must use the helper and be added to its `RENDERERS` list, and a
new reading field goes into `READING_FIELDS` (`romanisationGuard.ts`). Tone colours and furigana keep their own
switches.

## CI

`.github/workflows/build.yml` runs on pushes to `main` and `develop`, on `v*` tags and on pull requests into `main`, `develop` and the integration branches (`feature/**`). A newer push to a pull request cancels the run of the commit before it; a push to `main`, `develop` or a tag never cancels a running one. A **changes** job decides whether a pull request changes only documentation (everything under `docs/` but `docs/contracts/`, a top-level Markdown file, an issue form): then **e2e** and **addon** are skipped (a skipped check counts as passed) and **test** and **go** still run, because the repository guard tests and the Go tests read the wiki. Pushes and runs by hand run every job.

1. **test**: source and script checks (`check-sources.mjs`, `node --test scripts/*.test.mjs`), the seed archive check (`scripts/check-archives.sh`), `make lint-web` (type checks, ESLint, the Prettier check), the web tests with coverage (`vitest run --coverage`: a table by area in the job summary, no threshold, `scripts/coverage-summary.mjs`, #416), the Android first-run screen tests, the font pack script test, the web build, the browser add-on build, and the embed smoke test (`scripts/smoke-embed.sh`: the real binary with the real SPA, asserted through HTTP).
2. **go** (beside `test`): `make lint-go` (`go mod verify`, `go vet`, `gofmt`, golangci-lint) and `go test -coverprofile ./...` with Tesseract installed and `QINQIN_REQUIRE_TESSERACT=1` (coverage by package in the job summary, no threshold, #416), the schema page check (`go run ./tools/schemadoc --check`) and the generated API types check (`go run ./tools/apitypes --check`, #458).
3. **e2e (1/6 … 6/6, axe)** (beside `test`, seven runners): each sets up with `.github/actions/web-browser-setup` (Node, Go, `npm ci`, Chromium cached per Playwright version; its system libraries and Tesseract are installed every run from `.deb` files cached per runner image, #416, #844),
   builds the web app and runs its part of the browser end-to-end suite (`npm run build`, then `npm run e2e`; above):
   the six shards run Playwright's `--shard=<n>/6` of every spec but `axe.spec.ts`
   (`make e2e E2E_ARGS="--shard=<n>/6 --grep-invert=axe.spec.ts"`), the screenshot baselines included, and **e2e (axe)**
   runs `axe.spec.ts` alone (`make e2e E2E_ARGS=axe.spec.ts`). `--shard` splits by test count into consecutive runs,
   and the axe spec's eleven tests (12.5 minutes, three of them about 3 minutes each) made whichever shard held them
   twice as long as the others (#477). Four shards, not three, since #819: the second of three took 20 to 22 of its
   30 minutes, and a slow setup ran it out of time. Six since the French, Italian, Portuguese and Russian interface
   added four phone-width projects, which ran the second of four out of its 30 minutes. On a failure the traces, screenshots (and the
   baselines' expected, actual and diff images), videos, the HTML report and the server logs are uploaded as the
   `e2e-failure-<n>` (or `e2e-failure-axe`) artifact, kept 7 days. The **e2e** check, the one develop's ruleset
   requires, gathers the five: it passes only when all of them passed, or when **changes** skipped them on a documentation-only pull request.
4. **addon** (beside `test`, #406): the browser add-on's own gate, a named check on every pull request: the add-on's
   unit tests (`lib/features/reader/addon`, and the vitest project `addon` for `apps/extension/src`'s own background
   and WebExtension adapter, #416) and the folder rule that keeps `apps/extension` on `lib/features/reader/addon/index.ts`, the build
   test (it fails if it was skipped) and `browser-addon.spec.ts` with the unpacked add-on in Chromium. A redesign
   PR that breaks the add-on fails here by name.
5. **image** (pushes to `main` and `v*` tags only, after `test`, `go`, every `e2e` shard and `addon`): builds the image, scans it with Trivy (a HIGH or CRITICAL finding with a fix available stops the job before anything is pushed), then pushes `ghcr.io/elaktrato/qinqin` with the tags `latest` (from `main`), the version tag and `sha-<commit>`, with BuildKit's SBOM and provenance attestations, and keeps an SPDX and a CycloneDX SBOM as the `image-sbom` artifact. A release tag that is not semver fails here.
6. **release** (`v*` tags only, after the image): creates the GitHub Release `qinqin <tag>` as a **draft**, with `docs/releases/<tag>.md` as its text when that file exists and GitHub's generated notes otherwise, and attaches the add-on zips, `SHA256SUMS` and the image SBOMs (`qinqin-<tag>-image.spdx.json`, `qinqin-<tag>-image.cdx.json`). A tag with a hyphen becomes a pre-release. A re-run for a tag that already has a release only replaces those files.

The Android APK is **not built or signed in CI**. The owner builds it on their own machine with `apps/android/scripts/release-local.sh <tag>`, uploads it to the draft release and publishes it ([release checklist](https://github.com/Elaktrato/qinqin/blob/develop/docs/release-checklist.md)); the keystore never leaves that machine and GitHub holds no signing secret. Pull requests that touch the shell still run the emulator workflow (`android-emulator.yml`; a newer push to the pull request cancels its run), and `android-unit.yml` runs the shell's Java unit tests (`./gradlew testDebugUnitTest`, no emulator, a few minutes) on every pull request that changes `apps/android/**` (#416).

`.github/workflows/tessdata-stage.yml` builds only the `tessdata` stage (the pinned `jpn_vert` model, #152) and reads `server/internal/journal/testdata/vertical-ja.jpg` with it on Alpine's Tesseract, on the same triggers. CI's Go job installs `tesseract-ocr-jpn-vert`, so the vertical reading test runs for real there (`QINQIN_REQUIRE_TESSERACT=1`), and the Chinese and Japanese models (`tesseract-ocr-chi-sim`, `-chi-tra`, `-jpn`) for the photo lookup's sign fixtures (#467); the e2e shards install the same, so the photo lookup's specs read the signs for real.

`.github/workflows/render-screenshots.yml` runs on pushes to `render-screenshots/**` branches and renders the
README gallery and the missing screenshot baselines as an artifact ([Screenshot baselines](#screenshot-baselines)).

`.github/workflows/audio-stage.yml` builds only the Dockerfile's `audio` stage on pull requests that touch the Dockerfile, `.github/` or the audio scripts, weekly, and by hand, so a broken pin or an unreachable `media.kanjialive.com` shows before release day.

`.github/workflows/race.yml` runs every Go test with the race detector (`make test-race`, with Tesseract and `QINQIN_REQUIRE_TESSERACT=1`) nightly and by hand; every run tests `develop`, whichever branch it is started from. It is not a pull request check: under `-race` it takes about 65 minutes. A red run there is a real data race (or a timing bound that needs the race build's slack) to fix on `develop`.

### Supply chain

`.github/workflows/security.yml` (#327) runs on the same pushes and pull requests, daily and by hand:

- **go**: `go mod verify`, then `govulncheck`, which fails on any vulnerability with a call path from qinqin's code (the module and package-level findings are only listed), and the licences of every Go dependency (`go-licenses`).
- **npm** (`apps/web`, which also builds the add-on, `apps/android` and `scripts/fonts`): `npm ci --ignore-scripts`, `npm audit signatures` (registry signatures and provenance), `npm audit` failing on high and critical advisories (dev dependencies included: they run in CI), and the licences in the lockfile.
- **gradle-wrapper**: the committed `gradle-wrapper.jar` is an official Gradle release; the wrapper's `distributionSha256Sum` pins the Gradle download.
- **image**: the Docker image (without the data downloads, which are data, not software) scanned by Trivy; HIGH and CRITICAL with a fix available fail. On a pull request it runs only when the pull request changes what goes into the image (the `Dockerfile`, `.dockerignore`, `server/go.mod` or `go.sum`, `speech-engine/`, the accepted findings, `vuln-gate.mjs` or `security.yml`; the `changes` job decides, and a skipped check counts as passed, #416); pushes, the daily run and a run by hand always scan, so a new advisory against an unchanged image still shows within a day.

The emulator workflow also writes the Maven dependencies the APK ships (`releaseRuntimeClasspath`) as Gradle lock state (a CI-only init script, `.github/gradle/`), checks that the lock state holds nothing else and is not empty (`vuln-gate.mjs lockfile`), and scans it with Trivy, after the emulator run so a finding never hides the test results. Gradle's own tooling (the Android Gradle plugin, lint, the unified test platform) is not scanned: it never reaches a phone, and its fixes come with plugin updates, which Dependabot proposes.

`.github/workflows/codeql.yml` runs GitHub's CodeQL code scanning on the same pushes and pull requests, weekly and by hand, one job per language: **go** (`go build ./...` in `server/` with the Go version of `server/go.mod`'s go line), **javascript-typescript** (the web app, the add-on, the Android shell's web side and the scripts) and **java-kotlin** (the Android shell's Java); the last two are extracted without a build, so no web build or Android SDK is needed. `.github/codeql/codeql-config.yml` leaves out `docs/superpowers/`, the data packs and build output. Findings are code scanning alerts in the repository's Security tab and show on the pull request, where the code scanning check fails on new alerts at the severity set in the repository's code scanning settings. A newer push to a pull request cancels its run in progress; a push to `main` or `develop` never cancels a running one.

**Accepting a finding.** Add it to `.github/vulnerability-exceptions.json`: the id (GHSA, CVE or GO id), the scope (`go`, `image`, `gradle` or `npm:<directory>`), the package, the severity, why it does not affect qinqin, the date added and a `review_by` date. Past that date the check fails until someone renews the entry with a fresh reason or removes it; an entry nothing needs any more is reported. `scripts/vuln-gate.mjs` applies the policy and turns the `image` and `gradle` entries into Trivy's ignore file.

**Licences.** `scripts/check-licences.mjs` allows permissive licences (MIT, ISC, BSD, Apache-2.0, 0BSD, BlueOak, CC0, Unlicense, Zlib, CC-BY-4.0), MPL-2.0 and Python-2.0 only in development dependencies, and `hanzi-writer-data` (Arphic, a separate data pack) by name. A dependency with another licence, or none, fails ([Licensing](https://github.com/Elaktrato/qinqin/blob/develop/LICENSING.md)).

**Pinning.** Every action is pinned to a full commit SHA with its version in a comment, every base image in the `Dockerfile` (and the `# syntax=` frontend) by digest, and the lockfiles are installed with `npm ci` and `go mod verify`. The repository's composite actions (`.github/actions/`) follow the same rules. Every workflow declares least-privilege `permissions:` per job and a timeout; checkouts keep no credentials; nothing a pull request runs gets a secret; `pull_request_target` is not used. `scripts/workflows.test.mjs` (part of `node --test scripts/*.test.mjs`) fails a branch that breaks one of these rules.

**Updates.** Dependabot (`.github/dependabot.yml`) opens grouped pull requests against `develop` every Monday for the Go modules, the three npm lockfiles, the Gradle build, the Dockerfile's base images and the actions: one for the minor and patch updates of each, majors one by one, after a cooldown of a few days (a hijacked release is usually pulled by then).

`.github/workflows/wiki.yml` publishes `docs/wiki/` to the GitHub wiki on pushes to `main` that change `docs/wiki/`, and by hand from any branch (Run workflow). It needs the repository secret `WIKI_TOKEN`; without it the job prints a notice and succeeds without publishing (`docs/wiki/README.md`).

## Branches and releases

The repository follows git-flow (`docs/git-flow.md`):

| Branch | Purpose |
|---|---|
| `main` | Production. Every commit is a released state, tagged `vX.Y.Z`. Never committed to directly |
| `develop` | Integration. Finished features land here |
| `feature/<name>` | One feature or change, from `develop` back into `develop` |
| `release/<version>` | Release stabilisation, from `develop` into `main` (plus the tag) and back into `develop` |
| `hotfix/<version>` | An emergency fix, from `main` into `main` (plus the tag) and back into `develop` |

Pull requests are merged with merge commits only (no squash or rebase), so git-flow's merge topology stays intact. Before tagging, walk through `docs/release-checklist.md` in a real browser and write `docs/releases/<tag>.md`; pushing the tag then publishes the image and the GitHub Release.

## The wiki

These pages are generated from `docs/wiki/` in the repository; edit them there, never on the wiki (`docs/wiki/README.md` explains publishing).

After adding a migration under `server/internal/db/migrations`, run `go run ./tools/schemadoc` from `server/` to refresh [Database schema](Database-schema); it replays every migration into a temporary database with the server's migrator, and `--check` (CI, and `go test ./tools/schemadoc`) fails when the committed page is stale.

## Android app

`apps/android` is a Capacitor project (the shell, [record 0010](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0010-android-shell-and-native-bridge.md)). It needs Node, JDK 21 and the Android SDK (platform 37, build-tools 36; `ANDROID_HOME` set, licences accepted; the Android Gradle Plugin installs a missing platform itself). Gradle comes with the project (`./gradlew`). The toolchain: Capacitor 9, the Android Gradle Plugin 9.5, Gradle 9.9; compileSdk 37, targetSdk 37 (Android 17, #459), minSdk 26 (Android 8.0). Targeting 37 means the shell must hold Android 17's local network permission (`ACCESS_LOCAL_NETWORK`) to reach a server on the home network, its WebView included: the first-run screen asks for it when the address is private (the same rule as plain http: `isPrivateHost` in `src/firstrun/address.ts` and `ServerStore.isPrivateHost` in Java), and `MainActivity` sends a saved private server to that screen while the permission is missing (`LocalNetwork.java`, `src/firstrun/localNetwork.ts`). Below Android 17 the permission does not exist and the shell reports it as granted, so the CI emulator (API 34) runs the old path; the emulator driver checks that answer. The permission itself is tested on an Android 17 phone or emulator by hand (allow, refuse, revoke later, a public https server with it refused). Android Studio 2026.1.4 or newer opens it (Capacitor 9 asks for that version).

```sh
cd apps/android
npm ci
npm test                 # address and verification rules, first-run screen (vitest)
npm run check            # tsc
npm run assemble         # builds the first-run screen, cap sync, ./gradlew assembleDebug
# the APK: android/app/build/outputs/apk/debug/app-debug.apk
cd android && ./gradlew --no-daemon testDebugUnitTest   # JVM tests
./gradlew --no-daemon assembleMinified                  # (in android/) R8 shrinking as in the release, debuggable
```

The release build is shrunk by R8 (code and unused resources). Capacitor's consumer rules keep its plugins, and
`android/app/proguard-rules.pro` keeps the shell's own package. The emulator job installs the `minified` build type
(the release's shrinking and renaming in a debuggable build signed with the debug key), so a keep rule that is missing
fails there before a release. Being debuggable, it skips R8's optimizations; those run only in the release build.
Not shrunk: the debug build. A class found only by reflection needs a keep rule in `proguard-rules.pro`.

The emulator job's driver (`apps/android/e2e/drive.mjs`, run by `android-emulator.yml`) attaches to the WebView
over DevTools. The emulator image sometimes relaunches the activity on its own; the driver counts the relaunches
in logcat and, when one came after it attached to the page in use, attaches to the new page before the next step,
or runs a step whose page died once more (`e2e/recover.mjs`). When a step waits in vain for the page to change, its
error and `numbers.pageState` in `e2e-out/summary.json` hold the page's path, text, worker state, a timed probe
through the service worker and around it, the DevTools targets and a one-line reading (`e2e/diagnose.mjs`).

Android Studio opens `apps/android/android`. The package id and the launcher name are in `apps/android/identity.json` (a placeholder until the owner confirms them); a local build's version is `apps/android/package.json`'s with versionCode 1; a release build takes both from the tag. Signing keys are never in the repository or in GitHub: the owner signs on their own machine with `apps/android/scripts/release-local.sh vX.Y.Z` (needs `JAVA_HOME`, `ANDROID_HOME`, a local keystore given by `QINQIN_KEYSTORE_FILE` and `QINQIN_KEY_ALIAS`; it asks for the passwords; the script's header explains everything), which writes `dist/qinqin-<version>.apk`, its `.sha256` and the R8 mapping `qinqin-<version>-mapping.txt` (kept, not uploaded) ([Android](Android#install)).

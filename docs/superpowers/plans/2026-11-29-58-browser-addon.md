# #58 — browser add-on: any website as a reader-like lookup session (2026-11-29)

Issue #58, with the owner decisions of 2026-11-26 (v0.9.0 plan §4 and §6). A Manifest V3 add-on for Chromium
browsers and Firefox, built from one codebase and the web app's own lookup code, installed by hand (no store).

## What

- **Hover lookup on any page.** Hold the trigger key (default Shift) and hover a word: the reader's lookup popup
  opens beside it, with the reader's nested lookups (Shift+hover inside a popup), word state line, "Add to deck"
  (with the page sentence as the example), "I know this", "Save this sentence" and "Reading card".
- **Only the hovered sentence leaves the page.** The content script cuts the sentence around the hovered character
  (the reader's sentence rules) and hands only that sentence and the offset to the add-on's frame. The frame sends
  the server what the reader sends: 12-code-point lookup windows, and the sentence when the learner adds it.
  No URL, title or other page text is sent.
- **Sign-in with a personal access token** (#83), revocable on the server's Account page; never the password.
- **Settings:** server address, token, lookup workspace (the study language), trigger key.
- **Server:** CORS for the add-on's origins on the token-usable routes only, configured by
  `QINQIN_EXTENSION_ORIGINS`.
- **Release:** `node scripts/build-extension.mjs` writes `qinqin-addon-chromium-<v>.zip` and
  `qinqin-addon-firefox-<v>.zip` with `SHA256SUMS`; CI builds them and a `v*` tag attaches them to the release.

## Shape

- `apps/extension/`: the manifest template, the three entry points (content script, frame page, options page),
  their HTML. Entry points import only `$lib/...`: everything with logic lives in the web tree, under its lints.
- `apps/web/src/lib/features/reader/addon/`: the add-on's modules — settings, the page-text walk and sentence cut,
  the trigger key, the frame protocol, the transport (the API's `/api/` paths sent to the learner's server), the
  frame's popup host over the reader's `HoverLookup`, `PopupStack` and `PopupPointer`, and two thin components
  (`AddonFrame.svelte`, `AddonOptions.svelte`).
- The reader's popup views take a `PopupHost` (what they call on the controller) instead of the whole
  `LookupController`, so the add-on's host can drive them.
- `scripts/build-extension.mjs`: Vite builds with apps/web's toolchain (no second install), the per-browser
  manifests, the zips (a small store-only zip writer) and the checksums.
- `docs/contracts/addon/`: the token scope, the CORS rule, the origin syntax, the routes the add-on uses and the
  frame message shapes, with fixtures decoded by Go and web tests. Contract 53 (52 went to a #299 follow-up).

## Tasks

1. Plan (this file).
2. Contract `addon/` and the server: `ParseExtensionOrigins`, `WithExtensionOrigins`, the CORS layer in
   `handler()`, `QINQIN_EXTENSION_ORIGINS` in `serve`; Go tests (fixtures, preflight, 401 with CORS headers,
   noTok routes get no CORS, unknown origins get nothing).
3. Web: `sentenceSpan` (sentence.ts), `PopupHost`, and the `addon/` modules with unit tests (settings, page text,
   trigger, protocol fixture, transport, popup host).
4. The extension: entry points, frame and options components, `scripts/build-extension.mjs` with node tests.
5. e2e: load the unpacked build in headless Chromium (`launchPersistentContext`, `--load-extension`), sign in with
   a token on the options page, Shift+hover a word on a served page, see the popup, add it to a deck, check the
   card and its sentence on the server.
6. Docs and CI: wiki page `Browser-Add-on.md`, README, release notes draft, CI build of the zips and the release
   upload.

## Rulings

- Ruling: the add-on uses an ordinary personal access token with scope `write` and no workspace limit — the reader's
  "add to deck" needs `POST /api/sync/push` and the study pull, which are `wsNone` routes a workspace-limited token
  may not use — cost if wrong: a learner who wants a workspace-limited token for the add-on gets a clear
  `token_workspace` error on the options page; narrowing needs per-route `wsQuery` work, not a format change.
- Ruling: no route's token rule changes. The add-on uses only routes that already accept a token (listed in
  `addon/routes.json`; a Go test fails when one of them is `noTok`). `GET /api/auth/me` stays session-only (the
  tokens spec ruled it); the options page checks a token with `GET /api/workspaces`, as the spec says scripts do —
  cost if wrong: one more route row later.
- Ruling: CORS is a server configuration, `QINQIN_EXTENSION_ORIGINS`, not an admin setting — the allowed origins
  are a deployment fact like `QINQIN_TRUSTED_PROXIES`, and a setting would need a table, a route and a UI for a
  rule only an operator should change — cost if wrong: a Firefox learner on a hosted server asks the operator to
  add their origin (documented).
- Ruling: the value is a comma list of exact origins, `chrome-extension://<32 letters a–p>` or
  `moz-extension://<UUID>`; anything else (a web origin, a wildcard, `*`) refuses to start. Unset means the
  add-on's own Chromium origin (`chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg`, fixed by the public key in
  the Chromium manifest); `none` means no CORS at all — cost if wrong: one origin that only the shipped add-on
  (or an add-on copying its public key, which the learner would have to install) can have, and every request still
  needs a token; no cookie exists on this server, so CORS adds no ambient-credential risk.
- Ruling: CORS headers are only sent on routes whose token rule is not `noTok` (the token surface), to an allowed
  origin, with `Vary: Origin`; no `Access-Control-Allow-Credentials` (bearer tokens only). A preflight for a
  `noTok` route, an unknown route or a disallowed origin gets no CORS headers (the browser refuses), never a 204 —
  cost if wrong: a new add-on feature on a `noTok` route needs its token rule first, which is the point.
- Ruling: Firefox gives every installation its own random `moz-extension://<UUID>` origin, so Firefox learners
  add theirs to `QINQIN_EXTENSION_ORIGINS`; the options page shows the add-on's own origin to copy — cost if wrong:
  one extra step for Firefox until store signing gives a fixed id (still a random UUID: Firefox never exposes a
  stable origin), so this stays.
- Ruling: the private key behind the Chromium manifest's `key` was generated for this issue and discarded; only the
  public key is in the repository. Unpacked loading needs no private key; a store listing later gets the store's
  own key and id (then the default origin changes) — cost if wrong: none for unpacked installs.
- Ruling: the popup lives in an extension page (`frame.html`) in one transparent full-viewport iframe the content
  script adds; the iframe takes pointer events only while the pointer is over a popup (the frame reports the popup
  rectangles), so the page stays scrollable and hoverable while a popup is open, as in the reader — cost if wrong:
  a site that hides foreign iframes (rare) shows no popup.
- Ruling: the frame reuses the reader's own pieces as they are: `HoverLookup` (grace, aborts, stale answers),
  `PopupStack`, `PopupPointer` (nested scanning), `PopupFrameView`, `EntryCard`, `AddToStudyButtons`, the session
  (`Session` of record 0009, with the study cache, workspaces and lookups recorder) and the web API client. Only
  the transport differs: the frame's `fetch` sends `/api/…` paths to the learner's server (`addon/transport.ts`);
  any other URL is refused — cost if wrong: a web module that fetches a non-API path from the frame fails visibly.
- Ruling: the phone sheet (`LookupSheet`) is not used; the add-on renders the popup path at every width — the sheet
  is modal and would need the whole viewport's pointer events — cost if wrong: Firefox for Android shows a popup,
  not a sheet; touch lookup on phones is not part of v0.9.0.
- Ruling: segmentation follows the reader's hover exactly: the lookup starts at the hovered character and the
  server's lookup engine (with the #348/#349 segmenters behind it) finds the longest word; the highlight on the page
  covers the first result's span. No page-wide segmentation (that would send the page) — cost if wrong: none; the
  reader does the same.
- Ruling: word states are the popup's state line (new, learning, known, marked known, score) from the reader's
  known index (cards, replayed schedules, known marks), always shown: with no page overlay the popup is the only
  place a state can show — cost if wrong: a learner who finds it noisy has no switch yet.
- Ruling: sentence sources (#279/#280): a sentence saved from a web page is saved like the reader's (example
  sentence, Save this sentence, Reading card), with **no source**: #280's source is
  a library book place, and a page URL would leave the page — cost if wrong: such sentences show no "where it was
  read" link, as sentences from grammar lessons.
- Ruling: lookups from the add-on are not recorded in the lookup history (#72) in v0.9.0: the history's `sources`
  know `reader`, `lesson` and `search`, and a new `web` source is a contract change of its own — cost if wrong:
  the history misses web lookups until a follow-up adds the source.
- Ruling: the trigger key is one of Shift (default), Alt, Ctrl or none (plain hover); nested lookups inside a popup
  keep the reader's Shift rule — the popup is the reader's UI — cost if wrong: an Alt user presses Shift for nested
  popups, as written on the options page.
- Ruling: pressing the trigger key while the pointer already rests on a word does not scan (the reader's resting
  scan needs key events the page owns); moving the pointer does — cost if wrong: a one-pixel move.
- Ruling: links in the popup that lead into the app (an entry page) open in a new tab on the learner's server —
  the frame has no app routes — cost if wrong: none.
- Ruling: the add-on is built with apps/web's toolchain (Vite, the Svelte plugin) through
  `scripts/build-extension.mjs`, with no `package.json` or lockfile of its own — one install, the same versions
  the web app is tested with — cost if wrong: an add-on-only dependency later needs its own package.
- Ruling: the zips are written by a small zip writer in the build script (no `zip` binary, no dependency):
  deterministic (fixed timestamps, sorted entries), so two builds of one commit with one toolchain are
  byte-identical — cost if wrong: none known.
- Ruling (2026-11-29, local run, replaces "store-only"): entries are deflated with Node's own zlib (level 9; stored
  when deflating does not make an entry smaller). The bundle is about 2.7 MB of JavaScript, CSS and the Figtree
  font, and deflating brings each zip from 2.7 MB to 1.0 MB. Node's zlib is deterministic for one Node version —
  cost if wrong: a different Node version may give other bytes (the checksums are of the zips CI built, so a
  release is unaffected).
- Ruling (local run): the build takes a release version `MAJOR.MINOR.PATCH[-pre]`. Browsers accept only numbers in
  a manifest's `version`, so a pre-release (`0.9.0-rc.1`) has `version` `0.9.0` and `version_name` `0.9.0-rc.1`, and
  the zips are named with the whole version. CI passes the tag (without `v`) on a `v*` tag and otherwise uses
  apps/web/package.json's version — cost if wrong: an rc and its release share a manifest `version`, which only
  matters for store updates (none).
- Ruling (local run): the zips carry qinqin's licence as `LICENSE.txt` and every notice the web app ships
  (`apps/web/static/*.TXT`) under `licenses/`: the bundle includes the Figtree font (OFL) and parts of the web
  app's libraries, and copying all notices is simpler and safer than tracking which ones a bundle needs — cost if
  wrong: a few kB of notices for code the bundle does not carry.
- Ruling (local run): the Firefox manifest has no `data_collection_permissions` yet. It only matters for Mozilla's
  signing (an owner step); temporary loading ignores it. Sending the hovered sentence to the learner's own server is
  arguably not "collection" by the developer, and the owner decides how to declare it when signing — cost if wrong:
  the signing submission asks for it, and one manifest line is added then.
- Ruling (local run): the content script posts the connect message to `protocol//host` of the add-on's URL, not
  `URL.origin`: the URL standard gives the non-special schemes `chrome-extension:` and `moz-extension:` an opaque
  origin (`"null"`), which jsdom follows and an engine may too — cost if wrong: none.
- Ruling (local run): the add-on looks up with mouse pointers only (a touchpad is a mouse); touch and pen are left to
  the page, as the phone sheet is not used — cost if wrong: none for desktop browsers.
- Ruling (local run): the frame reads the workspace (and with it the hidden romanisation, `useRomanisation()`) once
  when a page loads; a setting changed on the server applies to pages loaded afterwards, and the add-on's own
  settings reload every open frame — cost if wrong: a learner reloads a page after changing romanisation.
- Ruling (local run): the e2e runs headless Chromium with `launchPersistentContext` and `--load-extension` (Chromium's
  new headless mode loads extensions); locally `QINQIN_E2E_CHROMIUM` points it at an installed Chromium when the
  Playwright version's own build is missing. Firefox cannot load an unpacked MV3 add-on under Playwright, so Firefox
  stays a hand check — cost if wrong: a Firefox-only break shows only in the local follow-up.
- Ruling: CI builds the zips in the existing web job (one Node step, seconds) and uploads them as a workflow
  artifact; a `v*` tag attaches them and `SHA256SUMS` to the GitHub release next to the APK — cost if wrong:
  seconds per run.
- Ruling: no lookup-language quick switch in the popup (the issue's 2026-11-15 addition); the workspace is chosen on
  the options page, and the popup's entries already show the study language — cost if wrong: a learner with two
  study languages opens the options to switch.
- Ruling: Firefox signing (self-distribution needs an add-ons account) is an owner step; until then Firefox loads
  the zip as a temporary add-on — cost if wrong: none (owner decision of 2026-11-25).

### Rulings of the review fixes (2026-11-29, findings W2/S3b)

- Ruling: the frame accepts the connect message only for a key the add-on's content script registered with the
  add-on's background over `runtime.sendMessage` (`registerFrame`), and claims it there (`claimFrame`) before it
  reads the settings or starts a session; a refused claim closes the port and does nothing more — a page can embed
  the web-accessible `frame.html` with a key it chose and is its parent, so the URL key alone proved nothing; runtime
  messaging is the one channel both Chromium MV3 and Firefox MV3 give content scripts and extension pages but no web
  page (no `externally_connectable`) — cost if wrong: the background is one more moving part; if it is not running a
  lookup waits for the browser to start it.
- Ruling: the keys live in `storage.session` in the background (both browsers since before Firefox 128), one item per
  key, good once, for 30 s, from `frame.html`, in the registering tab when the browser names the claimer's tab — not
  in memory, since a service worker may stop between register and claim; not `storage.session` read by the frame and
  content script directly, which needs `setAccessLevel` (a background anyway) and would let any of the add-on's
  contexts read every key — cost if wrong: a frame that takes over 30 s to load gets no session until the page
  reloads.
- Ruling: the content script registers its key on **every** load of its frame, right before the connect message —
  the frame reloads on every settings change and a claimed key is spent — cost if wrong: none found.
- Ruling: the tab check is skipped when the browser names no tab for the claiming frame — the key is secret either
  way; the tab is defence in depth, and failing closed there would risk a Firefox case the e2e cannot run — cost if
  wrong: none while the key stays secret.
- Ruling: Chromium's web-accessible entry has `use_dynamic_url: true`; Firefox's has not (the manifests are per
  browser: `web_accessible_resources` and `background` moved into each browser's member). The e2e showed the
  content script's own frame still loads by `runtime.getURL` with the published id, the CORS origin stays
  `chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg`, and a page's iframe of that URL loads nothing; with either
  wall removed the other alone still stops the page (each checked once) — cost if wrong: a later Chromium that
  changes the dynamic URL rules breaks loading, which the e2e catches.
- Ruling: the background is Chromium's `service_worker` and Firefox's `background.scripts` (Firefox runs no
  extension service worker), one classic script built like the content script — cost if wrong: none.
- Ruling: the content script no longer reads the stored settings; it asks the background for `pageSettings`
  (`configured`, `trigger`) and the background pushes that to every tab (`tabs.query` + `tabs.sendMessage`, no
  `tabs` permission needed) when the settings change — a content script shares the page's process, so the token
  stays out of it; `storage.onChanged` in the content script would deliver the token too — cost if wrong: a tab
  whose content script misses the push keeps the old trigger until it reloads. A page open before the add-on was set
  up now works without a reload.
- Ruling: the reader's automatic sentence saving (`reader.saveSentences`) never runs in the add-on frame
  (`StackInfo.autoSave: false`, passed down to `AddToStudyButtons`) — the owner's rule: only the hovered sentence
  leaves the page, and only when the learner acts; a hover is not an action — cost if wrong: a learner who turned the
  mode on gets no automatic sentences from web pages (Save this sentence is one click).
- Ruling: every load of the frame starts with no popup open on the page side (no rectangles, no pointer capture, no
  highlight) — a settings change reloads the frame without a `closed` message — cost if wrong: none.
- Ruling: the transport refuses any path the URL parser would change (`new URL(path).pathname !== path`) instead of
  looking for `.`/`..` only — `%2e%2e` is a dot segment too — cost if wrong: a caller that sends an unencoded space
  or similar is refused (the callers encode).
- Ruling: the build removes only what it writes under `--out` (`chromium/`, `firefox/`, `.stage`, the zips,
  `SHA256SUMS`) and refuses the repository root and the folders above it — cost if wrong: a stale file of another
  name stays in the output folder (the zips are built from `chromium/` and `firefox/` only).

## Pending review

UI strings only (`reader.addon.*` keys: the options page and the frame); no study content. The German and Japanese catalogues are
built later in v0.9.0 (#144/#145) and translate these strings with the rest.

## Execution record

Two runs. The cloud run (2026-11-29, stopped by the owner's call) wrote the plan, the server and most of the web and
extension code; a local run finished it on the owner's machine the same day.

- **Task 2, contract and server** (cloud, `95dc2d71`): `addon/` fixtures, `ParseExtensionOrigins`,
  `WithExtensionOrigins`, the CORS layer, `QINQIN_EXTENSION_ORIGINS`. The Go tests (`cors_test.go`: the origins and
  CORS fixtures, the default and `none`, every add-on route takes a token; `cmd/qinqin` start-up refusal) pass on the
  merged state. Whether they were written before the code is not recorded in that commit; treat them as written
  with it.
- **Merge** (local): `feature/v0.9.0` merged in (#299 Yomitan and others). Conflicts only in the contract version
  files; the add-on became **contract 53** (52 is a #299 follow-up landing on the integration branch).
- **Task 3, web modules** (cloud WIP `8a2d3598`, gates never run there): `sentenceSpan`, `PopupHost`, settings,
  page text, trigger, protocol (fixture), transport (routes fixture), options check, frame host, each with unit
  tests written in the same commit (order unknown). The local run found them green as they were.
  - Local, **test after code**: `pageAgent.dom.test.ts` (no frame before set-up or without the trigger key, only
    the hovered sentence crosses, `noWord` in a form field, Escape and scroll close, pointer events only over a
    popup) and `frame.dom.test.ts` (the keyed port, refused senders). Writing them needed one seam (`PageAgent`
    takes the caret lookup) and found one bug: the connect target came from `URL.origin`, `"null"` under the URL
    standard for extension schemes; now `protocol//host`.
- **Task 4, extension and build** (cloud WIP; local finish): entry points and components as the WIP wrote them.
  `scripts/build-extension.test.mjs` was written **test-first** in the local run (red on the missing
  `manifestVersion` and `zipFiles`), then the build script gained deflate, pre-release versions and the
  `licenses/` folder. The build test (two real builds, byte-identical zips, the checksum lines, the files inside,
  the manifests) skips when apps/web is not installed, so CI runs it again after `npm ci`.
- **Task 5, e2e** (cloud draft; local finish): the draft failed only because a card pushed in the current second
  shows in the next pull round; the spec now polls as `support/study.ts` does. Added locally: every request the
  add-on makes goes to the server or the add-on itself, carries no other sentence of the page, no page address and
  no page referrer; a third test checks the popup shows pinyin by default and none when the workspace hides it.
  Not test-first: the spec was a draft before the code was finished and was fixed against the running add-on.
- **Task 6, docs and CI** (local, not test-driven): wiki `Browser-Add-on.md` (and the sidebar, Home, Project layout,
  `QINQIN_EXTENSION_ORIGINS` in Environment variables), README, `docs/releases/NEXT.md`, the release checklist,
  the contract README's connect message; the `build` workflow builds the zips in the test job, uploads them as the
  `browser-addon` artifact, and the release job attaches them with `SHA256SUMS` (`--clobber`). The workflow change
  cannot be run locally: the next CI run checks the artifact, the first `v*` tag the release upload.
- **Gates found** (local): `docker-compose.yml` did not pass `QINQIN_EXTENSION_ORIGINS` (Go
  `TestDocumentedEnvReachesTheStack`, after the wiki row was added; fixed); the options component brought its own
  `<main>` (now in `options.html`) and used `--muted` (now `--readable-muted`); `oneStorage.test.ts` read the
  transport's route allow-list as a keyed-row writer (exempted, with the reason); `conventions.spec.ts` read
  `test.setTimeout(` as a sleep (the spec uses `test.describe.configure({ timeout })`).
- **Gates on the branch** (local, 2026-11-29): `gofmt -l` empty, `go vet` and `go test ./...` (70 packages ok);
  `npm run check` 0 errors; `npm run build`; vitest 16839 passed, 3 skipped (857 files); e2e 107 passed (the full
  suite, Chromium 134 through `QINQIN_E2E_CHROMIUM`, no retries); `node --test scripts/*.test.mjs` 254 passed,
  1 skipped (the font pack build, which needs `scripts/fonts`); `gen-api-docs --check` clean (no route changed); no
  conflict markers; CHANGELOG top heading contract 53 = `ContractVersion`.

- **Review fixes** (2026-11-29, `fix/v090-review-addon`, test-first): each finding got a failing test first —
  `AddToStudyButtons.dom.test.ts` "the automatic mode never runs where the host turns it off" and the `autoSave`
  member in `frameHost.test.ts`; `frame.dom.test.ts` "a frame embedded by a page with its own key gets no session";
  `transport.test.ts` (encoded climbs); `pageAgent.dom.test.ts` "a frame that reloads with a popup open leaves no
  dead strip" (red with the reset line removed); `build-extension.test.mjs` `clearOutputs`. `worker.test.ts` was
  written with the background module. e2e: "a page that embeds the add-on's frame itself, with a key it chose, gets
  no session" — red (`ready`, `shown`) with both walls removed, green with each one alone.

## Local follow-up

With the owner, on a desktop with Chrome (or Edge) and Firefox 128 or newer, against a real qinqin server built
from this branch (or the release candidate):

1. Build: `npm --prefix apps/web ci && node scripts/build-extension.mjs`. Check `apps/extension/dist/SHA256SUMS`
   with `cd apps/extension/dist && sha256sum -c SHA256SUMS`. (From a release: download the two zips and
   `SHA256SUMS`, `sha256sum -c --ignore-missing SHA256SUMS`.)
2. Server: make a token in **Settings → Account → Access tokens** (Read and write, All workspaces).
3. **Chrome/Edge:** `chrome://extensions` → Developer mode → **Load unpacked** → `apps/extension/dist/chromium`
   (or the unzipped `qinqin-addon-chromium-<v>.zip`). The id must be `keaehilnhkohflebpfgbkgehngcoecpg`. Open
   **Details → Extension options**: server address, token, **Check** ("Connected."), workspace, **Save**.
4. **Firefox:** `about:debugging#/runtime/this-firefox` → **Load Temporary Add-on…** →
   `apps/extension/dist/qinqin-addon-firefox-<v>.zip`. In `about:addons` → the add-on → **Permissions**, allow all
   websites if Firefox asks. Open its options, copy **This add-on's address**, restart the server with
   `QINQIN_EXTENSION_ORIGINS=chrome-extension://keaehilnhkohflebpfgbkgehngcoecpg,<that address>`, then Check and
   Save. Note whether reloading the temporary add-on changes the address (the wiki says it can).
5. On real pages, both browsers:
   - a Chinese page (a Wikipedia zh article, a news site) and a Japanese one (NHK News Web Easy, a ja Wikipedia
     article): Shift+hover a word; the popup shows the server's entry, the word state line, nested lookup (Shift
     over a gloss word in the popup), Escape, click outside and scroll close it;
   - **Add to deck** on a word, then on the server: the card is in the chosen workspace and its example sentence is
     the page sentence (the entry page, "Your sentences"); **I know this**, **Save this sentence**, **Reading card**;
   - the trigger key set to Alt, Ctrl and none; a page with a sticky header, a page in an iframe-heavy layout, a
     page with ruby (furigana) — readings must not be part of the sentence;
   - dark mode in the OS: the popup follows the house theme;
   - privacy: the browser's network panel of the add-on frame (right-click the popup → Inspect, or
     `chrome://extensions` → inspect views) shows only `/api/...` calls to the server, lookup `text=` windows from
     the hovered word, and no page address;
   - a page that embeds `frame.html` itself (the e2e's hostile page, served locally, with the Firefox add-on's
     `moz-extension://` address) shows no popup and makes no request to the server;
   - change the trigger key on the options page with a page open in another tab: the page follows without a reload;
   - revoke the token on the server: note what the next lookup shows (not checked by the tests; expected: an error
     line in the popup or none), and the options page's Check says the token is refused.
6. Firefox signing (owner, optional): sign for self-distribution with an add-ons account (`web-ext sign
   --channel=unlisted`), deciding the `data_collection_permissions` declaration then.

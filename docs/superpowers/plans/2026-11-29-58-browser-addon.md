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
  frame message shapes, with fixtures decoded by Go and web tests. Contract 52 (renumbered on merge).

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
  sentence, Save this sentence, Reading card, the workspace's automatic mode), with **no source**: #280's source is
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
- Ruling: the zips are written by a small store-only zip writer in the build script (no `zip` binary, no
  dependency): deterministic (fixed timestamps, sorted entries), so two builds of one commit are byte-identical —
  cost if wrong: larger zips (the add-on is a few hundred kB).
- Ruling: CI builds the zips in the existing web job (one Node step, seconds) and uploads them as a workflow
  artifact; a `v*` tag attaches them and `SHA256SUMS` to the GitHub release next to the APK — cost if wrong:
  seconds per run.
- Ruling: no lookup-language quick switch in the popup (the issue's 2026-11-15 addition); the workspace is chosen on
  the options page, and the popup's entries already show the study language — cost if wrong: a learner with two
  study languages opens the options to switch.
- Ruling: Firefox signing (self-distribution needs an add-ons account) is an owner step; until then Firefox loads
  the zip as a temporary add-on — cost if wrong: none (owner decision of 2026-11-25).

## Local follow-up

See "Local follow-up" at the end (filled in at the end of the run).

## Pending review

UI strings only (`reader.addon.*` keys: the options page and the frame); no study content. The German and Japanese catalogues are
built later in v0.9.0 (#144/#145) and translate these strings with the rest.

## Execution record

(filled in per task)

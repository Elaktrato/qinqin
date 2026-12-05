# #402 and #406 — screenshot baselines per theme, the add-on's entry point and CI gate (2026-12-04)

Issues #402 (screenshot baselines) and #406 (browser add-on boundary), v0.11.0, debt survey of 2026-12-04. One
branch `feature/v0110-402-baselines` from `feature/v0.11.0` at `a64e4d87` (#354 tokens and #355 library are in).
Milestone plan §3 rows #402 and #406, §4 step 1: both land before the first screen PR, so each redesign PR shows its
intended diffs and keeps the add-on building. No contract change, no migration, no new strings.

## Inputs read

- Issues #402 and #406 (no comments); the builder brief; milestone plan §2–§4.
- `apps/web/e2e/` (config, fixtures, `phone-width.spec.ts`, `browser-addon.spec.ts`), `.github/workflows/build.yml`,
  `scripts/workflows.test.mjs`, `scripts/build-extension.mjs` and its test, `apps/extension/src/*`,
  `apps/web/src/lib/features/reader/addon/*`, record 0004 and `apps/web/tests/repo/folderRules.ts`,
  `docs/contracts/themes/README.md` (the appearance row), `server/internal/themes/builtin/*/themes.json`.

## Design

### #402 baselines

- A Playwright project `screenshots` in `apps/web/e2e/playwright.config.ts` with its own folder
  `apps/web/e2e/screenshots/` (the other projects ignore it). `npm run e2e` runs it with the rest, so the CI `e2e`
  job runs it on every PR (it already runs on every PR; a path filter would leave a required check pending).
- **Screens (the core):** Home `/`, Study `/study`, Cards `/flashcards`, Read `/reader`, Search
  `/search?q=学校`, the entry page of 学校, Journal `/journal`, Progress `/stats`, Settings
  `/settings?tab=appearance`. **Themes:** qinqin Day and Night on every screen; every other bundled theme of the
  qinqin pack and the first theme of each other bundled pack on Home (read from
  `server/internal/themes/builtin/*/themes.json`, so a new pack gets a baseline). **Widths:** phone 360 × 740
  (touch, mobile) and desktop 1280 × 800. Viewport shots, deviceScaleFactor 1.
- **Deterministic:** one learner per worker with a fixed name; the theme through the `appearance` row (mode +
  slot); the page clock set to a fixed instant (`page.clock.setSystemTime`), `Math.random` seeded, reduced motion,
  animations disabled and the caret hidden at capture, web fonts awaited (`document.fonts.ready`). The CJK and
  emoji fallbacks are pinned by a capture-only stylesheet to fonts Playwright's own Linux dependencies install
  (`fonts-wqy-zenhei`, `fonts-ipafont-gothic`, `fonts-noto-color-emoji`), so the runner's other fonts do not change
  a shot. Baselines live in `apps/web/e2e/screenshots/baselines/<theme>/<screen>.<width>.png` (no platform suffix:
  CI is Linux only).
- **Updating on purpose:** `npm run e2e:baselines` (= the project with `--update-snapshots`) rewrites them; the
  PR commits the changed PNGs with the screen change and says which screens changed and why. Documented in
  `docs/wiki/Development.md` and milestone plan §2.

### #406 add-on boundary

- `lib/features/reader/addon/index.ts`: the add-on's public entry, re-exports only (what `apps/extension/src` uses).
  `apps/extension/src/*` import `$lib/features/reader/addon` only (plus the two stylesheets `app.css` and
  `lib/fonts/hanzi.css`). The build marks the entry free of side effects so each script keeps only what it imports
  (content script and background byte-for-byte the same size as before).
- Folder rule `addonEntryFindings` in `apps/web/tests/repo/folderRules.ts` (checked on the real tree, web and
  extension, and on a planted tree): outside the folder, nothing imports a file inside it but the entry; the
  extension imports nothing of the web code but the entry and the allowed stylesheets. Record 0004 updated.
- CI: a separate `addon` job in `build.yml` (the add-on's unit tests and the folder rules, the build test, the
  Playwright `browser-addon.spec.ts`), so its status is a named check that fails on its own.
- Not here: `AddonPopup` onto lib/ui (#362).

## Tasks

1. This plan (commit first).
2. #406: folder rule test-first (planted tree red), the entry, the extension's imports, the build's side-effect
   mark, record 0004 and the wiki.
3. #406: the `addon` CI job; `scripts/workflows.test.mjs` keeps passing.
4. #402: the `screenshots` project, spec and helpers; baselines generated here, run twice to prove determinism.
5. #402: the update command, the docs (Development wiki, milestone plan §2, the brief rule).
6. Full gates.

## Rulings

- Ruling: the baselines run inside the existing `e2e` job (and `npm run e2e`), not a path-filtered workflow — the
  e2e job already runs on every PR, and a path filter leaves a required check pending on PRs that skip it — cost:
  about two more minutes on every PR, also those that touch no screen.
- Ruling: Day and Night get every core screen; the other bundled themes get Home only (every theme of the qinqin pack,
  the first theme of each other pack, read from the packs) — 26 themes × 9 screens × 2 widths would be 468 PNGs that
  every screen PR rewrites — cost: a theme-specific break on a screen other than Home in a pack theme is not caught.
- Ruling: viewport shots (360 × 740 and 1280 × 800), not full-page — fixed sizes, small PNGs, no flake from content
  height — cost: a change below the first screen is not caught.
- Ruling: tolerance `threshold 0.2` per pixel and `maxDiffPixelRatio 0.001` per shot, and the CJK/emoji fallback
  fonts pinned at capture (`capture.css`) to the fonts `playwright install-deps chromium` installs on Ubuntu 24.04
  (the same packages and Chromium revision 1243 as this container) — CI could not be run from here, so the pixels
  of CI's runner are not proven equal — cost if wrong: the first CI run fails on font rendering; then raise the ratio
  or regenerate the baselines from CI's `e2e-failure` artifact (actual images), and record it here.
- Ruling: the `screenshots` project runs with `bypassCSP` — Playwright's capture stylesheet and stopped animations
  are inline styles the app's policy refuses (the first run failed every shot on it) — cost: these 62 tests no
  longer catch a policy violation; every other spec and `csp.spec.ts` still do.
- Ruling: the learner is one fixed `mei` per worker and the page clock starts at 2026-12-01 09:30 UTC; the server's
  clock is real (it has no fake clock) — the shots use a fresh account with no study history, so no server-dated
  number shows — cost: a future screen that shows a server date in these states needs a mask or seeded data.
- Ruling: `pull_request` also on `feature/**` — "required for every redesign PR" needs CI on PRs into the integration
  branch — cost: CI minutes on such PRs; marking `addon` (and `e2e`) as required checks in branch protection is the
  owner's setting (Local follow-up).
- Ruling: the add-on entry is one `index.ts` re-exporting what `apps/extension/src` uses, and the build marks it free
  of side effects so each bundle keeps only what it imports — the content script and background stayed the same
  size (background byte-identical, content reordered only) — cost: a future module behind the entry with import-time
  side effects would land in every bundle that imports the entry.
- Ruling: the two stylesheets (`app.css`, `lib/fonts/hanzi.css`) stay direct imports of the add-on pages, allowed
  by name in the rule — a stylesheet in the entry would be a side effect in every script — cost: none known.
- Ruling: the baseline rule lives in milestone plan §2 and `docs/wiki/Development.md`; it is not a contract (no
  shared data rule changes), so no contract number is used.

## Local follow-up

- The first CI run of the `e2e` job proves (or not) that the runner's pixels match this container's; if it fails
  only on font rendering, take the actual images from `e2e-failure` or raise the tolerance, and record it.
- Owner: mark `addon` (and `e2e`, `test`) as required status checks for `develop` and the integration branch in
  GitHub's branch protection (a setting, not in the repository).
- Compare the 62 baselines against the canvas once the first screen PRs have changed them.

## Execution record

- `7fdcd02b` plan; `d6793824` #406 (entry, rule, build mark, `addon` job, docs); `e2d38e23` #402 (project, spec,
  62 baselines, update command, docs).
- #406 test-first: the planted-tree test was written before `addonEntryFindings`; it was not run red under vitest
  (the shared web lock was busy), but the rule run on the real tree with the old extension import reported it.
  Bundles: `background.js` byte-identical, `content.js` same size (13,135 B), pages within 46 B.
- #402: baselines generated once and then compared twice more: 62/62 passed each time (1.7–1.9 min).
- Gates: check-sources ok; `node --test scripts/*.test.mjs` 415 pass, 0 fail, 4 skipped; gen-api-docs --check ok;
  gofmt 0, go vet ok, go test only the two env-only `internal/ai` failures (`TestHostnameResolvingToEmbeddedFormIsRefused`
  and `TestBuiltinBlocksMetadata`: the agent proxy answers 403; no Go change on this branch); svelte-check 0 errors
  0 warnings; build ok; vitest 1053 files, 20,139 passed, 3 skipped; e2e 329 passed, 1 skipped (14.4 min, the 62
  baselines included).

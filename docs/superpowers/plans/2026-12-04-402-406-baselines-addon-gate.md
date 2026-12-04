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

(filled in as made)

## Local follow-up

(filled in at the end)

## Execution record

(filled in at the end)

# #403 + #404 — the async-resource helper and the size lint (2026-12-04)

Issues #403 (shared loading, error and empty-state helper in `lib/ui`) and #404 (lint for literal font sizes, radii
and spacing), v0.11.0 foundation (milestone plan §3 rows #403/#404, §4 step 2: "#354 tokens with #404 the size lint →
#355 library and gallery (with #403 the state helper)"). Branch `feature/v0110-403-states` from `feature/v0.11.0` at
`a64e4d87` (#354 tokens and #355 library in). No contract change, no migration, no new strings expected.

## Inputs read

- Issues #403, #404 (no comments). Milestone plan §2, §3, §4. Design §5 "States" (one pattern where the content
  would be: empty, loading, error, switched off, no workspace, not found). #355's plan (`StateNote`, `Skeleton`,
  `Notice`, `FeatureGate` on them; the gallery and its screenshots).
- Code: `lib/ui/StateNote.svelte`, `Skeleton.svelte`, `states.dom.test.ts`, `testing/Gallery.svelte`,
  `gallery.gallery.test.ts`, `scripts/gallery-shots.mjs`; `lib/ui/lint/*` (the colour/opacity/restyle walk, its
  `allowlist.json` and `pending.json` ratchet); `lib/api/client.ts` (`ApiError.status`, `code`), `apiErrors.ts`
  (`errorText`); the tokens in `app.css` (`--font-size-*`, `--radius*`, `--space-*`).

## #403: what is built

- `lib/ui/resource.svelte.ts`: `Resource<T>` — one async value and its state: `loading`, `ready`, `empty`, `error`,
  `off`, `no-workspace`, `not-found`. `load()` aborts the load before it (AbortController; a late answer of an old
  load is dropped), `reload()` keeps the shown value while it refreshes (`refreshing`; a failed refresh keeps the
  value and sets `refreshError`), `retry()` from an error starts over, `set()`/`update()` for the screen's own
  edits after an action, `abort()` on teardown. Options: `gate()` (`'off' | 'no-workspace' | null`, checked before
  loading, no request made), `empty(value)`, `notFound(error)` (default: a 404 that is not the workspace-gone code),
  `noWorkspace(error)` (default: the 404 `workspace_not_found`). `resource(load, opts)` creates one inside a
  component: an `$effect` loads it, reloads when what `key()` reads changes, and aborts on destroy. No API import
  (record 0004): errors are read by duck type (`status`, `code`).
- `lib/ui/LoadState.svelte`: renders a `Resource` with #355's parts: `Skeleton` while loading (`shape`, `count`),
  `StateNote` for error (with "Try again" → `retry()`), empty (caller's title/text/action), off, no workspace, not
  found; the content snippet `children(value)` when ready, with a small `common.notRefreshed` line if a refresh
  failed. `layout` (`page`/`inline`) and `level` pass to `StateNote`; `errorText(error)` lets the screen word the
  error line.
- `lib/api/apiErrors.ts`: `loadErrorText(err)` — the catalogue text of a known API code, else the States error
  line (`common.state.error.text`), so a screen does not need its own "could not be loaded" string.
- Gallery: a `LoadState` section with every state (loading, ready, empty, error, off, no workspace, not found, a
  failed refresh) in Day and Night; screenshots under `docs/superpowers/screenshots/v0.11.0/403/`.
- Proof screens (others move as their area issue restyles them, no sweep): `lib/corrections/MyCorrections.svelte`
  (a page list: loading, error with retry, empty, ready), `lib/safety/BlockedPeople.svelte` (inline, in a settings
  section), `lib/features/flashcards/shared/SharedDeckDetail.svelte` (keyed on the route id; not found on a 404).
  Their own loading and load-error strings leave every catalogue (en, de, ja, notes).

## #404: what is built

- `lib/ui/lint/sizes.ts`: `sizeFindings(src, kind)` over a `.css` file or a `.svelte` file's `<style>` blocks
  (comments skipped, real line numbers). Rules:
  - `font-size` — `font-size` (and a `font` shorthand) with a length and no `var(…)`; `1em`/`100%` (the parent's
    size) and `inherit`-style keywords are not literal, the absolute keywords (`small`, `x-large`, …) are.
  - `radius` — `border-radius` and its longhands with a non-zero length and no `var(…)`; `50%`/`100%` (a circle)
    and a pill of 999px or more are shapes, not sizes.
  - `spacing` — `padding*`, `margin*`, `gap`, `row-gap`, `column-gap` with a non-zero length and no `var(…)`
    (`0`, `auto` are fine; `calc(var(--space-2) + 1px)` is token-based).
- `lib/ui/lint/sizes.test.ts`: the rule tests (first) and the walk over the same files as the colour walk.
- `lib/ui/lint/sizes.json`: the baseline — per rule, per file, today's count. The walk fails when a file's count is
  above its baseline ("rose": use the tokens or justify it) and when it is below ("lower the baseline":
  `UPDATE_SIZE_BASELINE=1` rewrites it and can only lower a number). The rule totals are pinned in the test as
  well (`SIZE_TOTAL`), so raising the baseline needs two visible edits in review.
- `lib/ui/lint/sizes.justified.json`: the exceptions, `{rule, file, text, count, reason}` (reason required, exact
  count, like `allowlist.json`); a justified finding counts neither for the baseline nor against it. #369 reviews
  every entry and ends with the baseline at zero or every remaining value justified.
- CI and gates: the walk is a vitest unit test, so `npm test` in `build.yml` and the full gates run it.

## Tasks

1. This plan (commit first).
2. #404 rules: `sizes.test.ts` rule tests, then `sizes.ts`.
3. #404 walk, baseline and justification file; seed the baseline from this tree.
4. #403 `loadErrorText` (test first), `Resource` (unit tests first), `resource()` + `LoadState` (DOM tests first).
5. #403 gallery section and screenshots (Day and Night).
6. #403 proof screens: MyCorrections, BlockedPeople, SharedDeckDetail; their tests; removed strings out of every
   catalogue; the size baseline lowered for what they no longer write.
7. Full gates; execution record.

## Screens that change visibly (for the #402 baselines)

Only the three moved screens, and only in their loading, error and empty states; their loaded content looks as
before. None of them is among #402's core screens as far as this branch knows (it has no baselines yet), so no
baseline should change; if one does, it is a bug of this PR.

- `/corrections` (My suggestions): loading is grey lines (was "Loading…"); a load error is the States error with
  Try again (was a red line, no retry); the empty list is the page-layout empty state with its icon (was a plain
  sentence).
- Settings → Privacy → Blocked people: loading is grey lines; the error is the inline States error with Try again;
  the empty list is an inline empty state (heading + hairline) instead of a plain sentence.
- `/flashcards/shared/{id}`: loading is grey text lines; an error is the States error with Try again (was a red line
  and a secondary button); a removed deck (404) is "This isn't here any more" (was the error line).
- The size lint changes no screen. The gallery gains a `LoadState` section (gallery screenshots, not e2e baselines).

## Rulings

- Ruling: the size lint is a vitest walk in `lib/ui/lint/` next to the colour and restyle walks (the issue's place),
  not a script under `scripts/` — `npm test` already runs in `build.yml` and in the gates — cost: none.
- Ruling: the baseline is a count per rule and per file (`sizes.json`), not a file list like `pending.json`, and must
  match exactly (a clean-up lowers it with `UPDATE_SIZE_BASELINE=1`, which can only lower); the rule totals are also
  pinned in the test — a rise needs two visible edits — cost: a screen PR that removes literals runs the update.
- Ruling: not literal: a value with any `var(…)` (so `calc(var(--space-2) + 1px)` passes), `0`/`auto`, a font size
  of `1em`/`100%` and relative keywords, a radius of `50%`/`100%` (circle) or 999px and more (pill) — shapes and the
  parent's size are not sizes a token stands for — cost: a token plus a literal offset is not counted.
- Ruling: inline `style` attributes are not scanned (most are computed positions); `lib/theme/**` and test support
  are skipped as in the colour walk — cost: a static inline size escapes the count.
- Ruling: exceptions live in `sizes.justified.json` (`rule, file, text, count, reason`, exact count, like
  `allowlist.json`), seeded with one entry (app.css `.sr-only` `margin: -1px`); #369 reviews every entry — cost: none.
- Ruling: baseline at a64e4d87: font-size 194 in 93 files, radius 70 in 52, spacing 342 in 99 (the survey counted
  163/110/278 with other rules: circles and pills are not counted, gaps and `font` shorthands are).
- Ruling: `Resource` reads errors by duck type (`status`, `code`) and keeps the workspace-gone code as a constant:
  the library imports no API code (record 0004) — cost: if the code is renamed, `errors.json` and this constant
  change together.
- Ruling: the screens' API calls take no abort signal yet; an aborted load is dropped, the request runs out —
  changing every `lib/api` signature is not this issue's — cost: a superseded request still reaches the server.
- Ruling: a load error is worded by `loadErrorText` (the catalogue text of a known API code, else the States line
  "Check your connection and try again.") under the States title "Couldn't load this"; the moved screens' own
  "could not be loaded" and "Loading…" strings left every catalogue (`entry.corrections.loading`,
  `entry.corrections.loadFailed`, `safety.blocked.loading`, `safety.blocked.loadError`); no new strings — cost: the
  error no longer names what failed to load (the page around it does).
- Ruling: a reload keeps the shown value (`refreshing`); a failed refresh keeps it and adds the existing
  `common.notRefreshed` line with Try again — calmer than a skeleton flash — cost: none.
- Ruling: the moved screens' existing empty sentences become the empty state's title (no new strings); their area
  restyles (#360, #361, #366) may shorten them — cost: a sentence-long title until then.
- Ruling: `StateNote` (and `LoadState`) take heading level 4 — Blocked people is a level-3 section in Settings —
  cost: none.
- Ruling: `themes/README.md` gets the `LoadState` row and two design-rule lines (States through LoadState; sizes from
  tokens and the lint) without a contract version: it documents the library, no client must follow a new shared
  rule (CHANGELOG: rewording is not logged) — cost if wrong: the orchestrator bumps to 137 with a CHANGELOG line.
- Ruling: the state components' own literal sizes (StateNote 15/13px, Notice) stay on the baseline: they are the
  boards' values with no token yet — cost: #369 decides tokens or justification.
- Ruling: proof screens are MyCorrections (a page list), BlockedPeople (inline in a settings section) and
  SharedDeckDetail (keyed on the route id, not found on a 404); FeatureGate already draws off/loading/error through
  the #355 parts and stays — cost: none; the other ~110 screens move with their restyles.

## Local follow-up

- Look at the three moved screens on a real phone (Android WebView and a mobile browser), Day and Night: the
  skeleton, the error with Try again (switch the network off), the empty states. Only jsdom, the written gallery and
  headless Chromium were used.
- Parallel v0.11.0 PRs (#356 frame, #357 water, …) merge onto a size baseline: a new file with literal sizes fails
  the walk until it uses tokens or justifies the value; a removed one needs `UPDATE_SIZE_BASELINE=1` and the pinned
  totals lowered.
- #369: review `sizes.justified.json` and bring the baseline to zero or justified.

## Execution record

Commits (on `feature/v0110-403-states` from a64e4d87): 1575cf9e plan · 6b28b234 size lint (#404) · 6169b8d7
Resource + LoadState + `loadErrorText` · 561d2ea9 proof screens · 77d53d45 gallery + screenshots · this record.

Full gates: gofmt 0 files; go vet clean; go test 103 packages ok, `internal/ai` failed only in
`TestHostnameResolvingToEmbeddedFormIsRefused` (known, no IPv6) and `TestBuiltinBlocksMetadata` (the agent proxy
answers `metadata.test` with 403 before the guard sees it; environment, no Go changed here); svelte-check 0/0 (2999
files); build ok; vitest 20188 passed, 3 skipped (1059 files); e2e 267 passed, 1 skipped; `node --test
scripts/*.test.mjs` 415 passed, 4 skipped; `gen-api-docs --check` and `check-sources` ok; no conflict markers.

Size baseline: font-size 194, radius 70, spacing 342 (one justified: app.css `.sr-only`). The moved screens held no
literal sizes, so the baseline did not drop here.

i18n: no new strings; four removed from en/de/ja/notes (listed under Rulings), so no native review.

Screenshots: `docs/superpowers/screenshots/v0.11.0/403/LoadState.{day,night}.png` (gallery, qinqin Day and Night).

Not test-first, or not seen red: the size rule tests and the Resource unit tests were written before their code,
but the shared web lock queued their first run until the code was there, so they were never observed failing;
`LoadState` was written before its DOM test; `loadErrorText` likewise. The gallery's accessible-name test got a
20 s timeout (it took 5.7 s under load with the new section).

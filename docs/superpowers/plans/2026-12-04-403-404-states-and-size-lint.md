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

## Rulings

(filled in as made)

## Local follow-up

## Execution record

# #487 — Home: the activity widget's tabs scroll sideways; the flashcards widget drops its Study button (2026-12-08)

Issue #487 (found by the owner on a real Android phone). Branch `fix/487-activity-tabs` from `origin/develop` at
`8701c119` (v0.11.0 released); PR to `develop`, release note in `docs/releases/NEXT.md`. #485 (Home first paint and
caching) is built in parallel on `fix/485-home-cache`: this change stays in the tabs components, the activity widget's
filter row markup and the flashcards widget's header button.

## What is there

- The activity widget (`lib/activity/ActivityHeatmap.svelte`, on Home through `lib/widgets/ActivityHome.svelte`; its
  manifest entry in `lib/stats/manifest.ts` has `surfaces: ['home']`, so Progress shows no heatmap today) draws its own row of underline **toggle** tabs (`.filter-tab`, one per
  activity type the server lists, `aria-pressed`, several on at once: they hide or show a type in the heatmap). The
  server lists every rule (`stats.Rules`, 15 today) whether it has activity or not. The row has `flex-wrap: wrap`: four
  rows at 360 px in Japanese.
- The library's `Tabs` (`lib/ui/Tabs.svelte`, single selection, APG tabs) also wraps (`flex-wrap: wrap`).
- `FlashcardsWidget.svelte` has a primary 学習 / Study button in its header that opens the study modal; Home's head
  (`lib/home/HomeHead.svelte`) has Study all and the bottom bar has the Study place, which do the same.

## Tasks

1. **Scroll row mechanics** (`lib/ui/scrollRow.ts`, test first): `revealIn(row, item, smooth)` scrolls only the row
   (never the page) so the item is in view with a fade's width to spare; `rowEdges(row)` says whether more lies to the
   left or right (right-to-left aware); `scrollRow` attachment keeps `data-more-left` / `data-more-right` current on
   scroll and resize and reveals the active item on mount and on change (smooth only when motion is allowed).
2. **`Tabs` scrollable mode** (`scroll` prop): one row, no wrap, sideways scroll, selected tab revealed on mount and on
   change, edge fade (mask, no colour) where more lies; arrows/Home/End and the roving tabindex unchanged; 44 px
   targets. DOM tests first (no wrap class, reveal called on mount and on change, arrows), gallery entry Day/Night.
3. **`FilterTabs`** (new library part, `lib/ui/FilterTabs.svelte`): the activity widget's toggle tabs moved into the
   library (underline, count beside the label, `aria-pressed`), always in the scroll mode, and a toolbar with a roving
   tabindex: Left/Right (wrapping, mirrored right-to-left), Home/End; Space/Enter toggle. DOM tests first, gallery
   entry. The activity widget uses it; its own `.filter-tab` CSS goes.
4. **Other tab rows at 360 px**: measured below; the scroll mode where a row can overflow.
5. **Flashcards widget**: the header Study button goes; 苦手を練習 and the rest stay. `flashcards.widget.study`
   removed from en/de/ja (notes has no entry) and appended to `docs/contracts/i18n/retired-keys.json`. The DOM test of
   the button goes; the e2e specs that opened the modal through it open it with Home's Study all.
6. **e2e at 360 px** (Home; de and ja too): the activity widget's tab row is one line and the page has no sideways scroll (phone-width
   checks). Screenshot baselines that change on purpose are regenerated (listed in the Execution record).
7. Release note, screenshots before/after (`docs/superpowers/screenshots/487/`).

## Rulings

- Ruling: the activity widget's row stays a set of toggles (`aria-pressed`, several on), not single-selection tabs —
  the feature hides and shows types in the heatmap, and design §12 says keep the feature — cost if wrong: a later
  change to single selection is a small markup change in one library part.
- Ruling: the toggle row becomes a toolbar with a roving tabindex (arrows, Home/End) instead of 15 Tab stops — the
  issue asks that arrow keys move between the tabs, and 15 stops on Home is heavy — cost if wrong: keyboard users
  who learned Tab-through lose it; one attribute change to undo.
- Ruling: the selected tab is revealed by scrolling the row itself (`scrollBy` on the row), not with
  `scrollIntoView` — `scrollIntoView` also scrolls the page, so Home would jump to the activity widget on load — cost
  if wrong: none known; the test checks the row's scroll instead of `scrollIntoView`.
- Ruling: the overflow cue is a mask fade (alpha only, the token `--space-6` wide) on the side where more lies, plus
  the cut-off tab; no fade under `forced-colors` or `prefers-contrast: more` (the cut-off tab stays) — a mask carries
  no colour, so it works in every theme — cost if wrong: a cut-off tab alone is a weaker cue in high contrast.
- Ruling: the scrollbar is hidden on touch screens and thin on a fine pointer (a mouse cannot swipe) — cost if wrong:
  a thin bar under the rule on desktop.
- Ruling: zero-activity tabs are neither hidden nor sorted (the owner asked only for scrolling); the option is
  reported on the PR.

## Local follow-up

- The owner checks the row on the real Android phone (swipe, fade, selected tab in view).

## Execution record

- Test first: the new Tabs scroll tests, `scrollRow`, `FilterTabs`, the heatmap's toolbar assertion and the widget's
  "no Study button" test were run against the base implementation first: 6 Tabs tests failed and the four other files
  failed to load (`FilterTabs`/`scrollRow` missing), then all passed with the change.
- Tab rows measured at the Tabs font against a 328 px phone column (labels from en/de/ja): packs (up to 1802 px),
  mistake notebook (578), admin audit (de 401), admin users (de 351), moderation (de 321), script modes (de 391),
  Community (ja 327), shared journals (ja 324) overflow or touch the edge; the class assignments and the reader's
  sources are data-driven. All of these use `scroll`; the reader rail's one-off scrolling CSS gives way to it. Rows
  that fit (deck tabs, corrections, import, reports, group page, challenges, group feed) keep the wrapping row.
- Progress has no activity widget today (`surfaces: ['home']`): the e2e checks Home only.
- The scroll mode is pixel-identical to the wrapping row where the tabs fit: the row's 1px bottom padding reaches over
  the rail's rule (justified in `sizes.justified.json`). First try (underline at `bottom: 0`, negative margin only)
  moved the rule 1px and changed the Community baselines; fixed, no baseline changes.
- Screenshot baselines: none changed (Home's activity and flashcards widgets are below the first screen at both
  widths; Community's row fits). Before/after shots: `docs/superpowers/screenshots/487/` (ja, 360 px, Day and Night).
- Size lint: `ActivityHeatmap.svelte` lost literal sizes (baseline lowered: font-size 133, radius 37, spacing 190).

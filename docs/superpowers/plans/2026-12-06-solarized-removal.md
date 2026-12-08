# Remove the Solarized themes (v0.11.0 follow-up)

Owner decision: "if the theme contrast fails, we remove it". The v0.11.0 handoff (open item 13) and the release
notes' Known limits say the initial on a face (`Face`, the avatar) stays below 4.5:1 in Solarized Light and Dark.
Branch `fix/v0110-solarized` from `feature/v0.11.0`.

## Measurement (step 1)

Every built-in theme, measured with the app's own code (`#lib/theme/contrast.ts` `review`, `#lib/theme/derive.ts`,
the four `Face.svelte` tint pairs read the way `Face.contrast.test.ts` reads them), 2026-12-06. The pairs every
built-in theme is held to: `text` on `panel` 4.5, `onAccent` on the default accent 4.5, Mastered 3 on `panel`
(`builtin_test.go`), the face initial on each of its four tints 4.5 (contract "Design rules": "4.5:1 in every built-in
theme"; `Face.contrast.test.ts`), and the component tests that run over every built-in theme without exceptions (Tag,
focus ring, heatmap, highlights, stage 0 `--muted` 3:1). The staged-upload review's other pairs are measured and
reported, required only of the house themes (README "Contrast", `TestHouseThemesPassTheReview`).

Result: only Solarized Light (face initial 3.74–4.04) and Solarized Dark (4.14–4.47) fail a required pair. The full
table is in the builder report.

## Tasks

1. Tests first (red): web `Face.contrast.test.ts` without its `BELOW` exception; web `appearance.test.ts` resolves a
   stored `solarized-light` / `solarized-dark` against the real built-in list to qinqin Day / Night; Go
   `TestRemovedThemesAreNotBuiltIn` (no `solarized` pack, no `solarized-*` theme), `TestParseChoiceKeepsARemovedTheme`
   (the row is not rewritten), `TestImportAcceptsAFormerBuiltinID`; the `themes-api.json` fixture without the pack.
2. Remove: `server/internal/themes/builtin/solarized/`, `builtinOrder`, the Button `FILLED_BELOW` entries, the
   `solarized-light` screenshot baselines, `Solarized` in `sentenceCaseNames.json`.
3. Docs: contract README (built-in list, measured pairs, a Ruling), CHANGELOG entry 153, wiki
   (Appearance-and-themes, Data-pack-format, Settings-tour, API-Reference), `LICENSING.md`, `docs/sources.md`,
   release notes (Known-limits line out, a removal line in, an Upgrading note), the handoff's open item 13.

Ruling: only Solarized is removed — it is the only built-in theme below a pair every built-in theme must reach; the
other editor themes' pairs below the review minimums (Catppuccin Latte, Dracula, Nord, Gruvbox, Rosé Pine Moon and
Dawn, Catppuccin Frappé, Everforest, Kanagawa) are measured and reported by design, and their text uses
`readableMuted` / `readableBad` / `readableGrades` — cost if wrong: the owner meant every review check, and those nine
themes go in a follow-up.

Ruling: the two ids and the pack id are not reserved — the contract makes ids unique among the built-in themes the
binary has (no reserved list), and its removed-pack ruling wants "the choice comes back when the pack does": an
administrator who installs Solarized as a theme pack gives everyone who had chosen it their theme back — cost if
wrong: a pack could use `solarized-light` for different colours, and a person who had chosen Solarized would see that
pack's theme instead of qinqin Day.

Ruling: no migration — clients already resolve a theme that is not installed to the slot's default (contract
"Resolve"; `resolveAppearance`), and the row is left as it is (contract) — cost if wrong: none; a stored
`solarized-*` id is a valid id that simply paints the default.

i18n: no catalogue string names Solarized (theme names come from the theme data), so no key is removed or added.

## Local follow-up

- None beyond the gates in the report.

## Execution record

- Red first: `Face.contrast.test.ts` (8 failures: both Solarized themes, four tints each), `appearance.test.ts` (3
  fallback cases), Go `TestRemovedThemesAreNotBuiltIn`, `TestParseChoiceKeepsARemovedTheme`,
  `TestImportAcceptsAFormerBuiltinID`, `TestListThemes` (fixture with ten packs). All green after the removal.
- Contract 153 (placeholder): `version.go`, `version/version.json`, `themes-api.json`, README, CHANGELOG.
- Screenshot baselines: `solarized-light/home.{phone,desktop}.png` removed with the theme; changed on purpose:
  `qinqin-day/settings.desktop.png` and `qinqin-night/settings.desktop.png` (the light theme list on the Appearance
  pane loses the Solarized row). No other shot changed.
- Gates: gofmt 0, go vet ok, go test ./... (only the two known `internal/ai` failures, plus
  `internal/api` `TestResetConcurrentUsesOneWinner`, a flake that also fails on the base commit, 1 in 80), schemadoc
  --check ok; npm ci, svelte-kit sync, check (0 errors, 0 warnings), build ok; vitest 1149 files, 20788 passed, 3
  skipped, no errors; e2e `screenshots` + `theme-editor` + `reading-settings` (Chromium 159) 81 run, the two settings
  shots red until regenerated, then 76/76 screenshots green; `node --test scripts/*.test.mjs` 418 passed, 0 failed;
  gen-api-docs --check and check-sources ok.

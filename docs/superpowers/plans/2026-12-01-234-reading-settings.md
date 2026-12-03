# #234 — accessibility: dyslexia- and low-vision-friendly reading settings (2026-12-01)

Issue #234 (milestone v0.10.0). Branch `feature/v0100-234-reading-settings` from `feature/v0.10.0` at `7da3754e`.
**Contract 76** (the orchestrator renumbers). No migration: the settings live in the existing `appearance` row, the
font packs in the existing `font_packs` / `font_slices` tables.

The owner decision (2026-11-27) overrides the body: **Atkinson Hyperlegible and OpenDyslexic, both SIL OFL (check the
licence files at download).**

## Inputs read

- The issue and its one comment; `2026-11-27-v0.10.0-plan.md` §3 row #234, §4 phase 7, §5;
  `handoffs/2026-11-30-v0100-progress.md` (Lessons); `handoffs/2026-11-29-v090.md` §8.
- `docs/contracts/fonts/` (font packs, `faces.json`, `GET /api/fonts`, "Choosing a face"), `scripts/prepare-font-pack.mjs`
  and `scripts/fonts/` (pins, slicing, renaming), `server/internal/fonts`, `seed_notice_test.go`
  (`TestCommittedPackNotices`), `scripts/check-sources.mjs`, `docs/sources.md` ("Interface font", "Hanzi and kanji
  font packs").
- `docs/contracts/themes/` (the `appearance` row, contrast, derived and fixed tokens, the built-in packs),
  `lib/theme/*`, `lib/fonts/*`, `app.css`, `app.html` (first paint), `Settings → Appearance`.
- `docs/contracts/reader/display-settings.json` (per-workspace reader settings: `rubyScale`, `font`, …) and the
  unmerged #150 branch (`feature/v0100-150-vertical`: `writing-mode: vertical-rl` on the reading column, a per-book
  choice in `reader.writingModes`).

## The sources (checked 2026-12-01)

| Face | Source (pinned) | Licence file |
| --- | --- | --- |
| Atkinson Hyperlegible 1.006 (Regular, Italic, Bold, Bold Italic) | [googlefonts/atkinson-hyperlegible](https://github.com/googlefonts/atkinson-hyperlegible) at `1cb311624b2d` (the commit google/fonts `ofl/atkinsonhyperlegible` was built from), `fonts/webfonts/*.woff2` | `OFL.txt`: SIL OFL 1.1, "Copyright 2020 Braille Institute of America, Inc.", **no** Reserved Font Name; byte-identical to google/fonts' copy |
| OpenDyslexic (Regular 0.990, Italic, Bold, Bold Italic 0.950) | [antijingoist/opendyslexic](https://github.com/antijingoist/opendyslexic) at `1824da5c0e41` (main, 2025-08-11; the newest tag v0.91.12 is from 2019), `compiled/OpenDyslexic-{Regular,Italic,Bold,BoldItalic}.woff2` | `OFL.txt`: SIL OFL 1.1, "Copyright (c) 2019-07-29, Abbie Gonzalez (https://abbiecod.es\|support@abbiecod.es), with Reserved Font Name OpenDyslexic. Copyright (c) 12/2012 - 2019" |

Both reachable here (raw.githubusercontent.com and git over the proxy). Both upstreams publish **their own WOFF2
files**; OpenDyslexic's fonts are CFF-flavoured, which the pack script's renamer refuses, and the OFL-FAQ (2.2, 2.6)
makes a subset a Modified Version that may not carry a Reserved Font Name.

## Design

### Two Latin font packs, committed and seeded

- `scripts/prepare-font-pack.mjs` learns **whole-file sources** (`whole: true`): the upstream WOFF2 files are pinned
  (URL at a commit, sha256, bytes) and copied **byte for byte**, one file = one slice whose `unicodeRange` is the
  font's whole cmap (read after decompressing with the build-time fontverter). No subsetting, no renaming: the pack
  distributes the authors' own files. `ATTRIBUTION.md` says so, `LICENSE` is the upstream `OFL.txt` byte for byte.
- The contract's `faces.json` gains two faces and a script: **`legible`** and **`dyslexic`**, script **`Latn`**
  (a Latin face only with `Latn`, a CJK face only with a CJK script; otherwise `bad-script`). `GET /api/fonts` orders
  `sans, serif, kai, legible, dyslexic` and `Hans, Hant, Jpan, Latn`. Families `qq-legible-Latn`, `qq-dyslexic-Latn`.
- The two packs (`atkinson-hyperlegible` ≈ 97 KB, `opendyslexic` ≈ 440 KB) are **committed** under `plugins/data`, so a
  fresh stack seeds them, and `qinqin serve` installs a bundled **Latin** font pack whose id has no row yet (an
  administrator's uninstall stays) — the lemma-pack rule — so an upgraded server gets them without a re-seed.
- Licensing: `docs/sources.md` gets a "Reading fonts" section with both copyright lines and the RFN;
  `check-sources` gets rule **j**: every font pack under `plugins/data` ships a `LICENSE` that is the SIL OFL 1.1, and
  each `Copyright` line of it appears verbatim in `docs/sources.md` and in the pack's `attribution` or `notice`;
  `TestCommittedPackNotices` lists both packs with their notices.

### The reading settings (the `appearance` row, per account)

New members, each parsed on its own (an invalid value takes its default), written like the others:

| Member | Values | Default | Effect |
| --- | --- | --- | --- |
| `latinFont` | `default`, `legible`, `dyslexic` | `default` | the Latin face (below) |
| `uiSize` | 100, 115, 130, 150 (a number snaps to the nearest) | 100 | interface text: the root font size × uiSize/100 |
| `studySize` | 100, 125, 150, 175, 200 (snaps) | 100 | study text where one reads it at length (below) |
| `lineSpacing` | `normal`, `relaxed`, `loose` | `normal` | line heights × 1, 1.2, 1.4 (`--line-body` 1.5 → 1.8 / 2.1; the reader's 2.2 → 2.64 / 3.08); text without a line height of its own goes from the browser's normal to 1.5 / 1.8 |
| `letterSpacing` | `normal`, `wide`, `wider` | `normal` | 0, 0.06em, 0.12em — Latin text only |
| `wordSpacing` | `normal`, `wide`, `wider` | `normal` | 0, 0.08em, 0.16em — Latin text only |
| `contrast` | `system`, `standard`, `high` | `system` | `high`, or `system` on a device that prefers more contrast, paints the high-contrast theme of the slot's scheme |
| `readingRuler` | boolean | `false` | the reader's reading ruler |

The largest values together are WCAG 1.4.12's text spacing (line 1.5×, letter 0.12em, word 0.16em).

**High-contrast themes**: `qinqin-contrast-light` and `qinqin-contrast-dark` join the built-in `qinqin` pack (shown in
the theme picker like every theme). Every check of the review reaches **7:1** (AAA), on `panel`, `chrome` and
`raised`, for text, muted, bad and the grades; accents ≥ 7:1 on panel; `onAccent` ≥ 7:1 (a Go test pins it).

### What the Latin face applies to (Ruling below)

`--font-ui` (the interface stack) becomes `qq-<face>-Latn`, then the system copy of the face (`Atkinson
Hyperlegible` / `OpenDyslexic`), then a fallback (Verdana / Comic Sans MS), then Figtree's stack. So the interface,
glosses, translations, notes, romanisations (pinyin, romaji) and everything else not tagged as Chinese or Japanese
study text use it; study text (`[lang|=zh]`, `[lang|=ja]`) stays on the hanzi face (`--font-hanzi`), including the
Latin letters and digits inside it. The slices' `unicode-range` keeps kana and hanzi of a Japanese or Chinese
**interface** on the system CJK fonts. Letter and word spacing follow the same split: on everything, reset to normal
inside CJK study text (spacing out hanzi breaks words), back on in romanisations.

### Study text size

`--study-scale` multiplies the font size of the surfaces where study text is read at length: the reader column,
the study card's prompt and answer (`.fp-word`, `.fp-sentence`, `.fa-word`, the sentence, read and vocab cards' sentences),
the lookup popup's headword and the entry page's headword; a headword already 2.5–4rem grows at most 1.5×. Lists,
chips and tags follow the interface size only.

### The reading ruler (reader)

A band the height of one line behind the text of the reading column (`--selected-wash` with a hairline in `--accent`
above and below; forced colours: `Highlight` outline). It follows the line under the pointer (mouse move), the line
last tapped, and the word opened in the lookup; arrow-key reading is not changed. In vertical text (#150's
`writing-mode: vertical-rl`) the band is a column the width of one line. Pure geometry (`ruler.ts`: the band of a
caret rectangle in the column's coordinates, horizontal or vertical) is unit-tested; the band never moves with an
animation.

### First paint

The reading variables of the last paint are kept on the device (`qinqin.reading.last.v1`, beside the last theme
tokens) and `app.html` applies them before the app loads (a test runs both and compares), so a 150 % interface does
not jump from 100 % on every start.

## Rulings

- Ruling: **the Latin faces ship the authors' own WOFF2 files unmodified, one file per slice** — subsetting or
  converting makes a Modified Version (OFL-FAQ 2.2, 2.6) that may not use the Reserved Font Name "OpenDyslexic" and
  must be renamed, and OpenDyslexic is CFF, which the renamer does not handle; whole Latin files are 23–118 KB, so
  slicing buys nothing — cost if wrong: a few hundred KB more than a subset on the first use.
- Ruling: **the packs are committed and installed at serve start when absent** — an accessibility setting that needs an
  administrator to find and install a pack first is not one; together ≈ 540 KB; an uninstall is respected (the
  lemma-pack rule) — cost if wrong: an administrator who does not want them uninstalls them once.
- Ruling: **new faces `legible` and `dyslexic` with script `Latn`** in the font contract, not a new pack type — the
  storage, serving, caching and credits of font packs fit unchanged — cost if wrong: a later Latin serif or mono face
  is one more enum value.
- Ruling: **the Latin face applies to all text that is not Chinese or Japanese study text** (interface, glosses,
  translations, romanisations); study text, with any Latin inside it, stays on the hanzi face — Atkinson and
  OpenDyslexic have no CJK glyphs, and mixing a Latin face into a CJK line changes its rhythm; a dyslexic reader of
  the interface and translations gets the face everywhere it can help — cost if wrong: pinyin in Atkinson lacks
  third-tone vowels (ǎ ǐ ǒ ǔ ǚ), which fall back per glyph to the next font, as Figtree's do today; OpenDyslexic
  covers them.
- Ruling: **reading settings live in the `appearance` row (per account), not the workspace's reader settings** —
  the issue asks for per account, and a reading need is the person's, not the language's; the reader's own
  `rubyScale` and `font` stay per workspace — cost if wrong: a per-workspace size later overrides the account one.
- Ruling: **the interface size scales the root font size (rem), capped at 150 %; study text up to 200 %** — a
  rem-based layout scales as a whole; 150 % keeps every screen usable at 360 px (checked by the phone-width test at
  the largest values), browser zoom still adds more — cost if wrong: a few px-sized details do not scale.
- Ruling: **study size scales the reading surfaces only** (reader, study card, popup headword, entry headword, text
  viewer) — a multiplier on every element with a study `lang` compounds when nested and fights each component's own
  size — cost if wrong: study text in lists stays at interface size.
- Ruling: **letter and word spacing apply to Latin text only** — spaced-out hanzi read as separate words, and Chinese
  and Japanese have no word spaces; CJK gets the line spacing instead (room for furigana and pinyin) — cost if wrong:
  none known.
- Ruling: **`contrast: system` (the default) follows `prefers-contrast: more`** and paints the high-contrast theme of
  the slot's scheme over the chosen theme — the issue asks to respect the system preference; `standard` opts out —
  cost if wrong: a person with Increase Contrast on who wants their own theme sets Standard once.
- Ruling: **high-contrast themes are built-in house themes** (`qinqin` pack, CC BY 4.0) — they must be present on
  every server and pass a stricter bar the house controls — cost if wrong: two more themes in the picker.
- Ruling: **the ruler follows the pointer, a tap and the opened word**, not a reading position it computes — the person
  decides where they read; no motion — cost if wrong: a keyboard-only reader moves it by opening words.
- Ruling: contract **76**, no migration.

## Tasks

1. Plan (this file).
2. Font packs, test first: the `Latn` faces in Go and the JS validator (fixtures), whole-file sources in the pack
   script (synthetic-font test), the two packs built and committed, serve-time install, `check-sources` rule j,
   `TestCommittedPackNotices`, `docs/sources.md`.
3. High-contrast themes, test first (AAA test, `themes-api.json`, house review).
4. The `appearance` row, test first: `appearance.json` (defaults, adjustments, parse, resolve with `prefersMore`,
   write), web `appearance.ts`; the Go backup test's example row.
5. Web apply: reading variables on `:root`, `app.css` / `hanzi.css`, the Latin stack, `packFaces` faces, the
   first-paint script; tests.
6. Settings → Appearance: a Reading section with the preview; reader line height, study size, the reading ruler.
7. Strings en/de/ja with notes; two teacher agents per language.
8. e2e: `reading-settings.spec.ts`; `phone-width.spec.ts` at the largest settings.
9. Contract docs (fonts, themes, CHANGELOG, version 76), wiki, `NEXT.md`, gates.

## Local follow-up

- Look at both faces on a real phone and in the Android WebView shell (font loading from `/fonts/`, the sizes at 150 %
  / 200 %, the ruler following a finger; whether the WebView reports `prefers-contrast: more` for Android's
  high-contrast text).
- macOS / iOS Increase Contrast and Windows contrast themes: `contrast: system` switches to the high-contrast theme
  (forced colours on Windows override the theme anyway).
- The reader in vertical text once #150 is merged: the ruler as a column in the real vertical layout, line spacing
  between columns, the study size.
- An upgraded server (not a fresh one): `qinqin serve` installs the two packs at start (tested against a database,
  not on a real upgrade).
- Screen readers: the Reading section's radio groups and hints with VoiceOver and TalkBack.
- A reader with dyslexia or low vision tries the settings (the values are standard ones, not tested with people).

## Execution record

- **Plan first** (`3fa292f9`).
- **Sources checked** (2026-12-01): both upstreams reachable from the container (raw.githubusercontent.com and git);
  both `OFL.txt` read in full (SIL OFL 1.1; Atkinson: no RFN; OpenDyslexic: RFN "OpenDyslexic"); the OFL-FAQ 2.2/2.6
  read (shipped in the OpenDyslexic repository). OpenDyslexic's fonts are CFF (`OTTO`): the existing renamer refuses
  them, which decided the whole-file packs. Coverage measured: Atkinson has 342 code points and lacks ǎ ǐ ǒ ǔ ǖ ǘ ǚ ǜ
  (Figtree lacks most of them too), OpenDyslexic 1,634 and covers pinyin.
- **Font packs, test first** (`bc702461`): the `Latn` fixture cases (valid, `bad-script` both ways, an unknown face)
  failed in Go and JS, then passed; the whole-file build test, `oflCopyright` and the committed-pack test failed (no
  export), then passed; the packs were built by the script from the pinned URLs (every file matched its pin) and
  committed; check-sources rule j tests failed, then passed; `TestAutoInstallReadingFonts` failed to build (no
  function), then passed, also against the committed packs (eight faces in contract order).
- **High contrast, test first** (`73d30df9`): `TestHighContrastThemesReachAAA` failed (undefined ids), then passed;
  the colours were tuned in a scratch script until every pair on panel, chrome and raised reached 7:1.
- **Appearance row, test first** (`604c64af`): the extended `appearance.json` failed 32 web cases, then passed; the
  Go backup and core-row tests decode the new example row unchanged.
- **Web** (`c72ec2a8`): `reading.dom.test.ts` (vars, stacks, first paint run against `applyReading`) failed (no
  module), then passed; `ruler.test.ts` failed, then passed (one expected value was my arithmetic slip, fixed in the
  test). **Not test-first**: the store's contrast media listener (its test was written after), `changeFrom` over all
  members (the test updated after), the Settings UI, the CSS rules (rule-text tests; jsdom does not substitute
  `var()`, so the computed spacing is checked in Chromium by the e2e spec), `ReadingRuler.svelte` (e2e only).
- **i18n** (`7f160c8f`, `0bdf9a5e`): 31 keys plus the Sources notes, two teacher agents per language, twice; see
  `docs/i18n/{de,ja}/REVIEW.md` "Reading settings". German: Lernsprache, „Buchstabenabstand“ (Zeichen are hanzi),
  „Groß / Größer“ (a lone „Weiter“ reads as Continue), „hebt hervor“ (never „markiert“), a non-breaking space before
  %. Japanese: ロービジョン (not 弱視), ハイコントラスト, 学習言語の文字の大きさ, 「リーダーに行ガイドを表示」.
- **Sources page, test first** (`0bdf9a5e`): a Latin pack had been credited as "a modified (subset, renamed) version";
  the test failed, then passed with no such line and a note that the reading fonts are unmodified.
- **Docs** (`d5e699c7`): contracts (fonts, themes, CHANGELOG, index, version 76), wiki Appearance and themes,
  `NEXT.md`, `docs/sources.md` "Reading fonts", the Dockerfile comment.
- **e2e** (`cd4db843`): `reading-settings.spec.ts` (its own server seeded with the two committed packs: the settings
  apply, the dyslexic face loads from the pack, letter spacing on Latin text only, the high-contrast theme, the row
  saved, the first paint after a reload; the ruler under the pointer, moving with the line, in a vertical-rl column,
  gone when off) passed at its first run. `phone-width.spec.ts` gained a test at the largest values (150 %, 200 %,
  widest spacing, the dyslexic fallback, high contrast, the ruler) over nine paths and a study session, measuring every
  path before failing. It found the activity scope switch on Home, the forecast range on Stats, the Sources licence
  texts (`cd4db843`) and, in German, the deck list's buttons (`0106dbd3`); all now wrap.
- **Gate fixes** (`82210536`): the full vitest run caught the romanisation lint (the preview's pinyin: the settings
  component is listed as a renderer, it asks `useRomanisation()`; a Sources field named `reading` renamed) and the
  token table (`--line-body` is now `calc(1.5 * var(--line-scale, 1))`, README and test).
- **Gates** (2026-12-01): Go `gofmt -l` empty, `go vet` clean, `go test ./...` 72 packages ok, only the known
  `internal/ai` `TestHostnameResolvingToEmbeddedFormIsRefused`; web `npm run check` 0 errors, `npm run build` ok,
  `vitest` 915 files / 18,207 tests passed (3 skipped); e2e full run (all three projects) 196 passed, 1 skipped, 1
  failed (German deck list, fixed in `0106dbd3`; the largest-settings test then passed in chromium, chromium-de and
  chromium-ja); root `node --test scripts/*.test.mjs` 285 passed (2 skipped), `gen-api-docs --check`,
  `check-sources` and the conflict-marker grep clean.
- **Merge of `feature/v0.10.0` at `39b832e4`** (with #150, #310, #324, #230, #372, #152; `d7a20609`): conflicts only in
  the CHANGELOG, `NEXT.md`, `notes.json` and the i18n review and glossary files, all kept from both sides; `BookView.svelte`
  merged by itself. In #150 the chapter's `<article>` is the sideways-scrolling vertical column and the ruler's host, so
  the band's position now adds the host's scroll offset and follows the host's scroll. The e2e spec now opens a real
  declared-vertical book (instead of setting `vertical-rl` by hand): the band is a column one line wide over the pointed
  glyph, also after scrolling to the last lines and after a scroll alone. Not seen failing first: the offset fix was
  written from #150's layout before the test ran.
- **#150 (before the merge)**: not merged into this branch. The ruler reads the column's computed `writing-mode` (tested by setting
  `vertical-rl` on the column in the e2e spec), the reader's line height and study size live on `.chapter-text`, which
  #150 keeps; a merge conflict is likely only in `BookView.svelte` around the `<article>` (one added line and a style
  rule).
- **Merge of `feature/v0.10.0` at `2805a51c`** (#323, the permission table; `e7a66ae9`): the only conflict was the CHANGELOG,
  and both entries were kept. #234 adds no routes, so there is no `route{}` owner and no `authzProbes` entry.
  `TestContractVersionMatchesTheChangelog` wants the top entry to match `ContractVersion` (77 from #323), so #323's
  entry heads the changelog and #234 stays 76 below it (`18b9a4c0`). The orchestrator renumbers.
- **Gates after both merges** (2026-12-01):
  - Go: `gofmt -l` empty and `go vet` clean. In `go test ./...`, 76 packages passed, plus the known `internal/ai` failure. The only other failure was `internal/api` `TestContractVersionMatchesTheChangelog` (fixed in `18b9a4c0`; re-run ok). `internal/api` was not re-run in full after that fix.
  - Web: `npm run check` 0 errors; `npm run build` ok; `vitest` 929 files / 18,421 tests passed, 3 skipped.
  - Full e2e (all three projects): 215 passed, 1 skipped.
  - Repo root: `node --test scripts/*.test.mjs` 290 passed, 2 skipped. `gen-api-docs --check`, `check-sources` and the conflict-marker grep are clean.

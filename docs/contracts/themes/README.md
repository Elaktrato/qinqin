# Themes: theme files, contrast, derived tokens, the `appearance` row

Colour themes are data (#96). A theme is a set of colour tokens in a JSON file; themes arrive in packs of type
`theme` (format `themes-json`), built-in ones ship inside the server binary, and every client paints with the
same tokens derived by the same rule. Design: `docs/superpowers/specs/2026-11-16-visual-rework-design.md` §6, §7,
§12; plan: `docs/superpowers/plans/2026-11-17-vr-themes.md`.

## Theme file

A theme pack holds `manifest.json` (the usual pack fields; `type: "theme"`, `format: "themes-json"`, **no**
`language` or `languages`), `themes.json`, and its licence files. `themes.json` is a JSON **array** of 1–64
themes, at most 262,144 bytes:

```json
[{ "id": "catppuccin-mocha", "name": "Mocha", "family": "Catppuccin", "scheme": "dark",
   "colors": { "chrome": "#11111b", "panel": "#1e1e2e", "raised": "#313244", "line": "#45475a",
               "text": "#cdd6f4", "muted": "#a6adc8", "good": "#a6e3a1", "warn": "#f9e2af", "bad": "#f38ba8",
               "gradeAgain": "#f38ba8", "gradeHard": "#fab387", "gradeGood": "#a6e3a1", "gradeEasy": "#89b4fa" },
   "accents": { "mauve": "#cba6f7", "blue": "#89b4fa" }, "defaultAccent": "mauve" }]
```

| Member | Rule |
| --- | --- |
| `id` | `^[a-z0-9]+(-[a-z0-9]+)*$`, at most 64 bytes; unique in the file, and on a server unique among the built-in themes and every installed pack |
| `name` | 1–64 code points, no control character, no leading or trailing white space |
| `family` | optional; the same rule as `name` (the picker groups by it, else by the pack name) |
| `scheme` | `light` or `dark` |
| `colors` | exactly the 13 keys below, each `#rrggbb` in **lower case** |
| `accents` | 1–16 members; key `^[a-z][a-z0-9-]{0,31}$`, value a colour; **the file's order is kept** (the picker shows them in that order) |
| `defaultAccent` | a key of `accents` |

Colour tokens (design §6): `chrome` (the window frame: top bar, drawer, rail), `panel` (the content surface,
menus, sheets), `raised` (hover, selected row, inset surfaces), `line` (lines and outlines), `text`, `muted`
(secondary text), `good`, `warn`, `bad` (semantic states), `gradeAgain`, `gradeHard`, `gradeGood`, `gradeEasy`
(the four grade buttons).

## Validation

Theme files are strict: a member the contract does not name, a member written twice in one object (anywhere),
an upper-case or short hex, a colour with alpha are refused. The **first** problem is reported as a stable
`code` and a JSON `path` (`$[1].colors.panel`), checked in this order:

1. the file: size (`too-large`), JSON (`bad-json`), an array (`not-an-array`), 1–64 themes (`no-themes`,
   `too-many-themes`);
2. theme by theme, in file order: an object (`not-an-object`), a repeated member (`duplicate-member`), an unknown
   member, first in file order (`unknown-member`), a missing member in the order `id`, `name`, `scheme`,
   `colors`, `accents`, `defaultAccent` (`missing-member`), `id` (`bad-id`, then `duplicate-id`), `name`
   (`bad-name`), `family` (`bad-family`), `scheme` (`bad-scheme`), `colors` (object, repeated, unknown, then the
   13 keys in token order: `missing-member` or `bad-colour`), `accents` (object, repeated, `no-accents`,
   `too-many-accents`, then each member in file order: `bad-accent-key`, `bad-colour`), `defaultAccent`
   (`bad-default-accent`).

A pack whose `themes.json` fails is refused at upload (400 `pack_invalid`, message `invalid pack: themes.json: <code> at <path>`) and by
`qinqin seed`; nothing is stored. Fixture: `theme-file.json`.

## Contrast

Contrast is **measured and reported**, never a reason to refuse a theme (design §7).

- Relative luminance (WCAG 2.2): each sRGB channel `c = v/255` becomes `c/12.92` when `c <= 0.04045`, else
  `((c + 0.055)/1.055)^2.4`; `L = 0.2126 R + 0.7152 G + 0.0722 B`.
- Ratio: `(L1 + 0.05)/(L2 + 0.05)` with `L1` the lighter, **rounded to two decimals half up**
  (`floor(r*100 + 0.5)/100`). Every comparison uses the rounded ratio, so implementations in IEEE doubles agree.
- The review checks of one theme, in this order: `text` on `panel`, `text` on `chrome`, `muted` on `panel`,
  `muted` on `chrome`, `muted` on `raised`, `bad` on `panel` (each at least **4.5**); `gradeAgain`, `gradeHard`,
  `gradeGood`, `gradeEasy` on `panel` (at least **3**); `onAccent` on `accent:<defaultAccent>` — the derived
  on-accent colour (Derived tokens) on the default accent, button text — (at least **4.5**); every accent
  `accent:<key>` on `panel` (at least **3**), in file order. Each check is `{fg, bg, min, ratio, pass}`;
  `failing` counts the checks that do not pass. Every built-in theme passes `text` on `panel` and `onAccent`
  (`server/internal/themes/builtin_test.go`).

Fixture: `contrast.json` (single ratios, including both sides of the rounding at 4.5 and 3, and the review of
Catppuccin Mocha and Latte, and of Solarized Light — no longer built in — with the blue accent, whose on-accent
check fails).

**The licence review** (`POST /api/admin/packs`, the staged upload): for a theme pack the answer carries
`themes: [{id, name, family, scheme, checks: [{fg, bg, min, ratio, pass}], failing}]` in file order (other pack
types have no `themes` member). `family` is `""` when the theme has none. The admin installs a pack with failing
checks like any other; the web shows the table with the result in words, not by colour alone. Pinned by
`server/internal/api/pack_stage_theme_test.go` against `contrast.json`.

## Derived tokens

Never in a theme file; computed by every client from the theme and the person's accent (design §6; v0.11.0 design
§6 for `hair`, `stages` and `charts`). Ratios are the rounded ones of the Contrast section. `alpha(c, p)` appends to
`#rrggbb` the two lower-case hex digits of `floor((p*255 + 50)/100)` (14 → `24`, 16 → `29`, 24 → `3d`, 32 → `52`,
41 → `69`, 55 → `8c`, 58 → `94`, 100 → `ff`); the result is drawn over whatever surface it sits on (CSS `#rrggbbaa`,
Compose ARGB). `mix(a, b, p)` moves each channel of `a` toward `b` by `p` percent: `a + floor(((b − a)·p + 50)/100)`
per channel (integer arithmetic; `floor` toward minus infinity, so both directions round half up).

| Token | Rule |
| --- | --- |
| `accentChoices` | the accent keys whose ratio on `panel` is at least 3, in file order; empty → `[defaultAccent]` |
| `accentKey` | the requested key when it is in `accentChoices`, else `defaultAccent` (also for no key, an unknown key, an accent below 3:1) |
| `accent` | the colour of `accentKey` |
| `onAccent` | `chrome` when `ratio(chrome, accent) >= ratio(#ffffff, accent)`, else `#ffffff` (text on a filled accent) |
| `hair` | `alpha(line, 55)` when `ratio(line, panel) >= 7` (the high-contrast themes keep strong lines); else `alpha(line, 41)` on a `light` theme and `alpha(muted, 16)` on a `dark` one — separators, 1px (qinqin Day gives the canvas `#e8f3f8` on white, Night the canvas `rgba(174,187,219,0.16)`) |
| `accentTints` | `{"14", "32", "58", "100"}` → `alpha(accent, p)` |
| `primaryWash`, `selectedWash` | `alpha(accent, 14)` — the one primary action's background; the selected reader word |
| `stages` | the study stages (`docs/contracts/stages/`): `{none: hair, new: tint 14, learning: tint 32, young: tint 58, mature: tint 100, mastered}` — `none` (not studied) is an **outline** (no fill), the others fills. `mastered` = `mix(accent, text, 65)` on a `light` theme, `mix(accent, text, 90)` on a `dark` one, or `text` when that mix is below 3:1 on `panel` (Day `#153760`, Night `#e7fdfe`; every built-in theme reaches 3:1 without the fallback, `builtin_test.go`) |
| `charts` | the four series of a chart with several series, **fixed per scheme** (validated with the dataviz validator for Day and Night, design §6): `light` `[#0077b3, #f47230, #00b894, #f2a600]`, `dark` `[#338ced, #e76624, #00a888, #d28e05]`. A one-series chart uses `accent` or the stage colours. Measured, not required: on white the last three light series are 2.88, 2.54 and 2.05:1, so a chart always names its series in a legend or table (never colour alone) |
| `readingAccent` | `accent` when `ratio(accent, panel) >= 4.5`, else `text` — small accent-coloured text (readings) |
| `readableBad` | `bad` when `ratio(bad, panel) >= 4.5`, else `text` — error text; a non-colour cue (a bar in `bad`, a graphic at 3:1) marks it as an error either way |
| `readableMuted` | `muted` when `ratio(muted, panel) >= 4.5`, else `text` — secondary text (hints, group labels); `muted` itself stays for non-text uses |
| `readableGrades` | `{again, hard, good, easy}`: each grade colour when `ratio(grade, panel) >= 4.5`, else `text` — the grade names on the grade buttons (#101); their underline keeps the grade colour (a line needs 3:1) |
| `focusRing` | `accent` when its ratio is at least 3 on `panel`, `raised` and `chrome` (every surface a focused control sits on), else `text` — the keyboard focus ring |
| `floatEdge` | the 1px outline of a floating layer (menu, popup, sheet, dialog, drawer, toast): `hair` on a `light` theme (the float shadow sets the layer apart); on a `dark` theme, where a shadow does not show, `line` when its ratio is at least 3 on `panel`, `raised` and `chrome`, else the first `mix(panel, text, p)` for `p` = 5, 10, …, 100 that reaches 3 on all three, else `text` (WCAG 1.4.11; Night `#797385`, 3.78:1 on its chrome; every built-in dark theme reaches 3:1 without the fallback, `builtin_test.go`) |
| `highlightWash` | `alpha(warn, 24)` — reader highlights |
| `highlights` | `{yellow, green, blue, pink}` — the four reader highlight colours, named by what they show: `yellow` is `warn`; the others are `hue(warn, 135)`, `hue(warn, 225)`, `hue(warn, 330)`. `hue(c, H)` keeps the largest and the smallest channel of `c` (`max`, `min`, 0–255, so HSL saturation and lightness stay) and puts the spread `d = max − min` on hue `H`: with `h = H/60`, `x = min + floor(d·(1 − |h mod 2 − 1|) + 0.5)`, the channels (R, G, B) are, by sector `floor(h)`, 0: (max, x, min), 1: (x, max, min), 2: (min, max, x), 3: (min, x, max), 4: (x, min, max), 5: (max, min, x). The steps used are quarters and halves of `d`, exact in doubles. Named by hue, not by role (never `accent` or `good`), so they keep their name in every theme and with every accent; marks are `alpha(colour, 24)` washes (yellow = `highlightWash`) under `text`, swatches the full colour |
| `wordMarks` | `new`: `{color: accent, style: "solid"}`, `learning`: `{color: warn, style: "dotted"}`; known words have none |
| `correctionMarks` | `mistake`: `{color: gradeAgain, style: "wavy"}`, `suggestion`: `{color: gradeEasy, style: "dotted"}` |

Every mark keeps its line style in forced-colours mode (the colour becomes the system colour; the shape carries
the meaning). CSS custom properties the web sets on `:root` (Android names its Compose tokens the same way in
camelCase):

| Property | Value |
| --- | --- |
| `--chrome`, `--panel`, `--raised`, `--line`, `--text`, `--muted`, `--good`, `--warn`, `--bad` | the theme's colours |
| `--grade-again`, `--grade-hard`, `--grade-good`, `--grade-easy` | the grade colours |
| `--accent`, `--on-accent`, `--hair`, `--reading-accent`, `--readable-bad`, `--readable-muted`, `--focus-colour`, `--float-edge` | derived (`--focus-colour` is `focusRing`, `--float-edge` is `floatEdge`) |
| `--readable-grade-again`, `--readable-grade-hard`, `--readable-grade-good`, `--readable-grade-easy` | `readableGrades` |
| `--accent-14`, `--accent-32`, `--accent-58`, `--accent-100` | the accent tints |
| `--primary-wash`, `--selected-wash`, `--highlight-wash` | the washes |
| `--highlight-yellow`, `--highlight-green`, `--highlight-blue`, `--highlight-pink` | the highlight colours |
| `--stage-none`, `--stage-new`, `--stage-learning`, `--stage-young`, `--stage-mature`, `--stage-mastered` | `stages` |
| `--chart-1` … `--chart-4` | `charts` |

Fixture: `derive.json` (the alpha table; qinqin Day and Night as built in, the high-contrast dark theme's strong
hairline, a Mastered below 3:1 that falls back to `text`; Mocha and Latte, an accent below 3:1, an unknown and a missing accent,
a theme whose every accent fails, both sides of the 4.5 and 3 roundings, `readableBad`, `readableMuted` and a grade (`readableGrades.hard`) on both sides of 4.5, Gruvbox as built in, the
highlight hues with a half step rounding up, the focus ring on both sides of 3 on `raised` and below 3 on `chrome`, the float edge keeping `line` at 3.00, mixing at 2.99 and falling back to `text`).

## Fixed scale tokens

Never themed and never stored; the web defines them in `apps/web/src/app.css` (`:root`), Android mirrors the
values. The person's adjustments scale two of them: `--radius` (corners: 4 / 10 / 16px) and `--space` (spacing:
0.75 / 1).

| Property | Value |
| --- | --- |
| `--radius-large` | `calc(var(--radius) + 4px)` — panels and sheets |
| `--font-size-xs`, `-s`, `-m`, `-l`, `-xl`, `-xxl` | 0.75, 0.875, 1, 1.25, 1.5, 2rem |
| `--space-1` … `--space-6` | 0.25, 0.5, 0.75, 1, 1.5, 2rem, each times `--space` |
| `--icon-s`, `--icon-m`, `--icon-l` | 16, 20, 24px |
| `--shadow-float` | `0 1px 3px rgb(0 0 0 / 0.12), 0 12px 32px -12px rgb(0 0 0 / 0.35)` — menus, popups and sheets only |
| `--font-size-label` | `0.78125rem` — 12.5px labels (sentence case, `--readable-muted`; only section headings are upper case) |
| `--weight-regular` | `400` — body text and big numbers |
| `--weight-medium` | `500` — emphasis inside text, big numbers that need a little weight |
| `--weight-strong` | `600` — headings, the selected tab, the primary action |
| `--weight-bold` | `700` — section headings, the selected underline tab (v0.11.0 design §5) |
| `--weight-heavy` | `800` — screen titles, big numbers, the active tab or row; type never goes above it (v0.11.0 design §5) |
| `--font-size-section` | `1.0625rem` — 17px section headings: `--weight-heavy`, sentence case, `--text`, a 1px `--hair` rule under them (a level-3 heading is 16px, `--weight-bold`) |
| `--line-tight` | `1.15` — big numbers, headings |
| `--line-body` | `calc(1.5 * var(--line-scale, 1))` — running text, 1.5 times the person's line spacing (#234; the reader sets its own ~2.2 for ruby, scaled the same way) |
| `--tracking-tight` | `-0.01em` — big numbers |
| `--motion-fast` | `120ms` — fades (menus, tooltips); `0ms` under `prefers-reduced-motion: reduce` |
| `--motion-medium` | `200ms` — slides (sheets, drawers); `0ms` under `prefers-reduced-motion: reduce` |
| `--ease-standard` | `cubic-bezier(0.2, 0, 0, 1)` — every transition |
| `--focus-ring` | `2px solid var(--focus-colour)` — every `:focus-visible` outline (forced colours: `Highlight`) |
| `--focus-ring-offset` | `2px` |
| `--hit` | `clamp(44px, 2.75rem, 56px)` — the smallest touch target: 44px, growing with the text size up to 56px (#369) |
| `--control-primary` | `3.25rem` — the one primary button of a view, 52px high (v0.11.0 design §5) |
| `--control-secondary` | `3rem` — secondary buttons, 48px high |
| `--row-min` | `2.875rem` — the lowest row (46px; rows are 46–58px with a 1px `--hair` under each) |
| `--outline-width` | `1.5px` — secondary buttons (a tag keeps a transparent edge of this width) |
| `--radius-button` | `calc(var(--radius) + 8px)` — buttons: 18px with the default corners, following the person's corner setting |
| `--radius-sheet` | `calc(var(--radius) + 18px)` — the top corners of a bottom sheet: 28px with the default corners |
| `--layer-float` | `50` — menus, popups, tooltips |
| `--layer-modal` | `100` — dialogs and sheets |

The web paints `color-scheme` and `data-scheme` on `<html>` from the theme's `scheme`, and the browser bar
colour (`<meta name="theme-color">`) from `chrome`. Before anything loads it paints this device's last tokens
(`localStorage` `qinqin.theme.last.v1`: both slots, so `system` still follows the device), else qinqin Day or
Night compiled in (`apps/web/src/lib/theme/fallback.ts`, pinned to the built-in pack).

Ruling: the last tokens are kept per device, not per user — the frame paints before the user is known — cost: a
second account on the same browser sees the first account's theme for a moment at start.

## Design rules and base components

The rules every screen follows (v0.11.0 design §5; #355 moved the components to them), in tokens. Android applies
the same rules to its Compose components.

- **Open style, no boxes.** Sections are separated by space, a section heading and hairlines. A fill, border, radius
  or shadow marks one element as separate: the content surface (`panel`, `--radius-large`), a floating layer (menu,
  popup, sheet, dialog: `panel` + a 1px `--float-edge` outline + `--shadow-float`), the selected item (`--selected-wash`), a
  banner (`--raised`). Never a box per block.
- **Hairlines, not blocks.** Separators are 1px `--hair` (under each row), a section heading's rule too (`--line`, the strong edge of fields and outline buttons, read as "selected" under a heading in dark themes).
- **Section headings** are `--font-size-section`, `--weight-heavy`, sentence case, in `--text`, with a 1px `--hair`
  rule under them (`SectionHeading`; a level-3 heading is 16px, `--weight-bold`). All text is sentence case.
- **Fields are boxes** (`Field`, `Select`): the `--raised` fill, a 1px edge mixed from `--readable-muted` and
  `--line`, `--radius` corners, a 2px `--accent` edge when focused; the label above in 14px, `--weight-strong`,
  `--text`. A heading, a field's label and the field itself never look alike.
- **Rows:** label (15px, 600), optional sub line (12px, `--readable-muted`), optional value on the right (14px), a
  chevron when it opens something; at least `--row-min`, a 1px `--hair` line under each.
- **Tabs are underline tabs** (navigation between views): the selected one in the readable accent, a 2.5px
  `--accent` underline, `--weight-bold`; the rest `--readable-muted` at 600; 44px high. **A small one-of choice**
  (`InlineChoice`) is a segmented control (design review 2026-12-29): a soft `--readable-muted` track, the chosen
  segment on `--panel` with a `--hair` edge in `--text` at `--weight-bold`.
- **Tags are soft filled pills** (design review 2026-12-29, owner; was an outline, #286): a `Tag` has a 7%
  `--readable-muted` fill (accent: a 14% `--reading-accent` fill with `--text` words) and no visible outline, so it
  never looks like a secondary button; rounded ends, 13px. Tags are ordered level, frequency, word kind, then the person's own tags (in the
  readable accent); at most three are drawn, the last place becoming "+n" for the rest (`tags.json`).
- **Colour only where it means something:** the accent (current place, the primary action, readings), grades, stages,
  semantic states, data. Neutral (`--text`, `--readable-muted`, `--hair`, `--line`, `--raised`) everywhere else.
- **Buttons:** one primary per view, `--control-primary` (52px) high, `--radius-button`, filled `--accent` with
  `--on-accent` text (4.5:1 for the default accent; the offered accents below it are listed in
  `Button.contrast.test.ts`). Secondary `--control-secondary` (48px) with a 1.5px `--line` outline. Quiet actions are
  `--reading-accent` text links. Destructive actions are text at the bottom (muted "Leave", red "Delete":
  `ActionPair`), never a big red button. Hover changes no text colour or fill (an underline). Disabled is not faded.
- **Type:** titles, big numbers and the active tab or row go up to 800 (`--weight-heavy`); body 400–600. Secondary
  text is `--readable-muted`, never faded with `opacity`.
- **Icons:** line icons, 1.5 stroke on a 24 grid, `currentColor` (`--icon-s/m/l`); 40px where they are the main
  thing (the Study grid). Icon-only buttons are 44px round targets with an accessible name and a tooltip.
- **Fields are an underline** (1.5px `--line`, 2.5px `--accent` when focused), label above in 12px, 700, muted;
  search is an underline with a magnifier.
- **Switches, radios, checkboxes, steppers:** a 44×26 switch (accent track and a moved knob when on); a 20px radio
  ring with a 10px dot; an 18px rounded checkbox with a tick; round 36px minus/plus around a big number (44px
  targets).
- **Bottom sheets:** `--radius-sheet` top corners, a grab handle, the screen dimmed behind, up to 85 % high (the
  reader's word popup 55 %). Plain confirmations are a sheet with the destructive action as text; a sensitive one
  re-authenticates with whatever the route and the person allow (`auth/reauth-offer.json`).
- **States** (one pattern): empty, loading, error, switched off, no workspace and not found sit where the content
  would be, with a short title, one line of why and at most one action (`StateNote`); loading is a few grey lines in
  the content's shape (`Skeleton`), never a whole-screen spinner; undo after an action is a dark strip at the bottom
  (`UndoStrip`). A screen that loads draws them through `LoadState` and `resource()` (#403), not its own
  loading and error pair.
- **Sizes from tokens:** font sizes, corner radii and spacing use `--font-size-*`, `--radius*` and `--space-*`, so a
  theme and the person's corner and spacing settings reach them. The size lint (`lib/ui/lint/sizes.ts`, #404) counts
  the literal ones per file against a baseline that may only go down; an exception carries its reason in
  `sizes.justified.json`.
- **Stages:** marks, rings, bars and the donut paint the `--stage-*` tokens from the stage module
  (`docs/contracts/stages/`) and say the stage's name in words (a key, the accessible name).
- **Faces:** a circle with the initial (800) on one of four tints per theme (each a chart series mixed into `panel`,
  the letter the series mixed toward `text`, 4.5:1 in every built-in theme), or the photo.
- **Focus:** every focusable element shows `outline: var(--focus-ring)` with `--focus-ring-offset` on
  `:focus-visible`; in forced colours the ring is `Highlight` and fills that carry state become borders.
- **Motion** uses `--motion-fast` / `--motion-medium` with `--ease-standard` only, so `prefers-reduced-motion`
  stops it everywhere. The water (v0.11.0 design §7, #357) has its own timings (a ripple ring 1.6 s, a day's start
  within 3.2 s, the done check 2.4 s twice, the server rings 4.8 s, the koi's slow swim); every water part also
  stops under `prefers-reduced-motion` (in script and in CSS) and with the person's `waterMotion` off, and is then
  drawn still.
- **Never colour alone:** every coloured meaning also has text, shape or line style (grades have names, stages
  names, the suggested grade an underline).
- **Tokens only:** components hold no colour literal and no `prefers-color-scheme`; the painted theme (also when
  the person forces Light or Dark) is the only source of colour.

**The component library** (web: `apps/web/src/lib/ui/`, re-exported by `index.ts`; each file's header documents its
API; every export has a gallery entry in qinqin Day and Night, `gallery.gallery.test.ts`; Android builds the same set
in Compose). Every visible word is a prop the caller fills from the catalogue. The top and bottom bars are the
frame's (#356).

| Component | API | Rule it carries |
| --- | --- | --- |
| `Icon` | `name`, `size` (`s`/`m`/`l` or px), `label?` | Lucide shapes (`icons/lucide.ts`), stroke 1.5, `currentColor`; decorative unless labelled |
| `IconButton` | `label` (required), `icon`, `size?`, `tone?` (`accent`/`filled`), `pressed?`, `href?`, `disabled?`, `tooltip?`, `placement?`, `dot?` | named + tooltip on hover/focus; no box at rest; a 44px round target; `dot`: an 8px accent dot for something new (the bell), said in the label too |
| `Tooltip` | `text`, `placement?`, `describe?`, `open?`, `suppress?`, children(`tipId`) | hover and keyboard focus, hoverable, Escape hides (WCAG 1.4.13) |
| `Button` | `variant` (`secondary`/`primary`/`plain`/`filled`), `tone?` (`danger`/`muted`), `type?`, `form?`, `href?`, `busy?`, `icon?`, `wide?` | 52px filled primary; 48px outlined secondary; plain = accent text link; disabled not faded |
| `ActionPair` | `quiet?`, `danger?` (`{label, onclick?, href?, disabled?}`) | the destructive text pair at the bottom of a view |
| `SectionHeading` | `text`, `level?`, `id?`, `focusable?`, `actions?` | the sentence-case section heading with its `--hair` rule |
| `Section` | `title?`, `level?`, `actions?`, `headingId?`, `focusable?` | an unboxed group headed by `SectionHeading`; untitled ones a hairline apart |
| `Row` | `label`, `sub?`, `value?`, `tone?`, `href?` (link row), `onclick?` (action row; on a link row it runs as it is followed), `current?` (a link row to the page shown: `aria-current="page"`, the label in the accent), `chevron?`, `danger?`, `disabled?`, `lead?`, `trail?`, `lang?` | link, action and info rows; `--row-min`, a `--hair` line under each |
| `SwitchRow` | `label`, `sub?`, `bind:checked`, `disabled?`, `onchange?` | the whole row is one `switch`; 44×26 track |
| `RadioList` | `label`, `bind:value`, `options` (`{value, label, sub?, disabled?}`), `onchange?` | a radiogroup of rows, roving focus, arrow keys |
| `CheckGrid` | `label`, `bind:values`, `options`, `columns?`, `onchange?` | native checkboxes in a fieldset, two columns |
| `CheckTile` | `label`, `bind:checked`, `disabled?`, `onchange?`, `lead?`, `lang?` | a 112px tile checkbox; on: a 2px accent ring, `--raised` and a tick badge (#368) |
| `InlineChoice` | `label`, `bind:value`, `options`, `hideLabel?`, `onchange?` | the inline underline choice (also the segmented control); a radiogroup |
| `Stepper` | `label`, `sub?`, `bind:value`, `min`, `max`, `step?`, `format?`, `lessLabel`, `moreLabel`, `onchange?` | named minus/plus around a live number |
| `SortList` | `items`, `key`, `name`, `label`, `onmove(key, index)`, `row` snippet | a list in the person's own order: Move up / Move down (named, focus kept, the place announced) and a pointer-only grip to drag (#366) |
| `SliderRow` | `label`, `bind:value`, `min`, `max`, `step?`, `format?`, `note?`, `onchange?` | a native range with its value in words |
| `Tabs` | `label`, `tabs` (`{id, label, href?}`), `bind:selected`, `onselect?`, `panel?`, `fill?`, `scroll?` | underline tabs; APG tabs, or links with `aria-current` for routes; `scroll`: one row that scrolls sideways, the selected tab brought into view, an edge fade where more lies (#487) |
| `FilterTabs` | `label`, `items` (`{id, label, count?, name?}`), `pressed`, `ontoggle` | underline toggle tabs (several on, `aria-pressed`), one row that scrolls sideways, a toolbar with a roving tabindex (#487) |
| `TabBar` | `label`, `items` (`{id, label, href, icon}`), `current?`, `more?` (`{label, expanded, controls?, onclick}`) | the bottom bar (#356): icon over a 12px label, the current place in the readable accent at 700 on a 56×30 `raised` pill, `aria-current="page"`; More opens the caller's sheet |
| `Field` | `label`, `bind:value`, `type?`, `hint?`, `error?`, `hideLabel?`, `multiline?`, `start?`, `end?` | an underline; 2.5px accent on focus; hint and error linked; error has a `bad` bar |
| `PasswordField` | `label`, `bind:value`, `hint?`, `error?`, …input attributes | a `Field` with a named eye (`aria-pressed`) that shows and hides the password; the autocomplete hint stays (#368) |
| `OtpField` | `label`, `bind:value`, `length?`, `clean?`, `error?`, …input attributes | one-time-code cells: one real input under the drawn cells (paste, autofill, IME), the next cell in the accent (#368) |
| `SearchField` | `label`, `bind:value`, `placeholder?`, `id?`, `onkeydown?` | an underline with a magnifier; `type="search"` |
| `Select` | `label`, `bind:value`, `options` (`{value, label}[]`), `hint?`, `error?`, `hideLabel?` | an underline like `Field`, the native arrow kept |
| `Tag` | `tone?` (`neutral`/`accent`), `lang?`, `label?` | a soft fill and no visible outline, rounded ends, 13px; text 4.5:1 on its own fill on `panel` |
| `TagList` | `tags` (`{kind, label, lang?}[]`), `max?`, `label?` | the tag order and "+n" (`tags.json`) |
| `StageMark` | `glyph`, `stage`, `lang?`, `href?`, `onclick?`, `size?` | a glyph over a 14×3px stage bar; New and Learning share the lighter bar; named "学, Mature" |
| `StageKey` | `stages?`, `label?` | the stage names beside their bars |
| `MasteryRing` | `value`, `stage?`, `size?` (`l`/`s`), `href?`, `onclick?`, `label?` | the score as a ring in its stage colour; named with the percent and the stage |
| `StageBar` | `counts`, `total?`, `height?`, `label?` | the stacked stage bar; named with the counts in words |
| `Donut` | `segments` (`{label, value, tone}`: a stage or `chart-1…4`), `total?`, `value?`, `caption?`, `label`, `href?` | the donut; the caller names it in words |
| `TrendLine` | `points` (`{value, tip}`, oldest first), `label`, `average?` | one series of daily counts: accent line over `--selected-wash`, `--hair` grid with its top and middle values (1, 2 or 5 × 10ⁿ), dashed average, the last day marked; one image named in words (#363) |
| `ShareBar` | `parts` (`{label, value, text}`, up to four), `label` | a 12px bar of up to four series in `--chart-1…4` by order, with its legend (swatch, name, value); the legend is the text (#363) |
| `MonthDots` | `cells` (`{day, future, today, vacation, share, tip}`, whole weeks, Monday first), `weekdays`, `label` | the month as accent dots sized and deepened by their share, `--hair` for nothing, an outline for vacation, a ring on today; one image named in words (#363) |
| `DayStack` | `days` (`{key, label, tip, today, vacation, mature, young, learning, fresh}`), `label`, `offLabel`, `names`, `keyLabel`, `marker?` | its key (each colour named), then stacked day bars in the stage colours, new as an accent outline; the busiest day's number, vacation "off" and faded, one dashed `--warn` marker with its label; one image (#363) |
| `GradeRow` | `items` (`{id, tone, label, detail?, name?, note?}`), `suggested?`, `chosen?`, `busy?`, `onpick`, `label` | four grades: a dot in the grade colour, the name and the interval; the suggestion underlined |
| `Face` | `name`, `size?` (`xs`…`xxl`), `picture?`, `alt?`, `tint?` | a ready picture or the initial on one of four tints (`frame/Avatar` loads a profile picture into it) |
| `FaceStack` | `people`, `label`, `max?` | overlapping faces and "+n"; one named image |
| `IconTile` | `label`, `href`, `icon`, `badge?`, `badgeLabel?` | a 40px accent icon over its label; the badge in words in the name |
| `ChatThread` | `messages` (`{id, who, text, mine, lang?}`), `label` | a log: own messages on `--raised`, the other side plain |
| `ProgressLine` | `label`, `value`, `max`, `steps?`, `dots?`, `text?`, `showText?` | a 6px progress line, segments or dots; a progressbar with its value in words |
| `Sheet` | `bind:open`, `label`, `title?`, `onclose?`, `onnext?`, `onprev?`, `initialFocus?`, `maxHeight?` | the bottom sheet; drag down to close, swipe or arrows to page |
| `ConfirmSheet` | `bind:open`, `title`, `text?`, `confirmLabel`, `offer?`, `providerConfirmed?`, `note?`, `busy?`, `error?`, `onconfirm`, `oncancel?`, `onprovider?`, `confirmPasskey?` (the passkey ceremony; no passkey without it) | a plain confirmation (destructive text) or a re-authentication with the offered ways (`auth/reauth-offer.json`) |
| `Dialog` | `bind:open`, `title`, `description?`, `describedBy?`, `onclose?`, `initialFocus?`, `dismissible?`, `actions` | native modal `<dialog>`; focus in, trapped, returned; Escape closes once |
| `Drawer` | `bind:open`, `label`, `id?`, `initialFocus?`, `onclose?` | the phone side drawer (#99) |
| `Menu` / `MenuItem` | as before (#98, #99) | floating layer; roving focus, typeahead, Escape returns focus |
| `StateNote` | `kind` (`empty`/`error`/`off`/`no-workspace`/`not-found`), `title?`, `text?`, `action?`, `level?`, `layout?`, `icon?` | the one States pattern; an error is announced |
| `Skeleton` | `shape?` (`rows`/`text`/`grid`), `count?`, `label?` | loading as grey lines; announced once; still under reduced motion |
| `LoadState` | `resource` (a `Resource` from `resource(load, {key?, gate?, empty?, notFound?, noWorkspace?})`), `layout?`, `level?`, `shape?`, `count?`, `empty?`, `off?`, `noWorkspace?`, `notFound?`, `error?`, `errorText?`, content snippet | a screen's loaded content and its States in one place (#403): `Skeleton` while loading, `StateNote` for error (Try again), empty, switched off, no workspace and not found; a failed refresh keeps the content with one quiet line |
| `Notice` | `title`, `text?`, `icon?` | the offline note: icon, bold title, one line, a `--line` rule |
| `UndoStrip` | `message`, `actionLabel?`, `onaction`, `ondismiss?`, `duration?`, `floating?` | the dark undo strip; stays while hovered or focused |
| `Banner` | `tone?` (`info`/`important`), `heading?`, `label?`, `dismissLabel?`, `ondismiss?`, `actionLabel?`, `actionHref?`, `onaction?`, content | a soft rounded fill with a dot by tone, an optional action and dismiss; no inline style (#320, #340) |
| `Stat` | `value`, `label`, `change?` (`{text, direction}`) | big number, small muted label; the change in words plus an arrow |
| `Panel` | `raised?` | the one box: the content surface, an inset that must read as one object |
| `RippleMark` | `strength` (0–1), `vacation?`, `animate?`, `delay?` (ms), `size?`, `label?` | a drop with one to three rings (light, from a half, full; a vacation day one dashed ring) in `--accent`; `animate` spreads the rings from the middle out after `delay`; still otherwise and under reduced motion (faint) |
| `LotusMark` | `stage?` (`soil`/`sprout`/`bud`/`opening`/`bloom`/`resting`), `size?`, `label?`, `plain?` | the owner's lotus (#107), a day's progress: petals in `--accent`, the pad in `--good`, the seed pod and the vacation moon in `--warn`, the water in `--line`; on a `--raised` circle (today) unless `plain` |
| `KoiField` | `seed`, `count?` (0–24), `width?`, `height?`, `place?` (`top`/`bottom`), `still?`, `art?` (SVG koi URLs) | the procedural pond behind a view (the parent isolates it); the same seed and size draw the same pond (the board's mulberry32); koi colours from `--chart-2`, `--warn`, `--muted` with `--grade-again` and `--chart-2` spots at 18–33 %; hidden from assistive technology |
| `DoneCheck` | `still?`, `label?` | the session-done check: two accent rings ripple out twice, then rest faintly |
| `ServerRings` | `size?`, `still?`, children | three slow `--line` rings behind the server screen's logo |
| `CourseStream` | `points`, `width`, `height` | the course path as a stream: a `--accent-14` band with a dotted accent line |
| `Chip` | `tone?` (`neutral`/`accent`/`good`) | superseded by `Tag` (v0.11.0: pills only for tags); the area issues move its callers |

## The `appearance` row

The person's choice: the keyed row `appearance` (`keyed/`), **user-global** (`workspaceId: null`;
written with `PUT /api/rows/appearance` without `workspace`, or pushed). One per user, shared
by every device and by Android, last write wins (`sync/`); it backs up and restores unchanged (`backup/`). The
server stores it like any keyed row and never validates it.

```json
{ "version": 1, "mode": "system",
  "light": { "theme": "qinqin-day", "accent": "azure" },
  "dark":  { "theme": "qinqin-night", "accent": "cyan" },
  "corners": "soft", "spacing": "comfortable", "hanziFont": "sans",
  "latinFont": "default", "uiSize": 100, "studySize": 100, "lineSpacing": "normal",
  "letterSpacing": "normal", "wordSpacing": "normal", "contrast": "system", "readingRuler": false,
  "koi": true, "waterMotion": true }
```

- **Defaults** (no row, a deleted row, or anything that is not a row): the object above.
- **Parse**: a value that is not an object, or whose `version` is not an integer ≥ 1, is the defaults; a newer
  `version` is read leniently. Then member by member: `mode` `system` | `light` | `dark`, else `system`; a slot
  (`light`, `dark`) that is not an object is the slot's default; in a slot, `theme` must be a theme id (the id
  grammar of the theme file) else the slot's default theme, and `accent` an accent key else `null` (= the theme's
  `defaultAccent`); `corners` `sharp` | `soft` | `round` else `soft`; `spacing` `compact` | `comfortable` else
  `comfortable`; `hanziFont` `sans` | `serif` | `kai` else `sans`. The reading settings (#234): `latinFont`
  `default` | `legible` | `dyslexic` else `default`; `uiSize` and `studySize` a number snapped to the nearest of
  their sizes (below; a tie goes to the smaller, beyond the ends the end), anything else 100; `lineSpacing`
  `normal` | `relaxed` | `loose` else `normal`; `letterSpacing` and `wordSpacing` `normal` | `wide` | `wider` else
  `normal`; `contrast` `system` | `standard` | `high` else `system`; `readingRuler` a boolean else `false`. The water
  switches (#357): `koi` and `waterMotion` each a boolean else `true`.
- **Resolve**: the slot is `mode`, or for `system` the device's dark preference (`prefers-color-scheme`, Android's
  night mode); the theme is the slot's theme when it is installed (`GET /api/themes`), else the slot's default
  theme (a removed pack: the row is not rewritten, so the choice comes back when the pack does); the accent is
  chosen by the derive rule (`accentKey`) on that theme. A slot may hold a theme of either scheme. **High
  contrast** (#234): when `contrast` is `high`, or `system` on a device that prefers more contrast
  (`prefers-contrast: more`; Android's high-contrast text setting), the slot paints the high-contrast theme of its
  own scheme (`light` → `qinqin-contrast-light`, `dark` → `qinqin-contrast-dark`) instead of its theme, when that
  theme is installed; the slot's accent is tried on it, else its default accent.
- **Write**: start from the stored object (the defaults when there is none or it is not an object), set the
  changed members — a slot change is merged into the stored slot — keep every unknown member (top level and in a
  slot), and write `version: 1`.
- **Adjustments** (never in a theme file): corner radius `sharp` 4px, `soft` 10px, `round` 16px; spacing scale
  `compact` 0.75, `comfortable` 1; hanzi/kanji font `sans`, `serif`, `kai` for all study text (how a client picks the
  face: docs/contracts/fonts/README.md, "Choosing a face"; the reader's own `reader.font` overrides it when not
  `default`).
- **Reading settings** (#234; how a client applies them, the web's `lib/theme/reading.ts`):
  - `latinFont`: the Latin reading face (`docs/contracts/fonts/README.md`, "The Latin reading faces") first in the
    interface font, so everything but Chinese and Japanese study text is set in it; `default` is the interface font.
  - `uiSize`: 100, 115, 130, 150 — the interface's text, as a percentage of the platform's own text size (the web:
    the root font size; everything sized in `rem` follows).
  - `studySize`: 100, 125, 150, 175, 200 — study text on the reading surfaces (the reader column, the study card's
    prompt and answer, the lookup popup's headword, the entry page's headword); lists and chips follow `uiSize`.
  - `lineSpacing`: `normal` 1, `relaxed` 1.2, `loose` 1.4 — a factor on every line height (running text 1.5, the
    reader's 2.2 that leaves room for ruby), in horizontal and vertical text alike.
  - `letterSpacing` (`0em`, `0.06em`, `0.12em`) and `wordSpacing` (`0em`, `0.08em`, `0.16em`) — Latin text only:
    Chinese and Japanese study text keeps normal spacing, its romanisations take it again. The largest values
    together are WCAG 1.4.12's text spacing.
  - `contrast`: see Resolve. `readingRuler`: the reader's reading ruler (a band behind the line being read).
- **The water** (#357, v0.11.0 design §7; Settings → Appearance → Water): `koi` shows the koi pond behind Study and
  the course (`false`: no pond); `waterMotion` lets the water move — the ripples on Home's week, the koi's swim, the
  session-done check and the server rings (`false`: drawn still). A device that asks for less motion
  (`prefers-reduced-motion`, Android's remove-animations setting) keeps the water still whatever `waterMotion` says.
  The ripples on Home's week play only on the first Home open of the learner's day (lib `activity/rippleDay.ts`: per
  user on the device, not in this row).

Fixture: `appearance.json` (`defaults`, `adjustments`, the example `row`, `parse`, `resolve` — with stand-in
`themes` listing each theme's `accentChoices`, and `prefersMore` — and `write` cases).

Ruling: the water switches are per account, in this row (#357) — the SettingsAppearance board puts them with the
other appearance choices, and a person who finds the koi distracting finds them so on every device — cost: a person
who wants the koi on one device only cannot have that.

Ruling: the reading settings are per account, in this row (#234) — a reading need is the person's on every device and
language, as the issue asks — cost: a person who wants larger text on one device only uses the browser's zoom there.

Ruling: the appearance is per account, not per device — the design's call (§10), and it is what lets Android
match the web — cost: a person who wants a different theme on one device switches `mode` there by hand.

Ruling: the slot default theme, not the other slot's theme, replaces a removed theme — the default pair is always
present and of the expected scheme — cost: none.

## `GET /api/themes`

Public (no session needed; a read token is allowed), the same answer for everyone, small:

```json
{ "themes": [ { "id": "qinqin-day", "name": "qinqin Day", "family": "qinqin", "scheme": "light",
                "colors": { "chrome": "#e3f4fa", "...": "..." }, "accents": { "azure": "#0077b3", "...": "..." },
                "defaultAccent": "azure", "packId": "qinqin", "builtin": true } ],
  "packs":  [ { "packId": "qinqin", "name": "qinqin", "version": "1.0", "license": "CC-BY-SA-4.0",
                "attribution": "qinqin contributors, CC BY-SA 4.0 (https://github.com/Elaktrato/qinqin)", "notice": "...",
                "licenseText": "Applies to: ...\n\nAttribution-ShareAlike 4.0 International\n...", "builtin": true,
                "themes": ["qinqin-day", "qinqin-night", "qinqin-deep"] } ] }
```

- Built-in packs first in their fixed order (`themes-api.json`), then the installed packs by name, then pack id;
  themes in pack order, each pack's in file order; `accents` keep the file's order; `family` is `""` when the
  theme has none.
- `licenseText` is a built-in pack's full licence text (its embedded `LICENSE`, verbatim); `""` for an installed
  pack, whose licence files the administrator reviewed at upload and which are not kept. The Sources page shows
  each text behind a disclosure under the Themes table.
- An installed theme whose id a newer binary made built-in is left out (the built-in one wins); a stored theme
  that no longer parses is skipped (logged), never a 500.
- `ETag` (strong) and `Cache-Control: no-cache`: clients revalidate with `If-None-Match` and get `304`. The web's
  service worker keeps it per credential like its other reads (`pwa/`); the web also keeps the last applied
  tokens on the device for the first paint and compiles qinqin Day and Night in as the fallback.

Ruling: public, not signed-in only — the sign-in page paints with a theme, the Sources page credits the packs
without a session (like every other pack list), and the answer holds nothing personal — cost: anyone can see
which theme packs an administrator installed.

## Built-in themes

Embedded in the server binary (`server/internal/themes/builtin/<pack>/`), always present, never stored, never
uninstalled; an uploaded pack may not use a built-in pack id or theme id, nor a theme id starting with `own-` (Your
themes) (400 `pack_invalid`). Order (pinned by
`themes-api.json` `builtinPacks`): `qinqin` (`qinqin-day`, `qinqin-night`, `qinqin-deep`, `qinqin-contrast-light`,
`qinqin-contrast-dark`), `qinqin-extras`
(`qinqin-neon-light`, `qinqin-neon-dark`, `qinqin-pigment-light`, `qinqin-pigment-dark`, `qinqin-pop-light`,
`qinqin-pop-dark`), `catppuccin` (`catppuccin-latte`, `catppuccin-frappe`, `catppuccin-macchiato`,
`catppuccin-mocha`), `rose-pine` (`rose-pine`, `rose-pine-moon`, `rose-pine-dawn`), `nord`, `gruvbox`, `dracula`,
`tokyo-night`, `everforest` (`everforest-dark`), `kanagawa` (`kanagawa-wave`). Licences, sources and the two
corrections of mockup values: `docs/sources.md`, "Themes". Every built-in theme reaches 4.5:1 for `text` on `panel`,
for `onAccent` on its default accent and for the initial on each of the four face tints (Design rules, Faces), and 3:1
for Mastered on `panel`; a built-in theme that cannot is not shipped (owner, 2026-12-06). Their other measured pairs
below the minimums (reported, by design; error and secondary text use `readableBad` / `readableMuted`): Catppuccin Latte (muted, two grades, six
accents), Rosé Pine Moon (muted on panel 4.46, on raised 3.61), Rosé Pine Dawn (muted, `bad` 4.04, `gradeHard`, two
accents), Dracula (muted 3.03 / 3.36, on raised 1.94), Nord (`bad` 3.05, muted on raised 4.46), Gruvbox (`bad` 4.29,
muted on raised 4.17), Catppuccin Frappé, Everforest and Kanagawa (muted on raised
4.26, 4.44, 4.34). All eleven house themes (`qinqin` and `qinqin-extras`) pass every check of the review, with no
pair below its minimum (measured 2026-11-18; the high-contrast pair 2026-12-01; qinqin Day and Night with their v0.11.0
values 2026-12-04: Day's softened grades are 3.76–4.59:1 on white, so their names use `readableGrades`).

**High contrast** (#234): `qinqin-contrast-light` (accent `blue`) and `qinqin-contrast-dark` (accent `yellow`) reach
**7:1** (WCAG AAA) for `text`, `muted`, `good`, `warn`, `bad`, the four grades and every accent on `panel`, `chrome`
and `raised`, and for `onAccent` on every accent (`builtin_test.go`). The `appearance` row's `contrast` paints them
(below); the picker also offers them like any theme.

The default pair is `qinqin-day` (light, accent `azure`) and `qinqin-night` (dark, accent `cyan`); a fresh account
and the offline first paint use it (design §7a, issue #108). An account that stored an explicit theme keeps it.

**Removed** (v0.11.0): `solarized` (`solarized-light`, `solarized-dark`) — the initial on a face reached 3.74–4.04:1
(Light) and 4.14–4.47:1 (Dark) on its tints. A row that names one is not rewritten; it resolves like any theme that is
not installed (the slot's default theme, Resolve). The ids are not reserved: a pack may use them, and then the stored
choice paints that pack's theme again.

## Your themes

A signed-in learner keeps up to **32** themes of their own (#311), made in the theme editor (Settings → Appearance →
"Make your own theme", `/settings/themes`). Plan: `docs/superpowers/plans/2026-12-01-311-theme-editor.md`. Fixture:
`own-themes.json` (rule `themes/own-themes`).

- **A personal theme is a theme of the theme file** (the members, rules and strictness of one entry of
  `themes.json`) whose `id` starts with **`own-`** (`own-` alone is no id). An uploaded theme pack may not use a theme
  id with that prefix (400 `pack_invalid`), so a personal id never meets an installed one. The id is the client's:
  the web makes it from the name (`own-<letters and digits of the name>`, `own-theme` when none are left, `-2`, `-3`
  … when taken). Colours are lower-case `#rrggbb` and nothing else: **no `url()`, no colour names, no CSS of any
  kind** reaches a stored theme (`security` cases); the web's preview writes only `--name: #hex` declarations.
- **The contrast gate.** The review checks of the Contrast section run as the learner edits. **A failing text check
  (minimum 4.5) blocks saving** — in the editor and on the server (422 `theme_contrast` with `checks` and
  `blocking`); a failing 3:1 check (grades, accents) is shown as a warning and the theme saves (an accent below 3:1
  is not offered anyway, Derived tokens). Derived tokens are shown, never set: the file format has none.
- **Private:** only their owner lists, saves, deletes or exports them; no other user, no administrator route, no
  access token. They are not in `GET /api/themes` (public). The web's theme store lists them after the installed
  themes while their owner is signed in, so the `appearance` row can name one; a row that names one paints only once
  they are known (offline: the device's last tokens stay), and a deleted one paints the slot default (Resolve).
  **High contrast** (#234) replaces a personal theme like any other slot theme: with `contrast: high`, or `system` on a
  device that prefers more contrast, the slot paints its high-contrast theme, without waiting for your themes; the row
  keeps the personal theme, which comes back when the device stops asking for more contrast.
- **Stored data:** `user_themes` (migration 074), user data in the storage report; deleted with the account (deletion
  preview `ownThemes`); in the personal backup as `account.json` `ownThemes` (`backup/README.md`), replaced on a
  restore with every theme validated again.

| Route | Answer |
| --- | --- |
| `GET /api/themes/own` | `{themes: [...], limit: 32}`: oldest first, each in the `GET /api/themes` shape with `packId ""`, `builtin false` and `own: true` |
| `PUT /api/themes/own/{id}` (the theme as the body, at most 16 KiB) | 201 new, 200 replaced, with the theme; 400 `theme_invalid` (`code`, `path` of the theme-file validation; also an id without `own-`), 400 `bad_request` (the body's id is not the path's), 413 `too_large`, 422 `theme_contrast`, 409 `theme_limit` (a 33rd theme) |
| `DELETE /api/themes/own/{id}` | 204, or 404 `not_found` |
| `POST /api/themes/own/import` (multipart `file`, the shared intake's rule `theme`: 256 KiB, JSON text) | `{themes: [{theme, checks, blocking}]}` (`theme` in the theme file's form, exactly what `PUT` takes): the file validated as a `themes.json` (strict; 400 `theme_invalid` with `code` and `path`), each id made personal (`importIds`: the prefix added unless present, cut to 64 bytes, a trailing hyphen dropped). **Nothing is stored**: the learner saves through `PUT` |
| `GET /api/themes/own/{id}/export?as=file\|pack` | a download (`Content-Disposition: attachment`, `nosniff`, `no-store`): `file` is `<id>.json`, a `themes.json` with the theme under its export id (`exportIds`: the prefix dropped, `-custom` added when a built-in theme has that id), which imports back to the same theme; `pack` is `theme-<id>.zip` (`manifest.json` with `id: theme-<id>`, `license: CC0-1.0`, an attribution naming the theme and the editor, never the user; and `themes.json`), which an administrator installs through the staged upload with its review |

Every route needs a signed-in user (401 without one) and refuses access tokens (`noTok`). In the permission table (`auth/permissions.json`, #323) `GET /api/themes/own`, `PUT …/{id}` and `POST …/import` are
`self` (a `PUT` id is a key among the caller's own themes: another user's id makes a theme of the caller's), `DELETE …/{id}`
and `GET …/{id}/export` are `object` (another user's id answers 404). The service worker keeps
`GET /api/themes/own` per credential (`pwa/`).

Ruling: your themes are a validated server table, not a keyed row — keyed rows are stored unvalidated and a theme
value reaches CSS — cost: five routes and their bookkeeping.

Ruling: every failing text check blocks a save; 3:1 checks warn — the issue's "never for failures of the minimum text
contrast", read strictly — cost: a learner starting from Dracula, Nord or Catppuccin Latte lifts `muted` or `bad`
first.

Ruling: import answers drafts and never stores — one write path (`PUT`) holds every rule — cost: one more tap.

Ruling: the pack export is CC0 1.0 and never names the user — a pack needs a licence and an attribution to install, and
the administrator reviews it at install — cost: a learner who wants another licence edits the manifest.

## Android

Android reads the same theme files through `GET /api/themes`, the same `appearance` row and the same derivation;
it implements the validation only if it ever installs theme packs itself (it does not today).

## Rulings

- Ruling: colours are lower-case `#rrggbb` only — one spelling per colour keeps comparisons, hashes and the
  contrast arithmetic identical everywhere — cost: a pack author lower-cases their hex.
- Ruling: theme files are strict (unknown or repeated members refused) — a typo such as `gradeagain` would
  otherwise silently paint the wrong colour — cost: a new optional token needs a new pack format value.
- Ruling: an accent the person chose that is not offered (below 3:1, or unknown after a theme change or from another device) falls back to the theme's `defaultAccent`, even when that one is below 3:1 too — a theme always has a working accent and the row keeps the choice — cost: a theme whose every accent fails paints with a weak accent (its review shows it).
- Ruling: `onAccent` follows the design (whichever of `chrome` or white contrasts more), not the mockup's luminance threshold — the design is the source of truth and the rule needs no tuning per theme — cost: none known.
- Ruling: a built-in theme that misses a pair every built-in theme must reach is removed, not patched (owner,
  2026-12-06: Solarized) — the built-in themes keep their upstream palettes, and a pack still installs whatever its
  review says — cost: fewer built-in themes; an administrator who wants one back installs it as a pack.
- Ruling: a removed built-in id is not reserved — ids are unique among the built-in themes the binary has, and a
  removed pack's choice comes back when the pack does (The `appearance` row) — cost: a pack may give a former
  built-in id other colours.
- Ruling: contrast ratios are compared after rounding to two decimals — Go and JavaScript `pow` may differ in the
  last bit; rounding makes the 4.5 / 3 decisions identical — cost: a ratio of 4.495 counts as 4.5.

## Fixtures

| File | Rule | Decoded by |
| --- | --- | --- |
| `theme-file.json` | validation codes and paths, limits, accent order | Go `server/internal/themes/file_test.go` |
| `contrast.json` | ratios, rounding, the review checks | Go `server/internal/themes/contrast_test.go`; web `apps/web/src/lib/theme/contrast.test.ts` |
| `themes-api.json` | the built-in packs and theme ids in order | Go `server/internal/themes/builtin_test.go`, `server/internal/api/handlers_themes_test.go` |
| `appearance.json` | the `appearance` row: defaults, parse, resolve, write, the example row | Go `server/cmd/qinqin/core_appearance_test.go`, `server/internal/backup/appearance_test.go` (the example row through every pull form, push, export and restore); web `apps/web/src/lib/theme/appearance.test.ts` |
| `own-themes.json` | your themes: the prefix and limits, one personal theme's validation, blocking and warning checks, import and export ids, the CSS-injection cases | Go `server/internal/themes/own_test.go`, `server/internal/api/handlers_own_themes_test.go`; web `apps/web/src/lib/theme/editor.test.ts`, `apps/web/src/lib/api/ownThemes.test.ts` |
| `derive.json` | derived tokens | Go `server/internal/themes/derive_test.go`; web `apps/web/src/lib/theme/derive.test.ts` (also the CSS property table) |
| `tags.json` | the tag order: level, frequency, word kind, own; at most three, then "+n" (#355) | web `apps/web/src/lib/ui/tags.test.ts` |

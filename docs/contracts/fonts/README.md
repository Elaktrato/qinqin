# Fonts: font packs, `faces.json`, `GET /api/fonts`, `GET /fonts/{file}`

Hanzi and kanji faces (Sans, Serif, Kai) arrive as installable **font packs** (#97), and so do the two Latin
reading faces (Legible, Dyslexic; #234, below), the Cyrillic faces (Sans, Serif, Hand; #713, below) and the IPA face (#739,
below). A font pack holds one or more
faces cut into WOFF2 **slices** by Unicode range when the pack is prepared (`scripts/prepare-font-pack.mjs`); the
server stores the slices as content-addressed files and serves them unchanged, so a page downloads only the slices
whose characters it shows. Until a pack is installed every choice maps to the system font stacks. Design:
`docs/superpowers/specs/2026-11-16-visual-rework-design.md` §2, §8; plan and rulings (licences, renaming, why a pack
type of its own): `docs/superpowers/plans/2026-11-17-vr-fonts.md`.

## Pack layout

```
manifest.json      "type": "font", "format": "font-slices", id, name, version, license, attribution, notice;
                   no language and no languages (a font teaches no language)
LICENSE            the licence text of the original face, verbatim (SIL OFL 1.1 for every pinned source)
ATTRIBUTION.md     the original face, its authors, and the modification ("subset, renamed")
faces.json         the faces and their slices (below)
slices/<sha256>.woff2   one file per slice; the name is the sha256 of the file's bytes
```

Any other file in the pack is ignored (the licence files `LICENSE*`, `ATTRIBUTION*`, … are kept as for every pack).
A font pack is installed through the admin upload (`POST /api/admin/packs`, the staged licence review) or `qinqin
seed`; a face sliced for the web is a few MB, well inside the upload limits (128 MiB, 2,000 files).

## `faces.json`

```json
{ "version": 1,
  "faces": [ { "face": "sans", "script": "Hans", "original": "Noto Sans SC", "weight": "200 900", "style": "normal",
               "slices": [ { "file": "slices/<64 hex>.woff2", "unicodeRange": "U+20-7E,U+3000-303F,U+FF01-FF5E" },
                           { "file": "slices/<64 hex>.woff2", "unicodeRange": "U+4E00,U+4E09,U+4E0A" } ] } ] }
```

| Member | Rule |
| --- | --- |
| `version` | `1` |
| `faces` | 1–16 faces |
| `face` | `sans`, `serif` or `kai` (hanzi and kanji), `legible` or `dyslexic` (the Latin reading faces, #234), `hand` (the Cyrillic handwriting face, #713), `ipa` (the face of IPA readings, #739) |
| `script` | `Hans`, `Hant` or `Jpan` (ISO 15924; the web maps `zh`/`zh-Hans`/`zh-CN` → `Hans`, `zh-Hant`/`zh-TW`/`zh-HK` → `Hant`, `ja` → `Jpan`) for `sans`, `serif` and `kai`; `Cyrl` (`ru` → `Cyrl`) for `sans`, `serif` and `hand`, and `hand` takes only `Cyrl`; `Latn` for `legible`, `dyslexic` and `ipa`, and only for them |
| `original` | the face the slices were cut from, as its authors name it (credited on the Sources page); 1–128 code points, no control character, no leading or trailing white space |
| `weight` | a CSS weight `N` or range `N M`, integers 1–1000, `N <= M`, no leading zero |
| `style` | `normal` or `italic` |
| `slices` | 1 or more; at most **1,500 slices per pack** in all faces together |
| `file` | `slices/` + 64 lower-case hex + `.woff2`; not repeated anywhere in the pack |
| `unicodeRange` | a comma list (no spaces) of `U+X` or `U+X-Y`: 1–6 upper-case hex digits, no leading zero, `X < Y <= 10FFFF` for a range, `X <= 10FFFF` for one code point. Within one face no code point is in two ranges (in one slice or across slices) |

(`face`, `script`, `style`) with overlapping `weight` ranges may not occur twice in one pack.

Every member is required; an unknown member or one written twice in an object is refused, like theme files. The
file is at most 4 MiB. The **first** problem is reported as a stable `code` and a JSON `path`, checked in this
order: the file (`too-large`, `bad-json`, `not-an-object`, `duplicate-member`, `unknown-member`, `missing-member`
in the order `version`, `faces`; `bad-version`; `no-faces`, `too-many-faces`), then face by face in file order: an
object (`not-an-object`), `duplicate-member`, `unknown-member`, `missing-member` in the order `face`, `script`,
`original`, `weight`, `style`, `slices`; `bad-face`, `bad-script` (also a face with a script it does not take: a Latin face with
any script but `Latn`, `ipa` with any script but `Latn`, `kai` with `Cyrl`, `hand` with any script but `Cyrl`, `sans` or `serif` with `Latn`), `bad-original`, `bad-weight`, `bad-style`,
`duplicate-face` (an earlier face of the same key with an overlapping weight); `no-slices`, `too-many-slices` (the
running total passes 1,500); then slice by slice: `not-an-object`, `duplicate-member`, `unknown-member`,
`missing-member` (`file`, `unicodeRange`), `bad-file`, `duplicate-file`, `bad-range`, `overlapping-range` (a code
point an earlier range of the same face already covers). Fixtures: `faces-valid.json` (documents that pass),
`faces-invalid.json` (`{name, code, path, faces}` cases).

The pack is then checked against its files, in `faces.json` order: each slice file exists as a regular file (not a
symlink), is at most **2 MiB**, starts with `wOF2`, and its sha256 is the one in its name. A pack failing any rule
is refused (400 `pack_invalid` with the message `invalid pack: faces.json: <code> at <path>` on upload, `invalid pack: <file>: <reason>` for a
file) and nothing is stored.

**One pack per face.** On a server, at most one installed pack provides a given (`face`, `script`, `style`) with
overlapping weights. Installing a pack whose face collides with another pack's is refused with a message naming
that pack; re-installing the same pack id replaces its faces (an update).

## Storage and serving

Slices are stored at `<data>/fonts/<sha[:2]>/<sha>.woff2` (temp file, then rename), the rows in `font_packs` and
`font_slices` (migration 042). A re-import replaces the pack's rows in one transaction; an uninstall soft-deletes
the pack row and deletes its slice rows. Afterwards every file no slice row references any more is removed (a file
two packs share stays). Font packs produce **no data package** (`packages/`): the slices are web assets, fetched
on demand.

### `GET /api/fonts`

Signed in (any session; a read token of any workspace). Fonts are instance-wide: every user gets the same answer.

```json
{ "faces": [ { "packId": "noto-sans-sc", "face": "sans", "script": "Hans", "original": "Noto Sans SC",
               "weight": "200 900", "style": "normal", "license": "OFL-1.1", "attribution": "…",
               "slices": [ { "url": "/fonts/<sha>.woff2", "unicodeRange": "U+20-7E,…" } ] } ],
  "packs": [ { "packId": "noto-sans-sc", "name": "…", "version": "…", "license": "OFL-1.1",
               "attribution": "…", "notice": "…" } ] }
```

- `faces` ordered by `face` (`sans`, `serif`, `kai`, `legible`, `dyslexic`, `hand`, `ipa`), `script` (`Hans`, `Hant`,
  `Jpan`, `Latn`, `Cyrl`), `style`, the lower bound of
  `weight`, then `packId`; slices in `faces.json` order. `packs` (the credits the Sources page shows) by name, then
  id. Both are `[]` when no font pack is installed.
- `ETag` from the installed set, `Cache-Control: no-cache`; `If-None-Match` → 304.
- The web registers each slice with the FontFace API under the family `qq-<face>-<script>`
  (`new FontFace('qq-sans-Hans', 'url(/fonts/<sha>.woff2)', {unicodeRange, weight, style, display: 'swap'})`).

Fixture: `fonts-api.json` (the answer for the test pack of the Go tests: member names and order).

### `GET /fonts/{file}`

Public and token-free (browsers fetch `@font-face` URLs without credentials; the `/hanzi/{file}` precedent).
`file` must match `^[0-9a-f]{64}\.woff2$` and be a slice of an installed pack, else `404`. The answer is the file
byte for byte: `Content-Type: font/woff2`, `Cache-Control: public, max-age=31536000, immutable` (the name is the
content's hash), `X-Content-Type-Options: nosniff`, Range requests honoured.

## Choosing a face

A client sets study text in the face of the `appearance` row's `hanziFont` (`sans`, `serif`, `kai`; default `sans`,
docs/contracts/themes/README.md) for the script of the text's `lang`: `zh`, `zh-Hans`, `zh-CN` → `Hans`; `zh-Hant`,
`zh-TW`, `zh-HK`, `zh-MO` → `Hant`; `ja` → `Jpan` (romanisations such as `zh-Latn-pinyin` and `ja-Latn` stay in the
interface font). The installed face of that (`face`, `script`) comes first, then the platform's system fonts for that
face and script (the web: `apps/web/src/lib/fonts/hanzi.ts`; Japanese `kai` is a textbook face, then the serif
fonts). The reader's `reader.font` overrides the choice when it is not `default`. A slice that fails to load falls back
to the system fonts silently. The web registers only the faces the person's choices need, and its service worker keeps
fetched slices in a shared cache (`qinqin-fonts-v1`, at most 4,000, oldest out first; kept on sign-out) and the faces
list with the other per-session reads.

## The Latin reading faces (#234)

`legible` (Atkinson Hyperlegible) and `dyslexic` (OpenDyslexic) are Latin faces for reading: the person's
`appearance.latinFont` (`docs/contracts/themes/README.md`) puts `qq-legible-Latn` or `qq-dyslexic-Latn` first in the
interface font, so the interface, glosses, translations and romanisations are set in it; Chinese and Japanese study
text keeps its hanzi face (above), Latin letters inside it included. Without the pack, a copy of the face on the
device, then Verdana (legible) or Comic Sans MS (dyslexic), then the interface font.

Their packs are **whole-file** packs: each slice is one of the authors' own WOFF2 files byte for byte (its
`unicodeRange` is the font's cmap), nothing subset or renamed, so a Reserved Font Name stays usable (OFL-FAQ 2.2).
Both are committed under `plugins/data` (`atkinson-hyperlegible`, `opendyslexic`; licences and copyright notices in
`docs/sources.md`, "Reading fonts"). A fresh server seeds them; `qinqin serve` installs a bundled pack whose faces are
all Latin reading faces when `font_packs` has no row of its id (an administrator's uninstall keeps the row, so it
stays uninstalled; CJK font packs in a root are never installed this way).

## Cyrillic faces (#713)

Russian study text is set in a Cyrillic face of its own; the interface stays in Figtree (which has no Cyrillic). Three
committed whole-file packs provide them (`plugins/data`: `pt-sans`, `pt-serif`, `marck-script`; licences and copyright
notices in `docs/sources.md`, "Cyrillic fonts"). They are installed like the Latin reading faces: a fresh server seeds
them, and `qinqin serve` installs a bundled pack whose faces are all Latin reading faces or Cyrillic faces when
`font_packs` has no row of its id. Their authors publish TTF only, so each slice is an author's TTF compressed to WOFF2,
losslessly and with nothing else changed (OFL-FAQ 2.2: the font keeps its name); `unicodeRange` is the font's cmap.

| Face | Pack | Used for |
| --- | --- | --- |
| `sans`/`Cyrl` | PT Sans: 400 and 700, normal and italic | Russian study text everywhere (`--font-cyrl`) and the reader's Sans; its italic for the script trainer |
| `serif`/`Cyrl` | PT Serif: 400, normal and italic | the reader's Serif and Kai (Cyrillic has no Kai); its true italic (т like *m*, д like *g*) for the script trainer |
| `hand`/`Cyrl` | Marck Script: 400 | handwritten letters (Russian school cursive: т like *m*, д like *g*, и like *u*) in the script trainer only, **without stress marks** |

The stress mark U+0301 is drawn inline over a vowel (Russian plan, Ruling 8.4). PT Sans and PT Serif, in every style,
place it over each of а е и о у ы э ю я and their capitals; Marck Script has no U+0301, and OpenDyslexic (whose
Latin pack has Cyrillic letters) puts it beside or into some letters (о э ю я, О Э Ю), so text with stress marks is never
set in either (`scripts/fonts/cyrillic.test.mjs` shapes every committed face with HarfBuzz and checks it). Hence:

- **Russian study text** (`lang` `ru` or `ru-*`, but not `ru-Latn`) is set in `qq-sans-Cyrl`, then a device copy of
  PT Sans, then the system sans fonts (the web: `--font-cyrl`, `lib/fonts/hanzi.ts` `cyrillicStack`). The app-wide
  hanzi font does not change it (it is a CJK choice), and neither does the Latin reading font: with OpenDyslexic chosen,
  the interface is in OpenDyslexic and Russian study text in PT Sans.
- **The reader's font** (`reader.font`): `default` is the Russian stack above; `sans` the Cyrillic sans; `serif` and
  `kai` the Cyrillic serif.
- **The script trainer** may show the italics of `sans` and `serif`, and `hand` with the stress marks removed.
- A client registers only the Cyrillic faces it shows (the web's need list takes `sans-Cyrl`, `serif-Cyrl`,
  `hand-Cyrl`, so the CJK slices of the same face stay unregistered).

## The IPA face (#739)

Readings of type `ipa` (the pronunciation of German, European Portuguese and any language whose dictionary gives IPA)
are set in a face of their own, `ipa`/`Latn`: the interface font (Figtree) and Atkinson Hyperlegible have no IPA
letters, and OpenDyslexic lacks some of them and the non-syllabic mark U+032F. The committed pack `noto-sans-ipa`
(`plugins/data`; licence and copyright notice in `docs/sources.md`, "IPA font") is installed like the reading faces: a
fresh server seeds it, and `qinqin serve` installs it when `font_packs` has no row of its id. It is a **modified
version**, unlike them: the variable Noto Sans subset to the code points of IPA transcriptions (`IPA_RANGES` in
`scripts/prepare-font-pack.mjs`), its width axis fixed at normal and its weight axis kept (`weight` `100 900`), and
renamed `qinqin IPA`; one slice of about 230 KB. `scripts/fonts/ipa.test.mjs` shapes it with HarfBuzz: every code
point of IPA Extensions, Spacing Modifier Letters and Combining Diacritical Marks, ˈ high and ˌ low, and diacritics
over or under their letter, stacked (ɐ̃́, ɐ̰̃, ʊ̯̃), at the regular and the bold weight.

- **IPA readings** are set in `qq-ipa-Latn`, then a device copy of Noto Sans, Charis SIL, Gentium Plus or Doulos SIL,
  then the system sans fonts, whatever `appearance.latinFont` says (the web: `--font-ipa`, `lib/fonts/hanzi.ts`
  `ipaStack`). The web marks them with the BCP 47 variant `fonipa` on the reading's language (`readingLang('ipa',
  'pt')` is `pt-PT-fonipa`, German `de-fonipa`), and `hanzi.css` sets every `[lang*='-fonipa']` element in the face:
  the entry header's readings, the readings on cards and in the starter set, and a grammar example's IPA reading line
  (a transcription between slashes or brackets); a lookup popup's IPA line, when it shows one, gets it the same way.
- A client registers the face once (the web's need list takes `ipa-Latn`); a browser fetches its file only for a page
  that shows IPA.

## Android

Android reads `GET /api/fonts` once per sign-in (or on a pack change) and may download the slices it needs for the
characters on screen, or all slices of the chosen face for offline reading; the family names, ranges and files are
the same as the web's. Until then it uses the system CJK fonts.

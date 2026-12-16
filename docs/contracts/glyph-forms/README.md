# Historical character forms

The forms a Han character had before the modern script: oracle bone (甲骨文), bronze (金文), small seal (小篆) and
clerical (隸書) script, as drawings (#312). The bundled pack is a snapshot of the
[Ancient Chinese characters project](https://commons.wikimedia.org/wiki/Commons:Ancient_Chinese_characters_project) on
Wikimedia Commons, built by `server/tools/glyphforms`. Contract 190.

| Fixture | Rule | Go | Web |
|---|---|---|---|
| [`forms.json`](forms.json) | `glyph-forms/forms`: `forms.tsv`, its rows, limits, scripts, allowed licences, file names and Commons page links | `internal/glyphforms/glyphforms_test.go` | — (the server reads packs) |
| [`answer.json`](answer.json) | `glyph-forms/answer`: `GET /api/entries/{id}/glyph-forms` and a client's lenient decode | `internal/api/handlers_glyphforms_test.go` | `lib/origins/glyphForms.test.ts` |

## The glyph-forms pack

Manifest **type `glyph-forms`**, **format `glyph-forms-svg`**, no `language` (the forms belong to the characters, not
to one language; `docs/contracts/packages/pack-types.json`: registry `glyph_form_packs`, uploadable, no data package).
The pack directory holds `forms.tsv` and the drawings under `forms/`. The import (Go `glyphforms.Import`) reads and
checks everything before it writes: one bad row or drawing refuses the whole pack.

`forms.tsv`: UTF-8, the header `char script file of author license page revised` (tab-separated), then one row per
character and script, sorted by the code point of `char`, then by script in the order `oracle`, `bronze`, `seal`,
`clerical`, each (char, script) once; CRLF line ends and a missing final newline are accepted, a blank line is not. At
most 60,000 rows and 16 MiB.

| Column | Rule |
|---|---|
| `char` | The character the form is shown for: one Han character (Go `lexicon.IsHan`). |
| `script` | `oracle`, `bronze`, `seal` or `clerical`. |
| `of` | The character the drawing is of: `char` itself, or a variant Commons draws it under (马 is shown the drawing of 馬, 気 that of 氣). One Han character. |
| `file` | `forms/<hex code point of of>-<script>.svg`, lower-case hex (`forms/99ac-oracle.svg`); nothing else, so it can never name another path. Several rows may name one file. |
| `author` | The credit: 1-300 bytes, trimmed, no control or bidi formatting characters. |
| `license` | The Commons licence name of the file: `Public domain`, `CC0` (`CC0 1.0`), `CC BY 2.0`-`4.0` or `CC BY-SA 2.0`-`4.0`, a national port of 2.0-3.0 included (`CC BY-SA 3.0 de`; 4.0 has no ports); case-insensitive. Nothing else, NC and ND licences above all. |
| `page` | The file's Commons page, `https://commons.wikimedia.org/wiki/File:` + the percent-encoded `<of>-<script>.svg` (Go `url.PathEscape`). |
| `revised` | The time of the file revision taken, UTC RFC 3339 (`2024-05-01T12:00:00Z`). |

Each drawing is at most 256 KiB and passes the picture gate of the images packs (`images/svg.json`: an allow-list of
elements and attributes, no script, no external reference); what is stored and served is its canonical form. All
drawings of a pack are at most 96 MiB together. An `id` is unique across all drawings of a pack, since a page shows
several of them inline (the builder prefixes each drawing's ids with `gf-<hex>-<script>-`). Drawings of different packs
can share a page too, so a client also scopes each drawing's ids, and the references to them, when it draws it.

## The entry's forms (`GET /api/entries/{id}/glyph-forms`)

Signed-in users only (401 otherwise), no access tokens; the same answer for every user. An unknown entry is 404.

- Only an entry whose headword is **one Han character** of a Han-script language has forms; any other answers
  `{"forms": []}`.
- **Which character:** the first of the headword, its other written forms and its variants' headwords (in id order)
  that an installed pack has forms for. A character with fewer forms is not passed over for a variant with more.
- **The forms:** at most one per script, oldest script first; when two packs have a script, the lowest pack id wins.
- Each form: `script`, `of`, `svg` (canonical), `author`, `license`, `page`, `packId`.

A client decodes the answer leniently (`answer.json`): unknown keys are ignored; a form with an unknown script, a
second form of a script, `of` that is not one Han character, an empty `svg`, `author`, `license` or `packId`, or a `page` that is
not an `https://commons.wikimedia.org/wiki/File:` link is dropped. It draws `svg` through the client's picture gate
(DOM nodes, never markup), labels each form with its script and period, and shows with each its author, its licence
and a link to `page`. Drawings in `currentColor` take the text colour.

`GET /api/glyph-form-packs` (public) lists the installed packs: `packId`, `name`, `version`, `license`,
`attribution`, `notice`, `forms` (rows) and `characters`, for the Sources page.

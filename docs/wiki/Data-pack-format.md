# Data pack format

A data pack carries content: a dictionary, a level list, a frequency list, sentences, grammar lessons, audio or character components. A pack is a directory (or a `.zip` of one) with a `manifest.json` and the data file its format reads. Parsing and validation: `server/internal/pack/manifest.go` and `pack.go`; the list of pack types: `server/internal/pack/types.go` (shared copy `docs/contracts/packages/pack-types.json`); dispatch per type: `server/internal/packs/handlers.go`; how to add a type: [architecture record 0008](https://github.com/Elaktrato/qinqin/blob/develop/docs/architecture/0008-pack-types.md). The bundled packs live in `plugins/data/` (see `plugins/data/README.md`); the licence reference is [`docs/sources.md`](https://github.com/Elaktrato/qinqin/blob/develop/docs/sources.md).

## Manifest

```json
{
  "id": "es-demo",
  "name": "Spanish demo",
  "version": "1.0",
  "type": "dictionary",
  "language": "es",
  "format": "json",
  "license": "CC0-1.0",
  "attribution": "Who made it, with a link"
}
```

| Field | Rule |
|---|---|
| `id`, `name`, `version` | Required (whitespace is trimmed). |
| `type` | `dictionary`, `levels`, `sentences`, `frequency`, `grammar`, `audio`, `components`, `strokes`, `lemma-rules`, `theme`, `font`, `images`, `course`, `origins`, `glyph-forms`, `pitch` or `speech`. |
| `language` | Required; a code like `es` or `pt-br` (lowercase, `-` separators). A `strokes` or `images` pack states `languages` instead; a `theme` or `font` pack states neither; a `speech` pack states `ja` or `zh`. |
| `glossLanguage` | Optional, `dictionary` packs only: the language the dictionary's meanings are written in, a code like `language` (normalised the same way). Absent means `en`. A `jmdict` pack keeps the glosses of that language from the JMdict file (`de`, `en`, `es`, `fr`, `hu`, `nl`, `ru`, `sl` or `sv`; another is refused) and skips the entries that have none (a file with none at all, such as the English-only `JMdict_e`, is refused: use the full multilingual `JMdict.gz`); in such a pack a sense without its own part of speech takes the one of the kept sense before it, else every part of speech of the entry, and its first kept sense takes the usually-kana (`uk`) tag of the entry's first sense. A `cedict` pack with `de` is HanDeDict; a `json` or `glosses-json` pack stores it as stated (a meaning pack of one language pair, such as `openrussian-de`). Only `jmdict`, `cedict`, `json` and `glosses-json` take another language than `en`: `kanjidic2` and `unihan` meanings are English, and a Yomitan dictionary takes its `index.json` `targetLanguage` (else `en`). The app shows dictionaries in the interface language first, then English, and names each one's meaning language in Settings → Dictionaries. Another type stating it is rejected. |
| `files` | `speech` packs only, and required there: every file with its `name`, `role`, `bytes` and `sha256` (below). |
| `languages` | `strokes` and `images` packs only, and required there: a list of such codes, no duplicates (for example `["zh", "ja"]`). It registers no language. |
| `format` | `json`, `cedict`, `unihan`, `jmdict`, `kanjidic2`, `yomitan`, `yomitan-freq`, `freq-csv`, `audio-index`, `components-tsv`, `hanzi-writer-jsonl-gz`, `themes-json`, `font-slices`, `rules-json`, `images-svg`, `course-json`, `origins-jsonl`, `glyph-forms-svg`, `pitch-tsv`, `kokoro-onnx-1` or `forms-tsv`. Must suit the type, see below (`themes-json` is for theme packs only and theme packs use only it; the same for `font-slices` and font packs, for `rules-json` and lemma-rules packs, for `course-json` and course packs, for `origins-jsonl` and origins packs, for `glyph-forms-svg` and glyph-forms packs, for `pitch-tsv` and pitch packs, for `kokoro-onnx-1` and speech packs, and for `forms-tsv` and lemma-forms packs). |
| `license` | Required. A pack without licence terms is rejected. |
| `attribution` | Required. A pack without attribution is rejected. |
| `notice` | Optional longer caveat for the Sources page: plain text, links only as `[text](https://...)`, at most 4,000 bytes (`ValidateNotice`). |

## Types, formats and data files

| Type | Format | Data file |
|---|---|---|
| `dictionary` | `json` | `dictionary.json` (entries with `written`, optional `trad`, `kind`, `readings`, `glosses`, optional `attrs`: string values of at most 16 KiB, such as the inflection tables of [`docs/contracts/inflection`](https://github.com/Elaktrato/qinqin/blob/develop/docs/contracts/inflection/README.md); optional `key`, the entry key: lines of one key make one entry, absent means the written form, at most 400 bytes, never starting with `y:`; optional `pos`, the part of speech, kept on the line's sense. A line with `pos` and no `glosses` gives a sense without meanings: the word of a **language-only** dictionary such as `ru-words`, which carries a language's words, stress, grammar and tables, and leaves the meanings to one meaning pack per language pair (#710). Such a word is found by lookups and search with no meaning pack installed, and shows "No meaning in … yet") |
| `dictionary` | `cedict`, `unihan`, `jmdict`, `kanjidic2` | the upstream file of that format |
| `dictionary` | `yomitan` | a Yomitan term and kanji dictionary: its `.zip`, or its unpacked `index.json` and banks (a local dictionary, below; a plain Yomitan zip needs no manifest) |
| `dictionary` | `glosses-json` | `glosses.json`: `{"entries": [{"word", "reading", "key", "glosses" or "senses"}]}`: meanings added to the existing word with that `key` (the entry key, #710), else with that form and reading; never a new entry, unknown words skipped; imported after the other dictionaries. `glosses` (1–20, most important first) are short meanings, added as one `short` sense, which cards and the lookup popup show first (#373); `senses` (1–32 lists of 1–20 glosses) are added as that many senses, in order (a meaning pack of one language pair, `openrussian-en`, #710). A line has one of the two, never both; a gloss is at most 300 characters; the manifest's `glossLanguage` names their language |
| `frequency` | `yomitan-freq` or `freq-csv` | A Yomitan frequency dictionary (the downloaded `.zip`, or its unpacked `index.json` and `term_meta_bank_*.json`), or `freq.csv` / `freq.csv.gz` with the header `term,reading,rank` |
| `levels` | `json` | `levels.json` |
| `sentences` | `json` | `sentences.json`: `{"entries": [{"word", "reading", "sentences": [{"hanzi", "pinyin", "translation", "id", "by", "tid", "tby"}]}]}` (an optional `reading` files the group under the word with that form and reading; a credit may be the `id` alone, shown "Tatoeba #<id>", #373); `hanzi` (the sentence) and `translation` are required, `pinyin` (the reading: pinyin, or kana for Japanese) is optional; `id`, `by`, `tid`, `tby` credit the sentence where its source requires it (Tatoeba: `id` is its Tatoeba id and `by` its owner, `tid` and `tby` the id and owner of the translation; `tid` is required with an `id`, the owners may be left out); a sentence listed under several words repeats them, there is no separate credits list, and a top-level `credits` map is refused |
| `grammar` | `json` | `lessons.json` (format described in `plugins/data/README.md`) |
| `audio` | `audio-index` | `index.tsv` plus clips under `audio/` (`.opus`, `.ogg` or `.mp3`) |
| `components` | `components-tsv` | `components.tsv` (`語<TAB>言 口 吾 五 二`) and an optional `parts.tsv` (`言<TAB>7`) |
| `strokes` | `hanzi-writer-jsonl-gz` | `strokes.jsonl.gz`: one line `{"char": "好", "data": {...}}` per character |
| `lemma-rules` | `rules-json` | `rules.json`: one lemmatizer rule table (`docs/contracts/lemma/README.md`) |
| `lemma-forms` | `forms-tsv` | `forms.tsv` or `forms.tsv.gz`: a form index, one line per inflected form with its lemma, the lemma's part of speech, the form's grammemes and an optional stressed form, tab-separated (`docs/contracts/lemma/README.md`, "Form index packs"; #716). Lookups and the Reader lead an inflected word of the pack's language to its lemma through it, and `/api/lookup` and `/api/segment` serve a language that has one (Russian: `ru-forms`). A bad line refuses the whole pack |
| `images` | `images-svg` | `pictures.tsv`, `map.tsv` and `pictures/<concept>.svg` (`docs/contracts/images/README.md`) |
| `course` | `course-json` | `course.json`: one course's skeleton (`docs/contracts/courses/README.md`) |
| `origins` | `origins-jsonl` | `origins.jsonl`: one character origin record per line (`docs/contracts/origins/README.md`) |
| `glyph-forms` | `glyph-forms-svg` | `forms.tsv` and `forms/<hex>-<script>.svg`: historical drawings of characters with a credit each (`docs/contracts/glyph-forms/README.md`) |
| `pitch` | `pitch-tsv` | `pitch.tsv` or `pitch.tsv.gz`: term, reading and accents per line (`docs/contracts/pitch/README.md`) |
| `speech` | `kokoro-onnx-1` | the files the manifest's `files` lists: a Kokoro ONNX model, two voices, a tokenizer and, for Japanese, the nine `naist-jdic/` dictionary files (`docs/contracts/speech/README.md`) |
| `theme` | `themes-json` | `themes.json`: an array of colour themes (`docs/contracts/themes/README.md`) |
| `font` | `font-slices` | `faces.json` plus `slices/<sha256>.woff2`: a hanzi/kanji face cut into WOFF2 slices by Unicode range (`docs/contracts/fonts/README.md`) |

An audio index has the header `kind	form	reading	file	license	attribution	source`; `kind` is `term` or `syllable`. Empty `license` and `attribution` cells inherit the manifest's; a manifest licence of `per file` requires every row to state its own.

A components pack lists, per character, the parts the radical and part lookup offers. In `components.tsv` each line is one Han character, a tab and its parts separated by spaces; each part is one code point, duplicates are kept once, the character itself is dropped and at most 32 parts remain. `parts.tsv` gives part stroke counts (1 to 64). `#` starts a comment line, a malformed line fails the pack with its line number, a line is at most 4 KiB and each file is capped at 8 MiB. A pack's `language` is stored as its primary subtag (`zh-tw` becomes `zh`). Packs are matched by glyph, so they import in any order; the lookup uses the union of a language's packs (`GET /api/components`, which also lists the packs it used with their licence and attribution).

A strokes pack holds stroke-order data for the stroke player, one hanzi-writer JSON object per character, stored and served byte for byte. `char` is exactly one code point and appears once, `data` is a JSON object, a line is at most 64 KiB, and a malformed line fails the whole pack with its line number. When several strokes packs carry a character, the one installed first serves it. `node scripts/prepare-strokes-pack.mjs --out <dir>` builds the pack `hanzi-writer-strokes` from the pinned `hanzi-writer-data` npm package (run `npm --prefix apps/web ci` first); its Arphic Public License text must equal `apps/web/static/ARPHICPL.TXT`. The server answers `GET /hanzi/U<HEX>.json` (the code point in uppercase hex, the URL the static files had) from the installed packs (`Content-Type: application/json`, `X-Content-Type-Options: nosniff`, cached for a day), and `serve` installs the first strokes pack it finds in the pack roots at startup when none is installed, unless an administrator uninstalled one; `GET /api/stroke-packs` lists the installed packs' credits.

A lemma-rules pack gives one language lemmatization: `rules.json` is a rule table in the format of `docs/contracts/lemma/README.md` (format 2: suffix rewrites with word classes, compounds and ranking hints) for the manifest's `language`. Inflected words then resolve to their dictionary form (食べました → 食べる) in lookups and segmentation through the API (`/api/lookup`, `/api/segment`) with no code change; the web Reader itself is for Chinese and Japanese only. The table is checked strictly at upload and import: unknown keys, classes, match modes or scripts, a `language` other than the manifest's, a file over 1 MiB and anything over the contract's limits (1,024 rules, 64 classes, 2,048 kept-whole expressions, rule strings of 32 code points, …) reject the pack; the engine also stops one word after 64 candidate forms or a fixed work budget, and one lookup after a fixed number of probes, so a table cannot hang the server, though a pathological one can make segmentation of its language several times slower than Japanese. The installed table **replaces** the one built into the server for that language (Japanese has one; uninstalling the pack brings it back) and takes effect at once, without a restart. One live pack per language: a second pack for a language that has one is refused until that one is uninstalled; uploading the same pack id again replaces it. A language with a lemma-rules pack but no language module of its own (a data-only language) also gets segmentation and lookups through the API; Tables for `zh` are refused, because the Chinese module does not use rule tables; a table for another code such as `zh-tw` is for that separate, data-only language code and does not change `zh`. The bundled `ja-lemma` pack is the server's own Japanese table. `GET /api/lemma-packs` lists the installed packs' credits.

An images pack gives words pictures (#216). `pictures.tsv` (header `concept<TAB>file<TAB>label<TAB>credit`) lists the SVG files under `pictures/`, `map.tsv` (header `language<TAB>target<TAB>sense<TAB>concept<TAB>score<TAB>basis<TAB>note`) says which dictionary word (an entry key or a written form) shows which picture in which language, for which sense (0: the whole entry), and how sure the mapping is (0-100). Pictures are stored and served unmodified; each must be a plain drawing of at most 256 KiB (no script, link, style or embedded file: such a pack is refused at upload), the pack at most 20,000 pictures, 500,000 mappings and 96 MiB. The pictures are licensed as their pack states (the two bundled sets, OpenMoji and Mulberry Symbols, are CC BY-SA 4.0, each in its own pack), the pack's `LICENSE` and `ATTRIBUTION.md` are kept, and the Sources page credits every installed pack (`GET /api/image-packs`). An entry's best picture is `GET /api/images/entries/{id}[?sense=N]`: the highest-scoring mapping among the installed packs. An images pack builds a data package `images.<packId>` (#274): its map rows and the pictures a row uses, which the web app keeps for offline pictures. A learner can report a wrong picture (**Report picture** under it); the picture is then no longer shown to them for that word.

A course pack (#221) is one course of one language (`language`): `course.json` holds its sections (each with the 1-based position of its target level in the course's level scheme, or none for a start section), units (a stable id, a title, topic ids, grammar points `<packId>:<lessonId>`, the hanzi or kanji it introduces, scripts, a reading text, a listening or speaking focus, whether a unit test closes it), the level scheme and frequency estimate it fills from, and the checkpoint rules (`docs/contracts/courses/README.md`). It lists **no words**: the server fills the units from the installed level packs and serves the result at `GET /api/courses/{id}` (see [Courses data model](Courses-data-model)). The file is checked strictly at upload and import (unknown members, a word list, an id used twice, a character in two units, an unknown topic, levels that do not rise, a file over 2 MiB reject the pack). The project's courses are CC BY 4.0. A course pack builds no data package; `GET /api/courses` lists the installed ones.

An origins pack (#230) gives Han characters their origin (glyph origin): `origins.jsonl` holds one record per line, `{"char", "kind", "components": [{"char", "role", "gloss"}], "text"}`, in code point order, each character once (`docs/contracts/origins/README.md`: eight kinds, the roles `semantic`, `phonetic` and `part`, at most 16 components, a text of at most 1,000 bytes, 8 KiB per line and 24 MiB per file; one malformed line rejects the pack). Its `language` is stored as its primary subtag. Every origins pack is a Wiktionary extract by contract: wherever an origin is shown, "Wiktionary" links the character's page in the pack language's section, and the Sources page shows the pack's notice (`GET /api/origin-packs`). An entry whose headword is one Han character gets its origin from `GET /api/entries/{id}/origin` (signed in): the packs of the entry's language first, then any other (so a Japanese kanji is shown the Chinese entry's explanation), and the record of a variant (the traditional form) when the character has none. An origins pack builds no data package; the bundled `han-origins-wiktionary` is generated by `server/tools/wiktionary` (see [Data and licences](Data-and-licences)).

A glyph-forms pack (#312) gives Han characters their historical forms: drawings in oracle bone, bronze, seal and clerical script. It states no language. `forms.tsv` has one row per character and script (`char`, `script`, `file`, `of`, `author`, `license`, `page`, `revised`), sorted by character, then script; `of` is the character the drawing is of (the row's own or a variant), `file` is `forms/<hex code point of of>-<script>.svg`, `page` its Wikimedia Commons file page, and `license` public domain, CC0, CC BY or CC BY-SA 2.0-4.0 (`docs/contracts/glyph-forms/README.md`). Every drawing passes the picture gate of the images packs, and an `id` is used by at most one drawing of the pack (the web app also scopes each drawing's ids when it draws it, since drawings of several packs can share a page). An entry whose headword is one Han character gets them from `GET /api/entries/{id}/glyph-forms` (signed in), under its origin. The bundled `glyph-forms` is a remote pack built by `server/tools/glyphforms` (see [Data and licences](Data-and-licences)).

A pitch pack (#182) gives Japanese words their pitch accent: each line of `pitch.tsv` (or `pitch.tsv.gz`) is a term, a tab, its kana reading (empty: the term is its reading), a tab and its accents, the downstep numbers separated by commas, optionally after a part-of-speech tag in round brackets (`橋<TAB>はし<TAB>2`, `かさかさ<TAB><TAB>(副)1,(形動)0`); lines starting with `#` are comments. This is the layout of Kanjium's `accents.txt`. A malformed line refuses the pack; a row whose reading is not kana or whose downstep is past the last mora is skipped and counted. The entry page and cards show the accents of the first pack of the entry's language that matches a reading (`docs/contracts/pitch/README.md`); the pack also builds the data package `pitch.<packId>` for offline use.

A speech pack is what the server's natural voice speaks with: a Kokoro model for one language (`ja` or `zh`). Its manifest's `files` lists every file with its `role`: exactly one `model`, two `voice` files (one with `"voice": "female"`, one with `"voice": "male"`), one `tokenizer`, for Japanese exactly the nine naist-jdic files as `g2p-dict` (named `naist-jdic/<file>`; Chinese has none), and any number of `licence` files. Names are relative and plain (letters, digits, `.`, `_`, `-`; only the dictionary sits in a folder), `bytes` is the exact size and `sha256` the hash in lowercase hex (`docs/contracts/speech/manifest.json`). The import checks every file against both, refuses the pack on any difference and keeps the files under `<data>/packs/speech/<id>/<version>/`; uninstalling deletes them. Speech packs cannot be uploaded: the server fetches `kokoro-ja` and `kokoro-zh` from pinned recipes when an administrator asks (Server admin → Packs → Available to install), or `qinqin seed` installs one fetched elsewhere. A speech pack builds no data package (`docs/contracts/speech/README.md`).

A theme pack holds one or more colour themes in `themes.json` (at most 64, 256 KiB): each with an `id`, a `name`, an optional `family`, a `scheme` (`light` or `dark`), the 13 colour tokens as lower-case `#rrggbb`, 1–16 named `accents` and a `defaultAccent`. The file is strict (an unknown or repeated member is refused) and the first problem is reported with a code and a path, for example `themes.json: bad-colour at $[0].colors.panel`; the full rules and error codes are in `docs/contracts/themes/README.md`. Theme ids are unique across the server: a pack may not reuse the id of a built-in theme (qinqin, qinqin extras, Catppuccin, Rosé Pine, Nord, Gruvbox, Dracula, Tokyo Night, Everforest and Kanagawa ship inside the binary) or of another installed pack. The upload review shows the measured contrast of every theme (text, secondary text, the error colour and button text on the default accent against 4.5:1, grades and accents against 3:1); a theme below a minimum can still be installed, and an accent below 3:1 is not offered in the accent picker. Installed theme packs are listed under **Themes** in Server admin → Packs and credited on the Sources page. `GET /api/themes` lists every theme.

A font pack holds one or more hanzi/kanji faces (Sans, Serif or Kai for simplified Chinese, traditional Chinese or Japanese) cut into WOFF2 slices by Unicode range, so a page downloads only the slices of the characters it shows. `faces.json` names each face (`face`, `script`, the `original` face, `weight`, `style`) and its slices (`slices/<sha256>.woff2` with a CSS `unicodeRange`); it is at most 4 MiB and strict like a theme file, and the full rules and error codes are in `docs/contracts/fonts/README.md`. Every slice must start with `wOF2`, be at most 2 MiB and match the sha256 in its name; at most 1,500 slices per pack. Only one installed pack may provide a face (the same face, script and style with overlapping weights): a pack whose face another pack provides is refused until that pack is uninstalled. The slices are stored under `<data>/fonts` and served at `GET /fonts/<sha256>.woff2` (public, cached for a year as immutable); `GET /api/fonts` lists the installed faces for signed-in users. Font packs are uploaded like other packs (the review checks every slice first) or installed with `qinqin seed`; they are never committed: `node scripts/prepare-font-pack.mjs --source <id> --out <dir>` builds one from a pinned upstream face (see [Data and licences](Data-and-licences)).

At import the server keeps each pack's licence files: the regular files at the pack root named `LICENSE*`, `LICENCE*`, `ATTRIBUTION*`, `NOTICE*` or `COPYING*` (case-insensitive, at most 8 files of 256 KiB each, valid UTF-8; others are skipped with a log line). They travel verbatim in the pack's data package under `LICENSES/<pack id>/`, so ship the licence text next to the manifest. A re-import replaces them; an uninstall removes them.

## A Yomitan dictionary (local)

A Yomitan dictionary (#299) — the zip a learner already has for Yomitan — is uploaded **as it is** in Server admin → Packs:
a zip with `index.json` at its top and no `manifest.json` is staged with a manifest the server writes from the index
(id `yomitan-<title>`, version from `revision`, the study language from `sourceLanguage` or the upload form's **Study
language**, attribution from `attribution` or `author`; `docs/contracts/yomitan/README.md`). The zip is not unpacked:
the import reads its banks one by one (a bank at most 256 MiB, 2 GiB in all, 50,000 members, 5,000,000 term rows), and
the Data tab shows how many files are read. Term rows become one more dictionary of the lexicon, attached to the
existing word by written form and reading or as a new word; kanji rows add their meanings, readings and stats to the
character; structured content (lists, tables, ruby, links, pictures) is kept through a whitelist and shown on the entry
page and in the lookup popup; frequency rows become a frequency pack of the same id; pitch rows are skipped. A file with
only frequency or pitch rows is refused: install it as a frequency pack (below, format `yomitan-freq`).

Such a dictionary is a **local pack**, the server's own copy of the user's file: the Sources page credits it with its
attribution and says so, it is never in a data package (offline lookups do not have it), never in a user's backup
(cards keep references only), never shown to visitors who are not signed in, and its pictures are served to signed-in
users only. For `qinqin seed`, put a `manifest.json` with `"format": "yomitan"` next to the zip (the fields above).

### For everyone, for a group or just for yourself (#318)

A Yomitan dictionary can also be added **for yourself** (Settings → Dictionaries and packs → Add a dictionary, if your groups allow
"Add own dictionaries") or **for a group** (the group page, by its group admins). Such a dictionary is seen only by
you, or by the group's members: in lookups, search and on entry pages, where its meanings carry a "Personal
dictionary" or "Group dictionary" label. Nobody else sees it — administrators included, who see only its name, owner
and size under Server admin → Storage. It is never reviewed for redistribution (it is never redistributed), never
in a data package (offline lookups do not have it yet), and what it unpacks to (at most 256 MiB) counts towards the storage of
whoever added it. Removing it, deleting the account or deleting the group removes it with everything it added. Only plain
Yomitan zips can be added this way; other dictionary formats are installed for everyone by an administrator.

## A frequency pack, for example

A frequency list orders lookup results and shows as a chip in the popup ([Dictionary data model](Dictionary-data-model#frequency-data)). A local one looks like this:

```json
{
  "id": "my-freq",
  "name": "My frequency list",
  "version": "2026-11-12",
  "type": "frequency",
  "language": "ja",
  "license": "as stated by its publisher",
  "attribution": "who made it, with a link",
  "format": "yomitan-freq"
}
```

## Installing

- **Command line:** `qinqin seed --data <dir> --packs <dir>[,<dir>...]` imports every pack found; re-running replaces each pack's own rows only. Local-only packs go in the gitignored `plugins/data-local/`. See [Backup, recovery and the command line](Admin-backup-and-recovery).
- **Web app (Server admin → Packs, administrators):** stage, licence review, install; the steps as the screen shows them are on [Data packs on the server](Admin-data-packs). A zip may hold at most 2,000 files and 512 MiB unpacked. The zip is uploaded (`POST /api/admin/packs`) and validated into a stage; the response shows the manifest as the server parsed it and what it would replace. The admin installs by sending the licence string back unchanged (`POST /api/admin/packs/staged/{token}` with `{"license": "..."}`; a mismatch is 409), and the import runs in the background (202). A stage can be discarded (`DELETE`) and expires after 30 minutes. Upload limit 128 MiB; larger packs use `seed`. Audio packs cannot be installed from the web (`packs.Installable`): use `seed`. At most 3 stages exist at a time.
- The server does not check that a stated licence is true. It shows the licence "as stated by the pack".

## Sources and credits

Every pack's `license`, `attribution` and `notice` appear on the Sources page. Every bundled pack must also be named in `docs/sources.md`; `node scripts/check-sources.mjs` checks this in CI. Data with an unclear or restrictive licence is never committed: keep it in `plugins/data-local/`. See [Data and licences](Data-and-licences).

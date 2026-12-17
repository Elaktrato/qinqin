# Yomitan dictionaries (#299)

How a [Yomitan](https://github.com/yomidevs/yomitan) dictionary (a zip of `index.json` and JSON banks) becomes a qinqin
dictionary, how its structured content is kept safe, and how clients show it. Fixtures: `mapping.json` (rule
`yomitan/mapping`; Go `server/internal/yomitan/contract_test.go`; web `apps/web/src/lib/entry/richGloss.contract.test.ts`)
and `structured-content.json` (rule `yomitan/structured-content`; the same tests). The fixture dictionary the tests
import is `server/internal/yomitan/testdata/fixture/` (written for the tests, CC0 1.0).

## A local pack

A Yomitan dictionary is the **user's own file**: a dictionary pack of format `yomitan`, installed by an administrator
through the staged upload with its licence review, is a **local pack** (`local` on its registry row, and on the
frequency pack made from its `term_meta` rows):

- the Sources page credits it with its attribution (`GET /api/dictionaries` answers `local: true`) and says it is the
  server's own copy;
- it is never in a data package: the lexicon package has no sense of it and no headword it made (`y:` keys), and no
  frequency package is built from its frequency pack (`packages/README.md`);
- an anonymous caller of the public routes (lookup, entry, search, characters, segment) gets none of its senses, rich
  glosses or frequencies, and no headword it made: `GET /api/entries/{id}` of a `y:` entry answers 404; its pictures are served to signed-in users only;
- a level or sentence pack never resolves a word to a headword it made: a word only the local file has is skipped, so
  scheme members (`GET /api/schemes/{id}/entries`, the levels package) and pack sentences never name one;
- a user's backup holds references only, as for every dictionary (`backup/README.md`): never its glosses.
- its gloss language (`glossLanguage` on `GET /api/dictionaries`, the language of its meanings) is `index.json`'s
  `targetLanguage`, normalised like a manifest language (`es`, `pt-br`); `en` when it names none or no valid code. A
  manifest `glossLanguage` other than `en` is refused for the format.

The project never bundles one: the fixture dictionary is the only Yomitan file in the repository.

## Scopes (#318)

A dictionary is installed for **everyone** (`server`: an administrator, through the staged upload with its licence
review, as above), for **a group** (`group`, #313: a group admin of the group) or for **one user** (`personal`: the
user, in Settings → Data, when their groups allow `importDictionaries`, `group-permissions/`). Plan and rulings:
`docs/superpowers/plans/2026-12-02-318-dict-scopes.md`. Migration 091: `dictionaries` and `frequency_packs` carry
`scope`, `owner_user_id`, `owner_group_id`; `dictionaries` also `installed_by` and `bytes`.

- A group or personal dictionary is a **plain Yomitan zip** (multipart `pack`, field `language` first) and always a
  **local pack** (all of the rules above). It is never staged or reviewed: it is never redistributed. Its pack id is
  `~u<userId>.<id>` or `~g<groupId>.<id>` (a server pack id never starts with `~`), so two users can add the same file;
  its headwords are keyed `y:~…` and kept apart: it attaches only to shared headwords and its own, and no other
  dictionary attaches to its headwords.
- **Who sees it:** a signed-in user sees the server's dictionaries, their own personal ones and those of their
  **active** groups — in lookups, search, the entry page (a headword only such a dictionary made answers 404
  otherwise), homophones, compounds, frequencies, its pictures and `GET /api/dictionaries`. Nobody else does, **server
  administrators included**; an anonymous caller sees no local pack. `GET /api/dictionaries` answers each dictionary
  with `scope` (`server` | `group` | `personal`) and, for a group one, `groupId` and `groupName`; the entry page's
  sense groups carry `scope` for a group or personal dictionary (absent for a server one). The web labels them.
- **Data packages:** none (the local rule): offline lookup of a group or personal dictionary is not served yet.
- **Quota (#317):** what the zip unpacks to (the sum of its entries' sizes, or the file's size if that is larger;
  `bytes`) counts towards the storage total of the user who installed it (the owner of a personal one, the group
  admin who added a group one); over it, `413 quota_exceeded` with `category: "total"` before anything is imported
  (#330 review uploads-3: before, the file's size, while the import may grow the database by up to 200 times that).
  A personal or group dictionary may unpack to at most 256 MiB (`413 too_large`); an administrator's has the archive
  rules' limits. `GET /api/account/storage` lists it as category `dictionaries`.
- **Deleting:** removing one purges it (senses, pictures, licence texts, its frequency pack, its headwords' forms and
  readings; the headword rows stay as tombstones with their key cleared). Deleting an account purges its personal
  dictionaries (deletion preview `dictionaries`) and clears `installed_by` of the group ones it added; deleting a
  group purges the group's. A personal backup never holds one.

| Route | Who | Answer |
|---|---|---|
| `GET /api/account/dictionaries` | signed in | `{dictionaries: [{id, name, version, language, license, attribution, bytes, updatedAt}]}`, the caller's own |
| `POST /api/account/dictionaries` | signed in, `importDictionaries` | 201 one dictionary as above; 400 `pack_invalid` (not a plain Yomitan zip), 422 `pack_language_required`, 413 `quota_exceeded`, 403 `permission_denied` |
| `POST /api/account/dictionaries/check` | signed in, `importDictionaries` | 200 the read-back (below); otherwise as the import (400 `pack_invalid` also for a bank that does not parse, 422, 403); never 413 `quota_exceeded`: `fits` says it |
| `DELETE /api/account/dictionaries/{id}` | signed in | 204; another user's: 404 |
| `GET /api/groups/{id}/dictionaries` | the group's group admins | the group's, as above |
| `POST /api/groups/{id}/dictionaries` | the group's group admins | as the personal import |
| `POST /api/groups/{id}/dictionaries/check` | the group's group admins | as the personal check (the quota is the group admin's) |
| `DELETE /api/groups/{id}/dictionaries/{dictId}` | the group's group admins | 204; another group's: 404 |
| `GET /api/admin/dictionaries/scoped` | server admin | `{dictionaries: [{id, scope, name, language, bytes, updatedAt, userId, username \| groupId, groupName}]}`, largest first: **metadata only** |

The answers of these routes, as a live server gives them: `scopes-api.json` (#419; Go:
`server/internal/api/contract_dictionary_test.go`; web: `apps/web/src/lib/api/dictionaries.contract.test.ts`).

**The read-back (#366 part 2, a dry run):** `…/dictionaries/check` takes the same upload as the import (multipart
`pack`, field `language` first, optional) and reads it as the import does — a plain Yomitan zip, at most 256 MiB
unpacked, the index, the tags and every term and kanji row parsed — then answers what the import would install:
`{format: "yomitan", name, version, language, fileLanguage, license, attribution, terms, kanji, bytes, fits}`.
`language` is the one the import would store (the chosen one, else the file's); `fileLanguage` the file's own (`""`
when it names none: without a chosen one that is 422 `pack_language_required`); `terms` the term rows that give a
meaning, `kanji` the kanji rows with a meaning or information; `bytes` what it would count towards the installer's
quota; `fits` whether that fits now. It is read-only: the upload and its temporary stage are removed before the
answer, nothing is written to the database or the packs folder and nothing counts towards the quota; the same gate
as the import (maintenance class `read`). Install uploads the file again.

The admin pack routes never list or touch a group or personal pack (`GET /api/admin/packs` leaves them out;
`DELETE /api/admin/dictionaries/{id}` and `DELETE /api/admin/packs/{type}/{packId}` answer 404). No route takes an
access token; none is cached by the service worker.

## The pack

An administrator uploads the **plain Yomitan zip**. A zip with `index.json` and no `manifest.json` at its top is staged
as a pack of two files, `manifest.json` (written from `index.json`, below) and `dictionary.zip` (the upload, not
unpacked). A pack with its own `manifest.json` of format `yomitan` holds the Yomitan files unpacked beside it or exactly
one `.zip` of them (for `qinqin seed`). The upload's multipart field `language` (before the file) chooses the study
language.

### The manifest from `index.json` (`mapping.json`, `index`)

| Field | From |
|---|---|
| `id` | `yomitan-` + the title's ASCII letters and digits in lower case, other runs as one `-`, at most 48 characters; a title without any: `yomitan-` + the first 12 hex digits of its SHA-256 |
| `name` | `title` (required) |
| `version` | `revision` with every run of characters outside `A-Z a-z 0-9 . _ -` as one `-`, trimmed of `-`; empty: `1` |
| `language` | the upload's `language`, else `sourceLanguage` (lower case); neither: refused (`language_required`, the API's `pack_language_required`); not a language code: refused (`language`) |
| `license` | the fixed `license` of the fixture: Yomitan's index has no licence field |
| `attribution` | `attribution`, else `author`, else the title |
| `notice` | `description` when it passes the notice rule (`packages/README.md`), then the `url` as a link when it is `https://`, the two separated by a blank line |
| `format` | `yomitan`; `index.json` `format` (or `version`) must be 1, 2 or 3 (`format`) |

### Limits

Members are read from the zip as they are needed, never unpacked: a term, kanji or meta bank at most 256 MiB, a tag
bank and `index.json` at most 4 MiB, a picture at most 4 MiB (the bytes read, not the sizes the zip claims), at most
50 000 members and 5 000 000 term rows, 2 GiB read in all (the content hash that spots an unchanged file reads within
the same caps). A member name must be a clean relative path: no `..`, no
leading `/`, no `\`, no NUL; only regular files. A file without any `term_bank_*.json` or `kanji_bank_*.json` is refused
(a frequency or pitch dictionary is a frequency pack).

## Term rows (`mapping.json`, `terms`)

Banks are read in the order of their number (`term_bank_2.json` before `term_bank_10.json`), rows in file order.
Format 3 rows are `[expression, reading, definitionTags, rules, score, glossary, sequence, termTags]`; format 1 and 2
rows are `[expression, reading, tags, rules, score, ...glosses]`. A row that is not a list, has too few cells
(`cells`), an empty or non-string expression (`expression`) or a glossary that is not a list (`glossary`) refuses the
pack, naming the bank and the row.

- **Reading**: an empty reading is the expression.
- **Glosses**, one per glossary item: a string; `{type: "text", text}` (a string or text with more than one non-empty
  line is one line in the gloss, white space collapsed, and its lines with a `br` between them in `rich`: the line
  breaks of a plain-text dictionary separate its headword line and numbered senses; empty lines are dropped, at most
  200 lines, the rest joins the last); `{type: "structured-content", content}` as its
  plain text, its tree in `rich`; `{type: "image", path, ...}` as its `description`, `title` or `alt` (none: dropped),
  an `img` node in `rich`. `[term, [rules]]` (a deinflection) and unknown items are skipped. A row without a gloss
  gives no sense.
- **Tags** (space-separated): a definition tag whose tag-bank category is `partOfSpeech` is a `pos`; the other
  definition tags, then the term tags, are `tags`. `tagNotes` holds the tag bank's notes of each. `rules`, `score`
  and `sequence` are not stored.
- **rich**: one element per gloss, `null` for a plain one (a structured gloss without any element is plain too); no
  structured gloss at all: no `rich`.

### Headwords

A row attaches to the live **word entry** of the language that has a written form equal to the expression and a
reading whose normalised value equals the reading's (for a kana-only row, where expression and reading are equal: such
a reading, and no form or a form equal to it). Of several, the highest `pri` wins, then the lowest id, an entry not
made by this dictionary first. Otherwise the row makes a word entry with key `y:<packId>:<expression>|<reading>`, the
expression as its form and the reading as its reading (`kana` for Japanese, `pinyin` for Chinese, none for other
languages; the language pack's derived readings follow). Each row adds one sense to its entry, after the senses of
earlier rows. The senses of a dictionary on an entry keep the order of the rows.

## Kanji rows (`mapping.json`, `kanji`)

Format 3: `[character, onyomi, kunyomi, tags, meanings, stats]`; format 1 and 2: `[character, onyomi, kunyomi, tags,
...meanings]`. The character must be one character (`character`). A row adds one sense to the character entry (when
there is none, the row makes a bare one with key `y:<packId>:<character>`, local like the file's words): its meanings as glosses, its tags as `tags`, and `rich.info`: `onyomi` and `kunyomi`
(the space-separated readings joined by `, `; absent when empty), one `stat` per stats key in key order (`label`: the
tag bank's notes of the key, else the key) and `freq` (the first `kanji_meta` `freq` row of the character: its
`displayValue`, else its value). The readings are not the entry's readings.

## Meta rows

`term_meta` `freq` rows are stored as a **frequency pack** with the dictionary's id (`frequency/README.md`, the
`yomitan-freq` rules: `index.json`'s `frequencyMode`), local like the dictionary; a file without them has none.
`pitch` and `ipa` rows are counted and skipped. `kanji_meta` `freq` rows go to the kanji sense (above).

## Structured content (`structured-content.json`)

The server sanitises a structured-content item into a **rich gloss**: a list of nodes, each a string or an element
`{tag, content?, lang?, title?, style?, colSpan?, rowSpan?, href?, path?, width?, height?, alt?}`.

- **Tags**: `br ruby rt rp span div ol ul li table thead tbody tfoot tr td th details summary a img`. An unknown tag is
  replaced by its content; `script` and `style` give nothing. An element left without content is dropped (`br` and
  `img` excepted).
- **Kept**: `lang` (a language code), `title` (text, at most 200 characters), `style` — of Yomitan's style object only
  `fontWeight: bold` (`bold`), `fontStyle: italic` (`italic`) and `textDecorationLine` `underline` / `line-through`
  — `colSpan`/`rowSpan` on `td`/`th` (1–20), an `a`'s `href` when it is `https://` (kept) or a Yomitan query
  `?query=<term>` (`search:<term>`; an `a` without a kept href is a `span`), an `img` whose `path` is a stored picture of
  the zip with `width`/`height` in em (`sizeUnits` `px`, the default, divided by 16; clamped to 0.5–40) and its `alt`
  (or `description`) and `title`; an `img` of anything else is its `alt` or `title` as text, or nothing.
- **Text** in strings: control characters (but line breaks and tabs) and bidi embedding, override and isolate
  characters are removed; numbers, booleans and null are not content.
- **Limits**: elements deeper than 24 levels become their text (an element outside the whitelist and a list directly in a
  list count as a level too); at most 4 000 nodes and 64 KiB of text per gloss (the
  rest is cut).

The **plain text** of a rich gloss (the stored gloss: cards, search, the one-gloss lists): `rt` and `rp` left out,
`br` a space, the blocks (`div li tr td th ol ul table details summary`) separated by `; `, an `img` its `alt` or
`title`, white space collapsed, at most 500 characters and then `…`. When the content has elements marked `data:
{content: "glossary"}` (the convention of the large JMdict conversions), the text is only theirs: each of their list
items (or the element itself when it has none), by `; `.

### Clients (`client`)

A client renders a rich gloss through the same whitelist, never as HTML: an element outside it gives its content,
fields outside it are dropped, an `a` whose `href` is not `https://` or `search:<term>` is a `span`, an `img` whose
`path` is not a clean relative path is its `alt` (else nothing), `colSpan`/`rowSpan` outside 1–20 are dropped. A
`search:` link opens the app's search for the term; an `https://` link opens outside the app. A picture is
`GET /api/dictionaries/{dictionaryId}/media?path=<path>` (signed-in users). The entry page and the lookup popup show
rich glosses; everything else shows the plain glosses.

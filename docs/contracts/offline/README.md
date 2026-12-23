# Offline dictionaries

The dictionaries a person may see, and the stroke data of a language, as downloads a client keeps on the device
(#455, contract 158): one file per dictionary, in chunks of gzip-compressed NDJSON, and a per-viewer overlay of the
approved corrections. A web client writes each chunk into IndexedDB as it arrives, so it holds one chunk in memory,
resumes at the next chunk after a dropped connection and shows exact progress. Plan:
`docs/superpowers/plans/2026-12-07-455-offline.md`.

This is not a data package (`../packages/`): the switch is per dictionary, group and personal dictionaries are
included for the people who may see them (never in a package, `../yomitan/README.md` "Scopes"), corrections differ
per viewer, and a phone writes the file with bounded memory. Underneath it is the same machinery: the content hash
stream, the revision rule, `instanceId`, the builder and its lock, the 7-day retention and `download_busy`.

Owner code: `server/internal/offlinedict` (build, catalogue, chunks, overlay), `server/internal/api/handlers_offline.go`
(routes). Web: `apps/web/src/lib/api/offline.ts` (`parseOfflineCatalogue`, the requests) and
`apps/web/src/lib/offline/` (`catalogue.ts`: `offlineAction`; `db.ts`: the device database; `install.ts` and
`install.worker.ts`: chunks into IndexedDB; `corrections.ts`: the overlay).

Fixtures:

- `catalogue.json` — the catalogue answer (`answer`, compared with a live server), its keys, valid and invalid
  catalogues, and the visibility cases (who sees which dictionary).
- `chunks.json` — the line format: valid lines of every kind with their decoded records, refused lines, and the
  content hash of a sample stream.
- `corrections.json` — the overlay answer (compared with a live server) and the layer cases: an entry, the overlay
  items, and the corrected entry (equal to `corrections.Apply` for that viewer).
- `versioning.json` — the client rule (`offlineAction`) cases.
- `device-size.json` — the catalogue's `deviceBytes` against the device: a few files as the writer cut them into
  chunks, with the server's estimate, which equals the web's measure of the same chunks in its device database (Go:
  `server/internal/offlinedict/devicesize_test.go`; web: `apps/web/src/lib/offline/deviceSize.test.ts`).
- `search.json` — the device's search against the server's: `SearchPlain` cases of each language pack, the offline
  files of a small lexicon, and searches with the hits `lexicon.Store.Search` gives (Go:
  `server/internal/offlinedict/search_fixture_test.go`; web: `apps/web/src/lib/offline/search.test.ts`).
- `longest-match.json` — the Reader popup's offline match against the server's lookup: the same small lexicon, texts,
  offsets and kinds with the ranked results `lookup.Service.Lookup` gives with the built-in Japanese table (Go:
  `server/internal/offlinedict/longest_match_fixture_test.go`; web: `apps/web/src/lib/offline/longestMatch.test.ts`).

## Routes

All four take a full session only (`noTok`: a personal dictionary is private content; a later native client can ask
for read tokens), are allowed in maintenance (reads) and are bypassed by the service worker (the page writes the data
into IndexedDB itself; a Cache Storage copy would double the space).

| Route | Answer |
| --- | --- |
| `GET /api/offline/dictionaries` | The catalogue below. `ETag`, `If-None-Match` (304), `Cache-Control: private, no-cache`. |
| `GET /api/offline/dictionaries/{id}/{revision}/{chunk}` | Chunk `chunk` (0-based) of that revision of a dictionary the caller may see. |
| `GET /api/offline/strokes/{lang}/{revision}/{chunk}` | Chunk `chunk` of that revision of a language's stroke file. |
| `GET /api/offline/corrections?language=<code>` | The overlay below. `ETag`, `If-None-Match` (304), `Cache-Control: private, no-cache`. |

A chunk answer is the gzip file as stored: `Content-Type: application/gzip`, no `Content-Encoding` (the client
checks the SHA-256 of the bytes it received, then decodes them with `DecompressionStream('gzip')`),
`ETag: "<sha256>"`, `Cache-Control: private, no-cache`, `X-Content-Type-Options: nosniff`. Errors: 404 `not_found`
(a dictionary that does not exist, is deleted or the caller may not see, exactly alike; an unknown revision or
chunk; a revision or chunk that is not a positive or non-negative integer without leading zeros), 410
`package_revision_gone` (a replaced revision whose files were purged: read the catalogue again and start over), 429
`download_busy` with `Retry-After: 5` (shared with package downloads: at most two at once per user). The overlay
answers 400 `bad_request` for a missing or malformed `language`.

## Catalogue

```jsonc
{"format": 1, "instanceId": "<ULID>",
 "dictionaries": [ /* by language, then id */ {
   "id": 3, "packId": "cedict", "name": "CC-CEDICT", "version": "2026-11-11", "language": "zh",
   "glossLanguage": "en",                   // the language of its meanings (manifest glossLanguage, default en)
   "scope": "server",                       // server | group | personal
   // "groupId": 7, "groupName": "Class 2b"  only on a group dictionary
   "state": "ready", "formatVersion": 1, "revision": 2, "contentHash": "sha256:<64 hex>",
   "bytes": 5242880, "entries": 125405, "deviceBytes": 142113600, "chunks": [{"sha256": "<64 hex>", "bytes": 1048601}, ...],
   "builtAt": "2026-12-07T10:00:00Z", "license": "CC BY-SA 4.0", "attribution": "...", "notice": ""}],
 "strokes": [ /* by language */ {
   "language": "zh", "state": "ready", "formatVersion": 1, "revision": 1, "contentHash": "sha256:...",
   "bytes": 9437184, "characters": 9512, "deviceBytes": 30150000, "chunks": [...], "builtAt": "...",
   "sources": [{"packId": "hanzi-writer", "name": "...", "version": "...", "license": "...", "attribution": "...", "notice": ""}]}]}
```

- **Visibility** (the #318 viewer rule, `pack.VisibleCondition`): live server dictionaries, the caller's own personal
  dictionaries and those of the groups they are an active member of. Another user's personal dictionary or a group
  they are not in is never listed, and its chunks answer 404 like an unknown id. A dictionary that leaves the
  catalogue (uninstalled, the person left the group, it was removed) is deleted from the device at its next check.
- `state` `ready`: `revision >= 1`, every field of that revision. `building`: no file yet (`revision` 0,
  `contentHash` `""`, `bytes` 0, `entries` 0, `chunks` `[]`, `builtAt` null); the server builds server
  dictionaries after an import and at startup, and a group or personal dictionary on its first request: clients
  wait and look again. `failed`: the first build failed, as `building`. A later build that fails or runs leaves
  the row `ready` with its current revision.
- `bytes` is the sum of the chunks' bytes (the download size); `entries` counts the entry lines (`characters` the
  stroke lines). Every key of `dictionaryKeys` and `strokesKeys` is always present, except `groupId` and
  `groupName`, which only a group dictionary has, and `deviceBytes` (`deviceKeys`), below.
- `deviceBytes` (optional, a positive integer, only on a `ready` row) — about how many bytes the file takes in the
  device database once kept, which is far more than the download (the search index: CC-CEDICT 7.2 MiB to download,
  about 136 MiB on the device). The server estimates it while it writes the file: each line as the record a web
  client writes (`apps/web/src/lib/offline/chunks.ts` `writeLines`), counted as its V8 structured serialisation plus
  its primary key and an entry's index entries in IndexedDB's key encoding, uncompressed (LevelDB's overhead and
  compression left out). `device-size.json` pins it to the web's measure byte for byte; on the real CC-CEDICT,
  JMdict and KANJIDIC2 it is within 0.01 % (`deviceSize.real.test.ts`, which allows 1 %). A client shows it as an
  estimate ("about") next to the download size before the person keeps the file, and the download size alone when
  the row has none (an older server, or a file built before migration 121 until its next build).
- `strokes` lists every language with a live server dictionary when the server has a live stroke pack. A stroke file
  holds every character of the written forms of the language's server dictionaries that a stroke pack has, from the
  pack `GET /hanzi/U<HEX>.json?lang=<language>` would answer with (`../strokes/README.md`); `sources` credits the
  packs used.

## The file

A file is the concatenation of its chunks in order; each chunk is a complete gzip member holding whole lines (a line
never spans two chunks; a dictionary entry's sense and link lines follow it, and may start the next chunk). A chunk
is closed after about 1 MiB of compressed bytes. A file without lines (a dictionary with no entries yet) still has
one chunk, an empty gzip member, so a ready row always has chunks. Each line is a JSON array whose first member names its kind
(`chunks.json` has the exact cases):

```
["e", entryId, kind, pri, uk, attrs, [[text, flags, pri], ...], [[type, value, plain, flags, pri], ...]]
["s", entryId, ord, pos, tags, glosses, xrefs, rich]
["l", fromId, toId, type]
["k", char, strokeData]
```

- `e` — an entry with a sense in this dictionary, in entry id order: `kind` (`word`, `character`, ...), `pri`
  (higher first), `uk` (boolean: usually written in kana), `attrs` (a string map), its live written forms and
  readings in the server's order (`plain` is the normalised reading the search matches; `flags` lists such as
  `["trad"]`). Ids are the server's (stable per server, as in packages).
- `s` — a sense of this dictionary of the entry above, in the server's order (`ord`, then id). `pos`, `tags`,
  `glosses` and `xrefs` are lists of strings; `rich` is the JSON text of a Yomitan sense's structured content, or
  `""`. A sense correction's `ord` (`../corrections/README.md`) counts the dictionary's senses on the entry in this
  order, from 0.
- `l` — a link from the entry above (`variant`, `radical`, ...) to a live entry that is not another person's
  headword (a group or personal dictionary's headword is linked to only from its own file).
- `k` — a stroke file's character and its stroke data, byte for byte the object `GET /hanzi/` serves, in code point
  order.

A client refuses a line of an unknown kind, with the wrong number of members or a member of the wrong type (the
whole install fails and keeps the previous revision).

## Corrections overlay

```jsonc
{"format": 1, "language": "zh", "corrections": [
  {"id": 12, "entryId": 1201, "kind": "meaning", "groupId": null, "groupName": null,
   "patch": {"sense": {"dictionaryId": 3, "ord": 0, "pos": ["n"], "glosses": ["good"]}}, "decidedAt": "..."}]}
```

The server's approved corrections and those of the caller's active groups, not hidden, that **apply now**: a
correction whose pack value changed (a conflict) and an added sense of a dictionary the caller has no sense of on
the entry are left out, so the device applies every item without checking a base. Items come by entry id, then in
layer order (the server's, then each group's by group id, each in approval order). The device applies them in that
order over the entry from the kept files: a `reading` replaces the readings (a kept reading keeps its `plain`, a new
one's `plain` is its value), a `meaning`, `partOfSpeech` or `measureWord` replaces sense `ord` of `dictionaryId`
(its `pos` and `glosses`, `rich` cleared) or adds a sense after that dictionary's last (`ord` -1); an `example` adds
nothing to the stored entry and is listed with the entry. A sense correction of a dictionary the device does not
keep is skipped. The overlay is replaced whole when its `ETag` changes. The person's own edits (`../overlays/`) come
with the pull, as online.

## Versioning

- `formatVersion` — the line format (1). A client accepts exactly the versions it knows.
- `contentHash` — `sha256:` over the stream `qinqin-offline <dictionary|strokes> <formatVersion>\n` followed by every
  line with its `\n` (the decompressed file). Opaque to clients: compare it, never compute it.
- `revision` — +1 whenever `contentHash` changes, never reused (`datapkg.NextRevision`). An equal rebuild changes
  nothing. The previous revision's chunks are kept 7 days after it was replaced, so a download in progress can
  finish; then a chunk answers 410.
- `instanceId` — as in packages: a different one means another database; the device deletes everything.

### Client rule (`versioning.json`, `offlineAction`)

For each dictionary the person keeps, in this order:

1. local instance set and different from the remote one → `reset` (delete every offline record);
2. the dictionary is not in the catalogue → `delete`;
3. row `building` or `failed` → `keep` when a revision is installed, else `wait`;
4. row `formatVersion` not known → `unsupported` (keep using an installed revision);
5. nothing installed → `download`;
6. installed `revision`, `contentHash` or `formatVersion` differs from the row → `download` (never compare magnitudes;
   an id the server reused for another dictionary differs in its hash);
7. else `keep`.

A download writes the new revision beside the installed one and switches to it in one transaction once every chunk
is verified and written; the old rows are deleted after the switch. A dictionary is never used half-installed.

## Device search

A client searches its kept dictionaries when the server cannot be reached (`apps/web/src/lib/offline/search.ts`), with
the server's tiers (`server/internal/lexicon/search.go`): the exact written form; in an alphabetic language (a
profile of its own that is not Han: de, es, ko, ru) its other spellings (`lang.WrittenSpellings`, ported in `spellings.ts`: lower case,
capitalised, and in German ae oe ue ss as ä ö ü ß and ß as ss, so `haus` finds Haus and `Strasse` Straße; in Russian
without stress marks and with each е also as ё and ё as е, so `еще` finds ещё, #709); in Portuguese the forms whose
key is the query's (lower case without accents, tilde or cedilla: `lang.FormFold`, ported in
`languages/diacritics.ts`; `cafe` finds café, `acao` ação; the device indexes each form's key with its text, the
server in `forms.fold`), then, only when no tier so far found a word, the forms whose key is a current spelling's of
the query read as one from before the 1990 agreement (`lang.CurrentSpellings`: `acção` finds ação, `pacto` never
pato; #735, `languages/diacritics.json`); in Korean (#209, `languages/hangul.json`; the query in NFC first) the forms
whose key, their Revised Romanization (`lang.FormKey`, ported as `formKey`), is a Latin query's (`lang.QueryFold`: `saram`
finds 사람), then the forms an initial-consonant query stands for (`lang.HangulInitialQuery`: `ㅅㄹ` finds 사랑, `사ㄹ`
사랑; the forms as long as the query first, then by rank, then the shortest; the device indexes each form's initials
with its text); in Russian, only when no tier so far found a word, the forms written as a
spelling of today of the query read as one printed before the 1918 reform (`lang.PreReformSearchSpellings`, ported in
`pre1918.ts`: the Reader's `lang.OlderSpellings` of the query without stress marks, as typed and in lower case, then
their written spellings in turns; `хлѣбъ` finds хлеб, `разсказъ` рассказ; the fixture's `preReform`); the exact
plain reading of the query normalised by the language pack (`SearchPlain`, ported in `searchPlain.ts`; the generic
pack folds Russian stress marks and ё in the query and in a reading's plain form, `languages/stress.json`); in an
alphabetic language the written forms the query begins (`lang.WrittenPrefixes`, from 2 code points, and in Portuguese
the forms whose key the query's begins, in Korean the forms whose romanization a Latin query's begins; by rank, then the shortest form); a plain-reading prefix (bopomofo excluded), each of the two led, for a Chinese query that gives tones, by the readings that have them (`matchTones` in
`search/pinyinQuery.ts`, the port of `pinyin.MatchTones`); a bopomofo prefix of the query as typed, lower case; the
glosses, where the words found only by vulgar or derogatory meanings come after the others, marked and showing the
meaning they were found by (#789, `senses/README.md` "Search from a meaning"; a case's hit is then
`[entryId, source, mark]`). Within a tier usually-kana entries with a priority come first, then priority, then entry id; an entry appears once, at its best tier. The gloss tier matches
**whole-word prefixes** (owner ruling 4): the query must start a word of a gloss (`book` finds "bookstore",
`ookstore` and `ink` find nothing), where the server matches any substring; the screen says offline results can
differ. Scheme and level filters need the server and are not answered offline. The entry page is built from the same
rows plus the overlay (`entry.ts`), without sentences, badges, notes or recordings.

## Device lookup

The Reader popup looks the tapped text up in the kept dictionaries when the server cannot be reached
(`apps/web/src/lib/offline/longestMatch.ts`), with the server's lookup (`server/internal/lookup`): every prefix of
the window (`LOOKUP_WINDOW`, 12 code points) by written form, and for Japanese also every class-checked
deinflection of it and a compound's stem, with the same window budgets; text in the table's reading script also by
plain reading (words only). Each entry keeps its best match and the entries are ordered by the server's sort chain.
The device keeps no frequency pack and no levels, so the frequency key is 0 for every entry (as on a server without
one) and `frequencies` and `levels` are empty; the signed-in person's corrections overlay is shown, as the lookup
route shows it. The rule table is the kept `lemma-rules` package of the language (`docs/contracts/lemma/`,
Rule-table packs; the web keeps it with its offline dictionaries); without one (none kept yet, or a table of a newer
format) only surface forms match. The popup says "Offline match".

## Server rules

Files live under `<data>/offline/d<id>/r<revision>/<n>.ndjson.gz` and `<data>/offline/s-<language>/...`
(not backed up: a restored database rebuilds them). The rows are the table `offline_dictionary_files` (migration
120; `device_bytes`, the estimate behind `deviceBytes`, migration 121: 0 until a build fills it in, also an equal
rebuild, which keeps the revision). A group or personal dictionary's rows go with it (its removal, the account's or the group's deletion); its
files on disk follow at the next reconcile, and nothing serves them in between.

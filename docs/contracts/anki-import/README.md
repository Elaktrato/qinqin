# Anki import (#60)

Bringing cards from Anki: an Anki package (`.apkg`, `.colpkg`) or a text export (Anki's "Notes in Plain Text", any
CSV or TSV) becomes qinqin cards in the learner's workspace, with the review history of each card. The server reads
the file, matches each note to a dictionary entry and writes cards, decks, deck settings and review events; clients
only send the file and show the answers. Plan: `docs/superpowers/plans/2026-12-04-60-anki-import.md` (the Rulings).

Owner code: `server/internal/ankiimport` (reader, mapping, plan, write), `server/internal/api/handlers_anki_import.go`.
Web: `apps/web/src/lib/api/ankiImport.ts`, `apps/web/src/lib/features/flashcards/anki/`.

Fixtures (Go: `server/internal/ankiimport/contract_test.go`, `server/internal/api/contract_anki_import_test.go`; web:
`apps/web/src/lib/api/ankiImport.test.ts`):

- `fields.json` — a field as plain text (`clean`), Anki's furigana syntax (`furigana`), a cloze note's c1 text
  (`cloze`), the mapping guess from field names (`guess`) and the name lists it uses.
- `csv.json` — reading a text file: the `#` headers, the sniffed separator, a header row, special columns.
- `reviews.json` — one Anki card's revlog rows and the review events and reset mark they become.
- `event-ids.json` — the id of the review event a revlog row becomes.
- `preview.json`, `result.json` — an example answer of each route (the web decodes them strictly).

## Routes

Both take a multipart body (the intake rule `anki`, `uploads/intake.json`: the file in `file`, at most 128 MiB, a
zip or text, read from disk and removed when the answer is sent) with the fields `workspace` (one of the caller's
workspaces), optional `mapping` and `deck`. A session only (no access tokens). Another user's workspace, or a deck the
caller does not have in that workspace, answers 404 `not_found`. One import per user at a time (409
`anki_import_running`).

- `POST /api/import/anki/preview` → `200` the preview. Stores nothing (works during maintenance).
- `POST /api/import/anki` → `200` the result. Writes (refused during maintenance).

The browser sends the same file to both: nothing of it is kept between them.

`mapping` is a JSON object `{"<noteTypeId>": {"written": <field index>, "reading": <field index or -1>}}`; a note
type without one, or with one that does not fit its fields (an index outside them, the same field twice), uses the
guess. `deck` is `anki` (or absent: each Anki deck becomes a qinqin deck), `general`, or the id of one of the
caller's live decks in the workspace (every card goes there).

### Preview

```
{ "format": "apkg" | "csv",
  "noteTypes": [{ "id", "name", "cloze", "fields": [names], "mapping": {"written", "reading"}, "notes", "samples": [[field texts]] }],
  "decks": [{ "name", "cards" }],
  "counts": { "notes", "cards", "matched", "unmatched", "reviews", "withoutHistory", "otherCards", "media" },
  "unmatched": [{ "written", "reading" }] }
```

`noteTypes` are the note types that have notes, by id, with at most three sample notes (each field cleaned, at most
120 characters and `…`). `decks` are the qinqin decks the matched cards go into with their card counts (empty when
`deck` names one deck). `counts`: notes and cards in the file; matched and unmatched notes; the reviews that would be
imported; cards with progress but no review log (`withoutHistory`); cards of templates qinqin has no kind for
(`otherCards`); media files in the package (never imported). `unmatched` lists the first 100 unmatched notes that have
a written form.

### Result

```
{ "decksCreated", "cardsCreated", "cardsJoined", "cardsAlready", "cardsUnreadable",
  "reviewsAdded", "reviewsKnown", "unmatched", "otherCards", "withoutHistory", "media" }
```

## Reading the file

- **Package.** The zip passes the intake's archive rules (kind `anki`: 100,000 members, 512 MiB per member, 4 GiB in
  all, 200:1). Only the collection is read, the newest first: `collection.anki21b` (zstd, Anki 2.1.50+),
  `collection.anki21`, `collection.anki2`. It is copied to a temporary file (at most 256 MiB after zstd) and opened
  read-only (`mode=ro`, `immutable`, `query_only`, defensive, `trusted_schema` off); `col`, `notes`, `cards` and
  `revlog` must be plain tables. Note types and decks come from `col.models`/`col.decks` (schema 11) or from the
  `notetypes`, `fields` and `decks` tables (schema 15+; a deck name's `0x1f` separators read as `::`). The v1
  scheduler is a schema 11 `col.conf` without `schedVer`, or `schedVer` 1. A card in a filtered deck belongs to its
  original deck (`odid`). Media members (named by a number) are counted.
- **Text** (`csv.json`). `#key:value` lines at the start are Anki's headers: `separator` (a name: tab, comma,
  semicolon, space, pipe, colon, or the character), `html`, `columns` (the field names, split by the separator),
  `deck`, `tags`, and `deck column`, `tags column`, `guid column`, `notetype column` (1-based; those columns are not
  fields). Without a separator header it is sniffed from the first line: a tab, else `;` when there are more `;` than
  `,`, else `,`. Without `columns`, a first row that names a known field (a written or reading name, `meaning`,
  `back`, `english`, `definition`, `translation`, `tags`, `deck`, `decks`, `guid`, `card_id`) is the header; a name in
  German, Croatian, Spanish, French, Italian, Portuguese, Russian, Korean, Lithuanian or Malay (a written, reading or meaning word or a language name: `Wort`, `Bedeutung`, `Deutsch`;
  `localNames` in `csvread.go`) makes it the header only when it has two non-empty cells or more and each is a name of one
  same language (`Wort;Bedeutung`, `Deutsch;Kroatisch`; `слово;Wort` is a note), and its
  `deck`/`decks`, `tags` and `guid` columns are read as such (`decks`: the first name before `;`). Blank rows are
  skipped, short rows padded, invalid UTF-8 replaced. A text file's fields are HTML only with `#html:true`; it has
  one note type `csv`, every row one new card and no review history.

### Limits

50,000 notes, 100,000 cards, 500,000 reviews, 200 note types, 1,000 decks, 64 fields or columns; a note whose fields
together pass 64 KiB is left out. Past a limit: 413 `anki_import_too_large`. A package that is not readable: 422
`anki_import_unreadable`; no notes: 422 `anki_import_empty`; neither zip nor text: 415 `anki_import_unsupported`.

## Matching (`fields.json`)

A note's written form is its mapped field, cleaned (`clean`: HTML, ruby annotations, sound references, control and
bidi characters, white space, NFC); a cloze note type's is the text of its first c1 deletion. Anki's furigana
(`日本[にほん]`) gives the written form without the brackets (spaces removed) and, when no reading field is mapped, the
reading; a reading field's furigana gives its kana. A written form of more than 64 characters is not a word (the note
is unmatched); a reading that long is dropped. The guess: the field whose name (lower case, spaces removed) comes
first in `writtenNames` (a cloze type: `text`), else the sort field; the reading the field first in `readingNames`,
else none.

The note matches with the starter-deck rule (`starter.Resolver`): the word with the written form and reading in the
workspace's language, then a single character as a character entry, over every dictionary the learner sees.
Unmatched notes are not imported.

## Cards

| Anki card | qinqin card |
| --- | --- |
| template 1 of a standard note type | `vocab` |
| template 2 | `reverse` |
| c1 of a cloze note type | `cloze` |
| any other | not imported (`otherCards`) |

- One card per kind and entry (`c-<kind>-<entryId>`, `cards/card-ids.json`): several notes of one entry merge (the
  first note's deck, creation time and suspension; tags and reviews of all).
- A live card with the same `cardKey` joins the target deck (every live row of that key gets the deck id; nothing
  else of it changes). A deleted one is written anew (its history revives). A stored row this version cannot read is
  left alone (`cardsUnreadable`) and gets no events.
- A new card: `written` the note's written form, `entryKind` `character` for a character entry, `createdAt` the note's
  creation (its id, milliseconds; a text row: the import's time plus its position), `extra.tags` the note's tags
  under the card tag rules, `extra.suspended` `{at: now, reason: "manual"}` for a suspended Anki card,
  `extra.reset` the reset mark below. A new `vocab` card's `skipKinds` are the opt-in kinds the import switches on in
  its deck that its note does not have.
- **Decks.** Without `deck`: the Anki deck's name (plain text, at most 80 characters; a card without one: the file's
  name, else `Anki`) becomes the deck `d-anki-<first 16 hex digits of SHA-256("qinqin-anki-deck\0" + name)>`. Its row
  is written only when no live row exists (a learner's rename stays) and the stored one is readable; a deleted one is
  revived. **Deck settings:** the opt-in kinds the import brings into a deck (`reverse`, `cloze`) are added to its
  `cardTypes` (a new row when none is live; never removed).
- Every row goes through the study store (last write wins, stamped with the server clock): clients pull it like the
  learner's own edits, and a pull round in the same second ships it one round later (the same-second rule).

## Review history (`reviews.json`, `event-ids.json`)

Each counted revlog row becomes a `review` event of the card (`events/README.md`): `ts` the review's instant (stored
as its whole second), `device` `anki`, payload `{cardId, mode: <kind>, grade, meta?: {durationMs}}` (`meta` only when
the answer time is above 0). The schedule then comes from the FSRS replay (`scheduler/README.md`) like every card's.

- A row counts when its ease is 1–4, its type is learn (0), review (1), relearn (2) or filtered (3, with a factor:
  a filtered row without rescheduling has factor 0 and does not count), and its instant lies between 2006-01-01 and
  the import. Manual (4) and rescheduled (5) rows and ease 0 are not reviews; a manual row with interval 0 (Forget)
  sets the reset mark at its instant (the latest). A card Anki shows as new after reviews resets at its last review
  unless a Forget already follows it. The v1 scheduler's learning and relearning rows (three buttons) map ease 2 to
  Good (3) and 3 to Easy (4). The answer time is capped at an hour.
- The event id (`event-ids.json`) is a ULID: its time the revlog id, its randomness the first 10 bytes of
  SHA-256("qinqin-anki-review\0<userId>\0<workspaceId>\0<note guid>\0<template ord>\0<revlog id>"). Importing the same
  file again stores nothing twice (`reviewsKnown`).
- A review in the same whole second as a review the card already has is that review (a round trip through the export,
  #141) and is not stored (`reviewsKnown`).
- Imported reviews count wherever reviews count (heatmap, XP, streak, limits of that day).

## Not imported

Unmatched notes, other templates, media (pictures and audio stay in Anki), Anki's FSRS weights and deck options,
buried and flagged states. A text file has no history.

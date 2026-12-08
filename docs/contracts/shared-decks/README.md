# Shared decks (#142, contract 112; #336, contract 113)

A learner publishes a deck on the server; others browse, preview and import it, and a deck file moves it to another
server. Go: `server/internal/shareddecks` (the file, the store, who sees a deck, the resolution, the publish
snapshot), `server/internal/api/handlers_shared_decks.go`; migration 098. Web: `apps/web/src/lib/api/sharedDecks.ts`,
`apps/web/src/lib/features/flashcards/shared/`.

Fixtures: `deck-file.json` (rule `shared-decks/deck-file`, Go and web), `merge.json` (rule `shared-decks/merge`, web),
`ratings.json` (rule `shared-decks/ratings`, Go and web; #336).

## What a shared deck holds

**Words** (a written form and an optional reading, in the author's order, at most 2,000), the deck's **opt-in card
kinds** (`reverse`, `cloze`, `listening`, `dictation`, `speaking`: the deck settings' `cardTypes`), a name (1–100 characters), a
description (0–2,000, line breaks allowed), the language (the author's workspace), a level (0–40, free text), a
**licence** (`CC-BY-4.0`, `CC-BY-SA-4.0` or `CC0-1.0`, required), the **author** as shown (1–100), a **source id**
(32 lower-case hex digits, random at the first publication, never changed) and a **version** (1, + 1 per update).
No control characters except line breaks in the description.

**Nothing else leaves the author:** no meanings or other dictionary text (the importer's own dictionaries give
them), no sentences, pictures, schedules, reviews, notes or journal. The licence covers what is the author's: the
choice of words and the description.

**Publishing takes a snapshot** of the deck: the author's live vocab cards whose `deckIds` hold it, ordered by
`createdAt` (then id); the written form is the card's `written`, else the entry's first form; the reading the card's
pinned `extra.reading`, else the entry's first reading; a headword of a local (personal Yomitan) dictionary gives its
written form only. A repeated word (same written form and reading) counts once.

## The deck file (`deck-file.json`)

JSON, saved as `qinqin-deck-<sourceId>.qinqin-deck.json`:

```jsonc
{"format": "qinqin-deck", "formatVersion": 1, "sourceId": "0123456789abcdef0123456789abcdef", "version": 2,
 "name": "Animals", "description": "", "language": "ja", "level": "N5", "licence": "CC-BY-4.0", "author": "Ms Ann",
 "cardTypes": ["reverse"], "words": [{"written": "猫", "reading": "ねこ"}]}
```

A reader ignores unknown members (a newer writer), trims the texts, drops card kinds it does not know and repeated
words, and refuses anything else outside the rules above: another `format`, a `formatVersion` other than 1, a source
id that is not 32 lower-case hex digits, a version below 1 or not whole, an unknown licence, a language that is not a
lower-case language code (`^[a-z]{2,3}(-[a-z0-9]{1,8})*$`), no words or more than 2,000, a file over 1 MiB. The cases
give the normalised deck of every valid file.

## Import and update (`merge.json`)

The server **resolves** each word against its dictionaries in the deck's language (the starter-set rule:
`starter/README.md`; headwords of local dictionaries are never used), in order; an entry an earlier word took
resolves to nothing. The client copies the deck with the add-to-deck plan (`decks/add-to-deck.json`) into the deck
`d-shr-<sourceId>` (named as the shared deck; a character entry is added as one) and pushes the rows through
`POST /api/sync/push`. The deck row carries the member `shared: {sourceId, version, entryIds}` (kept in the row's
`extra` by every client and server): the entries of the last import, `keptOut` the entries the importer took out
that the last version no longer had, and `flagged` the entries whose card this copy tagged (both absent when empty).

Per resolved entry `e` (repeated entries once), with `previous` the deck row's `shared` when its `sourceId` is the
deck's (else none) and "in the deck" meaning a live vocab card of `e` lists the copy's deck:

- `e` in `previous.entryIds`, `previous.keptOut` or `previous.flagged` and not in the deck → **kept out** (the
  importer took it out; never added again, even after the author dropped it in one version and brought it back);
- in the deck → **already**; otherwise → **added** (created or joined, `add-to-deck.json`).
- A word without an entry is **skipped** and listed (written form and reading).
- An entry of `previous.entryIds` that the new version no longer has and whose vocab card is in the deck is
  **flagged**: its vocab card gets the tag `removed-by-author` (`study/card-browser.json` tags); it is never deleted.
  A card that already has the tag (another shared deck flagged it) gets no second write, but this copy records the
  entry as flagged too. Nothing else of a card is rewritten.
- The tag is per card and one card can be in several shared decks, so only the copy that flagged an entry clears
  it: an entry of `previous.flagged` back in a later version loses the tag (**unflagged**) unless the `shared.flagged`
  of another live `d-shr-` deck row still lists it (`flaggedElsewhere`). Importing or updating any other deck never
  touches the tag.
- The new `shared` is `{sourceId, version, entryIds: every resolved entry of this version, keptOut, flagged}`:
  `keptOut` the entries of `previous.entryIds` and `previous.keptOut` that this version does not have and that are
  not in the deck; `flagged` is `previous.flagged` without the entries back in this version, plus the entries flagged
  now.
- The deck settings row gets the deck's `cardTypes` only when no live settings row of the copy exists.

The client shows the counts (added, already, kept out, flagged, skipped) before an update is applied; **Keep my
copy** writes nothing. **Update** plans again from the rows at that moment. The deck row (with the new `shared`) is
the last write, so a push that stops early leaves the link at the version before. When the server skips a row of
the push (it holds a newer one), the client plans once more against the refreshed rows with the `previous` the
first plan started from (the deck row may have landed), so a word that never arrived is added, not kept out.

## Who sees a deck

Its author always; a server admin always; anyone else only a deck that is **published** (not waiting for approval),
**not hidden** by a moderator (#329), whose author they have **no block** with (either way), and that has **no
group** or a group they are an **active member** of. Anything else answers 404 like an unknown id (the routes below
make #329's interaction check: `../safety/README.md`).

## Routes

| Route | Who | What |
|---|---|---|
| `GET /api/shared-decks?q=&language=&sort=` | signed in | `{decks: [deck]}`: the decks the caller sees and their own (at most 100), by `sort` (`newest`, the default; `rating`; `imports`; anything else 400); `q` matches name, description, level and author; `language` filters |
| `POST /api/shared-decks` | `publishDecks` (#319) | `{workspaceId, deckId, name, description?, level?, licence, author, groupId?}` → 201 `{deck}` (first publication) or 200 (an update: the same workspace and deck again) |
| `GET /api/shared-decks/{id}` | who sees it | the preview: `{deck, words: [{written, reading, entryId \| null, character?}], matched, unmatched}` |
| `POST /api/shared-decks/{id}/import` | who sees it | the same answer; counts a download and records the caller's import (#336); 409 `shared_deck_pending` while it waits |
| `GET /api/shared-decks/{id}/file` | who sees it | the deck file, `Content-Disposition: attachment`, `no-store` |
| `POST /api/shared-decks/file` | signed in | a deck file as the body (at most 1 MiB) → the preview answer (`deck.status` `file`, no `id`); nothing is stored; 422 `invalid_request` for a file outside the rules |
| `DELETE /api/shared-decks/{id}` | its author | unpublish (204); anyone else 404 |
| `GET /api/admin/shared-decks` | server admin | `{requireApproval, pending: [deck]}` |
| `PUT /api/admin/shared-decks/settings` | server admin | `{requireApproval: bool}` (audited `shared_deck_approval_changed`) |
| `POST /api/admin/shared-decks/{id}/approve` | server admin | a waiting deck is published (audited `shared_deck_approved`, `deckId`); 404 when none waits |
| `DELETE /api/admin/shared-decks/{id}` | server admin | takedown (204, audited `shared_deck_removed`, `deckId`) |

A **deck** in an answer: `{id, sourceId, version, name, description, language, level, licence, author, cardTypes,
wordCount, group: {id, name} | null, status: published | pending, mine, hidden, downloads?, updatedAt, rating: {average,
count}, imports}`; `downloads` only for its author and server admins; `rating` and `imports` absent for a deck file. The
preview and the import of a server deck also answer `myRating` (1–5 or null) and `imported` (#336).

**Publishing:** the workspace must be the caller's (else 404), the deck a live deck of it or `general` (else 404),
`groupId` a group the caller is an active member of (else 404). A deck without words is 422 `shared_deck_empty`, more
than 2,000 words 422 `shared_deck_too_large`, a field outside the rules 422 `invalid_request`, an unknown body member
400. Publishing spends the daily `social-publish` budget (10, #329; 429 `rate_limited`). With **approval required**
(off by default) a first publication and every update wait (`pending`) until a server admin approves.

None takes an access token; the service worker caches none. Maintenance (#340): the reads and the file resolution
are `read`, the writes `write`, the takedown `allow`.

## Moderation and stored data

- A deck is the #329 content kind `deck`: reports name it, a moderator's hide takes it out of every view but its
  author's (who sees `hidden: true`) and server admins', and group admins moderate the decks of their group.
- `shared_decks` (migration 098) is user data of the author. Account deletion removes the author's decks with their
  reports and hidden marks (deletion preview: `sharedDecks`); a personal backup leaves them out (the deck file moves a
  deck) and a restore keeps them; deleting the workspace keeps them; deleting a group deletes the decks limited to
  it. The approval switch is the `server_meta` key `shared_decks_require_approval`.

## Ratings and comments (#336, `ratings.json`)

- **Who imported:** `POST /api/shared-decks/{id}/import` records the caller once (`shared_deck_imports`). A deck-file
  import records nothing (it names no deck of this server). `imports` (people who imported it here) is public;
  `downloads` (import calls) stays the author's and admins'.
- **Ratings:** 1–5 stars, **one per person and deck** (a new rating replaces the old one), only by someone who
  imported it (else 403 `shared_deck_not_imported`), never by its author (422). `average` is rounded to one decimal
  (0 with no ratings) and counts every rating, also of people the viewer blocked (it names nobody).
- **Comments:** 1–1,000 characters (trimmed, line breaks allowed), only by someone who imported the deck (403
  otherwise); the deck's **author replies** (`replyTo`) to a comment, one level, and writes no comment of their own
  (422). A comment is changed or removed by its writer only (anyone else 404); removing one removes its replies.
  The list: comments newest first, each with its replies oldest first; people on either side of a block are left out
  with the replies under their comments. A comment is the #329 content kind `deckComment`: a moderator's hide takes
  it out of every list but its writer's (`hidden: true`); group admins moderate the comments on their group's decks.
- **Sorts:** `newest` (by `updatedAt`); `rating` (rated decks first, by average, then number of ratings, then newest);
  `imports` (by importers, then newest).

| Route | Who | What |
|---|---|---|
| `PUT /api/shared-decks/{id}/rating` | who sees it, imported | `{stars}` → `{rating: {average, count}, myRating}`; spends `social-rate` (100 a day) |
| `DELETE /api/shared-decks/{id}/rating` | who sees it | the caller's rating removed → `{rating, myRating: null}` |
| `GET /api/shared-decks/{id}/comments` | who sees it | `{comments: [{id, userId, username, replyTo, text, createdAt, updatedAt, hidden, replies?}]}` |
| `POST /api/shared-decks/{id}/comments` | who sees it, imported (or the author replying) | `{text, replyTo?}` → 201 `{comment}`; spends `social-comment` |
| `PUT /api/shared-decks/{id}/comments/{commentId}` | its writer | `{text}` → `{comment}` |
| `DELETE /api/shared-decks/{id}/comments/{commentId}` | its writer | 204, with its replies |

Stored data (migration 099): `shared_deck_imports`, `shared_deck_ratings`, `shared_deck_comments`, user data of the
person. Deleting a deck (unpublish, takedown, its author's account, its group) deletes its imports, ratings and
comments with the comments' reports and hidden marks; deleting an account deletes the person's ratings, imports and
comments (with the replies to them); the deletion preview counts `deckComments`. Never in a personal export; a
restore keeps them. Maintenance: the list is `read`, every other route `write`.

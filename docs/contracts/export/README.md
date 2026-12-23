# Card export: CSV and Anki (#141)

A learner takes cards to a spreadsheet or to Anki without asking the administrator. The server builds both files
from the learner's own cards; the file downloads from the browser and nothing is stored on the server (an Anki
package is built in a temporary file removed when the download ends).

Fixture: `cards.json` (rule `export/cards`) with named members instead of one case list:

- `columns` — the CSV header, in order; `apkgKinds` — the card kinds an Anki package holds; `limits`.
- `request` — what a client sends per card (web: `apps/web/src/lib/features/flashcards/browse/exportRequest.contract.test.ts`).
- `schedule` — which client schedules the server reads (Go: `server/internal/deckexport/contract_test.go`).
- `csv` — the CSV row of each card from the card rows, decks, dictionaries, entries and sentences (Go).
- `cloze` — the Text field of a cloze card's Anki note (Go); `revlog` — reviews mapped onto Anki's revlog (Go).

Go: `server/internal/deckexport` (the mapping, the CSV and `.apkg` writers, the loader),
`server/internal/api/handlers_card_export.go` (the routes; `handlers_card_export_test.go` reads its own export back:
the CSV parsed, the `.apkg` opened as SQLite). The card members `extra.tags`, `extra.suspended` and `extra.reset` are
read by the rules of `study/card-browser.json` and `study/suspend.json` (the Go test decodes their `parse` cases).

## Routes

- `POST /api/export/cards` (a session; access tokens refused): body at most 8 MiB (`413 too_large` beyond)

  ```jsonc
  {"workspaceId": 7, "format": "csv" | "apkg", "scheduling": false,
   "generalDeck": "General",                 // the client's name of the system deck `general` (default "General")
   "cards": [{"id": "c-vocab-1201",
              "schedule": null | {"state": 0..3, "due": RFC 3339, "stability": 0..1e6, "difficulty": 0..10,
                                  "lastReview": RFC 3339 | null, "reviews": int >= 0, "lapses": int >= 0}}]}
  ```

  1 to 50,000 cards; ids of 1 to 128 characters; a general deck name of at most 100 characters. A body outside these
  rules is `400 bad_request`; a workspace that is not the caller's is `404 not_found`. Ids that are not live cards of
  the caller in the workspace are left out, and a repeated id counts once: another user's card id simply does not
  exist for the caller. None left is `422 export_no_cards`; an Anki package of CSV-only kinds alone is
  `422 export_no_anki_cards`. Answer: `{"url": "/api/export/cards/<ticket>", "expiresInSeconds": 60, "cards": n,
  "csvOnly": m}` (`m`: the cards an Anki package leaves out). At most 10 at once, then 30 per hour per user
  (`429 rate_limited`).
- `GET /api/export/cards/{ticket}`: the single-use ticket (60 s) is the credential; anything else is `404 not_found`.
  It re-reads the cards at download time and streams `text/csv; charset=utf-8` or `application/octet-stream`
  (`.apkg`) with `Content-Disposition: attachment; filename="qinqin-cards-<user>-<YYYYMMDD-HHMMSS>.csv|.apkg"` and
  `Cache-Control: no-store`. One export per user at a time (`409 export_running`). More than 500,000 counted reviews
  in a history, or an Anki collection past 256 MiB, is `422 export_too_large`; building stops after 5 minutes. A
  failure after the first byte ends the connection (the download fails rather than looking complete).

**The schedule** is the only part a client computes: the server has no FSRS. A client sends it only with
`scheduling` and only for a reviewed card (`request` cases): `due`, `state`, `stability` and `difficulty` of the
card's schedule, `lastReview` its last counted review, `reviews` and `lapses` (`study/card-browser.json`). A schedule
outside the ranges above (`schedule` cases: a missing member, a fractional state, a bad time) is ignored: the card
exports as new.

## What may leave the server (licensing)

- **Meanings** (glosses) only from dictionaries that are **not local**: a local dictionary is the server's own copy
  of a learner's Yomitan file (`yomitan/README.md`) and is never handed on. A headword such a dictionary made (key
  `y:…`) exports its written form only; its readings and senses stay on the server.
- **Readings** of the entry (up to 4, distinct), or the learner's own overlay readings, or the card's pinned reading
  (`extra.reading`).
- **Sentences**: pack sentences with their credit (Tatoeba: sentence id and owner, the translation's id and owner,
  the pack's licence) and the learner's own sentences (no credit; never their reader source).
- Every row (`source`) and every Anki note (field Source, and each deck's description) names its sources:
  `<dictionary name> (<licence>)`, the sentence credit. CC BY-SA and CC BY content needs that credit when the learner
  shares the file.
- **No media**: no audio and no pictures (cards store none; Yomitan pictures are local).
- No personal notes, journal text or reader sources.

## CSV

UTF-8 with a byte order mark, RFC 4180 quoting, CRLF line ends, the header line `columns`, then one row per card in
the request's order (`csv` cases):

| Column | Value |
|---|---|
| `card_id`, `entry_id`, `kind` | the card row's (a newer client's kind verbatim) |
| `written` | the card's `written` snapshot, else the entry's written form (the learner's overlay applied) |
| `reading` | the pinned `extra.reading`, else the readings joined by `; ` |
| `meaning` | up to 8 distinct glosses in sense order, joined by `; `, from one gloss language: the dictionaries glossed in the exporter's gloss language (`senses/README.md` "Server lists", read when the ticket is issued), else in English, else the rest |
| `sentence`, `sentence_translation` | a sentence or read card's `sentenceId` sentence; a cloze card's first of the entry's first 8 non-blank sentences that holds the written form; else empty |
| `decks` | the names of the card's live decks in code point order, joined by `; ` (`general`: `generalDeck`) |
| `tags` | the card's tags, space-separated |
| `suspended` | `true` or `false` |
| `created` | the card's `createdAt` as stored |
| `state` … `last_review` | with `scheduling`: `new`, `learning`, `review` or `relearning`; `due` (UTC, whole seconds); `interval_days` (due minus last review, 2 decimals); `stability`, `difficulty` (4 decimals); `reviews`; `lapses`; `last_review`. A card without a schedule: `new`, `0`, `0`, the rest empty. Without `scheduling` all eight are empty |
| `source` | the credits, joined by `; ` |

A cell that starts with `=`, `+`, `-`, `@`, a tab or a carriage return is written with a leading `'` (spreadsheet
formula injection); a reader takes `'` followed by one of these as the rest.

## Anki package

A zip of `collection.anki2` (Anki's collection schema 11, the legacy collection every Anki 2.1+ and AnkiDroid import)
and `media` (`{}`); `col.conf` names `schedVer: 2` (the revlog's learning rows use four buttons; #60 reads an absent
`schedVer` as Anki does, the v1 scheduler). Only `apkgKinds` go in: **vocab and reverse cards of one entry are one note** of the note type
"qinqin vocab" (fields Written, Reading, Meaning, Reverse, Source; templates Recognition and Reverse, the reverse
template generated only when Reverse is `y`, which it is when the reverse card is exported); **a cloze card is a note**
of the cloze note type "qinqin cloze" (fields Text, Back Extra, Source). Writing, tone, sentence (word salad), read,
listening, dictation and speaking cards are **CSV only**; the answer's `csvOnly` counts them and the client says so.

- Note types have fixed ids (`1764460800141`, `1764460800142`), so a second import finds them again. Fields are
  HTML: text is escaped. Note guids are a hash of the note type, written form and reading — never the server-local
  entry id — so a second export updates the notes in Anki.
- **Cloze text** (`cloze` cases): the first candidate sentence (as for the CSV) with the first occurrence of the
  written form as `{{c1::…}}`; without one, `{{c1::<written>::<meaning>}}` (`::`, `{{` and `}}` in the hint become
  spaces), or `{{c1::<written>}}` without a meaning. Back Extra: reading, meaning and the sentence's translation.
- **Decks**: one Anki deck per name; a card goes to its first deck by name (Anki has one deck per card), a card
  without a deck to `generalDeck`. Tags: the union of the note's cards' tags. A suspended card is queue −1.
- **Scheduling** (with `scheduling`): a card without a schedule is new (queue 0, due = its position); learning and
  relearning are type 1 and 3, queue 1, due the Unix second; review is type 2, queue 2, due the day number from the
  collection's `crt` (the UTC day of the earliest review due or of the export); `ivl` due minus last review in whole
  days (at least 1), `factor` 2500, `reps` and `lapses` the client's, `data` `{"s": stability, "d": difficulty}` (Anki's
  FSRS memory state). Without `scheduling` every card is new and the revlog is empty.
- **Revlog** (`revlog` cases): the card's counted `review` events (a replaced review, `events/review-replace.json`,
  and reviews at or before the card's reset are left out; practice answers never count; the reviews of a stored
  duplicate with the same `cardKey` count for the card). `id` the review's Unix millisecond (the next free one on a
  tie), `ease` the grade, `type` 0 (learn) for the first review, 2 (relearn) after an Again, else 1; `ivl` the time to
  the next review (the last: to the schedule's due; none: 0), in days (rounded) from one day on and negative seconds
  below; `lastIvl` the previous row's `ivl`; `factor` 0 for learn rows, else 2500; `time` `meta.durationMs`, 0 to
  60,000.

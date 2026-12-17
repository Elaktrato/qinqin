# Typed study rows

Cards, decks, deck settings, daily limits, FSRS parameter sets and the active FSRS set are core data with
fixed shapes (v0.4.0, issue #85). Until v0.3.x they were keyed JSON rows of the plugin data store
(`card:*`, `deck:*`, `deckcfg:*`, `limits:*`, `fsrs:set:*`, `fsrs:active`); migration `038_core_study`
moved every readable row into one table per family, keeping its identity, `version`, stamps and tombstone.
Design: `docs/superpowers/specs/2026-11-16-v040p-core-features-design.md`.

Owner code: `server/internal/study/rows` (shapes, and the keyed-row codec the backup format uses),
`server/internal/study` (store: last-write-wins and reads; the paged pull reads its tables).

Fixtures:

- `rows.json` — valid and invalid wire rows per collection (the strict wire decode).
- `lww.json` — last-write-wins and tombstone cases of a push; `expect` is `applied`, `skipped` or `unchanged` (see `outcomes`).
- `setup.json` — the saved study setup, the keyed row `study-setup` (see Study setup below; web:
  `apps/web/src/lib/features/flashcards/setup/setup.test.ts`; Go: `server/internal/keyed/setup_contract_test.go`, key and scope).
- `canonical.json` — duplicate cards merged at read time: `{cards, reviews}` and the merged `{cards, reviews,
  merged}` (web: `apps/web/src/lib/studycore/canonical.test.ts`).
- `suspend.json` — suspended cards (#302): reading and writing `extra.suspended`, what a planner leaves out, and
  resuming (see Suspended cards below; web: `apps/web/src/lib/studycore/suspend.contract.test.ts`; Go:
  `server/internal/study/rows/suspend_contract_test.go`, the written rows decode strictly and survive the backup codec).
- `sooner.json` — a card brought forward by a sentence dictation: reading and writing `extra.sooner` and the due it
  gives (see Cards brought forward below; web: `apps/web/src/lib/studycore/sooner.contract.test.ts`; Go:
  `server/internal/study/rows/sooner_contract_test.go`, the written rows decode strictly and survive the backup codec).
- `bury.json` — a card buried until tomorrow (#359, "Not today" in the card menu): reading and writing `extra.buried`
  and which cards are buried on a learner day (see Buried cards below; web: `apps/web/src/lib/studycore/bury.contract.test.ts`;
  Go: `server/internal/study/rows/bury_contract_test.go`, the written rows decode strictly and survive the backup codec).
- `card-browser.json` — the card browser (#305): card tags (`extra.tags`), the reset mark (`extra.reset`) and what it
  detaches from a card's history, lapses, the filter query (parse, canonical form, matching, sorting) and the saved
  filters row `card-filters` (see Card browser below; web: `apps/web/src/lib/features/flashcards/browse/*.contract.test.ts`;
  Go: `server/internal/study/rows/browser_contract_test.go`, the written rows decode strictly and survive the backup codec).
- `leeches.json` — leeches (#66): the user-global keyed row `leech-policy`, the leech mark `extra.leech`, when the rule
  acts and what it writes, what counts as a leech, the card browser's Leeches filter (see Leeches below; web:
  `apps/web/src/lib/studycore/leech.contract.test.ts`, `apps/web/src/lib/features/flashcards/browse/leeches.contract.test.ts`;
  Go: `server/internal/study/rows/leech_contract_test.go`, the written rows decode strictly and survive the backup codec;
  the row: `keyed/`, `backup/leech_policy_test.go`, `cmd/qinqin/core_rows_test.go`).
- `practice.json` — practice sessions (#303, review ahead and cram): the `practice` event (parse, write), reviews and
  practice answers read apart, what a practice session plans, EXP and the streak (see Practice sessions below; web:
  `apps/web/src/lib/studycore/practice.contract.test.ts`).
- `focus.json` — focus sessions (#76): the weak characters (the map's strength) and what a focus session plans from them
  or from the leeches (see Focus sessions below; web: `apps/web/src/lib/features/flashcards/session/focus.contract.test.ts`;
  Go: `server/internal/study/rows/focus_contract_test.go`, the fixture's cards are valid card rows).

Web: `apps/web/src/lib/studycore/rows.ts` (strict parse, the study shapes, `sameBody`) and `store.ts` (typed
pull and push; a write is never sent when it would change nothing). The web decodes `rows.json` and
`lww.json`; its test-only mirror of the keyed-row codec (`lib/testing/legacyCodec.ts`) decodes
`backup/study-rows.json`.

## Collections

Every typed row is a workspace row; there is no user-global typed row.

| Collection | Keyed form (backups only) | Identity (per user and workspace) |
| --- | --- | --- |
| `cards` | `card:<id>` | `id` |
| `decks` | `deck:<id>` | `id` |
| `deckSettings` | `deckcfg:<deckId>` | `deckId` |
| `limits` | `limits:workspace` (`deckId: null`) and `limits:deck:<deckId>` | `deckId` (`null` = the workspace row) |
| `fsrsSets` | `fsrs:set:<id>` | `id` |
| `fsrsActive` | `fsrs:active` | one per workspace |

The study's other rows (`goals:workspace`, `known:<entryId>`, `milestone:<id>`, user-global `vacation:<id>`)
are keyed rows (`keyed/`) with their own contracts.

**The keys of the six families are never keyed rows (#198, #199).** The keyed rows store accepts no such key:
`GET`, `PUT` and `DELETE /api/rows/{key}` of one answer 404 `not_found`, and a push item of `rows` with one is
refused alone (`dataRefused`).

## Wire shape

Every key is always present; optional members are `null`; `extra` is always a JSON object. Each row also
carries `workspaceId`, `version`, `updatedAt` (the server write stamp; the pull cursor reads it) and
`deletedAt` (`null` or the tombstone time). Times are RFC 3339 UTC.

```jsonc
// cards
{"workspaceId":7,"id":"c-vocab-1201","kind":"vocab"|"sentence"|"writing"|"tone"|"reverse"|"cloze"|"read",
 "entryId":1201,"written":null|string,"entryKind":null|"character","sentenceId":null|int,
 "skipKinds":[non-vocab kinds, vocab cards only],"deckIds":[string],"createdAt":string,"extra":{},
 "version":3,"updatedAt":"2026-11-12T10:00:00Z","deletedAt":null}
// decks        {"id","name","createdAt","source": null | {"type":"level","packId","level"}
//                | {"type":"frequency","packId","size": int > 0}, "extra", meta}
// deckSettings {"deckId","cardTypes":["reverse"|"cloze"],"newOrder": null | {"by":"added"} | {"by":"frequency"}
//                | {"by":"level","packId"}, "extra", meta}
// limits       {"deckId": null | "<deckId>", "new": null | {"limit": 0..9999 | null}, "reviews": same, "extra", meta}
//                null = not set (deck -> workspace -> default 20/200); {"limit": null} = unlimited
// fsrsSets     {"id","w":[21 numbers],"createdAt","source":"optimized"|"imported","labelled","logLoss",
//                "baselineLogLoss" (number | null), "extra", meta}
// fsrsActive   {"setId": string | null, "changedAt": string | null, "extra", meta}
```

Decode rules (`rows.json`): an unknown top-level member, a missing key, a wrong type, an `extra` that is not
an object, an `entryId`/`sentenceId` that is not an integer in `1..2^53-1`, a `read` card without `sentenceId` (#184), a kind that is
not a kind token, `skipKinds` on a non-vocab card, a known kind outside `skipKinds`' or `cardTypes`' kinds, a duplicate in
`deckIds`, `skipKinds` or `cardTypes`, a source or order outside its variants,
a limit outside `0..9999`, a weight list that is not 21 numbers and an `updatedAt` that is not an RFC 3339 time or is the zero time (`0001-01-01T00:00:00Z`) are invalid. The server checks structure
only: FSRS weight ranges stay a client rule (a set outside the ts-fsrs ranges is unusable = default weights;
the rule and its cases are `scheduler/fsrs.json`).
On push `version` is ignored and may be left out, and `deletedAt` may be left out (= live).
A **foreign kind** (a kind token, `^[a-z][a-z0-9-]{0,31}$`, that is not a known kind: a newer client's) is valid as a
card's `kind` and in `skipKinds` and `cardTypes` (after the known kinds, in the order given); the server keeps it
verbatim and a client skips and protects such a card (`cards/README.md`, "Unknown card kinds"; cases marked
`foreign` decode on the server and are protected, not loaded, by a client).

`extra` holds every member the typed shape does not carry, verbatim (a newer client's member, or a known
member whose stored value the typed shape cannot carry, under its own name). `extra` must not carry a
typed member's name, with one exception: a known member whose stored keyed value the typed shape cannot
carry while that typed member is unset (`null`) - an unusable `source`, an `entryKind` other than
`"character"`, a `sentenceId` that is not an integer in `1..2^53-1`, an unreadable `newOrder`, a limit
outside `0..9999`. The keyed form (backups) writes `extra` first, so a backup carries such a value exactly
as it was stored; a client that sets the typed member replaces it. A member that the keyed form writes from a
typed value always wins: the server drops `extra` members shadowed by a set typed member (`id`, `kind`,
`entryId`, `deckIds`, `createdAt` of a card; `deckId`, `cardTypes`, `updatedAt` of deck settings;
`version` of limits; and every optional member that is not `null`), and a writer must not send them.

Members of `extra` a client reads (written by clients, never by the server): `reading` on a card (#346), a string,
the reading the card is pinned to (the Starter add flow writes it from the set's `reading`); its back shows only that
reading's meanings (`senses/README.md`). Anything else (not a string, empty) is no pin. `suspended` on a card (#302): see
Suspended cards below. `buried` on a card (#359): see Buried cards below.

## Cards brought forward (`sooner.json`)

A word missed in a sentence dictation (`dictation/README.md`) brings the word's cards forward: they are due at once,
without a review and without touching their FSRS state. The state is the client member `extra.sooner` of the card row,
kept verbatim by the server like the rest of `extra`.

```jsonc
"extra": {"sooner": {"at": "2026-12-17T06:00:00Z"}}   // the instant of the dictation
```

- **Read** (`parse`): an object whose `at` is an RFC 3339 date-time; other members are ignored; anything else is none.
- **Write** (`write`): a card with an ask writes the member; a card without one drops a readable member and keeps one
  this version cannot read. Duplicates merged at read time keep the later `at`.
- **Due** (`schedule`): while the card has a valid review and none at or after `at`, and its replayed due is later
  than `at`, its due is `at` (every planner, due count and forecast reads it so; stability, difficulty, state and the
  next intervals stay the replay's). A review at or after `at` ends it; a card without a review stays new.
- A client writes it only where it changes the due (a reviewed, unsuspended card due later than `at`).

## Buried cards (`bury.json`, #359)

"Not today" in the session's card menu buries one card until the learner's next day: it stays a card with its row,
reviews and schedule, but no session, due count or forecast plans it for the rest of that learner day. The state is
the client member `extra.buried` of the card row, written by clients and kept verbatim by the server like the rest of
`extra`.

```jsonc
"extra": {"buried": {"day": "2026-12-05",     // the learner day (docs/contracts/study-day/) it is buried from
                     "until": "2026-12-11"}}  // optional (leech rescue's rest, contract 210): its last day, inclusive
```

- **Read** (`parse`): an object whose `day` is a `YYYY-MM-DD` date that exists; other members are ignored; anything
  else is no bury. `until` counts only as a date that exists and is later than `day`; otherwise the bury is `day`
  alone. A writer keeps the other members of the stored bury. An older client (before contract 210) reads a rest as
  a bury of `day` alone and, when it rewrites the card, drops `until`: the rest then ends after its first day.
- **Write** (`write`): a buried card writes the member; a card without one drops a readable member (Undo) and keeps one
  this version cannot read. Duplicates merged at read time keep the bury that ends latest (`until`, else `day`).
- **Buried** (`buried`): a card is buried while the learner day of `now` is its `day`, or between its `day` and its
  `until` (both included); an earlier or later day buries nothing. The forecast puts a rested card's due on the day
  after its `until` at the earliest. Only the card itself: the word's other cards keep their own state (the sibling rule,
  `cards/burying.json`, adds its own). The web reads both through `buriedNow`.

## Suspended cards (`suspend.json`, #302)

A suspended card stays a card (its row, reviews and schedule are kept) but no session plans it until it is
unsuspended. The state is the client member `extra.suspended` of the card row: written by clients, never by the
server, which stores, ships, backs up and restores it verbatim like the rest of `extra` (an older client echoes it on
every card write, so it never unsuspends a card by moving it).

```jsonc
"extra": {"suspended": {"at": "2026-11-30T10:00:00Z",   // when it was suspended, RFC 3339
                        "reason": "manual" | "leech"}}   // #66 writes "leech"; other strings are kept
```

- **Read** (`parse`): an object whose `at` is an RFC 3339 date-time is a suspension; its `reason` is a non-empty
  string, else `manual`; other members are ignored. Anything else (`true`, a bare time, `{}`, a bad time) is "not
  suspended".
- **Write** (`write`): a suspended card writes the member; a card that is not suspended drops a readable member
  (unsuspending; re-adding a deleted card's id does not bring its old suspension back) and keeps one this version
  cannot read. Unsuspending is an ordinary card write: last write wins on the card row.
- **Planning** (`plan`, `level`): a suspended card is never due, never new and never a companion source (a suspended
  vocab card plans no virtual sentence, writing, tone, reverse or cloze card). A suspended companion card still
  counts as the word's card of its kind, so no virtual card replaces it. A level session leaves a suspended card's
  word or character kind out entirely (no virtual item). The word's other cards keep their own state.
- **Resuming** (`resume`): nothing about the schedule is stored, so unsuspending replays the same reviews: the card
  is due at its old due time (overdue = due now) and its next interval follows FSRS from the last review; it never
  becomes new again.
- **Duplicates** (`canonical.json`): a merged card is suspended when the survivor or any duplicate is; it takes the
  first suspension in survivor order. Suspending writes every stored row of the card key.
- **Counts** (`decks/deck-stats.json`): `suspended` counts the scope's suspended cards; due, new and retention leave
  them out; `words`, `cards`, the word states, `studied`, `mastered` and `reviews30` still count them. Mastery keeps
  their last strength (the map marks a character whose reviewed cards are all suspended).

## Card browser: tags, reset, lapses, the filter query and saved filters (`card-browser.json`, #305)

The card browser (`/flashcards/cards`) lists every card of a workspace. Two more client members of the card row
follow the rules of `extra.suspended`: written by clients, stored, shipped, backed up and restored verbatim by the
server, echoed by every client on its card writes.

```jsonc
"extra": {"tags": ["leech", "verbs"],            // tags: one word each, 1-40 characters, at most 20
          "reset": {"at": "2026-11-30T10:00:00Z"}} // the schedule starts over after this instant
```

- **Tags** (`tags`): read from a list of strings, each NFC and trimmed; an empty one, one with whitespace inside or
  one longer than 40 characters is dropped; a repeat in another case keeps the first spelling; at most 20 are read.
  Adding a tag that is there in any case, or to a card with 20, changes nothing; removing ignores case. A card without
  tags drops a readable list and keeps a value that is not a list. Merged duplicates (`canonical.json`) take the
  union, the survivor's first. #66 tags a leech `leech`.
- **Reset** (`reset`): an object whose `at` is an RFC 3339 time. The card's reviews at or before that instant stop
  counting for the card: its schedule, lapses, last review, burying and mastery start over (the card is new again).
  They stay in the log and keep counting for EXP, streaks, the heatmap and review totals (`history`: `counted` are
  the card's, `detached` belong to no card). Write rules as for a suspension; merged duplicates take the latest reset.
  An older client ignores the member and schedules the card from its whole history.
- **Lapses** (`lapses`): the Again grades of a card's reviews after its first one (after a reset: after the first
  review since the reset). #66 counts leeches with the same rule.
- **The filter query** (`query`): the address of the browser and the stored form of a saved filter, an
  `application/x-www-form-urlencoded` string. Parameters: `q` (text, trimmed), `deck`, `kind`, `state` (each: any of),
  `due=<from>..<to>` (whole learner days from today, either end open, at least one given), `lapses` (an integer of
  at least 1), `leech` (`1`: the leeches, #66, "Leeches" below), `level` (any of, `<scheme name>:<level name>`), `tag` (all of, normalised as above), `sort` (`added`,
  `written`, `reading`, `kind`, `deck`, `due`, `interval`, `lapses`, `last`, `level`, `tags`; default `added`), `dir`
  (`asc`, `desc`; default `desc`). Unknown parameters and values are dropped. The **canonical form** writes the
  parameters in that order, repeats once, decks and levels by code point, kinds and states in their own order (kinds:
  vocab, sentence, writing, tone, reverse, cloze, read; states: new, learning, review, due, suspended, buried), tags by
  their lower case, and leaves defaults out.
- **Matching** (`rows`, `match`): text matches, ignoring case (NFKC, lower case), the written form, any reading's
  value or plain form, or any gloss. States: `suspended` the suspended cards; the others only cards that are not:
  `new` never reviewed, `learning` in a learning step (FSRS state 1 or 3), `review` in review and not due yet, `due`
  due now (`isDueNow`, no card on a vacation day), `buried` buried now (`cards/burying.json`). `due` ranges compare the
  learner day of the card's due time with today (suspended cards included; a new card has none). Results come in the
  sort order.
- **Sorting** (`sort`): `written`, `reading` (the first reading) and `level` (the first level) by code point, `kind`
  in kind order, `deck` by the name of the card's first deck by name, `due`, `interval` (due minus last review),
  `lapses`, `last` (last review) and `added` (created) by value, `tags` by the lower case of the joined tags. A card
  without the value (no schedule, no reading, no level, no tags) comes last in either direction; ties by card id.
- **Saved filters** (`savedFilters`): the workspace keyed row `card-filters` (`keyed/families.json`):
  `{"filters": [{"id", "name", "query"}]}`. Read: an id of 1 to 64 characters `[A-Za-z0-9_-]` and a name (trimmed,
  cut to 60 characters) are required; a repeated id or a name repeated in another case keeps the first; the query is
  read as a filter query and kept in canonical form (not a string: the empty query); at most 30 are read. Clients
  write the whole list.
## Leeches (`leeches.json`, #66)

A leech is a card the learner keeps forgetting. What happens is the learner's choice, for every workspace.

- **The policy** (`policy`): the user-global keyed row `leech-policy` (`keyed/families.json`)
  `{"version": 1, "threshold": 8, "action": "tag"}`. Read: no row, a value that is not an object, or a `version` that
  is not an integer of at least 1 is the default (`threshold` 8, `action` `tag`); a newer version is read leniently. A
  `threshold` that is not an integer from 2 to 99 is 8; an `action` other than `tag`, `suspend` or `off` is `tag` (a
  newer client's action degrades to the default, never to doing nothing). Write: the stored row with `threshold` and
  `action` replaced, every other member kept, `version` 1 unless the stored one is higher.
- **The mark** (`mark`): the client member `extra.leech = {"at": RFC 3339, "lapses": n}` (an integer of at least 1) of
  a card row: the rule acted on the card when it had `n` lapses. It is never shown; it keeps the rule from acting twice
  (across devices too) and from re-tagging a card the learner cleared. Read, write and keep rules as for a suspension
  (a card without a mark drops a readable one and keeps one this version cannot read); merged duplicates
  (`canonical.json`) take the mark with more lapses, on a tie the later `at`.
- **When the rule acts** (`acts`): `lapses` are `card-browser.json`'s (Again grades of review events after the card's
  first review, after a reset only; `practice` events never count, #303). The rule acts when `action` is not `off`,
  `lapses ≥ threshold`, and the card has no mark, or its mark is not later than the card's reset (`at` instants), or
  `lapses ≥ mark.lapses + ceil(threshold / 2)`.
- **Acting** (`apply`): the card gains the tag `leech` (`addTag`: nothing when it has it in any case or holds 20 tags)
  and the mark `{at: now, lapses}`; with `suspend` also a suspension `{at: now, reason: "leech"}` unless it is already
  suspended (a manual suspension stays manual). Clients act at the answer that reaches the threshold and, on a session
  start or when the card browser loads, for every card the rule would act on (answers given offline, a lowered
  threshold). Every stored row of the card's key is written.
- **A leech** (`isLeech`): a card tagged `leech` (any case) or suspended for the reason `leech`. Removing the tag and
  unsuspending ends it; the mark stays.
- **The Leeches filter** (`filter`): the card browser's query parameter `leech=1` (any other value is dropped),
  written after `lapses`; it keeps the leeches.

## Leech rescue

What a leech (see Leeches above) can get instead of more of the same reviews: the session's leech line offers it
(**Rescue it**, online only, until the next grade), and the card browser's card panel shows it on every leech. Web:
`apps/web/src/lib/features/flashcards/rescue/` (rules in `rescue.ts`).

- **A memory hook** (word cards only: not `sentence`, `cloze` or `read`): `POST /api/entries/{id}/mnemonic` writes one
  with the caller's AI provider in the interface language; nothing is stored. Offered only while the learner's AI
  switch (`features/switches.json`, `ai`) is on and `GET /api/ai/status` says a provider can be used. **Keep as my
  note** saves it into the learner's note on the entry (`notes/README.md`), after a note already there, separated by a
  blank line; the note shows on the card's back while the workspace
  shows notes on the answer (`notecfg`).
- **Its characters first** (a word card whose entry lists characters other than the word itself, e.g. the kanji of 食べる): a `vocab` card with `entryKind:
  "character"` for each listed character the workspace has no card of yet (each once, never the word's own entry), in
  the leech's decks. Nothing else changes.
- **A rest** of 3, 7 or 14 learner days: every stored row of the card's key gets `extra.buried = {day: today, until:
  today + days − 1}` (see Buried cards above), and a suspension for the reason `leech` is lifted (the rest replaces
  it; a manual one stays). The card stays a leech.
- **Starting over**: every stored row of the card's key gets `extra.reset = {at: now}` (`card-browser.json`), loses the
  tag `leech` (any case) and a suspension for the reason `leech`. The reset detaches its lapses, so the leech rule's
  mark no longer counts (see Leeches above, "When the rule acts").
- The card browser writes a rest and a fresh start like its other card changes, undoable from its toast. In a session
  the card's showings leave the queue (the card on screen too, when an Again showed it again at once), a changed
  grade does not bring it back, the leech rule leaves it alone for the rest of the session, and Back on the answer that made it a leech no longer takes the leech back.

## Practice sessions (`practice.json`, #303)

Review ahead and cram let a learner practise without changing the schedule. Their answers are study events of their
own type, **`practice`** (`events/README.md`), which no scheduler reads:

```jsonc
{"type": "practice", "payload": {"cardId": "c-vocab-12", "mode": "vocab", "grade": 3,
                                 "session": "ahead" | "cram",   // which kind of practice session
                                 "meta": {…}, "replaces": "<id>"}}   // optional, as on a review
```

- **Read** (`parse`): the review payload rule (`events/review-parse.json`) for `cardId`, `mode`, `grade`, `meta` and
  `replaces`; `session` is `ahead` or `cram`, anything else reads as `cram`. A client that knows only `review`
  events reads none of these (it parses `type: "review"` only), so an older client neither schedules nor rejects them.
- **Write** (`write`): members in the order `cardId, mode, grade, session, meta, replaces`; one event per first
  showing of a card in the session (a re-show after Again records nothing, as in every session). A changed grade
  (Back, #131) is a new `practice` event naming the one it replaces: the replaced-review rule within one type
  (`events/review-replace.json`).
- **Apart from reviews** (`history`): replay, next intervals, daily limits, burying, retention, deck numbers,
  mastery, the optimizer and the "new cards" goal read reviews only; practice answers are a list of their own.
- **What counts them** (`xp`, `streak`): 5 EXP plus the grade bonus per answer (no daily bonus of its own), the
  streak and days active (milestones), and the activity cell `practice` (heatmap, goals, weekly summary;
  `events/activity.json`).
- **Planning** (`plan`): only stored cards that are not suspended (`suspend.json`), of the chosen card types; no
  companions, no new cards created, no daily or session limits; the learner picks a session size (10, 20, 50, 100
  or all).
  - **Review ahead**, N days: reviewed cards due after now and before the start of learner day today + N + 1,
    soonest first (then by id). Cards already due are left out.
  - **Cram**, shuffled with the session seed: the setup's cards (its decks, or the cards whose entry is in its
    level; new cards included); the cards with an Again in the last N learner days (today included; reviews and
    practice answers, replaced ones left out); or a list of card ids (the card browser's selection, #305: decks and
    card types do not narrow it).
- **"Count these as real reviews"** (review ahead only, off by default, not offered on a vacation day): the answers
  are ordinary `review` events, scheduled by FSRS as early reviews; nothing in this section applies to them.

## Focus sessions (`focus.json`, #76)

One tap to practise what needs it most: a session of the **weakest characters** or of the **leeches** (#66). Its
answers are ordinary **`review` events**: FSRS schedules them (an early review when the card is not due yet), the leech
rule, burying, EXP, the streak and the map's strength follow as for any review. No daily or session limits apply; it is
not offered on a vacation day (as "count these as real reviews", #303).

- **Weak characters** (`weak`): every character (a code point of the Unicode script Han) in the written form of a
  reviewed card of the mastery kinds, scored as the map does (`decks/char-mastery.json`: the rounded mean of the cards'
  strength, suspended cards included). Weak are those below the learned edge (80), weakest first; on a tie, the lower
  code point. A character without a reviewed card is not weak (it is new material).
- **What can be planned**: stored cards that are reviewed (have a schedule), not suspended (`suspend.json`), not buried
  now (`cards/burying.json`: a sibling answered on the learner's day), of the chosen card types, from every deck (the
  setup's decks or level do not narrow it). No companions, no new cards.
- **Planning** (`plan`): `weak` walks the weak characters in order and, for each, the plannable cards whose written form
  contains it, weakest card first (lower stability, then card id), taking a card only when **no card of its word
  (entry) is taken yet**; `leeches` takes the plannable cards that are leeches (`leeches.json` `isLeech`), weakest
  first. The session takes the first `size` candidates (10, 20 by default, 50 or 100; leeches also all) and shuffles
  them with the session seed. Suspended leeches are never planned; clients may say how many there are
  (`suspendedLeeches`).

## Last-write-wins and tombstones (`lww.json`)

The keyed-row rule, per row: a push item's edit time is its `updatedAt`, or its `deletedAt` when later,
clamped to the server clock. It wins when the stored edit time (`modified_at`, second precision) is not
after it (a same-second client write wins). An item whose typed members and `extra` equal the stored live
row is `unchanged`, whatever its stamp: nothing is written (`version` included) and it counts
`dataAccepted`, so a retry after a lost answer, or the same edit from two devices, never reads as "the
server holds newer data" (`dataSkipped`). Deleting an absent or deleted row is
skipped; a deletion keeps the row's last data; a newer live write revives a tombstone. Every applied write
bumps `version` and stamps `updatedAt` with the server clock. A pull from the zero cursor ships live rows
only; any other cursor (including `1970-01-01T00:00:00Z`) ships tombstones too.

## The keyed form (backups only)

Until v0.3.x the six families were keyed JSON rows; a personal backup still carries them in that keyed form, in
both directions. The codec (`FromLegacy`, `ToLegacy`) and its fixture are part of
the backup contract: `docs/contracts/backup/README.md` and `backup/study-rows.json`. No route reads or writes
the keyed form any more (the v0.3.x "legacy view" and the legacy pull were removed in #198).

## Duplicate cards (`canonical.json`)

New cards get a deterministic id (`c-<kind>-<entryId>`, `cards/card-ids.json`), so two devices adding the same
card write one row. Older cards (ULID ids) can exist twice; every client merges them **at read time**, before
limits, queues, statistics and goals count anything. Stored rows are never rewritten.

- Duplicates share a `cardKey`: `<kind>:<entryId>`, and for sentence and read cards `<kind>:<entryId>:<sentenceId>`
  (empty after the last colon when there is none). Vocab, writing and tone keys ignore `sentenceId`; two
  sentence cards about different sentences, or one with and one without a `sentenceId`, are different cards.
- Per key the **earliest `createdAt`** survives (compared as instants: `01:00:00+01:00` ties `00:00:00Z`); ties,
  and two unparsable times, go to the **lowest id** (string order). An unparsable `createdAt` loses to every
  real one.
- The survivor keeps its own members and its **position** in the card list; the duplicates drop out. It gains
  every deck of the duplicates (its own decks first, then each duplicate's new decks, duplicates taken in
  survivor order: earliest first); a missing `written`, `entryKind` or `sentenceId` is taken from the first
  duplicate in that order that has one; `skipKinds` become the union of all, as known non-vocab kinds in kind
  order (`sentence, writing, tone, reverse, cloze`).
- Reviews of a duplicate are **re-pointed** to the survivor (`payload.cardId`); the event ids and every other
  member stay. Reviews of other cards are untouched.
- `merged` is the number of cards that dropped out (a card id listed twice counts once as merged).
- The merge is pure and idempotent: merging the result again changes nothing.

Ruling: no Go test and no server implementation — the server never merges cards (it stores rows as written);
adding one would be a second implementation nobody runs — cost: none.

## Study setup (`study-setup`, a keyed row)

The setup the study modal starts (design `docs/superpowers/specs/2026-11-25-study-modal-design.md`): one keyed row
per workspace (`keyed/`), synced, the same on every device. It is not a typed row: the server stores it like any
keyed row and never reads its members.

```jsonc
{"version": 1,
 "decks": "all" | ["general", "<deck id>", ...],   // "all" stays live: a deck created later joins
 "mode": "decks" | "levels", "schemeId": int | null, "levelName": string | null,
 "cardTypes": ["vocab" | "sentence" | "writing" | "tone"],   // the kinds that are neither opt-in nor own
 "unchecked": ["reverse" | "cloze" | "listening" | "read"],   // opt-in and own kinds the learner switched off
 "newLimit": 1..999, "reviewLimit": 1..999,
 "newOrder": "random" | "deck" | {"by": "added"} | {"by": "frequency"} | {"by": "level", "packId": string},
 "typeOrder": "mixed" | "grouped",
 "grammar": false | true}   // #181: run the grammar review round after the cards
```

- **Read** member by member (`parse` cases): a missing or bad member is its default (`defaults`), never the
  whole row. An empty deck list is `"all"`. A kind list with no known kind is `["vocab"]`; a list of opt-in kinds
  only is an empty list. A newer `version` is read leniently.
- **Kinds studied:** `cardTypes` (within the workspace language's `cardKinds`, `languages/profiles.json`), plus
  each opt-in kind a deck in scope switches on (`deckSettings.cardTypes`) that is not in `unchecked`, plus each own
  kind (`read`, #184: Read the sentence cards only the learner makes) that is not in `unchecked`, in deck sessions only.
- **Repair** after the read, with what the reader knows (`repair` cases; `null` = not known yet, left alone): a
  level mode with no scheme or level, or one not installed for the workspace language → decks mode, the deck
  selection kept (`levelGone`); an explicit list with no deck left (`general` always exists) → `"all"`
  (`decksGone`); kinds the language lacks are dropped, and none left → `["vocab"]` (`typesGone`). A reader shows
  the note; the repaired value is used but written back only when the learner changes something.
- **Write** (`write` cases): the stored object with the setup's members replaced; unknown members kept; a stored
  integer `version` ≥ 1 kept, else 1. A client re-reads the row before it writes.
- **Grammar review** (`grammar`, #181): `true` runs the grammar review round (`grammar/README.md`, "Review") after a
  session's cards, also when no card is due; anything but `true` is `false`. A client offers it only while the
  grammar feature is on, and a session runs no round while the feature is off.
- **Not in the row:** a running session (its seed, Study all and the page it was started from) stays in the tab;
  a one-off start from a deck or a level never changes the row.

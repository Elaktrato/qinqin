# Milestones contract: catalogue, reached rule, seen rows, card plan

Issue #94 (weekly milestones, from #81). Design: `docs/superpowers/specs/2026-11-16-v040p-milestones-design.md`.
Every client (web, Android) implements these rules and runs the fixtures in this folder. Fixtures win over code.
Fixture format: see `docs/contracts/README.md`.

Milestones ("1,000 reviews", "a 7-day streak", "HSK 1 complete") are **derived** from the event log and the
schedule replay of one workspace, every time they are shown. Nothing about them is stored as a statistic, and only
the Community families (below, "Community") are counted on the server. The only stored state is the fact "the learner has seen milestone X": one keyed row per
seen milestone. **The summary card stores nothing; the seen rows are the only state** (apart from Home's one "Hide" stamp, below).

Builds on: the learner's day (`study-day/`), review validity and order (`events/review-parse.json`), the `read`
and `journal` payloads (`events/payloads.json`), vacation runs and the streak rule (`scheduler/`), mature
(`decks/`, stability ≥ 21 in review), character mastery and cells over variant glyphs (`decks/char-mastery.json`),
the level deck ids (`decks/system-deck-ids.json`), the weekly summary's replay timelines (`weekly/`).

Owner code (web): `apps/web/src/lib/milestones/` (`catalogue.ts`, `reached.ts`, `reachedMore.ts`, `replayReached.ts`,
`board.ts`, `seen.ts`, `plan.ts`, `milestoneText.ts`, `loadMilestones.ts`, `community.ts`),
`apps/web/src/lib/api/communityMilestones.ts`, `apps/web/src/lib/studycore/readModel.ts` and `apps/web/src/lib/studycore/commands/keyed.ts` (row parse,
`saveSeenMilestones`). Owner code (server): `server/internal/socialmilestones/` and
`server/internal/api/handlers_community_milestones.go` (the Community counts, `GET /api/milestones/community`); the
seen rows are ordinary keyed rows (`keyed/`).

## Fixtures

- `catalogue.json` — families in order with thresholds, unit, required feature, Han-only flag and source, the id
  grammar, English titles (`{n}`, `{level}`; interface-string keys come with item 8), and cases: `id` (build an
  id), `parse` (an id or `null` = unknown to this client), `enabled` (families per feature switches), `order`
  (list order), `title`. Decoded by `apps/web/src/lib/milestones/catalogue.test.ts` and `milestoneText.test.ts`.
- `reached.json` — cases `{name, note, history, now, language, vacation, enabled, reviews, events, cards, decks,
  timelines, chars, levels, expect}`: the zone history, `now`, the vacation runs of the workspace, the feature
  switches (`{flashcards, reader, journal}`), the review events (after the canonical merge), the other events,
  the live cards and the existing deck ids (`general` always exists), each card's replayed schedule after each
  of its reviews (`{ts, state, stability}`, so FSRS parameters do not matter), the character universe (`null` =
  none) and the levels (`{packId, level, unit, entryIds | cells, deckId}`; `cells` = each cell's glyph forms).
  `expect` lists **every** reached id of the enabled families with `reachedAt` (RFC 3339 UTC) and `reachedDay`,
  by `reachedAt`, ties in catalogue order; a missing or an extra id is a failure. Decoded by `reached.test.ts` (log families) and `replayReached.test.ts`
  (replay families).
- `community.json` — the Community families (contract 217, "Community"): each family's server cap and what it
  counts, the answer of `GET /api/milestones/community`, and cases `{days, reached, totals}`. Decoded by
  `community.test.ts`, `server/internal/socialmilestones/contract_test.go` and
  `server/internal/api/contract_community_milestones_test.go`.
- `course.json` — the course families (#225): cases `{name, note, history, now, course, events, expect}`: the part of
  a filled course the rule reads, the workspace's `course` events, and **every** reached course id with `reachedAt` and
  `reachedDay`, ties in catalogue order. Decoded by `courseReached.test.ts`.
- `seen-rows.json` — pulled rows and what is seen (`seen`: id → `{seenAt, reachedDay}`) and listed. Decoded by
  `seen.test.ts`.
- `seen-merge.json` — two devices (`union`), the write plan of a dismiss (`writePlan`), seen = live ∪ pending
  (`seen`), the push answer (`push`), pruning the pending list (`prune`). Decoded by `seen.test.ts`.
- `next-up.json` — cases `{name, note, enabled, totals, expect}`: the log totals (reading in seconds) and the
  enabled families; `expect` lists the next-up items `{id, value, threshold, left}` in order. Decoded by
  `nextUp.test.ts`.
- `achievements.json` — the full list's log families (contract 216): cases as `reached.json` with `enabled` also
  taking `grammar` and `practice`; a top-level `families` names the families it covers, and `expect` lists every
  reached id of those. `reached.json` covers the families before them (`grammar-lessons` and later are not in its
  `expect`). Decoded by `reachedMore.test.ts`.
- `board.json` — the full list (contract 216): cases `{name, note, families, reached, totals, levels, course,
  expect}`. Decoded by `board.test.ts`.
- `show-plan.json` — the card plan (`card`), the history list (`history`) and the week's items (`week`).
  Decoded by `plan.test.ts`.
- `backup/remap.json` — two `row` cases (`milestone:reviews:1000`, `milestone:level-complete:<id>`):
  restored with the workspace remapped, key and data unchanged. Decoded by `server/internal/backup/remap_test.go`;
  `server/internal/backup/milestones_test.go` exports and restores a seen row end to end.

## The catalogue

Families in this fixed order (the order breaks ties in lists):

| Family | Id | Thresholds | Quantity (all over workspace `w`, events with `ts ≤ now`) |
| --- | --- | --- | --- |
| `reviews` | `reviews:<n>` | 100, 500, 1000, 2500, 5000, 10000, 25000, 50000, 100000 | valid reviews (`isValidReview`) of the local log (outbox included), any card, deleted cards included |
| `words-studied` | `words-studied:<n>` | 10, 50, 100, 250, 500, 1000, 2500, 5000, 10000 | distinct entries of live vocab cards in an existing deck with at least one valid review |
| `words-mature` | `words-mature:<n>` | 10, 50, 100, 250, 500, 1000, 2500, 5000 | live vocab cards in an existing deck whose replayed schedule is mature or mastered (`stages/` `matureOrBeyond`) |
| `characters-learned` | `characters-learned:<n>` | 10, 50, 100, 250, 500, 1000, 2000, 3000, 5000 | Han languages only: universe cells learned (`cellStates`, score ≥ `MASTERY_THRESHOLD`) |
| `streak` | `streak:<n>` | 3, 7, 14, 30, 60, 100, 180, 365, 500, 730, 1000 | the vacation-neutral daily streak of reviews, grammar lessons, drill answers and practice answers (`study/practice.json`, #303) (`dailyStreak` rule), any run |
| `days-active` | `days-active:<n>` | 10, 30, 50, 100, 200, 365, 500, 1000 | non-vacation learner dates with a valid review, a counted `read` event (`readSeconds > 0`), a counted `journal` event (string `entryId`), a grammar lesson run, a drill answer (`drills/`) or a practice answer (`study/practice.json`) |
| `reading-hours` | `reading-hours:<n>` | 1, 5, 10, 25, 50, 100, 250, 500, 1000 | `readSeconds` of `read` events summed (the heatmap's clamping: < 30 s is 0, at most 2 h per event); `bookId` is not read |
| `journal-entries` | `journal-entries:<n>` | 1, 10, 25, 50, 100, 250, 365, 500 | distinct **string** `entryId` of `journal` events |
| `level-complete` | `level-complete:<levelDeckId>` | one per level of each installed scheme of the workspace language | every member learned at one instant (below) |
| `course-started` | `course-started:<course>` | one per course | the first finished lesson of the course (#225, below) |
| `course-unit` | `course-unit:<course>:<unit>` | one per unit | the unit done by its own work |
| `course-section` | `course-section:<course>:<section>` | one per section | every unit of the section done |
| `course-script` | `course-script:<course>:<script>` | one per script a unit names | every unit naming the script done |
| `course-characters` | `course-characters:<course>:<n>` | 100, 250, 500, 1000 | the `characters` of done units |
| `course-words` | `course-words:<course>:<n>` | 50, 100, 250, 500, 1000, 1500, 2000, 3000 | met words plus the words of skipped units |
| `course-graduated` | `course-graduated:<course>` | one per course | every unit of the course done |

`<n>` is decimal without sign or leading zeros and must be one of the family's thresholds; `<levelDeckId>` is the
decks contract's `ownedLevelDeckId(packId, level)` (`d-lvl-<slug(packId)>-<fnv1a32(packId NUL level)>`), pinned by
`decks/system-deck-ids.json`. Anything else parses as unknown (`null`).

- Ruling: ids are `<family>:<threshold>` and are never renamed or removed; a later release may only append
  families or thresholds — a seen row is keyed by the id, so a renamed id would show a milestone twice — cost: a
  threshold we regret stays for ever (it can be hidden from lists, never re-used).
- Ruling: the level id reuses the level deck id instead of `packId:levelName` — a stable, server-independent,
  fixture-pinned function that both clients already implement; no free text in a key — cost: the id is opaque in
  the database.
- Ruling: no `reviews:1` / "first review" milestone, but `journal-entries:1` exists — a first review happens in
  the first minute of using the app (a card for it is noise), a first journal entry is a deliberate act — cost:
  none.
- Ruling: a `read` event counts by its seconds alone, also when `bookId` is missing — a restore drops `bookId` when
  the book is not in the backup (`backup/remap.go`, `remap.json` "unknown book removed"), and the heatmap and the
  reading totals still count that time — cost: none (the book is never named by a milestone).
- Ruling: a `journal` event whose `entryId` is not a string (number, missing, empty) counts for nothing, neither
  for `journal-entries` nor for `days-active` — the heatmap's `distinctBy: "entryId"` rule counts text values
  only (`stats/activity.go`), so a numeric id would make "days active" disagree with the heatmap — cost: an old
  client that posted numeric ids gets no milestone for those entries.
- Ruling: families follow the feature switches: with flashcards switched off the review, word, character,
  streak and level families (and, contract 216, `card-kinds`, the listening, speaking, dictation and writing
  reviews and `day-reviews`) are neither computed nor shown; with the reader off `reading-hours` (and `texts-read`,
  `reading-days`); with the journal off `journal-entries`; with grammar off `grammar-lessons`; with practice off
  `drill-answers`; `days-active` always (and it still counts reviews) — a milestone for a
  feature the learner switched off is noise; their seen rows stay untouched — cost: switching a feature back on
  can surface a catch-up card (below).
- Ruling: milestones are computed only when the feature switches are loaded (web: `features.status ===
  'ready'`); before that no card is shown and the history lists only seen rows — a missing state row reads as
  "on", so computing early would flash a card of a switched-off feature — cost: no card while the states are
  unavailable (offline start without a cached answer).
- Ruling (#225): the course families follow the `courses` switch, and name the course in the id (a language may have
  several courses); `<course>` is a pack id, `<unit>`, `<section>` and `<script>` are course ids (`courses/README.md`),
  none of which contains `:` — cost: none.
- Ruling: before contract 216 other activity types formed no families; the full list (below) adds log families for
  grammar lessons, drill and practice answers, card types and the listening, speaking, dictation and writing reviews,
  texts and reading days, weeks, weekends and the time of day. `days-active` keeps its own definition (above) —
  cost: none.

## When is a milestone reached?

At the first event at which its quantity, applied in event order, reaches the threshold.

- Events (reviews, `read`, `journal`) are ordered by instant (`ts`), ties by event id; events with `ts > now`
  (a fast device clock) are ignored. Other event types are never read. For counts (reviews, words studied,
  reading, journal, days active) the quantity only grows.
- For states (mature words, characters learned, level complete) the running value is replayed from each card's
  timeline (its schedule after each of its valid reviews; a card's state changes only at its reviews). All
  points at one instant are applied together, then the thresholds are checked: the running value at instant
  `t` equals a snapshot of every card's last point with `ts ≤ t`. The milestone is reached at the first such
  instant at which the value reaches the threshold.
- `reachedAt` = that event's instant; `reachedDay` = `dayOf(reachedAt)` (the learner's zone history).
- `streak:<n>`: the study dates (learner days with a valid review or a grammar lesson run, #277
  `grammar/runs.json`; vacation dates left out) form runs; a run continues from date `d` to the next study date
  `e` when the nearest non-vacation date before `e` is `d` (`dailyStreak`). The reached day is the date on which a
  run first reached `n` days; `reachedAt` is the first valid review or lesson run of that date.
- `days-active`: a date counts once, when it is not a vacation date and has a valid review, a `read` event with
  `readSeconds > 0`, a `journal` event with a non-empty string `entryId` or a grammar lesson run.
- `reading-hours:<n>`: reached when the running sum of `readSeconds` is at least `n × 3600`.
- Mature: `stages/` `matureOrBeyond` (Mature or Mastered) = review state (2) and stability ≥ 21 days. Scope: live vocab cards with at least one
  existing deck (a card in no existing deck, a reverse card, a deleted card never count).
- Characters: the universe cells of the workspace language (`chars`); a glyph's score is the rounded mean of the
  per-card strength (`decks/char-mastery.json`) over the cards of the mastery kinds (vocab, sentence, writing,
  tone; never reverse or cloze) whose written form contains it and that have a schedule; a cell's score is the
  maximum over its glyph and its variant forms; learned = score ≥ 80. All live cards count, as on the character
  map (no deck scope).

- Ruling: "ever reached" (historical maximum), not "currently true" — a word level completed in March and one
  word lapsed in April was still completed; the history must not flicker — cost: a milestone can show while the
  decks view currently shows 499 mature words.
- Ruling: the scopes are today's live cards and decks (as the weekly summary and the decks view); a deleted
  card's contribution vanishes from the derivation — one definition of "word" everywhere — cost: deleting cards
  can un-reach an **unseen** milestone (it is simply not shown); a seen one keeps its stored row and date.
- Ruling: reviews count every valid review (deleted cards included), unlike the word families — a review happened
  whatever became of its card, as on the heatmap — cost: none.
- Ruling: days active leaves vacation dates out, like the week's "Days active" — one meaning across the app;
  vacation is neutral — cost: reviews done on vacation do not move the milestone.

## What counts as "learned" for a level?

Every member, at the same instant.

- Character scheme (`unit: "character"`): every cell of the level's section is learned — the levels' "L of N
  learned" (`levelMastery`: `buildSections`, `cellStates`, variants included) reaches N with N > 0.
- Word scheme (any other unit): every member entry (`levelItems`) has a live vocab card in an existing deck whose
  schedule is mature — the level deck's word states all "Mature". A level with no members is never complete.

- Ruling: complete means learned, not studied — reviewing every word once is a weekend of clicking; the level
  views already define and show "learned" / "Mature", so the milestone agrees with what the learner sees — cost:
  large word levels (HSK 6) complete rarely; a "studied every word" tier can be appended later as a new family.
- Ruling: manual known marks (`known:*`) never count — milestones celebrate study; a learner could otherwise mark
  a level known in one click — cost: a learner who knew the words before qinqin does not get the level.
- Ruling: the level members are today's (installed pack, current members); a pack update that adds members can
  make an unseen completion disappear — cost: as the weekly "today's cards" ruling; a seen one stays in history.

## Course milestones (#225, `course.json`)

Derived from the workspace's `course` events of its course (the one the roadmap shows: the device's pick, else the
first installed course of the language by id) over the filled course, with the derivation's replay
(`courses/README.md`, "Derivation"): events of the course in `(instant, id)` order, `ts ≤ now`; after each event the
families are checked and a milestone is reached at the first event after which it holds.

- `course-started`: the first `lesson-finished` (any lesson, a unit the course no longer has too).
- `course-unit`: the unit becomes done by its **own** work: its own passed `unit-test` (early or not), or, for a unit
  without a test, a `lesson-finished` of it that finishes its lessons. A unit done by a skip (a later early unit test,
  a section exam, a placement) reaches none.
- `course-section`, `course-script`, `course-graduated`: every unit of the section, every unit that names the script
  in `scripts`, every unit of the course is done (skips included), whatever the event.
- `course-characters`: the sum of `characters` over done units. `course-words`: the met words (`lesson-finished`
  `words`) plus the words of skipped units, distinct keys (what the roadmap shows as reached, design §7).
- Home and Stats → Week compute them while `courses` is on and the workspace has course events; a client that holds
  no copy of the course (it could not read it) computes none. Titles name the course's own words (the course title,
  the unit or section title, the script's interface name); an id whose course or part this client cannot name is left
  out of the history.

- Ruling: a unit needs its own work, the others count skips — a placement into a later section is not twenty units
  learnt, but its sections, characters and words are reached (the design counts skipped words as known for word
  counts) — cost: a placement shows one summary card with several course milestones.

## The seen rows

Row: keyed row (`keyed/`), workspace `w`, key `milestone:<id>`, data
`{version: 1, id: "<id>", seenAt: RFC 3339, reachedDay: "YYYY-MM-DD", ...unknown kept}`.

- **Seen is decided by the key alone**: a live row `milestone:<id>` means seen, whatever its data (another
  version, a mismatching `id`, a missing `reachedDay`); data is only read for the history date (`seenAt` a
  non-empty string, `reachedDay` a real date, else `null`). A tombstone (`deletedAt` set) is not seen.
- A dismiss writes the rows of every covered milestone whose key is not already live (`writePlan`), never a
  tombstone, never a rewrite of a live row. No client deletes a `milestone:` row. A key the pull showed as a
  tombstone is written with that tombstone's newest stamp (`knownAt`, as for known marks) and stamped after it,
  so last-write-wins does not skip it.
- Rows of ids this client does not know (a newer catalogue) are kept and counted as seen but not listed.

- Ruling: one row per milestone, not one row holding a set — two devices writing different keys never conflict
  under the existing LWW (overview "Sync model"), so the union is the storage itself; writing the same key twice
  only changes `seenAt`; no read-merge-write, no server merge rule, nothing new for Android's sync engine — cost:
  up to ~80 small rows per workspace instead of one (negligible for pull pages and backups).
- Ruling: a keyed row, not a typed core table — the study keeps the rows that
  have a contract and a fixture (`goals:workspace`, `known:*`, `vacation:*`) keyed; a typed table would need a
  migration, a pull collection, a push array and a round-order change for a write-once flag — cost: the server
  does not validate the shape (as for goals).
- Ruling: **seen is decided by the key alone**; a row is never rewritten once live and never deleted by any client
  — the only way to "unsee" is a tombstone, which no client writes — cost: a corrupt row cannot be repaired from
  the UI (it still means "seen", the safe side).
- Ruling: `reachedDay` is a snapshot taken when the milestone is marked seen and the history shows it — the
  history stays stable when cards are deleted or packs change — cost: a day derived from a since-changed log can
  be stale.
- Ruling: rows of ids this client does not know are kept and counted as seen but not listed — a client cannot
  title them — cost: the history differs between an old and a new client.
- Ruling: milestones are per workspace, stored per user — every milestone belongs to one workspace (its reviews,
  cards, levels, reading and journal events) and its seen rows are workspace rows, deleted with the workspace and
  remapped by the backup — cost: a learner with two workspaces sees "1,000 reviews" twice and never a combined
  total.

## Sync, offline and "never unsee"

- Rows travel as ordinary keyed rows: push `rows` items (`POST /api/sync/push`), pull v2 `rows`
  pages (`tombstones=1`: a tombstone arrives and reads as "not seen"). Last write wins per key by `updatedAt`:
  a second device pushing the same key later is accepted (the later writer wins, only `seenAt` changes); the
  server skips a push (`dataSkipped`) only when it holds a newer row for the key — a tombstone the client had not
  pulled, or a client clock behind the server's.
- The web sends every row of one dismiss in one push. Every row accepted: done, the ids leave the pending list.
  `dataSkipped` or `dataRefused` > 0, or a failed request (offline, 5xx): the ids stay pending (still seen
  here) and leave only once their row is live in a pull; the next flush tries again.
- Pending list (web): `localStorage` key `qinqin:milestones-pending:<userId>:<workspaceId>`, every access in
  `try/catch`. Seen = live rows ∪ pending. The list is flushed on the next load (at most once per 30 s) and on
  `online`; an id leaves it once its row is live in a pull. Android's local database plays this role.

- Ruling: the push sends every row in one chunk (the catalogue plus the level ids stay far below the 256 KiB item
  and body limits); only a fully accepted push drops the pending ids, a skipped, refused or failed one keeps them
  until a pull shows the row live — a skip means the server holds a newer row for the key (a tombstone this
  client had not pulled), which the next flush overwrites with the tombstone's stamp — cost: a refused row is
  retried at every flush (at most every 30 s while the page is open).
- Ruling: a local pending list instead of an outbox — keyed rows have no outbox, the seen flag is idempotent and
  harmless to lose (the worst case is the card shown once more on that device) — cost: in a private window that
  blocks storage an offline dismiss is forgotten on reload.
- Ruling: "shown once" is per account eventually, not instantly — a second device that loads before the first
  device's push arrives may show the same card; whoever dismisses second writes the same key again, which is
  accepted (the later writer wins) and still means seen — cost: the same milestone can be shown once per device in
  a race.

## What is shown

`unseen` = reached milestones of enabled families whose id is not seen, newest first (`reachedAt` descending,
ties in catalogue order: family order, then the higher threshold first, level ids by id).

- `none`: nothing unseen — no card.
- `recent`: at most three unseen, each with `reachedDay ≥ today − 6` — one card naming each with its day.
- `summary`: otherwise (a first run with history, a long offline stretch, a newly added catalogue entry, a
  feature switched back on) — one card "You have reached 14 milestones" naming the three newest and "and 11
  more", linking to the history.
- **A dismiss marks every milestone the card covered** (all unseen at render time, `ids`), never only the named
  ones. Following the card's link marks them too. Nothing else marks.
- **Hide on Home is remembered for the person, in every workspace** (owner request 2026-12-08): besides the seen
  rows, Hide stamps `milestonesHiddenAt` in the user-global row `home-prompts` (`settings/home-prompts.json`,
  `card`). Home's card is then built only from the unseen milestones reached **after** that stamp, so it returns
  only for a newer milestone, and another workspace's older unseen ones stay off Home (they are still "New" in
  its history, and following the history link is the way to them).
- Home computes the log families (every `source: log` family, the full list's included) and the course families;
  Stats → Week and Progress → Milestones compute every family (they already have the replay and the character universe).
- History (Progress → Milestones, `/stats/milestones`, #363; `/stats/week#milestones` leads there): every seen milestone (stored `reachedDay`, else the derived day, else
  `seenAt`'s learner day, else left out) plus every unseen reached one (derived day, marked "New"), newest day
  first, then catalogue order; unknown ids left out. The week's summary lists the history items whose day lies
  in the shown week.

- Ruling (backfill): an existing user's first load shows one `summary` card, not silence and not twenty cards —
  the learner discovers the feature and their record in one glance and one dismiss — cost: every existing user
  sees one card per workspace once.
- Ruling: one card at a time, never a toast — a toast that disappears by itself fails WCAG 2.2.1 for slow readers
  and cannot be "seen" reliably — cost: an ignored card stays on top of home.
- Ruling: replay families (mature, characters, levels) are detected on Stats → Week only — home must not add the
  character universe and a second replay to every load — cost: a "500 mature words" card first appears on Stats →
  Week, not on home.

## Next up (#363, `next-up.json`)

The Milestones page lists, under the history's count, up to three milestones the learner is closest to.

- The totals are the log pass's running values at `now` (the quantities of the table above, the same pass that
  finds the reached log milestones): valid reviews, words studied, days active, reading **seconds**, journal
  entries, and the **current** streak: the run of the last study date when that date is today, or the nearest
  non-vacation date before today (yesterday, or earlier across vacation dates); else 0.
- For each enabled family of `reviews`, `words-studied`, `streak`, `days-active`, `reading-hours`,
  `journal-entries` (catalogue order) with a total above 0: the first threshold above the total (reading:
  `n × 3600` seconds). A family with no threshold left is skipped. `share` = total / threshold, `left` = threshold
  − total, both in the family's measure.
- Sorted by share descending, ties in catalogue order; at most three.

- Ruling: only the log families are "next up" — the replay families (mature words, characters, levels) and the course
  families need the schedule replay or the course, and a level has no running count — cost: "500 mature words" is
  never shown as close.
- Ruling: a family with nothing yet is not next up — "0 of 100 reviews" is no milestone a learner is close to —
  cost: a new learner sees no list until the first study.

## The full list (contract 216, `achievements.json`, `board.json`)

Progress → Milestones lists every milestone of the workspace's enabled families, reached or not, so the learner
sees what there is to earn. It is derived like the rest; nothing new is stored.

### The full list's families

Appended after `course-graduated` (catalogue order), all `source: log`, all `<family>:<n>` ids:

| Family | Thresholds | Requires | Quantity (workspace `w`, items with `ts ≤ now`, the log pass's order) |
| --- | --- | --- | --- |
| `grammar-lessons` | 1, 10, 25, 50, 100, 250 | `grammar` | distinct `point` of grammar runs with `mode: "lesson"` (`grammar/runs.json`) |
| `drill-answers` | 50, 250, 1000, 2500, 5000, 10000 | `practice` | readable drill answers (`drills/`) plus practice answers (`study/practice.json`) |
| `card-kinds` | 2, 4, 6, 8 | `flashcards` | distinct `mode` of valid reviews that is a card kind (`vocab` … `speaking`) |
| `listening-reviews` | 25, 100, 500, 1000, 5000 | `flashcards` | valid reviews with `mode: "listening"` |
| `speaking-reviews` | 25, 100, 500, 1000, 5000 | `flashcards` | valid reviews with `mode: "speaking"` |
| `dictation-reviews` | 25, 100, 500, 1000, 5000 | `flashcards` | valid reviews with `mode: "dictation"` |
| `writing-reviews` | 25, 100, 500, 1000, 5000 | `flashcards`, Han only | valid reviews with `mode: "writing"` |
| `texts-read` | 1, 5, 10, 25, 50, 100 | `reader` | distinct positive integer `bookId` of counted `read` events (`readSeconds > 0`) |
| `reading-days` | 7, 30, 100, 365 | `reader` | learner dates with a counted `read` event (vacation dates included) |
| `perfect-weeks` | 1, 4, 12, 26, 52 | none | Monday–Sunday weeks in which every non-vacation date is a `days-active` date |
| `weekend-warrior` | 4, 12, 26, 52 | none | weekends (Saturday and the Sunday after it) with both dates `days-active` dates |
| `day-reviews` | 100, 300, 500, 1000 | `flashcards` | the most valid reviews on one learner date (vacation dates included) |
| `early-bird` | 1, 10, 30 | none | dates with a study item from 05:00 to before 07:00 |
| `night-owl` | 1, 10, 30 | none | nights with a study item from 23:00 to before 03:00; a night is the date of its evening (00:00–03:00 counts for the date before) |
| `comeback` | 1 | none | `days-active` dates with at least 7 non-vacation dates since the previous one |

- A **study item** is a valid review, a grammar run, a drill answer, a practice answer or a `course` event (the
  streak's items). The time of day is the instant minus `dayStart` of its learner date (`study-day/`), so a
  zone change or a clock change on that date shifts it by its offset.
- A milestone is reached at the item at which the quantity reaches the threshold: the review that makes the
  25th listening review, the first item of the date that completes the week (its last missing non-vacation date),
  the item of the Sunday or Saturday that makes the weekend whole, the first study item of a date in the window,
  the first item of the date after the gap.
- Ruling: `writing-reviews` is Han only and `card-kinds` stops at 8 — writing cards exist for Chinese and Japanese
  only, and a language without tone and writing cards offers 8 kinds — cost: Chinese, with 10 kinds, has no tier for
  all of them.
- The switches `grammar` and `practice` count like the others (a missing state row reads as "on").

- Ruling: weeks, weekends and comebacks use `days-active` dates, not study dates — reading or writing a journal
  entry on a day is being there — cost: a week of reading alone is a perfect week.
- Ruling: early bird and night owl count study items only — a `read` event's instant is when the reading was
  saved, not when it started — cost: reading at night is no night owl.
- Ruling: `comeback:1` has one tier — returning is worth one badge, not a count to chase — cost: none.
- Ruling: a review's `mode` is its kind as it was answered; a later change of the card does not move it — cost:
  none.

### The list

- One **row** per enabled family (one per installed level for `level-complete`; the course families only when this device
  holds the workspace's course: Progress → Milestones reads it also before the first course event), with its **tiers** lowest first: the thresholds, a level its one id, `course-unit`,
  `course-section`, `course-script` the course's units, sections and scripts in course order, `course-started` and
  `course-graduated` one id. A family with no tier (no scripts, a level of size 0) has no row.
- A tier is **reached** when its id is in the history (seen or derived, "ever reached", above); its day is the
  history's day.
- The row's **value** is the running value at `now` in the family's measure: the log totals ("Next up", plus the
  table above), the replay's mature words and learned characters (null without the character universe), a level's
  members learned (the level rule's count, at most its size), the course's characters and words; else null.
- **next** is the first tier not reached; **share** is value / next's threshold (0–1) when both are known, else
  reached tiers / all tiers; 1 when every tier is reached.
- **Areas** in order: study (reviews, streak, days active, perfect weeks, grammar lessons, drill answers), words
  (studied, mature, characters), skills (card types, listening, speaking, dictation, writing), reading (reading
  hours, texts, reading days, journal entries), badges (biggest day, weekends, early bird, night owl, comeback),
  levels, course (started, units, sections, scripts, characters, words, graduated). Empty areas are left out.
- The list counts reached tiers of all tiers. A row opens a sheet naming how the family is earned and every tier
  with its day, or its progress ("312 of 500") while locked.

- Ruling: the full list is computed on Progress → Milestones only (`board: true` of the load, with the week's replay
  inputs), never on Home or Stats → Week — cost: none.
- A family the load could not compute (the replay offline) keeps its row: reached tiers from the history, value
  null.
- Ruling: a locked course unit that was done by a skip stays locked (the unit rule above) — cost: a placement
  leaves the skipped units locked in the list.

## Community (contract 217, `community.json`)

Five more families, appended after `comeback`, all `source: social`, `requires: social`, unit `count`, `<family>:<n>`
ids. `requires: social` is the session's `social` permission (#319, `group-permissions/keys.json`), not a feature
switch; `enabledFamilies` takes it as `social` (off when not given). They count the person's own rows of the social
features, so they are account-wide: every workspace shows the same values.

| Family | Thresholds | Counts (the learner day of each unit) |
| --- | --- | --- |
| `friends-made` | 1, 3, 5, 10, 25 | each friend, at the friendship's start |
| `claps-received` | 1, 10, 50, 100, 250, 500 | each clap by someone else on the person's activity feed items (#335: shared milestones and decks) |
| `deck-importers` | 1, 5, 10, 25, 50, 100 | each other person, at their first import of any deck the person shared (#336) |
| `challenges-joined` | 1, 5, 10, 25 | each group challenge the person is in, at joining (#334; leaving drops it) |
| `challenges-completed` | 1, 3, 5, 10, 25, 50 | each challenge that ended before the person's today with their target met, on its end date |

- `GET /api/milestones/community` (gated by `social`, 403 when denied; never cached by the service worker) answers
  `{days}`: per family the person's learner days (YYYY-MM-DD) of its units, oldest first, at most the family's highest
  tier. Days, never instants: the person learns how many claps or importers there were and on which day, not when
  exactly someone else acted.
- Tier n is reached on the n-th day (`at` is that day's start); the family's value is the number of days. A unit that
  goes away is no longer counted: a friendship ended, a challenge left, and also a challenge (with the person's
  target in it) deleted by its creator or a group admin, or gone with its group, its creator's account or the
  workspace whose target it held; a clap taken back. A clap on an item that is later gone (a deck deleted or
  unshared) still counts; importers of a deleted deck do not. A tier reached before can then be reached again later, on another day.
- Only the full list (`board: true`) reads them, so Home and the Week tab never wait on the network. Offline or on
  an error the rows stay in the list with an unknown value.
- They are account-wide, but seen rows are a workspace's: so they are **never on a card** and get no seen row; the
  full list shows them, reached or not, in every workspace.

## Backup and restore

Keyed rows are exported generically (`rows/NNNNNN.jsonl`, one `{workspaceId|null, key, data,
version, updatedAt, modifiedAt|null}` per line) and restored with their workspace remapped; a milestone id holds
no entry, card or workspace id, so key and data are restored unchanged. Tombstones are not exported.

## Android

Reads and writes `milestone:*` keyed rows (`rows`; never through a typed collection),
implements the catalogue, the reached rule (fixtures give timelines as schedules), the seen rule (key alone, never
delete, write only absent keys, stamp a write over a tombstone after it, keep an id pending until its row is live)
and the card plan. Its local database replaces the
pending list. It reads the level members from the `levels.<packId>` data packages (`packages/README.md`); the
`packId` there is the one `ownedLevelDeckId` hashes. It reads `rows` from pull v2.

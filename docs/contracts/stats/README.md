# Stats contract: the summary numbers, reviews per day, the review forecast and Progress

Issue #105 (Stats in the lighter look), in-app only. Rule source:
`docs/superpowers/specs/2026-11-16-visual-rework-design.md` §9 "Stats"; every number is a reuse of a rule
defined elsewhere: the learner's day (`docs/contracts/study-day/`), the streak (`docs/contracts/scheduler/`),
the known-word predicate (`docs/contracts/frequency/`, `known.json`), the decks page's overall 30-day figure
(`docs/contracts/decks/`) and the study-time amount (`docs/contracts/goals/`). Every client (web, Android)
implements the same numbers and runs `summary-numbers.json`. Fixture format: see `docs/contracts/README.md`.
The server is unchanged: no Go decoder reads this folder.

The numbers are **never stored**: no row, no row key, no cached statistic. They are derived from the event
log and the live rows every time Progress is shown.

## The four summary numbers

| Number | Definition |
| --- | --- |
| Streak | `dailyStreak(reviews, now, day, vacation, grammarRuns).current` — the same number the flashcards widget shows (`docs/contracts/scheduler/`, streak rules: consecutive learner days with a review or a grammar lesson run (#277), vacation days neutral, the current run counts back from today or from yesterday while today has none) |
| Words known | the number of entries `known` by the one known predicate (`docs/contracts/frequency/`, `known.json`): its entry ids are the live manual `known:<entryId>` marks plus the entries whose live **vocab** card has a schedule whose card score is at least 52 (`KNOWN_THRESHOLD`, the score of a Mature word: 21 days of stability) |
| Recall, last 30 days | the decks page's **overall** figure (`docs/contracts/decks/`): `deckNumbers({deckId: null})` gives `retention` and `retentionBase`; the share is `null` below `RETENTION_MIN_REVIEWS` (10 eligible reviews), and `retentionBase` says how many reviews it was computed from |
| Studied this month | the sum of `studySeconds` (`docs/contracts/goals/`, the `flashcards:studyTime` metric) over the learner days from the first day of the **calendar month of `today`** through `today` |

The window of the review statistics is the **30 learner days ending today**: `today − 29 … today` inclusive,
made of civil dates (`addDays`), never of 30 × 24 hours. A review belongs to a day by `day.of(ts)`.

Rulings (copied from the implementation plan, because they define the numbers):

- Ruling: "words known" = entries `known` by the one known predicate (a live known mark or a live vocab card
  at the mastery threshold), not the decks page's "Mastered" (cards only) — the reader and the starter decks
  use the same predicate, so the number matches what the reader underlines — cost: it can be higher than
  "Mastered" on the decks page.
- Ruling: "studied this month" = study time (`studySeconds`: cards and finished course lessons, the `flashcards:studyTime` goal metric
  and the weekly "Study time" row) over the learner days of the current calendar month; reading time stays in
  its own widget — one definition of "studied" across goal, week and Stats — cost: a learner who only reads
  sees 0 here (the reading widget sits below).
- Ruling: recall = the decks page's overall 30-day figure, and the decks page's label changes to "Recall,
  last 30 days" — design §10 renames the number; one number keeps one name — cost: a wiki line and a value
  change in the catalogue.

## Reviews per day (the chart)

The chart draws the last 30 learner days. A day's count is the number of **valid reviews** of the shown
workspace whose `dayOf(ts)` is that date (the review-log rule of `docs/contracts/scheduler/`: a parseable
`ts`, a non-empty `cardId`, a grade 1–4). Every review counts once, including the first review of a card;
reviews of a card that has since been deleted stay in the chart, because they happened. The series is always
30 entries, zero-filled, oldest first, and today is flagged (the client names it "today"). A review older
than the window is not in the series but may still be in the month's study time or the streak.

## The review forecast (`forecast.json`)

Issue #304. How many reviews come up on each **learner day** of the next 7, 30 or 90 days (today included), so a
heavy week is visible in advance. Derived from the same schedule the sessions use (each card's FSRS schedule replayed
from its reviews on the study clock, `scheduler/`), never stored. Scope: the cards a due count of the scope
considers (`decks/`, `cards/`): the workspace (every existing deck) or one deck, the kinds a session over that scope
studies, reverse and cloze cards only where a deck of the scope switches them on, kinds a word skips left out.

1. **Suspended cards** (`study/suspend.json`) are left out: never due, never new.
2. A reviewed card counts on the learner day of its due instant, `dayOf(due)` by the zone history (`study-day/`).
   A day before today is **today** (the card is also counted in `overdue`); an unparseable due is due now. A card
   **buried** today (a sibling answered today, `cards/burying.json`) whose day is today counts on tomorrow. A card
   **resting** (a leech rescue's rest: `study/bury.json` `until`, the case's `restUntil`) through today or later
   counts on the day after its last day at the earliest and is not counted in `overdue`.
3. **Vacation**: a date of the workspace's vacation runs as known today (`scheduler/` "Vacation days"; an
   open-ended period ends today) holds nothing; a card whose day falls on one moves to the next date that is not.
   Due instants come from the study clock and so never fall inside a run; only cards overdue from before a run, and
   every card while today is a vacation date, move.
4. The card's **series** is its stage now (`stages/`, `wordStage`): `learning` (state learning or relearning),
   `young` (review, stability < 21 days), `mature` (review, stability >= 21 days: Mature and Mastered together).
5. **New cards**: the never-reviewed cards in the session's new order (`createdAt`, then id). Each day that is not a
   vacation date admits, from the cards earlier days left, what `admit()` (`scheduler/` "Limits") lets through with
   no session cap: every existing deck of the card needs new-card allowance, each admission uses one slot of each.
   Today starts from what today already used (`newDone` per deck), later days from nothing. Companions and level
   items that do not exist as cards yet are not counted.
6. Reviews are **not capped** by the daily review limit (the forecast shows what falls due), and nothing is simulated
   beyond the schedule: a review on a forecast day does not add its next review.

Fixture cases: `{name, note, now, zone, days, decks, limits, newDone, vacation, buried, cards, expect}`. `cards`
give `{id, deckIds, createdAt, suspended?, restUntil?, schedule}` with `schedule` `{due, state, stability}` or null (never
reviewed), so the rule does not depend on FSRS parameters; `decks` are the existing decks besides `general`; `limits`
the limit rows (`scheduler/limits-rows.json`: an absent field falls back, null is unlimited); `vacation` the merged
runs. `expect` is `{overdue, vacation, days}`: `vacation` the vacation dates inside the horizon, `days` only the
dates with something on them as `{learning, young, mature, new}` (every other date is all zero). A web test
(`lib/stats/forecast.sessions.test.ts`) also checks a deck with real reviews against the session's own counts:
the reviews up to each day equal what a due count at the last instant of that day finds, and each day's new cards
what the daily limits admit then.

Progress → Forecast (requires flashcards; "The forecast view" below) draws the days as stacked bars with a table
as the text alternative; the Home widget (`review-forecast`, only when added in the widget editor) shows this week
(today and the next six days).

## A workspace only

The client passes the history of one workspace. The functions also drop events whose `workspaceId` is not
the given workspace, so a caller that hands the whole local log cannot mix two workspaces. Reviews of other
workspaces are never counted in any of the four numbers or the series.

## When flashcards are off

The summary numbers and the reviews line read flashcards data, so with the feature switched off Progress →
Overview leaves the reviews line, recall by card type and known words over time out (no reviews can be made; historical counts are not shown) and the Forecast view
is not offered; the donut, the time of reading this week and the month stay.

## The overview (#363)

Progress → Overview (the v0.11.0 redesign) shows these parts; the widget grid of v0.10.0 and its default arrangement
(`statsOrder`) are retired: the widgets stay on Home, chosen in the widget editor.

- **The donut** counts the character map's set (`settings/mastery-map.json`: the grading, its study levels, the
  characters outside it only while included) by stage (`stages/`, `charStage` of each character's mastery). Its
  number is the characters at **Mature or better** (`isMatureOrBeyond`: Mature and Mastered), "of" the set's size;
  the map's head says the same two numbers, so the donut and the map always agree. Beside it: the streak, words known
  and recall of "The four summary numbers" (studied this month is not shown: the time is in the next two parts).
- **Reviews** is the 30-day series of "Reviews per day" as a line; its **average** is the series' sum over all 30
  days (days without reviews count), rounded.
- **Recall by card type** (with flashcards on) is the overall recall of "The four summary numbers" split by the
  card's kind: the same scope (live cards in an existing deck), window (the 30 learner days ending today) and eligible
  reviews (not a card's first review, not of a suspended card; graded Hard or better is kept). A kind is listed in
  `CARD_KINDS` order when it has at least one eligible review; its share is null below `RETENTION_MIN_REVIEWS` (10),
  and the count it is computed from is shown either way. Web: `recallByKind` (`decks/deckStats.ts`).
- **Known words over time** (with flashcards on) is one point a week for the last 12 weeks, this week included,
  oldest first: the size of the known predicate's set ("Words known") at the end of the week. A past week ends at the
  start of the next Monday's learner day; this week's point is now, so it equals "Words known". At a point, a live
  vocab card's schedule is the one replayed from its valid reviews before the point (`scheduleAt` of its timeline,
  `docs/contracts/weekly/`), so a word counts from the review that made it known and stops counting when a lapse
  drops it below the threshold; a live mark counts from its row's `createdAt` (a mark without a readable one counts
  at every point; every live mark counts now). Deleted cards and removed marks are not counted at any point. The
  heading says the gain from the start of the oldest week (its Monday's learner day) to now (never below 0). Web: `lib/stats/knownOverTime.ts`.
- **Time this week** is the study time of the learner days from this week's Monday through today, by area: flashcards
  (`studySeconds`, `goals/` amounts) and reading (the `read` activity cells' seconds, this workspace). The other
  areas count items, not time, and are not in it. An area with no time is left out.
- **The month** is the current calendar month, Monday first. A day with a daily goal (`goals/`, the goal in effect
  that day) is drawn by its share of the goal (`fraction`) and is done when met; a day without one by its activity
  level (`levelFor` of its points: a quarter a level) and is done when it has any. A vacation day is neither. The line
  says the done days of the days so far that are not vacation ("22 of 27 days").

## The forecast view (#363)

Progress → Forecast draws the review forecast (above) with:

- **The numbers:** today (everything today holds), the average of the days of the range that are not vacation
  (rounded) and the busiest day (the first of equals; none when nothing is due).
- **Minutes:** a count becomes minutes with the learner's mean answer time over the last 30 days (each answer capped
  at a minute, as the goal's study time), rounded and at least one; with fewer than 10 timed reviews no minutes are
  shown.
- **By area:** what falls due by the end of the range's last learner day: flashcards (the range's total), grammar
  points and drill items (their replayed schedules, `grammar/`, `drills/`; overdue ones count). Grammar and drills
  only when something is due.
- **New cards a day (the what-if, `what-if.json`):** the choices 5, 10, 20, 30 and the workspace's own positive
  limit (chosen first; 10 without one). A choice re-runs the forecast with the workspace allowing that many new cards
  a day and no deck overriding it; nothing is stored. The projection: reviews settle at the recent reviews a study day
  plus `REVIEWS_PER_NEW_WORD` (5, `studyplan/`) for each new card a day above the recent new cards a study day (the
  14 learner days before today, vacation days not counted); the waiting (never reviewed) cards of the scope are all
  started after `ceil(waiting / perDay)` study days; with a study plan target (`studyplan/`), its words left take
  `ceil(left / perDay)` of its study days left: on track (with the days to spare) or behind (with
  `ceil(left / daysLeft)` a day, the pace that would make it). A plan whose date has passed has no line.
- **The exam:** a study plan target whose date falls in the range is marked on its day.

## Your year (`year.json`)

Progress → Your year counts one calendar year (Jan 1 to Dec 31, or to today while it runs) of one workspace; nothing
is stored. Web: `lib/stats/year/` (`yearReview.ts`, `yearSeries.ts`, `yearHabits.ts`, `knownInYear.ts`).

- **The days.** Every learner day of the year through the last counted one. A day's reviews are the workspace's valid
  reviews (`scheduler/`); new cards and study seconds are the goal amounts (`goals/`: the first valid review of a card
  ever, capped answer time plus finished course lessons); reading seconds are the `read` events' clamped seconds
  (`readingTime`, `events/`); points are the activity cells of the workspace (`activity-api.json`), null for every
  day when the cells could not be read. Items of other workspaces, invalid reviews and items outside the year in the
  learner's day rule (`study-day/`) are left out.
- **Active days** have a valid review, a practice answer, a grammar lesson run, a drill answer, a course step, tracked
  reading (a `read` event worth more than 0 s) or more than 0 points. The **first** active day starts the charts.
  **Began this year**: there is an active day and no study item or reading before Jan 1; a client that reads the
  activity cells also needs the 366 days before Jan 1 to hold no points (and when it cannot read them, says nothing).
  The oldest year offered is the earliest of the study items, the reading and those earlier points.
- **Hours**: each study item and read event adds one to the hour of the learner's day it starts in (its instant minus
  the start of its learner day, `dayStart`). A **morning** learner has at least half of at least 10 moments from 04:00
  to before 12:00, an **evening** learner from 18:00 to before 04:00, anyone else studies all day.
- **The streak** is the longest run (`streakRuns`, vacation days neutral) of the year's dates with a study item (not
  reading or points, as the app's streak), with its first and last date; the first of equal runs.
- **Grades** count valid reviews by grade; **kinds** by the payload's mode (most first, then by name); **recall by
  month** is `(reviews − Again) / reviews` for each month with at least 10 reviews.
- **Hardest words** group the year's valid reviews by their card's entry (cards no longer present are left out): the
  Again count and the reviews, entries with at least one Again, most Again first, then most reviews, then the lower
  entry id; at most 10. The word is the first non-empty `written` snapshot of the entry's cards.
- **Books**: reading seconds per book id (`bookIdOf`, null without one), most first, at most 5. **Mix**: points per
  activity type, most first, then by name.
- **Records**: the day with the most reviews; the day, the week (Monday's date, `weekly/` weeks) and the month with
  the most time (study and reading seconds). A record needs a value above 0; the first of equal values wins. A week is
  shown by its counted days (never before Jan 1 or after the last counted date).
- **Series**: a measure (`time` = study + reading seconds, `reviews`, `newCards`, `reading`, `points`) summed by day,
  week or month, from the bucket of the first active day to the last counted day; a bucket never starts before Jan 1.
  Without a pick the grain is days for a span (first active day to last day) of up to 45 days, weeks up to 180,
  months beyond. The **weekday** average divides each weekday's sum by the number of such dates in the span. The
  **calendar** shades a day 0 with nothing, else `ceil(4 × value / best day's value)` (1–4).
- **Words known** is one point a week from the week of the first active day, as "Known words over time" (above), at
  the end of each week's last counted date; a running year's last point is now. The gain is from the start of the
  first week (never before Jan 1).

## Fixtures

`activity-api.json` (#419): the answer of `GET /api/stats/activity` (the cells the heatmap and these numbers read):
`from`, `to`, `timeZone`, `sources` (`{type, feature, unit}`) and `cells` (`{day, workspace, type, points, raw}`). Go:
`server/internal/api/contract_dictionary_test.go` (a live server); web: `lib/api/stats.contract.test.ts`.

`what-if.json`: cases `{name, perDay, rates, waiting, plan, expect}` (web: `lib/stats/whatIf.contract.test.ts`).

`year.json`: cases `{name, note, year, now, zone, workspace, cards, reviews, grammar, reads, cells, vacation, expect}`;
`cells` null is offline, a review's `workspace` overrides the case's; `expect.hours` lists the hours with a count and
`expect.series` the views of one measure (web: `lib/stats/year/yearReview.contract.test.ts`).

`summary-numbers.json`: cases
`{name, note, now, zone, history?, cards, reviews, marks, vacation, schedules?, expect}`.

- `zone` is the learner's zone (`studyDay` with one zone change at `null`); `history`, when present, is the
  full zone-change history (`{zone, from}`, `from` null for the first) and wins over `zone`. `now` is an
  RFC 3339 instant. The fixture's `now` and zone define `today`; a case may state it in its note.
- There is no configurable day start: a learner day begins at local midnight. The plan's "review at 03:30 with
  day start 04:00" case is therefore the zone boundary (03:30 on 18 November in Asia/Shanghai is 19:30 UTC on
  17 November); `zone` and `history` are the only day rules.
- The boundary cases pin the first day of the 30-day window (`today − 29`; the day before is outside) and a
  month that started in one zone and continued in another (the month window is by learner day, not by zone).
- `cards` are the live cards (a deleted card is absent), `reviews` the local review log events
  `{id, cardId, ts, grade, mode?, durationMs?}` of the shown workspace, `marks` the live `known:<entryId>`
  entry ids, `vacation` the merged vacation runs (`{start, end}`) of the workspace.
- `schedules` gives a card's derived schedule explicitly (`{state, stability, difficulty, due}`), so a case
  that depends on the known threshold does not depend on FSRS parameters; a card without an entry has no
  schedule (never reviewed).
- `expect` is `{streak, wordsKnown, recall: {share, base}, studiedSeconds, reviewsPerDay}`;
  `reviewsPerDay` lists only the non-empty days as `[day, count]` (the client always pads to 30).

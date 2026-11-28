# Study plan: the exam target, what counts as progress, the pace (#226)

A learner sets a **target** for a workspace: a level of an installed level list and a date ("HSK 4 by 2027-06-30").
Every client works out the same **plan** from it: how many new words a day, grammar points and course units a week,
the expected reviews a day, the recent pace, the projected date and whether the learner is on track. Plan and rulings:
`docs/superpowers/plans/2026-11-28-226-study-plan.md`. Only the target is stored; the plan is derived from the study
rows and the event log every time, like the other stats. The server is unchanged apart from the keyed family: no Go test
decodes these files beyond `keyed/families.json`.

Web: `apps/web/src/lib/studyplan/` (`row.ts`, `progress.ts`, `pace.ts`; the loader `load.ts`).

| Fixture | Rule | Decoded by |
| --- | --- | --- |
| `row.json` | `studyplan/row`: the keyed row `study-plan`, its parse and the edit plan | web: `lib/studyplan/row.test.ts` |
| `progress.json` | `studyplan/progress`: the target's items, which are covered and when, the course units and grammar points up to the target's level, the reviews by day | web: `lib/studyplan/progress.test.ts` |
| `pace.json` | `studyplan/pace`: the amounts a day and a week, the recent pace, the projected date, the status, the expected reviews, the week line | web: `lib/studyplan/pace.test.ts` |

## The row (`row.json`)

A keyed row (`keyed/`), **workspace-scoped**, key `study-plan`:

```json
{ "version": 1, "scheme": "hsk-words", "level": 4, "date": "2027-06-30", "setOn": "2026-11-28" }
```

- `scheme`: the level list's **pack id** (`^[A-Za-z0-9._-]{1,128}$`), `level`: the level's **`ord`** in it (a whole
  number ≥ 0), as the mastery map's grading stores them (`settings/mastery-map.json`): never database ids, so the row
  means the same on another server and after a restore (nothing to remap: `backup/`).
- `date`: the target date, a learner day (`YYYY-MM-DD`). `setOn`: the learner day the scheme and level were set.
- **Parse:** not an object or no integer `version`: unreadable (`null`); `version` above 1: `"newer"` (shown as "set by
  a newer version", never edited or removed); `version` 1 with any member invalid: unreadable (`null`; the study's
  unreadable-row report, never overwritten, `sync/` #167). Unknown members are kept and written back.
- **Edit** on the learner's `today`: a target `{scheme, level, date}` or `null` (remove).
  - A newer row: `{error: "newer"}`; an unreadable one: `{error: "unreadable"}` (both for a removal too).
  - Remove: `{delete: true}` (a tombstone) when a target is stored, else nothing.
  - An invalid edit: `{error: "invalid"}`; a date before `today`: `{error: "date-before-today"}` (a stored date may
    pass; it stays until the learner changes it).
  - The same scheme, level and date: nothing. The same scheme and level with another date: `setOn` kept. Otherwise
    `setOn` is `today`. The row written is the stored one's members with the four set and `version: 1`.

The target's level is **unavailable** when the workspace's language has no installed list with that pack id, or the
list has no level with that `ord` (`progress` answers `null`): the client says so and offers to change it.

## What counts as progress (`progress.json`)

Input: the list's levels `[{ord, entries}]` (each level's items as level sessions keep them, `levels/`: words of a
word list, characters of a character list), the target `ord`, the workspace's live cards, its reviews, its known
marks, its course (or none), the course units done and the workspace's grammar runs; `dayOf` the learner's day
(`study-day/`) and `today`.

- **Position:** the target's 1-based rank among the list's levels by `ord`. No level with the target's `ord`: `null`.
- **Items:** every entry of the levels up to and including the target (by `ord`), each once ("HSK 4" is HSK 1–4).
- **Covered:** an item is covered when one of its **live vocab** cards has a **valid review** (a non-empty `cardId`,
  `grade` 1–4, a parseable `ts`: `scheduler/`), or the learner **marked it known** (`known:<entryId>`, `reader/`). It is
  covered from the learner day of its first valid review on a live vocab card; a marked item without such a review has
  no day (it counts as covered, never as a day's progress). Other card kinds (writing, cloze …) do not cover an item.
- **Course units:** the units of the course's sections whose `level` is `null` (a start section) or at most the
  target's position (the course's levels and the list share positions: HSK 1 is 1, ≈ N5 is 1; `courses/`). A unit is
  covered when the course derivation (`courses/` "Derivation") calls it **done**; its day is `today` when it is done
  now but not by the events before the start of today (`dayStart(today)`), else none.
- **Grammar points:** the distinct `grammar` of those units in course order. A point is covered when it is
  **learned** (its first `lesson` run with `total > 0` and `100 · score ≥ 80 · total`, in time order: `grammar/`
  "Learned"; a review run never learns a point), with the learned run's day; or when one of its units is done, with
  that unit's day (none when a unit holding it was done before today). Without a course: no units and no grammar
  (`null`).
- **Reviews:** every valid review given, by learner day (the load the learner already carries).

Output: `{position, words, grammar, units, reviews}`; each kind `{total, remaining, byDay}` (`byDay`: covered items
by learner day, only days with at least one, in date order).

## The pace (`pace.json`)

Input: `today`, the target `date`, the workspace's vacation runs (`scheduler/` "Vacation days", planned ones included),
and the `progress` counts.

- **Study days:** days that are not vacation days. **Days left:** the study days from `today` to `date`, both
  included, at least 1; 0 once `date` is before `today`.
- **What is left** of a kind is counted at the start of today: `left = remaining + byDay[today]`, so the day's
  amounts do not shrink while the learner works through them.
- **Amounts:** `perDay = ceil(left / daysLeft)`, `perWeek = ceil(7 · left / daysLeft)` for words, grammar and units;
  both `null` once the date has passed. Clients show words a day, grammar points and units a week.
- **Recent pace:** the words started (`words.byDay`) on the 14 learner days before today, over the study days among
  them (a word started on a vacation day still counts); `null` when none of the 14 is a study day. Output to one decimal
  (`round(10 · pace) / 10`, half up); the projection uses the exact pace.
- **Projected date:** `today` when no word is left now (`words.remaining` 0). Else, with a recent pace above 0, the
  `ceil(remaining · studyDaysInWindow / started)`-th study day after today; `null` when that is more than 3660 days
  ahead, or without a recent pace.
- **Status,** in this order: `reached` (no word left now), `passed` (`date` before `today`), `unknown` (no recent pace,
  or 0: "study a few days"), `behind` (no projected date), `ahead` (projected at least 7 days before `date`),
  `on-track` (projected on or before `date`), else `behind`. Only the words decide; grammar and units are paced.
- **Expected reviews a day:** `round(recentReviews + 5 · max(0, words.perDay − exactRecentPace))`, where
  `recentReviews` is the reviews of the 14 days over their study days (0 without one) and a missing pace is 0; with
  the date passed the reviews alone. Each new word a day above the recent pace adds about five reviews a day.
- **Heavy:** `words.perDay` above 25 or the expected reviews above 300 (`perDay` null: never).
- **Week line:** this week (`from` its Monday, Monday to Sunday): `planned = words.perDay × the week's study days`
  (null once the date has passed), `done` = the words started from Monday to today.

## Adjusting the daily goal and the new-card limit

The plan suggests; it never changes a setting by itself. A client may offer, each after the learner confirms:

- the daily goal `flashcards:new` with target `words.perDay` (`goals/` edit, from today), when the flashcards feature is
  on, `perDay` is at least 1 and the goal in effect differs;
- the workspace's daily new-card limit raised to `words.perDay` (`scheduler/` limits), when its effective workspace limit
  is a number below it.

What is set stays the learner's: it does not follow the plan afterwards.

## Android

Read the `study-plan` row with the other workspace keyed rows (`rows`), implement the three rules over the local
study rows, the event log and the held course, and offer the same two adjustments. Store nothing but the row.

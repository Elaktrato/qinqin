# Goals contract: the daily goal, its amounts, day status and goal streak

Issue #67 (daily goals). Rule source: `docs/superpowers/specs/2026-11-16-v030s-daily-goals-design.md`; the
learner's day is `docs/contracts/study-day/`, vacation runs are `docs/contracts/scheduler/`. Every client
(web, Android) implements these rules and runs the fixtures in this folder. Fixtures win over code
(`goal-rows.json`, `goal-others.json`, `goal-amounts.json`, `goal-days.json`, `goal-streak.json`, `flower-stages.json`). Fixture
format: see `docs/contracts/README.md`. The server never reads the row (a keyed row, stored verbatim); its one Go
test (`server/internal/backup/goals_test.go`) carries a row of `goal-others.json` through backup and restore.

Progress is **never stored**: nothing writes amounts or statuses; they are derived from the event log every
time.

## Storage row (a keyed row, `keyed/`)

`goals:workspace`, **workspace-scoped** (written with `?workspace=<id>`, never user-global):

```json
{ "version": 1, "showStreak": true,
  "history": [ { "from": "2026-11-16", "metric": "activity:review", "target": 50 },
               { "from": "2026-12-01", "metric": "activity:read", "target": 20 },
               { "from": "2027-01-10", "metric": null, "target": null } ] }
```

Parsing (`goal-rows.json`, `op: "parse"`):

- Not an object, or `version` not an integer: no row (`null`). An integer `version` above 1: `"newer"` — no
  goal is shown and a client must not overwrite the row. `version` 1 is read as below.
- `showStreak`: a boolean, else `true`.
- `history`: an array, else `[]`. Each entry is an object with `from` (a real `YYYY-MM-DD` date), and either
  `metric: null, target: null` (no goal from that date) or a valid metric with a valid target. An invalid
  entry is left out of the parsed history (and kept for writing, see below); the others are sorted by `from` (stable); of entries with the same `from` the later
  array position wins.
- Unknown top-level keys and unknown entry keys are kept verbatim and written back unchanged.
- An entry this client does not understand (an unknown metric of a newer client, a bad date or target) is
  left out of the parsed history, so it never decides a day's goal, but it is **written back verbatim** after
  the understood entries, in its original order (`goal-rows.json`, "written back verbatim").
- Ruling: an entry whose `from` is after the writer's `today` is kept (a device whose clock or zone is ahead
  wrote it); it takes effect on its date and an edit today is placed before it — dropping it would erase
  another device's edit — cost: a device far ahead can schedule a change the others only see later.

Metrics and targets (integers, in display units):

| Metric | Amount of a learner day | Target |
| --- | --- | --- |
| `activity:<type>` (type 1..64 characters) | the activity cell's `raw` of that workspace, type and day (`GET /api/stats/activity?workspace=`): a count, or clamped seconds for `unit: "seconds"` sources | 1..9999 when parsing; Settings offers 1..9999 for count sources and 1..1440 minutes for seconds sources |
| `flashcards:new` | cards whose first valid review (after the canonical merge) is on the day | 1..9999 |
| `flashcards:studyTime` | sum over the day's valid reviews of `min(meta.durationMs, 60000)` ms; absent or invalid (`< 0`, not a finite number) adds 0; plus, per `course` event `lesson-finished` on the day, the time since the latest `lesson-started` of the same course, unit and lesson after that lesson's previous finish, at most 1 800 000 ms (a finish without such a start adds 0; unit tests, section exams and placements add 0) | 1..1440 minutes |

A valid review has a parseable `ts`, a non-empty `cardId` and `grade` 1..4 (as in `scheduler/`). New cards
count card ids in the review log, not current deck members.

The goal of day `D` is the last entry with `from <= D`; before the first entry, or under a null entry, `D`
has no goal.

Edits (`goal-rows.json`, `op: "edit"`, `expect: null` = nothing is written) on the learner's `today`:

- A goal or `null` (remove): when it equals the goal in effect on `today` (same metric and target, or both
  none), nothing is written. Otherwise an entry with `from == today` is replaced (its unknown keys kept),
  else a new entry `{from: today, metric, target}` is added. If the replaced entry would then equal the goal
  in effect on `today - 1`, it is removed instead (editing back and forth on one day leaves no trace).
- `{showStreak}`: nothing is written when the value is unchanged (`true` for no row); otherwise the field is
  set (a new row `{version: 1, showStreak, history: []}` when there was none).
- A new row is `{version: 1, showStreak: true, history: [...]}`. At most 400 understood entries are written: the oldest
  are dropped (entries kept verbatim come on top).
- A `"newer"` row is never edited.

## Other goals (`goal-others.json`, #162)

A workspace has up to **5 goals** on a day: the **primary goal** (`history` above, unchanged) and other goals in
the member `others`. Owner decision (2026-11-19, option C; 2026-11-27): the primary goal alone drives the ring,
the goal streak, the heatmap flower and the weekly summary's goal line; other goals show their progress (Home's
list, Stats → Week) and keep their own history. The row stays `version: 1`, so a client that knows only the
primary keeps working and writes `others` back verbatim (an unknown top-level key, see above).

```json
{ "version": 1, "showStreak": true,
  "history": [ { "from": "2026-11-16", "metric": "activity:review", "target": 50 } ],
  "others": [ { "id": "k3q9xa", "history": [ { "from": "2026-11-30", "metric": "activity:read", "target": 20 } ] } ] }
```

Reading (`op: "goals"`: the goals in effect on `day`; `op: "parse"`):

- `others` is kept **as written** by parsing (never normalised). Not an array: no other goals (kept verbatim
  until a goal is added, which replaces it).
- A **slot** is an object with `id` (a string of 1..64 characters, not `"primary"`) and `history` (an array,
  else `[]`). A slot that is not an object, lacks a valid id, or repeats an earlier slot's id is not read and
  is written back verbatim in its place. Unknown slot keys are kept.
- A slot's `history` is read exactly like the primary's (entries, sorting, unknown entries left out and kept);
  the goal of the slot on day `D` is its last entry with `from <= D`.
- The **goals of day `D`**: `{id: "primary", metric, target}` when the primary has a goal on `D`, then
  `{id, metric, target}` of each slot with a goal on `D`, in array order. Reading never cuts the list at 5 (a
  row written elsewhere may hold more).

Edits (`op: "edit"`; `expect` a row, `null` = nothing is written, or `{error}`); each changes one history with
the primary's same-day rules (a `today` entry is replaced, and removed when it would equal the goal of the day
before); the other histories and every unreadable slot stay as they are, in place:

| Edit | Result |
| --- | --- |
| `{add: {metric, target}, id}` | `duplicate` when a goal of today counts the same metric; `full` with 5 goals today; without a primary goal today it sets the primary (the id is unused); else a slot `{id, history: [{from: today, metric, target}]}` is appended (`others` created). The id must be a valid slot id no entry of `others` carries (a client error otherwise) |
| `{set: {metric, target}, id}` | `id` `"primary"`: the primary edit above (`duplicate`; `full` when there is no primary today and 5 goals). A slot: `unknown` unless it has a goal today; `duplicate` when another goal of today counts the metric |
| `{remove: id}` | a slot with a goal today gets `{from: today, metric: null, target: null}` (`unknown` otherwise); a slot whose understood history ends up empty and holds no unknown entries is dropped (added and removed on one day). `"primary"`: without other goals today the primary removal; with others, **the first other goal of today is promoted** (the primary takes its goal, the slot gets null, both from today) |
| `{makePrimary: id}` | a slot with a goal today (`unknown` otherwise) swaps with the primary from today: the primary takes the slot's goal, the slot the primary's (null when there was none) |

- At most 100 understood entries per slot (the oldest dropped) and at most **20 slots**: when an `add` makes 21,
  the retired slots (no goal today and no goal from a later date) go first, the one with the oldest last entry
  first.
- `op: "v1edit"`: an edit of the primary alone (`planGoalEdit` above) keeps `others` verbatim.
- Ruling: a duplicate metric is refused only by these edits; the primary edit above (the study plan's "make this
  my daily goal") does not check it, and a row with duplicates reads fine — two targets for one count add
  nothing — cost if wrong: one more check in the primary edit.
- Ruling: "make primary" swaps from today and the goal streak follows the primary, whatever it counted on each
  day — cost if wrong: a learner who swaps keeps a streak earned on the other metric.

**Day status of another goal:** `goalDay` (below) on the slot's history, so the same statuses (`none`,
`vacation`, `met`, `open`, `missed`, unavailable). Other goals have **no streak and no flower**. Stats → Week
counts each other goal's `met` and `missed` days of the week (the skipped days left out), as the primary's line.

## Amounts (`goal-amounts.json`)

`op: "flashcards"`: the reviews of one workspace (`zone` is the learner's single zone, or `zones` the whole
zone history `[{zone, from}]` of `study-day/`) to
`{"<day>": {newCards, studySeconds}}` by the learner day of each review's `ts`; `studySeconds` is the capped
milliseconds / 1000, not rounded. A day appears when it has at least one valid review. Order of the input does
not matter (each card's reviews are sorted by `ts`, then `id`).

`op: "activity"`: activity cells to `{"<day>": {"<type>": raw}}` of the given `workspace`; cells of other
workspaces are ignored.

## Day status (`goal-days.json`)

For workspace `w`, learner day `D`, `today` (`units` gives each activity source's unit; a type missing there
is not in the route's `sources`):

| Status | When |
| --- | --- |
| `none` | no goal on `D` (before the first entry, null entry), or the goal's activity type is not a current source (`unavailable: true`) |
| `vacation` | `D` is a vacation date of `w` (`vacationRuns`), whatever was done |
| `met` | the amount reaches the target: `amount >= target` for counts, `seconds >= target * 60` for seconds and study time |
| `open` | `D == today` and not met |
| `missed` | `D < today` and not met |

Checked in this order (vacation before the amount). Days after `today` are not evaluated (an error).
`amount` is in display units: a count, or whole minutes (floor of seconds / 60); it is 0 for `none`. On a
vacation day `amount` still reports what was done. `metric` and `target` are the goal in effect (null for no
goal; kept for an unavailable goal). The fixture's `days` gives the amounts per day (`activity`, `newCards`,
`studySeconds`); a day not listed has none.

## Goal streak (`goal-streak.json`)

Consecutive `met` days ending today, or ending yesterday while today is `open`. Vacation days are skipped
(neither extend nor break); `none` and `missed` break. `todayMet` is true when today is `met` or `vacation`.
The walk never goes before `windowStart` (normally `today - 365`, the activity route's 366-day cap); when it
passes `windowStart` without a break and the run is not empty, `capped` is true and the run shows as
"`current`+ days" (at least that many; with vacation days in the window `current` is below 366). Today `none`
gives `current: 0`.

## Flower stage (`flower-stages.json`)

Each heatmap day of a workspace with a goal row has a **flower stage** (design §9 "Home"), from its day status
above:

| Stage | When |
| --- | --- |
| none (`null`) | status `none`, or an unavailable goal: no flower, the tile is tinted by amount only |
| `resting` | `vacation` (checked before the amount, whatever was done) |
| `bloom` | `met` |
| `soil` | `open` or `missed` with nothing done (fraction 0) |
| `sprout` | fraction above 0 and below 1/3 |
| `bud` | fraction at least 1/3 and below 2/3 |
| `opening` | fraction at least 2/3, not met |

The fraction is the raw amount over the target (`fraction` of the day status: seconds over `target * 60` for
seconds and study time, so 30 seconds of a 10-minute goal is a `sprout` although its whole minutes are 0).
The stage is **derived, never stored**. Clients draw it as the owner's lotus (#107; the web's `ui/LotusMark`: the pad
alone, a small closed flower, a bud, opening, in bloom, and the moon for `resting`) and always name it in **text**
(the tile's tooltip and its accessible name, e.g. "21 of 50 — Bud"). A tile too small for a drawing keeps the
activity tint.
The fixture's `day` is a goal-days output (with its `fraction`), `expect` the stage.

## Android and other clients

Read `goals:workspace` with the `limits:*` rows (one pull of `rows` and `limits`, rows of the current workspace only;
a tombstone is absent). Amounts for `activity:*` come from `GET /api/stats/activity?from=&to=&workspace=`
(the server buckets cells by the learner's day); `flashcards:*` from the local review log by the learner's day
(`dayOf` of `study-day/`, never the study clock), so reviews still in the outbox count for those. Request the activity window only when a goal in effect inside it has an `activity:*` metric; when
that request fails, `flashcards:*` days are still evaluated and `activity:*` days are unavailable (the web shows
its error line, not "no longer counted"). Vacation runs
as in `scheduler/`. Use the same day status and streak rules; never store progress.

Other goals (#162): a client that shows only the primary goal is correct as long as it writes `others` back
verbatim (it must not drop the member on an edit of the primary). A client that shows them runs `goal-others.json`;
the activity window is also needed when another goal of today has an `activity:*` metric (other goals have no
streak, so only today is needed for them on Home).

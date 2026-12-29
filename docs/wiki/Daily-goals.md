# Daily goals

A daily goal is a target per study day for a workspace, for example "50 flashcard reviews" or "20 minutes of reading". qinqin shows how far today is, says when the goal is reached, and counts how many days in a row you reached it. Progress is worked out from what you did; it is never stored or typed in.

## What can be a goal

Goals live on **Progress → Goals** (`/stats/goals`); Settings → Daily study → **Daily goals** links there. **Set a daily goal** (or **Add a goal**) opens a sheet: under **Count** pick what the goal counts, under **A day** how many (with **Less** and **More**), and **Save**.

| Choice | Counts | Target |
|---|---|---|
| Flashcard reviews | every review you grade, learning steps included (the same count as the heatmap) | 1 to 9999 |
| New cards | cards reviewed for the first time that day | 1 to 9999 |
| Study time (cards and course lessons) | the time spent answering cards, at most 60 seconds per card, so an open tab does not count as study, plus the time of each finished course lesson from its start, at most 30 minutes a lesson | 1 to 1440 minutes |
| Reading, Journal entries, Grammar lessons, Course lessons, drill answers and other activity | whatever the activity statistics count for that source (reading in minutes, journal entries as a count, grammar lessons finished, each lesson once a day; course lessons, unit tests and section exams, each once a day) | 1 to 9999, or 1 to 1440 minutes |

A workspace can have up to five goals at a time, each counting something different ("Another goal already counts this; choose something else"). One of them is the **main goal**: it alone drives the ring, the goal streak, the heatmap flower and the weekly summary's goal line. The other goals show their own progress under **Also today** and keep their own history, but have no streak and no flower. Tapping a goal opens the sheet again: **Make main goal** swaps it with the main goal from today, and **Remove goal** ends it (removing the main goal makes the next goal the main one). If your new-card goal is above the workspace's daily new-card limit, Settings says so ("Your daily new-card limit is 20; raise it to reach this goal"); nothing is changed for you.

## Which day counts

Every day here is your learner's day in your time zone (see [Settings tour](Settings-tour)), not a UTC date: a review at 23:30 in Tokyo counts for that Tokyo date on every device.

A change to the goal applies from today, for the whole of today. Earlier days keep the goal they had, so raising the target never turns yesterday's reached goal into a missed one. Changing the goal several times on one day keeps only the last change.

## Reached, open and missed

- **Goal reached**, with a check mark, once the amount reaches the target.
- Today is open until then; a past day that did not reach the target is missed.
- A vacation day ([Decks, limits and vacation](Flashcards-decks-limits-vacation)) pauses the goal: "On vacation — goal paused", whatever you did that day.
- If the goal counts an activity that is no longer a source of the statistics, it says "This goal's activity is no longer counted" and those days count as no goal. That happens when a server update stops counting an activity type; switching a feature off in your own Settings does not do it (its activity still counts).

## Goal streak

The goal streak counts the days in a row on which you reached the main goal, ending today, or yesterday while today is still open. Vacation days neither extend nor break it; a missed day or a day without a goal breaks it. It looks back one year at most; a streak that reaches that far shows a plus, for example "Goal streak: 340+ days" (vacation days in the year are not counted). Turn **Show goal streak** off in the main goal's sheet to hide it; your review streak is not affected.

## Where it shows

- **Progress → Goals**: the main goal's ring with today's progress ("32 of 50"), **Change the main goal**, the last seven days as small rings with how many days the goal was met and the goal streak, the other goals of today under **Also today**, a **Plan a break** link to Settings → Time off, and the [study plan](Study-plan)'s exam target (**Set an exam target** or **Open your plan**).
- **Home**: the date line under the four weeks says today's progress ("32 of 50 flashcard reviews today", "Goal reached: …"), and today's ring is the lotus. The **Daily goals** widget (a progress ring, the goal streak and **More goals** for the others; without a goal **Set a daily goal**) is no longer in the default layout; add it with **Edit home page** (see [Finding your way](Finding-your-way#editing-the-home-page)). A layout you arranged yourself keeps it.
- **Weekly summary**: "Daily goal met on 4 of 6 days" for the main goal ([Weekly summary](Weekly-summary)); vacation days and days without a goal are left out, and today counts once it is reached.
- **Your week** (Progress → Overview → **Time this week**, `/stats/week`): the met and missed days of the week for the main goal and for each other goal.
- **Flashcards widget**: a small ring ("32/50") and the goal streak next to the review streak. Without a goal the widget looks as before.
- **Study plan**: with an exam target, the [study plan](Study-plan) offers its new words a day as the main goal (**Make N new cards a day my daily goal**, after asking); it never changes a goal by itself.
- **Activity heatmap**: in this workspace each day's tooltip names the main goal's progress and flower stage, for example "21 of 50 — Bud" (Nothing yet, Sprout, Bud, Opening, In bloom, Resting on vacation days). The stage is text only until the flower drawings exist ([Stats and the heatmap](Stats-and-heatmap)).

The ring is read out by screen readers with its numbers ("Goal reached: 62 of 50 flashcard reviews today"); the words are on screen too, so nothing depends on colour, and it does not animate when your system asks for reduced motion.

## Offline

New cards and study time count reviews waiting in this device's offline outbox at once. Reviews, reading and other activity are counted by the server, so a review recorded offline counts there once it has been sent ([Install and offline](Install-and-offline)). A goal on new cards or study time works fully offline; a goal on reviews, reading or other activity shows "Could not load" with **Try again** until the server can be reached.

## For client implementers

The goals are the workspace keyed row `goals:workspace` (the main goal in `history`, the others in `others`) ([Core data API](Core-data-api)), with a history of target changes. Rules and fixtures: `docs/contracts/goals/` (see [API overview](API-Overview)).

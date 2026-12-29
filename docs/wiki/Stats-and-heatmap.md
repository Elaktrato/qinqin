# Progress (Stats) and the activity heatmap

**Progress** is a place in the bottom bar on a phone and in the top bar on a wide screen (`/stats`). Its views are underline tabs filling the width: **Overview**, **Characters** (Chinese and Japanese workspaces), **Forecast** (while flashcards are on) and **Goals** (your [daily goals](Daily-goals)). Progress is the Stats feature: you can switch it off for yourself in [Settings → Parts of the app](Settings-tour#parts-of-the-app), which hides these pages and their widgets and deletes nothing (Goals stays reachable, as a page of its own).

- **Overview** (`/stats`) shows six parts:
  - **The characters donut**: the characters of the map's set (the grading and the levels you chose on the Characters view) by stage, with the number at **Mature or better** in the middle ("412 of 900"); it opens the map. Beside it the **day streak**, **words known** and **Recall, last 30 days** (see the numbers below).
  - **Reviews**: a line of your reviews on each of the last 30 learner days, with a dashed line at the average (all 30 days counted).
  - **Recall by card type** (while flashcards are on): the recall of the last 30 days for each card type you repeated (words, listening, dictation, ...), as a bar with its share and the number of reviews behind it; a type with fewer than 10 repeat reviews says so instead of a share.
  - **Words known over time** (while flashcards are on): a line of the words you knew at the end of each of the last 12 weeks, the last point now (the same count as **words known**), with how many more you know now than at the start of those 12 weeks. A word counts from the review that made it known (and stops if you forget it again); a word you marked as known counts from when you marked it.
  - **Time this week**: flashcard answer time and reading time from Monday to today as one bar in the chart colours, each named with its time (the **Bar · Pie** switch shows it as a pie instead, with the same legend; your browser remembers the choice); the line links to [your week](Weekly-summary) (`/stats/week`).
  - **The month**: one dot per day so far, its size and depth the day's share of your [daily goal](Daily-goals) (or its activity without a goal); a ring marks today and an outline a vacation day. "Goal met on 22 of 27 days" counts the days so far that are not vacation; that line, beside the month's name, opens your [milestones](Milestones) (`/stats/milestones`).
- **Characters** (`/stats/characters`) is the mastery map (below). The old address `/study/map` redirects here.
- **Forecast** (`/stats/forecast`) is the review forecast (below).
- **Goals** (`/stats/goals`) is where you set and follow your [daily goals](Daily-goals).
- **Your week** (`/stats/week`) is the [weekly summary](Weekly-summary), reached from the overview's **Time this week**; **Milestones** (`/stats/milestones`) lists your [milestones](Milestones). **Your year** (`/stats/year`) is the year in review, linked at the end of the overview. All three are pages with a back arrow to Progress, not tabs.

## Your year

**Your year** (Progress → the **Your {year} in review** row under the head numbers, `/stats/year`) looks back at one calendar year of the current workspace; the arrows go to earlier years (`?year=2025`) back to the first year you studied. It is worked out each time from your study history, reading and the activity points, never stored, and works with a few weeks of data as well as a whole year.

- **The head**: the days you studied (any review, practice answer, lesson, drill, course step, reading or activity point) and your study and reading time, then the numbers of the year: days studied, time, reviews, new cards, words known at the end of the year (now while it runs) with how many more than at its start, reading, and the longest streak. If you began this year, it says on which day.
- **Over the year**: pick what to show (time, reviews, new cards, reading or points) and **by** day, week or month. The chart starts at your first active day of the year and picks the size that fills it (days for up to about six weeks, weeks up to half a year, then months); your best column is in the accent and the dashed line is the average. Point at, tap, drag across or arrow through the columns to read each one in the line above the chart. **Your weekly rhythm** shows the same measure as an average per weekday, and **Day by day** shades every day of the year by it (tap or drag across it to read a day; relative to your best day, so a light year still shows its shape; vacation days are hatched).
- **When you study**: study moments by the hour of your day, with whether you are a morning or an evening learner (half your study before noon or after 6 pm).
- **How you answered**: your grades, recall month by month (months with at least 10 reviews) and the card types.
- **Words known** at the end of each week since your first active one, and your **hardest words**, the ten most often graded Again, each a link to its entry.
- **Records** (most reviews in a day, the longest day, the best week and month, the longest streak with its dates), **what you did** (activity points by kind, as a bar or a pie) and your **most read** books.

Offline the page shows everything but the points.

## Widgets on the home page

These widgets are on the home page only (add them with **Edit home page** at the end of the home page, see [Editing the home page](Finding-your-way#editing-the-home-page)); Progress draws its own views.

| Widget | What it shows | Languages |
|---|---|---|
| Summary | Four large light numbers: day streak, words known, **Recall, last 30 days**, studied this month | all |
| Words | How far each word has come: New, Learning, Young (under 21 days), Mature; one row per deck | all |
| Flashcards | What is due and new, level and XP, streak, study buddy | all |
| Reviews per day | One bar per day for the last 30 days, today emphasised | all |
| Review forecast | The reviews and new cards of each of the next 7, 30 or 90 days, for all decks or one deck | all |
| Activity | The heatmap | all |
| Characters | "N of M learned" and the stage bar, with a link to the map | Chinese, Japanese |
| Reading time | Total, last 7 and last 30 days, five most read books | all |
| Study plan | Your exam target, whether you are on track and the new words a day it needs; **Set a target** while there is none ([Study plan](Study-plan)) | all |

The four summary numbers reuse rules defined elsewhere: the streak is the flashcards widget's streak (days with a review, a finished grammar lesson, a drill answer or a course lesson or test), **words known** is the one known-word predicate (a manual "I know this" mark or a vocabulary card at the mastery threshold), **recall** is the decks page's overall 30-day figure (shown after 10 repeat reviews; below that it says so instead of a dash) and **studied this month** is the study time of cards and finished course lessons (the daily goal's `flashcards:studyTime`), as in the Week tab. With flashcards switched off the Summary widget says how to switch them on. 

- **Words** counts vocabulary cards only (sentence, writing and tone cards practise a word already counted): **New** (never reviewed), **Learning** (in the FSRS learning or relearning state), **Young** (in review, holding under 21 days) and **Mature** (21 days or more). "N new cards waiting" counts every new vocabulary card, without the daily limit. On Stats it adds a table with one row per deck; a card in several decks counts in each deck's row but once in the totals. These word states are not the character map's stages: a word's state follows its flashcard schedule, a character's stage its mastery score.
- **Reviews per day** shows the total and today's count in words above the bars of the last 30 learner days.
- **Review forecast** (Progress → Forecast) shows how many reviews come up on each of the next 7, 30 or 90 days (30 at first), so a heavy week is visible in advance. Over the chart are **Today** (with about how many minutes, from your average answer time over the last 30 days once 10 reviews were timed), the **Average** a day and the **Busiest** day; a vacation day says "off", and your [study plan](Study-plan)'s exam is marked on its day. Each bar is split like the Words widget (Learning, Young, Mature) with the **new cards** your daily new-card limits would add on top; pick **All decks** or one deck. It uses the same schedule as your sessions and is worked out each time, never stored: a card counts on the day it falls due (overdue cards count on today), a card buried today by a sibling counts tomorrow, a card you gave a rest (leech rescue) counts on the day after the rest and not as overdue, [vacation](Flashcards-decks-limits-vacation) days hold nothing (their cards move to the first day after), and suspended cards are left out. The daily review limit is not applied: the forecast shows everything that falls due. It reads the schedule as it is now, so the later reviews that today's reviews will add are not in it yet. **Show as table** lists every day's numbers. **By area** says what falls due in the range for flashcards, grammar points and drills. **New cards a day** is a what-if: pick 5, 10, 20 or 30 (or your own limit) and the forecast is worked out again with that many new cards a day, with where your reviews would settle (your reviews a day over the last 14 days plus about 5 for each new card a day above your recent pace) and when the new cards waiting are all started; with a study plan target it says whether that pace makes it. Nothing is saved: your daily limit stays as it is. On the home page the widget shows the next 7 days as a small strip with each day's total and a link to the full forecast.
- **Reading time** counts the Reader's tracked time: all time and the last 7 and 30 learner days (ending today), and the five most read books. A stretch under 30 seconds counts nothing and one stretch at most 2 hours; a book no longer in any library is "A removed book".
- **Characters** shows "N of M learned" (learned is 80 of 100 or more), the stage bar and **Open the character map**.

The [Daily goal](Daily-goals) widget, the **This week** widget ([Weekly summary](Weekly-summary)) and **Continue course** ([Courses](Courses)) are on the home page too; Progress has your week instead. A feature's widgets only appear while you have not switched that feature off (Settings → Parts of the app). The home page shows the widgets of your own layout (see [Settings tour](Settings-tour)).

## The activity heatmap

One cell per day over the last 52 weeks, coloured by points. A flashcard review is one point (a grade you changed with Back counts once); reading is one point per started 5 minutes (at most 24 for one stretch); journal entries and script practice answers also count, and a finished [grammar lesson](Grammar-lessons) is one point (each lesson once a day), and so is each [drill](Practice-and-drills) answer and each [course](Courses) lesson, unit test or section exam (each once a day; a course grammar lesson counts as a grammar lesson). Other events (sessions, views, lookups) do not count. Hover a cell for the day's points per source.

- It shows the active workspace by default; **All workspaces** switches to the combined view (tooltips name each workspace).
- Every activity type counts; there is no per-type filter. The workspace choice is remembered per user on every device.
- Vacation days are hatched.
- Days are your learner's days in your time zone, not UTC dates ([Settings tour](Settings-tour)).
- Today's tile has a ring and its tooltip says "today".

### Layouts on the home page

On the home page the heatmap has three layouts; choose one on the Activity widget's card while you edit the home page (**Edit home page** at its end). 

- **Garden grid**: the last 52 weeks, one small tile per day (the default).
- **Month calendar**: one month with dates and bigger tiles. **Previous month** / **Next month** page through the last year; a line says on how many days of the month you reached your daily goal.
- **This week**: Monday to Sunday as seven large tiles with your amount under each ("21/50" with a daily goal, else the points) and what is left for today. The whole block opens Stats → Week.

### Flower stages

With a [daily goal](Daily-goals) in this workspace, each day has a flower stage: **Nothing yet** (nothing done), **Sprout** (under a third of the goal), **Bud** (a third or more), **Opening** (two thirds or more), **In bloom** (goal reached) or **Resting** (a vacation day). The month calendar draws each of these days as a lotus instead of the tint: the pad alone, a small closed flower, a bud, an opening flower, a flower in bloom, or a moon for a vacation day. The petals have your accent colour. Today's lotus on the home page (at the top, and in **This week**) opens the same way; without a goal it follows how much you studied today. The garden's tiles are too small for a drawing and keep the tint. Everywhere the stage is also named in the tile's tooltip and in the screen-reader text ("21 of 50 — Bud"). Under **All workspaces** there are no stages (goals belong to one workspace).

## The character map

It lists every character of the language, studied or not, shaded by mastery. Japanese: all 13,108 KANJIDIC2 kanji. Chinese: about 11.1 thousand characters (the standard character list 通用规范汉字表 plus every character with a CC-CEDICT reading, single Han characters only). A traditional form shares its simplified character's cell: a card written 愛 colours the 爱 cell.

- **Change** (beside the map's heading, "HSK 1–3 · 412 of 900 down") opens a sheet with what the map shows; each choice is saved at once for the workspace (on every device), **Done** closes the sheet.
  - **Group by**: the grading. The default is **HSK 3.0 (characters)** in a Chinese workspace and **JLPT kanji (approximate)** in a Japanese one; with neither installed (or when the grading you chose is uninstalled) it falls back to that default, else to Common (Chinese) or Grade (Japanese). Japanese: Grade (with the jinmeiyō names and "No grade"), Frequency, Strokes, "JLPT kanji (approximate)" and "JLPT words (approximate)". Chinese: Common, HK primary grade, Strokes, "HSK 3.0 (characters)" and "HSK 3.0 (words)". A word list is shown as the characters its words are written with, each at the lowest level of a word it appears in. Every other installed level scheme that is not a sample pack is offered under its name.
  - **Study levels** (a level list only): switch single levels off or on (HSK 1 to 3, say); the map, its heading and the overview's donut then cover only those. At least one stays on. The set is saved per list.
  - **Include characters outside <the list>** (off by default: "Off: the map shows only the levels above") adds every other character as a last group.
- With a grouping (Grade, Frequency, Strokes, Common, HK grade) every character is shown in the grouping's sections; there are no levels to choose.
- Only the map and the overview's donut follow the grading: level sessions, the level check, courses and the Characters widget on the home page do not.
- **Stages**: each character is a stage mark, the glyph with a short bar under it in its stage colour (one hue, light to deep: New and Learning share the lightest bar, then Young, Mature, Mastered); a character not studied yet is a muted glyph with no bar. A key names the stages. The heading counts the characters at **Mature or better**. In forced colours the bar's length tells the stage.
- **Groups** show "n of m" at Mature or better and a stacked stage bar, and their first two rows; **Show all n** opens the rest.
- **Show**: All, Not studied, In progress or Mastered narrows every group; **Search** by glyph, reading (toneless pinyin works), meaning, or hiragana and katakana.
- **Cells**: hover, focus or a first tap shows the character's reading, meaning, variants, stage, score (out of 100) and number of cards, and says when all its cards are suspended; a second tap opens the character's stats page (`/entry/<id>/stats`: its stage and score, reviews, how often you got it right, by card kind, the words that carry it), which links on to the entry. The grid is keyboard-navigable: arrows, Home and End (row ends), Ctrl+Home and Ctrl+End (section ends); Enter opens the stats page.
- **The score** is the mean, over every reviewed card whose word contains the character, of how firmly that card's schedule has settled, with a year of FSRS stability counting fully. Nothing is stored for the map: it is worked out from your cards and reviews.
- **Practise weak characters** at the end opens a study session on the weakest characters' cards.
- The Study setup links to the map ("View the mastery map →").
- A server seeded before the level fields existed shows a "Level data missing" banner until `qinqin seed` runs (see [Backup, recovery and the command line](Admin-backup-and-recovery)).

## Related

[Flashcards: study sessions](Flashcards-study-sessions), [Reader](Reader).

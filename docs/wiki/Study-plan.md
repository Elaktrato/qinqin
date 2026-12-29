# Study plan

The **study plan** (`/plan`) turns an exam target into a daily pace. Pick a **level** of a level list installed for the
workspace's language (HSK, the estimated JLPT words, a CEFR estimate, any level pack) and a **date**, for example
"HSK 4 by 30 June", and qinqin works out how much to do from your own progress. Open it from Progress → Goals
(**Set an exam target** or **Open your plan**), from the target's row on Progress → Forecast, or from the **Study plan**
widget on Home once a target is set.

Under **Set a target** choose the **Level list**, the **Level** and the **Date** (today or later) and press **Save target**;
**Change the target** and **Remove target** (your progress stays) come later on the same page.

One target per workspace. It is stored with your study data (synced to your other devices, in your backups, removed
with the workspace); the plan itself is worked out again every time from what you studied.

## What counts

- **Words** (or characters, for a character list) of every level up to the target: "HSK 4" means HSK 1 to 4. A word
  counts as started from its first review on a word card, or when you marked it known (also the words a course
  placement or Settings → Daily study → **What you already know** marked known). The plan paces new words: a word does not have to be
  mature to count.
- **Course units** of the workspace's course up to the target level, and the **grammar points** of those units: a
  point counts once you finish its lesson with 80 % or more, or its unit is done. Without a course (or with Courses
  off) the plan covers words only.

## The pace

- **Study days left:** the days from today to the date, both included, without your vacation days (planned ones too).
- **New words a day**, **grammar points a week** and **course units a week**: what is left at the start of today,
  spread over the study days left. The numbers do not shrink during the day as you work through them.
- **About N reviews a day:** your reviews a day over the last two weeks, plus about five for each new word a day above
  your recent pace. The plan says when the pace is hard to keep up (more than 25 new words or 300 reviews a day).
- **Your pace over the last two weeks:** the words you started, per study day.

## On track?

- **On track:** at your recent pace you start the last word on or before the date. **Ahead of plan:** a week or more
  before it. **Behind plan:** after it. The plan also says the date you get there at your recent pace.
- **Not enough study yet:** you started no word in the last two weeks; study a few days.
- **Target reached:** every word up to the level is started. **The date has passed:** change the date or the target.

## Your daily goal and new-card limit

The plan only suggests. **Make N new cards a day my daily goal** sets the [daily goal](Daily-goals) to the words a day,
and **Raise the daily new-card limit to N** raises the workspace's limit when it is lower than the pace; each asks
first, and neither follows the plan afterwards. Nothing else changes.

## Where it shows

- **Home:** the **Study plan** widget (in the default layout, after the daily goal) shows the target, the status and
  the words a day, and nothing while no target is set.
- **Progress → Goals:** the target with its status and pace, or **Set an exam target** while there is none.
- **Progress → Forecast:** a row with the target and whether you are on track.
- **Your week** (`/stats/week`, from Progress → Overview → **Time this week**): for the current week, "This week: 15 of 40 new words".

The rules are the contract `docs/contracts/studyplan/`.

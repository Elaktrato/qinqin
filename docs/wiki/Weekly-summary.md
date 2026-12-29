# Weekly summary

The weekly summary shows what you did in one workspace over one week, Monday to Sunday, compared with the week before. It is in the app only: there is no email and nothing is sent anywhere. The numbers are worked out from what you did each time you open it; nothing is stored.

Open it from Progress → Overview (the **Your week** row under the head numbers, with the week's time beside it), at `/stats/week`, or from the **This week** widget on the home page (its link **See the week**). It is a page of its own with a back arrow to Progress. With Stats switched off the widget stays on the home page without that link.

## Which week

A week is Monday to Sunday in your own days: your time zone, as set in [Settings tour](Settings-tour), not UTC dates. A review at 23:30 on a Monday in Berlin belongs to that Monday. A week in which the clocks change still has seven days. If you moved across the date line and a date never happened for you, that day is shown as "no such day" and is not counted.

The **Previous week** and **Next week** arrows step through the weeks; at the oldest week or in the current week the arrow is disabled rather than removed, so the layout does not jump. You can go back 52 weeks. The current week says **In progress**; its days after today are shown as upcoming and are not counted.

## What the numbers mean

| Row | Counts |
|---|---|
| Reviews | every flashcard review you graded (the same count as the heatmap and the daily goal) |
| New cards | cards reviewed for the first time that week |
| Study time | time spent answering cards, at most 60 seconds per card, and finished course lessons, at most 30 minutes each |
| Reading | minutes read in the Reader |
| Journal entries | journal entries written |
| Other activity | each further activity type the server counted this week or last week (grammar lessons, drill answers, **Course lessons**: course lessons, unit tests and section exams, each once a day) |
| Days active | days on which you did anything that counts (vacation days are left out, see below); today joins the count once you have done something today |
| Streak | your streak (days with a review, a finished grammar lesson, a drill answer or a course lesson or test) at the end of the week (today for the current week) |
| Words reaching mature | words whose flashcard became mature that week: in review with a stability of 21 days or more, as on the decks view. A word that became mature and slipped back in the same week does not count |
| Characters learned | Chinese and Japanese workspaces only: characters whose score reached 80 of 100 that week, as on the character map. This row appears a moment after the others ("Counting characters…") |
| Daily goal | the days on which you reached your [daily goal](Daily-goals) out of the days it counted; today counts once its goal is reached |

The page opens with a headline, the days active and the study time (cards, course lessons and reading together, "4 of 7 days · 2 h 10 min"), and how that time compares with last week ("38 minutes more than last week"). Under it, **Activity by day** draws one bar per day of the week, sized by the day's points. **Compared with last week** (**Compared with the week before** for a past week) then lists every row of the table above with its value and its change; Days active, Streak, Daily goal and your other goals have no comparison. **Reached this week** names the [milestones](Milestones) of the week shown.

## Compared with last week

Each number says how it compares with the week before: "12 more than last week", "3 fewer than last week" or "Same as last week". While the week is in progress it compares with last week **up to the same weekday** ("Compared with Monday to Wednesday last week", the whole of last Wednesday included), so a Wednesday is not compared with a whole week. With nothing in the week before (your first week, or after a break) it says "Nothing last week to compare". The trend arrows are decoration; the words say the same.

## Vacation days

A [vacation](Flashcards-decks-limits-vacation) day is marked in the day strip (home widget) or the day's bar (the week page) and is neutral: it does not count for or against **Days active** or the daily goal, and it never breaks the streak. Anything you did on a vacation day still counts in the totals. A week that was vacation from start to end says **On vacation all week**.

## The day strip and the bars

On the week page each bar carries the day's state (active, not active, vacation, upcoming, "no such day") in its tooltip and for screen readers; days still to come are drawn as upcoming. The home widget keeps the seven-box strip: active (a tick, filled), not active (a dot), vacation (V, dashed), upcoming (dotted) and "no such day" (a dash), each with its full description as a tooltip and for screen readers.

## Offline

Without a connection the summary still shows what this device knows: new cards, study time, the streak and mature words. Reviews, reading, journal entries and other activity say "Not available offline"; so does **Characters learned** when the language's character list was not loaded yet in this session. **Retry** loads them again. Days active then counts flashcard reviews only and says so.

## Milestones

Above the summary a card names milestones you reached and have not seen yet ("1,000 reviews", "a 7-day streak", "HSK 1 complete"); **Dismiss** puts it away for good. At the end of the page, **Reached this week** (**Reached in …** for a past week) lists the milestones of the week shown, each with its weekday, new ones marked **New**; each opens the full list on its own page (Progress → Milestones, `/stats/milestones`). See [Milestones](Milestones).

## The study plan

With an exam target, the current week shows the [study plan](Study-plan)'s line under the summary: the new words
started since Monday of the planned ones ("This week: 15 of 40 new words") and whether you are on track. A past week
shows none.

## Next week (the coach)

The current week ends with **Next week**, a short plan from your own data, no AI needed:

- **Your pace:** with a [study plan](Study-plan) target, the new words a day it needs ("Start 12 new words a day to
  reach HSK 4 by 1 March", or that you are on track or ahead); without one, the study days to aim for (one more than
  this week, at least three; every day once you studied six).
- **Leeches:** how many cards you keep forgetting, named by up to three words, with a link to them in the card list.
- **Mistake notebook:** how many items wait in your [mistake notebook](Mistake-notebook) and its biggest group, with
  a link to practise them.
- **Journal:** the correction category with the most mistakes in this week's journal entries (with the journal on).

A point only shows when there is something to say. With an AI provider (your own key or the server's), **Write it up
with AI** turns the same points into a short note in your interface language; it is not kept, so it is gone when you
leave the page.

## The home widget

**This week** shows the current week so far: reviews, new cards, study time (cards, course lessons and reading together), and days active with the day strip (the home page shows the streak in its head already), each compared with last week up to the same weekday. Offline its study time leaves reading out, marked "(without reading)". New accounts have it on the home page after the daily goal; an existing home layout is not changed (add it with **Edit home page** at the end of the home page, see [Editing the home page](Finding-your-way#editing-the-home-page)).

## Related

[Stats and heatmap](Stats-and-heatmap), [Daily goals](Daily-goals), [Milestones](Milestones). Rules for other clients: `docs/contracts/weekly/`.

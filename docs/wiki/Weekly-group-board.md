# Weekly group board

A small leaderboard for a group: the members who join it see each other's week. Open a group, tab **Board**.

## What it shows

For each person on the board, their week so far (or last week):

| Measure | Counts |
|---|---|
| Days | days with any study |
| Reviews | flashcard reviews (a replaced grade is not counted twice) |
| Minutes | study time: each review counted for at most 60 seconds, each finished course lesson for at most 30 minutes |

Pick what the list is ranked by (**Days**, **Reviews** or **Minutes**) and the week (**This week** or **Last week**).
Ties share a place; someone with nothing yet in a measure has no place in it. Each person's week runs Monday to Sunday
in their own learner days (their time zone and the hour their study day starts). These are the same numbers the [Friends](Friends) week shows; the board **never** shows what
anyone studied, their languages, decks or anything else.

## Joining is your choice

- Nobody is on the board until they join it, one group at a time. Before you join you only see how many people are on
  it.
- The board is **mutual**: you see the others only while you show your own week. **Leave the board** takes you off it
  at once.
- Leaving the group (or being removed) takes you off its board; when you come back, you are off until you join again.

## Safety and permissions

- Someone you blocked (or who blocked you) never appears on your board, and you never appear on theirs.
- The permission **Social** (Admin → Groups → permissions) turns the board off: a person without it cannot open it and
  is left out of everyone else's.

## Data

Which boards you are on is stored on this server and removed with your account; it is not part of a personal export.
The numbers are never stored: they are read from your study history each time the board is shown. API:
[API routes](API-Routes) (`/api/groups/{id}/board…`); contract `docs/contracts/group-board/`.

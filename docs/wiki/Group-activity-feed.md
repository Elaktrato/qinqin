# Group activity feed

A light feed of what [group](Groups) members achieved, to keep each other going (#335). It shows **milestones only**, and only
the ones each person chose to share with that group. Nothing is shared until you switch it on.

## What can appear

| Kind | Example |
|---|---|
| Streaks of 7 days and more | "tom reached a 30-day streak" |
| Course units finished | "tom finished the unit “Greetings” (Japanese path)" |
| Course sections and courses finished | "ana finished the section “First steps” (Japanese path)" |
| Levels completed | "ana completed N5 (JLPT kanji)" |
| Decks you publish | "ana published the deck “Kitchen words”" |

Each item shows its day and the language. **Never** reviews, counts, times, journal text, mistakes or anything else
from your study history. Items of the last 30 days are shown.

A milestone appears once you have seen its card yourself (on Home or on your week's page): the feed shows the milestones
you celebrated, from the same rules. A deck appears in a group only when the deck itself is visible there (published
for everyone or for that group).

## Sharing your milestones

The feed has its own page per group (`/groups/<id>/feed`, **Milestones**) with two tabs, **Feed** and **Your
sharing**. The group's page shows the three newest items under **Latest** on its **Now** tab, with **All milestones**
leading to that page once something was shared, and **Your sharing** for every member, also while nothing has been
shared yet; group admins also find **Milestones** under **Manage**. Under **Your sharing**:

- **Share my milestones with this group**: off by default, one switch per group. **Save sharing** saves your choices.
- **Which milestones**: one switch per kind, all off by default. They apply to every group you share with.
- **Preview: what this group sees** shows exactly what this group will see with the switches as they are now, before you save.

Leaving a group (or being removed) stops sharing with it; when you rejoin, it stays off until you switch it on again.

## Reacting

Each item has one reaction, 👏, with the number of people who applauded. You can applaud once per item and take it
back; there are no comments (comments belong to [Journal sharing](Journal-sharing)).

## Safety and permissions

- **Report** and **Block** sit next to each person's item. Someone you blocked (or who blocked you) never appears in
  your feed and cannot react to your items.
- The group permission **Activity feed** (`shareActivity`, Admin → Groups → permissions) turns the feature off for a
  group's members: they neither see the feed nor appear in anyone's.

## Data

Your switches, the groups you share with and the reactions are stored on this server and removed with your account.
They are not part of a personal export. The items themselves are never stored: they are read from your milestones
each time the feed is shown. API: [API routes](API-Routes) (`/api/activity/…`, `/api/groups/{id}/activity…`);
contract `docs/contracts/activity-feed/`.

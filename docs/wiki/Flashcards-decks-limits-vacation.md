# Decks, daily limits and vacation mode

## The Decks page

Flashcards have their own page, **Decks** (`/flashcards`; old `/p/flashcards` links still work). At the top are your overall numbers: words, studied, mastered, **Recall, last 30 days**, and reviews of the last 30 learner days. Recall is the share of repeat reviews graded Hard or better (the first review of a card has nothing to recall yet); below 10 repeat reviews it says so. The same number is the third figure of Stats → Overview (after day streak and words known). Below, under **Your decks**, each deck shows its words and cards, what is due and new ("3 due · 5 new", or "On vacation"), what is left of its daily limits, a progress bar and a **Study** button that starts a session over that deck only, with your saved limits and the card types the deck enables. A deck with reverse or cloze cards on says "+ reverse/cloze cards as you study". **Study** above the list opens the study modal ([Flashcards: study sessions](Flashcards-study-sessions)). **Create deck** (with a name) adds a deck of your own; your cards start in General until you move them. **Rename** and **Delete** beside a deck change or remove it (a deleted deck's cards stay in your other decks, or move to General); General has neither. A deck copied from a level or starter deck says "Copied from …".

Opening a deck lists its words. You can search by word, reading or id, filter by state, card kind or due now, sort, and select several words to **Move** or **Delete** (with a ten-second Undo). Per word you can **Remove** or **Turn back on** its reverse and cloze cards. A deck's **Settings** renames or deletes it (the confirmation says where its cards go) and holds the Reverse and Cloze switches and **New cards**: the order new cards come in — in the order added (the default), most frequent first (offered when a frequency list of the workspace language is installed; the list's name is shown), or by the levels of an installed scheme (HSK, JLPT, …). The order changes only which new cards come first: reviews, due order and your daily limits stay as they are. General can be configured but not renamed or deleted.

"Mastered" means a memory score of 80 or more. "Young" is a word in review that holds under 21 days.

## Level decks

Below your decks, under **Level decks**, the page lists installed level packs (HSK, JLPT and others) as read-only **level decks**, collapsed by scheme. A level shows how many of its words are already in your decks, can be studied as a level session (**Study this level**), and can be copied with **Add to my decks** into a new deck named like the level (adding again never makes a second one) or into a deck you pick. In the overview, each expanded level has **Add**, which does the new-deck copy in one click; once the copy exists it shows **Open my copy**. Adding again only adds what is new; words you already have join the deck without losing history.

## Starter decks

When the server has a frequency list for the workspace language, the page shows **Starter decks · <list name>** above the level decks: **Top 500**, **Top 1000** and **Top 2000**, the most frequent words of that list, computed by the server from the installed list (nothing extra is shipped). A list word written in kana is the word written only in kana when the dictionary has one with a priority (で is the particle, not 出), and it is shown (and copied into your cards) in the list's kana. Each names the list and its licence ("From Jiten frequency list · CC BY-SA 4.0", with a link to Data and licences). Words you already know (a memory score of 80 or more, or marked with **I know this** in the Reader) are left out and counted ("12 known words skipped"). The row's **Add** copies the rest into a deck named like the starter deck in one click, ordered most frequent first ("Added 480 words; 20 you know were skipped"); adding again adds only what is new, and **Open my copy** opens it. A starter deck has no session of its own: study the copy. Without a frequency list for the language the page says so; an administrator can install one in Settings, Data (Japanese ships with the Jiten list; no Chinese list with a clear licence is bundled).

## Shared decks

**Shared decks** (`/flashcards/shared`, linked above your decks) lists the decks others on this server shared in the workspace language, with a search, and below them the ones you shared. A shared deck is a list of words with a name, an optional description and level, an author name and a licence (CC BY 4.0, CC BY-SA 4.0 or CC0 1.0); never anyone's progress, notes, edits or glosses.

- **Share…** on one of your decks (not General) publishes it: you choose the name, description, level, licence and the author name shown, and who can see it: everyone on the server or one of your groups. Sharing the same deck again publishes a new version. **Stop sharing** on its page removes it; copies others imported stay theirs. Your group's permissions decide whether you may share (**Share decks**); without it the button is not shown.
- Opening a shared deck shows its words, how many of them this server's dictionaries have (the others are skipped on import and listed afterwards), its licence and the card kinds it suggests. **Import** copies the words into a deck of your own named like it, with the card kinds turned on; **Open my copy** opens it.
- When the author publishes a new version, the page says so and **Update my copy…** lists what would change first. An update adds new words, keeps every change of yours (a word you removed stays out, your progress and notes are untouched) and never deletes: a word the author removed gets the card tag `removed-by-author`, which goes away if it comes back. **Keep my copy** leaves it as it is.
- **Download deck file** saves the deck as a `.qinqin-deck.json` file; **Import a deck file** on the Shared decks page reads one from another qinqin server (looked up in this server's dictionaries; the file is not stored).
- **Report** sends a deck to the moderators like any other shared content; people you blocked, or who blocked you, do not see each other's decks.
- Server administrators can make new and updated decks wait for approval (off by default) and approve or remove them on the same page. The author sees how often a deck was imported.

## Daily limits

Each deck admits at most N new cards (default 20) and N reviews (default 200) per study day, however many sessions you start. Set the workspace value under Settings, Study, Daily limits; it is the default for every deck. A deck's own settings can use that value, its own number, or no limit. A card in several decks must fit every one. Cards you are not shown stay due and come back later; scheduling is not touched. The home widget shows what is left today ("18 reviews · 5 new left today", or "Done for today — daily limit reached"; the new cards include the Word Salad, writing, tone, reverse and cloze cards a session would make of your words for the card types you study), and each deck on the Decks page its own "… left today". A [daily goal](Daily-goals) of new cards above the workspace's new-card limit cannot be reached by studying; Settings says so, and does not raise the limit for you.

## Vacation mode

Settings, Study, Vacation freezes your reviews while you are away. On a vacation day nothing is due and no new cards are offered, your streak is neither extended nor broken, and when you come back there is no pile of overdue cards: the scheduler measures the time since your last review without the vacation days. Your review log is never rewritten, and ending a vacation early only changes its end date.

- A vacation applies to all workspaces or the ones you choose, starts now or on a date, and ends on a date or when you end it.
- "Start now" after you studied today starts tomorrow, so what you did today stays as recorded.
- You see "Vacation until ..." in the study modal and the advanced study settings, "On vacation until ..." in the home widget, "On vacation" in the decks view, and hatched dates in the heatmap.
- The FSRS optimizer ignores vacation time too.
- A [daily goal](Daily-goals) and its goal streak are paused on vacation days, like the review streak.
- The [weekly summary](Weekly-summary) marks vacation days in its day strip and leaves them out of days active and goal days; what you did on them still counts in the totals.

All days here are your learner's day in your time zone (Settings, Study); see [Settings tour](Settings-tour).

## For client implementers

Vacations are user-global keyed rows `vacation:<ULID>` ([Core data API](Core-data-api)); decks, cards, deck settings and limits are typed rows of the sync pull and push (`docs/contracts/study/`); the daily goal is the workspace row `goals:workspace` (`docs/contracts/goals/`). Rules and fixtures: `docs/contracts/scheduler/` and `docs/contracts/decks/` (see [API overview](API-Overview)). The new-card order is the field `newOrder` of the deck's settings row (`{by: "added"}`, `{by: "frequency"}` or `{by: "level", packId}`; absent or malformed = added), applied only to new items by the rule of `docs/contracts/frequency/` (`new-order.json`); ranks come from `POST /api/entries/frequency-ranks`, starter decks from `GET /api/frequency-packs/{id}/top?size=500|1000|2000`, and a copy's id is `d-frq-…` (`starter-deck-ids.json`). Known words follow `known.json`. Shared decks (`docs/contracts/shared-decks/`): the server keeps only the word list (`/api/shared-decks…`); the importing client plans the copy by `merge.json` and pushes it through sync as a deck `d-shr-<sourceId>` whose row's `extra.shared` holds `{sourceId, version, entryIds}`; the deck file format is `deck-file.json`.

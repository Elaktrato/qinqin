# Friends: studying together on one server (#236, contract 106)

Friend requests, friendships, what a person shares with their friends, nudges and one shared goal per pair, between
accounts of the same server (no federation). Server: `server/internal/friends` (store and the shared numbers),
`server/internal/api/handlers_friends.go`; migration 092. Web: `apps/web/src/lib/friends/`, `/friends`.

File: `api.json` (the answers, the limits and the streak cases).

## Who may reach whom

- Every route is gated by #319's key **`social`** (403 `permission_denied` with `permission: "social"`). Its
  **server default is the administrator's switch** for the whole feature (Admin → Groups → permissions); groups can
  allow or deny it like every key, server admins are always granted.
- Before one person reaches another (a request, accepting, a nudge, a goal) or appears in a list, the server checks
  **`canReach`**: #329's `safety.CanInteract` (blocks both ways, disabled accounts, the contact rule
  **`directContact`**, shipped with this issue) **and** the other person's `social` permission. Out of reach answers
  **404** like an unknown id, and lists leave the person out. Every such route is declared in #329's `socialRoutes`
  with a block probe.
- Ending things is always possible, also across a block: declining or cancelling a request, unfriending, ending a
  shared goal, muting, marking a nudge seen.

## Finding people

- **Candidates** (`GET /api/friends/candidates`): only the people #313 already shows the caller — the group admins of
  their active groups and the members of groups they lead — in reach, not yet friends or asked, and not those who
  turned "friend requests from group members" off (`groupRequests`, #364). Plain members of a
  group are not listed to each other.
- **By exact user name or email** (`POST /api/friend-requests {name}`): the user name compares as at sign-in
  (NFKC, case folded), an address with `@` as an email (lower-cased).
- `{userId}` must be a candidate (else 404, like an unknown id).
- The answer is **202 `{}` whatever happened**. A request that reached nobody (no such account, oneself, out of
  reach) is stored without a recipient and listed to the requester exactly like any other, under what they typed
  (`label`). So the form never tells whether an account exists, has blocked the caller or switched friends off.
- Two crossing requests make a friendship at once. Requests end after **30 days**. At most **100 friends** (409
  `friend_limit` when the caller has 100; a crossing request to someone with 100 stays unanswered).
- Budget: `friend-request`, 20 a day (#329's `social-friend-request`, 429 `rate_limited`).

## The shared view

Each person has **four switches**, all **off** by default, the same for every friend (`PUT /api/friends/sharing`,
all four members required). Since #364 (contract 146) they are the audiences of the same parts of the profile
(`profiles/README.md`): off is "only me", on is "friends" or a wider audience the part already has, and a friend sees
every part shared with friends or wider. Nothing else is ever shared: never decks, cards, journal entries, notes or study history.
The numbers are **computed on request** from the friend's event log and rows, never stored:

| item | value |
|---|---|
| `streak` | `{current, todayDone}`: consecutive learner days with a review or a grammar lesson run, ending today, or ending yesterday while today has none (`api.json` `streak`). The Stats streak's rule without vacation days. |
| `goal` | `{workspaces: [{language, metric, target, amount, unit, met}]}`: per workspace, the **primary** goal in effect today (`goals/`, `goals:workspace`, version 1) and today's amount: `activity:<type>` the activity cell of the workspace (seconds sources in whole minutes), `flashcards:studyTime` the study time (`goals/`: capped reviews and finished course lessons) in whole minutes, `flashcards:new` the cards whose first valid review is today. `unit` is `count` or `minutes`; `met` is `amount ≥ target` on the raw value. Vacation days are not applied; a goal of an unknown activity type is left out. |
| `week` | `{from, daysActive, reviews, studyMinutes}`: the ISO week of the friend's today (Monday `from` to today): days with any activity, review events, study time (each review's `meta.durationMs` capped at 60 s, plus finished course lessons as `goals/` counts them) in whole minutes. |
| `course` | `{title, section, level}`: the newest course step (`courses/`) whose course is installed: the course title, the section's title and level (null for a start section). All three null: no step yet. |

Learner days follow the friend's own zone history (`study-day/`).

## Nudges

`POST /api/friends/{userId}/nudges {kind}`, `kind` `keepGoing` or `studyTogether`: 204. One unseen nudge per sender
and recipient (a new one replaces it). A friend who **muted** the sender (`PUT /api/friends/{userId}/mute {muted}`)
gets nothing; the sender still sees 204. Budget `nudge`, 20 a day. The recipient sees unseen nudges
(`GET /api/friends/nudges`) as a banner in the app and marks each seen (`POST /api/friends/nudges/{id}/seen`, 204;
another's 404). No push or e-mail yet.

## The shared goal

`PUT /api/friends/{userId}/goal {minutes}` (5–240): proposes "both study `minutes` a day this week" for the caller's
current ISO week, or **accepts** the friend's waiting proposal when the minutes are the same. The proposal accepted is
the one the caller's list shows (its week is not before the earlier of the two people's current weeks), and it keeps its
own week, so two friends in different ISO weeks (time zones) can accept each other's goal. Other minutes replace
it as the caller's proposal. One goal per pair; `DELETE` ends it. In `GET /api/friends` each friend's `goal` is
`{minutes, week, proposedByMe, accepted, me, friend}`; once accepted, `me` and `friend` give `{days}`: the learner
days of that week (each in their own zone) with at least `minutes` of study time (cards and course lessons). A goal of an earlier week
is no longer shown.

## Routes

| Route | Owner | Social guard |
|---|---|---|
| `GET /api/friends` | self | list (`canReach` per person) |
| `PUT /api/friends/sharing` | self | exempt (reaches nobody) |
| `GET /api/friends/candidates` | self | list |
| `POST /api/friend-requests` | self | `canReach` (silent) |
| `POST /api/friend-requests/{id}/accept` | object | the sender |
| `DELETE /api/friend-requests/{id}` | object | exempt (ends contact) |
| `DELETE /api/friends/{userId}` | self | exempt (ends contact) |
| `PUT /api/friends/{userId}/mute` | self | exempt (own setting) |
| `POST /api/friends/{userId}/nudges` | self | the friend |
| `GET /api/friends/nudges` | self | list |
| `POST /api/friends/nudges/{id}/seen` | object | exempt (own notice) |
| `PUT /api/friends/{userId}/goal` | self | the friend |
| `DELETE /api/friends/{userId}/goal` | self | exempt (ends contact) |

All take a full session (anonymous 401), no access token; the service worker caches none. Bodies are strict
(an unknown member is 400); a bad value is 422 `invalid_request`.

## Stored data

`friend_requests`, `friends` (a row per direction, with `muted`), `friend_sharing`, `friend_nudges`, `friend_goals`:
user data of both people, removed with either account; the deletion preview counts `friends`. Never in a personal
export and never restored (the ids are other people of this server); the server backup (a database copy) holds them.

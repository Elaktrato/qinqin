# Group challenges (#334, contract 115)

Time-limited challenges of a group (#313) that members join with **their own target** in one of their own workspaces,
so one challenge mixes languages. Progress is computed on request from each person's event log; clients publish
nothing. Server: `server/internal/challenges` (store, kinds, progress), `server/internal/api/handlers_challenges.go`;
migration 101.

Files: `api.json` (the answers), `kinds.json` (the target kinds, the longest-run and ranking cases).

## Who

- A challenge belongs to a group. Its **group admins** create challenges; **members** too when the group's switch
  `membersCreate` is on (off by default; `PUT /api/groups/{id}/challenge-settings`, group admins only).
- Every challenge route except that switch is gated by the `social` permission (#319). A person whose `social` is
  denied answers 403 and is left out of other people's challenge pages and totals.
- Anyone not an active member of the challenge's group gets 404 for it, like an unknown id.
- The creator or a group admin of the group deletes a challenge (others: 403). There is no editing.
- Joining is opt-in (`PUT …/me`), until the end date; leaving (`DELETE …/me`) is possible at any time.

## A challenge

Name (1–80 characters), start and end (learner dates, inclusive, at most 92 days, the end not before the creator's
today), an optional **shared total** (one count kind and an amount) and the **ranking** switch (off by default). A
group has at most 20 challenges that have not ended (`challenge_limit`, 409). Creating spends the social budget
`challenge` (20 a day).

## Targets and progress

A target is `{workspaceId, kind, amount}` (a course target adds `course` and `unit`; its amount becomes the unit's
position). The workspace must be the caller's (404 otherwise). Kinds (`kinds.json`):

| kind | counts |
|---|---|
| `reviews` | reviews (replaced grades not counted, the Stats rule) |
| `readingMinutes` | reader minutes (the `read` rule's seconds / 60) |
| `lessons` | course steps (the `course` rule: finished lessons, unit tests, section exams), each once |
| `grammarPoints` | distinct grammar lessons run |
| `journalEntries` | distinct journal entries written |
| `streakDays` | the longest run of active learner days (a review or a grammar lesson run) |
| `courseUnit` | the furthest unit reached in the named course, by position |
| `level` | the highest section level reached in any course |

- Count kinds and `streakDays` count only events of the person's own learner days from the start to the end (or
  today), in the target's workspace. Count kinds treat that range as one, so a distinct item counts once.
- `courseUnit` and `level` are states, from every course step up to the end of the end date, also before the start.
  A unit is reached by a finished lesson or a unit test in it; a passed section exam reaches the section's last unit,
  a placement its first. `level` is the last section level at or before the furthest unit.
- A target is **met** when the amount reaches it.

## Who sees what (`GET /api/challenges/{id}`)

- Everyone in the group: the challenge, the number of participants, and the shared total.
- Participants and the group's group admins (`canSeePeople`): each participant's user name, kind, workspace
  language, target, amount, met and rank. Numbers only, never study content.
- The list and the total leave out people the viewer cannot reach (`safety.CanInteract`: a block either way, #329, or
  the contact rule, `directContact`, #330 review authz-2), people whose `social` is denied, and people who left the
  group; the total is the sum over the people the viewer sees. A person left out is not shown without a name either,
  and is not ranked: the more private choice.
- The ranking (when on) ranks a person only among people with the same kind, language and target, by amount, ties
  sharing a rank; without a comparable other the rank is null.

## Notices

`GET /api/challenges` gives each joined challenge a `notice`: `met` once the caller's target is met, else
`endsSoon` from two learner days before the end; null once dismissed with `POST /api/challenges/{id}/seen
{notice}`. Notices are in-app only (a banner); no push or e-mail.

## Routes

| route | answers |
|---|---|
| `GET /api/challenges` | `{groups, challenges, kinds}`: the caller's active groups (`canCreate`) and their challenges |
| `POST /api/groups/{id}/challenges` | 201 `{challenge}`; 403 for a member while the switch is off |
| `PUT /api/groups/{id}/challenge-settings` | `{membersCreate}` |
| `GET /api/challenges/{id}` | `{challenge, total, canSeePeople, people}` |
| `DELETE /api/challenges/{id}` | 204 |
| `PUT /api/challenges/{id}/me` | 204; 422 for a bad target or an ended challenge |
| `DELETE /api/challenges/{id}/me` | 204; 404 when not joined |
| `POST /api/challenges/{id}/seen` | 204 |

Bodies are strict (an unknown member is 400). No route takes an access token; the service worker caches none.

## Stored data

`challenges` and `challenge_members` are user data: a challenge goes with its creator's account and its group, a
target with its person and its workspace (the person leaves the challenge). Never in a personal export, kept on
restore; the server backup holds them. `challenge_group_settings` is server data, removed with the group. Deletion
preview: `challenges` (the challenges the account made).

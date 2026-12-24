# Weekly group board (contract 219)

The members of a group who opt in see each other's week: days active, reviews and study minutes, each a small
leaderboard. Server: `server/internal/groupboard` (who is on a board, the week ranges, the ranking),
`server/internal/api/handlers_group_board.go`; migration 140.

Files: `api.json` (the answers, the week ranges and the ranking cases).

## Who

- Opt-in per person and group, **off by default**. Joining or leaving the board is the person's own switch
  (`PUT /api/groups/{id}/board/me {on}`); nobody else can put them on it.
- **Mutual:** only someone on the board sees the people on it. Everyone else in the group sees only how many people
  are on it (`others`), so they know what joining shows them.
- Leaving the group (or being removed) takes a person off its board; rejoining the group does not put them back. A
  deleted group's board goes with it, and a deleted account leaves every board.
- Both routes are gated by the `social` permission (#319). A person whose `social` is denied answers 403 and is
  left out of other people's boards.
- Anyone not an active member of the group gets 404, like an unknown group.

## What a board shows (`GET /api/groups/{id}/board?week=`)

- `week`: `current` (the default) or `last`; anything else is 400. Each person's week is **their own** learner
  week (`study-day/`): `current` is the Monday of their today up to today, `last` the Monday to Sunday before it.
  Each row names its `from` and `to`.
- Per person: user name, `daysActive`, `reviews` and `studyMinutes`, the rules of the friends' shared week
  (`friends/README.md`, "The shared view"): a day counts when any study event falls on it, reviews leave out
  replaced grades, study minutes are the review times capped at 60 s each plus finished course lessons (at most 30 min each,
  `goals/`). Numbers only, never study
  content, languages or workspaces.
- `ranks` gives a rank per measure (`days`, `reviews`, `minutes`), highest first. Ties share a rank and the next
  rank skips them (1, 1, 3). An amount of zero has no rank (null): nobody is ranked for nothing.
- Left out (not shown, not ranked, not counted in `others`): people the viewer cannot reach (`safety.CanInteract`: a
  block either way, or the contact rule `directContact`), people whose `social` is denied, people who are no longer
  active members. The ranking is over the people the viewer sees.

## Routes

| route | answers |
|---|---|
| `GET /api/groups/{id}/board?week=current\|last` | `{on, week, others, people}`; `people` is empty while the caller is not on the board |
| `PUT /api/groups/{id}/board/me` | `{on}` → `{on}`; 422 without `on` |

No route takes an access token; the service worker caches neither. The data (who is on which board) is never part of
a personal export and is kept on restore.

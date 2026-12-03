# Group activity feed (#335, contract 116)

A light feed of what group members achieved, to keep each other going. **Milestones only, opt-in per person and per
kind, all off.** One reaction (👏), no comments (comments belong to journal sharing, #59). Builds on groups
(`groups/`, #313), permissions (`group-permissions/`, `shareActivity`), safety (`safety/`, #329) and the milestone
catalogue and its seen rows (`milestones/`, #94/#225). Server: `server/internal/activityfeed`,
`server/internal/api/handlers_activity.go`, migration 102. Web: `apps/web/src/lib/activityfeed/`.

Fixture: `api.json` (the kinds, the limits, every answer, the preview rule).

## Items

Items are never stored. They are read on request from the person's **seen milestone rows** (`milestone:<id>` keyed
rows of any workspace, live, with a real `reachedDay`) and their **published shared decks** (#142):

| kind | source |
|---|---|
| `streak` | `streak:<n>` with n ≥ 7 (`streak` holds n) |
| `unit` | `course-unit:<course>:<unit>` (`course`, `part`: the unit's title) |
| `section` | `course-section:<course>:<section>` (`part`: the section's title), `course-graduated:<course>` (`part` null) |
| `level` | `level-complete:<levelDeckId>` (`level`, `scheme`: the installed scheme's level whose `ownedLevelDeckId` it is, `decks/system-deck-ids.json`) |
| `deck` | a published shared deck of the person that is server-wide or published to this group and not hidden by a moderator (`deck`; the day is its publication day) |

- Only days within the last 30 days by the server's date (up to tomorrow) show. Newest day first, then user name,
  then id; at most 100 items.
- Every other family (reviews, words, characters, days active, reading hours, journal entries, `streak:3`) is never
  shared. A course or level the server cannot name (not installed) is left out.
- An item shows its day, the workspace's language and the titles; never a time, a count or study content.
- `id` is `m:<workspaceId>:<milestone id>` or `deck:<shared deck id>`; reactions are kept by the author and the id.

## Sharing

`{kinds: {streak, unit, section, level, deck}, groups: [groupId]}`: everything off and no group until the person
switches them on. Groups must be the person's active memberships (else 422). Leaving a group or being removed drops it
from the person's groups (rejoining does not bring it back); deleting a group drops it from everyone's.

The **preview** (`GET /api/groups/{id}/activity/preview`) lists every item of the caller's of every kind, as that
group would see it; the web shows those whose kind is switched on in the form (`api.json` `visible`), so the preview
is exactly what the group will see once saved with that group on.

## Who sees what

A group's feed (`GET /api/groups/{id}/activity`, active members only; else 404) lists the items of every active member
who shares with the group, of the kinds they switched on, and who is in the caller's reach: both people's
`shareActivity` is allowed and #329's `CanInteract` holds (no block either way, the `directContact` rule). The
caller's own items are listed too when they share with the group.

## Reaction

`PUT /api/groups/{id}/activity/reaction {userId, item, reacted}` → `{reactions, reacted}`. One per person and item
(repeating is a no-op), not on one's own item (422). The item must be in the author's shared items of that group and
the author in reach (else 404, also across a block). The count is everyone's reactions (it names nobody). No budget.

## Safety

Report and Block name the person (`PersonSafety`, report kind `user` with the group's id); an item has no text of its
own, so the reserved `feedItem` kind stays unused. The feed and the reaction are declared social routes with block
probes.

## Routes

All `accUser`, no access tokens, gated by `shareActivity` (403 `permission_denied`), never cached by the service
worker.

| route | answer |
|---|---|
| `GET /api/activity/sharing` | `{sharing}` |
| `PUT /api/activity/sharing` | `{sharing}` (both members required; strict body) |
| `GET /api/groups/{id}/activity` | `{items}` |
| `GET /api/groups/{id}/activity/preview` | `{items}` |
| `PUT /api/groups/{id}/activity/reaction` | `{reactions, reacted}` |

## Stored data (migration 102)

`activity_sharing` (the switches), `activity_groups` (the groups shared with), `activity_reactions` (`target_id` the
author, `item_id`, `user_id` the reactor). All user data: removed with the account (a reaction with either person),
never in a personal export, kept on restore; the server backup is the database copy. Reactions stay when an item
leaves the window or its kind is switched off.

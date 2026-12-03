# Safety for the social features (#329, contract 100)

Blocking, reporting, moderation and rate limits: the protection every social feature builds on (friends #236, shared
decks #142 and ratings #336, journal sharing #59, the shared library #322, shared notes #332, dictionary corrections
#333, challenges #334, the activity feed #335). Server: `server/internal/safety` (the rules and the store),
`server/internal/api/handlers_safety.go` (routes) and `server/internal/api/safety_social.go` (the social guard and the
budgets); migration 089.

Files: `rules.json` (reasons, actions, kinds, limits, budgets), `interact.json` (who may reach whom), `safety.json`
(the answers).

## Blocking

- A user blocks a person they can **already see**: a group admin of a group they are in (or were asked to join),
  a member or requested member of a group they are a group admin of, anyone for a server admin, and anyone a later
  feature names (friends, people whose shared content they saw; `safety.Acquaintance`). Anyone else, oneself
  excepted, answers **404** like an unknown id: the blocked list shows names, so a block by a guessed id would
  reveal them. Blocking oneself is 422.
- A block works **both ways** and is **silent**: neither person reaches the other (requests, nudges, comments,
  shares, challenges) or sees what the other shared, and nothing tells the blocked person.
- Blocks stay when the two stop sharing a group. Unblocking is always possible (`DELETE`, 204 even without a block).
- Blocking is not audited and not rate limited (a private choice; a pile-on victim must block many quickly).

## Who may reach whom: `safety.CanInteract` (`interact.json`)

The one decision every social feature makes before one person reaches another or sees what the other shared. It is
false when either account is missing or **disabled** (suspended), when **either blocks the other**, or when the
**contact rule** refuses it. Oneself is always allowed.

**The contact rule** is #319's key `directContact`, shipped with the first social routes (#236, friends): a person
whose groups deny it reaches, and is reached by, only the group admins of their own active groups (and the members of
groups they lead) and server admins. The rule is in `CanInteract` and replayed by `interact.json`.

The API answers a refused interaction **404 `not_found`**, exactly like an unknown person or object.

## For later social features (the guard)

Every route by which one person reaches another, or sees what another shared:

1. **Declare it** in `socialRoutes` (`server/internal/api/safety_social.go`) with how it finds the other person.
   `TestEverySocialRouteIsDeclared` fails on an undeclared route whose path holds a social segment (`friends`,
   `friend-requests`, `nudges`, `shared`, `share`, `shares`, `comments`, `ratings`, `feed`, `challenges`,
   `corrections`, `messages`, `peers`, `follow`, `followers`, `reactions`, `shared-decks`, `activity`, `avatars`;
   segments are compared whole); a route that connects nobody is exempted in `notSocial` with its reason.
2. **Check** on every successful answer: `requireInteract(w, r, me, other)` for one other person; for a list that
   names other people `reachOf(r, me)` and leave out everyone its `ok(id)` refuses (blocks and the contact rule,
   #330 review authz-2; `safety.NotBlockedSQL` may narrow the SQL first). `blockedPeers(r, me)` alone covers only
   blocks: use it only where the contact rule is checked another way. A declared route that answers below 400
   without either check trips the guard: a log line in production, a 500 and a failed package run in the api tests.
3. **Probe it**: add a probe to `blockProbes` (`server/internal/api/handlers_safety_test.go`) that calls the route
   across a block and expects the refusal; `TestEverySocialRouteHasABlockProbe` fails on a declared route without
   one.

Content a moderator hid is left out for everyone but its owner (shown as hidden) and moderators
(`safety.NotHiddenSQL(kind, idColumn)` or `safety.IsHidden`). Deleting content calls `safety.ForgetContent` in the
same transaction. A reportable kind registers itself (`safety.RegisterKind`, a name from `reservedKinds`, with a
`Lookup` that gives the owner, the group and whether the viewer sees the item). A social action spends its daily
budget with `socialBudget(w, userID, action)`. `rules.json` `kinds` is checked against the server with every feature
linked in (`internal/api` `TestSafetyRulesFixtureKinds`); the safety package's own tests register a test-only kind
(`RegisterTestKind`), never a feature's name. Every sharing dialog says exactly who will see what.

## Reports

- `POST /api/safety/reports` `{target: {kind, id}, reason, note?, groupId?}`. `kind` is `user` (the id is the
  account's) or a registered content kind (`rules.json` `kinds`: `journalShare` and `journalComment` since #59, `book` since #322, `note` since #332, `correction` since #333, `deck` since #142, `deckComment` since #336); `reason` one of `rules.json` `reasons`; `note` up to 1,000 characters of
  plain text (line breaks allowed, no other control characters).
- The answer is **202 `{}` whether or not the report was stored**: a report never confirms that an id exists. It is
  stored only for a person the reporter can see (as for blocking) or content the kind says the reporter sees, never
  about oneself, and once per reporter and target while open. `groupId` is kept when reporter and person are both
  active members of it; a content report takes the content's own group.
- 422 `invalid_request` for an unknown kind or reason or a bad note; 429 `rate_limited` past the daily budget (20).

## Moderation

- **Server admins** see every report (`GET /api/admin/reports?status=open|closed`, at most 200, newest first) with
  the **reporter** (null once the reporter's account is gone).
- **Group admins** see the reports filed in their group (`GET /api/groups/{id}/reports`): **never the reporter**,
  and **never a report about themselves** (it answers 404 to them like an unknown one; the server admins have it).
- **Actions** `POST …/reports/{id}/actions` `{action, message?}` close the report (`status` closed, `resolution` the
  action) and answer it:

  | action | server admin | group admin | effect |
  |---|---|---|---|
  | `dismiss` | yes | yes | nothing else |
  | `hide` | yes | yes | content only (422 for a person): hidden from everyone but its owner and moderators, kept for review |
  | `unhide` | yes | yes | lifts a hide: a server admin's every hide of the item; a group admin's only the hide made from that group's queue (403 `forbidden` when the item is hidden by the server's administration or another group only) |
  | `warn` | yes | yes | a warning to the reported person: the reason and an optional message (up to 500 characters) |
  | `suspend` | yes | 403 | disables the account (sessions and tokens revoked); 403 for an administrator |

- **A hide belongs to the scope that made it** (#330 review authz-3): the server's administration or one group. An
  item carries at most one hide per scope, and any of them keeps it hidden for everyone (content shared with
  several groups included). A report answers `hidden` (any hide) and `hiddenHere` (a hide this queue may lift: in the
  server's queue any hide, in a group's queue that group's own); the web offers **Show again** only for `hiddenHere`.
  A deleted group's hides stay until a server admin lifts them.
- **The reporter is never shown to the reported person**: a warning names its reason and who gave it (`source`
  `server`, or `group` with the group), never the report or its author.
- **Warnings** `GET /api/safety/warnings` (the caller's unseen ones) and `POST /api/safety/warnings/{id}/seen` (204;
  another's answers 404). The web shows each once as a banner.

## Rate limits (`rules.json` `throttles`)

Per user and per day, as in-memory buckets (the day's allowance at once, refilling evenly over a day; a restart
refills them): `friend-request` 20, `nudge` 20, `comment` 100, `share` 50, `publish` 10, `report` 20, `suggest` 30 (dictionary corrections, #333). Each is the
named throttle `social-<action>` in `internal/metrics`' throttle names. Past it: 429 `rate_limited` with
`Retry-After`.

## Routes

| Route | Access | Owner |
|---|---|---|
| `GET /api/safety/blocks` | user | self |
| `POST /api/safety/blocks` `{userId}` | user | self |
| `DELETE /api/safety/blocks/{userId}` | user | self (only the caller's rows) |
| `POST /api/safety/reports` | user | self |
| `GET /api/safety/warnings` | user | self |
| `POST /api/safety/warnings/{id}/seen` | user | object |
| `GET /api/admin/reports` | admin | admin |
| `POST /api/admin/reports/{id}/actions` | admin | admin |
| `GET /api/groups/{id}/reports` | group-admin | group |
| `POST /api/groups/{id}/reports/{reportId}/actions` | group-admin | group |

No route takes an access token; the service worker caches none.

## Audit

`report_created` (the reporter as actor, no target; `reportId`, `kind`, `reason`) and `report_action` (the moderator,
the reported person as target; `reportId`, `to` = the action, `groupId` for a group admin's). New detail keys
`reportId` and `kind`. Never a note or a message. Blocking is not audited.

## Stored data

- `user_blocks` (personal data of the blocker): removed with either account; listed in the personal export's
  `account.json` (`blocks`: the username and when, for information); a restore never re-creates blocks (another
  server's ids are other people).
- `safety_warnings` (personal data of the warned person): removed with the account; listed in `account.json`
  (`warnings`); never restored. The moderator's deletion clears the author.
- `reports` and `hidden_content` (server data): reports about a deleted account go (with the hidden marks they
  set); reports by a deleted account stay without the reporter; a moderator's deletion clears them as the
  resolver. A deleted group leaves its reports and warnings with the server admins. Content deleted the normal way
  takes its hidden mark and its reports (`ForgetContent`). The server backup holds all four (a copy of the database).
- The deletion preview counts `blocks` and `warnings`.

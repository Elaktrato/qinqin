# User groups and group admins (#313, contract 91)

Groups of users on one server: a family, a class, a book club, a team. They are the base for permissions per group
(#319), defaults (#314), the user overview (#315), group dictionaries (#318), classes (#187: a class is a group, the
teacher its group admin), friends (#236) and sharing (#59, #142). Server: `server/internal/groups` (model and
authorization helpers), `server/internal/api/handlers_groups.go` (routes); migration 079.

Files: `roles.json` (what each role may do, replayed against the server and read by the web), `groups.json` (the
answers), `reauth.json` (when the server administrator re-authenticates).

## The model

- **A group** has a name (1–80 characters, unique case-folded), a description (up to 500), `locked` (members cannot
  leave) and `allowNewAccounts` (the group admins' invites may create accounts; only the server administrator sets
  it, default off).
- **A membership** is `(group, user, role, status)`: role `member` | `groupAdmin`, status `pending` (a group admin
  asked; the person has not accepted) | `active`. A user can be in several groups; a group has any number of group
  admins (several are normal, none is possible: see the delete rules).
- **Join order:** activating a membership takes the next value of one server-wide counter (`join_seq`, not in the
  answers). Defaults (#314) apply in this order; `joinedAt` is the time, which can tie.

## Roles

| | server admin | group admin | member | pending | anyone else |
|---|---|---|---|---|---|
| see the group: name, description, lock, member count, group admins' usernames | admin routes | yes | yes | yes | 404 |
| accept a request | — | — | — | yes | 404 |
| leave (a pending person: decline) | — | yes, unless the last group admin | yes, unless locked | yes | 404 |
| see the members: usernames, roles, states, join dates | yes | yes | 403 | 404 | 404 |
| ask an existing account to join, by exact username | adds at once | pending until accepted | 403 | 404 | 404 |
| remove a member or withdraw a request | anyone | plain members only | 403 | 404 | 404 |
| change the description, lock or unlock | yes | yes | 403 | 404 | 404 |
| the group's invite links: make, list, revoke | `/api/admin/invites` with `groupId` | yes | 403 | 404 | 404 |
| rename, allow new accounts, make or remove group admins, delete | yes | — | — | — | — |

`roles.json` pins the answers per role; the authorization matrix (`auth/permissions.json`, owner `group`) proves
for every route that a group admin of one group gets 404 at any other group and a plain member 403 on every
group-admin route.

**What a group admin never reaches:** server settings, other groups, anyone's account, roles, passwords, two-step
sign-in or deletion, and any member's decks, journal or history: no group route returns study data. The user
overview (#315) will add numbers only.

**Server administrators** manage every group through `/api/admin/groups`. The member and group-admin routes are
membership-scoped: a server administrator who is not in the group gets 404 there like anyone else.

## Rules

- **Asking to join:** a group admin asks an existing account by its exact username (case-folded); the person sees
  the request in `GET /api/groups` and accepts or declines. An unknown or disabled username answers 404
  `not_found`. A server administrator's add is active at once.
- **Leaving:** a member of a locked group gets 409 `group_locked`; the last active group admin gets 409
  `last_group_admin` (the server administrator names another one, or deletes the group). A group admin may leave a
  locked group while another group admin remains. A request can always be declined.
- **Removing:** a group admin removes plain members and withdraws requests; another group admin is 403
  `forbidden`, themselves 409 `self_target` (leave instead). The server administrator removes anyone, the last
  group admin included.
- **Invites** are ordinary invites (`auth/invites.json`: hashed, counted, single answer `403 invite_invalid` for
  every bad one) that also name a group:
  - signed in, `POST /api/groups/join` with the token makes an active membership (the person chose to use it);
    `POST /api/groups/join/check` shows the group first and spends nothing. A plain invite joins no group (403).
  - registering with a group invite (`POST /api/auth/register` `invite`) creates the account in the group, while
    registration is not closed and the invite can create accounts: the group allows new accounts, or a server
    administrator made the invite. Checked at every use, so switching it off stops the links at once.
  - a group invite works only while its creator is an active server administrator or an active group admin of its
    group: stepping down ends one's links (they list as `inactive`).
  - a group invite must expire, in 1–90 days (default 7).
  - links: `joinPath` `/groups#join=<token>` for people with an account, `registerPath` `/register#invite=<token>`
    when the invite can create accounts (else null).
- **Audit** (`auth_audit`, detail `groupId`, never the group's name): `group_created`, `group_updated` (`field`,
  and `enabled` for `locked` and `allowNewAccounts`), `group_deleted` (`count` of memberships), `group_member_added`
  (`to`: the role), `group_role_changed` (`to`), `group_member_requested`, `group_member_accepted`,
  `group_member_declined`, `group_member_joined` (through an invite), `group_member_left`, `group_member_removed`,
  `group_invite_created`, `group_invite_revoked`.

## Delete rules

- **A group deleted** (server administrator; typed name and re-authentication): its memberships and invites go in
  the same transaction, and with them the group's library shares (a book shared with no other group loses its
  reports and hidden marks) and the journal share targets naming the group (the shares keep their other targets).
- **A member's account deleted:** their memberships and requests go, and the invites they made. A group whose last
  group admin goes stays without one; `adminCount` 0 shows it to the server administrator.
- **The deletion preview** counts `groups`: the memberships and requests that end.

## Backups

- **Server backup:** the database snapshot holds groups, memberships and group invites.
- **Personal backup:** `account.json` `groups` lists the memberships by name, role, status and `joinedAt`, for
  information only; a restore never changes memberships (`backup/README.md`).

## Routes

| Route | Access | Answer |
|---|---|---|
| `GET /api/groups` | user | `my_groups`: requests first, then by name |
| `POST /api/groups/join/check` | user | `join_check` (client throttle) |
| `POST /api/groups/join` | user | `join` (`joined` false when already active; nothing spent) |
| `GET /api/groups/{id}` | user, member or pending | `view` |
| `POST /api/groups/{id}/accept` | user, member or pending | `view` |
| `POST /api/groups/{id}/leave` | user, member or pending | 204 |
| `PATCH /api/groups/{id}` | group-admin | `edit` (`description`, `locked` only; strict body) |
| `GET /api/groups/{id}/members` | group-admin | `members` (group admins first) |
| `POST /api/groups/{id}/members` | group-admin | `add_member` (201 new, 200 already in; client throttle) |
| `DELETE /api/groups/{id}/members/{userId}` | group-admin | 204 |
| `GET /api/groups/{id}/invites` | group-admin | `invites` |
| `POST /api/groups/{id}/invites` | group-admin | `create_invite` |
| `DELETE /api/groups/{id}/invites/{inviteId}` | group-admin | 204; another group's invite 404 |
| `GET /api/admin/groups` | admin | `admin_list` (by name) |
| `POST /api/admin/groups` | admin | `admin_create` |
| `GET /api/admin/groups/{id}` | admin | `admin_get` |
| `PATCH /api/admin/groups/{id}` | admin | `{group}` like `admin_create`; `reauth.json` |
| `DELETE /api/admin/groups/{id}` | admin | 204; `confirm` the name, re-authentication |
| `PUT /api/admin/groups/{id}/members/{userId}` | admin | `admin_set_member` (201 new, else 200); `reauth.json` |
| `DELETE /api/admin/groups/{id}/members/{userId}` | admin | 204; re-authenticated (`auth/admin-reauth.json`, #367) |
| `GET /api/admin/users/{id}/groups` | admin | `admin_user_groups` |

No group route takes an access token (403 `token_not_allowed`), and the service worker caches none.

Errors: 404 `not_found` (no such group, or not yours; no such member, user or invite), 403 `forbidden` (a plain
member on a group-admin route; a group admin removing a group admin), 409 `group_name_taken`, `group_locked`,
`last_group_admin`, `self_target`, 422 `invalid_request` (a name or description out of range, an unknown role),
`invalid_invite`, `confirm_mismatch`, and the re-authentication codes (`auth/README.md`).

## For the features that build on groups

`internal/groups`: `StandingOf` (a user's place in a group: the first check of every group route),
`ActiveMemberships` (in join order: #314's precedence, #319's "granted if any group allows it"),
`IsGroupAdminOf` (an active group admin of a group in which the user is an active member: #315's overview,
#187's teacher), `ViewFor`, `GroupsOfUser`. In the API, `requireGroup` and `requireGroupAdmin`, and the route
owner `group` with access `user` or `group-admin`.

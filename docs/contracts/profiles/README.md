# Profiles: your page, another person's page, and who sees each part (#364, contract 146)

A profile is one person's page on this server: what they write on it, the numbers #236 already computes (streak,
today's goal, this week, the course), and the groups the viewer already sees them in. **Each part has its own
audience**, and **nobody sees more after this contract than before it**: the parts start at "only me", and today's
friend switches keep meaning "friends". Server: `server/internal/profiles` (the audience rule, the relation, the
store), `server/internal/api/handlers_profiles.go`; migration 116. Web: `apps/web/src/lib/api/profiles.ts`,
`apps/web/src/lib/profiles/`, `/profile`, `/profile/edit`, `/profile/privacy`, `/people/<id>`.

Files: `audience.json` (the audiences, relations, parts, defaults and the visibility cases), `api.json` (the answers
and limits).

## Audiences and relations

| audience | stored | who sees the part |
|---|---|---|
| `me` | 0 | the person alone (the default of every part) |
| `friends` | 1 | their friends (#236's switch "on") |
| `groups` | 2 | friends, and the group admins and members their groups already show them |
| `everyone` | 3 | everyone who can open the profile: also the other side of an open friend request |

A stored value out of range reads as `me`. The viewer's **relation** to the owner: `self`; `friend`; `group` (one of
them is an active group admin of a group the other is an active member of: exactly the people #313 shows each other,
never two plain members); `requester` (an open friend request either way, not older than 30 days); `none`. A part is
shown when `self`, or `friend` and audience ≥ `friends`, or `group` and ≥ `groups`, or `requester` and `everyone`.
**`none` cannot open the profile at all** (404 like an unknown id), so a profile is never found by an id alone and
nobody can browse a list of people. Before the relation, the server checks #236's `canReach` (#329's blocks, disabled
accounts, the contact rule, and the owner's `social` permission): out of reach is 404 too.

## Parts

| part | what |
|---|---|
| `about` | the name, the photo, the about text, the face colour, the joined month and the languages shown |
| `streak`, `goal`, `week`, `course` | #236's shared numbers (`friends/README.md` "The shared view"), computed on request |
| `shared` | the decks and named mnemonics the person shared (#364 part 2, contract 152), as `sharedItems` |

**The Shared part** (`sharedItems`, null while the audience keeps it from the viewer): `{decks, notes, noteCount}`. The
decks are the person's published decks that the viewer sees in the shared-deck listing (`shared-decks/`: no group or
a group the viewer is an active member of, never a hidden one), newest first, at most 10; the notes are their **named**
mnemonics (an anonymous one is never on a profile, also not on the owner's own page) that the viewer sees
(`shared-notes/` "Who sees a note", never a hidden one; both need `shareNotes`), most votes first, at most 5, each as
`{id, entryId, headword, votes}` (the entry shows the text), and `noteCount` counts them all. The preview has no real
viewer: it lists only the server-wide items. Nothing new is shown: every item is one the viewer already sees in the
shared lists, and the part starts at "only me".

The user name is always shown to whoever can open the profile. **Groups you share** lists the active groups of both in
which one of them is a group admin (what #313 shows them already); the owner sees all their active groups; the preview
shows none. `groupRequests` (default `true`, today's rule): the person appears among the friend candidates of the
group admins and members their groups show them (`GET /api/friends/candidates`, `POST /api/friend-requests {userId}`);
`false` leaves them out, and only someone who knows the exact user name or email can ask.

Today's `PUT /api/friends/sharing` keeps working: a switch turned off sets the part to `me`, a switch turned on sets it
to `friends` or keeps a wider audience; `GET /api/friends` shows a friend every part shared with friends or wider.

## What a person writes

`name` (0–40 characters after trimming, no control characters; empty: the user name is shown), `about` (0–160, line
breaks kept, no other control characters), `tint` (0–3, one of the four face tints every theme has; null: chosen from the name), `languages` (codes of the
person's own workspaces, no repeats, at most 12). The user name itself does not change here.

## Routes

| Route | Answer |
|---|---|
| `GET /api/profile` | `{profile, privacy, workspaceLanguages}`: the caller's own page (every part), their audience table, the languages they may show |
| `PUT /api/profile {name, about, tint?, languages}` | the same answer; 422 `invalid_request` for a value out of range |
| `PUT /api/profile/privacy {about, streak, goal, week, course, shared?, groupRequests}` | `{privacy}`; every member required but `shared` (absent: the stored audience stays); an audience is a name above (else 422) |
| `GET /api/profile/preview?as=friend\|group\|requester` | `{profile}`: the caller's page as that relation sees it (400 for another `as`) |
| `GET /api/people/{id}` | `{profile}`: another person's page as far as their audiences allow; 404 for unknown, out of reach or not linked |

All need a full session (anonymous 401), no access token; the service worker caches none. Bodies are strict (an
unknown member is 400). `GET /api/people/{id}` is gated by #319's `social` and declared social (#329's guard, with a
block probe); the caller's own routes reach nobody and are not gated.

## Stored data

`friend_sharing` (migration 092) holds the audiences in its `streak`, `goal`, `week`, `course` columns, the new
`about` and `group_requests` (migration 116) and `shared` (migration 121, default 0). `profiles`: name, about, tint, languages; user data, removed with the
account. Both are in the personal export's `account.json` (`profile`, `backup/README.md`) for information only and
never restored: what other people see changes only by the person's own hand. The languages shown are those of the
person's current workspaces (a deleted workspace's language leaves the profile).

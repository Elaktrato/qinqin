# Shared mnemonics and notes (#332)

A learner publishes a mnemonic or note on a dictionary entry to the **whole server**, to **one of their groups** or
to **all their groups** (#361),
with their name or **anonymously**; others upvote it and copy it into their own personal note (`notes/`). Gated by
the permission key `shareNotes` (`group-permissions/`); the routes that reach another person go through #329's social
guard (`safety/`). Fixtures: `api.json` (answers, limits), `rules.json` (text, language, order, copy).

## Who sees a note

- Its author, always (a moderator's hide shows as `hidden: true`, to the author only).
- Anyone else when no moderator hid it, it is server-wide (`group: null`, `allGroups: false`), both are active
  members of its group, or it is for all the author's groups (`allGroups: true`, `group: null`) and both are active
  members of one group (decided when it is read: leaving the shared group hides it),
  the two may interact (`safety/` `CanInteract`; a block also hides anonymous notes) and `shareNotes` is allowed for
  both. Otherwise the note is not listed and every route about it answers 404.
- **Anonymous:** `author` is `null` for every other user. The server stores the author (edits, withdrawing, account
  deletion, moderation) and never sends it to anyone else. Reports about an anonymous note go to the **server
  administrators only** (whose queue names the reported person); reports about a named group note go to the group's
  admins as well; reports about a server-wide note or a note for all groups to the server administrators.
- `allGroups` together with `groupId` is 400.

## Routes (all signed in, no access tokens)

| route | what |
|---|---|
| `GET /api/entries/{id}/shared-notes` | `{notes}` the caller sees on the entry, at most 200: most votes first, then newest, then the higher id. Unknown entry: 404 |
| `POST /api/entries/{id}/shared-notes` `{text, language, groupId?, allGroups?, anonymous}` | publish (201, the note); at most 5 per author and entry (422); a group the caller is not an active member of: 404; spends the social budget `publish` |
| `PUT /api/shared-notes/{id}` `{text, language, groupId?, allGroups?, anonymous}` | edit one's own note (another's: 404); votes stay |
| `DELETE /api/shared-notes/{id}` | withdraw one's own note (204) with its votes, reports and hidden mark |
| `PUT /api/shared-notes/{id}/vote` `{voted}` | upvote or take it back: `{votes, voted}`; one vote per person; one's own note: 422 |
| `GET /api/shared-notes?workspace=<id>` | `{notes}`: the notes **other people** shared on the entries of the caller's live word cards in that workspace (#364 part 2, the Community Shared tab's "Mnemonics for your words"), each note as above plus `headword` (the word as the caller's card writes it); only notes the caller sees, authors in reach; at most **20**, most votes first, then newest. A workspace that is not the caller's: 404; none or not a number: 400 |

Bodies are strict (an unknown member is 400). Vote counts are visible to everyone who sees the note.

## Text and language (`rules.json`)

- Plain text with line breaks only: `\r\n` and `\r` become `\n`; surrounding whitespace (Unicode `White_Space`) is
  trimmed; any other control character but tab is refused; empty is refused; at most **1000 code points**. Clients
  render it as text (`white-space: pre-wrap`), never as HTML.
- `language`: the language the note is written in, a lowercase tag `^[a-z]{2,3}(-[a-z0-9]{1,8})*$` of at most 35
  characters. Clients show the notes in their interface language first, keeping the server's order inside each part
  (`order`).

## Copy into my note

The client appends the shared text to the personal note (a blank line between) or starts the note with it (`copy`),
under the personal note's cap, and keeps the shared note's id in the note row's member `copiedFrom` (`notes/`: unknown
members are kept verbatim). The copy belongs to the learner and stays when the original goes.

## Offline

The service worker keeps the list per credential like the entry (`pwa/`), so an entry seen once shows its shared
notes offline.

## Data

`shared_notes` (migration 096; `all_groups`, migration 111) and `shared_note_votes` (migration 096) are user data: removed with the author (with every vote on
their notes and the notes' reports and hidden marks) and with the voter; a group's notes go with the group. Never in
a personal export (shared on this server, with other people's votes); kept on restore. Deletion preview:
`sharedNotes`.

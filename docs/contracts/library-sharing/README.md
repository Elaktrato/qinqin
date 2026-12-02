# Shared reading library (#322)

A learner shares a book or text of their library with groups they are an active member of; the groups' active
members read it with every reader feature. Gated by the permission key `shareTexts` (`group-permissions/`); every
route that reaches another person goes through #329's social guard (`safety/`). Fixture: `api.json`.

## Linked copies

A member opens a shared book (`POST /api/library/shared/{id}/open {workspace}`) and gets their own **linked copy**: an
ordinary library book (`reader/` library answers) in one of their workspaces of the book's language, with
`source: "shared"` and `sourceId` the original's id. Its position, bookmarks and highlights are the member's own; it
has no text of its own: its chapters are the original's, read while the share reaches the member. One copy per
workspace (opening again answers it, 200). The text is stored once, under the owner, and counts to the owner's quota.

## Who sees a shared book

A book is shared with a member when a share of it names a group where both the member and the owner are active
members, no moderator hid it (content kind `book`, the original's id), the two may interact (`safety/` `CanInteract`)
and `shareTexts` is allowed for both. Otherwise the book is not listed, it does not open (404), and an existing copy
answers 404 for its chapters and is left out of the library list. Revoking (a `PUT` without a group, `DELETE`, a group
admin's removal, deleting the book) deletes the copies of everyone who lost it, with their bookmarks and highlights;
copies that lost their book otherwise (leaving a group, a deleted account) go when the member next lists shared
books.

## Routes

| route | what |
|---|---|
| `GET /api/library/books/{id}/share` | the caller's own book's share (`share`, or `null`) |
| `PUT /api/library/books/{id}/share` `{groups: [{id, highlights}]}` | share with exactly these groups (at most 20; an empty list stops); a group the caller is not an active member of is 404; adding a group spends the social budget `share` |
| `DELETE /api/library/books/{id}/share` | stop sharing (204) |
| `GET /api/library/shared` | `{withMe, mine}`: books shared with the caller (each with the groups it is seen through, `admin` when the caller is a group admin there, and the caller's `copies`) and the caller's own shared books |
| `POST /api/library/shared/{id}/open` `{workspace}` | the caller's linked copy (201 made, 200 already there; 422 `language_mismatch`) |
| `GET /api/library/books/{id}/shared-highlights` | the group highlights on the caller's book (own text or copy) |
| `PUT /api/library/books/{id}/shared-highlights` `{show}` | whether the caller's own highlights on it show to the groups; answers as `GET` |
| `DELETE /api/groups/{id}/shared-books/{bookId}` | a group admin removes a book from their group (204; not gated by `shareTexts`) |

## Group highlights (off by default)

Off twice: the sharer switches `highlights` on per group, and each reader chooses to show their own highlights and
notes on that book (`show`). A highlight is listed (with its author) to a viewer when the sharer allows highlights in
a group where both are active members, its author chose to show theirs, and the two may reach each other; never the
viewer's own; at most 2000 per answer, in reading order. `enabled` says whether any of the viewer's groups allows
them.

## Copyright

The person who shares is responsible for having the right to share the text; the share panel says so. A group admin
removes a book from their group; a server admin hides a reported book (`safety/` moderation).

## Data

`library_shares` and `library_share_readers` (migration 095) are removed with their user and with the shared book;
they are never in a personal export (links to people of this server). A member's copy is exported as metadata
without text and is not restored (a restore skips a book without text).

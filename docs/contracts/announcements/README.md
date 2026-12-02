# Announcements to everyone or a group (#320, contract 97)

A message from the server administrator (planned maintenance, a new course) or from a group's group admins (a class
note), shown as a dismissible banner at the top of the app. Server: `server/internal/announcements` (model, audience,
dismissal, the email run), `server/internal/api/handlers_announcements.go` (routes); migration 085.

Files: `announcements.json` (the answers), `visibility.json` (who sees what, when), `body.json` (the body's format).

## The model

- **An announcement** has a title (1–120 characters, no control characters), a body (1–2,000 characters of plain
  text; line breaks and tabs allowed), the main text's language `lang` (a language tag as the interface language
  setting), up to 8 `translations` into other languages (`{lang, title, body}`, never the main language twice), a
  `severity` `info` | `important`, `startsAt` (default: now) and an optional `endsAt` (after the start). Times are
  RFC 3339, stored and answered in UTC to the second.
- **Owner:** `group` null is the server's announcement (written by a server administrator, `audience` `all` or
  `groups` with `groups` naming 1–50 groups). A group's own announcement (`group` set) is written by one of its group
  admins; its audience is exactly that group, and it belongs to the group, not to its author: any group admin of the
  group edits or deletes it.
- **Limits:** 200 server announcements, 50 per group (409 `announcement_limit`).

## Who sees what

Resolved at read time (`visibility.json`): an announcement is **listed** for a signed-in user once it has started and
its audience is `all`, or the user is an **active** member of one of its groups now. Joining a group later shows its
announcements, leaving hides them; a person only asked to join (pending) sees none. A server administrator sees
announcements as a reader only through their own memberships.

- `active`: started and not ended (`endsAt` is exclusive).
- **The banner** shows the listed announcements that are active and not dismissed, important ones first, then the
  newest start. Dismissing is per user and final for that announcement (`POST /api/announcements/{id}/dismiss`, 204;
  again: 204; an announcement the caller does not see: 404 like an unknown id).
- **The sign-in page** (`GET /api/announcements/public`, no session) lists only active, important announcements to
  everyone: a group's announcement never reaches someone signed out.
- A reader's item names where it comes from (`group`: the group's id and name, or null for the server), never the
  author. `GET /api/announcements` holds at most the 50 newest started announcements, current and past.
- **Language:** the app shows the translation whose tag the interface language falls back to (`de-AT` → `de`,
  `zh-Hant-TW` → `zh-Hant` → `zh`), else the main text.

## The body

Plain text (`body.json`). Nothing is interpreted except `http://` and `https://` addresses, which the app shows as
links (new tab, `rel="noopener noreferrer nofollow"`). HTML and Markdown are shown as typed. Clients build text nodes
and link elements; they never insert the body as HTML.

## Routes

| Route | Who | Notes |
|---|---|---|
| `GET /api/announcements` | signed in | what the caller sees, with `active` and `dismissed` |
| `POST /api/announcements/{id}/dismiss` | signed in | 204; not visible: 404 |
| `GET /api/announcements/public` | anyone | the sign-in page's |
| `GET\|POST /api/groups/{id}/announcements` | the group's group admins | the group's own; a member 403, anyone else 404 |
| `PATCH\|DELETE /api/groups/{id}/announcements/{announcementId}` | the group's group admins | another group's or the server's: 404 |
| `GET\|POST /api/admin/announcements` | server administrators | every announcement; the list also says whether `mail` is configured |
| `PATCH\|DELETE /api/admin/announcements/{id}` | server administrators | a group's own keeps its audience and cannot be emailed |

`PATCH` changes the fields it carries (`endsAt: ""` removes the end; `translations` replaces them all). Request
bodies are strict (an unknown field is 400). Errors: 422 `invalid_request` (the message names the field), 409
`announcement_limit`, 409 `mail_unavailable` (email asked for without a mail server). No route takes an access token;
the service worker caches none (offline, no banner shows).

## Email

`email: true` (server announcements only) mails the audience once the announcement has started: one mail per
recipient, to active accounts with a **verified** address that are in the audience when the mail goes and have not
dismissed it, in the recipient's interface language and its translation. The subject names only the site. The run
keeps a cursor by user id (a restart never mails anyone twice) and is paced by the mail service's hourly cap; it stops
when the announcement ends, is deleted or has `email` turned off. `mailDone` says the run is over.

## Delete rules and backups

- An announcement deleted: its translations, audience and dismissals go with it.
- **A group deleted:** its own announcements go; it leaves the audience of server announcements, and one whose last
  group goes is deleted, never widened to everyone.
- **An account deleted:** its dismissals go; announcements it wrote stay with `author` null.
- **Personal backup:** no announcement data (dismissals are display state of this server). **Server backup:** a copy
  of the database, so all four tables are included.
- **Audit:** `announcement_created`, `announcement_updated`, `announcement_deleted` with `announcementId` (and
  `groupId` for a group's own); never the text.

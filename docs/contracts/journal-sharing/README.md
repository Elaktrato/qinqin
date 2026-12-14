# Journal sharing (#59, contract 108)

A learner shares a journal entry with chosen people or a group of the same server; those who see it comment, reply
and propose **peer corrections** in the AI review's annotation shape, and the entry's author accepts, dismisses or
replies to each. Server: `server/internal/journalshare` (store, the access rule, the reportable content kinds),
`server/internal/api/handlers_journal_share.go`; migration 094. Fixture: [`api.json`](api.json) (Go:
`journalshare/contract_test.go`, `api/contract_journal_share_test.go`; web: `lib/api/journalShare.test.ts`).

## Who sees what

- A **share** is one entry (never a whole journal) with an audience: chosen **people**, who must be the author's
  friends (#236, `friends/`) in reach and see the share while they stay friends (unfriending also removes them from
  the audience), and **groups**, which must be the author's active groups; an active member of
  such a group sees the share while they are a member and the author is still an active member of it. Anyone else is 404, like an unknown id.
- The entry is shown **live**: its current title, date and text. Deleting the entry or its workspace ends the share;
  so does `DELETE …/share` or a `PUT` with both lists empty. Ending a share deletes its comments, corrections and
  notices.
- **Photos are never shared**: an entry holds no photo (journal photos are temporary transcription drafts).
- Reach is #329's interaction decision (`safety.CanInteract`: blocks, disabled accounts, the contact rule) plus the
  other person's `shareJournal` permission (#319): a person out of reach is left out of every list and their shares,
  comments and notices are not shown; routes about them answer 404.
- **Hidden content** (a moderator's decision on a report): a hidden share is not shown to anyone but its author; a
  hidden comment or correction is shown only to its author. Shares (`journalShare`) and comments
  (`journalComment`, which includes replies and corrections) are reportable kinds.

## Routes (all signed in, no access token, gated by `shareJournal`, none cached by the service worker)

| route | answer |
|---|---|
| `GET /api/journal/entries/{id}/share?workspace=` | `{share}` or `{share: null}`; 404 for an entry the caller does not have |
| `PUT /api/journal/entries/{id}/share?workspace=` `{people: [userId], groups: [groupId]}` | both required; replaces the audience; `{share}` (`null` when both are empty). 404 for a person who is not a friend in reach or a group the caller is not an active member of; 422 for oneself or past the limits. A `PUT` that adds anyone spends one of the `share` budget (429). Everyone newly reached gets a `shared` notice |
| `DELETE /api/journal/entries/{id}/share?workspace=` | 204; 404 when the entry is not shared |
| `GET /api/journal/shared` | `{withMe, mine}`: the shares the caller sees from others, and the caller's own, newest entry date first |
| `GET /api/journal/shared/{id}` | the entry (`text`, `textHash` = the journal's `TextHash`), `mine`, `corrections` and `comments` (oldest first, each with its `replies`) |
| `POST /api/journal/shared/{id}/comments` `{text, replyTo?}` | 201 with the comment; `replyTo` must name a top-level comment or correction of the share (else 422). Budget `comment`. Notice `comment` to the author of the entry, or `reply` to the author replied to and the entry's author |
| `POST /api/journal/shared/{id}/corrections` `{start, end, textHash, correction, explanation, kind}` | 201 with the correction. `start` and `end` are code-point offsets into the text whose hash the client read: a different hash is **409 `entry_changed`**. The server takes `quote` from the text and `prefix` and `suffix` (up to `contextRunes` code points each side), as the review does. `correction` 1..`fieldRunes` and different from the quote, `explanation` 0..`fieldRunes`, `kind` `mistake` or `suggestion` (anything else is a mistake). The entry's own author cannot correct it (422). Budget `comment`. Notice `correction` to the entry's author |
| `PUT /api/journal/shared/{id}/corrections/{commentId}` `{status}` | the entry's author only (anyone else 404): `open`, `accepted` or `dismissed`; 200 with the correction. Accepting never changes the entry. Notice `accepted` or `dismissed` to the correction's author |
| `DELETE /api/journal/shared/{id}/comments/{commentId}` | the comment's author, or the entry's author for anything on their share; removes its replies too; 204 |
| `GET /api/journal/shared/notices` | `{notices}`: unseen, newest first, at most 50, only for shares the caller still sees and actors in reach |
| `POST /api/journal/shared/notices/seen` `{ids?}` | marks the listed notices (at most `seenIds`), or all, seen; 204 |

Texts are plain text (line breaks and tabs, no other control characters), trimmed; a comment is 1..`commentRunes`
code points. A share holds at most `maxComments` comments, replies and corrections together.

A correction is `{id, author, kind: "correction", text, replyTo: null, annotation, status, createdAt, updatedAt,
replies?}` where `annotation` is the review's `{id: "p<id>", quote, prefix, suffix, correction, explanation,
category: "", kind}` (`text` repeats the explanation). Clients place it with the same anchoring as the review's
annotations; one whose quote is no longer in the text is listed apart, never dropped. Render every person's text
as text (journal/README.md "Untrusted text").

## Notifications

Every notice is stored for the recipient (the in-app notices, `GET …/notices`). The **reminder channels** (#138
email, #139 push) also tell a person, but only for their first unseen notice (later ones wait until the notices are
seen), and only when their reminders are on with that channel switched on: a push `{"v": 1, "kind": "journal",
"count": null, "route": "/shared-journal"}` (no text: the client shows its own) and the mail `journal_activity`
(names neither the entry nor the person). Quiet hours are not applied.

## Data

Tables `journal_shares`, `journal_share_targets`, `journal_share_comments`, `journal_share_notices`: user data
removed with the author of the entry, the author of a comment (with the replies to it) or the recipient of a notice;
never in a personal export, kept on a restore (they bind other people of this server). The deletion preview counts
`journalShares`.

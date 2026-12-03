# #59 — journal: share entries with other users, with comments and peer corrections (2026-12-02)

Issue #59 (milestone v0.10.0, folded in from the former v0.11.0 community work). Branch
`feature/v0100-59-journal-sharing` from `feature/v0.10.0` at `34708d10` (contains #236 friends). **Contract 108,
migration 094** (the orchestrator renumbers).

## Inputs read

- The issue: share an entry with chosen users on the server, revocable at any time; a comment thread per entry; peer
  corrections (select a span, propose a correction with a comment, like the AI review's underlines but by a person),
  the author accepts, dismisses or replies; next to the AI review, never the AI key, never photos.
- Owner decisions (2026-11-27): share with **chosen people or a group**; peer corrections in the **AI review's
  annotation shape**, the author accepts, dismisses or replies to each; **photos** aren't shared unless included;
  **notifications through the reminder channels** (in the app, push, email).
- #236 friends (`canReach`, friendships), #329's guard (`socialRoutes`, `guardSocial`, `blockProbes`, content kinds
  `journalShare` and `journalComment` reserved, social budgets `share` and `comment`), #319 (`shareJournal`
  reserved), #313 (active memberships), the journal's annotation shape (`journal/README.md`), the reminder channels
  (#138 email, #139 push).

## What

Server: `server/internal/journalshare` (store), `server/internal/api/handlers_journal_share.go`, migration 094,
a push kind and a mail kind. Web: `/shared-journal` (list, one shared entry with peer corrections and comments,
the notices), a Share panel on an entry, the permission label. Contract `docs/contracts/journal-sharing/` (108).

### Routes (all `accUser`, `noTok`, gated by `shareJournal`)

| route | what | social guard |
|---|---|---|
| `GET /api/journal/entries/{id}/share?workspace=` | the entry's share (people, groups) or null | exempt: the caller's own entry |
| `PUT /api/journal/entries/{id}/share?workspace=` `{people, groups}` | share (or change whom with); empty lists stop sharing | each new person (friend + reach), budget `share` |
| `DELETE /api/journal/entries/{id}/share?workspace=` | stop sharing (comments and corrections go too) | exempt: ends contact |
| `GET /api/journal/shared` | shares with me and my own shares | list (owner reach, hidden) |
| `GET /api/journal/shared/{id}` | the entry, its peer corrections and comments | the owner (viewer) / blockedPeers (owner) |
| `POST /api/journal/shared/{id}/comments` `{text, replyTo?}` | a comment or a reply | the owner, budget `comment` |
| `POST /api/journal/shared/{id}/corrections` `{start, end, textHash, correction, explanation, kind}` | a peer correction | the owner, budget `comment` |
| `PUT /api/journal/shared/{id}/corrections/{commentId}` `{status}` | the owner accepts, dismisses or reopens | exempt: the owner's own decision |
| `DELETE /api/journal/shared/{id}/comments/{commentId}` | delete one's own comment, or any on one's own share | exempt: removes content |
| `GET /api/journal/shared/notices` | unseen notices | list: each actor (reach) |
| `POST /api/journal/shared/notices/seen` `{ids?}` | mark seen | exempt: own notices |

## Rulings

- Ruling: one share per entry (not a whole journal); its audience is a set of chosen people and groups, changed by
  one PUT — the owner decision names people or a group; whole-journal sharing would expose future entries by
  default — cost if wrong: sharing many entries is one click each.
- Ruling: "chosen people" are the owner's friends (#236) whom they can reach; "a group" is one of the owner's active
  groups, seen by its active members — #236 made friends and groups the ways people know each other; any other
  person or group is 404 — cost: sharing with a non-friend needs a friend request first.
- Ruling: `shareJournal` gates every route (sharing, reading, commenting); a person whose `shareJournal` is denied
  is out of reach (their shares are not shown, their comments are left out, they get no notices) — the same shape
  as `social` for friends; a children's group is switched off as a whole — cost: a denied member cannot even read
  what a teacher shares.
- Ruling: a share shows the entry live (its current title, date and text), never a copy; an entry deleted, or its
  workspace deleted, ends the share (pruned on read and on entry delete) — no second copy of the text to keep in
  step or forget — cost: a peer correction whose quote the author later changed shows as "no longer in the text".
- Ruling: peer corrections use the review's annotation shape `{id, quote, prefix, suffix, correction, explanation,
  category, kind}` plus `author`, `status` (`open`, `accepted`, `dismissed`) and `replies`; the client sends the
  span as code-point offsets with the text's hash and the server computes quote, prefix and suffix (8 code points,
  as the review) — the server never trusts a client's quote; a stale hash is 409 `entry_changed` — cost: none.
- Ruling: accepting a correction marks it, it never edits the entry — the author decides how to rewrite, as with
  the AI review — cost: one more step for the author.
- Ruling: the author does not correct their own entry (422); anyone who sees the share comments and replies;
  replies attach to a top-level comment or correction (no nesting) — cost: none.
- Ruling: photos are never shared: a journal entry holds no photo (photos are temporary drafts for transcription,
  swept within a day), so nothing can be "included" today — cost: if entries ever keep photos, sharing must add an
  explicit include switch.
- Ruling: revoking (DELETE, or removing everyone) deletes the share with its comments and corrections — the
  author's revocation is complete — cost: helpers lose their written comments.
- Ruling: notifications: an in-app notice row per recipient (shared with you, a comment, a correction, a reply, a
  decision on your correction), shown as a banner and on `/shared-journal`; **push and email** go through the
  reminder channels: only when the recipient's reminders are on with that channel switched on, and only for the
  first unseen notice (later ones wait until the notices are seen) — no new switches and no flood — cost: a person
  who turned reminders off gets only the in-app notice. Quiet hours are not applied to these notices (they answer
  someone's action, not a schedule).
- Ruling: shares, comments, targets and notices are user data removed with the owner, the author or the recipient,
  **not** in the personal export (`ExportSkip`, kept on restore), like #236's links — they bind other people of
  this server — cost: moving servers loses the peer feedback (the entry itself is exported).
- Ruling: shares and comments are reportable (`journalShare`, `journalComment`); hidden items are left out for
  everyone but their author; deleting calls `ForgetContent` — #329's rules — cost: none.
- Ruling: limits: 50 people and 20 groups per share, 2000 code points per comment, 1000 per correction field, 500
  comments per share; budgets `share` (a PUT that adds someone) and `comment` (comments and corrections) — cost: a
  very active share stops at 500.

## Tasks

1. Plan (this file).
2. Store and migration 094 (`internal/journalshare`): shares, targets, comments, notices, the access rule;
   delete rules, preview, storage group; `shareJournal` promoted; content kinds. Test-first.
3. Routes, guard declarations, block probes, matrix probes, maintenance classes, fixtures; push and mail
   notifications. Test-first.
4. Contract 108 (`docs/contracts/journal-sharing/`), decoded by Go and web; version bump; CHANGELOG.
5. Web: `/shared-journal`, the Share panel on an entry, the notices banner, push kind, labels; dom tests; e2e spec
   (not run locally).
6. Wiki, NEXT.md, this plan's record.

## Local follow-up

- Two or three accounts in a group on phones: share with a friend and with a group, comment, correct a span, accept,
  dismiss, reply, revoke; a blocked person; `shareJournal` denied for a group.
- Push and email for a notice with real devices and a real mail server.
- The `/shared-journal` pages at 360 px and in the Android WebView (no browser was run here; the e2e spec runs in CI).

## i18n: not reviewed

All 73 new keys in en/de/ja/notes.json (de and ja written by the builder, checked against the glossaries, not
reviewed by a native speaker); also changed: none.

`admin.delete.preview.journalShares`, `apiError.entryChanged`, `groups.permissions.key.shareJournal.hint`,
`groups.permissions.key.shareJournal.label`, `journalShare.comments.label`, `journalShare.comments.none`,
`journalShare.comments.send`, `journalShare.comments.sent`, `journalShare.comments.title`,
`journalShare.correction.line`, `journalShare.corrections.apart`, `journalShare.corrections.none`,
`journalShare.corrections.title`, `journalShare.decide.accept`, `journalShare.decide.dismiss`,
`journalShare.decide.reopen`, `journalShare.decided`, `journalShare.delete`, `journalShare.deleted`,
`journalShare.entry.back`, `journalShare.entry.by`, `journalShare.entry.mine`, `journalShare.error.action`,
`journalShare.error.load`, `journalShare.intro`, `journalShare.list.comments`, `journalShare.list.meta`,
`journalShare.list.mine`, `journalShare.list.none`, `journalShare.list.withMe`, `journalShare.notice.accepted`,
`journalShare.notice.comment`, `journalShare.notice.correction`, `journalShare.notice.dismissed`,
`journalShare.notice.reply`, `journalShare.notice.shared`, `journalShare.notices.close`, `journalShare.notices.count`,
`journalShare.notices.heading`, `journalShare.notices.open`, `journalShare.notices.seen`,
`journalShare.panel.friends`, `journalShare.panel.groups`, `journalShare.panel.hint`, `journalShare.panel.noFriends`,
`journalShare.panel.noGroups`, `journalShare.panel.open`, `journalShare.panel.save`, `journalShare.panel.saved`,
`journalShare.panel.stop`, `journalShare.panel.stopped`, `journalShare.panel.title`, `journalShare.reply.label`,
`journalShare.reply.named`, `journalShare.reply.send`, `journalShare.report`, `journalShare.status.accepted`,
`journalShare.status.dismissed`, `journalShare.status.open`, `journalShare.suggest.correction`,
`journalShare.suggest.empty`, `journalShare.suggest.explanation`, `journalShare.suggest.hint`,
`journalShare.suggest.kind`, `journalShare.suggest.notFound`, `journalShare.suggest.quote`,
`journalShare.suggest.send`, `journalShare.suggest.sent`, `journalShare.suggest.title`,
`journalShare.suggest.useSelection`, `journalShare.title`, `settings.reminders.notify.journal.body`,
`settings.reminders.notify.journal.title`

## Execution record

- Task 1 (plan) — 8a6cc8db.
- Task 2 (journalshare store, migration 094, account delete, permission key, reminders SendNotice, mail template) —
  55880113. The store tests were written first but were red only at compile time (the package did not exist);
  reminders.SendNotice has no test of its own (SendTest, which now calls it, is covered).
- Task 3 (API routes, social guard, authz matrix, block probes, fixtures) — 50cb17fe. The handler tests were written
  alongside the handlers, not before.
- Task 4 (contract 108, docs, generated pages) — 7f9c7f57.
- Task 5 (web: pages, share panel, notices banner, push kind, e2e spec) — 24ae2dbb. view.ts was test-first; the
  components were checked with jsdom tests written after them. Nothing was seen in a browser; the e2e spec
  journal-sharing.spec.ts and the phone-width path were not run locally (owner rule), CI runs them.
- Task 6 (wiki, release notes, this record) — dd66864a.
- Fix: the workspace delete had no rule for journal_shares (the full Go run caught it); the seeds went in first
  (red), then journalshare.DeleteWorkspaceTx as the rule — the fix commit after dd66864a.

# #322 — reader: shared reading library, share a book or text with a group (2026-12-02)

Issue #322 (milestone v0.10.0, folded in from the former v0.11.0 community work). Branch
`feature/v0100-322-shared-library` from `feature/v0.10.0` at `2ec35fa5` (contains #236 friends and #59 journal
sharing). **Contract 109, migration 095** (the orchestrator renumbers).

## Inputs read

- The issue: share a library book or text with one or more of one's groups when the group permissions allow it,
  revocable at any time; members find it under "Shared with me" and read it with every reader feature, their own
  progress, bookmarks and highlights private; optional shared highlights and notes, marked with the author; the
  sharer is responsible for the right to share (said in the share dialog); admins can unshare or remove a shared
  book; one copy on the server, counted to the owner's quota; tests for visibility per group, private progress and
  revoking.
- Owner decision (2026-11-27): **shared highlights are off by default.**
- #59 (journal sharing: share to groups, reach checks, `ExportSkip` links, content kinds), #236 (friends), #329's
  guard (`socialRoutes`, `guardSocial`, `blockProbes`, content kind `book` reserved, social budget `share`), #319
  (`shareTexts` reserved), #313 (active memberships, `requireGroupAdmin`), the library store (#308/#310, content
  files per book), #317 quotas (files under the owner's folder).

## What

A member's copy of a shared book is a **linked row** in their own library: a `library_books` row in one of their
workspaces with `source = 'shared'` and `source_id` = the original book's id, and **no content file**. Every
reader route keeps working on the member's own row (position, bookmarks, highlights, sync, words, read aloud), and
only the content read is redirected to the owner's file after the access rule. So progress, bookmarks and
highlights stay private by construction, the text is stored once, under the owner, and counts to the owner's quota.

Server: `server/internal/libraryshare` (shares, readers' highlight choice, the access rule, the shared list, group
highlights, pruning, content kind `book`), the content redirect in `internal/library` (a resolver the API sets),
`server/internal/api/handlers_library_share.go`, migration 095. Web: a "Shared with me" section and a Share panel
in the library, a group highlights panel in the reader, the `shareTexts` label. Contract
`docs/contracts/library-sharing/` (109).

### Routes (all `accUser`, `noTok`; gated by `shareTexts` except the group admin's removal)

| route | what | social guard |
|---|---|---|
| `GET /api/library/books/{id}/share` | the caller's own book's share (groups, highlights per group) or null | exempt: the caller's own book |
| `PUT /api/library/books/{id}/share` `{groups:[{id, highlights}]}` | share with exactly these groups; empty stops | the groups' members (blockedPeers), budget `share` |
| `DELETE /api/library/books/{id}/share` | stop sharing | exempt: ends contact |
| `GET /api/library/shared` | books shared with me (in reach) and my own shared books | list: each owner (libraryReach) |
| `POST /api/library/shared/{id}/open` `{workspace}` | my linked copy of shared book {id} (made once) | the owner |
| `GET /api/library/books/{id}/shared-highlights` | the group's highlights on this book, by author | list: each author (libraryReach) |
| `PUT /api/library/books/{id}/shared-highlights` `{show}` | whether my highlights on this book show to the group | exempt: the caller's own choice |
| `DELETE /api/groups/{id}/shared-books/{bookId}` | a group admin removes a book from the group | exempt: removes content |

## Rulings

- Ruling: a member's copy is a linked `library_books` row (`source 'shared'`, `source_id` the original id, no
  content file); only the chapter read follows the link — every reader feature works unchanged and progress,
  bookmarks and highlights are the member's own rows — cost if wrong: a reader path that reads the content file
  directly (not through `library.Store`) sees no text for a linked book; the search index and read-next are the two
  such paths and both skip linked books (the title is still searchable).
- Ruling: share with groups only (the issue names groups); the sharer must be an active member of each group, and
  the book is seen by the group's active members while the sharer is still an active member — cost: sharing with
  one friend needs a group.
- Ruling: access to a shared book = the original exists, a share of it names a group where both the reader and the
  owner are active members, no moderator hid it, and `libraryReach`: #329's `CanInteract` and `shareTexts` allowed
  for both — the same shape as #59's `journalReach` — cost: a member whose `shareTexts` is denied cannot read what a
  teacher shares.
- Ruling: a linked row that lost access answers 404 on its content and is hidden from the library list and get;
  revoking (unshare, a group dropped, the group admin's removal, deleting the original) deletes the linked rows of
  everyone who lost access, with their bookmarks and highlights (logged for sync); a member who leaves a group or
  an owner whose account or workspace goes has the dead links pruned when the member next lists shared books — no
  second copy, nothing readable after a revoke — cost: a member loses their highlights on a revoked book.
- Ruling: shared highlights are **off by default twice**: the sharer switches them on per group, and each reader
  chooses to show their own highlights (and notes) on that book; only then do others in that group see them, with
  the author's name — the owner decision, and "when in doubt the more private option": switching a share on never
  exposes highlights someone made in private — cost: one more switch per reader.
- Ruling: copyright: the share panel says that the sharer must have the right to share the text; a group admin
  removes a book from their group (`DELETE /api/groups/{id}/shared-books/{bookId}`), a server admin hides it through
  a report (content kind `book`, the original's id; hidden for everyone but the owner) — cost: none.
- Ruling: the linked row copies the original's title, author, language, attribution and licence note when it is
  made, into a workspace of the caller of the book's language (422 `language_mismatch` otherwise); one linked row
  per workspace (the library's source dedupe) — cost: none (book content never changes).
- Ruling: shares and readers' highlight choices are links to other people of this server: removed with the owner
  or reader, `ExportSkip`, dropped on restore (a restore gives the books new ids); a member's linked row stays in
  the personal export as metadata without text and is not restored (the restore already skips a book without
  text) — cost: moving servers loses the shares, as #59.
- Ruling: no notices or push for a new share (the issue asks for none; #59's notices are journal-only) — the
  library's "Shared with me" section is where members find it — cost: a member learns of a share when they open
  the library.
- Ruling: limits: 20 groups per share; the group highlights answer holds at most 2000 highlights; budget `share`
  for a PUT that adds a group (no new throttle name) — cost: none.

## Tasks

1. Plan (this file).
2. Store and migration 095 (`internal/libraryshare`, the content redirect in `internal/library`): shares, the
   access rule, the shared list, open, highlights, pruning; delete rules (account and workspace), preview, storage
   group; `shareTexts` promoted; content kind `book`. Test-first.
3. Routes, guard declarations, block probes, matrix probes, maintenance classes, fixtures. Test-first.
4. Contract 109 (`docs/contracts/library-sharing/`), decoded by Go and web; version bump; CHANGELOG.
5. Web: the "Shared with me" section, the Share panel, the group highlights panel, labels; dom tests; e2e spec (not
   run locally).
6. Wiki, NEXT.md, this plan's record.

## Local follow-up

- Two or three accounts in a group on phones: share a book with the group, read it as a member (progress,
  bookmarks and highlights private), turn shared highlights on and show one's own, revoke, a group admin removes a
  book, a blocked member, `shareTexts` denied for a group.
- The library's shared section and the reader's group highlights at 360 px and in the Android WebView (no browser
  was run here; the e2e spec runs in CI).

## i18n: not reviewed

All 32 new keys in en/de/ja/notes.json (de and ja written by the builder, checked against the glossaries:
Markierung/ハイライト for highlights, Lesezeichen/しおり, Gruppe/グループ; not reviewed by a native speaker); changed: none.

`admin.delete.preview.libraryShares`, `groups.permissions.key.shareTexts.hint`, `groups.permissions.key.shareTexts.label`, `reader.groupHighlights.jump`, `reader.groupHighlights.none`, `reader.groupHighlights.show`, `reader.groupHighlights.title`, `reader.share.button`, `reader.share.buttonNamed`, `reader.share.close`, `reader.share.copyright`, `reader.share.groups`, `reader.share.highlights`, `reader.share.hint`, `reader.share.noGroups`, `reader.share.save`, `reader.share.saved`, `reader.share.stop`, `reader.share.stopped`, `reader.share.title`, `reader.shared.by`, `reader.shared.errorAction`, `reader.shared.errorLoad`, `reader.shared.heading`, `reader.shared.intro`, `reader.shared.none`, `reader.shared.read`, `reader.shared.readNamed`, `reader.shared.remove`, `reader.shared.removed`, `reader.shared.report`, `reader.source.shared`

## Execution record

- Task 1 (plan) — e29acb7d.
- Task 2 (libraryshare store, the library's content redirect, migration 095, delete rules, preview, `shareTexts`
  promoted, content kind `book`, search index and read-next skip copies) — e39c14b4. The store tests were written
  first but were red only at compile time (the package did not exist); they passed at the first run. The search
  index test was red first (a linked copy stayed queued), then green. The read-next skip has no test of its own.
  The full run of the touched packages caught: the migration 023 index tests (an index on `library_books` was
  dropped from 095), the workspace delete's child-table seeds and the export/restore decision for `library_shares`.
- Task 3 (API routes, social guard, block probes, matrix probes, maintenance classes, fixtures) — bfb79ca6. The
  handler tests were written before the handlers but first run after them (green at once); `TestNoSQLInAPI` moved
  one lookup into the store.
- Task 4 (contract 109, Go and web decoding) — 8fca77b5.
- Task 5 (web: share panel, Shared with you, group highlights, labels, e2e spec) — 49b413b1. The components were
  checked with jsdom tests written after them. Nothing was seen in a browser; `library-sharing.spec.ts` was not run
  locally (owner rule), CI runs it. The library and reader paths are already in `phone-width.spec.ts`; no new page.
- Task 6 (wiki `Shared-library.md`, Reader and sidebar links, NEXT.md, this record) — 1fdc9055.
- Fix: the full vitest run caught the border lint on the group highlights list (a 3 px border); now 1 px — the
  commit after 1fdc9055.

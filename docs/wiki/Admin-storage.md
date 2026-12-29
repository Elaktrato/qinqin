# Storage overview

Server admin → **Storage** (`/settings?tab=admin&section=storage`) shows where your server's disk space goes: the
total, the free space on the disk, each category, the database, each person and each pack, and the largest items.

**Only sizes and counts.** The page never shows what a file contains or what it is called: no book titles, no photo,
no file names, no dates of an item. Items are named by their kind and their owner ("Journal photos · alice").

## What the page shows

- **The total and the categories**: the space in use, the free space on the disk, and a bar for each category:
  database, packs (installed pack files, pack audio and fonts), imported dictionaries (a person's own Yomitan file you
  installed), download packages, books and texts, journal photos, profile pictures, AI audio (clips an AI voice made,
  kept per person), backups before a restore, cache, temporary files and other files in the data directory.
- **By person**: the 20 largest accounts, then every account page by page (**Show all**). A person's share of the
  database is an **estimate** from their share of the rows; their files are measured exactly.
- **By pack**: every installed pack, largest first, and pack folders left on disk after an uninstall (*Not
  installed*). Packs that `qinqin seed` installed from the image keep no files in the data directory, so their size is
  their share of the database. **Manage packs** opens Server admin → Packs.
- **Largest items**: the 20 largest books, journal photos, backups, profile pictures and AI audio caches.
- **Inside the database**: the database file and its write-ahead log, and the space by group: people's data, pack
  content, the search index, server settings and logs, and unused space in the file; **Largest tables** lists the
  tables by name.
- **Files**, **Clean up** and **Quotas**, described below.
- **Group and personal dictionaries**: the Yomitan dictionaries added for one group or one person, with their owner
  and size only. Only the people a dictionary was added for see its content.

Clearing a person's AI voice clips, removing orphaned files and removing the older safety copies ask for your own
password again (#367).

## When it measures

Measuring walks the data directory once (file sizes only) and reads the database's page counts. It runs only when an
administrator opens the page and the last measurement is older than 10 minutes, or when you press **Measure again**;
never on a schedule. It runs in the background, one at a time, and the page shows its progress. The result is kept in
memory: after a restart the first visit measures again. On a large server the first visit can take a while; the page
stays usable meanwhile.

## Actions

- **Clear AI voice clips** (per person under **By person**, after a confirmation): removes the person's stored AI voice clips. They are made
  again when needed, with the person's own key, so their provider may charge them again. The action is in the audit
  log with the number of clips and bytes.
- **Remove older copies** (under **Clean up**): before a restore, the server keeps a copy of the person's data (`backups/pre-restore/`).
  This removes every copy except each person's newest one, which is the one they can download (Settings → Profile and sign-in →
  Your data). It is in the audit log with the number of files and bytes.

Nothing on this page deletes a person's own content, except files no entry points to any more (below).

## Files

The **Files** list shows each person's items from the last measurement (a book with its derived files, a journal
photo, a person's profile pictures, their AI audio, a backup copy), filtered by kind and sorted by size or date. It
shows the kind, the owner, the size, the number of files and the date only: never a name, a title or the content, and
nothing can be opened or downloaded from here.

## Orphaned files

Under **Clean up**, **Orphaned files** measures now and lists files no entry points to: folders of deleted accounts
(the server also removes these when it starts), and books or journal photos whose entry is gone (left by an interrupted upload or delete; only files older than an hour count, so
an upload in progress is never one). **Remove orphaned files** removes exactly those after a confirmation, and is in
the audit log with the number of files and bytes. `qinqin doctor` reports them too, and
`qinqin doctor --remove-orphans` removes them.

## Quotas

Quotas are **off** until you set one. A quota limits how much a person may store in books and texts, journal photos
and profile pictures, in total or per kind, in megabytes (empty: not set, 0: no limit). Set a **server default**, a
quota per **group** or one for a single **person**. For each limit, a person's own quota applies first, then the most
generous quota among their groups, then the server default.

An upload that would go over a limit is refused with "This upload doesn't fit your storage quota", and so is a book
imported from Aozora or Gutenberg. Nothing is ever
deleted because of a quota, also not when you lower one below what someone already stores. People see their own usage,
their limits and a notice when they are close to a limit in Settings → Your data → Storage used. Every quota change is in
the audit log. Pack, dictionary and backup uploads are not limited.

## For scripts

The routes are `GET /api/admin/storage`, `POST /api/admin/storage/refresh`, `GET /api/admin/storage/users`,
`DELETE /api/admin/storage/users/{id}/ai-audio`, `POST /api/admin/storage/backups/prune`,
`GET /api/admin/storage/quotas`, `PUT /api/admin/storage/quotas/{server | groups/{id} | users/{id}}`,
`GET /api/admin/storage/files`, `GET /api/admin/storage/orphans` and `POST /api/admin/storage/orphans/remove`, for an administrator's
session only (no access tokens). The answer shapes are in
[docs/contracts/storage](https://github.com/Elaktrato/qinqin/tree/develop/docs/contracts/storage).

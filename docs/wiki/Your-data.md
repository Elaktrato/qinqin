# Your data: export and restore

Settings → Profile and sign-in → **Your data** lets every user download all their data (**Back up**, **Download my data**) and restore it (**Restore from a backup**), on this server or another one. It also holds **Delete my account…** ([Deleting your account](Accounts-and-sign-in#deleting-your-account)).

## Download my data

You get a zip of JSON files (format version 2). It contains: workspaces and settings, study history, flashcards and decks, vacation periods, limits and daily goals, your [exam targets](Study-plan), word edits, personal notes on words, words you marked as known, your lookup history, your own sentences (with the AI examples you kept, still marked AI-written, and the book and place a sentence was saved from), library books with bookmarks and highlights, journal entries with their reviews and your follow-up questions about them, your open journal conversations (with their questions) and your journal settings, grammar lesson runs (part of the study history; an older backup's lesson progress becomes one run per lesson on restore), FSRS parameter sets, the settings that follow your account (appearance, home layout, heatmap layout, reader display), your feature switches, the [milestones](Milestones) you have seen, your time-zone history, your interface language, for information only your saved [sentence explanations](Reader#explain-this-sentence) (a restore keeps the server's), for information only the versions of the server's terms of use you accepted and when ([Terms of use](Accounts-and-sign-in#terms-of-use)), your [profile picture](Accounts-and-sign-in#profile-picture) (as the 256 px picture the server keeps) and, for information only, the groups you are in (name, role and since when; a restore never changes your groups). The [search index of your own texts](Searching-and-entries#search-your-own-texts) is not in it: it is built again from the restored texts. The file is named `qinqin-<username>-<date>-<time>.zip`. The download link is a one-time ticket valid for 60 seconds, and you can make six downloads per hour.

It never contains: your password, email, sessions, access tokens, two-step secrets and recovery codes, AI keys, invites, the audit log, SMTP settings, the server secret, journal photo drafts, the photos of Reader texts sent from a photo lookup (they stay on the device that sent them; the server never keeps a lookup photo), AI example drafts you have not kept and your reports of AI examples (both stay on the server and go with your account), deleted rows, dictionary and pack content, or data packages. After moving to another server you enter your AI keys again.

The download is refused up front (`backup_too_large_to_restore`) if it could not be restored on this server: over 128 MiB zipped, 2 GiB expanded, or 64 MiB for one book.

### Lookup history

The [lookup history](Searching-and-entries#lookup-history) is in the download (with its words named, so a restore puts it on the same words on another server; words that server lacks are left out). **Clear history** deletes the history and the old search records of the workspace on the server, and filters it out of offline copies this browser saved earlier (offline study keeps working). It cannot reach copies you already downloaded, the safety exports a restore makes (the newest three, and the oldest of the last week, are kept), backups your administrator made, or the database's free space until it is reused.

## Restore from a backup

Restore **replaces all** your data with the backup's, in one transaction: if it fails, nothing changes. Only backups of format 2 restore; a backup made before the plugins were retired (#199) is refused.

1. Choose the zip (at most 128 MiB). The server checks it.
2. Read the report of what is replaced and what comes back.
3. Confirm with your password and your second step if you have one (an authenticator code, a recovery code with passkeys only, or with emailed codes a code from **Email me a code**), or with a passkey instead of both, and by typing your username.

The profile picture is replaced too: a backup without one removes your current picture, and the backup's picture is checked and saved again like a new upload.

Before anything changes the server saves your current data to a safety export (the newest three are kept, and the oldest of the last week); the app links to it so you can undo a restore. Your other devices are signed out and reload. Your sign-in, password and two-step setup are never touched. What you share with other people stays: your shared journal entries with their comments, your published decks, the challenges you joined and the reactions to your milestones follow the restored workspace.

If your group's settings do not let you change the interface language or the theme, or upload books and texts, a
restore follows them as the app does: your current interface language, own themes and theme choice stay, and the
backup's books are left out. The app says what was kept or left out when the restore is done.

A storage quota applies to a restore's books as to an upload: if the backup's books do not fit your books quota,
the restore stops before anything changes and says so. Your current books are not counted, since the restore
replaces them.

Words are matched by dictionary identity, not internal id, so a backup restores onto another server. Cards, reviews, edits, personal notes, known-word marks and sentences of words that server does not have are dropped, never guessed: the report lists them and you must tick "drop them". Install the dictionary and restore again to bring them back.

Limits and side effects:

- A restore holds the database's write lock for its whole transaction, roughly 30 seconds per million study events. Other users' saves wait and are retried by their clients.
- A backup with more than 2,000,000 events is refused (`backup_too_many_events`).
- Only one restore runs at a time on a server; a second gets `restore_busy` (HTTP 409) with `Retry-After`.
- Five restore uploads per hour.

## Whole-server backups

Administrators have a separate server backup; see [Backup, recovery and the command line](Admin-backup-and-recovery).

## For client implementers

The archive format, remapping rules and fixtures are in `docs/contracts/backup/`.

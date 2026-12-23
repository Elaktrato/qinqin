# Upload limits

Every file that reaches the server goes through one intake: the same size caps, type checks, archive rules and
deadlines for every upload. This page lists them for administrators; the exact rules are the contract
`docs/contracts/uploads/` ([source](https://github.com/Elaktrato/qinqin/tree/main/docs/contracts/uploads)). What each import accepts, from a
user's point of view, is on [Import formats](Import-formats).

## What may be uploaded

| Upload | Where | Largest file | Accepted content | Time allowed |
|---|---|---|---|---|
| Data pack or Yomitan dictionary | Server admin → Packs | 128 MiB | a zip | 30 minutes |
| Dictionary pack (older route) | `POST /api/admin/dictionaries` (admins) | 128 MiB | a zip | 30 minutes |
| Book (epub) | Library → Upload | 20 MiB | an epub (a zip) | 5 minutes |
| Your own text | Library → Import | 20 MiB | text (UTF-8, UTF-16, Shift_JIS, EUC-JP, GB18030, Big5), subtitles (srt, vtt, ass), an epub; a web page through the network guard | 5 minutes |
| Profile picture | Account → Profile picture | 5 MiB | JPEG, PNG or WebP | 2 minutes |
| Server logo | Server admin → Branding | 5 MiB | JPEG, PNG or WebP | 2 minutes |
| Journal photo | Journal → Photo | 10 MiB | JPEG, PNG or WebP | 2 minutes |
| Personal backup | Account → Restore | 128 MiB | a qinqin backup zip | 30 minutes |
| Anki cards | Flashcards → Decks → Bring cards from Anki | 128 MiB | an Anki package (a zip) or an Anki text export | 30 minutes |
| Photo lookup | Search → Look up from a photo | 10 MiB | JPEG, PNG or WebP (read and dropped, never stored) | 2 minutes |
| Speaking take | Check if it was understood (#430) | about 470 KiB | a WAV recording (sent on to the speech recogniser, never stored) | 2 minutes |
| Theme file | Theme editor → Import a theme file (.json) | 256 KiB | text | 2 minutes |

- **Sizes are checked while the file arrives.** An upload over its limit is stopped at the limit; it is never read
  to the end first. The answer is 413 (`too_large`, `photo_too_large` or `backup_too_large`).
- **The content decides the type, not the name.** The first bytes of the file are checked before anything else is
  read: a picture renamed `.txt`, a PDF sent as a photo or a text sent as a pack is refused at once.
- **Time:** an upload that sends nothing for **60 seconds**, or takes longer than the time in the table, is stopped
  with 408 `upload_timeout` and nothing is stored. On a very slow link, install large packs with `qinqin seed` on the
  server instead ([Data packs](Admin-data-packs)).
- **File names** the user's device sends are only shown, never used to store anything: control and bidi characters
  are removed. Files are stored under names the server makes, in the data directory, readable only by the server.
- **Pictures** are decoded only after their size is checked (at most 25 megapixels, and 100 MiB once decoded: a 16-bit picture of more than 12.5 megapixels is refused) and are always stored as fresh
  JPEGs, which removes EXIF data, GPS locations and anything else hidden in the original file.

## Zip files

Every zip the server opens (packs, Yomitan dictionaries, frequency packs, epubs, backups, downloaded books) passes the
same checks before a single file in it is read. A zip is refused when it has

- more files than its kind allows, or would unpack to more than its kind allows;
- a file compressed more than **200:1** (above 1 MiB), or files that share compressed data: the two shapes of a
  "zip bomb";
- an unsafe file name: an absolute path, `..`, a backslash, a drive letter (`C:`), control characters, empty parts,
  longer than 1024 bytes or deeper than 32 folders;
- two files with the same name (ignoring upper and lower case), or a file where a folder is;
- a symbolic link, a device, a pipe or a socket; an encrypted file; a compression method other than store and
  deflate.

| Kind | Files | One file | All files |
|---|---|---|---|
| Data pack | 2,000 | 512 MiB | 512 MiB |
| Yomitan dictionary | 50,000 | 256 MiB | 2 GiB |
| Epub | 2,000 | 50 MiB | 200 MiB |
| Backup | 10,000 | 64 MiB | 2 GiB |
| Anki package | 100,000 | 512 MiB | 4 GiB |

The error names the rule, for example `invalid pack: archive refused (ratio): a member is compressed more than 200:1:
"data/bank.json"`. A legitimate pack that trips a rule (an unusually repetitive file) can be unzipped on the server
and installed from its folder with `qinqin seed`.

## Behind a reverse proxy

The proxy must allow request bodies of at least 130 MB ([Reverse proxy](Admin-proxy-and-rate-limiting)). A proxy
that buffers the whole upload before passing it on (nginx does by default) applies its own timeouts to the slow part;
the server's deadlines then only cover the fast hand-over from the proxy.

## Storage quotas

Books and texts, journal photos and profile pictures also count against a person's storage quota, when you set one
([Storage › Quotas](Admin-storage#quotas)): an upload that would go over it is refused with 413 `quota_exceeded`.
Quotas are off until you set one. Packs, dictionaries, backups and the server logo are never limited by a quota. What
a person stores: [Your data](Your-data).

# Uploads: the shared intake (#324)

Every file that enters the server goes through one intake (`server/internal/intake`): the same caps, type checks,
archive rules and deadlines for every upload route, and the same archive rules for every zip the server reads (an
uploaded pack, a Yomitan dictionary inside a pack, a backup, an epub, a downloaded Aozora zip). Plan:
`docs/superpowers/plans/2026-12-01-324-upload-intake.md`. Milestone rule (#331): **a new upload route uses the
intake**; `server/internal/intake/coverage_test.go` fails when a route reads a multipart form or a zip around it.

Fixture: `intake.json` (rule `uploads/intake`): `shared`, `rules`, `archives`, `archiveReasons`, `sniff`,
`memberNames`, `displayNames` (Go: `server/internal/intake/contract_test.go`, `server/internal/api/uploads_test.go`,
`server/internal/library/epub/intake_regress_test.go`; web: `apps/web/src/lib/api/uploads.test.ts`).

Fixture: `answers.json` (rule `uploads/answers`, #419): the refusals as a route answers them, `{error, message}` with
the codes of `intake.json` (a type the rule refuses, a file over the cap, a body that is not multipart, an anonymous
caller of an administrator route). Go: `server/internal/api/contract_dictionary_test.go` (a live server); web:
`apps/web/src/lib/api/upload.contract.test.ts` (`uploadWithProgress`).

## Receiving a file

| Rule | Route | Field | Cap | Types | Kept | Total |
|---|---|---|---|---|---|---|
| `pack` | `POST /api/admin/packs` | `pack` (+ `language`) | 128 MiB | zip | file | 30 min |
| `dictionary` | `POST /api/admin/dictionaries` | `pack` | 128 MiB | zip | file | 30 min |
| `epub` | `POST /api/library/upload` | `file` (+ `workspace`, `language`) | 20 MiB | zip | memory | 5 min |
| `text` | `POST /api/library/import` | `file`, optional (+ `workspace`, `kind`, `url`, `title`, `preview`, `videoName`, `videoMs`, `lines`) | 20 MiB | text, zip | memory | 5 min |
| `avatar` | `POST /api/account/avatar` | `file` | 5 MiB | JPEG, PNG, WebP | memory | 2 min |
| `photo` | `POST /api/journal/photos` | `file` (+ `workspace`) | 10 MiB | JPEG, PNG, WebP | memory | 2 min |
| `backup` | `POST /api/account/restore` | the body itself | 128 MiB | zip | file | 30 min |
| `theme` | `POST /api/themes/own/import` | `file` | 256 KiB | text | memory | 2 min |
| `recognize` | `POST /api/recognize` | `file` (+ `workspace`, `engine`, `layout`) | 10 MiB | JPEG, PNG, WebP | memory, dropped after the read (#467) | 2 min |
| `hearing` | `POST /api/hearing` | `file` (+ `workspace`, `text`, `reading`) | 481,024 bytes (15 s) | WAV | memory, dropped after the transcription (#430) | 2 min |

- **The cap is enforced while reading.** The body may be at most the cap plus 1 MiB of multipart framing; the file
  part is counted as it is copied and refused at cap + 1 byte. Nothing is read to the end first.
- **The type is the content's.** The first 512 bytes decide (`sniff`): zip, gzip, PNG, JPEG, GIF, WebP, WAV (#430), a list of
  other binary signatures (PDF, executables, other archives, audio, video, databases, fonts), **text** for anything
  else without a NUL byte (a UTF-16 byte order mark allows NULs). A type the rule does not accept is refused before
  more of the body is read. The file name and the client's `Content-Type` never decide; the text import uses the
  name only to choose among text formats, and a name and a content that disagree (a `.epub` that is not a zip, a zip
  named `.txt`, a pasted zip) are refused.
- **Form fields**: at most 16 parts, each small field at most 8 KiB; unknown parts are read past (within the cap); a
  second file in the file field is refused. A field may also come as a URL query parameter (as before).
- **Deadlines**: an upload is cut after 60 s without a byte, and after its rule's total. After a refusal the server
  waits at most 1 s for the rest of the body (net/http reads at most 256 KiB of it) and then closes the connection.
- **Files on disk** (`file` rules) are created new (`O_EXCL`), mode 0600, under the data directory, with names the
  server makes (`<data>/packs/.stage-<token>.zip`, `<data>/tmp/restore/<token>.zip`); they are removed on every
  failure and swept when a crash leaves them. **The client's file name is display metadata only**: its last path
  element, valid UTF-8, without control, format (bidi overrides and isolates, zero-width) characters, trimmed, at
  most 255 bytes (`displayNames`). Book titles and authors never keep bidi controls, whichever parser made them.

## Answers

The intake keeps each route's existing codes (clients already map them):

| Refusal | Answer |
|---|---|
| over the cap | the rule's `tooLarge`: 413 `too_large` (packs, dictionaries, epub, text, theme), 413 `photo_too_large` (avatar, photo, recognize), 413 `backup_too_large` |
| wrong type | the rule's `badType`: 400 `pack_invalid` "invalid pack: the upload is not a zip file", 422 `epub_unreadable`, 415 `import_unsupported`, 415 `unsupported_image`, 422 `backup_invalid`, 400 `theme_invalid` |
| too slow | **408 `upload_timeout`** (new): nothing was stored; try again on a faster connection |
| malformed | 400 `bad_request`: not `multipart/form-data`, the file field missing, a second file, a field over 8 KiB, more than 16 parts, a body that stopped |

`POST /api/account/restore` now answers a body that is not a zip **at once** with 422 `backup_invalid` (it was
accepted and marked invalid by the background check); a zip still gets its token and the background check.

## Archive rules

Every zip passes `CheckZip` before a member is read (`archives`, refusals in `archiveReasons`):

- **count and size**: at most `maxEntries` members, `maxEntry` bytes uncompressed per member, `maxTotal` together.
  The sizes are the declared ones; Go's reader refuses a member that inflates past its declared size, so a lying
  header cannot get more out. Each reader still caps the bytes it actually reads (a bank, a book file, a line);
- **zip bombs**: a member over `ratioFloor` (1 MiB) uncompressed may be compressed at most `maxRatio` (200:1), and
  so may the whole archive; **members whose compressed data overlap** (the overlapping-entry bomb) are refused;
- **names** (`memberNames`): not empty, no NUL or other control character, no backslash, not absolute, no drive
  letter, no `.`, `..` or empty element, at most 1024 bytes and 32 levels. Names that are not UTF-8 (legacy
  encodings of old zips) are accepted: they cannot express a traversal these checks miss;
- **duplicates**: a name twice, ignoring case, or a file where a folder is (`a` and `a/b`);
- **kinds**: only regular files and folders (`link` for symbolic links, `special` for devices, pipes, sockets);
  no encrypted members; only the store and deflate methods.

| Kind | Used by | Entries | Per member | Total |
|---|---|---|---|---|
| `pack` | pack and dictionary uploads, `qinqin seed` of a zip | 2,000 | 512 MiB | 512 MiB |
| `yomitan` | a Yomitan dictionary (plain upload or inside a pack), frequency packs, the dictionary source builders | 50,000 | 256 MiB | 2 GiB |
| `epub` | epub uploads and imports, Aozora's downloaded zips | 2,000 | 50 MiB | 200 MiB |
| `backup` | personal backups (restore) | 10,000 | 64 MiB | 2 GiB |

A refusal reads `archive refused (<reason>): <detail>: "<member>"` inside the route's own error (`pack_invalid`,
`epub_unreadable`, `backup_invalid` or `backup_too_large` for `size` and `entries`).

## What each parser guarantees

Pictures (avatars, journal photos) are decoded after their dimensions are checked (at most 25 megapixels and 100 MiB decoded, 8192 px a
side for avatars) and re-encoded as fresh JPEGs, which drops EXIF, GPS and every other chunk. SVG stays on the
canonicalising gate of #216; epub chapters are reduced to text and ruby; Yomitan structured content renders through
its whitelist (#299); theme, font and lemma packs are validated against their schemas. Every parser has a Go fuzz
target (`go test -fuzz`) with seeds from these fixtures; the seeds run in every test run, and the nightly workflow
`.github/workflows/fuzz.yml` runs each target for a minute.

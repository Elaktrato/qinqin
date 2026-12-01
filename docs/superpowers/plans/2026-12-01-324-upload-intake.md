# #324 — security: one upload intake, every parser fuzzed (2026-12-01)

Issue #324 (tracker #331; formerly v0.11.0, folded into v0.10.0). The issue has no owner-decision comment; the
folded-in plan `2026-11-27-v0.11.0-plan.md` §2 sets the rules: **new uploads use the shared intake, security fixes
come with a regression test, and when in doubt the more private and more secure option wins.** Contract **72**
(the orchestrator renumbers).

## Inputs read

- The issue body, tracker #331, `2026-11-27-v0.11.0-plan.md` §2, the v0.10.0 progress handoff (Lessons), the
  v0.9.0 handoff §8 (builder rules).
- Every upload route (`grep FormFile|MultipartReader|ParseMultipartForm|zip.NewReader|zip.OpenReader`):
  `POST /api/admin/packs` (`handleStagePack`, streams to disk, Yomitan plain zips included), `POST
  /api/admin/dictionaries` (`handleInstallDictionary`, `ParseMultipartForm` with 32 MiB in memory and the rest in
  the OS temp dir), `POST /api/library/upload` (epub, `ParseMultipartForm`), `POST /api/library/import` (#69: paste,
  txt, epub, srt/vtt/ass, URL through the network guard), `POST /api/account/avatar` (streamed, in memory), `POST
  /api/journal/photos` (`ParseMultipartForm`), `POST /api/account/restore` (raw zip body to `<data>/tmp/restore`).
  `POST /api/admin/packs/staged/{token}` imports an already staged pack (no body). There is no deck import yet
  (#60 is not in this milestone); grammar, theme, font, image and lemma packs arrive through the pack upload.
- Every zip reader: `pack.ExtractZipAt` (packs, dictionaries, the CLI `qinqin seed`), `yomitan.OpenZip`/`CheckZip`,
  `epub.Parse`, `backup.Open`, `aozora` (a downloaded zip), `dict/source.go` and `freq/freq.go` (CLI builders).
- `cmd/qinqin/main.go` `newHTTPServer`: no `ReadTimeout` on purpose; "uploads set their own deadlines" — **but no
  upload route sets one** (gap 1 below).

## Gaps found before building

1. **No upload has a read deadline.** A client that drips a pack upload holds the one stage slot (and a backup
   upload the user's restore slot) for as long as it likes; `ReadHeaderTimeout` covers only the headers.
2. **No compression-ratio or overlapping-entry check** in any zip reader: the caps on bytes written bound a zip bomb's
   disk use, but an overlapping-entry bomb (many central-directory entries over one compressed kernel) is read
   again and again up to the total cap, and a 1000:1 entry is inflated before the cap stops it.
3. **Duplicate names** are not refused by the pack extractor (a later entry overwrites an earlier, checked one, also
   case-insensitively on a case-insensitive data volume) nor by the Yomitan reader. File/directory clashes (`a` and
   `a/b`) surface as a 500 from `MkdirAll`.
4. **Backslashes and drive letters** in zip names are accepted by the pack extractor (harmless on Linux, a traversal
   on a Windows host or a Windows admin's unzip of a staged pack).
5. **The type is trusted from the name**: the text import reads a `.epub` that is not a zip, and a `.txt` that is a
   PNG reaches the encoding detector; the dictionary route accepts anything in the `pack` field up to 128 MiB.
6. **`POST /api/admin/dictionaries` and `POST /api/journal/photos` use `ParseMultipartForm`**: up to 32 MiB of a
   pack held in memory, the rest spooled to the OS temp dir (outside the data volume and its sweeps).
7. **The user's file name reaches the book title** with control and bidi-override characters intact (a title that
   renders reversed).

## Design

**`server/internal/intake`** — one package every upload goes through:

- **`Rule`** per upload (`Pack`, `Dictionary`, `Epub`, `TextImport`, `Avatar`, `Photo`, `Backup`): the multipart file
  field (or the raw body), the byte cap, the accepted content types, in memory or to a file, the small form fields
  read (each at most 8 KiB, at most 16 parts), the deadlines (total and idle), and the route's existing error codes
  for "too large" and "wrong type" (clients already map them; nothing is renamed).
- **`Receive(w, r, rule, dst)`** streams the request: the body capped at the rule's bytes plus 1 MiB of framing
  (`http.MaxBytesReader`), the file part counted while it is copied and refused at cap + 1 byte (never read to the
  end first), its first 512 bytes sniffed before anything else is read and refused at once when the type is not
  accepted, written to `dst` (created `O_EXCL`, mode 0600) or held in memory; the connection's read deadline is
  moved forward on progress (idle window) and never past the total deadline. The answer is an `*Upload` (`Data` or
  `Path`, `Size`, `Type`, the sanitised display `Name`, the fields) with `Remove()`; any failure removes `dst`.
- **`Sniff(head)`**: zip (`PK\x03\x04`, `PK\x05\x06`), gzip, PNG, JPEG, GIF, WebP, PDF, and a list of other binary
  signatures (ELF, PE, Mach-O, 7z, RAR, xz, bzip2, zstd, SQLite, WASM, class files, MP3/MP4/OGG/WAV/FLAC, TIFF,
  BMP, ICO, AVIF/HEIC); **text** is what has none of them and no NUL byte (a UTF-16 byte order mark allows NULs).
- **`CheckZip(zr, size, limits)`** for every zip, uploaded or not: entry count; declared sizes per entry and in total
  (Go's reader refuses an entry that inflates past its declared size, so the declared sizes are the real ones);
  compression ratio per entry and for the archive (above a 1 MiB floor); **overlapping entries**; names (empty, NUL
  or control characters, backslash, absolute, drive letter, `.`/`..`/empty parts, longer than 1024 bytes or 32
  levels); **duplicates** case-insensitively, and file/directory clashes; only regular files and directories
  (symlinks, devices, pipes, sockets refused); encrypted entries; methods other than store and deflate. A refusal is
  an `*ArchiveError` with a stable reason (`entries`, `size`, `ratio`, `overlap`, `name`, `duplicate`, `link`,
  `special`, `encrypted`, `method`, `damaged`) the caller wraps in its own error (`pack_invalid`, `backup_invalid`,
  `epub_unreadable`).
- **`DisplayName(name)`**: the base name (both separators), valid UTF-8, without control, bidi-override or isolate
  characters, trimmed, at most 255 bytes. Server-side file names are never the user's: tokens, hashes or
  `os.CreateTemp`.

**Errors** (contract `uploads/intake.json`): the route's own too-large code (413: `too_large`, `photo_too_large`,
`backup_too_large`), its own type code (415: `unsupported_image`, `import_unsupported`, `unsupported_media_type`;
packs and dictionaries 400 `pack_invalid` "not a zip file", the epub upload 422 `epub_unreadable`), **new 408
`upload_timeout`**, 400 `bad_request` for a malformed form, a missing field or a second file.

**Parsers fuzzed** (Go native, `testing.F`, seed corpora from the existing fixtures): the intake (sniff, names,
`CheckZip`), pack manifests, CC-CEDICT, JMdict, KANJIDIC2, Unihan, Yomitan (index, term and kanji rows, structured
content), epub (`Parse`, `ExtractHTML`), the text import (encodings, txt, srt, vtt, ass, HTML articles), SVG
(`CheckSVG`/`CanonicalSVG`), theme files, font faces, backup archives, avatars and journal photos, sync push bodies.
Seeds run in every `go test`; a nightly workflow runs each target for 60 s; here each ran for a bounded time
(Execution record).

**Serving files back**: every stored-file response (avatars, journal photos, dictionary media, audio clips, AI
speech, fonts, stroke files, packages) carries `X-Content-Type-Options: nosniff` and `Content-Security-Policy:
default-src 'none'; sandbox`, its type from the server's own record.

## Tasks

1. Plan (this file).
2. `intake`: `Sniff`, `DisplayName`, `CheckZip` with tests first, then fuzz targets.
3. `intake.Receive`: multipart and raw body, caps while reading, sniff first, deadlines, temp files; tests first
   (a body that would be infinite stops at cap + 1; a dripping client gets 408; `dst` removed on every failure).
4. Packs and dictionaries (stage and install) and Yomitan on the intake; `pack.ExtractZipAt` and
   `yomitan.CheckZip` call `CheckZip`; regression tests for every gap.
5. Epub upload and text import on the intake (sniff decides binary or text; the name only picks among text formats);
   `epub.Parse` calls `CheckZip`; display names sanitised.
6. Avatar and journal photo on the intake (images sniffed before the decoder sees them).
7. Backup restore on the intake (`ReceiveBody`); `backup.Open` calls `CheckZip`; the other zip readers (aozora,
   CLI sources) too.
8. Fuzz targets for every parser; run each, fix what they find, each fix with its regression test.
9. File-response headers.
10. Contract 72 `uploads/` (README, `intake.json`), Go and web contract tests, `upload_timeout` in the web's error
    map with en/de/ja and the reviews, ContractVersion, CHANGELOG.
11. Wiki (admin page "Upload limits"), `docs/releases/NEXT.md`, the nightly fuzz workflow.

## Rulings

- Ruling: **existing error codes are kept** per route; the intake only adds `upload_timeout` — clients (web, Android
  shell, scripts) already map the codes, and the contract lists which code each route answers — cost if wrong: a
  later rename to shared `upload_*` codes is a contract bump with a web change.
- Ruling: **deadlines**: images 2 min total, text and epub 5 min, packs, dictionaries and backups 30 min; every
  upload is cut after 60 s without a byte — a 128 MiB pack at 100 KiB/s needs about 22 min, a phone photo at that
  speed under 2 min; a slow-drip client can hold a slot for at most the total — cost if wrong: an admin on a very slow
  link gets 408 and uses `qinqin seed` (named in the wiki).
- Ruling: **compression ratio at most 200:1** per entry and for the whole archive, above 1 MiB uncompressed — real
  JSON banks and backups deflate 5–30:1, a deflate bomb reaches about 1000:1 — cost if wrong: an unusually
  repetitive legitimate file is refused with reason `ratio`; the admin can still unzip and seed it from a directory.
- Ruling: **backslashes, drive letters and `.` parts in zip names are refused** — the more secure choice; modern
  zip tools write `/` — cost if wrong: a zip from a very old Windows tool must be re-zipped.
- Ruling: **names that are not UTF-8 are accepted** (legacy encodings of old Japanese and Chinese zips): they cannot
  express a traversal the byte checks miss — cost if wrong: an odd file name in a staged pack's listing.
- Ruling: **duplicates are compared case-insensitively** (`strings.ToLower`) — the data volume may be
  case-insensitive (macOS, Windows bind mounts) — cost if wrong: a pack with `A.json` and `a.json` must rename one.
- Ruling: **content decides binary or text, the name decides among text formats** for the text import; a `.epub`
  that is not a zip and a zip that is not named `.epub` (or nameless) are refused 415 `import_unsupported` — cost if
  wrong: an epub saved without extension still works (sniffed as zip → epub).
- Ruling: **in memory up to 20 MiB, to a file above** (avatars, photos, epubs and texts in memory as before; packs,
  dictionaries and backups to a 0600 file in the data volume) — cost if wrong: memory per concurrent upload is the
  same as before this change.
- Ruling: **file responses get `default-src 'none'; sandbox`** even for fonts and audio — a CSP on a non-document
  response changes nothing for its legitimate use and stops it rendering as a page — cost if wrong: none known.
- Ruling: **the type is judged before the size**: a non-zip epub over 20 MiB is 422 `epub_unreadable`, not 413
  (cheaper refusal, nothing more read) — cost if wrong: a client that relied on 413 for a huge wrong file shows the
  type message instead.
- Ruling: **after a refusal the server waits at most 1 s** for the rest of the body and hands `r.Body` back to
  net/http, which closes the connection after letting the client read the answer (expiring the deadline at once made
  clients see a reset instead of the answer) — cost if wrong: a slow client still loses the answer and sees a network
  error.
- Ruling: **a restore body that is not a zip is refused at once** (422 `backup_invalid`) instead of getting a token
  whose stage turns invalid — clients already map the code — cost if wrong: a client that only reads stage errors
  shows its generic error.
- Ruling: **"briefly in CI" is the seed corpora**, which run in every `go test` of the build workflow; the nightly
  `fuzz.yml` runs each target for 60 s — cost if wrong: a CI minute per target would add about 30 minutes to every
  PR.
- Ruling: **every stored-file response gets nosniff and `default-src 'none'; sandbox`** through one helper — the AI
  speech clips had no nosniff — cost if wrong: none known.
- Ruling: **quotas (#317) are not in this change**: #317 is "quotas off by default" and builds on this intake's
  `Upload.Size`, which is known before anything is stored — cost if wrong: #317 adds the check at the same spot.

## Local follow-up

1. A real 128 MiB pack upload over a slow link (a phone hotspot) to confirm the 30 min total and 60 s idle deadlines
   behind Caddy (whose own timeouts may cut first).
2. A few real Yomitan dictionaries (JMdict, a frequency list, one with images) and real backups from a long-used
   account through the ratio rule.

## Execution record

- Task 1: plan `1b18470d`.
- Task 2 (`107625cf`): tests first for `Sniff`, `DisplayName`, `CheckZip` (compile failure, then one helper bug: the
  test zip builder could not write stored members); fuzz targets `FuzzSniff`, `FuzzDisplayName`, `FuzzCleanMember`,
  `FuzzCheckZip`.
- Task 3 (`b0f8d89d`): **not test-first** — `Receive` was written, then its tests, which found two bugs: closing a
  part on failure read the rest of it (a refused type read the whole body), and clearing the read deadline before
  net/http's post-handler body read made a refused idle client hang. Both fixed before the commit.
- Task 4 (`18568e29`, `a4b901e5`): regression tests first, seen failing (duplicate and case-duplicate members, a file
  where a folder is — was a 500 from `MkdirAll` —, backslash and drive-letter names, a deflate bomb written to disk;
  Yomitan duplicate and bomb). `TestFingerprintKeepsTheTotalReadCap` adjusted: a zip declaring more than the budget
  is now refused when opened.
- Task 5 (`8337909e`): text import regression test first (a text named `.epub` reached the epub parser, a PDF named
  `.txt` was imported); epub duplicate/bomb test first. `TestParseManyTextTokensIsLinear` lifts the ratio rule (its
  chapter is synthetic and compresses past 200:1). `TestLibraryUploadRejects` updated: type before size.
- Task 6 (`76abae9a`): existing photo tests updated (type before size; a broken JPEG head still shows the pending cap
  is checked before decoding).
- Task 7 (`0e593bdf`): backup bomb/link test first (the bomb was inflated past 1 MiB before the line cap stopped it);
  frequency-pack duplicate test seen failing without the fix. The `two_mib_line` reject builder now uses letters that
  do not compress like a bomb. Aozora and the dictionary source builders run `CheckZip` (no new test: the guard test
  below covers that they do).
- Guard (`e6b3cb7e`): `intake/coverage_test.go` fails when a non-test file reads a multipart form, or opens a zip
  without `intake.CheckZip`/`NewZipReader` (one detection-only exception, `api/handlers_packs.go`).
- Bidi (`7d538c16`, found while testing display names): `library.Store.Create` and the text import's titles drop bidi
  controls; tests first. (The epub and text import fuzz targets landed in this commit by mistake.)
- Task 8 (`60787510`): fuzz targets for every parser.
- Task 10 (`40a781aa`, `31028c27`, later `a41f5f94`): contract 71, renumbered 72 on the second merge, wiki, web test, i18n.
- Task 9 (`dbc0e299`): file headers, assertions added first and seen failing.
- Task 11 (`532e4f03`): `scripts/fuzz.sh`, `.github/workflows/fuzz.yml`.

### Fuzzing here (30 s per target, 4 workers, `scratchpad/324-fuzz.sh 30`)

No crash, panic or failing property in any of the 30 targets (29 new, plus the existing `FuzzExifOrientation`). Executions in 30 s: intake `FuzzSniff` 798k,
`FuzzDisplayName` 812k, `FuzzCleanMember` 691k, `FuzzCheckZip` 440k; pack `FuzzManifest` 396k, `FuzzLoadExtracted` 42k;
dict `FuzzParseCedict` 231k, `FuzzParseJMdict` 194k, `FuzzParseUnihan` 384k, `FuzzParseKanjidic2` 6; yomitan
`FuzzParseIndex` 979k, `FuzzParseTerm` 1.07M, `FuzzParseKanji` 761k, `FuzzSanitize` 350k, `FuzzOpenZip` 13; epub
`FuzzParse` 293, `FuzzExtractHTML` 150k; text import `FuzzImportFile` 99k, `FuzzArticle` 134k, `FuzzDecode` 177k;
`FuzzCanonicalSVG` 99k; `FuzzParseFile` (themes) 208k; `FuzzParseFaces` 411k, `FuzzParseUnicodeRange` 298k; lemma
`FuzzParse` 1.5k; backup `FuzzOpen` 2.2k; `FuzzNormalize` (avatar) 195k; `FuzzNormalizePhoto` 8.7k;
`FuzzExifOrientation` 2.4M; sync `FuzzPush` 154k.

**Three targets barely ran under the fuzz engine** (`FuzzParseKanjidic2`, yomitan `FuzzOpenZip`, epub `FuzzParse`):
the worker sat at full CPU with no executions after the baseline, also when run alone. The interrupted input replays
in milliseconds, and a direct probe of 20,000 random mutations of each seed (Kanjidic2: all in 1.1 s; epub: the
slowest 15 ms) found no slow input, so this looks like the engine, not a slow parser. Not resolved here: a follow-up
for the nightly run (#330's review can take it): find why these workers stall.

## Gates

(see the report)


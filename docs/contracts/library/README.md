# Reader library rows

The reader's library: books, bookmarks, highlights and the reading position, as the library routes serve
them (`/api/library/books...`, see `docs/wiki/API-Routes.md`). Spec:
`docs/superpowers/specs/2026-11-16-v040p-core-features-design.md` (Q5, issue #85). Server:
`server/internal/library/{library,bookmarks,highlights}.go`, handlers in
`server/internal/api/handlers_{library,bookmarks,highlights}.go`. Fixture: `rows.json`, driven against the
handlers with two users by `server/internal/api/contract_library_test.go`.

## Rows (every key always present)

| Row | Keys |
| --- | --- |
| book | `id`, `workspaceId`, `language`, `title`, `author`, `source`, `sourceId`, `sourceUrl`, `attribution`, `licenseNote`, `chapterCount`, `position`, `createdAt`, `updatedAt` |
| bookmark | `id`, `bookId`, `position`, `label`, `createdAt`, `updatedAt` |
| highlight | `id`, `bookId`, `chapter`, `paragraph`, `start`, `end`, `text`, `color`, `note`, `createdAt`, `updatedAt` |

- Times are RFC 3339 UTC seconds. `updatedAt` is the row's write stamp: creation, then a position `PUT`
  (book), a relabel (bookmark), a colour or note edit (highlight). A request that changes nothing (an
  existing bookmark at the same position, a highlight edit with no field) leaves it.
- Ids are never reused (`AUTOINCREMENT` on all three tables since migration 038).
- Every row belongs to one user; another user's ids are 404 on every route (never 403), exactly like ids
  that do not exist.

## Chapters

`GET /api/library/books/{id}/chapters/{n}` answers `{title, paragraphs, vertical?}`: `paragraphs` is a list of
paragraphs, each a list of runs `{text, ruby?}`. `vertical: true` is present only on every chapter of an epub that
declares Japanese vertical text (#150, `reader/vertical.json`); a client treats a missing key as false.

## Rules

- **Position** (book `position`, bookmark `position`): `<chapter>:<paragraph>`, both zero-based decimal
  integers, written by clients. The server stores any string of at most 1024 bytes (413 above) and never
  parses it; an empty book position means "the beginning". A bookmark needs a non-empty position (422);
  one bookmark per position (a second `POST` at the same position answers the existing one with 200).
- **Label**: whitespace runs collapse to one space, trimmed; control and bidi-control characters dropped;
  at most 120 code points (422).
- **Highlight range**: `start`/`end` are code-point offsets into the paragraph's plain text, `end`
  exclusive; `text` must be exactly those code points (not empty, no leading or trailing whitespace) —
  UTF-16 offsets are refused (422). The chapter must exist (422). Ranges of one paragraph may touch but not
  overlap: 409 `{"error": "highlight_overlap", "message": …, "existingId": <id>}`; the cap is 409 `highlight_limit`.
- **Colour**: `yellow` (default), `green`, `blue`, `pink`; anything else 422.
- **Note**: CR LF and CR become LF, control and bidi-control characters dropped, at most 2000 code points
  (422). A highlight's text is at most 500 code points; a book holds at most 2000 highlights and 200
  bookmarks (409).

## Deletions

Books, bookmarks and highlights are hard-deleted. Every deletion (one bookmark, one highlight, a book with
its bookmarks and highlights, a workspace with its books) also writes one `library_deletions` row
`(user_id, collection ∈ books|bookmarks|highlights, row_id, workspace_id, deleted_at)` in the same
transaction (a failing log write rolls the deletion back). The log is sync bookkeeping for the paged
library sync of item 5: it is never exported in a backup, deleted with the user and cleared by a restore
(every client pulls in full after a restore). No route serves it yet.

## Importing your own text (#69, contract 65)

`POST /api/library/import` (multipart; a signed-in user, never an access token) reads a learner's own material into a
book of one of their workspaces. Plan: `docs/superpowers/plans/2026-11-30-69-text-import.md`. Server:
`server/internal/library/textimport/`, `api/handlers_textimport.go`. Fixture: `import.json` (the constants, extensions,
sources, chapter, subtitle, language, encoding and title cases), decoded by `library/textimport/contract_test.go` and
`apps/web/src/lib/features/reader/textImport.test.ts`.

| Field | |
| --- | --- |
| `workspace` | required; another user's or an unknown workspace is 404 `workspace_not_found` before anything is read or fetched |
| `kind` | `paste`, `file` or `url` (anything else 400) |
| `file` | the bytes for `paste` (sent as a file part) and `file`; at most `maxBytes` (20 MB, 413 `too_large`) |
| `url` | for `url`: an absolute `http`/`https` address without login, at most 2048 bytes |
| `title` | optional: the confirmed title (white space collapsed, at most `titleMaxChars`); empty = detected |
| `preview` | `1`: parse only, 200 with the preview; otherwise store, 201 with the book row |

**Preview** (every key always present): `title`, `author`, `language`, `detectedLanguage`, `format` (`text`, `epub`,
`srt`, `vtt`, `ass`, `html`), `encoding` (`UTF-8`, `UTF-16LE`, `UTF-16BE`, `Shift_JIS`, `EUC-JP`, `GB18030`, `Big5`;
empty for an epub), `source`, `sourceUrl`, `chapterCount`, `characters` (code points of the text), `chapters` (the
first `previewChapters`: `{title, paragraphs}` with the paragraph count). A client sends the same input again without
`preview` to store it.

- **Format**: by the file name's extension (`extensions`), else sniffed (zip → epub, `WEBVTT` → vtt, `[Script Info]` →
  ass, a numbered SRT timing block → srt, otherwise text). A page by its content type (`text/html`,
  `application/xhtml+xml` → html; `text/plain`, `application/octet-stream` → by the address's extension, `text/plain`
  else text; `text/vtt`, `application/x-subrip`, `text/x-ass`, `application/epub+zip`); another type, or NUL bytes in
  a text, is 415 `import_unsupported`. The content decides binary or text (#324, `uploads/README.md`): a zip must be
  an epub and an epub a zip, any other binary content (a picture, a PDF) is refused, and a paste is text; a name and
  a content that disagree are 415 `import_unsupported`. The file name is display metadata only (control and bidi
  characters dropped).
- **Encoding**: a byte order mark decides; valid UTF-8 is UTF-8; otherwise Shift_JIS, EUC-JP, GB18030 and Big5 are
  scored by the share of their multi-byte characters in the encoding's common rows and the best at or above
  `encodings.threshold` wins (a tie: the workspace language's encodings first). Nothing → 422 `import_encoding`. A
  page's declared charset (header or `<meta>`) is used when it is given.
- **Text**: every non-empty line (control characters dropped, a tab a space, trimmed) is a paragraph; a heading line of
  at most `headingMaxChars` without `。！？!?` (`第` + numeral + 章回話话节節卷巻部篇幕集…, a lone 序章 終章 终章 楔子 序
  尾声 尾聲 あとがき まえがき プロローグ エピローグ, `Chapter <n>`, Markdown `#`–`###`) starts and titles a chapter;
  text before it is an untitled chapter; a chapter without paragraphs is left out; a chapter over `chapterMaxChars`
  code points is cut at paragraph boundaries, the later parts titled `<title> (2)`, `(3)`….
- **Subtitles**: SRT, VTT (NOTE, STYLE, REGION skipped) and ASS/SSA (`[Events]`, `Format`, `Dialogue`; `Comment`
  skipped; `{…}` dropped, `\N` a line break, `\h` a space). Tags and entities removed; a cue's lines joined directly
  next to a CJK character, else with a space; empty cues and a cue equal to the one before dropped; sorted by start.
  One cue is one paragraph; chapters are 10-minute windows titled `H:MM:SS`.
- **Web page**: fetched under the network guard (`server/internal/netguard`): the address actually dialled is
  checked after DNS, each redirect (at most 5) before it is followed, no proxy; 20 s and `maxBytes`. Private
  addresses only with `QINQIN_IMPORT_ALLOW_PRIVATE`; link-local, metadata, unspecified and multicast never. A refused
  address 422 `url_blocked`; no answer, a timeout, too many redirects or a non-2xx status 502 `fetch_failed`. A fetch
  holds the user's one import slot (429 `import_busy`). The article: chrome (`nav`, `header`, `footer`, `aside`,
  forms, scripts, hidden elements and their roles) removed, the longest `<article>`, else `<main>`, else `<body>`;
  the title `og:title`, `<title>`, the first heading, the host.
- **Language** (`language`): no Han and no kana → 422 `import_empty`. `detectedLanguage` is `ja` when kana are at
  least `kanaShare` of the Han and kana, `zh` when at least `markerShare` of the Han are `simplifiedMarkers`, else
  empty (fits both). The book's `language` is the detected one when there is one, else the workspace's; a commit in
  another language than the workspace's is 422 `language_mismatch`. An epub: its `dc:language` (primary subtag), the
  workspace's without one.
- **Title** (`titles`): the confirmed one; an epub's or page's own; a file's name without its extension; the first
  chapter's title (never a subtitle window's time); the first paragraph cut to 30 code points with `…`.
- **The book**: `source` by kind and format (`sources`: `paste`, `file`, `subtitles`, `upload` for an epub, `web`);
  `sourceId` the SHA-256 of the input bytes (the same text again is 409 `book_exists`; an epub matches the one the
  older `POST /api/library/upload` stored); `sourceUrl` the page's final address. An imported text is a library book
  like any other: bookmarks, highlights, read next, backups, restore, workspace and account delete and the deletion
  preview all treat it so.

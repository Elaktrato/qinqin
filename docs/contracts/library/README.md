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
| book | `id`, `workspaceId`, `language`, `title`, `author`, `source`, `sourceId`, `sourceUrl`, `attribution`, `licenseNote`, `chapterCount`, `position`, `createdAt`, `updatedAt`, `video` |
| bookmark | `id`, `bookId`, `position`, `label`, `createdAt`, `updatedAt` |
| highlight | `id`, `bookId`, `chapter`, `paragraph`, `start`, `end`, `text`, `color`, `note`, `createdAt`, `updatedAt` |

- `video` is `{name, durationMs}` for a video text (#470, below), `null` for every other book.
- Times are RFC 3339 UTC seconds. `updatedAt` is the row's write stamp: creation, then a position `PUT`
  (book), a relabel (bookmark), a colour or note edit (highlight). A request that changes nothing (an
  existing bookmark at the same position, a highlight edit with no field) leaves it.
- Ids are never reused (`AUTOINCREMENT` on all three tables since migration 038).
- Every row belongs to one user; another user's ids are 404 on every route (never 403), exactly like ids
  that do not exist.

## Chapters

`GET /api/library/books/{id}/chapters/{n}` answers `{title, paragraphs, vertical?, page?, cues?}`: `paragraphs` is a
list of paragraphs, each a list of runs `{text, ruby?}`. `vertical: true` is present only on every chapter of an epub
(or a PDF, #469) that declares Japanese vertical text (#150, `reader/vertical.json`); a client treats a missing key as
false. `page` is present only on the chapters of a PDF: the page (from 1) the chapter was read from. `cues` is present
only on a chapter read from subtitles (#470): one `{start, end}` per paragraph, in milliseconds of the video
(`import.json` `subtitles`); a client treats a missing key, or one whose length is not the paragraphs', as no times.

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
| `lines` | `1`: a video's second subtitle (#554, below): read the subtitle file into its lines, 200, store nothing |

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
  next to a CJK character, else with a space; empty cues dropped; sorted by start; a cue equal to the one before is
  dropped and the one before ends at the later end. One cue is one paragraph; chapters are 10-minute windows titled
  `H:MM:SS`. Each chapter keeps its cues' times (`cues`, #470): the end is the timing line's second time (VTT's
  settings after it ignored; ASS's `End` field); an end that is missing, unreadable or before the start is the
  start. A time from `cueMaxMs` (100 hours) on is unreadable, so its cue is skipped when it is the start. ASS
  drawings (the text after a `\p1` override, up to `\p0`) are left out with the overrides.
- **Video texts** (#470): the video page sends a subtitle file (kind `file`) with `videoName` (the video file's name,
  cleaned as a title is: control characters as spaces, bidi controls dropped, white space collapsed; 1 to 255 code
  points) and `videoMs` (its length in whole milliseconds, 1 to under 100 hours). Both or neither; anything else is
  400 `bad_request`, and with a file that is not SRT, VTT or ASS 415 `import_unsupported`. The book's `source` is
  `video` (so the same file is a plain text and a video text once each) and `video` is `{name, durationMs}`. The video
  itself never reaches the server. A video text is a library book like any other (bookmarks, highlights, backups,
  sharing: a linked copy keeps `video`); its reading position is the line on screen.
- **A second subtitle** (#554, contract 169, `import.json` `subtitleLines`): `lines=1` with kind `file` reads an SRT,
  VTT or ASS file by the same subtitle reader and answers 200 `{format, encoding, lines: [{start, end, text}]}`
  (`Cache-Control: no-store`), the lines in time order with their cue times in milliseconds. Nothing is stored and no
  language is asked for (a translation may be in any language; the encoding is detected as for any file). `lines`
  other than `1`, another kind, `videoName`/`videoMs` or `preview` with it are 400 `bad_request`; a file that is not
  subtitles 415 `import_unsupported`, subtitles without a cue 422 `import_empty`. The video page keeps the lines on
  the device (IndexedDB, beside the video text); the server never sees them again.
- **Web page**: fetched under the network guard (`server/internal/netguard`): the address actually dialled is
  checked after DNS, each redirect (at most 5) before it is followed, no proxy; 20 s and `maxBytes`. Private
  addresses only with `QINQIN_IMPORT_ALLOW_PRIVATE`; link-local, metadata, unspecified and multicast never. A refused
  address 422 `url_blocked`; no answer, a timeout, too many redirects or a non-2xx status 502 `fetch_failed`. A fetch
  holds the user's one import slot (429 `import_busy`), as every import kind does (a paste, a file, a PDF too). A page with a tag or text run over 4 MiB (an inline script
  counts), an element with more than 64 attributes, more than 200,000 tags (start tags, and end tags outside skipped
  content other than those of inline formatting) or more than 200,000 kept attributes, or whose cleaned copy would
  grow past twice the page, is 413 `too_large` before it is parsed. The parser reads a cleaned copy: every other start
  and end tag as it came, with only the attributes the reader looks at (values cut at 2 KiB), inline formatting tags
  left out (their text kept, unless the tag is hidden: then its text up to its end tag is left out),
  comments, scripts, styles, `svg`, `math` and embedded content left out whole. The article: chrome (`nav`, `header`, `footer`, `aside`,
  forms, scripts, hidden elements and their roles) removed, the longest `<article>`, else `<main>`, else `<body>`;
  the title `og:title`, `<title>`, the first heading, the host.
- **Language** (`language`): no Han and no kana → 422 `import_empty`, unless the workspace's language is another than
  Chinese or Japanese (German, Spanish) and the text has letters: then `detectedLanguage` is empty and the book is the
  workspace's. `detectedLanguage` is `ja` when kana are at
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

## A PDF (#469, contract 167)

A PDF is read **on the device**: the Reader's import opens it with pdf.js in a worker and sends only the text of its
pages; the PDF file and the pictures of its pages never reach the server (they stay in the device's IndexedDB,
`apps/web/src/lib/features/reader/pdf/`). Fixture: `pdf.json`, decoded by `library/textimport/pdf_contract_test.go`
(the server's reading of the pages) and `apps/web/src/lib/features/reader/pdf/pdfText.contract.test.ts` (the limits
and the device's reflow of a page's lines).

- **The request**: `POST /api/library/import` with `kind` `pdf` and `file` the JSON `{title, author, vertical, pages}`
  (`payload`), each page `{page, label, text}`: its number from 1, its label (`iv`, `12`; the number when empty, cut
  at `labelMaxChars`) and its text, one paragraph per line. `title` and `author` are the PDF's own (its document
  information); the file part's name is the PDF's file name (the title when the PDF has none). The JSON counts toward
  `maxBytes` and the caller's storage like any import; there is no other upload.
- **Limits** (`limits`): the device refuses a PDF over `maxBytes` or `maxPages` before parsing it, and gives the parse
  `parseSeconds` (the worker is stopped then). The server refuses more than `maxPages` pages or a page numbered over
  it (413 `too_large`), pages out of order, numbered below 1 or anything that is not one such JSON object (415
  `import_unsupported`), and pages without Chinese or Japanese text (422 `import_empty`).
- **Chapters** (`pages`): one per page with text (a page whose lines are all empty is left out; the others keep their
  numbers), titled `titlePrefix` + label (`p. 12`) and carrying `page`. The lines become paragraphs as in a pasted text
  (control characters dropped, a tab a space, trimmed); a page over `chapterMaxChars` is cut like a chapter, every
  part keeping its `page`. `format` and `source` are `pdf`, `encoding` `UTF-8`. The language rule is a text's; when
  `vertical` is true and the book is Japanese every chapter is `vertical` (Chinese books stay horizontal).
- **Title**: the confirmed one; the PDF's own; the file's name without `.pdf`; the first paragraph (never a page's
  title).
- **On the device** (`reflow`): pdf.js gives each page's text as runs on lines; the device joins a line to the one
  before it unless that line is short (under 80 % of the page's longest line, in code points) or the line is indented,
  drops spaces between CJK characters and before CJK punctuation and folds the vertical presentation forms (`︒` → `。`). A page whose text has no
  CJK character and no letter is a scanned page: the device offers to read it with `POST /api/recognize`
  (`recognize/README.md`), whose lines it reflows the same way. `vertical` is true when most of the text is set in
  vertical fonts.

## News feeds

`feeds.json`. A learner follows RSS and Atom feeds per workspace; nothing of a feed is stored on the server.

- **Reading a feed** (`POST /api/library/feeds/read` `{url, refresh}`): the server fetches the address through the
  network guard of the URL import (same policy, `QINQIN_IMPORT_ALLOW_PRIVATE`; at most 4 MiB, the user's one import
  slot). A web page is read for the first `<link rel="alternate">` of type RSS, Atom or RDF, which is fetched in turn
  (one step, guarded the same). The answer: `{url, title, siteUrl, fetchedAt, items}`, `url` the address the feed
  was read from after redirects (the one a client keeps). Each item `{key, title, link, published, summary, full}`:
  `key` the hex SHA-256 of the address the feed was read from, a newline and the item's id (its guid or Atom id, else
  its link, else its title, a newline and its date as written), so one guid in two feeds names two items;
  `link` an absolute http(s) address or `''`; `published` RFC 3339 UTC or `''`; `summary` plain text of at most
  `maxSummary` code points; `full` when the item's own text holds at least `fullTextMin` Han and kana characters.
  At most `maxItems` items, in feed order; an item whose key came before is dropped. A feed's encoding is UTF-8 after a UTF-8 byte order mark, else its XML
  declaration's, else the charset of the answer's `Content-Type`, else UTF-8. A feed with an element of more than 64
  attributes, an item of more than 256 child elements or elements nested more than 128 deep, or a feed whose encoding
  does not write markup in ASCII (UTF-16, ISO-2022-JP), or that declares a second encoding further on, is
  `feed_unreadable`; a
  page that goes over the web page caps (above) before its feed link announces no feed. The feed is kept in memory per user and address for `cacheMinutes`;
  `refresh` fetches again once it is `refreshAfterSeconds` old. Errors: 422 `url_blocked`, `feed_unreadable`;
  502 `fetch_failed`; 413 `too_large`; 429 `import_busy`.
- **Reading an item** (`POST /api/library/feeds/import` `{workspaceId, url, key}`): the item (from the kept feed, or
  the feed fetched again) becomes a book of source `feed`, source id `key`, source URL its link and author the
  feed's title. A `full` item is read from its own text as a fetched page is; any other from its page (the URL
  import), and from its own text when the page cannot be read. 409 `book_exists` when the workspace has it, 404
  `not_found` when the item left the feed; the import's errors and the language rule otherwise.
- **Suggested feeds** (`GET /api/library/feeds/suggested?language=`): `{feeds: [{id, name, url, siteUrl, language,
  level, levelHint}]}`, easiest first; `level` one of `levels`. The list is `server/internal/library/feeds/suggested.json`.
- **The learner's feeds**: the workspace-settings key `readerFeeds` (`settings`): `{feeds: [{url, title}]}`, at most
  `maxFeeds`, kept by the client.

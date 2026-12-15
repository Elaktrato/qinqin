# Reading the text of a photo (#467)

How the server reads a photo for a lookup: Search's **Look up from a photo**, and later the scanned pages of a PDF
in the Reader (#469), which reuse the route and the web module. Plan: `docs/superpowers/plans/2026-12-12-v0.13.0-plan.md`
(§2, §7). Server: `server/internal/recognize` (the options and the cleaning of an answer),
`server/internal/api/handlers_recognize.go` (the routes); the offline engine is the journal's Tesseract
(`server/internal/journal/ocr.go`). Web: `apps/web/src/lib/recognize/` (the client, the image preparation and the
word lines).

Fixture: `recognize.json`. Go: `server/internal/recognize/contract_test.go` (limits, options, cleaning, the answer's
keys) and `server/internal/api/handlers_recognize_test.go` (the routes); web:
`apps/web/src/lib/recognize/recognize.contract.test.ts` (limits, the vertical rule, the answer).

## Routes

A signed-in user (never an access token); another user's or an unknown workspace is 404 `workspace_not_found`.

| Route | |
| --- | --- |
| `GET /api/recognize?workspace=` | what a read can use there: `{ai, ocr: {available, languageReady, verticalReady, language}}`, the same shape as `GET /api/journal/capabilities` |
| `POST /api/recognize` | multipart: `file` (the photo), `workspace`, `engine` (`offline` or `ai`), `layout` (optional: `horizontal`, or `vertical` for an offline read in a Japanese workspace) |

The answer (`answer` in the fixture; every key always present; `Cache-Control: no-store`):
`{text, engine, model, unreadable, truncated}`. `text` is the cleaned text (below), one line per line of the photo;
`engine` is the engine that read it; `model` the AI model that answered (`""` offline); `unreadable` is true when
the AI said there is no readable text or the text is empty; `truncated` when the text was cut at `maxRunes`.

## Rules

- **The photo is not kept.** It is received in memory (`uploads/intake.json` rule `recognize`: 10 MiB, JPEG, PNG or
  WebP by content), decoded in one of the server's decode slots like a journal photo (at most 25 megapixels and 100 MiB decoded; EXIF
  rotation applied, all metadata dropped, re-encoded as a JPEG of at most 2576 px), read, and dropped with the
  request. Nothing is written to the data directory and no journal photo row is made; the offline engine reads a
  temporary copy in the system's temporary folder that is removed when Tesseract is done.
- **Engines** (`options`): `offline` runs Tesseract with the workspace language's models (`chi_sim+chi_tra` for
  Chinese, simplified and traditional together; `jpn`; `eng` for the Latin-script languages; none for the others:
  409 `ocr_language_missing`); `layout: "vertical"` reads Japanese top to bottom, right to left with `jpn_vert`
  alone. `ai` sends the decoded photo to the caller's active AI provider with their own key, as the journal's
  **Read with AI** does; vertical is refused there (the AI reads both directions), as is any other engine or
  layout (400 `bad_request`). There is no fallback from one engine to the other.
- **Limits** (`limits`): an offline read counts toward the caller's 60 offline reads an hour, shared with the
  journal's **Read offline** (429 `rate_limited` with `Retry-After`); a read refused before it ran (an undecodable
  photo, 503 `busy`) is given back. An AI read is one AI call (30 an hour, one in flight). Tesseract: at most 60 s
  per read and 2 at once for the server (a third waits 5 s, then 503 `busy`). Without Tesseract: 409
  `ocr_unavailable`; a model that cannot see photos: 409 `no_vision`.
- **Cleaning** (`clean`, `cleanLong`; `recognize.Clean`): what either engine answered is untrusted text. Invalid
  UTF-8 is dropped; CR LF and CR are line ends; control characters, bidi controls, zero-width characters and the
  byte order mark are dropped; in a line every space (a tab, an ideographic space) is one, runs of them one, none at
  the ends and none between two CJK characters (Han, kana, Hangul, CJK and fullwidth punctuation); empty lines are
  dropped. Lines are kept while the text, counting the line ends between them, fits `maxRunes` (5,000 code points:
  the most `POST /api/segment` takes); a first line longer than that is cut at it.
- **Words**: the route answers text only. The page splits each line into words with `POST /api/segment` (the
  server's segmenter, `segment/README.md`) and looks a word up as the Reader does.

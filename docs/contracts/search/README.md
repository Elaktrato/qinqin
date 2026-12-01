# Search: your own content (#308)

One search box finds the dictionary's entries and, below them, the learner's own content: journal entries, the
books and imported texts of the library (#69), notes on entries (#77) and own sentences, the saved ones among them
(#279). Plan with the measurement behind the design: `docs/superpowers/plans/2026-12-01-308-search.md`.

Fixtures:

- `passages.json` (rule `search/passages`): the query rule, the term rule, the passage of a piece (snippet,
  highlights, hits, place) and the limits. Go: `server/internal/search/contract_test.go`.
- `results.json` (rule `search/results`): answers of the route, the links a client makes of them and how a snippet
  is cut at its highlights. Go: `server/internal/api/contract_search_test.go`; web: `lib/search/own/own.test.ts`.

## `GET /api/search/own`

`?workspace=<id>&q=<text>[&source=journal|book|note|sentence][&limit=1–50][&offset=n]`. A signed-in session only
(no access token: a full-text read of the journal is private). 401 without a session; 404 `workspace_not_found`
for a workspace that is not the caller's; 400 `bad_request` for a query that is empty or longer than
`limits.queryMax` after the query rule, an unknown `source`, or a bad `limit`/`offset` (`limit` defaults to
`pageDefault`). Never cached (the service worker leaves it to the network).

What is searched — **only the caller's own content**, never another learner's:

| Source | A piece | `title` / `subtitle` | `link` |
|---|---|---|---|
| `journal` | an entry of the workspace (its title and text) | the entry's title / its date | `{kind: "journal", entryId}` |
| `book` | a chapter of a book of the workspace (its title and paragraphs) | the book's title / the chapter's title | `{kind: "book", bookId, chapter, paragraph, start, end}` |
| `note` | a live note of the workspace (`notes/` absent rule) | the entry's headword / `""` | `{kind: "entry", entryId}` |
| `sentence` | a live own sentence of an entry in the workspace's language (its text, its translation on a second line) | the entry's headword / `""` | its book place (`reader/sentence-sources.json`), else `{kind: "entry", entryId}` |

A book's paragraph is its runs' text joined (ruby left out), the same plain text the reader's offsets count. A book
link's `paragraph`, `start` and `end` are the first match's place; `paragraph` is `null` (and `start`, `end` 0)
when the match is only in the chapter's title or lies beyond `limits.readerOffsetMax`.

### Terms

The query (the query rule) is searched together with what the workspace language's dictionary says it means, at
most `limits.maxExpanded` entries, listed in the answer as `expanded: [{entryId, written, reading}]` (`reading` is
`{type, value}` or `null`; a client shows it through the learner's romanisation setting):

- **Japanese:** when the segmenter reads the whole query as one word (written form, kana or romaji, inflected or
  not), its entries; else the entries whose kana reading is exactly the query. Each adds its written forms and kana
  readings; a verb or い-adjective adds the conjugation engine's forms of each (`conjugation/`) and their stems
  (the polite form without ます, the adjective's て form without て) when at least two code points long. So
  `たべる` finds `食べた`, `食べた` finds `食べます`.
- **Chinese:** a query in characters adds the entries written exactly so, with their other forms (`学习` finds
  `學習`); a pinyin query (tone marks, tone numbers or none) adds the entries whose pinyin is exactly it.

The term rule (`passages.json` `terms`) then drops duplicates and every term containing another one and keeps at
most `limits.maxTerms`.

### Matching

A piece matches when its title or body contains one of the terms as written (exact code points: no case or width
folding). The server keeps a trigram index (SQLite FTS5) for terms of three or more code points and scans the
caller's pieces for shorter ones; the measurement in the plan chose this over a segmenter-based index (recall 1.0
against 0.20–0.99).

### The answer

`{query, expanded, counts: {journal, book, note, sentence}, total, results}`: `counts` are the matching pieces of
each source, `total` those of the `source` filter (all sources without one), `results` one page of them ordered by
source (journal, book, note, sentence), then the newest first. A result is `{source, ref, title, subtitle, snippet,
highlights, hits, link}` with the snippet, highlights and hits of the passage rule (`passages.json` `passages`).

## Staying in step

The index follows every write: triggers on the content tables queue a changed piece, which the next search of its
owner (and the server at start) indexes again; a delete, a note's or sentence's tombstone, a workspace delete and
an account delete remove the piece's rows in the same transaction, so deleted content is never found. The index is
derived: never in a personal export or restored from one (a restore queues the restored content again); the
deletion preview counts it as `searchIndex`.

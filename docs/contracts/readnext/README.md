# Read next: what to read at the right difficulty (#183)

Plan and rulings: `docs/superpowers/plans/2026-11-28-183-read-next.md`. The server counts candidate texts with its
segmenter and keeps each count; the client sends the words it knows and ranks what comes back against the
learner's target.

Owner code: `server/internal/readnext` (the count, the figures, the candidates and their caches),
`server/internal/api/handlers_readnext.go`. Web: `apps/web/src/lib/features/reader/readNext/` (`api.ts` the route and a
strict decoder, `suggest.ts` the rule, `target.ts` the setting).

| Fixture | Rule | Decoded by |
| --- | --- | --- |
| `figures.json` | `readnext/figures`: a text's tally (tokens per entry) and the figures of a tally against the known entries | Go: `readnext/contract_test.go` (`Count`, `FiguresOf`; it also holds the count to `reader/coverage.json`); web: `readNext/api.contract.test.ts` (every `figures` expect read as a candidate's figures) |
| `suggest.json` | `readnext/suggest`: the route's answer (`answer`, `bad`) and the suggestion rule (`cases`) | Go: `readnext/contract_test.go` (the `Answer` type writes `answer` member for member); web: `readNext/api.contract.test.ts` (`decodeReadNext`), `readNext/suggest.contract.test.ts` (`rankCandidates`, `shownCandidates`, a client rule) |
| `target.json` | `readnext/target`: the workspace-settings key `readNext` | web: `readNext/target.test.ts` (`readTarget`, `targetPatch`, `oneNewWordIn`) |

## Candidates

For a workspace (its language and library):

- **A library book** is one candidate: its **next chapter**. That is the chapter of its saved reading position
  (`<chapter>:<paragraph>`, `reader/README.md`), or the following chapter when the position is on that chapter's last
  paragraph; chapter 0 when nothing (valid) is saved. A book whose last chapter is read to its last paragraph is no
  candidate, and neither is a book of source `graded` (its graded reader is). A chapter is counted on its first
  **20,000 code points** (whole paragraphs, the one crossing the limit included); `sampled` says it was cut.
- **A graded reader** (`graded/`) of the language is one candidate, with the workspace's book of it (`bookId`, the
  newest book of source `graded` and that source id) or null, and `chapter`: the chapter of that book's saved position
  (clamped to its last chapter; 0 without a book or a valid position). It is counted from that chapter on (a story in
  chapters, `graded/README.md`; a short text has one) and opens there. Its names are left out of the count.
- **A course reading text** (`courses/`, a unit's `text.body`, split into paragraphs at line breaks) of every installed
  course of the language is one candidate. The client keeps only the units of the workspace's course whose `reading`
  lesson is open and not done (`next` or `unlocked` in the derived state), and none when the courses feature is off.

Keys: `book:<bookId>:<chapter>`, `graded:<textId>`, `course:<courseId>:<unitId>`.

## The count (`figures.json`)

Each paragraph is segmented on its own (a paragraph over 4,000 code points is cut after `。！？!?`, as the reader's
chunks are). A **token** is a match with an entry whose surface holds a word character and that is no function
word — the reader's coverage rule (`reader/coverage.json`); a match overlapping a listed name is left out. The
**tally** is the tokens and the token count per entry (the first candidate's entry).

The **figures** of a tally against the known entries: `tokens`, `known` (tokens of known entries),
`percent = floor(100 · known / tokens)` (null without tokens) and `newWords` (entries of the tally not known: new and
learning). The known entries are the client's: `familiarity` (`studycore/known.ts`, `frequency/known.json`) at the
workspace's reader threshold (`reader.smartThreshold`, `reader/display-settings.json`) — the "known" of the reader's
Words panel.

## The route

`POST /api/library/read-next` with `{"workspace": <id>, "known": [<entryId>, …]}` → `200`
`{"candidates": [Candidate…], "pending": n, "retryAfter": s}`.

- A **Candidate** is `{key, kind, language, title, tokens, known, percent, newWords, sampled}` and, by `kind`, exactly
  one of `book: {id, chapter, chapters, chapterTitle}`, `graded: {id, level, levelName, bookId, chapter}` (level 0-based, the
  name as the level list writes it) or `course: {id, unit, unitTitle}` (`unitTitle` a title map, `courses/README.md`).
  `title` is the book's, the graded text's or the unit text's title, in the text's language. Only counted candidates
  with tokens are listed: `percent` is never null there.
- Candidates not counted yet are `pending`: the server counts for about two seconds a request, one text at a time
  per server (a long chapter a paragraph at a time: the next request goes on where this one stopped); the client asks
  again after `retryAfter` seconds (0 when nothing is pending) while it shows the list.
- Signed in (`401 unauthorized`), no personal access token, not cached by the service worker. Body at most 2 MiB;
  `workspace` one of the caller's (`404 workspace_not_found` otherwise); `known` at most 200,000 positive integers
  (duplicates allowed); anything else `400 bad_request` / `422 invalid_request`. A workspace language the segmenter
  does not serve answers no candidates.
- **Caches** (server-private): a book chapter's tally is kept in a file beside the book's content until the
  dictionaries change (the fingerprint: the lexicon version, the language's frequency packs, the word level
  memberships, the lemma rules, the server build); graded and course texts are kept in memory. Figures are summed per
  request: a change of the known words never recounts a text.

## The suggestion rule (`suggest.json`, client)

With the target `T` (`target.json`): a candidate is **right** when `T ≤ percent ≤ min(T + 3, 100)` and it has a new
word; **hard** when `percent < T`; **easy** otherwise. **Order:** right first, then the others; within each, by
`|100 · known / tokens − T|` (the exact share), then fewer new words, then fewer tokens, then the key. **Shown** (a
limit): the right ones in order; when none is right, the first three of the order, marked as a fallback.

## The target (`target.json`)

Workspace-settings key `readNext: {target}`: a finite number rounded half up and clamped to 90–98; anything else is
95. Written by merge patch `{readNext: {target}}`. The one-line reasoning shows "about one new word in
`round(100 / (100 − T))`".

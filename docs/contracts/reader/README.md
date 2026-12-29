# Reader display (issues #78, #68)

Rules every client implements identically. Fixtures: `{"version":1,"rule":"reader/<name>",...}`.
Reader only: entry pages, flashcards and study cards always show readings (Russian: the word with its stress marks,
"Stress" below).

## Settings (`display-settings.json`)

Workspace settings key `reader` (`PUT /api/workspaces/{id}` merges `settings` by RFC 7396; partial
updates are fine):

```json
{ "reader": { "version": 1, "bookRuby": true, "readings": "never", "smartThreshold": 52,
              "rubyScale": 0.55, "font": "default", "highlightWords": false, "saveSentences": false } }
```

Parsing is per field; an invalid or missing field takes its default: `bookRuby` boolean (default: the
client's old local furigana pref, else true), `readings` `never|always|smart` (default `never`; `always` in a
language whose reading is written in the word, Russian stress: plan ruling 8.4, #719; a case's optional `language`),
`smartThreshold` a number rounded and clamped to 10..100 (default 52, `KNOWN_THRESHOLD`: the score of a Mature word, 21 days of stability), `rubyScale` snapped to the nearest
of 0.45, 0.55, 0.65, 0.75 (default 0.55), `font` `default|sans|serif|kai` (default `default`), `highlightWords` boolean (default `false`), `saveSentences` boolean (default `false`, the automatic mode of
"Saved sentences" below). A client
writing the object keeps every key it does not know. `default` means the app-wide hanzi font (the `appearance` row's
`hanziFont`, docs/contracts/themes/README.md); `sans`, `serif` and `kai` override it in the reader. Each face is an
installed font pack's (docs/contracts/fonts/README.md, "Choosing a face") or else the platform's system fonts. In a
Russian book (#713) `default` is the Cyrillic sans of Russian study text, `sans` the same, and `serif` and `kai` the
Cyrillic serif (docs/contracts/fonts/README.md, "Cyrillic faces"); the fixture's `fontStacks.langs` holds `ru`.

## Generated readings

`POST /api/segment {lang, text, readings: true}` (signed in) adds `reading: {type, value}` to each match:
the first candidate's reading (Japanese form match: the entry's first reading; reading match: the matched
one), with the caller's own edited readings applied. Without the flag the response is unchanged. Every match may
carry `stem` (only when the first entry matched the stem of a compound lemma, see `docs/contracts/lemma/`); the
lemma of a Japanese match folds kana te-form auxiliaries (食べてしまった → 食べる) and contractions. `value`
is the display form (`nǐ hǎo`, `たべる`). This `reading` object is unrelated to the boolean
`entries[].reading` ("matched by a kana reading").

- zh: the reading is shown over the whole match (matches containing a Han character).
- ja (`furigana-align.json`): `alignFurigana(surface, stem ?? lemma, reading)` — `stem` is the match's optional
  compound stem (勉強 for 勉強しています, lemma 勉強する; `docs/contracts/lemma/`), so べんきょう sits over 勉強 — splits the lemma into kanji runs
  and kana runs, matches the kana-folded reading against that pattern and applies each kanji run's reading
  to the kanji at the start of the surface (inflection only changes the trailing kana). Katakana is folded
  to hiragana; the long-vowel mark `ー` is literal; `々` and `〆` belong to kanji runs. Null (no furigana)
  when the lemma ends in 来る/來る and the surface is inflected, the reading is not kana, the surface or lemma has no kanji, a kanji lies outside the prefix both
  share, or the reading splits in more than one way: no reading rather than a wrong one.
- A match overlapping a book ruby run that is shown gets no generated reading (book ruby wins).

## Smart rule (`smart-readings.json`)

- A word's score is `cardScore(stability)` of its vocab cards (`decks/` rule: `round(100*log2(1+s)/log2(366))`);
  per entry the best card; no reviewed vocab card means no score. Only vocab cards count.
- `smart`: a match is known iff its first candidate entry (the one whose reading is shown) has a score >=
  `smartThreshold`. A mastered homograph further down the candidates never hides a reading.
  A known match keeps its reading in the document but concealed (invisible, not removed).
- A book ruby run is concealed iff it has kanji, every kanji lies inside known matches and the known matches'
  readings (kana-folded, in order) spell the run's ruby exactly; characters outside
  every match are never known.
- `never`: no generated readings; book ruby follows `bookRuby`. `always`: nothing is concealed.
  `bookRuby: false` hides book ruby in every mode.
- Piece offsets are code points of the displayed paragraph text.

## Word states and the manual mark (`word-states.json`)

`Familiarity = new | learning | known` per entry; a match takes the state of its **first candidate** (the
entry whose reading is shown), never of a homograph further down. The shared predicate lives in
`apps/web/src/lib/studycore/known.ts` (`frequency/` uses it for starter decks):

1. **known**: the entry has a live manual mark, or its best reviewed live vocab card has
   `cardScore(stability) >= threshold`;
2. **learning**: otherwise, the entry has a live vocab card (reviewed or not);
3. **new**: otherwise.

A **function word** (a match with `function: true`, `segment/README.md`: a particle, the copula) has no state: it is
never new or learning, whatever its entry's cards. Only vocab cards enter the scores and the carded set (a writing or reverse card alone leaves a word new).
The reader passes its `smartThreshold` (a word is coloured known exactly when smart mode hides its reading);
every other caller passes 52 (`KNOWN_THRESHOLD`, the score of a Mature word). The mark wins over every card and threshold. Level lists never make a word
known or learning.

The mark is the keyed row `known:<entryId>` (`keyed/`), workspace-scoped (the book's workspace),
data `{version: 1, entryId, createdAt}`. Valid only when the key is `known:` + a canonical positive decimal
(no sign, no leading zero) equal to `data.entryId` (a JSON integer) and `version` is 1; `createdAt` is
informational; anything else is ignored. Unmarking tombstones the row; marking again revives it under the
same key. The mark creates no card. Backup: `backup/README.md`.

**Declarations (#74).** A mark may carry `batch` (a non-empty string, a ULID), `source` (`range` or
`placement`) and `scope` (a label, at most 120 code points; empty when absent). A mark with a valid `batch` and
`source` belongs to that declaration; anything else is a mark made by hand. A declaration ("I already know
everything up to HSK 3", an accepted placement result) writes marks only for entries without a live mark, so a
mark made by hand keeps its origin, all with the one `batch`. Undo tombstones exactly the live marks that still
carry the batch; marking an entry by hand afterwards replaces the row without the batch, which takes it out of
the declaration. A declared mark is known for the reader, coverage, smart readings, stats and starter decks
exactly like any mark; it is not mastery: no card, no review, no map colour changes. Fixture: `word-states.json`
`batchCases`.

Setting `reader.highlightWords` (boolean, default `false`) draws **new** words with a thin solid underline and
**learning** words with a thin dotted one (no tint: the line style alone carries the state); known words are plain. Inside a user
highlight no state is drawn. The text and its offsets are unchanged.

## Coverage (`coverage.json`)

- **Token**: a match whose surface holds at least one word character: Han, `々`, `〆` (zh); also hiragana
  and katakana, but not the lone `ー` (ja); in any other language (German) a letter of any script. Punctuation,
  digits (ASCII or full width) and symbols never form tokens, nor does Latin in zh and ja; Han numerals do.
- A **function word** (`function: true`, `segment/README.md`) is not a token, and its characters are covered, so
  not unmatched either.
- **Type**: the first candidate's entry id (inflected forms share their lemma's entry).
- **Unmatched**: maximal runs of word characters outside every match, counted ("3 passages are not in the
  dictionary") but never in the percentage.
- **Coverage** = `floor(100 * known tokens / tokens)`; `null` without tokens. A book's coverage sums the
  token counts of its chapters (never a mean of chapter percentages).
- **Unknown list**: types not known, by token count descending, then first occurrence (chapter,
  paragraph, start).

Offsets are code points of the displayed paragraph text, as for readings.

## Saved sentences (`saved-sentences.json`, #279)

The book sentence a **studied** word is met in becomes an own sentence of the entry and a `sentence` (Word Salad)
card of the word. A word is studied when the workspace has a live `vocab` card of the entry. No limit per word.

- **The sentence** is `bookSentence(paragraph, start, end)` of the popup's result (the sentence rule the add-to-deck
  path uses; empty when nothing but the word is there). Character results never save one.
- **Normalised text** (`normalize`, `whitespace`): every run of the listed whitespace characters becomes one space and
  the ends are trimmed; nothing else is folded (punctuation, width, case). Clients post the normalised text.
- **The same sentence** (`same`): the first sentence of the entry the learner sees (`GET /api/entries/{id}`:
  their own, AI examples included, then pack sentences) whose normalised text is equal. The server applies the same
  rule: `POST /api/entries/{id}/sentences` answers **200 with the existing sentence** when there is one, else stores
  the text (201).
- **The plan** (`plan`), from the entry's sentences and the workspace's cards: `none` (a character, no sentence, or
  the word has no vocab card); `already` + `sentenceId` (that sentence has a live `sentence` card of the word, or the
  word skips `sentence` cards and the sentence is on the entry); `card` + `sentenceId` (on the entry, no card yet);
  `save` + `text` (post it, then add the card). `card` names what the card takes from the word's **canonical vocab
  card** (the oldest `createdAt`, then the smaller id): its `deckIds` and, when it has one, its `written` snapshot;
  `card: null` means the word's vocab row lists `sentence` in `skipKinds`: the sentence is saved, no card is added.
- **What is stored:** the own sentence row (text only; `sentences.jsonl` in a backup) and a card row
  `{kind: "sentence", entryId, sentenceId, written?, deckIds}` (`cards/`, `cardKey` `sentence:<entryId>:<sentenceId>`,
  so one card per word and sentence). It is an ordinary unreviewed card: it counts as a new card under the deck's
  daily new-card limit.
- **The automatic mode** (`auto`): on when `reader.saveSentences` is `true` (anything else is off); it runs the plan
  for a result only when it is the root popup's first result (the look-up the history records) with its paragraph
  known, not a character, and the word had a vocab card when the popup opened. A word added in the same popup is not
  saved twice. It never runs in the browser add-on (`addon/README.md`: a page sentence leaves only on the learner's
  action).
- **Removal** (`remove`): `DELETE /api/entries/{id}/sentences/{sentenceId}` deletes any own sentence (a tombstone);
  `?reason=` is for AI examples only (400 on another own sentence); pack sentences and other users' are 404. A
  client then tombstones the `read` cards of that sentence and the `sentence` cards pinned to it (every row with that
  `cardKey`) in each workspace of the entry's language; their reviews stay in the log. The word's first `sentence`
  card rotates (`cards/README.md`, "Word salad") and stays: the sentence just leaves its rotation. A removed sentence is not remembered: meeting it again saves it
  again.

## Real-app check (#68, 2026-11-16, API only)

Built server (scratch copy, `cedict` + `hsk-words` + `jmdict` seeded), two users, a zh workspace, a
30 082-code-point text of CC-CEDICT headwords (100 paragraphs, 8 chunks of at most 4 000 code points):
`known:` rows for 3 entries pushed through `POST /api/sync/push`, one tombstoned: the pull shows 2 live
marks; the second user sees none and gets 404 pushing or PUTting into the first user's workspace; the
export lists the 2 live marks in `rows/` and their entries in `refs/entries.json` (the tombstoned
mark is not exported); a restore on the same server brings back exactly the 2 marks. The real matches
gave 12 617 tokens and 5 245 types; tally, coverage and list took 13 ms in vitest. Timings of the
segment route on the shared, loaded build machine are in the plan's execution record.

## Android notes

Read and write the same `reader` object per workspace (with `highlightWords`); use `POST /api/segment` with `readings: true` for the
generated readings; apply the rule above with the same score. Conceal a known reading without removing it
(keep it available to the accessibility layer) and let the user reveal it. Word states and coverage: the
same `known:` row and parse rule, the same predicate with the reader's threshold, the same token rule and
floor, first candidate only.

## Popup snapshot (`popup-written.json`)

A card added from the lookup popup snapshots `written = displayForm(result) || result.term`: the display form
rule of `frequency/display-form.json` over the result's `forms`, `readings` (with `flags`) and `senses`
(`tags`), without a list form — の for 1469800 (not the search-only 乃), こと for the usually-kana 事, and the
entry's display form, not the text's spelling, for a form match (解る in a text snapshots 分かる). The popup's
headword is the server's `term`: the matched written form unless it is search-only, else the display form.

## Sentence sources (`sentence-sources.json`, #280)

An own sentence saved from the reader (the add-to-deck path and Save this sentence, #279) keeps where it was read.
Grammar lessons and conversations save no source.

- **The source:** `{kind: "book", bookId, title, chapter, paragraph, start, end}`: the library book (`null` once it is
  deleted), the book's title when saved (the server copies it), the chapter and paragraph (zero-based) and the word's
  code-point range `[start, end)` of the paragraph's displayed text, as highlights and lookup offsets address it.
  Own sentences only; pack sentences never carry one. It is private like the sentence.
- **The request** (`check`): `POST /api/entries/{id}/sentences` with `source: {bookId, chapter, paragraph, start,
  end, time?}`. Valid when the book is one of the caller's, of the entry's language, `0 ≤ chapter < chapterCount`,
  `0 ≤ paragraph ≤ 100000` and `0 ≤ start < end ≤ 100000` (`limits`); anything else is 422 and stores nothing
  (another user's book is the same 422 as a missing one).
- **The same text** (`merge`): the 200 answer of #279. An own sentence without a source takes the request's; one with
  a source keeps it; a pack sentence gets none. A change moves `updatedAt` (the pull ships it). Clients that find the
  same own sentence without a source on the entry post again with the source, so the server adopts it.
- **A deleted book** (`detach`): a book delete or a workspace delete sets `bookId` to `null` in the same transaction
  and moves `updatedAt`; kind, title and place stay. Other users' sentences are never touched. A save or an adopted
  source whose book is deleted between the server's check and its write is stored the same way, without the book, and
  a backup writes `bookId` only for a book it holds.
- **The link** (`link`): `/reader/book/{bookId}/{chapter}?at={paragraph}:{start}-{end}`; none without a book or for
  another kind. **`at`** (`at`): `^\d+:\d+-\d+$` with `start < end ≤ 100000` and `paragraph ≤ 100000`, else ignored.
  The reader scrolls to the paragraph instead of the saved position, marks the word and saves the position from
  there.
- **The label** (`label`): "From *title*, chapter n" with n one-based; an empty (blank) title reads as an untitled
  book; without a book the text has no link.
- **A line of a video** (#470): a sentence saved on the video page also sends `time`, the line's start on the video in
  milliseconds (`0 ≤ time ≤ maxTime`, the longest video); only a video text (a book with `video`) takes one, anything
  else is the same 422. It is stored, pulled and backed up with the source (`"time"` absent when there is none) and
  the label says "From *title*, 10:05" (`m:ss`, or `h:mm:ss` from an hour) instead of the chapter.
- **The link to the video** (#554, contract 170, `link`, `videoAt`): a source with a `time` links to the video page at
  its line, `/reader/video/{bookId}?at={chapter}:{paragraph}`, on the word's page and on a card's answer alike (the
  video opens nowhere else); without a book, no link. **`at`** there (`videoAt`): `^\d+:\d+$` with
  `paragraph ≤ 100000`, else ignored. The video file is never stored, so the page asks for it again as on reopening
  (the length check, the same text), then opens paused at that line (or the last line before it) instead of the saved
  position, and saves the position from there. A source of a video text without a time (saved in the reader) keeps
  the reader link.

## Read aloud (`read-aloud.json`, #232)

The reader speaks the text with a voice source (today the device voice: the Android shell's QinqinSpeech, else the
page's speech synthesis; AI voices, #301, are another source behind the same interface) and highlights the sentence
being spoken. What every client computes alike:

- **Utterances** of a paragraph: its displayed text (the script variant applied, ruby left out; the offsets are the
  code points `rangeForSpan` draws) cut by the sentence rule of saved sentences (`sentence.ts` `sentenceEnds`: full
  stops with the closing marks after them, never inside an open quotation, line breaks). White space is trimmed off
  both ends; a piece without a letter or digit (`＊＊＊`, `……`) is dropped; a sentence longer than `maxUtterance`
  (300) code points is cut after the last pause mark (`、，,；;：:` or white space) in its first 300, else at 300, and
  the rest is cut the same way.
- **The range**: from a place `{p, offset}` to a place or the chapter's end. Without a selection the start is the
  first paragraph in view (the reading position), offset 0, to the chapter's end; reading then goes on into the next
  chapter, from its first paragraph. With a selection in the chapter text it is the selection (across paragraphs),
  each utterance clipped to it, trimmed again, dropped when nothing speakable is left; reading ends there.
- **Shadowing**: after each utterance the learner's turn lasts `clamp(round(1.5 × spoken), 1000, 60000)` ms, `spoken`
  the measured time the voice took for it (owner, 2026-11-27: 1.5× the length of the sentence).
- **The setting** `readAloud` (workspace settings): `{rate, shadowing}`, member by member: `rate` snaps to the nearest
  of `0.6, 0.75, 0.9, 1, 1.25` (a tie to the slower; anything but a finite number is `0.9`), `shadowing` a boolean
  (default `false`). Written one member at a time by merge patch; unknown members are kept.

Not shared (client behaviour, see `docs/superpowers/plans/2026-11-30-232-read-aloud.md`): pause stops the voice and
resume speaks the sentence again from its start; the page being hidden pauses; the screen is kept on while reading;
the keys `reader.aloud` (P), `reader.aloud.stop` (S), `reader.aloud.previous` (`,`) and `reader.aloud.next` (`.`) are
in the shortcut registry (`shortcuts/`).

## Vertical text (`vertical.json`, #150)

Japanese books can be shown in vertical text (縦書き): one column scrolling sideways, lines right to left, the same
markup (`p[data-p]`, `[data-r]`, `[data-o]`, `<ruby>`), so offsets, highlights, bookmarks and positions are the same
in both directions. Plan: `docs/superpowers/plans/2026-12-01-150-vertical.md`.

- **Declared** (`declared`, Go `library/epub/vertical_test.go`): an epub declares vertical when its spine has
  `page-progression-direction="rtl"`, or a spine document sets `writing-mode: vertical-rl` (also `-epub-` and
  `-webkit-` prefixed, `!important` allowed) on its root: the `style` attribute of `<html>` or `<body>`, or a rule
  whose selector list holds `html`, `body` or `:root` (also inside `@media`/`@supports`) in a `<style>` of its head or
  a stylesheet it links. Class rules, paragraph styles, comments and `vertical-lr` do not count. A declaring book
  stores `"vertical": true` on **every** chapter; `GET /api/library/books/{id}/chapters/{n}` carries it, and it is
  left out (false) for every other book (`library/README.md`).
- **Mode** (`mode`, web `vertical.ts` `writingModeOf`): a book whose language's primary subtag is not `ja` is
  horizontal, always. Otherwise the stored per-book choice wins, else the declaration (`vertical` when declared,
  else `horizontal`).
- **The choice** (`settings`): the `reader` object's `writingModes`, `{ "<bookId>": "horizontal" | "vertical" }`.
  Keys are positive decimal integers without a leading zero, values one of the two words; anything else is dropped
  when read. Written as a merge patch of one key (other books' choices stay); at most `maxEntries` (500) are kept:
  a write that would exceed it removes the smallest ids (patched to `null`). Book ids are never reused, so an entry
  left by a deleted book does nothing.
- **Upright digits** (`upright`, 縦中横): a maximal run of ASCII letters and digits that is 1 or 2 ASCII digits, and
  is not joined to another digit run by one of `.` `,` `:` `/`, is set upright (`text-combine-upright: all`) as its
  own piece (`<span data-o class="tcy">`), the offsets in code points of the paragraph. Longer numbers and Latin
  words run sideways; full-width digits are upright glyphs.

Not shared (client behaviour): the column's height, the wheel and keys that scroll it, where popups and the phone
sheet go (as in horizontal text: against the word's rectangle), the Display panel's "Writing direction".

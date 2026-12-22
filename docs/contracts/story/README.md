# Story contract: a story from the due words

The learner's AI provider writes a short graded story around the words they review next, and the story becomes a
text of their library. Server: `server/internal/api/handlers_story.go`, the checks in `server/internal/story`, the
prompt in `server/internal/ai/story.go`. Web: `apps/web/src/lib/features/reader/story/`. Fixture: `story.json`
(Go: `story/contract_test.go` runs `limits` and `uses`; web: `lib/features/reader/story/pick.test.ts` runs `limits`
and `pick`). Fixtures win over code.

## The words (client)

The client picks the words, because the schedules live on the device (`docs/contracts/scheduler/`):

- every card of the workspace in an existing deck (the general deck included) with a written form (the card's
  snapshot, trimmed; a card without one is left out, not fetched), a schedule (reviewed at least once) and no
  suspension (`docs/contracts/study/suspend.json`), and a written form of at most `maxWordRunes` code points;
- one entry a written form; its due is the soonest due of its cards, its reading the pinned reading of its
  soonest card that has one, left out when it is longer than `maxWordRunes` code points;
- soonest due first (due now, then the next to come), ties by written form in code-point order, at most `maxWords`.

So "due words" means the words of the cards the learner reviews next, whether due now or later today or this week.
The learner may untick words; fewer than `minWords` writes nothing.

- Ruling: never-reviewed cards are left out — a new word is not one the learner is "about to review", and the story
  is a review aid — cost: a learner with no reviews yet gets no story.

## The route

`POST /api/reader/story {workspaceId, level, words: [{written, reading?}], topic?, explanationLanguage?}` (signed in;
gated by `uploadTexts`, `group-permissions/keys.json`, because it adds a text to the library; AI task `story`, the
key chosen as for every AI call, `ai-server/`).

- `level` is one of `beginner`, `elementary`, `intermediate`, `advanced` (400 otherwise).
- `words`: each written form and reading on one line (runs of white space become one space), at most
  `maxWordRunes` code points each (400); empty ones and repeats of a written form are dropped; then fewer than
  `minWords` is 422 `empty` and more than `maxWords` 413 `too_long`.
- `topic`: optional, at most `maxTopicRunes` code points (400); the story follows it when it is suitable.
- `explanationLanguage`: the language of the title's translation, as for comprehension (English when left out).
- The story is written in the workspace's language; 404 `workspace_not_found` for a workspace that is not the
  caller's. A learner without room in their storage quota for the longest story the checks allow is refused before the
  provider call (413 `quota_exceeded`); a story the provider wrote is always kept.

The answer is `201 {book, used, missed, provider, model}`: `book` is the new library book (source `story`, a random
source id, one chapter titled as the book, a paragraph per story paragraph, `author` the title's translation,
`attribution` the words sent joined by `·`), `used` and `missed` the words sent that the story uses and leaves out
(see below), in the order sent. AI errors are those of every AI route (`ai-server/`, `auth/errors.json`); a reply the
checks refuse is 422 `bad_reply`, and nothing is stored.

## The checks (server)

- Paragraphs: each on one line (control characters and runs of white space become one space, trimmed), empty ones
  dropped, at most `maxParagraphs`; a paragraph that would take the story past `maxTextRunes` code points is dropped
  with every one after it (a first paragraph that long is cut). No paragraph left is a bad reply.
- Title: on one line, at most `maxTitleRunes`; none is the first 20 code points of the first paragraph. The title's
  translation: on one line, at most `maxTitleTranslationRunes`.
- Uses (`uses` cases): a word is used when the story (its paragraphs joined by line breaks) contains it, case
  ignored; or when the model's `used` list names the word as sent (case ignored, a reading in parentheses after it left out) with a form the story contains, case ignored,
  when the word does not end in a Han character (a Chinese word or a kanji noun does not inflect), the form has
  at least two characters and starts with the word's stem: its first half, at least one character and at most all
  but the last (食べた for 食べる, 行った for 行く, comió for comer; never 学生 for 学校 or 食事 for 食べる). A story that uses fewer than half of the words
  is a bad reply.
- Russian (a language whose reading is written in the word, #728): the model's stress marks are dropped from the
  paragraphs and the title before every other check, so the Reader draws stress from the dictionaries as in any
  Russian text (the words sent keep their stressed reading in parentheses: it tells the model which homograph is
  meant). Uses compares text, words and forms as the language folds them (`lang.FoldPlain`: no stress marks, ё as е);
  the case's optional `language` says which.
- Ruling: the model's own list counts only with a form that is in the story — a model may claim a word it did not
  use — cost: an inflected form starting differently (an irregular verb in some languages) counts as missed.

# Comprehension questions (#235)

"Check my understanding" at the end of a chapter: two to five questions about the chapter (the AI is asked for five; one that fails the checks below is dropped), written by the learner's
own AI provider with their own key (the journal's AI service, [Journal and AI](../../wiki/Journal-and-AI.md)), and a short
answer judged by it. Fixture: `comprehension.json` (limits, kinds, levels, an answer of each route).

## Routes

Both: a signed-in user (anonymous 401), no access token, maintenance class `write` (the AI call writes its usage
row), the per-user AI limits of every AI call (`rate_limited`, `in_flight`), and the AI errors of `../auth/errors.json`
(`no_key` 409 and the like). Nothing happens without a key: the client shows the section only when the AI status says
`available`.

| Route | Body | Answer |
|---|---|---|
| `POST /api/reader/comprehension` | `{language, level, text, explanationLanguage?}` | `{provider, model, questions}` |
| `POST /api/reader/comprehension/judge` | `{language, text, question, expected, quote, answer, explanationLanguage?}` | `{correct, explanation, quote}` |

- `language` is a language code; `level` one of `levels` (400 otherwise). `text` is the passage, trimmed: empty is
  422 `empty`, more than `passageRunes` code points 413 `too_long`. The web sends the chapter's text, a paragraph a
  line, cut at `passageRunes`.
- `explanationLanguage` (optional, contract 182) is the language of every `translation` and of the verdict's
  `explanation`: one of the journal's `explanationLanguages` (`../journal/entries.json`); missing or `""` is `en`, an
  unlisted one 400. The web sends the workspace's journal explanation language (Settings → AI → journal settings).
- **Only the passage is sent** to the provider, with the level, the language and the explanation language: no study
  data, no name.
- **Questions** (`kinds`): in the passage's language, with `translation` in the explanation language. A `choice` question has
  `minOptions`–`maxOptions` distinct options and `correct`, the right one's index; it is graded on the device. A
  `short` question has `options` `[]`, `correct` `null` and `answer`, a model answer the client sends back as
  `expected`. `quote` is the passage's words that answer it, or `""` when the model's quote is not in the passage.
  The server drops a malformed question and keeps at most `maxQuestions`; fewer than `minQuestions` is 422
  `bad_reply`.
- **The verdict** judges understanding, not language: `correct`, a short and kind `explanation` in the explanation language (at most
  `explanationRunes`; empty is `bad_reply`) and `quote` (the passage's, or `""`). An empty answer is 422 `empty`, a
  longer one than `answerRunes` 413 `too_long`.
- Nothing is stored but the AI calls' usage rows (`comprehension`, `comprehension-judge`).

Not yet: results as reading activity, wrong answers in the mistake notebook (#227), saving questions with a book, and
pre-written questions for graded texts and course readings that work without a key.

# Explain this sentence

In the Reader, a learner asks how one sentence is built: its translation, its words one by one (reading, meaning in
this sentence, role) and the grammar points it uses, each linked to the installed grammar lesson that teaches it when
one does. The learner's own AI provider and key write it (or the server's key, #342; the journal's AI service,
[Journal and AI](../../wiki/Journal-and-AI.md)), and the server saves the answer, so asking about the same sentence
again costs nothing. No fixture: the shapes are the generated API types (`POST /api/reader/explain`).

## Route

A signed-in user (anonymous 401), no access token, maintenance class `write` (the AI call writes its usage row and
the saved answer), the per-user AI limits of every AI call (`rate_limited`, `in_flight`) and the AI errors of
`../auth/errors.json` (`no_key` 409 and the like). The client shows the action only when the AI status says
`available` and the AI features are on.

| Route | Body | Answer |
|---|---|---|
| `POST /api/reader/explain` | `{language, sentence, explanationLanguage?, again?}` | `{translation, words, grammar, provider, model, createdAt, saved}` |

- `language` is the sentence's language code (400 otherwise). `sentence` is the sentence, its white space folded to
  single spaces and trimmed: empty is 422 `empty`, more than 400 code points 413 `too_long`. The web sends the
  sentence around the word or the selection as a saved example sentence is cut (`lib/features/reader/sentence.ts`:
  at most 200 code points, a window around the word in a longer one).
- `explanationLanguage` is the language of the translation, the meanings, roles and notes: one of the journal's
  `explanationLanguages` (`../journal/entries.json`); missing or `""` is `en`, an unlisted one 400. The web sends the
  workspace's journal explanation language.
- **Saved answers.** One answer is kept per user, language, explanation language (`""` counts as `en`) and sentence.
  When one is kept the route answers it with `saved: true` and calls no provider (also after the key was removed or the AI switched off: it is the learner's own); `again: true` asks the provider
  anew and replaces it (`saved: false`). `createdAt` (RFC 3339, UTC) is when it was written. A user keeps at most
  10,000: saving one more drops the oldest (by `createdAt`). They belong to the account, not a workspace: deleting a
  workspace keeps them, deleting the account deletes them. A personal export carries them (`explanations` family,
  `backup/README.md`); a restore leaves this server's as they are.
- **Only the sentence is sent** to the provider, with its language, the explanation language and the titles of the
  installed grammar lessons the model may link to: no study data, no name. The lessons are one pack of each family of
  the language (the one explained in the explanation language, else the pack itself), those whose form the sentence
  holds first, at most 200.
- **Checks.** An answer needs a translation and at least one word, else it is `bad_reply` (422) and nothing is kept. A
  word whose `text` is not the sentence's own is dropped (at most 80 words). At most six grammar points, each with a
  `point` name (required) and a `note`; `pack`, `lesson` and `title` name the listed lesson the model linked, or are `""` when it
  linked none or one that was not listed. When a saved answer is read, a link to a lesson no longer installed reads
  `""` too. The web opens a link at `/grammar/{pack}/{lesson}`.

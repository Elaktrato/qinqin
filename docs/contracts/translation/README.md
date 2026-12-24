# Translation exercises (`/api/translation/*`, the drill `translation`)

Issue #307 (plan and rulings: `docs/superpowers/plans/2026-12-01-307-translation.md`). The learner gets a sentence in
English or in their explanation language, types its translation into the studied language, and one AI call with
**their own key** (Settings → AI, the journal's limiter and one call in flight) reviews the answer: corrections in the
journal's annotation shape (`journal/README.md`, "Annotation"), a short summary and one to three model translations.
Follow-up questions work as in #298 (`journal/README.md`, "Follow-up questions", source `exercise`). Every exercise is
a `drill.translation` answer (`drills/README.md`): activity, EXP, the streak, goals and, with a mistake, the mistake
notebook (`notebook/README.md`) follow from the drills framework.

Owner code: Go `server/internal/journal/exercise.go` (store, prompts, backup), `server/internal/ai/translation.go`
(the two AI calls), `server/internal/api/handlers_translation.go`; web `apps/web/src/lib/features/practice/translation/`.

| File | Rule | Decoded by |
| --- | --- | --- |
| `translation.json` | `constants`, `limits`, `keys`, `answers`, `translations`, `drafts` | Go: `server/internal/journal/translation_contract_test.go` |
| `translation.json` | `constants`, `limits`, `keys`, `grade`, `event`, `candidates`, `reads` | web: `apps/web/src/lib/features/practice/translation/exercise.contract.test.ts` |

## Prompts and their keys (`keys`)

A prompt's **key** is the drill item: whitespace-free, at most 200 code points (`drills/README.md`).

| Source | Key | Text (`language`) | Original | Credit |
| --- | --- | --- | --- | --- |
| `tatoeba` | `tatoeba:<Tatoeba sentence id>` (1–12 digits, no leading zero) | the English translation (`en`) | the Tatoeba sentence | `credit {id, owner, translationId, translationOwner}`: shown as "Tatoeba · owner" linked to the sentence's page, for the prompt and for the original (CC BY 2.0 FR) |
| `course` | `course:<pack id>:<unit id>:<line>` (line from 1) | the line of the unit text's English translation (`en`) | the same line of the text | `course {id, unit, title}` (the project's courses, CC BY-SA 4.0) |
| `ai` | `ai:d<16 lower-case hex>` | a sentence in the journal's explanation language | none | `ai {provider, model, level}`: shown as AI-written |

- **Tatoeba**: sentences of the bundled packs (`credit_id > 0`) filed under a word of the workspace's live cards, in the
  workspace language, with a translation and at most 40 code points, one per Tatoeba id; a random choice. Of the
  rows of one id (filed under several words, or given by two packs, #373), one is taken whole: the one naming its owner
  and its translation's id first, so the English text always comes with its own translator. An id-only credit
  (`ja-sentences-openjlpt`) shows "Tatoeba #<id>".
- **Course**: the unit texts of the language's live courses whose English translation has as many lines as the body,
  line by line, for the units the workspace has a `course` event of (`courses/README.md`, a lesson started or
  finished or a unit test); in course order.
- **AI**: `POST /api/translation/prompts/ai {level}` (one of the journal conversation's levels) makes one AI call that
  writes five sentences in the explanation language at the level, using up to 40 recently studied words (only the
  words, the level and the languages are sent). They replace the workspace's earlier **drafts**; an exercise of a
  draft removes it.

A key **resolves** to its prompt from its source (with the original), else from the workspace's latest exercise of the
key (a pack uninstalled, a draft used): a learner can always practise a prompt again. Neither: 404 `not_found`.

## Routes

Signed-in users, `?workspace=<id>` of the caller (missing or not an integer 400 `bad_request`, unknown or foreign 404
`workspace_not_found`), never an access token, never cached by the service worker.

| Route | Answer |
| --- | --- |
| `GET /api/translation/prompts?source=tatoeba\|course` | `{prompts: [Prompt]}`: at most `promptCandidates` prompts the workspace has no exercise of; another source is 400 |
| `GET /api/translation/prompts/ai` | `{drafts: [Draft]}` |
| `POST /api/translation/prompts/ai` `{level}` | one AI call; `{drafts}` after the generation. No sentence left after cleaning (`drafts`) is 422 `bad_reply` |
| `GET /api/translation/exercises` | `[Exercise]`, newest first |
| `GET /api/translation/exercises/{id}` | `Exercise`; 404 `not_found` |
| `POST /api/translation/exercises` `{id, promptKey, answer, hideRomanisation?}` | one AI call; the stored `Exercise` (below) |
| `DELETE /api/translation/exercises/{id}` | 204, with its follow-ups; 404 `not_found` |
| `GET …/exercises/{id}/followups`, `POST …/followups/ask`, `PUT …/followups/marks` | #298's routes, source `exercise` |

`Prompt`: `{key, source, text, language, credit?, course?, ai?}` (never the original). `Draft`: `{id, key, text,
language, level, provider, model, createdAt}`.

### An exercise (`POST /api/translation/exercises`)

- `id` is a ULID made by the client: it is also the id of the exercise's drill event. A stored `id` is answered as
  stored, without a call (a retry after a lost answer).
- `promptKey` must be a key (`keys`, else 400); a key that does not resolve is 404 `not_found`.
- `answer` (`answers`): trimmed; white space only is 422 `empty`, over `answerRunes` 413 `too_long`, a line break or a
  control character 400 `bad_request`.
- What is sent: the studied language, the prompt and its language, the original (as one accepted translation among
  others), the answer, the journal's explanation language and guidance, and whether the learner hides romanisation.
  Nothing else.
- The reply: annotations are resolved against the answer as a journal review's (`ResolveAnnotations`: ids `a1`…, the
  quote must be in the answer, `kind` closed); the summary is plain text cut to `summaryRunes`; the translations are
  cleaned (`translations`: one line, at most `translationRunes`, mostly in the studied language's script, no
  duplicates, at most `translations`; in a language whose reading is written in the word, Russian, the model's stress
  marks are dropped, as from a correction: the client draws stress from the dictionaries, #728). None left is 422 `bad_reply` and nothing is stored. The AI errors are the
  journal's (`no_key`, `rate_limited`, `in_flight`, `key_rejected`, …).
- The exercise is stored while the call holds the user's AI slot. Past `maxExercises` in the workspace the oldest
  exercise goes, with its follow-ups.

`Exercise`: `{id, promptKey, prompt: {source, text, language, original?, credit?, course?, ai?}, answer, annotations,
summary, translations, model, provider, createdAt}`. Render every model string and every prompt as text.

## The drill `translation`

- **Event** (`event`): when the client has an exercise's answer it records `{id: <exercise id>, type:
  "drill.translation", payload: {item: <promptKey>, mode: "exercise", grade, exercise: <exercise id>}}` through the
  session's outbox. A second recording (a reload while waiting) is a duplicate the server drops.
- **Grade** (`grade`): 1 (Again) when an annotation is a `mistake` (an unknown kind reads as a mistake), else 3
  (Good). A grade 1 puts the item `drill.translation:<key>` into the mistake notebook.
- **Candidates** (`candidates`): the prompt keys of the workspace's exercises with a mistake, by the first such
  exercise (`createdAt`, then id), once each; a key that is no prompt key is none.
- **The drill's own question** (mode `recall`): the prompt; the learner types or thinks the translation, shows the
  stored model translations (and the original) and grades it: "I had it" (3) or "Not yet" (1). No AI call; "Ask the
  AI" opens a new exercise of the prompt.
- The drill applies to `zh` and `ja` workspaces.

## Reading an exercise (`reads`)

A client reads an exercise leniently: not an object, or without a string `id` or `promptKey`, is none. The prompt's
`source` is the key's; a `text` or `language` that is no string reads as `""`; `original` is kept only as a string;
`credit`, `course` and `ai` only as objects of the right members (else absent). Annotations that are not a list read
as none; one without a string `quote` is dropped; missing strings read as `""`; an unknown `kind` is a mistake.
Translations that are no strings are dropped; `summary`, `model` and `provider` read as `""` when not strings.

## Stored data

Migration 067: `translation_exercises` and `translation_prompt_drafts`, scoped to one workspace of one user, not in
the paged pull; `journal_followups` accepts the source `exercise`. Deleted with the workspace and the account (the
deletion preview counts `translationExercises`). A personal backup carries the exercises as `journal:exercise:<id>`
and their follow-ups as `journal:followups:exercise:<id>` (`backup/README.md`); a restore keeps an exercise only when
it keeps the live rules (its id, key and source, the prompt's members, the answer, the annotations as a review stores
them, 1 to 3 translations within their caps) and its id is new. Drafts are never backed up.

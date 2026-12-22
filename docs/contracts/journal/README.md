# Journal documents (`/api/journal/*`)

Issues #103, #185, #199 and #298. The journal is a core feature with a per-user switch (`features/`). Its documents are
typed storage of the server (`server/internal/journal/store.go`, migration 044), each scoped to one workspace
of one user. None of them is in the paged pull; clients read and write them through these routes (every one
takes `?workspace=<id>` of the caller: missing or not an integer is 400 `bad_request`, an unknown or foreign
workspace 404 `workspace_not_found`; no route takes an access token):

| Document | Read | Write | Shape |
| --- | --- | --- | --- |
| entry | `GET /api/journal/entries` (all, newest `date` first, then newest `updatedAt`), `GET /api/journal/entries/{id}` (404 `not_found` when missing) | `PUT /api/journal/entries/{id}` `{date, title, text, source, createdAt?}` answers the stored entry; `DELETE` (204; the review goes too; 404 when missing) | `{id, date, title, text, source: "typed"\|"photo", createdAt, updatedAt}` |
| review | `GET /api/journal/entries/{id}/review` → `{review: … \| null}` | `POST /api/journal/review` (the AI review; stored only while the entry exists) | below |
| topic ideas | `GET /api/journal/suggestions` → `{suggestions: … \| null}` | `POST /api/journal/suggestions` | `{items: [{title, prompt, words}], model, provider?, createdAt}` |
| settings | `GET /api/journal/settings` (the defaults when none is stored) | `PUT /api/journal/settings` `{guidance, explanationLanguage}` answers the stored settings | `{guidance, explanationLanguage}` |

Entries ([`entries.json`](entries.json), decoded by `server/internal/journal/entries_contract_test.go` and
`apps/web/src/lib/features/journal/entries.contract.test.ts`): `id` matches `^[0-9A-Za-z_-]{1,64}$` (clients use
a ULID), `date` is a calendar date `YYYY-MM-DD` (the learner's day when it was started), `title` at most 200
and `text` at most 50000 code points of plain text (no control characters but line breaks and tabs),
`source` is `typed` or `photo`. `updatedAt` is the server's RFC 3339 stamp of the last write; `createdAt` is
the first write's (the client's when it sent one) and never changes. Anything else is 400 `bad_request`.

Settings: `explanationLanguage` is one of the fixture's `explanationLanguages` (a PUT of anything else is 400);
a stored value that is no longer listed reads as `en`, and `guidance` (at most 2000 code points) is cut to
that length when read. With nothing stored, `GET` answers the defaults with the explanation language of the
interface (contract 188): the workspace's own `interfaceLanguage` setting, else the account's, else the request's
`Accept-Language`, negotiated against the fixture's `interfaceLanguages` (the server's mail catalogues, the web's
catalogues), when `explanationLanguages` lists it, else `en` (`defaultLanguages`). A stored setting is read as stored.

A personal backup carries these documents in their keyed form (`journal:entry:<id>`, `journal:review:<entryId>`,
`journal:suggestions`, `journal:settings`, `journal:conversation:<id>`, `journal:followups:entry:<entryId>`,
`journal:followups:conversation:<id>`; `backup/README.md`).

## Conversations

Issue #185: the conversation partner, a draft of the journal (tables `journal_conversations` and
`journal_messages`, migration 048). Every route takes `?workspace=` as above and needs the learner's own AI key
for the AI turn (the journal's `no_key`, rate limit and provider errors apply):

| Route | Does |
| --- | --- |
| `GET /api/journal/conversations` | the workspace's conversations without messages, newest `updatedAt` first: `[{id, topic, level, messageCount, createdAt, updatedAt}]` |
| `POST /api/journal/conversations` `{topic, level}` | starts one, 201 with the conversation (no AI call); 400 `bad_request` for a level outside `levels` or a topic that is not plain text of at most `topicRunes`; 409 `conversation_limit` when the workspace has `conversations` open |
| `GET /api/journal/conversations/{id}` | the conversation with its messages; 404 `not_found` |
| `DELETE /api/journal/conversations/{id}` | discards it (204; 404 when missing) |
| `POST /api/journal/conversations/{id}/turn` `{text, turnId}` | one AI call; stores the learner's message with its corrections and the partner's reply, both marked with `turnId`, and answers the conversation. `turnId` (required, `^[0-9A-Za-z_-]{1,64}$`, else 400) is the client's id of the turn: when the conversation already holds it (a retry after a lost answer) the stored conversation is answered and the provider is not called again; a retry while the first call still runs is 409 `in_flight`. A blank `text` is allowed only while the conversation has no message (the partner opens), else 422 `empty`; over `messageRunes` is 413 `too_long`; 409 `conversation_full` when two more messages would pass `messages`; 422 `wrong_language` for a reply that is not mostly in the workspace language. A failed call stores nothing |
| `POST /api/journal/conversations/{id}/save` `{entryId, date}` | turns it into a journal entry and deletes it in one transaction; answers the entry. 422 `empty` without messages; 400 for an `entryId` or `date` an entry refuses or an existing entry's id |

A conversation is `{id, topic, level, createdAt, updatedAt, messages: [{seq, role: "learner" | "partner", text,
annotations, model?, provider?, turnId, createdAt}]}`. A learner message carries the corrections of its text in the review's
annotation shape (below), validated against that text like a review's; their ids are unique in the conversation
(`m<seq>a<n>`, given by the store from the seq the message really gets). A partner message has no annotations and
names the `model` and `provider` that wrote it. The partner's reply is plain text cut to `replyRunes`, and must be
written in the workspace language's script (the journal's script check, by the language profile) with at least half
of its letters in that script; a reply that is not is refused as 422 `wrong_language`, an empty one as `bad_reply`.
The turn reads the conversation (history, numbering) again while it holds the user's one AI slot.

What a turn sends to the provider: the workspace language, the `level` with a CEFR-like description, the topic,
at most `wordSample` of the workspace's most recently reviewed studied words (never the whole deck), the last
`contextMessages` messages and the new message, the journal settings' explanation language and guidance.

A saved conversation becomes an entry with `title` = the topic, `source` `typed` and `text` = the transcript
(`transcripts`): one paragraph per message (separated by a blank line); every line of a partner message is quoted
with `> ` (an empty line with `>`), and a learner line that starts with `>` is escaped with a backslash (`\>`). The
caps keep a normal transcript under an entry's 50000 code points; one over it (only a pathological line structure)
is cut there.

A restore applies the live rules: a conversation is kept only when its messages are numbered 1..n, the partner first
and then learner and partner in turns, texts within their caps, a partner message without annotations and a learner
message without model and provider, every annotation as a turn stores it (its id, a quote in the text, the closed
kind, the field caps), and the workspace has room under `conversations`; a refused one, or a second row with the
same id, is dropped and counted.

A client reads a conversation leniently (`reads`): an unknown level reads as `beginner`, a message of another role
or without text is dropped, annotations that are not a list read as none, an annotation without a string `quote`
is dropped and an unknown `kind` is a mistake.

## Follow-up questions

Issue #298: the learner asks about a correction. Every correction of a review and of a conversation's learner
message has a thread; an entry's review also has one thread about the whole review. A translation exercise (#307,
`translation/README.md`) is a third source, `exercise`: its corrections and its whole review have threads like an
entry's (routes `/api/translation/exercises/{id}/followups…`; the question also sends the exercise's prompt). Typed storage (table
`journal_followups`, migration 062): one **follow-ups document** per entry or conversation. Rules and cases:
[`followups.json`](followups.json). Every route takes `?workspace=` as above, `{source}` is `entries/{id}` or
`conversations/{id}`; none takes an access token, none is cached offline:

| Route | Does |
| --- | --- |
| `GET /api/journal/{source}/followups` | the document; one with no threads and no marks when none is stored. 404 `not_found` when the entry or conversation is missing |
| `POST /api/journal/{source}/followups/ask` `{annotationId, text, turnId, hideRomanisation?}` | one AI call with the learner's own key (the journal's `no_key`, rate limit, `in_flight` and provider errors); stores the question and the answer together, both marked with `turnId`, and answers the document. A stored `turnId` (a retry after a lost answer) answers the stored document without a call. A failed call stores nothing |
| `PUT /api/journal/{source}/followups/marks` `{annotationId, notMistake}` | marks a `mistake` annotation as not a mistake (`true`) or clears the mark; answers the document |

The document: `{source: "entry" | "conversation", sourceId, reviewAt, threads: [{annotationId, messages: [{seq,
role: "learner" | "tutor", text, textHash, originalOk?, model?, provider?, turnId, createdAt}]}], notMistakes:
[annotationId], updatedAt}`. `annotationId` is an annotation of the entry's current review (`a<n>`) or of a learner
message of the conversation (`m<seq>a<n>`); `""` is the thread about the whole review (entries only). A thread's
messages are numbered 1..n, a learner question and the tutor's answer in turns. `reviewAt` is the `createdAt` of
the review the threads and marks belong to (`""` for a conversation). `textHash` is the `TextHash` of the text the
question was about (the entry text when asked, or the learner message). `originalOk` is the model's judgement that
the learner's original was fine; `model` and `provider` name who answered (AI, shown as such).

Rules (`followups.json`):

- **Limits** (`limits`): a question of at most `questionRunes` code points of plain text (blank is 422 `empty`, longer
  413 `too_long`, control characters 400); `questionsPerThread` questions per thread (409 `thread_full`) and
  `questionsPerDocument` per document (409 `followups_full`). `turnId` is required, `^[0-9A-Za-z_-]{1,64}$`.
- **Asking** (`ask`): an entry needs its review (409 `no_review`); an `annotationId` that is not one of the review's or
  the conversation's is 404 `annotation_not_found`; `""` on a conversation is 400. When the review was replaced while
  the AI answered, nothing is stored and the answer is 409 `review_changed`.
- **The answer** (`answers`): control characters other than line breaks and tabs go, the ends are trimmed, it is cut
  to `answerRunes`; an empty one is the provider error `bad_reply` (422).
- **What is sent:** the workspace language, the explanation language, the guidance, the entry text (capped at the
  review's 5000 code points) or the learner message, the annotation (quote, correction, explanation, category,
  kind), or for the whole-review thread every annotation and the overall summary, the thread so far, and whether
  the learner hides romanisation (`hideRomanisation`: the model is asked to add none). Nothing else.
- **Older versions** (`older`): a message is about an older version when its `textHash` is set and differs from the
  hash of the entry's current text. The thread is kept and shown, marked as such.
- **Not a mistake** (`marks`, `counts`): only a `mistake` can be marked (400 otherwise; clearing is always allowed).
  A marked mistake no longer counts as a mistake wherever a client counts mistakes (the journal's margin, the
  corrections button; a future mistake notebook source); a mark on an id that is no mistake counts nowhere.
- **Deleted** with the entry, by a new review of the entry (a read returns only the document whose `reviewAt` is the
  current review's), when the conversation is discarded or saved as an entry, with the workspace and the account.
- **Backup:** `journal:followups:entry:<entryId>` and `journal:followups:conversation:<id>`, after the reviews and the
  conversations. A restore keeps a document only when its entry has the review of `reviewAt` (or its conversation
  was restored), every thread names an annotation of it (`""` only for an entry), its messages keep the live rules
  (numbering, roles in turns, caps, a learner message without model and provider, the turn ids valid), and every
  mark names a mistake; anything else is dropped and counted.
- **Reads** (`reads`): a client reads leniently: an unknown source reads as `entry`, missing lists as empty, a thread
  without a string `annotationId` and a message of another role or without text are dropped, a non-boolean
  `originalOk` is absent, a mark that is not a string is dropped.

## Watch out (grammar points)

Issue #375: a grammar point's page shows the learner's own journal corrections that match it. Rules and cases:
[`watch-out.json`](watch-out.json). Computed on read; **nothing is stored**, so the line goes with the entry, a new
review, a "not a mistake" mark, the workspace and the account, and needs no backup or deletion-preview entry.

| Route | Does |
| --- | --- |
| `GET /api/journal/watch-out/{pack}/{lesson}?workspace=` | `{point, items: [{entryId, date, title, annotationId, quote, correction}], more}`: the matching corrections of the workspace's entries, newest `date` first (then newest `updatedAt`), then in the review's order, at most `items`; `more` counts the rest. 404 `not_found` for a point that is not installed; a point of another language than the workspace's has no items. No access token; never cached offline |

- **Corrections** (`corrections`): the annotations of each entry's current review that are mistakes (a stored `kind`
  other than `suggestion`, as every client reads it), of category `grammar` (trimmed, case-folded) and not marked
  "not a mistake" (the follow-ups' marks of that review). Conversations and translation exercises are not entries.
- **Forms** (`forms`): a point's forms come from its title only: the runs of the language's script (Japanese: kana,
  kanji, ー and 々; Chinese: Han; other languages have none), alternatives split at `/`, ` and `, commas, colons,
  semicolons and spaces, a form's parts at `〜 ～ … + - .`, parenthetical glosses (`（time）`, `(に)`) dropped, each
  form at least `minFormRunes` characters for the language (its parts together).
- **Match** (`matches`): a correction matches a point when it **introduces** one of the point's forms: the
  correction has every part in order, the quote has not, and one of the parts starts where the correction starts to
  differ from the quote (after their longest common prefix). A form two points claim is nobody's unless `sameAs`
  joins them (either direction, among the installed points of the language); a match shows on every point joined
  so. Of the forms one correction introduces, one contained in another gives way. Topic tags are not used: a
  correction carries no topic.
- **Reads** (`reads`): a client reads leniently: missing members are empty, an item without a string `entryId`,
  `quote` or `correction` is dropped, a `more` that is not a positive integer is 0.

## Review documents

The review of an entry: `{entryId, textHash, annotations[], overall, model, provider?, fallbackFrom?, dropped,
createdAt}`, written by `POST /api/journal/review` or answered by it. This folder pins the document so every
client that shows a review shows the same corrections.

## Annotation

Every annotation is `{id, quote, prefix, suffix, correction, explanation, category, kind}`.
`prefix` and `suffix` are computed by the server from the entry text, never taken
from the model. `quote` and `correction` are the learner's language; `explanation`
is the explanation language; `category` is free text cut to 40 code points (the
schema asks for `grammar`, `word choice`, `spelling`, `style`, `other`). In a language whose reading is
written in the word (Russian) the server drops the model's stress marks from a
correction (a correction that only adds or removes them is `noChange`): the client draws
stress from the dictionaries (#728).

`kind` is the closed set **`mistake` | `suggestion`**:

- The review schema requires it; the model is told: *"mistake" when the quote is
  wrong (grammar, spelling, a word that does not fit), "suggestion" when it is
  correct but could be more natural or clearer.*
- The server trims and case-folds the model's answer; **anything else** — absent,
  empty, unknown, another script, too long — is stored as `mistake`. The kind
  never drops an annotation and the model's text never reaches the stored value.
  Fixture: [`kind-resolve.json`](kind-resolve.json), decoded by
  `server/internal/journal/resolve_contract_test.go`.
- A client applies the same fallback to an older review (no `kind`) or a row
  written by another client: absent or unknown = `mistake`. The client does not
  trim (`"suggestion "` is a mistake) because the server already did.
  Fixture: [`review-docs.json`](review-docs.json), decoded by
  `apps/web/src/lib/features/journal/review.test.ts`.

## Untrusted text

The entry, the annotations and the overall review are plain text. Render every
model string as text (Svelte text nodes, no `{@html}`, no markdown, never in a
class name, attribute name, URL or style). `category` and `kind` are not model
text: `category` is a display label cut to 40 runes, `kind` is the closed set
above.

## Stored document

`textHash` is the hash of the text that was reviewed; a current entry's text
must still match it for the corrections to be placed. `dropped` counts the
annotations the server discarded (`notFound`, `wrongScript`, `noChange`,
`overlap`, `empty`, `tooMany`) and is shown only for diagnosis. `provider` and
`fallbackFrom` are optional. `createdAt` is the server's RFC 3339 stamp.

An annotation that cannot be placed in the current text, or whose quote is no
longer present, is still part of the document; the client shows it under the
list-only / missing sections rather than dropping it. An annotation whose
`quote` is not a string is malformed and is dropped by the client (`review-docs.json`).

## Fixtures

| File | Rule | Decoded by |
| --- | --- | --- |
| `kind-resolve.json` | model kind → stored kind (trim, case fold, closed set, default mistake) | `server/internal/journal/resolve_contract_test.go` |
| `review-docs.json` | stored document → what a client shows (kinds, legacy rows, bogus kinds, malformed fields, extra keys) | `apps/web/src/lib/features/journal/review.test.ts` |
| `entries.json` | what `PUT` of an entry and of the settings accepts, the limits, the settings defaults and lenient reads | `server/internal/journal/entries_contract_test.go`, `apps/web/src/lib/features/journal/entries.contract.test.ts` |
| `followups.json` | the limits of a follow-up thread, what an ask accepts, the stored answer, marks, older versions, mistake counts, lenient reads | `server/internal/journal/followups_contract_test.go`, `apps/web/src/lib/features/journal/followups/followups.contract.test.ts` |
| `watch-out.json` | the forms of a grammar point's title, which corrections match a point, which annotations take part, lenient reads of the answer | `server/internal/grammar/forms_contract_test.go`, `server/internal/journal/watchout_contract_test.go`, `apps/web/src/lib/features/grammar/watchOut.test.ts` |
| `conversations.json` | the levels and limits of a conversation, what a start and a turn accept, the transcript of a saved one, lenient reads | `server/internal/journal/conversation_contract_test.go`, `apps/web/src/lib/features/journal/conversation/conversations.contract.test.ts` |

Fixtures win over code. The server is the only writer of `kind`; every client
reads it with the same fallback.

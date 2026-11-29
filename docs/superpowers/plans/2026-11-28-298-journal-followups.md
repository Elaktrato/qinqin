# Journal: ask follow-up questions about a correction (#298, 2026-11-28)

Milestone v0.9.0, phase 5 ("#298, journal follow-ups"). Branch `feature/v090-298-journal-followups` from
`feature/v0.9.0` (7bff6a67, ContractVersion 46; this branch used 49, then 51 after merging feature/v0.9.0 at ccf09577, as told, the orchestrator renumbers). This
builder does **not** hold the text-heavy slot: UI strings only, no teacher reviews (none are needed: the feature
writes no content; English UI strings only, no `de`/`ja` catalogues exist yet).

The issue has no "Owner decisions" comment; the issue body is the spec.

## What (issue)

- **Ask about one annotation:** every correction (journal review, conversation message) gets **Ask**, opening a
  short thread under it. The learner asks in any language; the answer is in the journal settings'
  `explanationLanguage` and may quote the study language.
- **Ask about the whole review:** one thread at the end of an entry's review.
- **Context sent:** the entry text (or the learner message), the annotation (quote, correction, explanation,
  category, kind), the thread so far and the journal guidance. Same provider, model and own-key rules as the
  review; the answer is marked as AI.
- **Limits** in the contract; a client `turnId` makes a retry safe (409 `in_flight` while the first runs).
- **Stored with the review**, synced (server documents, read through routes like every journal document), in
  backups, deleted with the entry or a new review. An entry edited since the question: the thread stays, marked as
  about an older version.
- **Not a mistake:** after an answer the learner can mark a mistake "not a mistake"; it then stops counting as one.
- **Contract and Android:** routes, thread shape and limits in `docs/contracts/journal/` with fixtures.

## The design

- **One follow-ups document per source**, typed storage (migration 062, table `journal_followups`, key
  `(user, workspace, source, source_id)`): `{source: "entry"|"conversation", sourceId, reviewAt, threads:
  [{annotationId, messages: [{seq, role: "learner"|"tutor", text, textHash, originalOk?, model?, provider?, turnId,
  createdAt}]}], notMistakes: [annotationId], updatedAt}`. `annotationId` `""` is the whole-review thread (entries
  only). `reviewAt` is the `createdAt` of the review the threads belong to (`""` for a conversation).
- **Routes** (signed in, `?workspace=`, no access tokens, not cached offline), `{source}` = `entries/{id}` or
  `conversations/{id}`:
  - `GET /api/journal/{source}/followups` → the document (an empty one when none is stored).
  - `POST /api/journal/{source}/followups/ask` `{annotationId, text, turnId, hideRomanisation?}` → one AI call,
    stores the question and the answer together, answers the document. Retry with a stored `turnId` answers the
    stored document without a call; while the first runs, 409 `in_flight` (the limiter).
  - `PUT /api/journal/{source}/followups/marks` `{annotationId, notMistake}` → sets or clears the mark, answers the
    document. Only a `mistake` annotation can be marked.
- **Limits** (`followups.json` `limits`): `questionRunes` 500, `answerRunes` 1500, `questionsPerThread` 5,
  `questionsPerDocument` 30.
- **The AI call** `ai.FollowUp` (kind `followup`): entry text (capped at the review's 5000 code points) or the
  learner message, the annotation or, for the whole thread, every annotation and the overall summary, the thread so
  far, guidance, the languages; the reply is `{answer, original_ok}`. The server keeps plain text, trimmed, cut to
  `answerRunes`; empty is `bad_reply`. Nothing is logged but provider id and error code; the key is never stored.
- **Older version:** each message records the `textHash` of the text it was about; a client marks a pair "about an
  older version" when that hash is not the current text's.
- **Delete rules:** deleting an entry deletes its follow-ups; a new review deletes the follow-ups of the older
  review (and a read only returns follow-ups whose `reviewAt` is the current review's); discarding or saving a
  conversation deletes its follow-ups; workspace delete (`journal.Tables()`), account delete (auth rule).
- **Backup:** keyed `journal:followups:entry:<id>` and `journal:followups:conversation:<id>`, after the reviews and
  conversations; a restore keeps a document only when it keeps the live rules and matches what was restored.
- **Web:** `lib/features/journal/followups/` (parse, limits, gate, older-version rule, a runes controller per
  source) and `FollowupThread.svelte` under the open correction in the margin and in the phone sheet; the
  whole-review thread under the overall review. A marked mistake shows "Not a mistake" and leaves the mistake count.

## Tasks

1. Plan (this file).
2. Contract: `docs/contracts/journal/followups.json`, README section, CHANGELOG, ContractVersion 49 (51 after the merge).
3. Server store: migration 062, `journal/followups.go` (rules, store, keyed form), delete rules, contract test.
4. AI: `ai/followup.go` (prompt, schema, adapters, fake, aitest canned reply).
5. API: the routes, tests (401, isolation, thread, retry, caps, stale, not a mistake, a review replaced during the
   call), routes fixture, API docs.
6. Backup: export and restore, test, backup README.
7. Web: logic modules with the contract test, the thread component, the integration in the review and the
   conversation, catalogue strings, the sheet's swipe guard for text fields.
8. e2e: a thread against the fake provider; phone-width paths.
9. Wiki, release notes, Execution record.

## Rulings

- Ruling: no `de`/`ja` strings and no teacher review — the catalogues do not exist yet (#144/#145 build them last)
  and this builder has no text-heavy slot — cost if wrong: #144/#145 translate the new keys like every other.
- Ruling: one document per source in its own table, not a column of `journal_reviews` — conversations have no review
  row, and a separate row keeps the review document (pinned by `review-docs.json`) unchanged — cost if wrong: one
  more table in the delete and backup rules.
- Ruling: the follow-ups carry `reviewAt` and a read returns them only for the current review — the review's
  `PutReview` runs after the AI slot is released, so a follow-up could otherwise land on the annotation ids (`a1`…)
  of a newer review; a mismatch at store time is 409 `review_changed` and stores nothing — cost if wrong: a learner
  asking during a re-review gets an error and asks again.
- Ruling: asking is allowed on an edited entry; the current text is sent, and each message records the hash of the
  text it was about — the issue keeps such threads and marks them, it does not lock them; re-reviewing clears them —
  cost if wrong: an answer about a quote no longer in the text (the UI marks it older and suggests a new review).
- Ruling: no whole-review thread for a conversation — the issue asks only for the per-correction Ask there, and a
  conversation has no overall review — cost if wrong: a later issue adds `annotationId ""` for conversations.
- Ruling: limits 500 / 1500 / 5 per thread / 30 per document — a question is short, an answer a short explanation;
  5 questions per correction and 30 per entry bound the cost and the stored size (30 × 2000 code points) — cost if
  wrong: change the fixture and the constants.
- Ruling: the model returns `original_ok` with the answer; when true the UI offers **Not a mistake** first, but the
  learner decides and may mark any mistake after an answer — the issue makes the learner the one who marks — cost
  if wrong: one more field in the stored answer.
- Ruling: "not a mistake" only applies to `mistake` annotations, stored in `notMistakes` of the follow-ups document,
  and is cleared with the threads by a new review — a suggestion is no mistake to begin with — cost if wrong: a
  learner re-marks after a new review.
- Ruling: the mistake notebook (#227) has no journal items today, so "stops counting" means the journal's own mistake
  count (margin, corrections button) and every client that counts mistakes (`followups.json` rule) — cost if wrong:
  when the notebook takes journal corrections it must read `notMistakes`.
- Ruling: hidden romanisation is honoured by telling the model (`hideRomanisation`, from `useRomanisation()`) not to
  add romanisation to the answer — the answer is model text, it has no reading field the client could hide — cost if
  wrong: a model that ignores it shows a romanisation the learner hid.
- Ruling: a new review deletes the entry's follow-ups unconditionally (not only those of another `reviewAt`) — review
  stamps have one-second precision, so a review again within the same second kept the old threads on the new
  annotation ids (found by the API test) — cost if wrong: none; the `reviewAt` check still refuses an answer that was
  computed for a replaced review.
- Ruling: the Ask button does not take the focus (mousedown is prevented) — on a phone a tap on it would move the focus
  and close the keyboard; the field stays focused for the next question, as in chat apps — cost if wrong: a keyboard
  user still reaches the button with Tab; Ctrl/⌘+Enter also asks.
- Ruling: a sideways drag that starts in a text field never pages the correction sheet — selecting text in a question
  would otherwise page to another correction — cost if wrong: the swipe starts outside the field.
- Ruling: saving a conversation as an entry drops its follow-ups — the entry has no review and the annotations no
  longer exist — cost if wrong: the learner loses answers they read already.

## Execution record

- Task 1, plan: committed first.
- Task 2+3, contract and store (one commit): `followups_contract_test.go` and `followups_test.go` written first and
  seen failing (undefined symbols), then `followups.go`, migration 062, the delete rules, keyed form; the backup test
  (`backup/followups_test.go`) was written with the export/restore code already in place (passed first time).
- Task 4, AI: `followup_test.go` first, seen failing to compile, then `followup.go` and the wiring.
- Task 5, API: handlers and tests written together; the first run failed for real twice (a summary with the
  language suffix in the test; the one-second review stamp, fixed by the unconditional delete ruling above).
- Task 6, backup: in task 2+3's commit (keyed form) with its own test.
- Task 7, web: `followups.ts` and the state class were written before their tests (not test-first); the contract test
  then failed on missing catalogue strings, the state test on a wrong expectation (kept turn id), the DOM test on a
  missing space and an unbound draft — all fixed in code. The Sheet guard was test-first (seen failing without it).
- Task 8, e2e: `journal-followups.spec.ts` (3 tests) and the phone-width case pass.
- Merged feature/v0.9.0 at ccf09577; ContractVersion 51 as told.

## Local follow-up

- #298, Android shell (no SDK or emulator here): build the APK (`apps/android`, as in the Android README), open a
  reviewed entry on the phone, **Show n corrections**, **Ask**, type a question and press **Ask**. Look for: the
  keyboard stays up while typing, after pressing Ask and when the answer arrives; the sheet does not page while
  selecting text in the field; the back button closes the sheet. If the keyboard drops after Ask, the WebView moves
  the focus on touch despite the prevented mousedown: also prevent `pointerdown`/`touchend` default on the button in
  `FollowupThread.svelte`.
- Real provider check (no keys here): ask one question with a real key per provider and check `original_ok` is
  returned (the schema requires it).

## Pending review

None: the feature writes no content beyond English UI strings.

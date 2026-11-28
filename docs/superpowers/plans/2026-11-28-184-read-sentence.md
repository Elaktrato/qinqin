# Read the sentence: a sentence from reading becomes a sentence card (#184, 2026-11-28)

Milestone v0.9.0, phase 5 ("#279 → #280 → #184, sentences from reading"). Branch `feature/v090-184-read-sentence`
from `feature/v090-280-reading-sentences` (47ffcfef, ContractVersion 43; this branch uses 44 as told, the
orchestrator renumbers: #226 takes 44 too).

## What (issue and owner decisions)

- **A new opt-in card kind, "Read the sentence"** (owner, 2026-11-26): the sentence on the front, the meaning and the
  readings of the words not known yet on the back, the source link. Separate from Word Salad ("Build the sentence",
  kind `sentence`), which keeps using dictionary and saved sentences.
- **From the reader:** a word in study offers **Reading card** beside **Save this sentence** (#279): the book sentence
  is saved on the word's entry with its source (#280) and gets a `read` card. The entry page offers the same on every
  own sentence.
- **Translation:** typed by the learner, or written by AI with the learner's own key, marked as such. Stored on the
  own sentence (the `sentences` row), so every card and page that shows the sentence shows it.
- **The card:** front = the sentence; back = the translation (or a field to add one, and **Translate with AI**), the
  readings of the words that are not known, the source ("From *title*, chapter n", a link). Self-graded like vocab
  cards. Clicking a word of the sentence (on the back) opens the normal look-up popup.
- **Data:** a typed study row (kind `read`, the sentence id required), synced and in backups like every card.

## The design

- **Kind `read`**, last in kind order: `vocab, sentence, writing, tone, reverse, cloze, read`. Stored id
  `c-read-<entryId>` (another sentence of the same word: `c-read-<entryId>-<sentenceId>`, as sentence cards), dedupe
  key `read:<entryId>:<sentenceId>`. No virtual id: it is never a companion. A `read` row without `sentenceId` is
  invalid (`study/rows.json`).
- **Opt-in per sentence:** a `read` card exists only when the learner made it (reader popup or entry page). No deck
  switch, no companion planning, no eligibility row (#288 lists companion kinds only). The study setup includes the
  kind unless the learner unchecks it (`study/setup.json`: `unchecked` takes `read`, like the opt-in kinds), so a
  learner who makes such a card studies it without a second switch. Level sessions never plan it.
- **Show time:** the card shows exactly its sentence (no fallback to another one, unlike Word Salad: the card is that
  sentence). A sentence that is gone or blank drops the item (`show` cases).
- **The back's words** (`words` cases): the sentence is segmented with readings (`POST /api/segment`,
  `readings: true`); a match lists when it is not a function word, its first candidate is not **known**
  (`reader/word-states.json`, threshold 80, the session's index at its start), it has a reading, and its entry is not
  listed yet (first occurrence wins). Each line: the surface, its reading (hidden romanisation hides a hidden type,
  `useRomanisation()`), and the entry is clickable through the popup.
- **Translation rule** (`translation` cases, Go and web): control characters go, every white-space run becomes one
  space, the ends are trimmed (the examples' cleaning); at most 400 code points (`too_long`); an empty result clears
  it. `translationAi: {provider, model}` marks one an AI wrote; a typed one clears the mark.
- **Routes** (signed in, no access tokens, not cached offline):
  - `PUT /api/entries/{id}/sentences/{sentenceId}/translation {translation}` → 200 with the sentence; the caller's own
    sentence only (a pack sentence, another user's or a deleted one is 404); 400 for a malformed body, 422 for
    `too_long`.
  - `POST /api/entries/{id}/sentences/{sentenceId}/translation/ai` → one call with the caller's key through the
    journal's limiter (hourly limit, one call in flight), 200 with the sentence carrying `translationAi`; 404 as above;
    the AI errors are the journal's (`no_key`, `rate_limited`, `in_flight`, ...). A reply that is empty or too long
    after cleaning is the provider error `bad_reply`. The key is never logged or stored by this route.
- **Stored:** migration 060 adds `translation_ai_provider` and `translation_ai_model` to `sentences` (empty = none).
  The sync pull's sentence rows carry `translationAi` (always present, null without), the entry answer has it only
  when set. Backup: `sentences.jsonl` lines take `translationAi` (`provider` 1–64 bytes, `model` 1–200 bytes, a
  translation of 1–400 code points); the card rows already travel and their `sentenceId` is remapped; the derived id
  pattern learns `c-read-<n>`.
- **Burying, mastery, XP:** `read` follows the burying rule as a kind that is not opt-in: a reverse or cloze answer
  of the word today buries it, and it buries only reverse and cloze; it does not count for mastery or word states; a
  review is 15 XP like Word Salad and Cloze, and counts for streaks, heatmap and the optimizer. Hints: no hint kind
  applies (`hints.json` `notApplicable`): the readings are on the back.
- **Removal:** removing an own sentence (#279) also tombstones its `read` cards. Deleting or moving a word's cards
  (deck page) leaves its `read` cards: they are their own cards, listed and removable on the deck page.

## Tasks

1. This plan.
2. Server, card kind: `read` in `rows.CardKinds`, `sentenceId` required, the language profiles, the backup's derived
   id; contract `study/rows.json`, `cards/card-ids.json`, `languages/profiles.json`, `backup/` cases (test first).
3. Server, translation: contract `cards/read-sentence.json` `translation` cases; migration 060; `sentences.
   SetTranslation`; the two routes; `ai.Translate` for every adapter and the fake; the sync pull and the backup
   (test first).
4. Web logic: the kind everywhere (types, card keys and ids, XP, hints, setup, labels, session kinds), the module
   `readSentence.ts` (`planReadCard`, `readSentenceOf`, `unknownWords`, `cleanTranslation`), the API helpers, the
   removal of a sentence's `read` cards (test first; fixtures decoded).
5. Web UI: `ReadCard.svelte` in the session; the popup's **Reading card**; the entry page's per-sentence **Reading
   card** and translation editor; the deck page.
6. Contract version 44, CHANGELOG, READMEs, wiki, API routes, release notes, e2e at phone width.

## Rulings

- Ruling: opt-in **per sentence** (the learner makes each card), not per word or per workspace — the owner calls it an
  opt-in kind and the issue is "add the sentence itself": the act of making the card is the opt-in, so no deck or
  workspace switch is needed, and a per-word switch would still need a sentence chosen — a learner who wants every
  saved sentence as a read card taps once per sentence (the automatic mode of #279 stays Word Salad only).
- Ruling: `read` is a new kind, not a mode of `sentence` — the owner keeps Word Salad as it is (dictionary and saved
  sentences, companions); a read card is a stored card of one sentence with its own face, grading and XP — a client
  that does not know `read` ignores those cards (contract: old clients ignore unknown kinds).
- Ruling: the study setup treats `read` as an "own kind": studied unless `unchecked` lists it, never in `cardTypes`,
  deck sessions only — a learner who made a card expects to study it without a second switch, and setups saved
  before this kind existed must not hide it — the running session's `cardTypes` now always lists `read` (a test
  expectation changed in several places), harmless when no such card exists.
- Ruling: its chip shows only when the selected decks hold a read card (and the plan knows it), and a selected `read`
  with nothing in scope gives no "nothing to study" warning — most learners have none and must not see a dead chip
  — the chip appears only after the plan has loaded.
- Ruling: read cards are made from **own** sentences only (popup: the book sentence; entry page: Reading card on own
  sentences) — the issue's card is "owned by the learner and comes from their reading"; the translation can only be
  edited on own sentences — a pack sentence cannot become a read card (save its text from a book instead).
- Ruling: a read card of a word not in study goes to General (the entry page); from the popup it takes the word's
  canonical vocab card's decks and snapshot, as Word Salad does — the entry page must work for any word; the popup
  offers Reading card only beside Save this sentence (a word in study) — mining an unknown word takes two taps
  (Add to deck, then Reading card).
- Ruling: the card shows exactly its own sentence; a gone or blank one drops the item (no fallback) — the card is
  that sentence; Word Salad's fallback to the word's first sentence would show a different sentence under the same
  review history — a card whose sentence was removed elsewhere is silently skipped until removed (removing the
  sentence on its page removes it).
- Ruling: the translation is stored on the `sentences` row (its existing `translation` column) with a new AI mark
  (`translation_ai_provider`, `translation_ai_model`, migration 060), not on the card — every page and card that shows
  the sentence shows the same translation, and the row already has sync, backup and delete paths — a sentence in two
  workspaces has one translation for both.
- Ruling: a typed translation clears the AI mark; an AI translation replaces whatever was there; no request id — the
  learner presses the button to get a new one; a lost answer costs one more call when pressed again — a retry after a
  network error makes a second provider call (counted in the hourly limit).
- Ruling: translations are English, like the AI examples' — the app's only interface language today; the request
  names English explicitly — once `de`/`ja` interface catalogues exist (#144/#145) the target language may need to
  follow the interface language (a follow-up).
- Ruling: the AI request carries the word the sentence was saved on and its glosses (the examples' selection) besides
  the sentence — the translation then uses the word in the sense the learner is studying — a sentence saved on a
  homograph gets that homograph's sense.
- Ruling: the back lists words whose first candidate is not known at threshold 80 from the session's start, with a
  reading, not function words, each once — `reader/word-states.json` is the shared predicate and 80 its non-reader
  value; a word learned during the session would flicker otherwise — the list does not shrink during a session.
- Ruling: words of the sentence are clickable (the normal popup) only after Show meaning — a look-up on the front
  hands out the meaning piece by piece before the learner tried — a learner who wants to look up first reveals first.
  Look-ups on a card are not recorded in the look-up history (its sources are reader, lesson and search).
- Ruling: the source on the back is a link (`SentenceSource` linked, as #280 left it for this card) — the back is
  shown after the learner finished reading; following it leaves the session with the card ungraded, and the card
  stays due for the next session — a learner who follows the link loses that one grade.
- Ruling: deleting or moving a word's cards (deck page) leaves its read cards; the deck page lists them in the word's
  row with Remove (a plain delete, no `skipKinds`) — a read card is the learner's own card of a sentence, not a
  companion of the word, and a `skipKinds: read` would block making the next one — a learner who deletes a word and
  wants its read cards gone removes them in the row too.
- Ruling: `read` respects `skipKinds` when a vocab row lists it (the sentence is saved, no card) — one rule for every
  sentence-made kind — no UI sets `skipKinds: read` today (the deck row removes read cards without it), so this only
  matters for rows written by another client.
- Ruling: no hint kind applies to read cards (`notApplicable` for reading, picture, romanisation) and Settings > Hints
  lists no row for them — the readings are part of the back; a picture of one word would hint the meaning — none.
- Ruling: read cards are not cached offline beyond what the session already caches: offline, the back shows no word
  list (the segment call fails) and the translation buttons fail with the usual error — a phone without network
  still studies the card (front, translation if any, self-grade).
- Ruling: migration 061 rebuilds `study_cards` without the CHECK list of kinds (found by the e2e: the push of a read
  card was a 500), leaving `rows.CardKinds` as the only list, as 055 did for feature ids — a new kind then needs no
  table rebuild; every push and restore is validated in Go — a row written straight into the table with an unknown
  kind is no longer refused by SQLite (nothing does that).
- Ruling: no new table (the card is a typed study row, the mark two columns on `sentences`), so no new delete rule,
  deletion preview line or backup member — the account delete and its preview already cover own sentences and cards;
  a workspace delete takes its cards — none.
- Ruling: the AI translation route's provider prompt is code written here (not learning content), so it is not part
  of the text-heavy slot; it asks for one faithful English translation in a nonce-tagged message like the other
  prompts — the prompt is not reviewed by teacher agents (no content is bundled).

## Pending review

Nothing beyond UI strings: no course text, glosses or translations are written by this issue (the AI translation is
the learner's own call, at run time). The `de`/`ja` catalogues do not exist yet on the integration branch.

## Local follow-up

- **#184, Android WebView:** in the APK (`apps/android`, a debug build on an emulator or phone), open a book, tap a
  word that is in study, press **Reading card** in the bottom sheet: the status line "Sentence saved as a Read the
  sentence card." appears and the hardware back button still closes the sheet first. Start a session (the Study
  modal shows a **Read the sentence** chip), press **Show meaning**, tap **Add a translation**: the keyboard opens
  without dismissing the card, typing does not grade (digits included), and the back button first closes the
  keyboard/editor (Escape) without leaving the session; tap a word of the sentence: the look-up sheet opens and the
  back button closes it, the card stays. **Translate with AI** with a real key (Settings → AI): one English line,
  marked "Translated by AI". Not checked here (no Android SDK or emulator, no real provider key); the same flow passed
  in headless Chromium at 360 × 740 with touch and the server's fake AI (`e2e/tests/read-sentence.spec.ts`), Escape
  standing in for the back button's first step (`lib/native/back.ts` offers Escape to the page).
- **#184, a real provider:** the translate prompt (`server/internal/ai/translate.go`) was only run against the fake
  provider and the recorded Claude, OpenAI-compatible and Gemini test doubles. With a real key, translate a few
  saved sentences (zh and ja) and check the answer is one natural English line without notes or quotes.

## Execution record

- Task 1 (plan): e983a138.
- Task 2 (the kind, 4974cb81): test first for the shared rules. The fixture cases (`study/rows.json` read with and
  without `sentenceId`, `card-ids.json`, `profiles.json`, `backup/remap.json`) were added first and seen failing in Go
  (`TestRowsFixture` "kind is not a card kind", `TestProfilesFixture`, `TestRemapCases`) and web (`rows.test.ts`,
  `cardIds.contract.test.ts`, `profiles.test.ts`), then the kind lists made them pass. Adding `read` to
  `StudyCardKind` and letting `svelte-check` list every exhaustive map (14 places) drove the web side; the full
  vitest run then showed what the new kind changes (54 failures: fixtures `hints.json`, `xp.json`, `burying.json`,
  `setup.json` extended; test expectations of session `cardTypes` gained `read`). The own-kind setup rule (chip only
  with read cards in scope, no "nothing to study" warning) was written, then its tests (`studyModalView.test.ts`,
  `setupPlan.test.ts`): **not test first.**
- Task 3 (translations, ca82210c): test first. `translation_contract_test.go` and the store test failed to compile
  (missing functions), then `translation.go` and migration 060 made them pass; `ai/translate_test.go` likewise
  (compile failure, then pass); `TestSentenceTranslationRoutes`/`Access` were seen failing with the route rows removed
  (404 "No such API route") and passing with them, after one test fix (a stale decode target);
  `TestPullShipsTranslationMarks` failed, then the sync change; the backup sample's `translationAi` and two reject
  cases failed `TestOpenAcceptsTheSampleArchive` (malformed line), then format, check, export and restore made them
  pass. Web: `readSentence.contract.test.ts` failed on the missing module, then passed (30 cases);
  `removeSentence.test.ts` and the `cards.test.ts` case (deleting a word leaves its read cards) failed, then passed.
- Task 5a (the card, a4162742): `revealsOnKey`/`isEligible` cases failed, then passed. `ReadCard.svelte`,
  `TranslationEditor.svelte` and the session wiring were written before `ReadCard.dom.test.ts` (6 cases, passed at
  once): **not test first.** The Write tool turned `\u` escapes into raw characters (a U+2028 inside a regex
  literal broke the transform); the module was rewritten with escapes.
- Task 5b (popup, entry page, deck page, 23f6bd43): the components first, then their DOM tests (popup 2, entry page
  2, deck page 1), all passing at once: **not test first.**
- E2E (2bc8e602) found a real bug: `study_cards` (migration 038) listed the six kinds in a CHECK, so pushing a read
  card was a 500 (the Go unit tests never stored one). Fix a066a7ba, test first: `TestMigration061StudyCardsKinds`
  and `TestPushStoresEveryCardKind` failed (CHECK constraint failed), migration 061 made them pass;
  `TestMigration038StudyTables` lost its "unknown kind is refused" case. Then both specs passed (9 tests).
- Docs (1123a9bb): contract 44, CHANGELOG, READMEs, wiki, release notes.
- Hidden romanisation: the card's word readings go through `roman.shown`, the sentence reading through `roman.text`;
  `ReadCard.svelte` is in RENDERERS; the guard passes.
- The first full vitest run after the UI caught a hard-coded `'read'` in a `DeckDetail` aria-label (text lint); fixed
  in e6da8ff7 (the label goes through `t`).
- `ClozeCard.dom.test.ts` "pinyin hidden" timed out at 5 s once in a full run and when run alone on this busy machine
  (its dynamic import of the test context takes ~5 s cold); it passes with a longer timeout and passed in the last
  full run. Not shown to be caused by this branch (it also timed out alone with the branch's uncommitted changes
  stashed); a base-commit run could not be set up without a second `npm ci`.
- Gates at the end: Go `./...` 67 packages ok (including `cmd/qinqin`), the only failure the known `internal/ai`
  `TestHostnameResolvingToEmbeddedFormIsRefused` (no IPv6); gofmt clean; vitest 819 files, 16315 passed, 3 skipped;
  `check` 0 errors, 0 warnings; `build` ok; e2e 93 passed (the whole suite); `node --test scripts/*.test.mjs` 243
  passed, 1 skipped; `gen-api-docs --check` clean (routes regenerated with the two new rows).

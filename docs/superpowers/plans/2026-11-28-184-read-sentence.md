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
- **Burying, mastery, XP:** `read` neither buries nor is buried (it is neither reverse nor cloze); it does not count
  for mastery or word states; a review is 15 XP like Word Salad and Cloze, and counts for streaks, heatmap and the
  optimizer. Hints: no hint kind applies (`hints.json` `notApplicable`): the readings are on the back.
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

(filled in while building; see below)

## Pending review

Nothing beyond UI strings: no course text, glosses or translations are written by this issue (the AI translation is
the learner's own call, at run time). The `de`/`ja` catalogues do not exist yet on the integration branch.

## Local follow-up

(filled in at the end)

## Execution record

(filled in while building)

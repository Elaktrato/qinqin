# Card ids, burying, cloze, eligibility, deck sessions, the session queue, the session mix, hints, Read the sentence, Listening, Dictation and Speaking (reverse and cloze cards, #65; #132; #175; #215; #288; #184; #135; #229; #136)

Rules every client implements identically. Fixtures: `{"version":1,"rule":"cards/<name>","cases":[...]}`;
`deck-session.json` has three case lists instead: `plans`, `steps`, `eligible`; `session-mix.json` has `keys`,
`gaps`, `queues`; `session-queue.json` has `noLimit` and `cases`; `hints.json` has `kinds`, `modes`, `notApplicable`,
`defaults`, `settings`, `plans`, `grades`, `results` (below).

## Card kinds and ids

Kind order everywhere: `vocab, sentence, writing, tone, reverse, cloze, read, listening, dictation, speaking`. Opt-in kinds: `reverse`, `cloze`,
`listening` (#135, below), `dictation` (#229, below), `speaking` (#136, below).
Own kinds (cards only the learner makes, never planned as a companion): `read` (Read the sentence, #184, below).

| Kind | Stored id | Dedupe `cardKey` | Virtual (planned, not created) id |
|---|---|---|---|
| vocab | `c-vocab-<entryId>` | `vocab:<entryId>` | `level:<entryId>` (level sessions) |
| sentence | `c-sentence-<entryId>` | `sentence:<entryId>:<sentenceId>` | `companion:sentence:<entryId>` |
| writing | `c-writing-<entryId>` | `writing:<entryId>` | `companion:writing:<entryId>` |
| tone | `c-tone-<entryId>` | `tone:<entryId>` | `companion:tone:<entryId>` |
| reverse | `c-reverse-<entryId>` | `reverse:<entryId>` | `companion:reverse:<entryId>` |
| cloze | `c-cloze-<entryId>` | `cloze:<entryId>` | `companion:cloze:<entryId>` |
| read | `c-read-<entryId>` | `read:<entryId>:<sentenceId>` | none (never planned) |
| listening | `c-listening-<entryId>` | `listening:<entryId>` | `companion:listening:<entryId>` |
| dictation | `c-dictation-<entryId>` | `dictation:<entryId>` | `companion:dictation:<entryId>` |
| speaking | `c-speaking-<entryId>` | `speaking:<entryId>` | `companion:speaking:<entryId>` |

One cloze card per entry; its id never names a sentence (the sentence is chosen per showing). A word salad card
stores the sentence of its first grade (`sentenceId`), but the word's first sentence card rotates (Word salad, below).
A read card is one sentence: its row must carry `sentenceId` (`study/rows.json`), and a second read card of the word takes
`c-read-<entryId>-<sentenceId>` (as sentence cards do).
Fixture: `card-ids.json` (`kind`, `entryId`, `sentenceId?`, `id`, `cardKey`, `virtualId?`).

## Data

- Deck switch: the typed `deckSettings` row of the deck (`study/README.md`; legacy key `deckcfg:<deckId>`)
  -> `{deckId, cardTypes: ["reverse"|"cloze"|"listening"|"dictation"|"speaking"], newOrder, extra}`; unknown members are kept in `extra`.
  Absent or unparsable = no opt-in kinds. Works for `general`.
- A vocab row may carry `skipKinds: [kind]` (non-vocab kinds the learner removed for that word); duplicates union it.
- Mastery counts only `vocab, sentence, writing, tone`. Reverse, cloze, read, listening, dictation and speaking count as reviews for XP
  (`reverse` 10, `cloze` 15, `read` 15, `listening` 10, `dictation` 10, `speaking` 10), streaks, heatmap and the optimizer.
- Clients skip card kinds they do not know (below) and read an unknown review mode as `vocab`.

## Unknown card kinds (contract 61)

A **kind token** is `^[a-z][a-z0-9-]{0,31}$`; a kind token that is not one of a version's kinds is a **foreign kind**
(a newer client's). Fixtures: `study/rows.json` (cases marked `foreign`), `sync/unreadable-rows.json` (`expect.foreign`,
`expect.kept`), `backup/study-rows.json`.

- **The server** stores, pulls, backs up and restores a card of a foreign kind verbatim: the kind rules (a read card's
  `sentenceId`) are those of the known kinds, and `skipKinds` stays a vocab member. A kind that is not a kind token is
  still invalid.
- **`skipKinds` and `cardTypes`** may hold foreign kinds: the known kinds first in kind order, then the foreign ones in
  the order given; a duplicate, a known kind outside the list's kinds (`vocab` in either, `read` as a card type) or a
  value that is not a kind token is invalid. A client reads the known ones and **writes the foreign ones back
  unchanged** after them whenever it writes that row (web `StudyCard.keptSkipKinds`, `DeckSettings.keptCardTypes`).
- **A client** treats a card row that is readable but for a foreign kind as **protected, not counted**: it never
  reaches the card list (no plan, count, view or statistic sees it), no write replaces it, no new card takes its id
  (`sync/` "Reading rows"), and it is not part of the unreadable-rows notice. Its reviews still count as reviews of
  mode `vocab` for EXP and the streak (the review rule above).
- **Before contract 61** a card of an unknown kind, and a row whose `skipKinds` or `cardTypes` name one, were
  unreadable rows (`sync/` "Reading rows", #167): skipped, protected, counted in the notice. Such clients still behave
  so; nothing they do drops or rewrites the row.

## Burying (`burying.json`)

Card C is buried at `now` iff some other live card S of the same entry has a recorded review R (not replaced,
`events/review-replace.json`; a replacement keeps the target's `ts`, so a changed grade buries the same) with
`day(R.ts) === day(now)` (the learner's day, `docs/contracts/study-day/`) and `buries(S.kind, C.kind)`,
where `buries(a, b) = a in {reverse, cloze, listening, dictation, speaking} or b in {reverse, cloze, listening, dictation, speaking}` (the opt-in kinds). The four existing kinds never bury
each other; `read` is not opt-in, so it is buried by (and buries) only a reverse or cloze answer. Reviews of cards that no longer exist bury nothing; a card is never buried by its own reviews;
Again counts. Buried cards stay due, nothing is rescheduled; they leave the queue and the due counts before
any limit is applied. For virtual items the same rule yields keys `<kind>:<entryId>` for every kind
(also kinds without a card) that an answered sibling of another kind buries.

Case: `{name, now, today, cards: [{id, kind, entryId}], reviews: [{cardId, ts, day, grade}],
buriedCardIds, buriedKeys}`. `day` is precomputed so the fixture does not depend on zone rules.
Lists are compared as sets.

## Cloze (`cloze.json`)

One cloze card per entry (`c-cloze-<entryId>`). Per showing, nothing stored:

1. Candidates = the first 8 sentences of the entry in server order whose text is not blank (blank ones do not
   count towards the 8; a client segments at most these). Eligible sentences = the candidates whose text has at least
   one blank span.
2. Blank spans (code-point offsets, half-open) = the segmenter matches (`POST /api/segment`) whose
   `entries[].id` contains the entry id (for an entry whose written form has a Han character, a match whose text has
   none, such as はし for 橋, counts only when the entry is its first candidate, `entries[0]`: a later candidate is a
   homophone); if none, the non-overlapping leftmost occurrences of the written
   form and of every form text, longest first, except an occurrence lying inside a strictly longer segmenter
   match (中国 inside 中国人). All spans are blanked; the first span is the answer slot,
   the others show the same gap marker.
3. Shown sentence = `eligible[n mod len]`, n = the card's number of recorded reviews.
4. Answer = the code points of the first span.

Case: `{name, cardId, entry: {id, written, forms?: [{text}]}, sentences: [{id, hanzi}],
matchesBySentence: {"<id>": [{start, end, entries: [{id}]}]}, reviews: n, eligibleIds, shownId (null),
spans: [[s, e]], before, after, answer}`; `before`/`after` are arrays of strings and extra gaps `{"gap": true, "answer": "<that span's own text>"}`
(shown after the answer, so 食べて … 食べた keep their own forms).

## Typed answers in German

A keyboard without ä, ö, ü and ß (a Croatian one) writes them ae, oe, ue and ss, as German itself does where the
letters are missing. In a German workspace (`de`, any region) the typed answer of a reverse card, a cloze card in type
mode, a dictation card (`dictation.json`) and a sentence dictation (`dictation/check.json`) matches its answers with
that spelling too (`apps/web/src/lib/languages/typedSpelling.ts`): `Strasse` is right for Straße, `schoen` for schön.
A letter left out is still wrong (`uber` is not über). In a sentence dictation each word is typed one way or the other, not mixed (`fußgaenger` is not heard). A **reverse card** of a German noun also accepts the noun with
its article (`das Haus`), read from the entry's `article` reading (`das Haus, die Häuser`; `der/die See, …` gives
both), and only with the right one: `der Haus` is wrong, so the gender can be practised by typing it. Other languages
are unchanged.

## Typed answers in Russian (`typed-answers.json`)

The profile's `folding` (`languages/profiles.json`, #709) decides how a typed answer matches besides case; German's
`umlauts` is the section above. In a Russian workspace (`stress`, `yo`) the typed answer of a reverse card, a cloze card in
type mode, a dictation card and a sentence dictation needs no stress marks and is not judged by them (`молоко` is right
for молоко́, and so is `моло́ко`), and е is right for ё and ё for е (`еще` for ещё, `елка` for ёлка), as Russians write.
A Latin transliteration is never an answer (`moloko` is not молоко). What the card shows afterwards is the answer as
written: ещё stays ещё (plan ruling 8.10). Fixture: `typed-answers.json` (`answerKey` and the reverse card's grade,
and the dictation card's verdict and shown answer).

## Typed answers in Portuguese (`typed-answers.json`)

In a European Portuguese workspace (`folding`: `diacritics`, `ao1990`; #735, Portuguese plan ruling 8.6, owner answer
1; `languages/diacritics.json`) the typed answer of a reverse card, a cloze card in type mode and a dictation card is
right with a correction when it differs from the answer only in its accents, tilde or cedilla (`cafe` for café, `acao`
for ação, Brazilian `econômico` for económico, `bebê` for bebé): the card shows the answer as written, and a dictation
card marks the letters that differ. A spelling from before the 1990 agreement is right with a correction too (`acção`
for ação, `óptimo` for ótimo, `recepção` for receção). Either is wrong when it makes another word: when the typed form
is one of `others` (`avô` for avó, `e` for é, `a` for à, `tem` for têm, `facto` for fato), or when it has no marks at
all and the answer has a partner in `others` that differs from it only in its marks (`avo` for avó says neither).
Portugal writes the past tense's -ámos (AO1990 leaves it optional): `falamos` for falámos is right with a correction,
`falámos` for the present falamos is wrong. Case is ignored (`Janeiro` for janeiro). A Brazilian word is a different
word (`ônibus` for autocarro, `trem` for comboio, `registro` for registo: wrong).

`others` is what the card gathers when it opens (`slips.ts`): the curated minimal pairs of the answer
(`apps/web/src/lib/languages/minimalPairs.ts`: mostly inflected forms such as está, têm, pôde that headwords do not
show), the installed dictionary's headwords that differ from the answer only in their marks, and the headwords spelled
like one of its older spellings (`GET /api/search`, or the kept dictionaries); never the card's own entry, nor an entry
whose `variety` attr is `BR` or `pre1990` (a spelling of the same word). A search that fails leaves its part out: the
slip is then accepted with its correction shown. `slip` names the correction (`marks` or `older`); its label on the
card comes with the Portuguese cards (plan P8). The rules were reviewed by agents acting as native European Portuguese
teachers (`languages/REVIEW.md`).

## Typed answers in Korean (`typed-answers.json`)

In a Korean workspace (`folding`: `hangul`; #209, `languages/hangul.json`) the answer key is NFKC, so Hangul typed as
conjoining jamo (some input methods, text copied from a PDF) is the syllable blocks the dictionary stores, and spaces
are never judged: `공부 하다` is right for 공부하다, and the card shows the dictionary's spacing. A romanization is never an
answer (`saram` is not 사람).

## Word salad (`word-salad.json`)

The sentence a word salad card (kind `sentence`) shows is chosen per showing, nothing stored:

1. Candidates = the first 8 sentences of the entry in server order (the viewer's own first, newest first, then pack
   sentences, `dictionary/`) whose text is not blank: the cloze card's candidates.
2. Shown = `candidates[n mod len]`, n = the card's number of recorded reviews (0 for a planned card). A sentence the
   learner adds joins the candidates at the front (so the turn after it may repeat or skip one sentence: the rule
   stores nothing); a removed or retired one never breaks the card.
3. An in-session re-show of an Again card keeps the sentence of its first showing while it is still a candidate.
4. Only the word's **first** sentence card rotates (oldest `createdAt`, then lowest id). A later sentence card of the
   word, made for one saved sentence before contract 215 (the reader's "Save this sentence" made one per sentence,
   #279), keeps its own `sentenceId` while that sentence is a candidate, else it rotates as above.

A planned (companion) word salad card is created on its first grade with the shown sentence as `sentenceId`. Saving a
sentence (the reader, the entry page) makes no sentence card since contract 215 (`reader/saved-sentences.json`), and
removing one keeps the rotating card (`reader/README.md`, "Removal"); its `sentenceId` only records its first showing.

Case: `{name, sentences: [{id, hanzi}], reviews: n, fixedId?, shownId}` (`fixedId`: the re-show's or the pinned
card's sentence; `shownId` null: not eligible).

## Deck sessions (`deck-session.json`)

A deck session studies the cards of the chosen decks (`deckIds`) and kinds (`kinds`) with a session new-card
limit (`newLimit`) and review limit (`reviewLimit`). Level sessions follow their own plan
(`levels/character-level-queue.json`). `deckSessionPlan` (web: `lib/features/flashcards/session/cardFlow.ts`, with
`companions.ts`, `scheduler.ts` `queueCandidates` and `sessionQueue.ts`) returns `{queue, reserve, backfillLeft}`; `plans` cases pin
the ids of each, decoded by `apps/web/src/lib/features/flashcards/session/cardFlow.test.ts`. Inputs: zone `history`, `now`,
`language`, `cards`, `reviews` (`{cardId, ts, grade}`; event ids are given in list order, `mode` is the card's
kind), optional `vacation` runs, `limits` rows (`scheduler/`), `deckSettings` (deck id → enabled opt-in kinds),
`newRank` (entry id → frequency rank, the `orderNew` key of `frequency/`), `skip` and `offline`; `weights`
`"default"` is `default_w` (`scheduler/fsrs.json`).

1. **Nothing on a vacation day**: today inside a vacation run gives an empty queue and reserve.
2. **Session kinds**: `kinds` without `tone` unless the workspace language is Chinese (`zh`, `zh-*`, `zh_*`).
3. **Before the limits** leave: cards outside the session decks or kinds; cards **buried** today (an opt-in
   card of a word answered today, `burying.json`); a non-vocab card whose word's vocab card lists its kind in
   `skipKinds`; a reverse or cloze card without a vocab card of its word, or without a session deck (among its
   own decks) whose `deckSettings` enable its kind. They never use up a slot.
4. **Real cards** (`buildQueue`): due cards first, earliest due first, equal due by id; then never-reviewed
   cards in the order added (`createdAt`, then id) or by `orderNew` with the frequency key (ranked first by
   rank, unranked after them in the order added); admitted by the daily limits of `scheduler/` and the
   session limits (`daily-limits.json`).
5. **Companions** (virtual items, created on their first grade): for every vocab card in a session deck,
   oldest first (`createdAt`, then id), one item per selected companion kind it has no card of: `sentence`,
   `writing`, `tone`, then the opt-in `reverse`, `cloze`, `listening` and `dictation`. Never for a kind the word skips, a `kind:entryId`
   in `skip` (ruled out by the eligibility index, below), a kind buried today, or writing when the vocab card's
   `written` snapshot has no Han character (no snapshot: decided when shown). Character vocab cards (`entryKind: "character"`, a
   Chinese word written with one character such as 是, or a script lesson's character) get sentence, tone and the
   opt-in cloze as a word does, their writing card only from the learner day after their first review, and never
   reverse, listening, dictation or speaking. Opt-in kinds: only from a session deck that
   enables them, never for a word with a queued real card, **at most one per word, reverse preferred** (cloze
   when reverse cannot be planned, listening when neither can, dictation when none of the three can). Items are taken round-robin by kind (one of each kind per round, in kind
   order). **Offline nothing is planned** (a companion becomes a card by a row write; the offline outbox
   carries review events only).
6. **Budget and reserve** (the session queue below, over the real cards then the companions): companions are
   new cards. The queue holds the real cards, then the companions the session's new limit still admits (after
   the real new cards) and each deck's daily new limit allows; the new items (real or companion) the daily
   limits allow beyond the session limit are the **reserve**, in planning order, at most `backfillLeft` items.
7. **`backfillLeft`** = `backfillLimit(newLimit)` = `max(30, 2 · max(0, floor(newLimit)))`; `NO_LIMIT` with
   Study all.
8. **Study all** (`studyAll`): the session queue's rule — no session caps and no daily limits, not even the
   default 20/200.

`steps` cases replay the runner's two queue edits on a plan:

- `drop` (`dropItem`): an item that proved ineligible leaves the queue. A dropped **virtual** item frees its
  slot: the first reserve item is appended while `backfillLeft > 0` (which then decreases); a dropped real card
  frees nothing; an unknown id changes nothing.
- `bury` (`buryAfterAnswer`): after an answer at `index`, every later item of the same word (another card,
  not a re-show) that the answer buries (`burying.json`: either kind opt-in) is removed, each like a `drop`;
  `buried` counts them.

`eligible` cases pin `isEligible(kind, entry, ctx)`, decided when an item is about to be shown: vocab always;
sentence when a sentence resolved; writing when the word has Han characters with stroke data (`usableChars`)
and is not a character entry without glosses; tone when the workspace language is Chinese and a pinyin
reading parses as clean toned pinyin (tone marks, not numbers); reverse for a `word` entry with a gloss;
cloze when an eligible cloze sentence resolved; listening and dictation for a `word` entry with a gloss (as reverse; the
sound is checked when shown, below).

Ruling: the fixture pins the **plan** and eligibility, not which sentence a sentence card shows or how a
virtual item is graded — sentence choice and cloze are already pinned (`cloze.json`), grade suggestions are
deferred (spec D2) — cost: none.


## Eligibility (`eligibility.json`, #288)

Which companion cards an entry can make is decided **when the session is planned**, not when the card is shown, so
the counts (the study modal's "This session", the home widget, the session counter) only promise cards the session
shows. The rules are the show-time rules above (`eligible`), moved to planning. The route's answer
(`POST /api/study/eligibility`, `{entries: {"<id>": [kind]}}`) is `eligibility-api.json` (#419; Go:
`server/internal/api/contract_dictionary_test.go`; web: `apps/web/src/lib/api/eligibility.contract.test.ts`).

| Kind | Eligible when | Decided by |
|---|---|---|
| `sentence` | the entry has a sentence whose text is not blank (JavaScript `trim`) | server |
| `cloze` | one of the first 8 non-blank sentences has a blank span (`cloze.json`), with the server's segmenter (`POST /api/segment`, deinflection and lemma packs included: 食べた in a sentence counts for 食べる and the card blanks 食べた); a language the server cannot segment has no cloze | server |
| `tone` | a tonal language (`languages/`) and a pinyin reading that parses as clean toned pinyin (tone marks, no numbers or punctuation; a lone neutral `r` joins the syllable before it) | server |
| `reverse` | a `word` entry with at least one gloss | server |
| `writing` | a Han character of the written form has stroke data in an installed strokes pack (whatever its language), and the entry is not a `character` without glosses | server |
| `listening` | a `word` entry with at least one gloss (#135: graded on the meaning); whether the device can sound it is decided when shown | server |
| `dictation` | a `word` entry with at least one gloss (#229: the front shows the meaning to tell homophones apart); the sound is decided when shown | server |
| `speaking` | a `word` entry with at least one gloss (#136: the answer shows the meaning); the model sound and the microphone are decided when shown | server |

The sentences are those the viewer may see (the viewer's own, then pack sentences); the written form and readings
are the viewer's (their entry patch applied). Another user's sentences never count.

**Grammar key words.** An entry whose headword or one of whose forms is a key word of a grammar point the viewer has
learned in any workspace (a `lesson` run with `total > 0` and `100 · score ≥ 80 · total`, `grammar/README.md`
"Key words") answers neither `sentence` nor `cloze`: the point's review drills it. Cards of the word that exist stay.

**Route.** `POST /api/study/eligibility {"ids": [<entry id>, ...]}` (1 to 500 positive ids; duplicates once) →
`200 {"entries": {"<id>": ["sentence", "writing", "tone", "reverse", "cloze", "listening", "dictation", "speaking"]}}`, each list in kind order, every asked id
answered, an unknown entry with `[]`. `400 bad_request` for a malformed body or ids, `401` without a session, `429
rate_limited` while the user's segmentation slots (shared with `POST /api/segment`) are taken. No access tokens; not
cached by the service worker (an offline session plans no companions).

**Planning.** A client keeps the answers as an index per session. A companion is planned only when the index
lists its kind for the entry (`skip` in the deck-session cases:
the `kind:entryId` keys the index rules out). An entry the index does not know yet (not asked, or the request failed)
is planned as before and checked when shown. A card that still turns out unusable when shown (a pack removed since
planning) is dropped and the client removes the kind from the entry's index row; `dropItem` replaces a dropped
companion from the reserve, which holds eligible items only, so the counter never drops by more than the cards
removed. Entries are asked again after 10 minutes, and adding a sentence forgets the entry.

Case: `{name, entry: {id, language, kind, written, forms: [{text}], readings: [{type, value}], glosses},
segmentable, sentences: [{id, hanzi}], matchesBySentence: {"<id>": [{start, end, entries: [{id}]}]}, strokes, kinds}`;
`glosses` is the number of glosses; a sentence without `matchesBySentence` has no match; `strokes` are the characters
with stroke data. Go:
`server/internal/eligibility/contract_test.go`; web: `apps/web/src/lib/features/flashcards/session/eligibility.contract.test.ts`
(the same cases through the show-time rules).

## Session queue (`session-queue.json`, #175)

The admission every session shares: deck sessions (above), level sessions (`levels/`) and the counts (due/new
numbers, "left today"). Each lists its **candidates** in queue order its own way, `{cardId, deckIds, bucket}` with
`bucket` = `continuing` (due, already reviewed today), `review` (due) or `new` (never reviewed, or virtual); the
builder never reorders them. Web: `lib/features/flashcards/session/sessionQueue.ts` (`admitSession`, `buildSessionQueue`), decoded by
`apps/web/src/lib/features/flashcards/session/sessionQueue.test.ts`. Spec: `docs/superpowers/specs/2026-11-23-queue-builder-design.md`.

1. **Vacation day** (`vacationToday`): nothing is admitted; queue and reserve are empty, `left` is all zero.
2. **Caps**: `cap(x)` = `floor(x)` for a finite `x`, at least 0 (fixture caps such as `1.7` and `-2`); anything
   else is 0. **Study all** (`studyAll`) uses `noLimit` (1 000 000) for both caps and treats every deck as
   unlimited (`limitsOf` is not consulted, so the 20/200 defaults do not apply); nothing else changes.
3. **Admission**: `scheduler/README.md` "Limits" (`admit`) with those caps, the limit rows (`limits`: `workspace`,
   `decks`, `existingDecks` — `null` means every named deck exists) and today's `counts` (`newDone`,
   `reviewDone` per deck). `inSession` is that pass; `inAllowance` the same with no new-card cap (the review cap
   kept); `left` the pass with no session cap.
4. **Queue** = candidates in `inSession`, in order. **Reserve** = candidates in `inAllowance` and not in
   `inSession` (always new items), in order, at most `backfillLeft`.
5. **`backfillLeft`** = `noLimit` with Study all, else `max(30, 2 · cap(newLimit))`.

Case: `{name, vacationToday, studyAll, caps: {newLimit, reviewLimit}, limits, counts, candidates, expect: {queue,
inAllowance, reserve, backfillLeft, left: {reviews, new, unlimited, limitedOut}}}`.

Unreadable rows (`sync/unreadable-rows.json`) are not candidates: they are absent from the cards, planning writes
nothing, and a card created from a virtual item takes the next free id (`freshCardId`).

## Session mix (`session-mix.json`, #132)

The order of the card types inside a session, applied **after** the plan (deck sessions above, level sessions
`levels/`): it reorders the planned queue and never adds, drops or re-admits an item, so limits, caps, the
reserve and burying are unchanged. Web: `lib/features/flashcards/session/sessionMix.ts` (`mixSession`, `mixFlowQueue`), decoded by
`apps/web/src/lib/features/flashcards/session/sessionMix.test.ts`. Spec: `docs/superpowers/specs/2026-11-22-mix-card-types-design.md`.

- **Blocks**: the due block (a real card with a valid review) and the new block (never reviewed or virtual), each
  keeping its items; output `[...due, ...new]`.
- **Order** (the session setup's `typeOrder`, absent = `mixed`): `grouped` sorts each block stably by kind order
  (`vocab, sentence, writing, tone, reverse, cloze, read, listening, dictation`), incoming order inside a kind, then runs the spacing of step 4
  below with `gap = 1` (so a word is not back to back at a seam between two groups; vocab first applies); no seed.
- **Vocab first** (`vocabFirst`, deck sessions only): in the new block a non-vocab item may not go while a vocab
  item of its word is left in the block, so a new word's Recognise card comes before its other types. Items that
  may not go take no part in any step below (the counts `r` still count them). Level sessions leave it off: a
  character level gates new writing by learner day itself (`levels/README.md`).
- **Mixed**, per block of `N` items:
  1. position `p`: in the **due block** `p = i`, the item's 0-based index in the block (due order, so the most
     overdue cards stay early whatever their kind); in the **new block** item `j` (0-based, incoming order) of a
     kind with `n` items gets `p = ((j + 0.5) / n) * N` (the kinds spread evenly);
  2. `key = p + 8 * mixKey(seed, cardId)` (`MIX_SPREAD = 8`), or `key = p` when the block holds a single kind
     (its incoming order stays); sort ascending, ties by kind order, then `j`;
  3. `gap = typeGap(N)` = 1 if `N < 8`, 2 if `N < 16`, else 3;
  4. spacing, one item per step; `sep(word)` = items placed since that word's (`entryId`) last item, infinite if
     none, the due block's output counting for the new block. With `R` items left and `r` of a word's: the first
     item whose word has `2r - 1 >= R` and `sep >= 1` goes now; else, when `gap > 1`, among the items whose word
     has `r >= 2`, `sep >= gap` and `(r - 1) * (gap + 1) + 1 >= R - 2`, the first item of the word with the most
     left (strictly more wins, so ties keep the earliest); else, for `need = gap … 0`, the first item whose word
     has `sep >= need`.
- `mixKey(seed, cardId) = randomKey(seed)(fnv1a32(cardId))`: FNV-1a 32 over the UTF-8 bytes (offset `0x811c9dc5`,
  prime `0x01000193`, unsigned), passed to `randomKey` (`frequency/` new order: `seed | 0`, `id | 0`, the
  `0x9e3779b1`/`0x85ebca6b` mix, result `/ 2^32`). Doubles throughout; evaluate `p` exactly as written.
- `seed` is the session's seed, drawn fresh at every Start (the setup page and a deck's or level's Study button
  alike; the same one the random new order uses) and kept in the tab's setup, so a reload of the same session gives
  the same queue for the same items and the next session another one. A setup without a seed gets one drawn once
  per tab (`qinqin.study.sessionSeed`), never one per load.
- Never back to back, per block: when nothing was placed before the block, no two neighbours in it share a word
  whenever no word holds more than `ceil(R / 2)` of its `R` items. After a placed prefix (the new block after the
  due block) the same holds, the seam to the prefix included, when moreover the word placed last holds at most
  `floor(R / 2)` of them; otherwise the seam is best effort. Vocab first never breaks it (a word's vocab item can
  always go). When the gap cannot be met (one word's four types) the result is the deterministic best effort above.
- Unchanged: Again re-shows (`requeueAfterGrade`, after 4 other cards), reserve replacements (appended at the
  end), burying in the session (`bury` steps above: only when an opt-in kind is on either side).

Case: `keys`: `{cardId, seed, fnv, key}` (exact doubles); `gaps`: `{n, gap}`; `queues`: `{name, note?, seed, order,
vocabFirst, items: [{cardId, kind, entryId, review}], expect: [cardId]}` (`items` in plan order).

## Hints (`hints.json`, #215)

Optional help a learner asks for during a review instead of looking at the answer, on every card kind. Web:
`lib/features/flashcards/face/hints.ts` (`HINT_REGISTRY`, `readHintSettings`, `resolveHints`, `lowerForHints`, `applyHints`), decoded by
`apps/web/src/lib/features/flashcards/face/hints.contract.test.ts`. Spec: `docs/superpowers/specs/2026-11-26-hints-design.md`.

- **Hint kinds** (the registry, in the fixed order they are revealed in): `reading` (the entry's readings: kana,
  pinyin, zhuyin, romaji, on and kun), then `picture` (ready since #212: an entry
  offers it only when it has one, `hasPicture`: an images pack maps it, #216, and the Pictures visual aid is on,
  `aids/README.md`). A new kind is a new registry row with its own defaults; Starter mode
  (#214) uses the same kinds, rules and display, and replaces the modes of one card with `forced` ones (its stages).
- **The romanisation kind** (#284, last): with a romanisation hidden (`settings/README.md`, key `romanisation`), the
  `reading` kind offers only the readings that are shown (`hasReading`: at least one shown reading) and the hidden ones
  are the kind `romanisation` (`hasRomanisation`: at least one hidden reading), revealed after every other kind and
  counted like any hint. It is **derived, never stored** (`storedKinds` are the ones with a Settings row; `derived`):
  its mode on a card kind is `never` when the reading kind's is `never`, else `hint` (a forced `reading` mode decides it
  too); it does not apply to `tone` cards. Cases: `plans` (the romanisation cases) and `entries` (`hintsForEntry`).
- **Modes**, per hint kind and card kind: `always` (part of the front, shown from the start), `hint` (hidden until the
  learner asks), `never`. **Defaults** are the table `defaults` in the fixture: reading is a hint on `vocab`
  (Recognise), `sentence`, `reverse` (Recall) and `cloze`, always on `writing` (the writing card has always shown
  it), never on `tone` (there it is the answer: `notApplicable`); picture is a hint on `vocab`, `writing`, `tone` and
  `reverse`, never on `sentence` and `cloze`.
- **The written-form kind** (#135, registry order `reading, picture, written, romanisation`): `written`, the entry's
  written form, applies only to `listening` cards (whose front is the sound), default `hint`; an entry offers it when
  its written form is not blank and not one of its readings (`hasWritten`; a kana word has none: `writtenEntries`). On
  a listening card the reading is a hint too and the picture `never` by default (it would show the meaning). On a
  dictation card (#229) the written form is the answer (`notApplicable`); the reading is a hint, the picture `never` by
  default (the meaning is on the front), and a word whose written form is one of its readings offers no reading or
  romanisation hint there (`dictation.json` `hintEntry`). On a speaking card (#136) the written form is on the front
  (`notApplicable`), the reading is `always` by default (saying a word needs it; a hidden romanisation stays the derived
  hint) and the picture `never` by default.
- **Setting**: the workspace-settings key `hints` (`settings/`): `{<kind>: {<card kind>: <mode>}}`, written one cell at
  a time by merge patch. Read cell by cell: an absent cell, an unknown mode, a non-object member, an unknown kind or
  card kind is the default (never an error); a pair in `notApplicable` is `never` whatever is stored. Because it is a
  workspace setting it is synced with the workspace and part of a backup (a restore keeps unknown members).
- **Plan of one card** (`resolveHints`): for each registry kind in order, skip it when it does not apply to the card
  kind or the entry cannot offer it (`hasReading`: the entry has at least one reading; `hasPicture`), else its mode
  (`forced` over the setting) puts it in `always` or `onRequest`; `never` leaves it out. Cases: `plans`.
- **The control**: one Hint control per card, offered while `onRequest` has a kind left and the card is not answered.
  Each press reveals the next kind of `onRequest`, one at a time, in the fixed order. `always` kinds are on view from
  the start and are not counted. Web: a Hint button and the H key (Alt+H inside a text field, where H is a letter).
  Android implements the same control with its own widget.
- **Grade rule** (`lowerForHints(suggested, used)`, `used` = hints revealed with the control): with `used = 0`
  nothing changes; with `used >= 1` the suggestion goes down one step: Easy (4) to Good (3), Good (3) to Hard (2);
  Hard and Again stay, and no suggestion (a self-graded card) counts as Good and becomes Hard (2). A second hint
  lowers no further. The learner can still pick any grade; this
  only moves the suggestion. Cases: `grades`.
- **Recording** (`applyHints(result, used)`): the review's `meta.hints` is the card's own help count plus `used`
  (writing: stroke hints and shown strokes, where the stroke hints are the presses of the stroke-hint button plus one
  for every stroke hinted automatically after 3 misses on it (#287); sentence: the translation shown and giving up). The card's own help is
  not changed by this rule and, as before, does not lower the suggestion by itself. Cases: `results`.

Ruling (owner, 2026-11-26; replaces "capped at Hard") — a hint lowers the suggestion by one step, a card without a
suggestion counts as Good — a peek at a word the learner nearly knew no longer drops an Easy suggestion to Hard,
and Again and Hard are not lowered further — cost: where the suggested grade was Easy the learner still sees Good,
and the stored reviews of earlier builds (suggestion capped at Hard) are not rewritten.

Ruling: the control's hints lower the suggestion but the earlier in-card helps (stroke hint, translation, give-up)
keep their own suggestions — those were never part of the grade and changing them would shift every writing and
word-order suggestion in already-tested sessions — cost: a stroke hint still leaves the suggestion at Good.


## Read the sentence (`read-sentence.json`, #184)

A card kind the learner makes from one of their **own** sentences (one saved from the reader, `reader/README.md`
"Saved sentences", or any own sentence on the entry page): the sentence on the front, its meaning on the back. It is
separate from Word Salad (`sentence`), which keeps planning from dictionary and saved sentences (owner, 2026-11-26).

- **Making one** (`plan`, web `planSentenceSave` with kind `read`): the sentence is saved on the word's entry like a
  saved sentence (the same text is the same sentence) and a `read` card is added on it: in the decks (and with the
  `written` snapshot) of the word's canonical vocab card, or in General when the word is not in study. A vocab row
  that skips `read` saves the sentence without a card; a sentence that has its read card already gets nothing;
  characters and blank texts get nothing.
- **Opt-in per sentence:** nothing makes a read card but the learner. It is never a companion and has no
  eligibility row (#288). The study setup studies the kind unless `unchecked` lists it (`study/setup.json`), in deck
  sessions only; a client shows its type chip only when the selected decks hold such a card.
- **Shown** (`show`, web `readSentenceOf`): exactly the card's sentence; one that is gone or blank drops the item
  (no other sentence stands in). No hint kind applies (`hints.json` `notApplicable`).
- **The back** (`words`, web `unknownWords`): the translation (or none yet), the readings of the words not known
  yet, the source ("From *title*, chapter n", a link, `reader/sentence-sources.json`). The words: the sentence's
  segmenter matches with readings (`POST /api/segment`, `readings: true`), each with a reading, not a function word,
  whose first candidate is not known (`reader/word-states.json`, threshold 80, the index at the session's start),
  each entry once at its first place. Hidden romanisation hides a hidden type (`settings/romanisation.json`). A word
  of the sentence opens the normal look-up popup once the meaning is shown. Self-graded like vocab: no suggestion.
- **Translation** (`translation`, Go and web): typed by the learner or written by AI with the learner's own key.
  Cleaning: a white-space run (Go `unicode.IsSpace`) is one space, control characters (Cc) and U+FFFD go, the ends
  are trimmed; at most 400 code points (`too_long`); empty clears it. Stored on the sentence row; an AI-written one
  carries `translationAi: {provider, model}` (a typed one none).
  - `PUT /api/entries/{id}/sentences/{sentenceId}/translation {translation}` → 200 with the sentence; the caller's
    own live sentence on that entry only (a pack sentence, another user's, another entry's or a deleted one is
    404); 400 `bad_request` for a body that is not `{translation: string}`; 422 `invalid_request` for `too_long`.
  - `POST /api/entries/{id}/sentences/{sentenceId}/translation/ai` → 200 with the sentence and its `translationAi`;
    404 as above (checked before any call); the AI errors are the journal's (`no_key` 409, `in_flight` 409,
    `rate_limited` 429, ...; `auth/errors.json`); an empty or over-long answer is `bad_reply` and stores nothing.
    One provider call with the caller's key through the journal's limiter; the key is never logged or stored.
  - Both: signed-in users, no access tokens, not cached by the service worker.
- **Removal:** removing an own sentence removes its read cards (as its Word Salad cards). Deleting or moving a word's
  cards leaves its read cards; the deck page lists and removes them.

## Listening (`listening.json`, #135)

A card kind that plays a word and asks its meaning (owner, 2026-11-27). Web: `lib/features/flashcards/cards/listening.ts`
and `ListeningCard.svelte`, decoded by `listening.contract.test.ts`; Go: `server/internal/lexicon/homophones.go`
(`homophones_contract_test.go`).

- **Kind and ids:** `listening`, last in kind order; `c-listening-<entryId>`, `listening:<entryId>`,
  `companion:listening:<entryId>` (`card-ids.json`). **Opt-in per deck** (`deckSettings.cardTypes`), planned as a
  companion of a vocab card like reverse and cloze (at most one opt-in item per word, after reverse and cloze); it
  buries and is buried like them (`burying.json`); eligible for a `word` entry with a gloss (`eligibility.json`). The
  study setup lists it in `unchecked` when the learner switches it off (`study/setup.json`).
- **The front** is the sound only: a headword clip of the installed audio packs (`GET /api/audio/entries/{id}`, online
  only: recordings are not kept offline), else the device voice when the workspace's device-voice setting is on and
  the device has a voice for the language (`sound` cases). The voice says the written form, or on a Japanese card the
  pinned reading, else the first kana reading (`speakText` cases). The front plays once when the card appears; the
  learner replays it (button, `study.play`).
- **Hints:** the hint kind `written` (the written form, `hints.json`) applies only to listening, default `hint`; the
  reading is a hint too, the picture never by default (it would show the meaning). A hint lowers the suggestion as on
  every card.
- **Grade:** self-graded on the meaning, no suggestion. The answer shows the written form, the readings (hidden
  romanisation respected), the meaning and the homophones.
- **No sound** (no clip, and no device voice or the setting off): a planned companion is dropped when shown and ruled
  out for the session (`dropItem` replaces it from the reserve); a stored card says so, with why, and offers *Skip for
  now* (the item leaves the session, nothing is recorded, it stays due) besides the hints and the answer.
- **Counts:** reviews, EXP (10, the same as `vocab`, so a client that reads the mode as `vocab` counts the same),
  the streak, the heatmap and the optimizer; never mastery.
- **Homophones** (`GET /api/entries/{id}/homophones`, signed-in users, no access tokens): the live `word` entries of
  the entry's language (not the entry, with a live sense of an installed dictionary; a local pack's headwords only for
  a caller who may see them) with a reading of the language's sound type (`languages/` profile `readings`: pinyin,
  kana) whose **sound key** equals one of the entry's (`soundKeys` cases: NFC, lower case, no white space,
  apostrophes, hyphens or middle dots, Japanese katakana folded to hiragana; tone marks stay). Ranked: in a level list
  first (the lowest level first), then priority, then id; at most 8. `200 {"homophones": [{id, language, kind,
  written, readings, attrs, radicalId, glosses: [{dictionaryId, gloss}]}]}`; a language without sound readings
  answers `[]`; `401` without a session, `404 not_found` for an unknown entry. Dictionary readings, not the learner's
  entry edits.

## Dictation (`dictation.json`, #229)

A card kind that plays a word and asks the learner to type it (owner decisions 2026-11-27: 3 free replays, then each
counts as a hint; slow playback 0.75×). Web: `lib/features/flashcards/cards/dictation.ts` and `DictationCard.svelte`,
decoded by `dictation.contract.test.ts`.

- **Kind and ids:** `dictation`, last in kind order; `c-dictation-<entryId>`, `dictation:<entryId>`,
  `companion:dictation:<entryId>` (`card-ids.json`). **Opt-in per deck** (`deckSettings.cardTypes`), planned as a
  companion of a vocab card (at most one opt-in item per word, after reverse, cloze and listening); it buries and is
  buried like them (`burying.json`); eligible for a `word` entry with a gloss (`eligibility.json`). The study setup
  lists it in `unchecked` when the learner switches it off (`study/setup.json`).
- **The front:** the sound (the listening card's sources and rules, `listening.json` `sound` and `speakText`), played
  once when the card appears; *Play again* and *Slower* (or *Normal speed* with the slow setting on); the meaning (the
  first shown sense's glosses, as the reverse card) to tell homophones apart; a text field. Enter checks the answer,
  never while an IME composition is open. Without a sound there is no field: the listening card's no-sound rule applies
  (a planned companion is dropped, a stored card offers *Skip for now*).
- **Checking** (`normalise`, `check`): the written forms (written, forms, variants) are right (Good); the reading of the
  language's sound type (Japanese kana, katakana folded to hiragana; Chinese pinyin with tone marks or numbers, toneless
  pinyin is not a reading) without the characters is `reading` (Hard); anything else is wrong (Again, `meta.mistakes`
  1); nothing typed is self-graded. A card pinned to a reading accepts that reading only. **Marks** (`typedMarks`,
  `answerMarks`) compare the typed text with the closest written form character by character (`ok`, `extra`,
  `missing`); the back shows them with a text summary.
- **Replays** (`replays`, `result`): every play before the answer counts, the automatic first one included; the first
  play and `freeReplays` replays are free, each further one is a hint: the suggestion is lowered by the hint rule
  (`lowerForHints`, at most one step) and `meta.hints` counts them. Plays after the answer count nothing. Replay keys:
  P, Alt+P inside the field (`shortcuts/`: `study.play` is a `field: "alt"` shortcut since #229).
- **Speed** (`rates`): slow is 0.75 of each source's normal rate — a clip's `playbackRate` 0.75, the page's speech
  synthesis `rate` 0.75, the shell's QinqinSpeech `rate` 0.9 × 0.75.
- **Setting** (`settings`): the workspace-settings key `dictation` `{slow, freeReplays}` (`settings/README.md`): `slow`
  false unless a boolean, `freeReplays` 3 unless a finite number (rounded half up, clamped to 0–10).
- **Counts:** reviews, EXP 10 (as `vocab`, so a client that reads the mode as `vocab` counts the same), the streak, the
  heatmap and the optimizer; never mastery. Suspend (#302), practice sessions (#303) and leeches (#66) treat it as any
  card.
- **Clients from before contract 63** protect a dictation card as a foreign kind (contract 61) and keep `dictation` in
  `skipKinds` and `cardTypes`; clients before 61 count it as an unreadable row.

## Typed writing (`writing-typed.json`)

A writing card answered on the keyboard instead of the pad, for a learner who cannot draw (keyboard only, a screen
reader, low dexterity; the 2026-12-16 accessibility check, item 8). Web: `lib/features/flashcards/cards/writingTyped.ts`,
`WritingTyped.svelte` inside `WritingCard.svelte`, decoded by `writingTyped.contract.test.ts`.

- **The card:** the same kind, ids and prompt as a drawn writing card (the word with each character to write as a box,
  the meaning); a text field instead of the pad. Enter checks (never while an IME composition is open); the docked
  primary is *Check*, or *Show answer* while the field is empty. The typed card loads no stroke data itself, so a first
  character the pad could not load (offline, an evicted cache) is no dead end: the card offers *Type instead* then
  too. The session still offers a writing card only for characters with stroke data (eligibility), in either mode.
- **Checking** (`check`): the typed text and the card's written form, both normalised like a dictation answer
  (`dictation.json` `normalise`); only the written form the card shows is right, not a variant. Marks are dictation's.
  A character to write is a mistake when any of its places in the written form is marked missing.
- **Result** (`check[].expect.result`): right is Good (3); wrong is Again (1) with `meta.mistakes` the missed
  characters (at least 1); nothing typed is Again with `meta.hints` one per character, as *Show strokes* on each.
- **Setting** (`settings`): the workspace-settings key `writing` `{answer: "draw" | "type"}` (`settings/README.md`),
  anything but `"type"` is draw. A card switches with *Type instead* only before any drawn work counts (a stroke, a
  stroke hint, *Show strokes*, a finished character), and back with *Draw instead* only while nothing was ever typed
  (an input method's candidates show the characters); so no switch drops a hint or a mistake. The switch is not
  stored: a card shown again under Back opens in the setting's mode.
- **Counts:** as a drawn writing card (same kind and mode), the character mastery map included; a client that cannot
  type answers it by drawing.

## Speaking (`speaking.json`, #136)

A card kind that shows a word and asks the learner to say it, compare it with the model and grade themselves (owner
decisions 2026-11-30: recordings stay on the device unless the person turns on "Keep my recordings", also on the device;
the microphone is asked for only when a speaking card first needs it). Web: `lib/features/flashcards/cards/speaking.ts`,
`SpeakingCard.svelte` and `lib/speaking/` (#213: capture, pitch tracking, comparison), decoded by
`speaking.contract.test.ts`.

- **Kind and ids:** `speaking`, last in kind order; `c-speaking-<entryId>`, `speaking:<entryId>`,
  `companion:speaking:<entryId>` (`card-ids.json`). **Opt-in per deck** (`deckSettings.cardTypes`), planned as a
  companion of a vocab card (at most one opt-in item per word, after reverse, cloze, listening and dictation); it buries
  and is buried like them (`burying.json`); eligible for a `word` entry with a gloss (`eligibility.json`). The study
  setup lists it in `unchecked` when the learner switches it off (`study/setup.json`). A shared deck may carry it
  (`shared-decks/`).
- **The front:** the written form and the reading (hint rule above), *Play the model* (the listening card's sources
  and rules, `listening.json` `sound` and `speakText`; `study.play`), *Record* (asks for the microphone the first time,
  then records with a visible recording state; *Stop* ends the take, and a take stops by itself after 20 s) and *Play
  your recording*. Nothing plays by itself. **No model** (no clip, no voice) never drops the card: the learner records,
  plays back and grades; the front says why there is no model.
- **Done:** when a take ends, or with *Grade without recording* (always offered before a take, so a card without a
  microphone is never stuck). The answer then shows the pitch lines, one line of advice and the meaning. The learner can
  record again and play both after that.
- **Feedback** (`feedback` cases): `compare` is `model` when the model is a clip of the installed audio packs (its pitch
  can be tracked), else `self` (the learner's own line; a voice, AI or device, is not captured); `judge` is `tones` in a tonal language with a clean toned pinyin reading cut into its syllables (run-together pinyin
  with more tone marks than syllables is not judged) (each
  syllable against the spoken tones after sandhi), `accent` in a kana language with pitch-accent data (#182, the
  downstep), else none. **Advice** (`advice` cases): one line from the analysis, never a grade and no suggestion: the
  first wrong tone with what it sounded like; the tones or the accent right; compare the lines; hard to tell (a failed
  or unsure analysis); listen and grade yourself (nothing to compare).
- **Grade:** self-graded, no suggestion; hints lower nothing but count as on every card.
- **Recordings never leave the device:** a take is held in memory and dropped when the card leaves. With the device
  setting *Keep my recordings* (per user, in this browser; off by default) the last take of a graded speaking card is
  kept in the browser's storage (the first take of a word and its two latest, at most 40 MB) so the card can play *your
  first try*; turning the setting off or signing out deletes them. No route, no server storage, no backup member, no
  sync. Free shadowing elsewhere (*Say it* on a listening or dictation answer) keeps nothing and counts nothing.
- **Counts:** reviews, EXP 10 (as `vocab`, so a client that reads the mode as `vocab` counts the same), the streak, the
  heatmap and the optimizer; never mastery. Suspend (#302), practice sessions (#303) and leeches (#66) treat it as any
  card.
- **Clients from before contract 144** protect a speaking card as a foreign kind (contract 61) and keep `speaking` in
  `skipKinds` and `cardTypes`.

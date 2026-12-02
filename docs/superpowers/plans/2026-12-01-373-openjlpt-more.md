# #373 — data: more from OpenJLPT — word example sentences, grammar tags, short meanings (2026-12-01)

Issue #373 (moved into v0.10.0 by the owner, 2026-12-01; it feeds #375, the "watch out" line). Three more things from
OpenJLPT at the commit qinqin already pins (`0d1d3410bec90bd4098a7c72de820543cb4f707c`, release 0.3.0).

## Inputs read

- The builder brief, the v0.10.0 progress handoff (Lessons), `2026-11-27-v0.10.0-plan.md`, `handoffs/2026-11-29-v090.md`
  §8, the issue and its comment.
- `2026-11-30-openjlpt.md` (Tasks A and B: the pin, "credit both", the separate grammar pack, `sameAs`),
  `scripts/build-openjlpt-grammar.mjs` (its `readingFromFurigana`), `scripts/prepare-level-packs.mjs`
  (`OPENJLPT_SHA256` pins the vocabulary files), `plugins/data/{ja-grammar-openjlpt,jlpt-words,ja-sentences-tatoeba}`,
  `docs/sources.md`, `LICENSING.md`, `scripts/check-sources.mjs`.
- The sentences pack (`internal/sentences`), the dictionary import (`internal/dict`), the sense display rule
  (`docs/contracts/senses/`, `lexicon.DisplaySenses`, `senseDisplay.ts`), the card faces (`cardView.ts`,
  `CardGlosses.svelte`), the lookup popup (`EntryCard.svelte`, `entryDisplay.ts`), the Grammar list (`browse.ts`,
  `GrammarBrowse.svelte`), the sentence credit (`SentenceCredit.svelte`, `shareText.ts`), the card kinds that read an
  entry's sentences (`docs/contracts/cards/`: sentence, cloze, read).
- The OpenJLPT checkout, fetched from GitHub at the pinned commit into the scratchpad (never committed): `NOTICE.md`,
  `schema/{vocab,grammar}.schema.json`, `data/json/meta.json` (vocab 7,811: N5 674, N4 630, N3 1,659, N2 1,778,
  N1 3,070; 7,245 with examples), the vocabulary and grammar files.

## What

1. **Word example sentences**: a new sentences pack `ja-sentences-openjlpt` (OpenJLPT's Tatoeba examples, up to two
   per word, 13,718 sentences, 13,714 kept), each with its Tatoeba id as its credit, the kana reading from OpenJLPT's furigana only
   where OpenJLPT gives it, filed under the word by form **and reading**. Being a sentences pack, the sentences reach
   the entry page and the card kinds that read an entry's sentences: the sentence card (build the sentence: the word
   salad), the cloze card (fill the gap) and Read the sentence.
2. **Grammar tags**: OpenJLPT's topic tags on the lessons of `ja-grammar-openjlpt` (`tags`, a new optional lesson
   field), served on the lesson summaries and the lesson with the tags of the points they share (`sameAs`), a topic
   filter on the Grammar list and the tags on the lesson page; `grammar.PointTags` for #375.
3. **Short meanings**: a new dictionary pack `ja-glosses-openjlpt` (format `glosses-json`): Waller's English glosses
   as one short sense on the JMdict word, tagged `short`. The sense display rule shows a short sense first and folds
   the other dictionaries' senses behind "more" on cards and in the lookup popup; the entry page keeps every sense,
   JMdict in full.
4. Contract 84 (sentences pack format, the `glosses-json` format, the `short` tag rule, grammar `tags`), no migration.
5. Licences, notices, `docs/sources.md`, `LICENSING.md`, `ATTRIBUTION.md`, the Sources page (automatic: both packs are
   listed by type), wiki, release note line.

## Rulings

1. Ruling: the sentences are a pack of their own, `ja-sentences-openjlpt` (type `sentences`, CC BY-SA 4.0 for
   OpenJLPT's selection and furigana, the sentences CC BY 2.0 FR) — the sentences type already feeds the entry page,
   the sentence, cloze and read cards and the eligibility rule, so the issue's three exercise kinds use them with no
   new code path — cost if wrong: a pack id to rename (sentence cards keep the sentence row id, not the pack).
2. Ruling: credit with the Tatoeba id and page, no owner — OpenJLPT gives `tatoeba_id` only (no owner, no translation
   id), its NOTICE credits this way, and the issue's licence section asks for it; the Tatoeba exports (owners) cannot
   be fetched here — the credit line reads "Tatoeba #194412", linked to the sentence's page, which names its
   contributor — cost if wrong: owners can be added later from a Tatoeba export (Local follow-up 3); a sentence
   pack's `tid` becomes optional (a credit may name the sentence alone).
3. Ruling: a word group may carry a `reading`, and the import then resolves by form and reading
   (`BestWordReading`, as the level packs do) — OpenJLPT gives both; form alone would file 風 かぜ's sentences under
   the usually-kana 振り — cost if wrong: a group without `reading` behaves as before. Amended during execution:
   the build names the JMdict word OpenJLPT means (its `jmdict_id`, else form and reading, `prepare-jlpt-words.mjs`'s
   matching) as `jlpt-words` writes it (`listEntry`), with the bundled JMdict as a third input — OpenJLPT writes some
   words in kana that JMdict writes in kanji (あびる → 浴びる); on a full seed the words with no entry fell from 165 to
   11 meanings and from 148 to 7 sentence groups.
4. Ruling: the reading is OpenJLPT's furigana only where OpenJLPT gives it, parsed by the grammar build's
   `readingFromFurigana` (`{漢字|かな}` → kana; refused when the base text is not the sentence or kanji stay
   unread); without it the reading is empty and qinqin's own furigana applies where it does today — never romaji
   (hidden romanisation: OpenJLPT's romaji is not read at all) — cost if wrong: a rebuild.
5. Ruling: a Tatoeba sentence two packs give the same entry shows once — `ForEntry` and `TextsForEntries` keep, of
   the entry's pack sentences with the same credit id, the one with an owner, else the first (2,820 of OpenJLPT's
   sentences are also in `ja-sentences-tatoeba`, 1,767 under the same word) — the cards, the cloze order and the
   eligibility rule read the same list — cost if wrong: a sentence card made on the hidden twin still resolves by id;
   the data package of each pack keeps its own rows (the web reads sentences from the API only).
6. Ruling: short meanings are a dictionary, `ja-glosses-openjlpt` (format `glosses-json`, `glosses.json`
   `{"entries": [{"word", "reading", "glosses"}]}`), attached to the existing word entry (form and reading, never a
   new entry; unknown words skipped and reported), one sense per line tagged `short` and `reading:<kana>` — a
   dictionary is how the app already credits, hides, orders, uninstalls, syncs and packages glosses; a levels or
   sentences pack would need its own gloss path — cost if wrong: a new format to keep (no migration, no table).
7. Ruling: a glosses pack imports after every other dictionary (seed order: its type's rank, then attaching formats
   last, then path) — it attaches to JMdict's entries, and `ja-glosses-openjlpt` sorts before `jmdict` by path — cost
   if wrong: installed from Settings → Data before JMdict, it reports every word unknown (reinstall it).
8. Ruling: the sense display rule gains a `short` class — a sense tagged `short` gives a short unit (its unmarked
   glosses), shown before every other unit; when an entry has a short unit, every other unit is folded. Cards show the
   short meaning with "Show n more meanings"; the popup shows it with "Show more senses"; the entry page shows every
   unit (it ignores folding), JMdict in full; the one gloss of server lists is the short one; search hits keep the
   first gloss of each dictionary (only sensitive units are skipped there). A pinned reading drops a short sense of
   another reading, so the card falls back to JMdict — cost if wrong: one fixture and two implementations to change;
   a learner who wants JMdict on cards hides the dictionary (next ruling).
9. Ruling: a dictionary the workspace hides gives no short unit in the popup (its `short` tag is ignored there), so
   hiding `ja-glosses-openjlpt` restores the full JMdict popup; cards do not read the hidden set today and fold as
   the rule says — cost if wrong: cards ignore the hiding, as they do for every dictionary.
10. Ruling: tags are OpenJLPT's controlled vocabulary, carried only in `ja-grammar-openjlpt` (the lesson field is
    generic: 0–10 tags `^[a-z]+(-[a-z]+)*$`, at most 40 characters); `ja-grammar` stays tag-free and CC BY 4.0 — a
    `ja-grammar` lesson is found by the topic filter through the points it shares (`sameAs`, either direction):
    the server serves on each summary `tags` = its own, then those of the installed lessons teaching the same point —
    this is how the tags "strengthen" the links without copying them into the CC BY pack — cost if wrong: a summary
    field whose meaning changes.
11. Ruling: `sameAs` links are not changed by the tags — `overlaps.tsv` stays the curated source (ja-grammar has no
    tags, so nothing compares automatically; the tags reach ja-grammar's lessons through the links instead); the
    rebuilt pack was checked to differ from the committed one only by `tags` (526 lessons, 328 links as before) —
    cost if wrong: none (no link moves).
12. Ruling: tag labels are qinqin's own words in the catalogues (`grammar.tag.<id>`, en/de/ja, reviewed), an unknown
    tag shows its id with spaces — the 70 ids are single English words, the labels are translations — cost if wrong:
    70 strings to re-review.
13. Ruling: `grammar.PointTags(ctx, db, language)` returns the tags per point (`<packId>:<lessonId>`) with the
    `sameAs` partners' tags merged, the same rule as the summaries — #375 matches a journal correction to a point
    through it without reading lessons — cost if wrong: an internal function to change.
14. Ruling: no new route, no new table, no migration; contract 84 — the answers gain fields (`tags`), the pack formats
    gain an optional field, a format and a sense tag — cost if wrong: the orchestrator renumbers.
15. Ruling: one build script, `scripts/build-openjlpt-words.mjs`, writes both word packs from the vocabulary files
    `scripts/prepare-level-packs.mjs` already pins (`OPENJLPT_SHA256`), refuses other input, never runs anything from
    the checkout, and `--check` compares byte for byte; the grammar build adds `tags` from the pinned grammar files —
    cost if wrong: a re-pin edits the pins by hand.
16. Ruling: sentences the teacher review finds wrong or unsuitable are left out by Tatoeba id
    (`scripts/openjlpt-words/skip.tsv`, CC BY 4.0, ids and reasons only), never edited — both teacher agents flagged
    the four (a translation that teaches a wrong meaning of しょうがない, an aphorism, a slangy long sentence, a rare
    sense of 通り); the build refuses a stale line — cost if wrong: four sentences fewer.
17. Ruling: a translation prompt takes one row per Tatoeba id whole, the credited copy first — `MIN()` per column could
    pair OpenJLPT's English (another translation) with the Tatoeba pack's translator — cost if wrong: none (a query).
18. Ruling: Waller's short meanings ship as the issue asks, although the teacher sample found about 7 of 30 incomplete
    or dated ("うまい: delicious" with a 上手い example) — both reviewers: fit to ship with JMdict one tap away; the
    readings had no error in about 95 checked — cost if wrong: the rule's folding is one place (`DisplaySenses`, both
    clients) and a learner can hide the dictionary; a larger review is Local follow-up 5.

## Tasks

1. Plan (this file).
2. Build: `scripts/build-openjlpt-words.mjs` (+ test first), the grammar build's `tags`, the two new packs, the rebuilt
   `ja-grammar-openjlpt`.
3. Server, sentences: optional `reading` on a group, optional `tid`, same-credit dedupe (tests first).
4. Server, dictionaries: format `glosses-json`, its import, the seed order (tests first).
5. Senses: the `short` class in the fixture, Go and web (tests first); search hits; chips; the popup's hidden set.
6. Server, grammar: `tags` on lessons (schema), summaries and lesson view with partner tags, `PointTags` (tests first).
7. Web: the credit "Tatoeba #id"; the Grammar topic filter and the lesson page's tags; strings (en, de, ja, notes).
8. Contract 84, docs (sources, licensing, packs README, wiki, NEXT), check-sources; bundled-pack tests.
9. i18n review (two native-teacher reviewers per language), gates.

## Local follow-up

1. `qinqin seed` on a real database with the full bundle: the two new packs import after JMdict, counts as recorded
   below, a second seed writes nothing; the Sources page lists both.
2. A phone (and the Android shell): a Japanese card's back and the reader popup with the short meaning and "more";
   the Grammar topic filter at 360 px.
3. Optional: owners for the OpenJLPT sentences from a Tatoeba export (downloads.tatoeba.org is not reachable here).
4. Report upstream (OpenJLPT, Tatoeba): the sample's glosses うまい, 通り, 自身, 還元, 担う, 改札, 揃い (incomplete,
   dated or not the examples' sense) and translations 今年 #171289, サボる #98198, しょうがない #172502 (left out), 日時
   #185314; the sentences left out (`skip.tsv`).
5. A larger teacher or owner review of the short meanings (the sample of 30 found about one in four weak); if the rate
   holds, consider not folding JMdict behind them on cards.
6. qinqin's own furigana on sentences without OpenJLPT's reading (the sample: 金色 きんいろ, 奴等 やつら, 行われた
   おこなわれた, １足 いっそく, 考えだした) — a check of the reader's furigana, outside this issue.

## Execution record

- **Input**: OpenJLPT fetched from GitHub at `0d1d3410bec90bd4098a7c72de820543cb4f707c` into the scratchpad (never
  committed); the existing grammar build reproduced its pack byte for byte from it before any change; the vocabulary
  files match `OPENJLPT_SHA256`.
- **Build** (`node scripts/build-openjlpt-words.mjs --openjlpt <dir>`, then `--check`: current): 7,811 words (N5 674,
  N4 630, N3 1,659, N2 1,778, N1 3,070 = OpenJLPT's `meta.json`), 7,245 with examples; `ja-sentences-openjlpt` 13,714
  sentences under 7,244 words (4 left out), 10,514 with OpenJLPT's furigana as the reading (every furigana given
  parsed); `ja-glosses-openjlpt` 7,811 lines; filed under JMdict words 7,797 by `jmdict_id`, 1 by form and reading, 13
  as OpenJLPT writes them. Grammar: 526 lessons tagged (1–3 tags, all 70 of OpenJLPT's vocabulary), the rebuilt pack
  differs from the committed one only by `tags` (sameAs 328 unchanged). Byte-identical on a re-run.
- **Seed** (the built binary in the scratchpad, `--packs` with jmdict, both new packs, ja-sentences-tatoeba and the two
  Japanese grammar packs): `ja-glosses-openjlpt dictionary 7687 entries, 7763 senses (11 words with no dictionary
  entry skipped)`; `ja-sentences-openjlpt sentences 7 unknown words skipped`; the glosses import after JMdict
  although they sort before it. A third seed wrote nothing (row counts and `max(updated_at)` of senses, sentences and
  entries unchanged). 1,874 (entry, Tatoeba id) pairs are given by both sentence packs; the API lists each once.
- **Test first**: the build tests (`build-openjlpt-words.test.mjs`, the grammar build's tag cases, the skip list and
  the JMdict filing) failed before the code; Go `TestGroupReadingPicksTheWordWithThatReading`,
  `TestSentenceIDAloneIsACredit`, `TestSameTatoebaSentenceShowsOnce`, `TestGlosses*`, `TestSeedOrderIsPinned` (the
  glosses pack), the four `senses/display.json` cases (Go and web), `TestListGlossesWithAShortSense`,
  `TestExampleRequestKeepsGlossesFoldedBehindAShortSense`, `TestTags`, `TestTagsFollowTheSamePoint`,
  `TestTatoebaPromptPrefersTheCreditedCopy`, web `browse.test.ts` (topic filter), `entryDisplay.test.ts` (short
  sense, hidden dictionary, chip) and `SentenceCredit.dom.test.ts` failed first. Written after the code: the bundled
  pack tests (counts of the committed packs), `cardView.test.ts`'s short-meaning case (it passed at once: the card
  uses the shared rule), `topics.test.ts`, the `GrammarBrowse`/`LessonView` DOM tests and the phone-width spec.
- **Reviews**: two native-German and two native-Japanese teacher agents (`claude -p --effort high --tools ""`) on the
  73 new strings — applied as recorded in `docs/i18n/{de,ja}/REVIEW.md` (de: Satzthema, Hervorhebung, Ausmaß,
  Hinzufügung, Bereich, Einschränkung (nur), Tendenz, Erinnern; ja: 可能, 動作の完了, やり方, 時間, 丁寧な表現, 付加; not
  applied: ja 分類 for トピック and the 希望/願望 swap, de Demonstrativa and the Anschein hint); two native-Japanese
  teacher agents on a 30-word sample of the sentences, readings and short meanings: readings without error, both "fit
  to ship", four sentences left out (Ruling 16), the rest in Local follow-up 4–6.
- **Gates** (final state): Go `gofmt` clean, `go vet` clean, `go test -p 2 ./...` 77 packages ok, the one failure the
  known environment-only `internal/ai` `TestHostnameResolvingToEmbeddedFormIsRefused` (no IPv6); web `npm run check`
  0 errors, `npm run build` ok, vitest 928 files / 18,250 tests passed (3 skipped), e2e 209 passed, 1 skipped (the
  phone-width topic test in en, de, ja); repo root `node --test scripts/*.test.mjs` 293 passed,
  `gen-api-docs --check` and `check-sources` ok, no conflict markers.

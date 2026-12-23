# Korean topic labels: how they were made, and the review still to come (#209, plan K13)

`server/internal/topics/labels/ko.json` gives the 11,613 beginner and intermediate entries of `ko-words` their topics
(the 49 themes of `docs/contracts/topics/topics.json`), so a Korean course can fill its units by theme. Built by
`node scripts/build-topic-labels.mjs` from the batches in this folder and the two tables beside it; the agent step is
`scripts/topic-agents.mjs` (`plan ko` / `run ko <stage>` with `--ko <dir>`, a directory with the unpacked `ko-words` and
`krdict-en` packs). **CC BY-SA 2.0 KR**, the licence of the Basic Korean Dictionary they are adapted from
(`scripts/topics/NOTICE.md`, `LICENSING.md`).

**Not yet reviewed by teacher agents or by a person.** Every label has review state `suggested` (confidence 0.40,
`by: ["ko-labeller"]`) and the file says `humanReviewed: false`. The project's rule for topic labels is two teacher
agents and an adjudicator; that review has not been run on these labels.

## The words

- The entries of `ko-words` (the Basic Korean Dictionary, 한국어기초사전, NIKL, export of 2026-06-19) whose own learner
  level (`attrs.level`) is beginner (2,545) or intermediate (9,068), in level then dictionary order, each keyed by its
  entry key (`krdict:<id>`, `krdict:<id>/<written>` for a phrase), the key the course fill passes to `TopicsForKey`.
  Homographs are separate entries and labelled apart (사과 the apple is food, 사과 the apology greetings).
- Labels are whole words: no sense rows and no reading.
- With `ko-levels` (Beginner and Intermediate, 10,292 rows) every row resolves to a labelled entry
  (`node scripts/topic-coverage.mjs --ko <dir>`: 100.0 % of both levels).

## How the topics were chosen

1. **The tables.** krdict gives 10,634 of the entries a semantic category (`attrs.category`, such as `식생활 > 과일`)
   and 29 more only a krdict topic (`attrs.topic`, a situation such as `음식 주문하기`). `../ko-categories.tsv` maps each
   of krdict's 144 categories (a row may be for one part of speech: an adverb of `개념 > 정도` is `function`, the
   category's other words `qualities`) and `../ko-krdict-topics.tsv` each of its 80 topics to topics of the list. A
   word with a category takes the category's topics; the krdict topic is used only for a word without one (it is
   given to fewer words, and loosely). A category or topic the tables lack stops the build.
2. **The words the tables leave bare** (958: affixes, auxiliary verbs, phrases and some nouns and verbs with neither)
   were labelled by `ko-labeller` from the word, its part of speech and its `krdict-en` meanings; affixes, endings and
   auxiliaries are `function` unless their meaning belongs to a theme (남- people, -가 歌 arts).
3. **Overrides.** `ko-labeller` read every beginner word's table label and replaced 764 of them (and one intermediate
   word, 사과 the apology); each override's note says what the tables gave. krdict gives one category per entry, so a
   word with many senses can carry the category of a minor one: 듣다 "hear" has the weather's, 손가락 "finger"
   cooking tools', 고치다 "repair" treatment's. Common sources of overrides: verbs of motion (가다, 오다, 나가다:
   movement, not actions), days and months (calendar), seasons (weather and time), sports words krdict files under
   leisure (sports), greetings and thanks (greetings), and words whose category is a whole field (사회 활동, 태도).
4. Result: 9,890 labels straight from the tables (1,688 beginner, read and kept; 8,202 intermediate, not read one by
   one), 958 written by the labeller, 765 overrides.

## What the review should look at

- The **intermediate table labels** were not read word by word. A random read of 120 labels found most right, with
  the usual faults of a category taken whole: an investment filed with shopping (경제 행위 → money, shopping), a meal
  ticket with school, a word of a minor sense's field.
- Second topics from the tables are sometimes loose (`city` beside every shop, `people` beside every job title).
- Phrases (`krdict:<id>/<written>`) and affixes were labelled from short or romanised `krdict-en` glosses.

The review can run as for the other languages, once the teacher agents and the adjudicator are added to `reviewers.json`
(`ko`) and to each batch's `reviewers` (`a`, `b`, `c`): `node scripts/topic-agents.mjs run ko a --ko <dir>` (and `b`, then `c`)
shows each word with the whole suggestion (the tables' and the labeller's) and writes the teachers' answers into the
batches; the build then gives `confirmed`, `changed` or `adjudicated` labels, and this file, the attribution in
`reviewers.json` and the docs that say "not yet reviewed" change with it.

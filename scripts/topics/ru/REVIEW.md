# Russian topic labels: teacher review (#723)

`server/internal/topics/labels/ru.json` gives 1,244 Russian words their topics (the 49 themes of
`docs/contracts/topics/topics.json`), so the Russian course (R16) can fill its units by theme. Built by
`node scripts/build-topic-labels.mjs` from the batches in this folder; the agent step is `scripts/topic-agents.mjs`
(`plan ru` / `run ru <stage>` with `--ru <russianpacks build>` and `--cache <dir>`), the coverage report
`node scripts/topic-coverage.mjs --ru <russianpacks build>`. CC BY-SA 4.0 (keyed to OpenRussian's words, adapted in
part from OpenMoji's groups; `scripts/topics/NOTICE.md`). **Reviewed by agents acting as native-speaker teachers of
Russian, not yet by a person** (`humanReviewed: false`).

## The words

- **A1–B1 of `ru-levels`** (OpenRussian's levels with the reviewed placements, #718): 1,057 rows, which are 1,054
  `ru-words` entries. A row is the first entry of its written form, as the server resolves a level row (ruling R5b.2),
  so the rare twin of a homograph (пи́сать, ле́карство, по́мочь, просы́паться, ужи́н) is the same card as the common word
  and is labelled with it.
- **The other levelled words that have a picture**: 190 (B2 43, C1 71, C2 76). Russian has no picture mapping yet, so
  `topic-agents.mjs` runs the picture matcher on every `ru-levels` word with OpenRussian's English meanings and CLDR 49's
  Russian emoji names; a matched OpenMoji picture's group (`openmoji-topics.tsv`) is shown to the agents as a hint (289
  of the 1,244 words have one). A verb's meanings get "to" in front for the matcher, so a verb never takes a thing's
  picture (выноси́ть "bear", кача́ть "rock" did before that rule). Every one of these words is teacher-reviewed; none has
  basis `picture`, and nothing is written to the images packs' maps.
- The agents read each word's stressed form, part of speech, and OpenRussian's English and German meanings
  (`openrussian-en`, `openrussian-de`, with the meaning corrections of `gloss-overrides.tsv`). Labels are whole words:
  no sense rows (a Russian word's senses come from its meaning pack, so a sense number would name another meaning in an
  English and a German workspace); a word with two common meanings in different themes gets both topics in `t`.
- Inputs of this round: the OpenRussian export at `50e210c`, `ru-levels` from the export pinned in `levels-pin.json`
  (the CSV checked against its SHA-256), both built locally with `server/tools/russianpacks` at the commit of this PR's
  base (2026-12-21).

## Who reviewed

`claude -p --effort high`, no tools (plan §4; `scripts/topics/reviewers.json`):

- `ru-labeller`: a lexicographer and teacher of Russian as a foreign language (РКИ), suggests the topics;
- `ru-teacher-1`: a native Russian speaker from Moscow, fifteen years teaching РКИ to adults at ТРКИ A1–B1, strict
  about stress, ё and register, builds theme-based units;
- `ru-teacher-2`: a native Russian speaker from Saint Petersburg who grew up partly in Germany, teaches Russian to
  German- and English-speaking adults at A1–B1 and writes graded readers; checks the English and German meanings and
  false friends;
- `ru-adjudicator`: the head of an РКИ department who designs its A1–B1 curriculum; decides where the teachers differ.

## Round 1 (2026-12-21): every word

Nine batches of up to 150 words. The two teachers reviewed every suggestion independently (teacher 1 changed 53,
teacher 2 changed 61); the adjudicator decided the 45 words where they differed.

- **Outcome:** 1,170 confirmed by both (confidence 0.95), 29 changed the same way by both (0.90), 44 adjudicated to one
  teacher's version (0.80), 1 adjudicated to the adjudicator's own (0.70: схе́ма → transport, science, for схема метро).
  The notes of every changed or adjudicated word are in the labels file.
- **Changes, by kind:** the unit a learner first meets the word in comes first (и́мя, фами́лия, рад, норма́льно, до́брый:
  greetings; по́чта: city; дорого́й: shopping with дешёвый; война́: society before law); common set phrases add a unit
  (выходи́ть замуж: family; сесть в автобус: transport; скорая по́мощь: health; дома́шнее задание: school; пара as a
  university class; плюс пять: weather); rare, literary or register-marked senses do not choose a topic (ме́сяц as the
  crescent, пра́вый as right-wing, па́пка "daddy", лицо́ as a legal person, the vulgar senses of член); false friends
  caught (фами́лия is a surname, not Familie; горя́чий is not hot weather, which is жа́ркий); loose associations dropped
  (улыба́ться: feelings, not body; дракон, чудо́вище: arts and culture, not animals; ку́ра: food first, as in кура-гриль).
- **Not applied (adjudicator):** пока́ and сюда́ as function words (kept in greetings and position, where they are
  taught); слово in communication (its "promise" sense is B1+); кабинет as a home study (rarer than an office or a
  doctor's room).

## Round 2 (2026-12-21): the whole result

The adjudicator read all 1,244 labels grouped by their first topic, asked for blocking points only (a word in a clearly
wrong unit, a plainly wrong or missing first topic), with common slang counting as a normal meaning and vulgar or rare
meanings choosing no topic (owner, 2026-12-21). **Blocking left: none** (`{"none": true}`).

## Coverage

`node scripts/topic-coverage.mjs --ru <build>` on the build above: A1 131/131, A2 408/408, B1 518/518 rows have a topic
(100 %), each row counted through the entry it resolves to, as the course fill reads the labels (`TopicsForKey`).
`scripts/topic-coverage.test.mjs` checks in CI that every word of the batches has a label keyed to its `ru-words` entry
(`ru-levels` is not in git, so the per-level floor runs only where a build is at hand).

## Follow-ups

- When `ru-levels` or `ru-words` change (a new export, new placements), `plan ru` adds only the words no batch has;
  existing labels stay. A word whose key changed (a stress correction changes its key) needs its old item dropped by
  hand and the new one labelled.
- A Russian picture mapping for the images packs (with its own picture review, #274) would let the build add
  picture-basis labels for words outside the levels; nothing here depends on it.
- The owner's check (plan §6): the course units the labels fill.

## Course follow-ups (2026-12-22)

The course review's follow-ups (`server/tools/russianpacks/REVIEW.md`, "Course follow-ups and aspect partners"), read by
the same two teachers and the adjudicator with the units filled before and after: `round2` lines in batches 1, 3 and 4
put city first for суперма́ркет (the a1-town text), the four direction words and поли́ция, food first for счёт (the money
unit's room goes to рубль) and shopping first for креди́тная ка́рта; спра́ва is keyed as an adverb (`pos-overrides.tsv`).
Batch 10 labels the words that `levels-overrides.tsv` round 3 brings into ≈ A1–A2: о́зеро, приро́да, живо́тное, до́лжен
(the builder's draft as the suggestion; both teachers agreed).

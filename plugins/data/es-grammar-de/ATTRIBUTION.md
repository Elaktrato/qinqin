# Spanish grammar explained in German (Spain, ≈ A1–B1)

Grammar lessons for the Spanish of Spain, with the explanations, the summaries and the translations of the example
sentences in German, for German speakers who learn Spanish. 102 lessons: 11 sounds-and-spelling lessons (the level
"Laute und Schreibung") and 91 grammar lessons in three levels (≈ A1 33, A2 30, B1 28), each with 4–8 example
sentences that also make the fill-the-gap exercises and, where the word order is fixed, the word-order exercises. They
are the lessons of `es-grammar` (explained in English), lesson for lesson, written again for German speakers, with
the same Spanish examples, gaps, wrong answers, `noOrder` and readings: the explanations compare Spanish with German
(gender, sein for ser and estar, du, ihr and Sie for tú, vosotros and usted, the German Perfekt and Präteritum, the
Konjunktiv, verb-final word order) and name the traps German speakers fall into. One explanation language per pack.

## Authorship and licence

- Author: written for qinqin (#207). An AI model (Claude, Anthropic) wrote the lessons from the reviewed lessons of
  `es-grammar`. Agents acting as native German speakers who teach Spanish or edit course books reviewed every lesson
  against its English source, and an adjudicating agent decided every point, in rounds until no blocking point was
  left (`REVIEW.md`). The Spanish was reviewed in `es-grammar` (its `REVIEW.md`) and was not changed here. Nothing was
  copied or paraphrased from a textbook, a website, an Instituto Cervantes publication or a published grammar list.
- **Reviewed by agents acting as native-speaker teachers, not yet by a person.** The Sources page says so (the
  manifest notice). Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

As in `es-grammar`: the choice of grammar points per level and their order are qinqin's own, the levels are estimates
("≈ A1" to "≈ B1"), and no Instituto Cervantes list was used.

## How it is built

- The source is `authored/<level>-part-<x>.json` and `authored/sounds.json`, the same rows, row labels in German (they
  only name the row in `COVERAGE.md`) and lesson ids as `es-grammar`. Build `es-grammar` first, then
  `node scripts/build-grammar-pack.mjs --pack es-de`; the build refuses a lesson `es-grammar` does not have. Never edit
  `lessons.json` by hand.
- The two packs do not name each other as `sameAs`: the Grammar page shows a lesson whose `sameAs` names a row of the
  same level only inside that row, which would hide this pack.
- IPA readings, the sounds-and-spelling lessons, cloze gaps and `noOrder` follow `es-grammar`'s rules (its
  `ATTRIBUTION.md`); the sounds lessons compare the Spanish sounds with German ones.

## Conventions

- Spanish: as in `es-grammar` (the Spanish of Spain, today's RAE spelling; Latin American forms only in the
  explanations, labelled as Latin American).
- German: standard German, current spelling; the learner is addressed with du; consistent terms (Substantiv, männlich
  and weiblich, Akzent for the written accent ´, which Spanish calls tilde); the tenses and moods by their Spanish names
  (das Perfecto, das Indefinido, das Imperfecto, der Subjuntivo), with the German term the first time in a lesson; tú
  is translated du, vosotros ihr, usted and ustedes Sie.

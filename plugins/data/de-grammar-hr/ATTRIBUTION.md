# German grammar explained in Croatian (≈ A1–B2)

Grammar lessons for German, with the explanations, the summaries and the translations of the example sentences in
Croatian, for Croatian speakers who learn German. 109 lessons in four levels (≈ A1, A2, B1, B2), each with 4–8
example sentences that also make the exercises (fill the gap, word order). This file records what the pack is, how
it was made and the conventions it follows.

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the lessons from a syllabus of grammar points
  the project chose, and a second, independent AI review pass (prompted as a Croatian-speaking teacher of German)
  checked every explanation, sentence, translation and exercise answer and fixed what it found. Nothing was copied
  or paraphrased from a textbook, a website or a published grammar list.
- **Not reviewed by a native speaker or a teacher.** The Sources page says so (the manifest notice). Corrections are
  welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

The CEFR (Common European Framework of Reference for Languages) describes what a learner can do at each level; it
publishes no grammar list. The choice of grammar points per level and their order are qinqin's own; the levels are
estimates ("≈ A1" … "≈ B2"). No German levels pack exists, so the levels carry no level badge.

## How it is built

- The source is `authored/<level>-part-<x>.json`, one fragment per half level (the syllabus row, an English label
  and the lesson). `node scripts/build-grammar-pack.mjs --pack de --complete` validates the fragments and writes
  `lessons.json` and `COVERAGE.md` (the row-to-lesson table). Never edit `lessons.json` by hand.
- German examples have no `reading`. A cloze gap (`focus`) is whole words (the builder refuses a focus cut out of a
  word), every wrong answer must be wrong in its gap, and `noOrder` marks the sentences whose words have a second
  grammatical order (German allows many), so the word-order exercise never rejects a correct answer.

## Conventions

- Croatian: standard Croatian (ijekavian, Croatian vocabulary), the learner addressed with ti, following
  `docs/i18n/hr/GLOSSARY.md`. Grammar terms in Croatian with the German term in brackets where it helps.
- German: standard German of Germany, current spelling. Colloquial or regional variants are named in the
  explanations where a learner meets them, and are never used as wrong answers.

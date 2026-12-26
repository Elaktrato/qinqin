# German grammar explained in English (≈ A1–B2)

Grammar lessons for German, with the explanations, the summaries and the translations of the example sentences in
English, for English speakers who learn German. 109 lessons in four levels (≈ A1, A2, B1, B2), each with 4–8
example sentences that also make the exercises (fill the gap, word order). They are the lessons of `de-grammar-hr`
(explained in Croatian), lesson for lesson and under the same ids, written again for English speakers with the same
German examples: the explanations compare German with English (no grammatical gender, he/him and who/whom for the
cases, do-questions against verb-second, the English present perfect against seit + present, false friends such as
bekommen and will) instead of Croatian. The manifest names `de-grammar-hr` as `translationOf`, so a workspace shows
one of the two packs, in its explanation language, and progress is shared (docs/contracts/grammar/explanation.json).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote each lesson again for English speakers from the
  reviewed Croatian-explained lessons; agents acting as English-speaking teachers of German reviewed it (`REVIEW.md`).
  Nothing was copied or paraphrased from a textbook, a website or a published grammar list.
- **Not reviewed by a person.** The Sources page says so (the manifest notice). Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

The CEFR describes what a learner can do at each level; it publishes no grammar list. The choice of grammar points
per level and their order are qinqin's own (the same as `de-grammar-hr`); the levels are estimates ("≈ A1" …
"≈ B2") and carry no level badge.

## How it is built

- The source is `authored/<level>-part-<x>.json`, one fragment per half level, the same rows as `de-grammar-hr`.
  Build `de-grammar-hr` first: `node scripts/build-grammar-pack.mjs --pack de-en --complete` refuses a lesson id
  that pack lacks, then writes `lessons.json` and `COVERAGE.md`. Never edit `lessons.json` by hand.
- The German of an example (`text`, `focus`, `distractors`, `noOrder`) is the same in both packs; a fix to one goes
  into the other.

## Conventions

- English: plain, natural English (British spelling), the learner addressed as "you". Grammar terms are explained
  the first time a lesson relies on them, with the German term where it helps (Perfekt, Präteritum).
- German: standard German of Germany, current spelling. Colloquial or regional variants are named where a learner
  meets them and are never used as wrong answers.

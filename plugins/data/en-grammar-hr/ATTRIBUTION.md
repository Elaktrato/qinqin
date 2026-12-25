# English grammar explained in Croatian (British English, ≈ A1–B2)

Grammar lessons for British English, with the explanations, the summaries and the translations of the example
sentences in Croatian, for Croatian speakers who learn English. 113 lessons: 7 sounds lessons (the level "Glasovi i
izgovor", every example with its British IPA reading) and 106 grammar lessons in four levels (≈ A1 31, A2 30, B1 27,
B2 18). They are the lessons of `en-grammar-de` (explained in German), lesson for lesson and under the same ids, with
the same English examples, gaps, wrong answers, `noOrder` flags and readings, explained again for Croatian speakers:
the explanations compare English with Croatian (articles Croatian does not have, aspect against the English tenses,
the fixed subject and word order against Croatian endings, double negation, the partitive genitive against some and
any, ti and Vi against you) instead of German. The manifest names `en-grammar-de` as `translationOf`, so a workspace
shows one of the two packs, in its explanation language, and progress is shared (docs/contracts/grammar/explanation.json).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote each lesson for Croatian speakers from the
  reviewed German-explained lessons; agents acting as Croatian teachers of English, a lecturer in English linguistics,
  a sworn court interpreter and a Croatian publisher's lektor reviewed it in four rounds (`REVIEW.md`). The English
  examples were reviewed in `en-grammar-de`. Nothing was copied or paraphrased from a textbook, a website or a
  published grammar list.
- **Reviewed by agents, not yet by a person.** The Sources page says so (the manifest notice). Corrections are
  welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

As in `en-grammar-de`: the choice of grammar points per level and their order are qinqin's own, and the levels are
estimates ("≈ A1" to "≈ B2").

## How it is built

- The source is `authored/sounds.json` and `authored/<level>-part-<x>.json`, the same rows as `en-grammar-de`. Build
  `en-grammar-de` first: `node scripts/build-grammar-pack.mjs --pack en-hr --complete` refuses a lesson id that pack
  lacks and a lesson whose English (level, tags, key words, example text, gap, wrong answers, reading, `noOrder`)
  differs from it, then writes `lessons.json` and `COVERAGE.md`. Never edit `lessons.json` by hand.
- The English of an example is the same in both packs; a fix to one goes into the other.

## Conventions

- Croatian: standard Croatian (ijekavian), current Hrvatski pravopis, Croatian quotation marks („…“), the learner
  addressed as ti.
- English and IPA: as in `en-grammar-de` (British spelling and usage, American forms named as American; the broad
  British IPA of the app's English dictionary, only in the sounds lessons).

# Lithuanian grammar explained in English (≈ A1–B1)

Grammar lessons for Standard Lithuanian (bendrinė kalba), with the explanations, the summaries and the translations
of the example sentences in English, for English speakers who learn Lithuanian. 88 lessons: two sounds-and-spelling lessons (letters,
stress), then three levels (≈ A1, A2, B1), each with 6–8 example sentences that also make the fill-the-gap exercises and, where the word order is
fixed, the word-order exercises. This file records what the pack is, how it was made and the conventions it follows.

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the lessons from a list of grammar points the
  project chose (#206). Agents acting as native Lithuanian teachers, linguists, examiners and editors reviewed every
  lesson, round after round, until a round found nothing blocking (`REVIEW.md`). Nothing was copied or paraphrased
  from a textbook, a website or a published grammar list.
- **Reviewed by agents acting as native-speaker teachers, not yet by a person.** The Sources page says so (the
  manifest notice). Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

The CEFR describes what a learner can do at each level; it publishes no grammar list, and no openly licensed
Lithuanian CEFR grammar list exists. The choice of grammar points per level and their order are qinqin's own; the
levels are estimates ("≈ A1" to "≈ B1"), without a badge. (`lt-levels` places words, not grammar.)

## How it is built

- The source is `authored/<level>-part-<x>.json`, two fragments per level, and `authored/sounds.json` (the row,
  an English label and the lesson). `node scripts/build-grammar-pack.mjs --pack lt` validates the fragments and writes `lessons.json` and
  `COVERAGE.md` (the row-to-lesson table). Never edit `lessons.json` by hand.
- **Norm.** Standard Lithuanian as the Lithuanian Language Commission and the standard dictionaries describe it.
  Spoken and regional forms (kad for jei or kada, present for future after kai) are named as spoken where a lesson
  mentions them, and never taught as the norm.
- **No accent marks.** Lithuanian is written without its accent marks, and so are the lessons: the example
  sentences, the gaps and their wrong choices, the patterns and the key words are plain spelling, and the builder
  refuses an acute, grave or tilde in any of them. Only the explanations of the stress lesson (sounds-accents) show
  accented words (vaĩkas, rankà). The examples have no readings; the Reader and the word pages draw a word's accents
  from the dictionaries (`lt-words`, `lt-forms`).
- **Exercises.** The learner always sees the English translation. Every gap has exactly one correct filler, also with
  a dropped subject, a dropped yra or another meaning of a wrong choice; near-miss forms that do not exist (kind
  "similar") are deliberate. `noOrder` is true wherever the sentence has a second correct word order, with the
  punctuation and capitals staying on their words.
- **Key words.** A lesson's `words` are Lithuanian dictionary headwords, written without accent marks.

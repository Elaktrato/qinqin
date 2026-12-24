# Malay grammar explained in English (≈ A1–B1)

Grammar lessons for Standard Malay of Malaysia (bahasa Melayu, Rumi script), with the explanations, the summaries
and the translations of the example sentences in English, for English speakers who learn Malay. 82 lessons: 6
sounds-and-spelling lessons (the level "Sounds and spelling") and 76 grammar lessons in three levels (≈ A1, A2, B1),
each with 4–8 example sentences that also make the fill-the-gap exercises and, where the word order is fixed, the
word-order exercises. This file records what the pack is, how it was made and the conventions it follows.

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the lessons from a list of grammar points the
  project chose (#210). Agents acting as native Malaysian teachers of Malay reviewed every lesson in two rounds, and
  an agent acting as a senior examiner of Malay decided every open point in a third round (`REVIEW.md`). Nothing was
  copied or paraphrased from a textbook, a website, a Dewan Bahasa dan Pustaka publication or a published grammar
  list.
- **Reviewed by agents acting as native-speaker teachers, not yet by a person.** The Sources page says so (the
  manifest notice). Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

The CEFR describes what a learner can do at each level; it publishes no grammar list, and no official Malay CEFR
grammar list exists. The choice of grammar points per level and their order are qinqin's own; the levels are
estimates ("≈ A1" to "≈ B1"), without a badge.

## How it is built

- The source is `authored/<level>-part-<x>.json`, two fragments per level, and `authored/sounds.json` (the row, an
  English label and the lesson). `node scripts/build-grammar-pack.mjs --pack ms` validates the fragments and writes
  `lessons.json` and `COVERAGE.md` (the row-to-lesson table). Never edit `lessons.json` by hand.
- **Variety.** The norm is the standard Malay of Malaysia as Tatabahasa Dewan and Kamus Dewan describe it. Spoken
  forms (tak, nak, dah, kat, je) are taught as spoken; Indonesian forms a learner may meet (kamu, bisa, mobil, -in)
  are named as Indonesian and never taught as the norm.
- **IPA readings.** Only the sounds-and-spelling lessons have readings: every example has the sentence in a broad IPA
  transcription of standard Malaysian Malay between slashes (final k as /ʔ/, the pepet e as /ə/, a final a as /ə/ as
  in Kuala Lumpur speech, final r kept). The builder accepts only the symbols of that transcription (`checkMsIpa`).
- **Exercises.** The learner always sees the English translation. A wrong filler that is good Malay but wrong for the
  translation stays only where telling those words apart is the lesson's point; every other gap has exactly one
  correct filler. `noOrder` is true wherever the sentence has a second correct word order.
- **Key words.** A lesson's `words` are Malay dictionary headwords (`enwiktionary-ms-en` or `ms-en-ai`).

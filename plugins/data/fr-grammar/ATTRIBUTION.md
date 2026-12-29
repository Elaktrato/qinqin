# French grammar explained in English (≈ A1–B1)

Grammar lessons for the French of France, with the explanations, the summaries and the translations of the example
sentences in English, for English speakers who learn French. 101 lessons: 10 sounds-and-spelling lessons (the level
"Sounds and spelling") and 91 grammar lessons in three levels (≈ A1 33, A2 30, B1 28), each with example sentences
that also make the fill-the-gap exercises and, where the word order is fixed, the word-order exercises. This file
records what the pack is, how it was made and the conventions it follows.

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the lessons from a syllabus of grammar points the
  project chose. Agents acting as native-speaker teachers of French reviewed every lesson in rounds, until a round
  found nothing to fix (`REVIEW.md`). Nothing was copied or paraphrased from a textbook, a website, a DELF, DALF or
  France Education International publication or a published grammar list.
- **Reviewed by agents acting as native-speaker teachers, not yet by a person.** The Sources page says so (the
  manifest notice). Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

The CEFR describes what a learner can do at each level; it publishes no grammar list. The choice of grammar points
per level and their order are qinqin's own; the levels are estimates ("≈ A1" to "≈ B1"), without a badge.

## How it is built

- The source is `authored/<level>-part-<x>.json`, two fragments per level, and `authored/sounds.json` (the row, an
  English label and the lesson). `node scripts/build-grammar-pack.mjs --pack fr` validates the fragments and writes
  `lessons.json` and `COVERAGE.md` (the row-to-lesson table). Never edit `lessons.json` by hand.
- **Variety.** The French of France as it is taught today, neutral everyday register, the usual spelling (the 1990
  corrections accepted). Regional forms (such as the Belgian and Swiss
  septante) and features of casual speech (the dropped ne, on for nous, quand tu arrives for the future) are named in the
  explanations, never taught as the norm.
- **IPA readings.** Every sounds-and-spelling example has a broad IPA transcription of
  standard French between slashes, as the fr-words dictionary writes it: the nasal vowels with the combining tilde
  (ɑ̃ ɛ̃ ɔ̃ œ̃), un /œ̃/ and pâte /pɑt/ as the dictionaries give them (the lessons say that most speakers now say /ɛ̃/
  and /a/), the uvular ʁ, the liaison mark ‿ (les‿amis /lez‿ami/), no stress or length marks. The builder accepts only
  the symbols of that transcription (`checkFrIpa`).
- **Exercises.** A cloze gap is whole words (an elided word such as j' or qu' keeps its apostrophe), and every wrong
  answer must be wrong in its gap in standard French, not merely less usual. Every example states `noOrder`: true when
  the same words also make a correct sentence in another order, so the word-order exercise never rejects a correct
  order.

## Conventions

- English: plain explanations addressed to "you"; the tenses and moods by their French names (passé composé,
  imparfait, subjonctif), with the English name the first time in a lesson; the typical mistakes of English speakers where
  they matter, compared with English sounds and grammar only (no German comparisons since 1.1).
- French names (Paul, Marie, Julie, Marc) and places (Paris, Lyon, Marseille, Nice, Bordeaux).

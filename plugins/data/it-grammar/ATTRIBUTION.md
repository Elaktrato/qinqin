# Italian grammar explained in English (≈ A1–B1)

Grammar lessons for standard Italian, with the explanations, the summaries and the translations of the example
sentences in English, for English speakers who learn Italian. 100 lessons: 9 sounds-and-spelling lessons (the level
"Sounds and spelling") and 91 grammar lessons in three levels (≈ A1 33, A2 30, B1 28), each with example sentences
that also make the fill-the-gap exercises and, where the word order is fixed, the word-order exercises. This file
records what the pack is, how it was made and the conventions it follows.

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the lessons from a syllabus of grammar points the
  project chose. Agents acting as native-speaker teachers of Italian reviewed every lesson in three rounds, until a
  round found nothing to fix (`REVIEW.md`). Nothing was copied or paraphrased from a textbook, a website, a CILS, CELI
  or PLIDA publication or a published grammar list.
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
  English label and the lesson). `node scripts/build-grammar-pack.mjs --pack it` validates the fragments and writes
  `lessons.json` and `COVERAGE.md` (the row-to-lesson table). Never edit `lessons.json` by hand.
- **Variety.** Standard Italian as it is taught in Italy today, neutral everyday register. Regional and colloquial
  forms (the passato remoto for recent events in the south, ha cominciato for a film in the north, ci for people) are
  named in the explanations as regional or colloquial, never taught as the norm.
- **IPA readings.** Every sounds-and-spelling example and some grammar examples have a broad IPA transcription of
  standard Italian between slashes: open and closed e and o as the standard dictionaries give them, double consonants
  written double (/ˈpalla/), the long ʎ, ɲ, ʃ, t͡s and d͡z between vowels written double (/ˈfiʎʎo/), single s between
  vowels as the traditional standard (casa /s/, rosa /z/), no vowel-length marks, and raddoppiamento sintattico only in
  the lesson that teaches it. The builder accepts only the symbols of that transcription (`checkItIpa`).
- **Exercises.** A cloze gap is whole words, and every wrong answer must be wrong in its gap in standard Italian, not
  merely less usual. Every example states `noOrder`: true when the same words also make a correct sentence in another
  order, so the word-order exercise never rejects a correct order.

## Conventions

- English: plain explanations addressed to "you"; the tenses and moods by their Italian names (passato prossimo,
  imperfetto, congiuntivo), with the English name the first time in a lesson; the typical mistakes of English
  speakers where they matter, compared with English sounds and grammar only (no German comparisons since 1.1).
- Italian names (Marco, Giulia, Paolo, Marta) and places (Roma, Milano, Bologna, Napoli, Genova).

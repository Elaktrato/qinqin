# Spanish grammar explained in English (Spain, ≈ A1–B1)

Grammar lessons for the Spanish of Spain, with the explanations, the summaries and the translations of the example
sentences in English, for English speakers who learn Spanish. 102 lessons: 11 sounds-and-spelling lessons (the level
"Sounds and spelling") and 91 grammar lessons in three levels (≈ A1 33, A2 30, B1 28), each with 4–8 example sentences
that also make the fill-the-gap exercises and, where the word order is fixed, the word-order exercises. This file
records what the pack is, how it was made and the conventions it follows. The same lessons explained in German are the
pack `es-grammar-de`.

## Authorship and licence

- Author: written for qinqin (#207). An AI model (Claude, Anthropic) wrote the lessons from a syllabus of grammar
  points the project chose. Agents acting as native Spanish teachers from Spain reviewed every lesson and an agent
  acting as the head of the Spanish (ELE) department of a Madrid language school decided every point, in rounds until
  no blocking point was left (`REVIEW.md`). Nothing was copied or paraphrased from a textbook, a website, an Instituto
  Cervantes publication (the *Plan curricular* or its inventories) or a published grammar list.
- **Reviewed by agents acting as native-speaker teachers, not yet by a person.** The Sources page says so (the
  manifest notice). Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

The CEFR (Common European Framework of Reference for Languages) describes what a learner can do at each level; it
publishes no grammar list, and the Instituto Cervantes *Plan curricular* is copyrighted and was not used. The choice of
grammar points per level and their order are qinqin's own; the levels are estimates ("≈ A1" to "≈ B1"). No Spanish
levels pack gives them a badge.

## How it is built

- The source is `authored/<level>-part-<x>.json`, two fragments per level, and `authored/sounds.json` for the
  sounds-and-spelling lessons (the row, an English label and the lesson).
  `node scripts/build-grammar-pack.mjs --pack es` validates the fragments and writes `lessons.json` and `COVERAGE.md`
  (the row-to-lesson table). Build this pack before `es-grammar-de`, whose build refuses a lesson this pack does not
  have. Never edit `lessons.json` by hand.
- **IPA readings.** Most grammar examples have no `reading`. Where the sound teaches something (the soft b, d and g,
  the written accent, a linked word), the `reading` is the whole sentence in a broad IPA transcription of the Spanish of
  Madrid (distinción /θ/, yeísmo /ʝ/) between slashes, as the Wiktionary line for Spain writes words, with a stress
  mark only on words of two or more syllables. The builder accepts only the symbols of that transcription (`checkIpa`
  with the Spanish set: no spelling letter such as c, z, v, y, ñ or h).
- **Sounds and spelling.** The first level's lessons are tagged `pronunciation` and teach how the Spanish of Spain
  sounds and how each sound is written: the five vowels, stress and the written accent, b and v and d, c, z, s and qu
  (distinción), g, j, gu and gü, ll and y (yeísmo), r and rr, ch, ñ, h and x, diphthongs and hiatus, linking, and
  intonation. Every example is a word or a short phrase with its IPA; its gap asks for the spelling, and its wrong
  answers are spellings a learner who writes what they hear would produce. The builder requires the tag and the IPA in
  that level and refuses the tag elsewhere.
- A cloze gap is whole words, and every wrong answer must be wrong in its gap in the Spanish of Spain (tried with and
  without a subject pronoun, with vosotros and usted, with leísmo de persona). Every example states `noOrder`: true
  when the same words, split on spaces as the word-order exercise splits them (capitals and punctuation stay on their
  word), also make a correct sentence in another order, so the exercise never rejects a correct order.

## Conventions

- Spanish: the Spanish of Spain (Madrid standard), neutral everyday register, today's RAE spelling (solo and este
  without an accent, guion): vosotros wherever it belongs, Spain's words (coche, ordenador, móvil, zumo, piso, coger,
  vale), the pretérito perfecto for today and this week as Spain uses it, leísmo de persona accepted (le for a man as a
  direct object) with lo also correct. Latin American forms (ustedes for vosotros, the indefinido for today, carro,
  computadora) appear only in the explanations, labelled as Latin American, never in an example as the norm. Common
  Spanish names (Lucía, Pablo, María, Javier) and places (Madrid, Barcelona, Sevilla, Valencia).
- English: plain explanations addressed to "you"; the tenses and moods by their Spanish names (pretérito perfecto,
  indefinido, imperfecto, subjuntivo), with the English name the first time in a lesson; natural English translations,
  consistent within the pack.

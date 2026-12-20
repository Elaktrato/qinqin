# Russian grammar explained in English (≈ A1–A2)

Grammar lessons for Russian, with the explanations, the summaries and the translations of the example sentences in
English, for English speakers who learn Russian and already read Cyrillic (the scripts trainer teaches the alphabet).
61 lessons in two levels (≈ A1, A2), each with 4–8 example sentences that also make the fill-the-gap exercises. This
file records what the pack is, how it was made and the conventions it follows. ≈ B1 follows in a later change
(#714); the same lessons explained in German are the pack `ru-grammar-de`.

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the lessons from a list of grammar points the
  project chose. Two agents acting as native Russian teachers reviewed every lesson independently and an agent acting
  as the head of an РКИ department decided every point, in rounds until no blocking point was left (`REVIEW.md`).
  Nothing was copied or paraphrased from a textbook, a website, a ТРКИ (TORFL) publication or a published grammar
  list.
- **Reviewed by agents acting as native-speaker teachers, not yet by a person.** The Sources page says so (the
  manifest notice). Corrections are welcome.
- Licence of the lessons: CC BY 4.0 (Creative Commons Attribution 4.0 International),
  https://creativecommons.org/licenses/by/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

The CEFR (Common European Framework of Reference for Languages) describes what a learner can do at each level; it
publishes no grammar list, and the ТРКИ lexical and grammatical minimums are copyrighted books that were not used.
The choice of grammar points per level and their order are qinqin's own; the levels are estimates ("≈ A1", "≈ A2").
No Russian levels pack gives them a badge yet.

## How it is built

- The source is `authored/<level>-part-<x>.json`, two fragments per level (the row, an English label and the
  lesson). `node scripts/build-grammar-pack.mjs --pack ru` validates the fragments and writes `lessons.json` and
  `COVERAGE.md` (the row-to-lesson table). Build this pack before `ru-grammar-de`, whose build refuses a lesson this pack
  does not have. Never edit `lessons.json` by hand.
- **Stress.** An example's `reading` is its `text` with stress marks: U+0301 after the stressed vowel of every word of
  two or more vowels, none on a word with ё (always stressed) or of one vowel, none on the unstressed prepositions
  из-за and из-под. The builder checks that removing the marks gives the text exactly, so a client may draw the reading
  in place of the text. The Russian in titles, summaries, patterns and explanations is marked the same way. The cloze
  gap (`focus`), its wrong answers and the key words have no marks: the gap is filled with plain text.
- A cloze gap is whole words, and every wrong answer must be wrong in its gap. Every example sets `noOrder`: Russian
  word order is free, so a word-order exercise would reject correct sentences.

## Conventions

- Russian: standard modern Russian, neutral everyday register, ё always written. Common names (Анна, Иван, Ольга).
- English: plain explanations addressed to "you"; grammar terms nominative, genitive, dative, accusative,
  instrumental, prepositional; imperfective and perfective.

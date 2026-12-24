# European Portuguese grammar explained in English (≈ A1–B1)

Grammar lessons for the Portuguese of Portugal, with the explanations, the summaries and the translations of the
example sentences in English, for English speakers who learn European Portuguese. 103 lessons: 12 sounds-and-spelling
lessons (the level "Sounds and spelling", #738) and 91 grammar lessons in three levels (≈ A1, A2, B1), each with 4–8 example sentences that also make the fill-the-gap exercises and, where the word order is fixed,
the word-order exercises. This file records what the pack is, how it was made and the conventions it follows. The same
lessons explained in German are the pack `pt-grammar-de`.

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the lessons from a list of grammar points the
  project chose. Two agents acting as native European Portuguese teachers reviewed every lesson independently and an
  agent acting as the head of a PLE (Português Língua Estrangeira) department decided every point, in rounds until no
  blocking point was left (`REVIEW.md`). Nothing was copied or paraphrased from a textbook, a website, a Camões
  publication, the QuaREPE reference or a published grammar list.
- **Reviewed by agents acting as native-speaker teachers, not yet by a person.** The Sources page says so (the
  manifest notice). Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

The CEFR (Common European Framework of Reference for Languages) describes what a learner can do at each level; it
publishes no grammar list, and the Camões and QuaREPE lists are copyrighted and were not used. The choice of grammar
points per level and their order are qinqin's own; the levels are estimates ("≈ A1" to "≈ B1"). No Portuguese levels
pack gives them a badge.

## How it is built

- The source is `authored/<level>-part-<x>.json`, two fragments per level, and `authored/sounds.json` for the
  sounds-and-spelling lessons (the row, an English label and the lesson). `node scripts/build-grammar-pack.mjs --pack pt` validates the fragments and writes `lessons.json` and
  `COVERAGE.md` (the row-to-lesson table). Build this pack before `pt-grammar-de`, whose build refuses a lesson this
  pack does not have. Never edit `lessons.json` by hand.
- **IPA readings.** Most examples have no `reading`. Where the sound teaches something about the point (à and a,
  falámos and falamos, têm and tem, the -ões and -ães plurals, a linked s), the `reading` is the whole sentence in a
  broad IPA transcription of European Portuguese (Lisbon) between slashes, as Wiktionary's phonemic line for Portugal
  writes words. The builder accepts only the symbols of that transcription (`checkIpa`). The explanations quote sounds
  between slashes too (/ɐ/, /ɨ/).
- **Sounds and spelling** (#738). The first level's lessons are tagged `pronunciation` and teach how European
  Portuguese sounds and how each sound is written (the IPA symbols used in the app, stress and accents, the weak a, e
  and o, open and closed e and o, nasal vowels and diphthongs, s, z and x, lh, nh, ch, j and g, the l and the two r
  sounds, oral diphthongs). Every example is a word or a short phrase with its IPA; its gap asks for the spelling, and
  its wrong answers are spellings a learner who writes what they hear would produce. The builder requires the tag and
  the IPA in that level and refuses the tag elsewhere.
- A cloze gap is whole words, and every wrong answer must be wrong in its gap in European Portuguese. Every example
  states `noOrder`: true when the same words in another order also make a correct sentence (or the sentence is very
  short), so the word-order exercise never rejects a correct order.

## Conventions

- Portuguese: the Portuguese of Portugal (Lisbon standard), neutral everyday register; the spelling of the 1990
  agreement as Portugal applies it (ação, ótimo, atual, receção, but facto, contacto, secção; months and weekdays in
  lower case). Brazilian forms, words and spellings appear only in the explanations, labelled as Brazilian, never in
  an example as the norm. Common Portuguese names (Ana, João, Rita, Pedro) and places (Lisboa, o Porto, Coimbra).
- English: plain explanations addressed to "you"; the tenses and moods by their Portuguese names as used in Portugal
  (pretérito perfeito, pretérito imperfeito, pretérito perfeito composto, condicional, conjuntivo), with the English
  name the first time in a lesson.

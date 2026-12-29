# Japanese grammar explained in Russian (≈ JLPT levels)

Grammar lessons for Japanese, with the explanations, the summaries and the translations of the example sentences in
Russian, for Russian speakers who learn Japanese. 265 lessons in five levels (Уровень N5 · Первые фразы …
Уровень N1 · Мастерство), each with example sentences, kana readings and the fill-the-gap exercises. They are the lessons of
`ja-grammar` (explained in English), lesson for lesson, with the same Japanese examples, readings and diagrams,
written in Russian (#766, `translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the Russian text from the English lessons of
  `ja-grammar`, for Russian speakers (comparisons with Russian where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a JLPT preparation book, a website or a published grammar list.
- **Not reviewed by a person.** Agents acting as Russian-speaking teachers of Japanese reviewed it in six rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- The JLPT publishes no grammar list; the selection and order of grammar points are those of `ja-grammar`
  (qinqin's own).
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `ja-grammar`: the levels are qinqin's estimates ("≈ N5" to "≈ N1"). The fragments are `authored/n*-part-*.json`,
with the same rows (`COVERAGE.md`) and lesson ids as `ja-grammar`; `authored/diagrams.json` is a copy of the source's
(language-neutral roles); `authored/twin.json` names the source pack and the Russian level names
(`scripts/grammar-twins.mjs`). Build `ja-grammar` first (`--pack ja`), then
`node scripts/build-grammar-pack.mjs --pack ja-grammar-ru --complete`; the build refuses a lesson, an example or a key
word that differs from `ja-grammar`. Never edit `lessons.json` by hand. A fix to the Japanese goes into every
`ja-grammar*` twin together.

## Conventions

- Japanese: as in `ja-grammar` (kanji with kana readings).
- Russian: explanations address the learner as вы (lowercase); ё is always written; quotes «…», nested „…“. Japanese
  names in the Polivanov system (Ямагути, Накадзима, Токио, Киото). Terms: частица, вежливая форма, простая форма,
  словарная форма, основа -ます, форма на -тэ, прилагательное на -и / на -на, счётный суффикс (Japanese counters).
  Keigo and Japanese speech styles are compared with ты/вы but not equated with them.

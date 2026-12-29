# Japanese grammar explained in German (≈ JLPT levels)

Grammar lessons for Japanese, with the explanations, the summaries and the translations of the example sentences in
German, for German speakers who learn Japanese. 265 lessons in five levels (Stufe N5 · Erste Sätze … Stufe N1 ·
Meisterschaft), each with example sentences, kana readings and the fill-the-gap exercises. They are the lessons of
`ja-grammar` (explained in English), lesson for lesson, with the same Japanese examples, readings and diagrams,
written in German (#766, `translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the German text from the English lessons of
  `ja-grammar`, for German speakers (comparisons with German where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a JLPT preparation book, a website or a published grammar list.
- **Not reviewed by a person.** Agents acting as German-speaking teachers of Japanese reviewed it in three rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- The JLPT publishes no grammar list; the selection and order of grammar points are those of `ja-grammar`
  (qinqin's own).
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `ja-grammar`: the levels are qinqin's estimates ("≈ N5" to "≈ N1"). The fragments are `authored/n*-part-*.json`,
with the same rows (`COVERAGE.md`) and lesson ids as `ja-grammar`; `authored/diagrams.json` is a copy of the source's
(language-neutral roles); `authored/twin.json` names the source pack and the German level names
(`scripts/grammar-twins.mjs`). Build `ja-grammar` first (`--pack ja`), then
`node scripts/build-grammar-pack.mjs --pack ja-grammar-de --complete`; the build refuses a lesson, an example or a key
word that differs from `ja-grammar`. Never edit `lessons.json` by hand. A fix to the Japanese goes into every
`ja-grammar*` twin together.

## Conventions

- Japanese: as in `ja-grammar` (kanji with kana readings).
- German: standard German of Germany, new spelling; explanations impersonal ("man") or Sie, never du; examples use du
  or Sie as the Japanese sentence asks. German school grammar terms; 助数詞 is "Zählwort"; pattern terms
  V-Wörterbuchform, V-ます-Stamm, V-ない-Form, V-Potentialform, V-Volitionalform, einfache Form. Place names in
  their German form (Tokio, Kyoto, Osaka), 二時半 is "halb drei".

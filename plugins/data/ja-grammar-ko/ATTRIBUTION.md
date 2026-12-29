# Japanese grammar explained in Korean (≈ JLPT levels)

Grammar lessons for Japanese, with the explanations, the summaries and the translations of the example sentences in
Korean, for Korean speakers who learn Japanese. 265 lessons in five levels (N5 · 첫 문장 … N1 · 완성), each with example sentences, kana readings and the fill-the-gap exercises. They are the lessons of
`ja-grammar` (explained in English), lesson for lesson, with the same Japanese examples, readings and diagrams,
written in Korean (#766, `translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the Korean text from the English lessons of
  `ja-grammar`, for Korean speakers (comparisons with Korean where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a JLPT preparation book, a website or a published grammar list.
- **Not reviewed by a person.** Agents acting as Korean-speaking teachers of Japanese reviewed it in four rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- The JLPT publishes no grammar list; the selection and order of grammar points are those of `ja-grammar`
  (qinqin's own).
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `ja-grammar`: the levels are qinqin's estimates ("≈ N5" to "≈ N1"). The fragments are `authored/n*-part-*.json`,
with the same rows (`COVERAGE.md`) and lesson ids as `ja-grammar`; `authored/diagrams.json` is a copy of the source's
(language-neutral roles); `authored/twin.json` names the source pack and the Korean level names
(`scripts/grammar-twins.mjs`). Build `ja-grammar` first (`--pack ja`), then
`node scripts/build-grammar-pack.mjs --pack ja-grammar-ko --complete`; the build refuses a lesson, an example or a key
word that differs from `ja-grammar`. Never edit `lessons.json` by hand. A fix to the Japanese goes into every
`ja-grammar*` twin together.

## Conventions

- Japanese: as in `ja-grammar` (kanji with kana readings).
- Korean: explanations in 합니다체; standard Korean school grammar terms (조사, 어미, 5단/1단 동사). Glosses in ‘…’,
  quoted speech in “…”. 격식체 names only the Korean speech level; formal Japanese wording is 격식 있는 말. Japanese
  names and places in Hangul by the 국립국어원 rules (나카지마, 야마구치, 교토). Comparisons with Korean point out particle
  matches and 한자어 false friends (工夫/공부, 大丈夫/대장부). Example translations follow the Japanese register.

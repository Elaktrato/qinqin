# Japanese grammar explained in Chinese (≈ JLPT levels)

Grammar lessons for Japanese, with the explanations, the summaries and the translations of the example sentences in
Chinese (Simplified characters), for Chinese speakers who learn Japanese. 265 lessons in five levels (N5 · 入门句型 … N1 · 融会贯通), each with example sentences, kana readings and the fill-the-gap exercises. They are the lessons of
`ja-grammar` (explained in English), lesson for lesson, with the same Japanese examples, readings and diagrams,
written in Chinese (#766, `translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the Chinese text from the English lessons of
  `ja-grammar`, for Chinese speakers (comparisons with Chinese where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a JLPT preparation book, a website or a published grammar list.
- **Not reviewed by a person.** Agents acting as Chinese-speaking teachers of Japanese reviewed it in five rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- The JLPT publishes no grammar list; the selection and order of grammar points are those of `ja-grammar`
  (qinqin's own).
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `ja-grammar`: the levels are qinqin's estimates ("≈ N5" to "≈ N1"). The fragments are `authored/n*-part-*.json`,
with the same rows (`COVERAGE.md`) and lesson ids as `ja-grammar`; `authored/diagrams.json` is a copy of the source's
(language-neutral roles); `authored/twin.json` names the source pack and the Chinese level names
(`scripts/grammar-twins.mjs`). Build `ja-grammar` first (`--pack ja`), then
`node scripts/build-grammar-pack.mjs --pack ja-grammar-zh --complete`; the build refuses a lesson, an example or a key
word that differs from `ja-grammar`. Never edit `lessons.json` by hand. A fix to the Japanese goes into every
`ja-grammar*` twin together.

## Conventions

- Japanese: as in `ja-grammar` (kanji with kana readings).
- Chinese: standard Mainland written Chinese in Simplified characters only; quoted Japanese stays in Japanese
  kanji and kana. Comparisons with Chinese point out shared-kanji false friends (手紙/手纸, 勉強/勉强, 気味/气味) and word
  order (として after the noun, 作为 before it). Japanese person names in Simplified forms (中岛), さん as 先生/女士,
  Korean names in the Latin script (Kim 女士); 社長 is 总经理, 部長 部门经理 (as an address 经理), 連休 长假. Place names
  in Chinese usage (东京, 京都); quotes “…”.

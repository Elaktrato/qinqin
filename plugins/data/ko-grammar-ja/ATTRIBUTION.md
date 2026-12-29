# Korean grammar explained in Japanese (beginner to intermediate)

Grammar lessons for standard South Korean (표준어), with the explanations, the summaries and the translations of the
example sentences in Japanese, for Japanese speakers who learn Korean. 100 lessons in four levels of 25
(レベル1 · はじめての文, レベル2 · 日常の韓国語, レベル3 · つながる話し方, レベル4 · ニュアンスと間接話法), each with 4–8 example sentences that also make the fill-the-gap exercises. They are the lessons of `ko-grammar`
(explained in English), lesson for lesson, with the same Korean examples, written in Japanese (#766, `translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the Japanese text from the English lessons of
  `ko-grammar`, for Japanese speakers (comparisons with Japanese where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a website, TOPIK material or a published grammar list.
- **Not reviewed by a person.** Agents acting as Japanese-speaking teachers of Korean reviewed it in four rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `ko-grammar`: the choice of grammar points per level and their order are qinqin's own, the levels are estimates
and no levels pack gives them a badge. The fragments are `authored/<level>-part-<x>.json`, with the same rows
(`COVERAGE.md`) and lesson ids as `ko-grammar`; `authored/twin.json` names the source pack and the Japanese level
names (`scripts/grammar-twins.mjs`). Build `ko-grammar` first, then
`node scripts/build-grammar-pack.mjs --pack ko-grammar-ja --complete`; the build refuses a lesson, an example or a key
word that differs from `ko-grammar`. Never edit `lessons.json` by hand. A fix to the Korean goes into `ko-grammar`,
`ko-grammar-de`, `ko-grammar-hr` and this pack together.

## Conventions

- Korean: as in `ko-grammar`.
- Japanese: standard written Japanese in です・ます style; examples use plain or polite Japanese as the Korean speech
  level asks. Japanese school grammar terms (助詞, 語幹, 連体形); Korean style names stay in Hangul (해요체, 합니다체,
  반말 with パンマル), 동생 is 弟（妹）. Japanese quotes 「…」.

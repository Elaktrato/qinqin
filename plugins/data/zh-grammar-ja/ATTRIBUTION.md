# Chinese grammar explained in Japanese (HSK-aligned)

Grammar lessons for Mandarin Chinese (Simplified characters, pinyin), with the explanations, the summaries and the
translations of the example sentences in Japanese, for Japanese speakers who learn Chinese. 386 lessons in seven levels
(レベル1 · はじめての文 … レベル7 · 仕上げ), each with example sentences that also make the fill-the-gap exercises. They are the
lessons of `zh-grammar` (explained in English), lesson for lesson, with the same Chinese examples, readings and
diagrams, written in Japanese (#766, `translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the Japanese text from the English lessons of
  `zh-grammar`, for Japanese speakers (comparisons with Japanese where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a website, HSK material or a published grammar list.
- **Not reviewed by a person.** Agents acting as Japanese-speaking teachers of Chinese reviewed it in four rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- Topic coverage follows the HSK 3.0 grammar outline (语法大纲), as in `zh-grammar`; no syllabus text is reproduced.
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `zh-grammar`: the levels are qinqin's estimates ("≈ HSK N"). The fragments are `authored/hsk-*.json`, with the
same rows (`COVERAGE.md`) and lesson ids as `zh-grammar`; `authored/diagrams.json` is a copy of the source's
(language-neutral roles); `authored/twin.json` names the source pack and the Japanese level names
(`scripts/grammar-twins.mjs`). Build `zh-grammar` first (`--pack zh`), then
`node scripts/build-grammar-pack.mjs --pack zh-grammar-ja --complete`; the build refuses a lesson, an example or a key
word that differs from `zh-grammar`. Never edit `lessons.json` by hand. A fix to the Chinese goes into every
`zh-grammar*` pack together.

## Conventions

- Chinese: as in `zh-grammar` (Simplified characters; Traditional-script interfaces get the same pack).
- Japanese: explanations in です・ます; standard Japanese grammar terms (主語, 述語, 目的語, 補語, 介詞（前置詞）); 量詞 is
  explained once as 日本語の助数詞にあたる語. Japanese text uses Japanese kanji forms only; quoted Chinese stays in
  Simplified characters. Comparisons with Japanese point out shared-kanji false friends (手纸/手紙, 走, 勉强) and
  Simplified vs 新字体 forms. Place names in Japanese usage (北京, 上海); quotes 「…」.

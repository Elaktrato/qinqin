# Chinese grammar explained in Korean (HSK-aligned)

Grammar lessons for Mandarin Chinese (Simplified characters, pinyin), with the explanations, the summaries and the
translations of the example sentences in Korean, for Korean speakers who learn Chinese. 386 lessons in seven levels
(1단계 · 첫 문장 … 7단계 · 완성), each with example sentences that also make the fill-the-gap exercises. They are the
lessons of `zh-grammar` (explained in English), lesson for lesson, with the same Chinese examples, readings and
diagrams, written in Korean (#766, `translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the Korean text from the English lessons of
  `zh-grammar`, for Korean speakers (comparisons with Korean where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a website, HSK material or a published grammar list.
- **Not reviewed by a person.** Agents acting as Korean-speaking teachers of Chinese reviewed it in five rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- Topic coverage follows the HSK 3.0 grammar outline (语法大纲), as in `zh-grammar`; no syllabus text is reproduced.
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `zh-grammar`: the levels are qinqin's estimates ("≈ HSK N"). The fragments are `authored/hsk-*.json`, with the
same rows (`COVERAGE.md`) and lesson ids as `zh-grammar`; `authored/diagrams.json` is a copy of the source's
(language-neutral roles); `authored/twin.json` names the source pack and the Korean level names
(`scripts/grammar-twins.mjs`). Build `zh-grammar` first (`--pack zh`), then
`node scripts/build-grammar-pack.mjs --pack zh-grammar-ko --complete`; the build refuses a lesson, an example or a key
word that differs from `zh-grammar`. Never edit `lessons.json` by hand. A fix to the Chinese goes into every
`zh-grammar*` pack together.

## Conventions

- Chinese: as in `zh-grammar` (Simplified characters; Traditional-script interfaces get the same pack).
- Korean: explanations in 합니다체; standard Korean school grammar terms (주어, 술어, 목적어, 보어, 조사, 어미); 量词 is
  explained as 양사, compared with Korean 단위 명사. Glosses in ‘…’, quoted speech in “…”. A particle after a Chinese word
  follows its pinyin reading (半小时는, 一直는, 老二은). 격식체 names only the Korean speech level; formal Chinese wording
  is 격식 있는 말 or 글말. 你 is never 당신. Chinese names and places in Hangul by their Chinese pronunciation, by the
  국립국어원 rules (베이징, 상하이, 샤오왕). Comparisons with Korean point out 한자어 false friends (本店/본점, 一旦/일단,
  非常/비상) and word order. Example translations follow the Chinese register: casual 반말, neutral 해요체, 您 and formal
  writing 합니다체 with -시- for an honoured person.

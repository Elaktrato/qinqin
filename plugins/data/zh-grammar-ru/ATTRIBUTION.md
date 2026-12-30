# Chinese grammar explained in Russian (HSK-aligned)

Grammar lessons for Mandarin Chinese (Simplified characters, pinyin), with the explanations, the summaries and the
translations of the example sentences in Russian, for Russian speakers who learn Chinese. 386 lessons in seven levels
(Уровень 1 · Первые фразы … Уровень 7 · Мастерство), each with example sentences that also make the fill-the-gap exercises. They are the
lessons of `zh-grammar` (explained in English), lesson for lesson, with the same Chinese examples, readings and
diagrams, written in Russian (#766, `translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the Russian text from the English lessons of
  `zh-grammar`, for Russian speakers (comparisons with Russian where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a website, HSK material or a published grammar list.
- **Not reviewed by a person.** Agents acting as Russian-speaking teachers of Chinese reviewed it in five rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- Topic coverage follows the HSK 3.0 grammar outline (语法大纲), as in `zh-grammar`; no syllabus text is reproduced.
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `zh-grammar`: the levels are qinqin's estimates ("≈ HSK N"). The fragments are `authored/hsk-*.json`, with the
same rows (`COVERAGE.md`) and lesson ids as `zh-grammar`; `authored/diagrams.json` is a copy of the source's
(language-neutral roles); `authored/twin.json` names the source pack and the Russian level names
(`scripts/grammar-twins.mjs`). Build `zh-grammar` first (`--pack zh`), then
`node scripts/build-grammar-pack.mjs --pack zh-grammar-ru --complete`; the build refuses a lesson, an example or a key
word that differs from `zh-grammar`. Never edit `lessons.json` by hand. A fix to the Chinese goes into every
`zh-grammar*` pack together.

## Conventions

- Chinese: as in `zh-grammar` (Simplified characters; Traditional-script interfaces get the same pack).
- Russian: explanations address the learner as вы (lowercase); ё is always written; quotes «…», nested „…“. Chinese
  names and places in the Palladius system (Пекин, Шанхай, Сяо Ван). Terms: 量词 is the «счётное слово», 补语 the
  «комплемент» (комплемент степени, результативный, направительный, потенциальный), 块 «юань». 您 and politeness
  are compared with вы but not equated with it. Floors keep their number (Russian counts from the ground floor too).

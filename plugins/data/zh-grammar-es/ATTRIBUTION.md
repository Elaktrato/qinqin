# Chinese grammar explained in Spanish (HSK-aligned)

Grammar lessons for Mandarin Chinese (Simplified characters, pinyin), with the explanations, the summaries and the
translations of the example sentences in Spanish (Spain), for Spanish speakers who learn Chinese. 386 lessons in seven levels
(Nivel 1 · Primeras frases … Nivel 7 · Dominio), each with example sentences that also make the fill-the-gap exercises. They are the
lessons of `zh-grammar` (explained in English), lesson for lesson, with the same Chinese examples, readings and
diagrams, written in Spanish (#766, `translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the Spanish text from the English lessons of
  `zh-grammar`, for Spanish speakers (comparisons with Spanish where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a website, HSK material or a published grammar list.
- **Not reviewed by a person.** Agents acting as Spanish-speaking teachers of Chinese reviewed it in five rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- Topic coverage follows the HSK 3.0 grammar outline (语法大纲), as in `zh-grammar`; no syllabus text is reproduced.
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `zh-grammar`: the levels are qinqin's estimates ("≈ HSK N"). The fragments are `authored/hsk-*.json`, with the
same rows (`COVERAGE.md`) and lesson ids as `zh-grammar`; `authored/diagrams.json` is a copy of the source's
(language-neutral roles); `authored/twin.json` names the source pack and the Spanish level names
(`scripts/grammar-twins.mjs`). Build `zh-grammar` first (`--pack zh`), then
`node scripts/build-grammar-pack.mjs --pack zh-grammar-es --complete`; the build refuses a lesson, an example or a key
word that differs from `zh-grammar`. Never edit `lessons.json` by hand. A fix to the Chinese goes into every
`zh-grammar*` pack together.

## Conventions

- Chinese: as in `zh-grammar` (Simplified characters; Traditional-script interfaces get the same pack).
- Spanish: the standard of Spain. Explanations address the learner with tú; example translations follow the Chinese
  register (usted for 您, notices and service phrases, vosotros for a casual plural). Quotes «…», opening ¿ and ¡.
  Terms: 量词 is «clasificador», 定语 the «modificador del nombre», 块 «yuanes». Places as in Spanish (Pekín,
  Shanghái); floors as in Spain (一楼 is the «planta baja», 三楼 the «segundo piso»).

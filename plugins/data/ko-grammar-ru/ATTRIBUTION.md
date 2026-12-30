# Korean grammar explained in Russian (beginner to intermediate)

Grammar lessons for standard South Korean (표준어), with the explanations, the summaries and the translations of the
example sentences in Russian, for Russian speakers who learn Korean. 100 lessons in four levels of 25
(Уровень 1 · Первые фразы, Уровень 2 · Повседневный корейский, Уровень 3 · Свободная речь, Уровень 4 · Оттенки и
косвенная речь), each with 4–8 example sentences that also make the fill-the-gap exercises. They are the lessons of
`ko-grammar` (explained in English), lesson for lesson, with the same Korean examples, written in Russian (#766,
`translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the Russian text from the English lessons of
  `ko-grammar`, for Russian speakers (comparisons with Russian where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a website, TOPIK material or a published grammar list.
- **Not reviewed by a person.** Agents acting as Russian-speaking teachers of Korean reviewed it in four rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `ko-grammar`: the choice of grammar points per level and their order are qinqin's own, the levels are estimates
and no levels pack gives them a badge. The fragments are `authored/<level>-part-<x>.json`, with the same rows
(`COVERAGE.md`) and lesson ids as `ko-grammar`; `authored/twin.json` names the source pack and the Russian level
names (`scripts/grammar-twins.mjs`). Build `ko-grammar` first, then
`node scripts/build-grammar-pack.mjs --pack ko-grammar-ru --complete`; the build refuses a lesson, an example or a key
word that differs from `ko-grammar`. Never edit `lessons.json` by hand. A fix to the Korean goes into `ko-grammar`
and every `ko-grammar-*` twin together.

## Conventions

- Korean: as in `ko-grammar`.
- Russian: explanations address the learner as вы (lowercase); ё is always written; quotes «…», nested „…“. Korean
  names and places in the Kontsevich system (Сеул, Пусан, Ким Минсу). Korean speech levels (해요체, 합니다체, 반말) are
  named in Hangul, explained once per lesson and compared with ты/вы but not equated with them. Floors keep their
  number (Russian counts from the ground floor too).

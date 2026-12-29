# Korean grammar explained in Chinese (beginner to intermediate)

Grammar lessons for standard South Korean (표준어), with the explanations, the summaries and the translations of the
example sentences in Chinese (Simplified characters, Mainland usage), for Chinese speakers who learn Korean. 100
lessons in four levels of 25 (第1级 · 第一批句子, 第2级 · 日常韩语, 第3级 · 连贯表达, 第4级 · 语气与间接引语), each with
4–8 example sentences that also make the fill-the-gap exercises. They are the lessons of `ko-grammar` (explained in
English), lesson for lesson, with the same Korean examples, written in Chinese (#766, `translationOf`). A Traditional
Chinese interface (`zh-Hant`) shows the same Simplified text.

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the Chinese text from the English lessons of
  `ko-grammar`, for Chinese speakers (comparisons with Chinese where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a website, TOPIK material or a published grammar list.
- **Not reviewed by a person.** Agents acting as Chinese-speaking teachers of Korean reviewed it in four rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `ko-grammar`: the choice of grammar points per level and their order are qinqin's own, the levels are estimates
and no levels pack gives them a badge. The fragments are `authored/<level>-part-<x>.json`, with the same rows
(`COVERAGE.md`) and lesson ids as `ko-grammar`; `authored/twin.json` names the source pack and the Chinese level
names (`scripts/grammar-twins.mjs`). Build `ko-grammar` first, then
`node scripts/build-grammar-pack.mjs --pack ko-grammar-zh --complete`; the build refuses a lesson, an example or a key
word that differs from `ko-grammar`. Never edit `lessons.json` by hand. A fix to the Korean goes into `ko-grammar`,
`ko-grammar-de`, `ko-grammar-hr`, `ko-grammar-ja` and this pack together.

## Conventions

- Korean: as in `ko-grammar`.
- Chinese: standard Mainland written Chinese in Simplified characters; example translations use 您 for honorific
  Korean and 你 otherwise. Korean person names stay in the Latin script of the source (Minsu, Kim Minsu), by
  decision: no hanzi are invented for them. 동생 is written 弟弟（妹妹）; 반말 is 半语, explained once in each lesson
  where it appears. Chinese quotes “…”.

# Korean grammar explained in Croatian (beginner to intermediate)

Grammar lessons for standard South Korean (표준어), with the explanations, the summaries and the translations of the
example sentences in Croatian, for Croatian speakers who learn Korean. 100 lessons in four levels of 25 (Razina 1 ·
Prve rečenice, Razina 2 · Korejski u svakodnevici, Razina 3 · Povezani govor, Razina 4 · Nijanse i neupravni govor),
each with 4–8 example sentences that also make the fill-the-gap exercises. They are the lessons of `ko-grammar`
(explained in English), lesson for lesson, with the same Korean examples, written in Croatian (#766, `translationOf`).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the Croatian text from the English lessons of
  `ko-grammar`, for Croatian speakers (comparisons with Croatian where they help, not a word-for-word translation).
  Nothing was copied or paraphrased from a textbook, a website, TOPIK material or a published grammar list.
- **Not reviewed by a person.** Agents acting as Croatian-speaking teachers of Korean reviewed it in five rounds
  (`REVIEW.md`); the manifest notice says so. Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## Levels and build

As in `ko-grammar`: the choice of grammar points per level and their order are qinqin's own, the levels are estimates
and no levels pack gives them a badge. The fragments are `authored/<level>-part-<x>.json`, with the same rows
(`COVERAGE.md`) and lesson ids as `ko-grammar`; `authored/twin.json` names the source pack and the Croatian level
names (`scripts/grammar-twins.mjs`). Build `ko-grammar` first, then
`node scripts/build-grammar-pack.mjs --pack ko-grammar-hr --complete`; the build refuses a lesson, an example or a key
word that differs from `ko-grammar`. Never edit `lessons.json` by hand. A fix to the Korean goes into `ko-grammar`,
`ko-grammar-de` and this pack together.

## Conventions

- Korean: as in `ko-grammar`.
- Croatian: standard Croatian (ijekavica), the learner addressed as ti; examples use ti or Vi as the Korean speech
  level asks. Croatian school grammar terms (padež, glagolski vid, čestica); Korean counters are "klasifikator".
  Korean grammar terms in Hangul (해요체, 반말) with a Croatian gloss the first time. Place names in their Croatian
  form (Seul).

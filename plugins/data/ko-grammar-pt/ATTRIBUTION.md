# Korean grammar explained in European Portuguese

Grammar lessons for Korean, with the explanations, the summaries and the translations of the example sentences in European Portuguese,
for Portuguese speakers who learn Korean. 100 lessons: the lessons of `ko-grammar`, under the same ids, with the same Korean
examples, gaps, wrong answers and readings. The manifest names `ko-grammar` as `translationOf`. A workspace shows one pack
of the group, in its explanation language, and shares the progress (docs/contracts/grammar/explanation.json).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote each lesson for Portuguese speakers from the reviewed
  lessons of `ko-grammar`. Fresh agents that acted as European Portuguese-speaking teachers of Korean reviewed every part in
  rounds (`REVIEW.md`). Nothing was copied or paraphrased from a textbook, a website or a published grammar list.
- **Reviewed by agents, not yet by a person.** The Sources page says so (the manifest notice). Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## How it is built

The source is `authored/<part>.json`, with the same rows as `ko-grammar`, and `authored/twin.json`
(scripts/grammar-twins.mjs). Build `ko-grammar` first, then run `node scripts/build-grammar-pack.mjs --pack ko-grammar-pt --complete`.
The build refuses a lesson whose Korean differs from the source and writes `lessons.json` and `COVERAGE.md`. Never edit
`lessons.json` by hand. A correction of the Korean goes into `ko-grammar` and every pack that translates it.

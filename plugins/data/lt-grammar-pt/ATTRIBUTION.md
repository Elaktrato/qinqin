# Lithuanian grammar explained in European Portuguese (≈ A1–B1)

Grammar lessons for Lithuanian, with the explanations, the summaries and the translations of the example sentences in
European Portuguese, for Portuguese speakers who learn Lithuanian. 88 lessons: the lessons of `lt-grammar`, lesson for lesson and under the same ids,
with the same Lithuanian examples, gaps, wrong answers, `noOrder` flags and readings, explained again for Portuguese speakers: the
explanations compare Lithuanian with European Portuguese where that helps, instead of a word-for-word translation. The manifest names
`lt-grammar` as `translationOf`, so a workspace shows one pack of the group, in its explanation language, and progress is
shared (docs/contracts/grammar/explanation.json).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote each lesson for Portuguese speakers from the reviewed lessons
  of `lt-grammar`; fresh agents acting as European Portuguese-speaking teachers of Lithuanian reviewed every fragment in rounds until a
  round found no error (`REVIEW.md`). The Lithuanian examples were written and reviewed in `lt-grammar`. Nothing was copied or
  paraphrased from a textbook, a website or a published grammar list.
- **Reviewed by agents, not yet by a person.** The Sources page says so (the manifest notice). Corrections are
  welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## How it is built

- The source is `authored/<level>-part-<x>.json` (and `sounds.json` where the source has one), the same rows as
  `lt-grammar`, and `authored/twin.json`, which names the pack it translates and the level names
  (scripts/grammar-twins.mjs). Build `lt-grammar` first: `node scripts/build-grammar-pack.mjs --pack lt-grammar-pt --complete` refuses
  a lesson id that pack lacks and a lesson whose Lithuanian (level, tags, key words, example text, gap, wrong answers,
  reading, `noOrder`) differs from it, then writes `lessons.json` and `COVERAGE.md`. Never edit `lessons.json` by hand.
- The Lithuanian of an example is the same in both packs; a fix goes into `lt-grammar` and every pack that translates it.

# German grammar explained in Chinese (≈ A1–B2)

Grammar lessons for German, with the explanations, the summaries and the translations of the example sentences in
Chinese, for Chinese speakers (Simplified characters) who learn German. 109 lessons: the lessons of `de-grammar-hr`, lesson for lesson and under the same ids,
with the same German examples, gaps, wrong answers, `noOrder` flags and readings, explained again for Chinese speakers (Simplified characters): the
explanations compare German with Chinese where that helps, instead of a word-for-word translation. The manifest names
`de-grammar-hr` as `translationOf`, so a workspace shows one pack of the group, in its explanation language, and progress is
shared (docs/contracts/grammar/explanation.json).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote each lesson for Chinese speakers (Simplified characters) from the reviewed lessons
  of `de-grammar-hr`; fresh agents acting as Chinese-speaking teachers of German reviewed every fragment in rounds until a
  round found no error (`REVIEW.md`). The German examples were written and reviewed in `de-grammar-hr`. Nothing was copied or
  paraphrased from a textbook, a website or a published grammar list.
- **Reviewed by agents, not yet by a person.** The Sources page says so (the manifest notice). Corrections are
  welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## How it is built

- The source is `authored/<level>-part-<x>.json` (and `sounds.json` where the source has one), the same rows as
  `de-grammar-hr`, and `authored/twin.json`, which names the pack it translates and the level names
  (scripts/grammar-twins.mjs). Build `de-grammar-hr` first: `node scripts/build-grammar-pack.mjs --pack de-grammar-zh --complete` refuses
  a lesson id that pack lacks and a lesson whose German (level, tags, key words, example text, gap, wrong answers,
  reading, `noOrder`) differs from it, then writes `lessons.json` and `COVERAGE.md`. Never edit `lessons.json` by hand.
- The German of an example is the same in both packs; a fix goes into `de-grammar-hr` and every pack that translates it.

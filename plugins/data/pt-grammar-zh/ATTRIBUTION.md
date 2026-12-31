# European Portuguese grammar explained in Chinese

Grammar lessons for European Portuguese, with the explanations, the summaries and the translations of the example sentences in
Chinese, for Chinese speakers (Simplified characters) who learn European Portuguese. 103 lessons: the lessons of `pt-grammar`, lesson for lesson and under the same ids,
with the same European Portuguese examples, gaps, wrong answers, `noOrder` flags and IPA readings, explained again for Chinese speakers (Simplified characters):
the explanations compare European Portuguese with Chinese where that helps, instead of a word-for-word translation, and make no
comparisons with English or German. The manifest names `pt-grammar` as `translationOf`, so a workspace shows one pack of the
group, in its explanation language, and progress is shared (docs/contracts/grammar/explanation.json).

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote each lesson for Chinese speakers (Simplified characters) from the reviewed lessons
  of `pt-grammar`; fresh agents acting as Chinese-speaking teachers of European Portuguese reviewed every fragment in rounds until a
  round found no error (`REVIEW.md`). The European Portuguese examples were written and reviewed in `pt-grammar`. Nothing was copied or
  paraphrased from a textbook, a website or a published grammar list.
- **Reviewed by agents, not yet by a person.** The Sources page says so (the manifest notice). Corrections are
  welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## How it is built

- The source is `authored/sounds.json` and `authored/<level>-part-<x>.json`, the same rows as `pt-grammar`, and
  `authored/twin.json`, which names the pack it translates and the level names (scripts/grammar-twins.mjs). Build
  `pt-grammar` first: `node scripts/build-grammar-pack.mjs --pack pt-grammar-zh --complete` refuses a lesson id that pack lacks and a
  lesson whose European Portuguese (level, tags, key words, example text, gap, wrong answers, reading, `noOrder`) differs from it,
  then writes `lessons.json` and `COVERAGE.md`. Never edit `lessons.json` by hand.
- The European Portuguese of an example is the same in every pack of the group; a fix goes into `pt-grammar` and every pack that
  translates it.

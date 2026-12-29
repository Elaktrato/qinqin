# Review state of ko-grammar-zh

`humanReviewed: false`. **An AI agent wrote the Chinese text; agents acting as Chinese-speaking teachers of Korean
reviewed it (four rounds); no person has reviewed it.** The lessons, their Korean examples, pronunciations, gaps and
wrong answers are those of `ko-grammar` (reviewed there, see its `REVIEW.md`); this pack adds the Chinese titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (8) wrote the Chinese for Chinese speakers from the English lessons of
   `ko-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Chinese where they help (word order, 汉字词, speech levels against 您/你), English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Chinese native speaker from Beijing teaching
   Korean at a Chinese university), who did not read earlier reports, fixed clear errors in place and listed matters
   of taste as suggestions. From round 3 on only real errors counted as fixes. Rounds were repeated per fragment until
   a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 8                  | 47    |
| 2     | 8                  | 29    |
| 3     | 8                  | 1     |
| 4     | 1                  | 0     |

Pack-wide decisions the rounds applied: Korean person names stay in the Latin script of the source (a reviewer had
written 金民秀; it was changed back to Kim Minsu), 동생 is written 弟弟（妹妹）, and 반말 (半语) is explained once in
each lesson where it appears.
Reports: [`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ko-zh/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ko-zh/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack ko-grammar-zh --complete` (every lesson,
   example, key word and level of `ko-grammar` present and the Korean identical, no markup, lengths).

## Not covered

As in `ko-grammar`. A Chinese speaker's read-through is still welcome.

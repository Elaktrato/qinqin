# Review state of ko-grammar-ja

`humanReviewed: false`. **An AI agent wrote the Japanese text; agents acting as Japanese-speaking teachers of Korean
reviewed it (four rounds); no person has reviewed it.** The lessons, their Korean examples, pronunciations, gaps and
wrong answers are those of `ko-grammar` (reviewed there, see its `REVIEW.md`); this pack adds the Japanese titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (8) wrote the Japanese for Japanese speakers from the English lessons of
   `ko-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Japanese where they help (particles, 漢字語, speech levels), English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Japanese native speaker teaching Korean at a university in Tokyo), who
   did not read earlier reports, fixed clear errors in place and listed matters of taste as suggestions. From round 3 on only real errors counted as fixes. Rounds were
   repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 8                  | 18    |
| 2     | 8                  | 8     |
| 3     | 5                  | 10    |
| 4     | 5                  | 0     |

Round 3 mostly applied two pack-wide rules: Korean style names stay in Hangul (해요체, not 해요体; パンマル（반말）) and
동생 is written 弟（妹）. The same two rules were applied by hand to level-2-part-b after its clean round 2 (five spots).
Reports: [`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ko-ja/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ko-ja/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack ko-grammar-ja --complete` (every lesson,
   example, key word and level of `ko-grammar` present and the Korean identical, no markup, lengths).

## Not covered

As in `ko-grammar`. A Japanese speaker's read-through is still welcome.

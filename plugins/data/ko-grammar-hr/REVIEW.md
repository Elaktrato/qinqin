# Review state of ko-grammar-hr

`humanReviewed: false`. **An AI agent wrote the Croatian text; agents acting as Croatian-speaking teachers of Korean
reviewed it (five rounds); no person has reviewed it.** The lessons, their Korean examples, pronunciations, gaps and
wrong answers are those of `ko-grammar` (reviewed there, see its `REVIEW.md`); this pack adds the Croatian titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (8) wrote the Croatian for Croatian speakers from the English lessons of
   `ko-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Croatian where they help (cases, aspect, ti/Vi), English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Croatian native speaker teaching Korean), who
   did not read earlier reports, fixed clear errors in place and listed matters of taste as suggestions. Rounds were
   repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 8                  | 40    |
| 2     | 8                  | 30    |
| 3     | 8                  | 6     |
| 4     | 3                  | 13    |
| 5     | 3                  | 0     |

Round 4 mostly applied one pack-wide wording rule (Korean counters are "klasifikator", not "brojevna riječ", which
means numeral). Reports: [`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ko-hr/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ko-hr/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack ko-grammar-hr --complete` (every lesson,
   example, key word and level of `ko-grammar` present and the Korean identical, no markup, lengths).

## Not covered

As in `ko-grammar`. A Croatian speaker's read-through is still welcome.

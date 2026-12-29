# Review state of zh-grammar-de

`humanReviewed: false`. **An AI agent wrote the German text; agents acting as German-speaking teachers of Chinese
reviewed it (five rounds); no person has reviewed it.** The lessons, their Chinese examples, readings, gaps,
wrong answers and diagrams are those of `zh-grammar` (reviewed there); this pack adds the German titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (11) wrote the German for German speakers from the English lessons of
   `zh-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   German where they help, English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a German native speaker, Sinologist and editor of Chinese textbooks), who did not read earlier
   reports, fixed clear errors in place and listed matters of taste as suggestions. From round 3 on only real errors
   counted as fixes. Rounds were repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 11                 | 116   |
| 2     | 11                 | 42    |
| 3     | 11                 | 70    |
| 4     | 11                 | 20    |
| 5     | 2                  | 0     |

Round 3 mostly made the wording of contrast examples and grammar terms consistent across the pack. Reports:
[`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/zh-de/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/zh-de/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack zh-grammar-de --complete` (every lesson,
   example, key word and level of `zh-grammar` present and the Chinese identical, no markup, lengths).

## Not covered

As in `zh-grammar`. Source issues the reviewers found in the English lessons are listed in their reports. A
German speaker's read-through is still welcome.

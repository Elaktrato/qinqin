# Review state of ja-grammar-de

`humanReviewed: false`. **An AI agent wrote the German text; agents acting as German-speaking teachers of Japanese
reviewed it (three rounds); no person has reviewed it.** The lessons, their Japanese examples, readings, gaps,
wrong answers and diagrams are those of `ja-grammar` (reviewed there); this pack adds the German titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (10) wrote the German for German speakers from the English lessons of
   `ja-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   German where they help, English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a German native speaker, teacher of Japanese at a German university), who did not read earlier
   reports, fixed clear errors in place and listed matters of taste as suggestions. From round 3 on only real errors
   counted as fixes. Rounds were repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 10                 | 173   |
| 2     | 10                 | 26    |
| 3     | 10                 | 0     |

Round 1 mostly made the wording of contrast examples consistent and replaced calques of the English. Reports:
[`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ja-de/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ja-de/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack ja-grammar-de --complete` (every lesson,
   example, key word and level of `ja-grammar` present and the Japanese identical, no markup, lengths).

## Not covered

As in `ja-grammar`. Source issues the reviewers found in the English lessons are listed in their reports. A
German speaker's read-through is still welcome.

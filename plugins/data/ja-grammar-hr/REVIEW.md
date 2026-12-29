# Review state of ja-grammar-hr

`humanReviewed: false`. **An AI agent wrote the Croatian text; agents acting as Croatian-speaking teachers of Japanese
reviewed it (five rounds); no person has reviewed it.** The lessons, their Japanese examples, readings, gaps,
wrong answers and diagrams are those of `ja-grammar` (reviewed there); this pack adds the Croatian titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (10) wrote the Croatian for Croatian speakers from the English lessons of
   `ja-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Croatian where they help, English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Croatian native speaker, lektor teaching Japanese at the University of Zagreb), who did not read earlier
   reports, fixed clear errors in place and listed matters of taste as suggestions. From round 3 on only real errors
   counted as fixes. Rounds were repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 10                 | 69    |
| 2     | 10                 | 38    |
| 3     | 9                  | 8     |
| 4     | 5                  | 3     |
| 5     | 1                  | 0     |

Rounds 1 and 2 mostly applied pack-wide wording rules (Japanese counters are "klasifikator", contrast examples are
introduced as "U kontrastnom primjeru stoji …", vikendom only for a habit) and replaced calques of the English.
Reports: [`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ja-hr/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ja-hr/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack ja-grammar-hr --complete` (every lesson,
   example, key word and level of `ja-grammar` present and the Japanese identical, no markup, lengths).

## Not covered

As in `ja-grammar`. Source issues the reviewers found in the English lessons are listed in their reports. A
Croatian speaker's read-through is still welcome.

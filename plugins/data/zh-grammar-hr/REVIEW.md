# Review state of zh-grammar-hr

`humanReviewed: false`. **An AI agent wrote the Croatian text; agents acting as Croatian-speaking teachers of Chinese
reviewed it (four rounds); no person has reviewed it.** The lessons, their Chinese examples, readings, gaps,
wrong answers and diagrams are those of `zh-grammar` (reviewed there); this pack adds the Croatian titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (11) wrote the Croatian for Croatian speakers from the English lessons of
   `zh-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Croatian where they help, English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Croatian native speaker teaching Chinese), who did not read earlier
   reports, fixed clear errors in place and listed matters of taste as suggestions. From round 3 on only real errors
   counted as fixes. Rounds were repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 11                 | 141   |
| 2     | 11                 | 513   |
| 3     | 11                 | 6     |
| 4     | 6                  | 0     |

Round 2 mostly applied two pack-wide wording rules (量词 is "klasifikator", not "brojevna riječ", which means numeral; contrast examples are introduced with "U kontrastnom primjeru stoji", not the calque "koristi"). Reports:
[`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/zh-hr/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/zh-hr/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack zh-grammar-hr --complete` (every lesson,
   example, key word and level of `zh-grammar` present and the Chinese identical, no markup, lengths).

## Not covered

As in `zh-grammar`. Source issues the reviewers found in the English lessons are listed in their reports. A
Croatian speaker's read-through is still welcome.

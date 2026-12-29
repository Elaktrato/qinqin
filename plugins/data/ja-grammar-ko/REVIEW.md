# Review state of ja-grammar-ko

`humanReviewed: false`. **An AI agent wrote the Korean text; agents acting as Korean-speaking teachers of Japanese
reviewed it (four rounds); no person has reviewed it.** The lessons, their Japanese examples, readings, gaps,
wrong answers and diagrams are those of `ja-grammar` (reviewed there); this pack adds the Korean titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (10) wrote the Korean for Korean speakers from the English lessons of
   `ja-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Korean where they help, English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Korean native speaker teaching Japanese at a Korean university or school, a different one each round), who did not read earlier
   reports, fixed clear errors in place and listed matters of taste as suggestions. From round 3 on only real errors
   counted as fixes. Rounds were repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 10                 | 78    |
| 2     | 10                 | 44    |
| 3     | 10                 | 10    |
| 4     | 3                  | 0     |

Rounds 1 and 2 mostly fixed example registers (plain Japanese as 반말, です・ます as 해요체 or 합니다체, 敬語 with Korean
honorifics), particles after Japanese words and calques of the English. Round 3 replaced 격식체 used for formal
Japanese wording (the term names only the formal speech levels of Korean endings) with 격식 있는 말.
Reports: [`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ja-ko/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ja-ko/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack ja-grammar-ko --complete` (every lesson,
   example, key word and level of `ja-grammar` present and the Japanese identical, no markup, lengths).

## Not covered

As in `ja-grammar`. Source issues the reviewers found in the English lessons are listed in their reports. A
Korean speaker's read-through is still welcome.

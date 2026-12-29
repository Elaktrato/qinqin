# Review state of ja-grammar-es

`humanReviewed: false`. **An AI agent wrote the Spanish text; agents acting as Spanish-speaking teachers of Japanese
reviewed it (four rounds); no person has reviewed it.** The lessons, their Japanese examples, readings, gaps,
wrong answers and diagrams are those of `ja-grammar` (reviewed there); this pack adds the Spanish titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (10) wrote the Spanish for Spanish speakers from the English lessons of
   `ja-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Spanish where they help (ser/estar, the subjunctive, «se», tú/usted against Japanese politeness), English-only
   comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Spanish native speaker from Spain teaching or
   translating Japanese, from a different city each round), who did not read earlier reports, fixed clear errors in
   place and listed matters of taste as suggestions. From round 3 on only real errors counted as fixes. Rounds were
   repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 10                 | 78    |
| 2     | 10                 | 23    |
| 3     | 9                  | 1     |
| 4     | 1                  | 0     |

Rounds 1 and 2 mostly fixed example translations that lost or added meaning, false comparisons with Spanish (the
passive, «pronombre interrogativo» for どこ/いつ), the pretérito perfecto for events of today, and calques of the
English. Round 3 corrected one comparison (させる: Spanish uses two verbs, «hacer» and «dejar»).
Reports: [`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ja-es/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ja-es/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack ja-grammar-es --complete` (every lesson,
   example, key word and level of `ja-grammar` present and the Japanese identical, no markup, lengths).

## Not covered

As in `ja-grammar`. Source issues the reviewers found in the English lessons are listed in their reports (for example
n2-ni-watatte names 九州全域 in the text and 関東全域 in an example). A Spanish speaker's read-through is still welcome.

# Review state of zh-grammar-es

`humanReviewed: false`. **An AI agent wrote the Spanish text; agents acting as Spanish-speaking teachers of Chinese
reviewed it (five rounds); no person has reviewed it.** The lessons, their Chinese examples, readings, gaps,
wrong answers and diagrams are those of `zh-grammar` (reviewed there); this pack adds the Spanish titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (11) wrote the Spanish for Spanish speakers from the English lessons of
   `zh-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Spanish where they help (the subjunctive after «aunque», negative concord, «para» and «por», tú/usted against 您),
   English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Spanish native speaker from Spain teaching
   Chinese, from a different city each round), who did not read earlier reports, fixed clear errors in place and
   listed matters of taste as suggestions. From round 3 on only real errors counted as fixes. Rounds were repeated
   per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 11                 | 84    |
| 2     | 11                 | 44    |
| 3     | 11                 | 1     |
| 4     | 1                  | 1     |
| 5     | 1                  | 0     |

Rounds 1 and 2 mostly fixed example translations that lost or added meaning (从来, 净, 竟, 必定), false comparisons
with Spanish (a classifier "always" needed, «ello» for 它), floors counted as in China rather than Spain, Latin
American wording («qué tan») and calques of the English. Rounds 3 and 4 fixed an ambiguous «solo» and a doubled
object pronoun («le riñó a mi hermano»).
Reports: [`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/zh-es/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/zh-es/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack zh-grammar-es --complete` (every lesson,
   example, key word and level of `zh-grammar` present and the Chinese identical, no markup, lengths).

## Not covered

As in `zh-grammar`. Source issues the reviewers found in the English lessons are listed in their reports (for example
the "row N" cross-references in hsk-3-part-a, and hsk4-prep-zi-dang-suizhe glossing 等 as "until" in its title). A
Spanish speaker's read-through is still welcome.

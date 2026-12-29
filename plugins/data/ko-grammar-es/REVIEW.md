# Review state of ko-grammar-es

`humanReviewed: false`. **An AI agent wrote the Spanish text; agents acting as Spanish-speaking teachers of Korean
reviewed it (three rounds); no person has reviewed it.** The lessons, their Korean examples, pronunciations, gaps and
wrong answers are those of `ko-grammar` (reviewed there, see its `REVIEW.md`); this pack adds the Spanish titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (8) wrote the Spanish for Spanish speakers from the English lessons of
   `ko-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Spanish where they help (the subjunctive after «cuando» and «aunque», relative clauses with «que», speech levels
   against tú/usted without equating them), English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Spanish native speaker from Spain teaching
   Korean at a Spanish university, from a different city each round), who did not read earlier reports, fixed clear
   errors in place and listed matters of taste as suggestions. From round 3 on only real errors counted as fixes.
   Rounds were repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 8                  | 20    |
| 2     | 8                  | 12    |
| 3     | 5                  | 0     |

Pack-wide decisions the rounds applied: floors follow Spain's count (오 층 is the «cuarta planta», with a note that
1층 is the ground floor), -(으)세요 requests to strangers use usted, and 반말 is not presented as the same as tuteo.
Reports: [`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ko-es/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ko-es/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack ko-grammar-es --complete` (every lesson,
   example, key word and level of `ko-grammar` present and the Korean identical, no markup, lengths).

## Not covered

As in `ko-grammar`. Source issues the reviewers found in the English lessons are listed in their reports (for example
l3-b-irregular gives 어렵지만 as a case of ㅂ → 우, though -지만 starts with a consonant; the Spanish says it right). A
Spanish speaker's read-through is still welcome.

# Review state of ko-grammar-ru

`humanReviewed: false`. **An AI agent wrote the Russian text; agents acting as Russian-speaking teachers of Korean
reviewed it (four rounds); no person has reviewed it.** The lessons, their Korean examples, pronunciations, gaps and
wrong answers are those of `ko-grammar` (reviewed there, see its `REVIEW.md`); this pack adds the Russian titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (8) wrote the Russian for Russian speakers from the English lessons of
   `ko-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Russian where they help (cases against particles, verbal aspect, деепричастия for -(으)면서 and -다가,
   speech levels against ты/вы without equating them), English-only comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Russian native speaker teaching
   Korean at a Russian university, from a different city each round), who did not read earlier reports, fixed clear
   errors in place and listed matters of taste as suggestions. From round 3 on only real errors counted as fixes.
   Rounds were repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 8                  | 48    |
| 2     | 8                  | 27    |
| 3     | 7                  | 1     |
| 4     | 1                  | 0     |

Rounds 1 and 2 mostly fixed example translations that lost or added meaning, false comparisons with Russian, calques
of the English and the house rules (ё, «…», вы, Kontsevich spellings). Round 3 fixed one sentence whose second clause
had lost its subject (l4-neurago).
Reports: [`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ko-ru/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ko-ru/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack ko-grammar-ru --complete` (every lesson,
   example, key word and level of `ko-grammar` present and the Korean identical, no markup, lengths).

## Not covered

As in `ko-grammar`. Source issues the reviewers found in the English lessons are listed in their reports (for example
l2-jiman says the ending is tense "after a consonant other than ㄹ" and then makes an exception for ㅎ, and
l4-l-tenikka speaks of "a third person" while its example is about the listener). A Russian speaker's read-through is
still welcome.

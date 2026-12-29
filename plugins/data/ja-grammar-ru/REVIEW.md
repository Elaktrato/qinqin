# Review state of ja-grammar-ru

`humanReviewed: false`. **An AI agent wrote the Russian text; agents acting as Russian-speaking teachers of Japanese
reviewed it (six rounds); no person has reviewed it.** The lessons, their Japanese examples, readings, gaps,
wrong answers and diagrams are those of `ja-grammar` (reviewed there); this pack adds the Russian titles,
summaries, patterns, explanations and example translations. The manifest's attribution and notice say so. Licence:
CC BY-SA 4.0 (`LICENSE`).

## How it was made (2026-12-29)

1. **Draft.** One writer agent per fragment (10) wrote the Russian for Russian speakers from the English lessons of
   `ja-grammar` after its second teacher review: the same rules, warnings and contrast examples, comparisons with
   Russian where they help (verbal aspect, cases against particles, the lack of articles, ты/вы against Japanese
   politeness), English-only
   comparisons dropped.
2. **Review rounds.** A fresh reviewer agent per fragment and round (a Russian native speaker teaching or
   translating Japanese at a Russian university, from a different city each round), who did not read earlier reports, fixed clear errors in
   place and listed matters of taste as suggestions. From round 3 on only real errors counted as fixes. Rounds were
   repeated per fragment until a round found no error.

| Round | Fragments reviewed | Fixes |
| ----- | ------------------ | ----- |
| 1     | 10                 | 85    |
| 2     | 10                 | 94    |
| 3     | 10                 | 3     |
| 4     | 3                  | 3     |
| 5     | 2                  | 2     |
| 6     | 1                  | 0     |

Rounds 1 and 2 mostly fixed example translations that lost or added meaning, false comparisons with Russian, calques
of the English and the house terms (most of round 2: «основа -ます», not «основа на -ます», and «счётный суффикс» for
Japanese counters). Rounds 3 to 5 fixed single errors: a plan rendered with the verb used for intention (予定 against
つもり), «основа на -ない», «глаголы на る» for the one-step verbs (降る is not one), an imperfective «не переставать»,
an impersonal sentence for を禁じ得ない, which speaks of the speaker's own feeling, and a too casual business apology.
Reports: [`docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ja-ru/`](../../../docs/superpowers/reviews/2026-12-29-cjk-grammar-languages/ja-ru/).

3. **Checked by the builder**: `node scripts/build-grammar-pack.mjs --pack ja-grammar-ru --complete` (every lesson,
   example, key word and level of `ja-grammar` present and the Japanese identical, no markup, lengths).

## Not covered

As in `ja-grammar`. Source issues the reviewers found in the English lessons are listed in their reports (for example
the pattern line «V-た ら最後» of n1-taga-saigo, which splits たら). A Russian speaker's read-through is still welcome.

# ko-grammar-pt: review of the Korean grammar lessons explained in European Portuguese

The lessons are the reviewed lessons of `ko-grammar` (see its `REVIEW.md`), written again in European Portuguese for its speakers,
with the same ids and the same Korean examples. **Reviewed by agents acting as European Portuguese-speaking teachers of Korean,
not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** One agent (Claude) per part wrote the titles, summaries, patterns, explanations and example translations.
   A script merged them with the source. The ids, Korean text, gaps, wrong answers and readings are those of the source.
2. **Review.** A fresh agent per part and round compared every lesson and example with the source. The rounds stopped when
   one found nothing blocking: a wrong rule, a wrong translation, a false claim about European Portuguese, or a translation that makes
   a wrong answer right.

| Part | Rounds | Fixes per round | Blocking per round |
|---|---|---|---|
| level-1-part-a | 1 | 1 | 0 |
| level-1-part-b | 1 | 5 | 0 |
| level-2-part-a | 1 | 7 | 0 |
| level-2-part-b | 2 | 2 → 0 | 1 → 0 |
| level-3-part-a | 1 | 3 | 0 |
| level-3-part-b | 2 | 2 → 0 | 1 → 0 |
| level-4-part-a | 1 | 3 | 0 |
| level-4-part-b | 3 | 3 → 4 → 1 | 1 → 1 → 0 |

31 fixes in all, 4 of them blocking. No one reviewed the fixes of the last round of a part again. The briefs and the logs
with the mistakes found in the source are in `docs/superpowers/reviews/2026-12-31-grammar-more-languages/`.

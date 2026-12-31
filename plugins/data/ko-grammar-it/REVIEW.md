# ko-grammar-it: review of the Korean grammar lessons explained in Italian

The lessons are the reviewed lessons of `ko-grammar` (see its `REVIEW.md`), written again in Italian for its speakers,
with the same ids and the same Korean examples. **Reviewed by agents acting as Italian-speaking teachers of Korean,
not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** One agent (Claude) per part wrote the titles, summaries, patterns, explanations and example translations.
   A script merged them with the source. The ids, Korean text, gaps, wrong answers and readings are those of the source.
2. **Review.** A fresh agent per part and round compared every lesson and example with the source. The rounds stopped when
   one found nothing blocking: a wrong rule, a wrong translation, a false claim about Italian, or a translation that makes
   a wrong answer right.

| Part | Rounds | Fixes per round | Blocking per round |
|---|---|---|---|
| level-1-part-a | 1 | 2 | 0 |
| level-1-part-b | 1 | 2 | 0 |
| level-2-part-a | 2 | 2 → 2 | 1 → 0 |
| level-2-part-b | 2 | 5 → 0 | 1 → 0 |
| level-3-part-a | 1 | 4 | 0 |
| level-3-part-b | 1 | 4 | 0 |
| level-4-part-a | 1 | 2 | 0 |
| level-4-part-b | 2 | 4 → 2 | 1 → 0 |

29 fixes in all, 3 of them blocking. No one reviewed the fixes of the last round of a part again. The briefs and the logs
with the mistakes found in the source are in `docs/superpowers/reviews/2026-12-31-grammar-more-languages/`.

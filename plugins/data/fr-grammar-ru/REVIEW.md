# fr-grammar-ru: review of the French grammar lessons explained in Russian

The lessons are the reviewed lessons of `fr-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in Russian for Russian speakers, with the same ids and the same French examples.
**Reviewed by agents acting as Russian-speaking teachers of French, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Russian-speaking teachers of French wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, French text, gap, wrong answer and reading; explain for
   Russian speakers, comparing with Russian where it helps instead of translating the English word for word, leave German
   comparisons out and English ones only where a reader is warned that they come from English; make every translation
   leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as Russian-speaking teachers of French read every fragment against its English source in
   rounds, each with the earlier rounds' logs: is the French grammar right, is every claim about Russian true, is the
   Russian correct and natural, does a translation change the meaning or make a wrong answer right. Mistakes found in
   one pack were added to the writers' guide and checked in every pack.

77 fixes in all. 2 of the 7 parts ended with a round that found no error. The others' last round still
found one to three small slips, fixed in that round, and no round was run after it, so a few may remain.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 3 | 2 → 5 → 1 |
| a1-part-a | 4 | 6 → 2 → 2 → 1 |
| a1-part-b | 3 | 10 → 5 → 1 |
| a2-part-a | 4 | 5 → 2 → 2 → 0 |
| a2-part-b | 4 | 4 → 4 → 2 → 1 |
| b1-part-a | 3 | 9 → 2 → 1 |
| b1-part-b | 3 | 8 → 2 → 0 |

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

## Corrections carried over from the English pack (2026-12-31)

66 texts of `fr-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 64 made the same statement and were corrected, 2 did not. A fresh agent then reviewed the decisions of all
Russian-explained Romance packs together (2 changed, 0 of them blocking), which were not reviewed again. Neither is a person. The examples, answers and readings did not change.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

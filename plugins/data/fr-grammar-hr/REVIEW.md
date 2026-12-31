# fr-grammar-hr: review of the French grammar lessons explained in Croatian

The lessons are the reviewed lessons of `fr-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in Croatian for Croatian speakers, with the same ids and the same French examples.
**Reviewed by agents acting as Croatian-speaking teachers of French, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Croatian-speaking teachers of French wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, French text, gap, wrong answer and reading; explain for
   Croatian speakers, comparing with Croatian where it helps (cases, aspect, enclitics, the formal Vi) instead of
   translating the English word for word, and leave German and English comparisons out; make every Croatian translation
   leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as Croatian-speaking teachers of French read every fragment against its English
   source in rounds, each with the earlier rounds' logs: is the French grammar right, is every claim about Croatian true,
   is the Croatian correct and natural (enclitic position, Croatian rather than Serbian forms, a Croatian je or se that
   could be read as a French word), does a translation change the meaning or make a wrong answer right. A fragment's
   review ended with the first round that found no error. 194 fixes in all.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 7 | 9 → 6 → 4 → 1 → 2 → 1 → 0 |
| a1-part-a | 5 | 9 → 15 → 2 → 2 → 0 |
| a1-part-b | 5 | 1 → 10 → 2 → 3 → 0 |
| a2-part-a | 14 | 10 → 7 → 7 → 3 → 1 → 2 → 2 → 10 → 6 → 3 → 3 → 12 → 1 → 0 |
| a2-part-b | 4 | 5 → 9 → 1 → 0 |
| b1-part-a | 3 | 8 → 9 → 0 |
| b1-part-b | 7 | 9 → 9 → 6 → 1 → 2 → 1 → 0 |

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

## Corrections carried over from the English pack (2026-12-31)

66 texts of `fr-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 63 made the same statement and were corrected, 3 did not. A fresh agent then reviewed the decisions of all
Croatian-explained Romance packs together (6 changed, 1 of them blocking), which were not reviewed again. Neither is a person. The examples, answers and readings did not change.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

# pt-grammar-hr: review of the European Portuguese grammar lessons explained in Croatian

The lessons are the reviewed lessons of `pt-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in Croatian for Croatian speakers, with the same ids and the same European Portuguese examples.
**Reviewed by agents acting as Croatian-speaking teachers of European Portuguese, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Croatian-speaking teachers of European Portuguese wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, European Portuguese text, gap, wrong answer and reading; explain for
   Croatian speakers, comparing with Croatian where it helps (cases, aspect, enclitics, the formal Vi) instead of
   translating the English word for word, and leave German and English comparisons out; make every Croatian translation
   leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as Croatian-speaking teachers of European Portuguese read every fragment against its English
   source in rounds, each with the earlier rounds' logs: is the European Portuguese grammar right, is every claim about Croatian true,
   is the Croatian correct and natural (enclitic position, Croatian rather than Serbian forms, a Croatian je or se that
   could be read as a European Portuguese word), does a translation change the meaning or make a wrong answer right. A fragment's
   review ended with the first round that found no error. 209 fixes in all.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 3 | 9 → 5 → 0 |
| a1-part-a | 8 | 10 → 14 → 3 → 3 → 3 → 1 → 3 → 0 |
| a1-part-b | 7 | 8 → 9 → 4 → 1 → 2 → 9 → 0 |
| a2-part-a | 4 | 11 → 8 → 4 → 0 |
| a2-part-b | 5 | 19 → 8 → 5 → 2 → 0 |
| b1-part-a | 5 | 20 → 9 → 4 → 3 → 0 |
| b1-part-b | 5 | 5 → 22 → 3 → 2 → 0 |

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

## Corrections carried over from the English pack (2026-12-31)

23 texts of `pt-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 23 made the same statement and were corrected, 0 did not. A fresh agent then reviewed the decisions of all
Croatian-explained Romance packs together (6 changed, 1 of them blocking), which were not reviewed again. Neither is a person. The examples, answers and readings did not change.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

# es-grammar-hr: review of the Spanish grammar lessons explained in Croatian

The lessons are the reviewed lessons of `es-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in Croatian for Croatian speakers, with the same ids and the same Spanish examples.
**Reviewed by agents acting as Croatian-speaking teachers of Spanish, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Croatian-speaking teachers of Spanish wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, Spanish text, gap, wrong answer and reading; explain for
   Croatian speakers, comparing with Croatian where it helps (cases, aspect, enclitics, the formal Vi) instead of
   translating the English word for word, and leave German and English comparisons out; make every Croatian translation
   leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as Croatian-speaking teachers of Spanish read every fragment against its English
   source in rounds, each with the earlier rounds' logs: is the Spanish grammar right, is every claim about Croatian true,
   is the Croatian correct and natural (enclitic position, Croatian rather than Serbian forms, a Croatian je or se that
   could be read as a Spanish word), does a translation change the meaning or make a wrong answer right. A fragment's
   review ended with the first round that found no error. 189 fixes in all.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 5 | 8 → 5 → 5 → 3 → 0 |
| a1-part-a | 9 | 14 → 26 → 7 → 3 → 1 → 1 → 2 → 2 → 0 |
| a1-part-b | 6 | 12 → 10 → 4 → 2 → 3 → 0 |
| a2-part-a | 5 | 8 → 8 → 1 → 2 → 0 |
| a2-part-b | 5 | 4 → 10 → 2 → 2 → 0 |
| b1-part-a | 4 | 5 → 6 → 1 → 0 |
| b1-part-b | 5 | 14 → 12 → 4 → 2 → 0 |

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

## Corrections carried over from the English pack (2026-12-31)

27 texts of `es-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 25 made the same statement and were corrected, 2 did not. A fresh agent then reviewed the decisions of all
Croatian-explained Romance packs together (6 changed, 1 of them blocking), which were not reviewed again. Neither is a person. The unstressed *porque* in `a1-question-words` example 7 is now transcribed /poɾke/, as in every Spanish pack.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

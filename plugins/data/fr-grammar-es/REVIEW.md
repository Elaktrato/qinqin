# fr-grammar-es: review of the French grammar lessons explained in Spanish

The lessons are the reviewed lessons of `fr-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in Spanish for Spanish speakers, with the same ids and the same French examples.
**Reviewed by agents acting as Spanish-speaking teachers of French, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Spanish-speaking teachers of French wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, French text, gap, wrong answer and reading; explain for
   Spanish speakers, comparing with Spanish where it helps instead of translating the English word for word, and leave
   German and English comparisons out; make every translation leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as Spanish-speaking teachers of French read every fragment against its English source in
   rounds, each with the earlier rounds' logs: is the French grammar right, is every claim about Spanish true, is the
   Spanish correct and natural, does a translation change the meaning or make a wrong answer right.
3. **Sweep for bare French words.** French and Spanish share many short words (articles, prepositions, conjunctions),
   so a French word left without «» inside a Spanish sentence reads as a Spanish word. Once every part had a round with no
   error, a sweep looked for such words and quoted them (the large count after the first 0), and the rounds after it
   checked again; most fixes of the later rounds are of this kind.

324 fixes in all. 0 of the 7 parts ended with a round that found no error. The other parts' last round still
found a few such quoting slips, fixed in that round, and no round was run after it, so a few may remain.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 5 | 3 → 1 → 0 → 21 → 1 |
| a1-part-a | 6 | 9 → 4 → 2 → 0 → 34 → 16 |
| a1-part-b | 5 | 4 → 1 → 0 → 32 → 6 |
| a2-part-a | 5 | 4 → 1 → 0 → 35 → 19 |
| a2-part-b | 5 | 10 → 4 → 0 → 13 → 8 |
| b1-part-a | 7 | 8 → 5 → 1 → 3 → 0 → 22 → 3 |
| b1-part-b | 5 | 10 → 3 → 0 → 33 → 8 |

A final sweep of the whole pack for study-language words left without quote marks (2026-12-29, after the merge)
fixed 23 more.

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

## Corrections carried over from the English pack (2026-12-31)

66 texts of `fr-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 63 made the same statement and were corrected, 3 did not. A fresh agent then reviewed the decisions of all
Spanish-explained Romance packs together (1 changed, 0 of them blocking), which were not reviewed again. Neither is a person. The examples, answers and readings did not change.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

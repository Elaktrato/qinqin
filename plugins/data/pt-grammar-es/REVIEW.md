# pt-grammar-es: review of the European Portuguese grammar lessons explained in Spanish

The lessons are the reviewed lessons of `pt-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in Spanish for Spanish speakers, with the same ids and the same European Portuguese examples.
**Reviewed by agents acting as Spanish-speaking teachers of European Portuguese, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Spanish-speaking teachers of European Portuguese wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, European Portuguese text, gap, wrong answer and reading; explain for
   Spanish speakers, comparing with Spanish where it helps instead of translating the English word for word, and leave
   German and English comparisons out; make every translation leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as Spanish-speaking teachers of European Portuguese read every fragment against its English source in
   rounds, each with the earlier rounds' logs: is the European Portuguese grammar right, is every claim about Spanish true, is the
   Spanish correct and natural, does a translation change the meaning or make a wrong answer right.
3. **Sweep for bare European Portuguese words.** European Portuguese and Spanish share many short words (articles, prepositions, conjunctions),
   so a European Portuguese word left without «» inside a Spanish sentence reads as a Spanish word. Once every part had a round with no
   error, a sweep looked for such words and quoted them (the large count after the first 0), and the rounds after it
   checked again; most fixes of the later rounds are of this kind.

526 fixes in all. 0 of the 7 parts ended with a round that found no error. The other parts' last round still
found a few such quoting slips, fixed in that round, and no round was run after it, so a few may remain.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 7 | 1 → 1 → 1 → 1 → 0 → 19 → 8 |
| a1-part-a | 7 | 7 → 4 → 3 → 3 → 0 → 59 → 36 |
| a1-part-b | 4 | 2 → 0 → 56 → 41 |
| a2-part-a | 6 | 11 → 2 → 1 → 0 → 63 → 12 |
| a2-part-b | 7 | 4 → 2 → 1 → 1 → 0 → 46 → 15 |
| b1-part-a | 5 | 4 → 3 → 0 → 43 → 8 |
| b1-part-b | 5 | 2 → 2 → 0 → 39 → 25 |

A final sweep of the whole pack for study-language words left without quote marks (2026-12-29, after the merge)
fixed 13 more.

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

## Corrections carried over from the English pack (2026-12-31)

23 texts of `pt-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 23 made the same statement and were corrected, 0 did not. A fresh agent then reviewed the decisions of all
Spanish-explained Romance packs together (1 changed, 0 of them blocking), which were not reviewed again. Neither is a person. The examples, answers and readings did not change.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

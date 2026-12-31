# es-grammar-pt: review of the Spanish grammar lessons explained in European Portuguese

The lessons are the reviewed lessons of `es-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in European Portuguese for Portuguese speakers, with the same ids and the same Spanish examples.
**Reviewed by agents acting as Portuguese-speaking teachers of Spanish, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Portuguese-speaking teachers of Spanish wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, Spanish text, gap, wrong answer and reading; explain for
   Portuguese speakers, comparing with Portuguese where it helps instead of translating the English word for word, and leave
   German and English comparisons out; make every translation leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as Portuguese-speaking teachers of Spanish read every fragment against its English source in
   rounds, each with the earlier rounds' logs: is the Spanish grammar right, is every claim about Portuguese true, is the
   European Portuguese correct and natural, does a translation change the meaning or make a wrong answer right.
3. **Sweep for bare Spanish words.** Spanish and Portuguese share many short words (articles, prepositions, conjunctions),
   so a Spanish word left without «» inside a European Portuguese sentence reads as a European Portuguese word. Once every part had a round with no
   error, a sweep looked for such words and quoted them (the large count after the first 0), and the rounds after it
   checked again; most fixes of the later rounds are of this kind.

315 fixes in all. 0 of the 7 parts ended with a round that found no error. The other parts' last round still
found a few such quoting slips, fixed in that round, and no round was run after it, so a few may remain.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 7 | 4 → 1 → 1 → 1 → 0 → 4 → 5 |
| a1-part-a | 5 | 3 → 1 → 0 → 18 → 6 |
| a1-part-b | 6 | 3 → 3 → 1 → 0 → 41 → 13 |
| a2-part-a | 4 | 2 → 0 → 20 → 8 |
| a2-part-b | 5 | 4 → 1 → 0 → 39 → 12 |
| b1-part-a | 5 | 5 → 1 → 0 → 21 → 16 |
| b1-part-b | 4 | 2 → 0 → 52 → 27 |

A final sweep of the whole pack for study-language words left without quote marks (2026-12-29, after the merge)
fixed 9 more.

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

## Corrections carried over from the English pack (2026-12-31)

27 texts of `es-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 24 made the same statement and were corrected, 3 did not. A fresh agent then reviewed the decisions of all
Portuguese-explained Romance packs together (0 changed, 0 of them blocking), which were not reviewed again. Neither is a person. The unstressed *porque* in `a1-question-words` example 7 is now transcribed /poɾke/, as in every Spanish pack.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

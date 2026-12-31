# es-grammar-it: review of the Spanish grammar lessons explained in Italian

The lessons are the reviewed lessons of `es-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in Italian for Italian speakers, with the same ids and the same Spanish examples.
**Reviewed by agents acting as Italian-speaking teachers of Spanish, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Italian-speaking teachers of Spanish wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, Spanish text, gap, wrong answer and reading; explain for
   Italian speakers, comparing with Italian where it helps instead of translating the English word for word, and leave
   German and English comparisons out; make every translation leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as Italian-speaking teachers of Spanish read every fragment against its English source in
   rounds, each with the earlier rounds' logs: is the Spanish grammar right, is every claim about Italian true, is the
   Italian correct and natural, does a translation change the meaning or make a wrong answer right.
3. **Sweep for bare Spanish words.** Spanish and Italian share many short words (articles, prepositions, conjunctions),
   so a Spanish word left without «» inside a Italian sentence reads as a Italian word. Once every part had a round with no
   error, a sweep looked for such words and quoted them (the large count after the first 0), and the rounds after it
   checked again; most fixes of the later rounds are of this kind.

278 fixes in all. 0 of the 7 parts ended with a round that found no error. The other parts' last round still
found a few such quoting slips, fixed in that round, and no round was run after it, so a few may remain.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 4 | 1 → 0 → 30 → 3 |
| a1-part-a | 7 | 7 → 2 → 1 → 2 → 0 → 26 → 5 |
| a1-part-b | 5 | 3 → 1 → 0 → 27 → 11 |
| a2-part-a | 5 | 4 → 1 → 0 → 65 → 6 |
| a2-part-b | 6 | 4 → 1 → 1 → 0 → 15 → 7 |
| b1-part-a | 4 | 1 → 0 → 7 → 6 |
| b1-part-b | 5 | 4 → 2 → 0 → 25 → 10 |

A final sweep of the whole pack for study-language words left without quote marks (2026-12-29, after the merge)
fixed 19 more.

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

## Corrections carried over from the English pack (2026-12-31)

27 texts of `es-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 25 made the same statement and were corrected, 2 did not. A fresh agent then reviewed the decisions of all
Italian-explained Romance packs together (6 changed, 0 of them blocking), which were not reviewed again. Neither is a person. The unstressed *porque* in `a1-question-words` example 7 is now transcribed /poɾke/, as in every Spanish pack.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

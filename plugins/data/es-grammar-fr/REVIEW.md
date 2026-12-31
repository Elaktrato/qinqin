# es-grammar-fr: review of the Spanish grammar lessons explained in French

The lessons are the reviewed lessons of `es-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in French for French speakers, with the same ids and the same Spanish examples.
**Reviewed by agents acting as French-speaking teachers of Spanish, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as French-speaking teachers of Spanish wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, Spanish text, gap, wrong answer and reading; explain for
   French speakers, comparing with French where it helps instead of translating the English word for word, and leave
   German and English comparisons out; make every translation leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as French-speaking teachers of Spanish read every fragment against its English source in
   rounds, each with the earlier rounds' logs: is the Spanish grammar right, is every claim about French true, is the
   French correct and natural, does a translation change the meaning or make a wrong answer right.
3. **Sweep for bare Spanish words.** Spanish and French share many short words (articles, prepositions, conjunctions),
   so a Spanish word left without «» inside a French sentence reads as a French word. Once every part had a round with no
   error, a sweep looked for such words and quoted them (the large count after the first 0), and the rounds after it
   checked again; most fixes of the later rounds are of this kind.

236 fixes in all. 0 of the 7 parts ended with a round that found no error. The other parts' last round still
found a few such quoting slips, fixed in that round, and no round was run after it, so a few may remain.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 6 | 6 → 1 → 1 → 0 → 7 → 1 |
| a1-part-a | 5 | 10 → 2 → 0 → 21 → 12 |
| a1-part-b | 6 | 3 → 2 → 1 → 0 → 46 → 19 |
| a2-part-a | 4 | 6 → 0 → 14 → 6 |
| a2-part-b | 5 | 5 → 1 → 0 → 14 → 7 |
| b1-part-a | 4 | 1 → 0 → 14 → 5 |
| b1-part-b | 5 | 5 → 2 → 0 → 20 → 4 |

A final sweep of the whole pack for study-language words left without quote marks (2026-12-29, after the merge)
fixed 3 more.

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

## Corrections carried over from the English pack (2026-12-31)

27 texts of `es-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 25 made the same statement and were corrected, 2 did not. A fresh agent then reviewed the decisions of all
French-explained Romance packs together (1 changed, 0 of them blocking), which were not reviewed again. Neither is a person. The unstressed *porque* in `a1-question-words` example 7 is now transcribed /poɾke/, as in every Spanish pack.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

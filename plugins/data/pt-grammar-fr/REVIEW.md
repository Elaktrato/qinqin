# pt-grammar-fr: review of the European Portuguese grammar lessons explained in French

The lessons are the reviewed lessons of `pt-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in French for French speakers, with the same ids and the same European Portuguese examples.
**Reviewed by agents acting as French-speaking teachers of European Portuguese, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as French-speaking teachers of European Portuguese wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, European Portuguese text, gap, wrong answer and reading; explain for
   French speakers, comparing with French where it helps instead of translating the English word for word, and leave
   German and English comparisons out; make every translation leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as French-speaking teachers of European Portuguese read every fragment against its English source in
   rounds, each with the earlier rounds' logs: is the European Portuguese grammar right, is every claim about French true, is the
   French correct and natural, does a translation change the meaning or make a wrong answer right.
3. **Sweep for bare European Portuguese words.** European Portuguese and French share many short words (articles, prepositions, conjunctions),
   so a European Portuguese word left without «» inside a French sentence reads as a French word. Once every part had a round with no
   error, a sweep looked for such words and quoted them (the large count after the first 0), and the rounds after it
   checked again; most fixes of the later rounds are of this kind.

312 fixes in all. 1 of the 7 parts ended with a round that found no error. The other parts' last round still
found a few such quoting slips, fixed in that round, and no round was run after it, so a few may remain.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 4 | 8 → 0 → 28 → 10 |
| a1-part-a | 4 | 2 → 0 → 41 → 16 |
| a1-part-b | 5 | 3 → 1 → 0 → 61 → 3 |
| a2-part-a | 6 | 6 → 2 → 1 → 0 → 16 → 0 |
| a2-part-b | 5 | 7 → 2 → 1 → 0 → 24 |
| b1-part-a | 4 | 1 → 1 → 0 → 24 |
| b1-part-b | 5 | 3 → 1 → 0 → 43 → 7 |

A final sweep of the whole pack for study-language words left without quote marks (2026-12-29, after the merge)
fixed 7 more.

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

## Corrections carried over from the English pack (2026-12-31)

23 texts of `pt-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 23 made the same statement and were corrected, 0 did not. A fresh agent then reviewed the decisions of all
French-explained Romance packs together (1 changed, 0 of them blocking), which were not reviewed again. Neither is a person. The examples, answers and readings did not change.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

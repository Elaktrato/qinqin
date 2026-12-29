# it-grammar-es: review of the Italian grammar lessons explained in Spanish

The lessons are the reviewed lessons of `it-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in Spanish for Spanish speakers, with the same ids and the same Italian examples.
**Reviewed by agents acting as Spanish-speaking teachers of Italian, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Spanish-speaking teachers of Italian wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, Italian text, gap, wrong answer and reading; explain for
   Spanish speakers, comparing with Spanish where it helps instead of translating the English word for word, and leave
   German and English comparisons out; make every translation leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as Spanish-speaking teachers of Italian read every fragment against its English source in
   rounds, each with the earlier rounds' logs: is the Italian grammar right, is every claim about Spanish true, is the
   Spanish correct and natural, does a translation change the meaning or make a wrong answer right.
3. **Sweep for bare Italian words.** Italian and Spanish share many short words (articles, prepositions, conjunctions),
   so a Italian word left without «» inside a Spanish sentence reads as a Spanish word. Once every part had a round with no
   error, a sweep looked for such words and quoted them (the large count after the first 0), and the rounds after it
   checked again; most fixes of the later rounds are of this kind.

293 fixes in all. 0 of the 7 parts ended with a round that found no error. The other parts' last round still
found a few such quoting slips, fixed in that round, and no round was run after it, so a few may remain.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 4 | 2 → 0 → 16 → 1 |
| a1-part-a | 5 | 9 → 4 → 0 → 40 → 8 |
| a1-part-b | 7 | 9 → 2 → 2 → 1 → 0 → 44 → 8 |
| a2-part-a | 5 | 5 → 1 → 0 → 24 → 16 |
| a2-part-b | 7 | 11 → 1 → 1 → 2 → 0 → 21 → 17 |
| b1-part-a | 5 | 4 → 1 → 0 → 12 → 3 |
| b1-part-b | 5 | 5 → 1 → 0 → 17 → 5 |

A final sweep of the whole pack for study-language words left without quote marks (2026-12-29, after the merge)
fixed 12 more.

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

# fr-grammar-zh: review of the French grammar lessons explained in Chinese

The lessons are the reviewed lessons of `fr-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in Chinese for Chinese speakers, with the same ids and the same French examples.
**Reviewed by agents acting as Chinese-speaking teachers of French, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Chinese-speaking teachers of French wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, French text, gap, wrong answer and reading; explain for
   Chinese speakers, comparing with Chinese where it helps instead of translating the English word for word, leave German
   comparisons out and English ones only where a reader is warned that they come from English; make every translation
   leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as Chinese-speaking teachers of French read every fragment against its English source in
   rounds, each with the earlier rounds' logs: is the French grammar right, is every claim about Chinese true, is the
   Chinese correct and natural, does a translation change the meaning or make a wrong answer right. Mistakes found in
   one pack were added to the writers' guide and checked in every pack.

32 fixes in all. 2 of the 7 parts ended with a round that found no error. The others' last round still
found one to three small slips, fixed in that round, and no round was run after it, so a few may remain.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 2 | 1 → 1 |
| a1-part-a | 3 | 3 → 7 → 0 |
| a1-part-b | 2 | 1 → 1 |
| a2-part-a | 3 | 2 → 2 → 1 |
| a2-part-b | 3 | 2 → 3 → 1 |
| b1-part-a | 2 | 2 → 0 |
| b1-part-b | 2 | 3 → 2 |

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

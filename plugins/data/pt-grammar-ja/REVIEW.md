# pt-grammar-ja: review of the European Portuguese grammar lessons explained in Japanese

The lessons are the reviewed lessons of `pt-grammar` (see its `REVIEW.md`, including the second teacher review of
2026-12-29), written again in Japanese for Japanese speakers, with the same ids and the same European Portuguese examples.
**Reviewed by agents acting as Japanese-speaking teachers of European Portuguese, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Japanese-speaking teachers of European Portuguese wrote one fragment each from the
   English-explained source, with a guide: keep every id, row, European Portuguese text, gap, wrong answer and reading; explain for
   Japanese speakers, comparing with Japanese where it helps instead of translating the English word for word, leave German
   comparisons out and English ones only where a reader is warned that they come from English; make every translation
   leave only the right answer for its gap; run the build check.
2. **Review.** Fresh agents acting as Japanese-speaking teachers of European Portuguese read every fragment against its English source in
   rounds, each with the earlier rounds' logs: is the European Portuguese grammar right, is every claim about Japanese true, is the
   Japanese correct and natural, does a translation change the meaning or make a wrong answer right. Mistakes found in
   one pack were added to the writers' guide and checked in every pack.

32 fixes in all. 3 of the 7 parts ended with a round that found no error. The others' last round still
found one to three small slips, fixed in that round, and no round was run after it, so a few may remain.

| Part | Rounds | Errors fixed per round |
|---|---|---|
| sounds | 2 | 1 → 0 |
| a1-part-a | 2 | 1 → 1 |
| a1-part-b | 2 | 4 → 1 |
| a2-part-a | 3 | 6 → 3 → 1 |
| a2-part-b | 3 | 3 → 2 → 0 |
| b1-part-a | 2 | 3 → 0 |
| b1-part-b | 3 | 3 → 2 → 1 |

The review logs are kept with the project's working files (`grammar-more-languages/review/` in the project files),
not in the repository.

## Corrections carried over from the English pack (2026-12-31)

23 texts of `pt-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 23 made the same statement and were corrected, 0 did not. A fresh agent then reviewed the decisions of all
Japanese-explained Romance packs together (2 changed, 0 of them blocking), which were not reviewed again. Neither is a person. The examples, answers and readings did not change.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

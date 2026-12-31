# es-grammar-ko: review of the Spanish grammar lessons explained in Korean

The lessons are the reviewed lessons of `es-grammar` (see its `REVIEW.md`), written again in Korean for Korean speakers,
with the same ids and the same Spanish examples. **Reviewed by agents acting as Korean-speaking teachers of Spanish, not
yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Korean-speaking teachers of Spanish wrote one part each from the
   English-explained source: only the label, title, summary, pattern, body and translations; a script merged them with the
   source, so ids, Spanish text, gaps, wrong answers and readings are the source's.
2. **Review.** Fresh agents acting as strict Korean-speaking teachers of Spanish read every lesson and example against the
   source, until a round found nothing blocking: a wrong rule, a wrong translation, a false claim about Korean, or a
   translation that makes a wrong answer right.

| Part | Rounds | Fixes per round | Blocking per round |
|---|---|---|---|
| sounds | 2 | 5 → 10 | 1 → 0 |
| a1-part-a | 2 | 5 → 7 | 1 → 0 |
| a1-part-b | 2 | 6 → 0 | 2 → 0 |
| a2-part-a | 1 | 1 | 0 |
| a2-part-b | 2 | 6 → 0 | 1 → 0 |
| b1-part-a | 2 | 4 → 2 | 2 → 0 |
| b1-part-b | 2 | 8 → 1 | 2 → 0 |

55 fixes in all, 9 of them blocking. The fixes of a part's last round were not reviewed again. Most second-round fixes
narrow a statement that is too sweeping in the English source as well; there the Korean is more careful than `es-grammar`.

The briefs, the logs and the list of source issues are in
`docs/superpowers/reviews/2026-12-31-romance-grammar-korean/`.

## Corrections carried over from the English pack (2026-12-31)

27 texts of `es-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 6 made the same statement and were corrected, 21 did not. A fresh agent then reviewed the decisions of all
Korean-explained Romance packs together (3 changed, 1 of them blocking), which were not reviewed again. Neither is a person. The unstressed *porque* in `a1-question-words` example 7 is now transcribed /poɾke/, as in every Spanish pack.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

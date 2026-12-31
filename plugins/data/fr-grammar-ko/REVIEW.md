# fr-grammar-ko: review of the French grammar lessons explained in Korean

The lessons are the reviewed lessons of `fr-grammar` (see its `REVIEW.md`), written again in Korean for Korean speakers,
with the same ids and the same French examples. **Reviewed by agents acting as Korean-speaking teachers of
French, not yet by a person** (the manifest notice says so).

## How it was made

1. **Writing.** Seven agents (Claude) acting as Korean-speaking teachers of French wrote one part each from the
   English-explained source: only the label, title, summary, pattern, body and translations; a script merged them with the
   source, so ids, French text, gaps, wrong answers and readings are the source's.
2. **Review.** Fresh agents acting as strict Korean-speaking teachers of French read every lesson and example against
   the source, until a round found nothing blocking: a wrong rule, a wrong translation, a false claim about Korean, or a
   translation that makes a wrong answer right.
3. **Particles.** A script listed the Korean particle after every French word, and the ones that did not fit the word's
   last sound were corrected.

| Part | Rounds | Fixes per round | Blocking per round |
|---|---|---|---|
| sounds | 1 | 10 | 0 |
| a1-part-a | 1 | 15 | 0 |
| a1-part-b | 2 | 22 → 4 | 1 → 0 |
| a2-part-a | 1 | 7 | 0 |
| a2-part-b | 1 | 4 | 0 |
| b1-part-a | 1 | 9 | 0 |
| b1-part-b | 2 | 15 → 0 | 2 → 0 |

86 fixes in all, 3 of them blocking. The fixes of a part's last round, and the particle corrections, were not reviewed
again. Where a statement of the English source was too sweeping, the Korean is mostly narrower than `fr-grammar`.

The briefs, the logs and the list of source issues are in
`docs/superpowers/reviews/2026-12-31-romance-grammar-korean/`.

## Corrections carried over from the English pack (2026-12-31)

66 texts of `fr-grammar` were corrected on 2026-12-31 (statements that were wrong or too absolute). One agent compared each with this
pack: 22 made the same statement and were corrected, 44 did not. A fresh agent then reviewed the decisions of all
Korean-explained Romance packs together (3 changed, 1 of them blocking), which were not reviewed again. Neither is a person. The examples, answers and readings did not change.
Logs: `docs/superpowers/reviews/2026-12-31-romance-grammar-translation-fixes/`.

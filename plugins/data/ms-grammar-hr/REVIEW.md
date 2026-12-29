# Malay grammar explained in Croatian: review notes

`humanReviewed: false`. The 82 lessons were written for qinqin by an AI model and **reviewed by agents acting as
Croatian-speaking teachers of Malay, not yet by a person**; the manifest's attribution and notice say so. The
Malay examples, gaps and wrong answers are those of `ms-grammar` and were reviewed there. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **From the reviewed source lessons.** One writer agent per fragment took the lessons of `ms-grammar` and wrote label,
   title, summary, pattern, body and every translation again for Croatian speakers: comparisons with the source's
   explanation language dropped, comparisons with Croatian added where they are true. `tw.py merge` and the twin
   check of `scripts/build-grammar-pack.mjs` confirm that every Malay field (ids, levels, tags, words, example
   text, focus, distractors, readings, word-order flags) equals the source's.
2. **Fresh reviewers, round after round**, one per fragment and a new strict teacher persona each round, who could
   not change a Malay field (they reported problems in the source instead). A fragment was reviewed again until a
   round found nothing blocking (a wrong rule, a wrong translation, a misleading comparison, a language error).

## Rounds

| Round | Fragments reviewed | Changes logged | Blocking |
|---|---|---|---|
| 1 | 7 | 87 | 14 |
| 2 | 7 | 64 | 6 |
| 3 | 5 | 32 | 0 |

183 changes in all. The review logs (one line per change) are kept with the project's working files, not in the
repository.

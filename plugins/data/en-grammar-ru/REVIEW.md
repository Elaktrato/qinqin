# English grammar explained in Russian: review notes

`humanReviewed: false`. The 113 lessons were written for qinqin by an AI model and **reviewed by agents acting as
Russian-speaking teachers of English, not yet by a person**; the manifest's attribution and notice say so. The
English examples, gaps and wrong answers are those of `en-grammar-de` and were reviewed there. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **From the reviewed source lessons.** One writer agent per fragment took the lessons of `en-grammar-de` and wrote label,
   title, summary, pattern, body and every translation again for Russian speakers: comparisons with the source's
   explanation language dropped, comparisons with Russian added where they are true. `tw.py merge` and the twin
   check of `scripts/build-grammar-pack.mjs` confirm that every English field (ids, levels, tags, words, example
   text, focus, distractors, readings, word-order flags) equals the source's.
2. **Fresh reviewers, round after round**, one per fragment and a new strict teacher persona each round, who could
   not change a English field (they reported problems in the source instead). A fragment was reviewed again until a
   round found nothing blocking (a wrong rule, a wrong translation, a misleading comparison, a language error).

## Rounds

| Round | Fragments reviewed | Changes logged | Blocking |
|---|---|---|---|
| 1 | 12 | 246 | 32 |
| 2 | 11 | 167 | 10 |
| 3 | 5 | 53 | 0 |

466 changes in all. The review logs (one line per change) are kept with the project's working files, not in the
repository.

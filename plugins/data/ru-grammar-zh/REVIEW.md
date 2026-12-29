# Russian grammar explained in Chinese: review notes

`humanReviewed: false`. The 91 lessons were written for qinqin by an AI model and **reviewed by agents acting as
Chinese-speaking teachers of Russian, not yet by a person**; the manifest's attribution and notice say so. The
Russian examples, gaps and wrong answers are those of `ru-grammar` and were reviewed there. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **From the reviewed source lessons.** One writer agent per fragment took the lessons of `ru-grammar` and wrote label,
   title, summary, pattern, body and every translation again for Chinese speakers: comparisons with the source's
   explanation language dropped, comparisons with Chinese added where they are true. `tw.py merge` and the twin
   check of `scripts/build-grammar-pack.mjs` confirm that every Russian field (ids, levels, tags, words, example
   text, focus, distractors, readings, word-order flags) equals the source's.
2. **Fresh reviewers, round after round**, one per fragment and a new strict teacher persona each round, who could
   not change a Russian field (they reported problems in the source instead). A fragment was reviewed again until a
   round found nothing blocking (a wrong rule, a wrong translation, a misleading comparison, a language error).

## Rounds

| Round | Fragments reviewed | Changes logged | Blocking |
|---|---|---|---|
| 1 | 6 | 47 | 3 |
| 2 | 3 | 28 | 1 |
| 3 | 1 | 3 | 0 |

78 changes in all. The review logs (one line per change) are kept with the project's working files, not in the
repository.

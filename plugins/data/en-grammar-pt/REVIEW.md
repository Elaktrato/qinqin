# English grammar explained in European Portuguese: review notes

`humanReviewed: false`. The 113 lessons were written for qinqin by an AI model and **reviewed by agents acting as
European Portuguese-speaking teachers of English, not yet by a person**; the manifest's attribution and notice say so. The
English examples, gaps and wrong answers are those of `en-grammar-de` and were reviewed there. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **From the reviewed source lessons.** One writer agent per fragment took the lessons of `en-grammar-de` and wrote label,
   title, summary, pattern, body and every translation again for European Portuguese speakers: comparisons with the source's
   explanation language dropped, comparisons with European Portuguese added where they are true. `tw.py merge` and the twin
   check of `scripts/build-grammar-pack.mjs` confirm that every English field (ids, levels, tags, words, example
   text, focus, distractors, readings, word-order flags) equals the source's.
2. **Fresh reviewers, round after round**, one per fragment and a new strict teacher persona each round, who could
   not change a English field (they reported problems in the source instead). A fragment was reviewed again until a
   round found nothing blocking (a wrong rule, a wrong translation, a misleading comparison, a language error).

## Rounds

| Round | Fragments reviewed | Changes logged | Blocking |
|---|---|---|---|
| 1 | 12 | 84 | 1 |
| 2 | 1 | 3 | 0 |

87 changes in all. The review logs (one line per change) are kept with the project's working files, not in the
repository.

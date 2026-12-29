# Lithuanian grammar explained in European Portuguese: review notes

`humanReviewed: false`. The 88 lessons were written for qinqin by an AI model and **reviewed by agents acting as
European Portuguese-speaking teachers of Lithuanian, not yet by a person**; the manifest's attribution and notice say so. The
Lithuanian examples, gaps and wrong answers are those of `lt-grammar` and were reviewed there. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **From the reviewed source lessons.** One writer agent per fragment took the lessons of `lt-grammar` and wrote label,
   title, summary, pattern, body and every translation again for European Portuguese speakers: comparisons with the source's
   explanation language dropped, comparisons with European Portuguese added where they are true. `tw.py merge` and the twin
   check of `scripts/build-grammar-pack.mjs` confirm that every Lithuanian field (ids, levels, tags, words, example
   text, focus, distractors, readings, word-order flags) equals the source's.
2. **Fresh reviewers, round after round**, one per fragment and a new strict teacher persona each round, who could
   not change a Lithuanian field (they reported problems in the source instead). A fragment was reviewed again until a
   round found nothing blocking (a wrong rule, a wrong translation, a misleading comparison, a language error).

## Rounds

| Round | Fragments reviewed | Changes logged | Blocking |
|---|---|---|---|
| 1 | 7 | 35 | 5 |
| 2 | 4 | 15 | 2 |
| 3 | 2 | 4 | 0 |

54 changes in all. The review logs (one line per change) are kept with the project's working files, not in the
repository.

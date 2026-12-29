# German grammar explained in European Portuguese: review notes

`humanReviewed: false`. The 109 lessons were written for qinqin by an AI model and **reviewed by agents acting as
European Portuguese-speaking teachers of German, not yet by a person**; the manifest's attribution and notice say so. The
German examples, gaps and wrong answers are those of `de-grammar-hr` and were reviewed there. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **From the reviewed source lessons.** One writer agent per fragment took the lessons of `de-grammar-hr` and wrote label,
   title, summary, pattern, body and every translation again for European Portuguese speakers: comparisons with the source's
   explanation language dropped, comparisons with European Portuguese added where they are true. `tw.py merge` and the twin
   check of `scripts/build-grammar-pack.mjs` confirm that every German field (ids, levels, tags, words, example
   text, focus, distractors, readings, word-order flags) equals the source's.
2. **Fresh reviewers, round after round**, one per fragment and a new strict teacher persona each round, who could
   not change a German field (they reported problems in the source instead). A fragment was reviewed again until a
   round found nothing blocking (a wrong rule, a wrong translation, a misleading comparison, a language error).

## Rounds

| Round | Fragments reviewed | Changes logged | Blocking |
|---|---|---|---|
| 1 | 8 | 54 | 5 |
| 2 | 5 | 24 | 1 |
| 3 | 1 | 5 | 0 |

83 changes in all. The review logs (one line per change) are kept with the project's working files, not in the
repository.

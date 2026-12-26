# en-levels: how the English word levels were placed and reviewed

`levels-placements.tsv` holds qinqin's own estimate of the CEFR level (≈ A1–B2) at which a learner meets each word. It
is **not an official CEFR list**: no openly licensed English CEFR word list exists (the English Vocabulary Profile, the
Oxford 3000/5000 and Cambridge's lists are copyrighted), so the levels were placed, as for German, Lithuanian and
Malay, by agents acting as teachers of English as a foreign language (British English, CEFR coursebooks for adults),
**not yet by a person**.

## Placing

The 8,000 most frequent words of `en-frequency` that `en-words` has (2026-12-25 build) went to the teachers in eight
batches of 1,000, each line with the word's frequency rank, its parts of speech and its first dictionary meaning as a
hint. Each word got A1, A2, B1, B2 or "-": beyond B2, a name, a sound such as *hmm*, a slang-only word, an inflected
form listed as a word of its own (*days*, *going*) or an American-only word. The guide: A1 about the 500–700 most
basic words, A2 the next 1,000, B1 the next 1,500, B2 the next 2,000, judged by usefulness to a learner rather than by
the subtitle rank (films over-rank police, crime and swearing words).

## Review

Each level's list, and the list of dropped words, was then read once by another teacher agent, who moved only the
words most teachers would agree were placed wrongly:

| List | Moves |
| --- | --- |
| A1 | none |
| A2 | 13 (3 to A1, 8 to B1, 2 dropped) |
| B1 | 118 (11 to A2, 105 to B2, 2 dropped) |
| B2 | 81 (1 to B1, 80 dropped as C1 or beyond) |
| dropped | 6 brought back (*no-one*, *pants* as the British clothes word, *written*, *Greek*, *found*, *being*) |

Afterwards the lower-case forms of capitalised words were corrected (*Greek*, *Indian*, *Christian* and *Ms*:
FrequencyWords writes every word in lower case, so en-frequency gave *greek*'s count to the lower-case entry, another
word), the abbreviations *dr.* and *ms.* dropped (*Dr* and *Ms* stay) and the eleven months the placing had dropped as
names added at A1 beside *October*. A last check added core words the placing had missed, most of them outside the 8,000
because their counts went to another entry: *Miss*, *seventy*, *ninety*, *bored*, *interested* and *trousers* at A1,
*worried*, *surprised* and *pleased* at A2, *embarrassed* at B1. The result is 6,046 words: ≈ A1 574, ≈ A2 1,054, ≈ B1
1,886, ≈ B2 2,532. A word can be a level off; corrections are welcome. Rebuild the pack after editing the placements
(`docs/wiki/Data-and-licences.md`, `en-levels`).
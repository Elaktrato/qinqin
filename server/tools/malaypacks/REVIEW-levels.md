# ms-levels: how the levels were placed

No official CEFR word list for Malay exists, and no openly licensed Malay level list was found (2026-12-23), so
`ms-levels` is qinqin's own estimate, labelled "not an official list", like `de-levels`.

**Candidates.** The 7,000 most frequent words of `ms-frequency` (a local build with the AI meanings, so every candidate
is a headword of `enwiktionary-ms-en` or `ms-en-ai`), each with its part of speech and up to three English meanings.

**Round 1.** Four agents acting as teachers of Standard Malay (as used in Malaysia) to adult foreign learners placed
1,750 words each as A1, A2, B1, B2 or no level. No level for: names and English-spelled country names; plain affixed
and clitic forms whose root is a headword (di- passives, bare -kan/-i imperatives, -nya forms), unless a textbook teaches
them as words (makanan, pekerjaan, bermain, dibenarkan); Indonesian-only words (mobil, kantor, bisa "can"); English
words, typos and run-together spellings; words above B2; swear words and slurs. Everyday colloquial words (tak, nak,
dah, je, ni, tu) got A1 or A2. Result: A1 394, A2 1,328, B1 2,802, B2 1,534, no level 942.

**Round 2.** Each slice drifted (few A1, too many B1), so three agents each saw one level group across the whole list:
A1+A2, B1, B2+no level. They moved words between levels and applied one rule for derived verbs (the form a textbook
teaches gets the level, usually the meN-/ber- form). 1,396 words moved. Result: A1 524, A2 1,174, B1 1,756, B2 2,385,
no level 1,161; 5,839 words in `levels-placements.tsv`.

Known limits: A1 stays smaller than a typical course's first level, because the teachers only promoted words they were
sure of; frequency comes from subtitles, so school, shopping and travel words may be missing from the candidates.
Working files (round answers and change lists) were kept outside the repository.

# Teacher review of the Korean sentences (ko-sentences-tatoeba-en and -de, #209)

**Not reviewed yet.** The packs are built by the `korean-packs` workflow (Tatoeba's downloads cannot be reached from
the development containers). Its first full run writes `review-ko.tsv` (the sentences shown under the most frequent
words, both translation languages) and `report-ko.txt` (the filing counts: ambiguous readings, homographs, words the
ko-lemma rules lead to no ko-words entry). The review reads that sample as native-speaker teachers of Korean would,
and writes the sentences to leave out into `skip-ko.tsv`, one line each with its reason: unnatural or wrong Korean, a
wrong or misleading translation, offensive content, or a sentence filed under a word it does not use (a homograph the
level ranking chose wrongly, such as 배 "pear" for 배 "ship"). Entries whose sentences are almost all filed wrongly go
to `skipWords` in rules.json instead, and a form that should go to another lemma to `preferLemmas`.

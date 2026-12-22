# pt-frequency test

FrequencyWords https://github.com/hermitdave/FrequencyWords at 525f9b5, testdata/list.txt; 30 pt-words entries with 94 forms.

## The list

- lines: 41 (malformed: 2)
- forms of a word: 21 (61.2% of the running words)
- spellings from before 1990 counted for today's word: 2 (8.7%): óptimo → ótimo, acção → ação
- forms spellings.tsv leads to a word: 3 (3.9%)
- verbs with clitic pronouns counted for the verb: 8 (17.0%): deixa-me → deixar, fazê-lo → fazer, dá-me → dar, vemo-nos → ver, dar-lhe-ei → dar, pô-lo → pôr, fá-lo → fazer, chama-se → chamar
- listed forms kept out by the stoplist: 1 (oh 3200)
- listed forms of a stoplisted name, kept out (a lower-case word written alike takes no name's count): 1 (maria 3000)
- entries that are a form of another word and take no count of their own (formentries.go; their form counts for that word): 0 (); the most frequent: 
- entries a sense calls the plural or feminine of a word with at least half their headword's count as evidence, no count of their own: 0: 
- forms counted for the word they are written without its accents (unaccented.go: historia for história, not historiar): 0: 
- no word: 3 (0.4%)
- counts not given to a word of the form that is not established (under half the best one's evidence): 2
- spellings.tsv lines that matched no listed form or no word: 1 nada-disto

## pt-frequency

- words with a count: 23, in 22 rows (words of one headword share a row)
- Brazilian words with a count (variety BR; ranked, never in the Top decks): 2; the most frequent: trem 2900, ônibus 900
- spellings from before 1990 that kept a count (variety pre1990; no spelling of today found, never in the Top decks; spellings.tsv may lead them): 0; the most frequent: 
- Brazilian by brazilian.tsv but not marked BR in pt-words (no count; label them in P2's variety overrides): 1: cadê|adv (90; pt-PT onde está)
- kept out by the stoplist: 1: caralho|noun (600)
- stoplist lines that matched no counted word or listed form: 1 list:nunca-listado

## The Top 500 as the decks take it

The first 20 rows of a taught word, for the teacher review of REVIEW.md:

que, não, para, ótimo, deixar, ação, parar, dar, fazer, comboio, colher, rosa, ver, autocarro, pacto, casa, pôr, chamar, guarda-chuva, doutor

## The most frequent forms with no word

Forms pt-words has no word or table form for (pt-forms, P3, will lead many of them to their words; names and noise belong in stoplist.tsv):

xpto-me 150, bem-vindo 120, zzz 50

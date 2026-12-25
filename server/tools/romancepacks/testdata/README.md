# romancepacks test data

- `enwiktionary-fr.jsonl`: entries of kaikki.org's extract of English Wiktionary's French entries (CC BY-SA 4.0,
  Wiktionary contributors), cut down to the fields the build reads (no translations, etymologies, examples or audio).
  They cover the build's rules: full verb tables with the passé simple and the auxiliary (parler, être, aller, rentrer),
  an impersonal verb (pleuvoir), a transcription among the forms (parler's "paʁl"), genders from the fr-noun head
  (élève mfbysense, gens m-p, livre m and f as two entries), a noun with its feminine counterpart (chien), a female
  equivalent's page that is an entry too (actrice), a pronoun form that is an entry (eux), adjectives with one form for
  both genders (facile) or four (beau), form pages (belle, yeux, rentrée naming the participle rentré), the
  contractions du and au with their parts (de, le), Quebec and North American senses and pronunciations (char,
  bonjour, magasiner), spellings (cuiller, an alternative spelling; ognon, the 1990 reform's spelling, linked only in
  its gloss); then hand-written lines: a misspelling (acceuil), an English entry, a letter and an unreadable line.
- `dewiktionary-fr.jsonl`: entries of the extract of German Wiktionary's French entries, cut down the same way: German
  meanings joined to the English entries (le livre and la livre told apart by gender), and words English Wiktionary
  lacks (fute, taco).
- `dewiktionary-de.jsonl` and `enwiktionary-en.jsonl`: hand-written German and English entries whose translation tables
  fill the meanings of words with none in that language (pognon, déjeuner held back as only the other regions'
  meaning; taco, fute).
- `gloss-overrides-sample.tsv`: gloss overrides of each kind (replaced, removed, added first, one finding no gloss).
- `enwiktionary-it.jsonl` and `dewiktionary-it.jsonl`: the Italian sample, cut down the same way: verb tables with the
  stress marks to take off and the tagged auxiliary (parlare, essere, andare, avere's hò and dare's dò beside dà, lavarsi
  with its pronoun), a plural in -a (uovo, uova), adjectives (bello with bell'), the articles and elided headwords (il,
  lo, la, l', c', po', da'), contractions (del, dell', nel with di, in), form pages (parlo, uova, belle, dà) and a
  Tuscan word (babbo). The Italian build reads no fill extracts.
- `golden/`: the build of these files (`go test ./tools/romancepacks/ -run TestGolden -update` rewrites it and
  `golden-it/`, the Italian sample's build).

The entries were cut from the extracts of 2026-12-25 with a script that is not kept; edit the files by hand.

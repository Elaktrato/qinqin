# spanishpacks test data

- `enwiktionary-es.jsonl`: a hand-written stand-in for kaikki.org's extract of English Wiktionary's Spanish entries, in
  wiktextract's English-edition schema (one JSON object per line). Wording in Wiktionary's style, written for the tests
  (CC BY-SA 4.0, qinqin contributors), not copied from Wiktionary. It covers the build's rules: a full regular table
  (hablar, with voseo's forms, the -se imperfect subjunctive, the table of forms with pronouns joined and the pronominal
  table after it, and an obsolete alternative form), irregular verbs sharing a form (ser, ir: fui), an impersonal verb
  (llover), the IPA of Spain listed before seseo's (decir), genders from the es-noun head (casa f, estudiante
  mfbysense, mar mfequiv, gafas f-p, capital m and f as two entries), a noun with its feminine counterpart (hijo, hija),
  adjectives with one form for both genders (feliz) or four (bonito), Spain and Latin American words and senses
  (ordenador, computadora, carro with a Latin American and a Peruvian sense, jugo of the Canaries and Latin America,
  vale, gafas), a Latin American pronunciation only (che), spellings (zebra, an obsolete spelling of cebra; Iraq, a
  superseded one; guiski, whose headword is missing; a misspelling, Qatar; an initialism, bpd), the contractions del
  and al with their parts, form pages (bonita, casas, dámelo, dímelo with its verb named inside the gloss), a sense
  with a parent (banco), object pronouns written as forms of the subject pronoun (lo, whose page has no other sense;
  me, beside a Latin American sense), a participle of the Americas only and an archaic one (escribir: escripto,
  scripto), a letter, another language and an unreadable line.
- `dewiktionary-es.jsonl`: the same for German Wiktionary's Spanish entries (German edition's schema): German meanings
  joined to the English entries (casa, coche, carro with a Lateinamerika label, capital by IPA among homographs, zebra
  through its spelling to cebra) and a word English Wiktionary lacks (tortilla).
- `dewiktionary-de.jsonl` and `enwiktionary-en.jsonl`: German and English entries whose translation tables fill the
  meanings of words with none in that language (estudiante, ordenador with Spain's label, computadora with Latin
  America's, hablar; tortilla).
- `gloss-overrides-sample.tsv`: lines of each kind of gloss override (replaced, removed, added first and last, one
  finding no gloss) for the sample build.
- `golden/`: the build of these files (`go test ./tools/spanishpacks/ -run TestGolden -update` rewrites it).

The generator these lines were written with is not kept; edit the files by hand.

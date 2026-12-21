# portuguesepacks test data

- `enwiktionary-pt.jsonl`: a hand-written stand-in for kaikki.org's extract of English Wiktionary's Portuguese
  entries, in wiktextract's English-edition schema (one JSON object per line). Wording in Wiktionary's style, written
  for the tests (CC BY 4.0, qinqin contributors), not copied from Wiktionary. It covers every rule of the build: full
  conjugations (ser, ir, pôr, dar, haver, falar with Portugal's falámos beside Brazil's falamos, colher), an impersonal
  verb (chover), double participles (aceitar: aceite, aceitado, aceito), nouns and adjectives with plural and feminine
  forms (pão, mão, cão, alemão, casa, bom, feliz, estudante, capital by sense), Portugal and Brazil words (autocarro,
  ônibus, equipa, time, comboio, trem, pequeno-almoço, telemóvel, celular), senses of both countries (rapariga),
  homographs told apart by IPA (sede [e]/[ɛ], colher verb/noun), a Brazilian homograph that is a spelling (fato "fact"
  and fato "suit"), European spellings filed under the Brazilian one (facto, económico, ténis, contacto, bebé), double
  spellings with two full pages (sector, setor), pre-reform spellings (acção, óptimo) and an obsolete one (pharmacia), a
  contractions with their parts (do: de, o, an article and a pronoun; pelo: Wiktionary's per + lo; mo: me + o), the pronouns se and lhe (#741: the clitics a lookup
  names), a hyphenated noun (guarda-chuva), form pages (pães, falámos, falaste of a verb with a table; minha and
  meus of the determiner meu, the diminutive casinha: pt-forms indexes them), a letter, another language and an
  unreadable line.
- `dewiktionary-pt.jsonl`: the same for German Wiktionary's Portuguese entries (German edition's schema): German
  meanings with Brasilien/Portugal labels and a register label, homographs with IPA, a Brazilian spelling's page
  (econômico), words English Wiktionary lacks (bica, saudade, with their forms table), a form page and a German word.
- `golden/`: what `build` writes for them with `../variety-overrides.tsv` (`go test ./tools/portuguesepacks -run Golden
  -update` rewrites it after a deliberate change; read the diff).

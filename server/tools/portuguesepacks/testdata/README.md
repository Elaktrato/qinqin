# portuguesepacks test data

- `enwiktionary-pt.jsonl`: a hand-written stand-in for kaikki.org's extract of English Wiktionary's Portuguese
  entries, in wiktextract's English-edition schema (one JSON object per line). Wording in Wiktionary's style, written
  for the tests (CC BY-SA 4.0, qinqin contributors), not copied from Wiktionary. It covers every rule of the build: full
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
  After the first real build (2026-12-22) it also holds lines in the real extract's shapes: `etymology_number` as a
  string (fato), pages whose only meaning points at a spelling with no `alt_of` link (quilómetro, connosco, oxigênio,
  acção, acto, óptimo, dahi; planear and Madrid, "standard form" pairs that are two words; bidé, a "form" that is a
  spelling), an `alt_of` pre-reform spelling dated 1911 (theatro), and variant forms that are no spellings (tar, bãim,
  tlmv, oitubro, Madride, SE, PM, até, ao).
  For the native-teacher round 1 on the real build (REVIEW.md, D1–D7, D14–D16) it holds, in the same shapes:
  "(Portugal) alternative form" pairs (aspeto, a spelling pair; brócolos, terrar, friolento, other words), archaic,
  dated and obsolete forms and spellings (pera, auga, durmir, Mecca, uaçu), an obsolete form that is a plural (araçás),
  a Brazilian region's sense on a page a European spelling takes (bidê), Brazilian and European pre-reform dates
  (traquéia, sôbre, dêem), the 1931 agreement's prescribed spellings (taxi, lapis), obsolete spellings of forms (nos,
  darão), region labels (guri, bagual, caneco, rapazio, mandinga), a country inside a phrase (anarcopunk, logar), a
  misspelling (Azerbeijão), eye-dialect spellings (véio) and the misspellings an override makes former spellings
  (pêras, coadopção) and a European "alternative form" an override dates to 1990 (carácter).
- `dewiktionary-pt.jsonl`: the same for German Wiktionary's Portuguese entries (German edition's schema): German
  meanings with Brasilien/Portugal labels and a register label, homographs with IPA, a Brazilian spelling's page
  (econômico), words English Wiktionary lacks (bica, saudade, with their forms table; petiscar, for the English fill), a form page and a German word.
- `dewiktionary-de.jsonl` and `enwiktionary-en.jsonl` (#742): the same for German Wiktionary's German entries and
  English Wiktionary's English entries, whose translation tables fill the words with no meaning in a pair: one line per
  rule of the teachers' review (`../REVIEW.md`, "P4"): Portugal and Brazil qualifiers, sense glosses, a word with
  meanings of its own, homographs on both sides, another spelling, another part of speech, the gender of a line, a
  reflexive verb, veraltet, veraltend and Austrian senses, a rude German word on a rude and on a neutral Portuguese word,
  a check word (`../fill-checks.tsv`), a table still to be checked, an English verb; `merda` was added to
  `enwiktionary-pt.jsonl` for them.
- For the Starter words' gaps (build 51056719839, `../starter_test.go`), in the real extracts' shapes: sub-senses whose
  parent has no sense of its own (médico, uva; a proper name's list heading, Como), German table lines that name the
  first sense of a word with one entry (Tisch; Mahl names its second) or of one with two (Rock, whose second is the
  music; saia is a check word), Portuguese homographs a German table's English words tell apart (metro: U-Bahn,
  subway; meia: Socke, sock) and a German page among homographs with no usable IPA (meia "die Socke"); in
  `gloss-overrides-sample.tsv`, a meaning removed and added first, one added last and one added to a word with none.
- For the ready-made decks' review (#750): `ipa-overrides-sample.tsv`, one line that replaces equipa's IPA and one that
  finds no entry.
- `golden/`: what `build` writes for them with `../variety-overrides.tsv` (`go test ./tools/portuguesepacks -run Golden
  -update` rewrites it after a deliberate change; read the diff).

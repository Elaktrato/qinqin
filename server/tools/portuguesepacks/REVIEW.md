# Teacher review: the Portuguese words and meaning packs (#736)

What `portuguesepacks` decides or writes for learners (the headword chosen among spellings, the `variety` and
`spelling` labels, the order and labels of senses, the lines it writes for other spellings, the IPA it keeps, the
grammar and the conjugation tables, the overrides in `variety-overrides.tsv`, and the table captions and pronouns of the
word page) was reviewed on 2026-12-20 by agents acting as native European Portuguese teachers (Portuguese plan §4:
`claude -p --effort high`, no tools): **pt-teacher-1** (Lisbon, fifteen years of PLE for adults, CAPLE preparation),
**pt-teacher-2** (Porto, lived in Germany, teaches German- and English-speaking adults, writes graded readers) and
**pt-adjudicator** (head of a PLE department), who saw both reviews and the builder's facts and decided every point.
**Reviewed by agents acting as native-speaker teachers, not yet by a person** (`humanReviewed: false`). The German
lines of the German pack and the table captions were also read by two native German and two native Japanese reviewer
agents (`docs/i18n/de/REVIEW.md`, `docs/i18n/ja/REVIEW.md`).

What they saw: the builder's output for the hand-written test sample (`testdata/`, about fifty English and twenty-five
German entries in Wiktionary's style), with every rule written out. kaikki.org cannot be reached from the cloud
session, so the **300-word review of real data** the plan asks for (P2 acceptance) is done on the first real build:
the build writes `review-sample.tsv` (every word with a variety or a spelling link, every homograph, then the words with
the most meanings) beside `REPORT.md`, and the workflow uploads both as `portuguese-packs-report`.

## Round 1

Both teachers confirmed the headword choices (económico, facto, ténis, contacto, bebé as headwords; the Brazilian
spellings as `BR` entries naming them; acção and óptimo as older spellings), the whole-word labels (autocarro, equipa,
pequeno-almoço, telemóvel PT; ônibus, time, celular "mobile phone" BR; rapariga, comboio unlabelled), the order and
labels of senses (Portugal's and common senses first, "(Brazil) …" / "(Brasilien) …" last), every IPA transcription
but one, the pronouns, the Portuguese terms of the table captions, and the gender choices (o/a estudante and o/a bebé
`common`, capital none, feliz `uniform`, do = de + o). Applied, as the adjudicator decided:

- **setor is the headword, sector its older spelling** (teacher 1, blocking; teacher 2 had kept the P1 line): AO1990
  Base IV 1c admits "sector e setor", Portugal's official usage writes setor, and the c is silent. `sector` is now
  `pre1990` with `spelling` setor (a `-` variety on a linked spelling would make it "another word" for typed answers).
  This replaces the P1 review's line.
- **caráter likewise** (teacher 1, blocking): caráter is the headword, carácter `pre1990`. The adjudicator made this
  conditional on one lookup in Portugal's VOP, which the cloud session cannot reach (portaldalinguaportuguesa.org
  answers 403): **owner check**. If the VOP lists only carácter for Portugal, the two lines become `caráter BR
  carácter`.
- **fato**: the word of Portugal ("suit") takes the key `fato|noun` and the Brazilian spelling of facto `fato|noun|2`
  (blocking): within one form and part of speech, words of Portugal and of both countries take the first keys, then
  Brazilian words, then other spellings. fato is never listed in the overrides (a line cannot address one homograph);
  the file's header says so.
- **The other-spelling lines** (both; blocking for pharmacia, whose old line was false): "former spelling of X (before
  the 1990 spelling reform)" / "alte Schreibweise von X (vor der Rechtschreibreform von 1990)"; "obsolete spelling of
  X" / "veraltete Schreibweise von X" when Wiktionary's own gloss says obsolete or names 1911, 1943 or 1945
  (pharmacia), the variety staying `pre1990` (a new value would make it "another word" for the merged typed-answer
  check); "Brazilian spelling of X" / "brasilianische Schreibweise von X" (Schreibweise, both teachers); a Brazilian
  spelling that was also Portugal's before 1990 (the headword with one c or p put back, recepção, aspecto) says so:
  "Brazilian spelling of X; in Portugal, the former spelling (before the 1990 spelling reform)". "alternative form of
  X" / "Nebenform von X" kept for real form variants (teacher 2's "Variante" rejected: Nebenform is Duden's term).
- **The source's register label beside the country label** (teacher 2): "(Brasilien, abwertend) Prostituierte". No
  label is invented ("vulgär" was not taken: the meanings are Wiktionary's text).
- **Tables** (both, blocking): the sample's tables were incomplete because the sample was typed short, not because of
  the builder; they are complete now (ir, pôr, dar with the pluperfect; falar, haver, colher in full, haver with *há,
  haja, hajamos, havei, hajam*). The rule "a tense only with all six persons" is **changed**: a tense keeps the persons
  the source gives, the others empty (an impersonal verb's chove, choveu are A1; chover is in the sample). aceitar is
  in the sample: Portugal's participle aceite is kept first beside aceitado, Brazil's aceito left out.
- **celular (adjective) `uniform`** (teacher 2, blocking): the sample's input lacked the "m or f" head; the rule was
  right. Fixed in the sample.
- **Plurals** ténis, saudade, bica (both): ténis from its own page, saudades and bicas from German Wiktionary's forms
  table (words English Wiktionary lacks). farmácia is in the sample, so pharmacia's link resolves.
- **comboio** [kõˈbɔ.ju] (teacher 1).
- **Captions with the Portuguese term on every label**, "simples" on the perfeito and mais-que-perfeito (both):
  "Present (presente)", "Preterite (pretérito perfeito simples)", "Pluperfect (pretérito mais-que-perfeito simples)",
  "Future (futuro)", "Imperative (imperativo)", "Negative imperative (imperativo negativo)", "Past participle (particípio
  passado)"; German "Perfekt (pretérito perfeito simples)" kept. Present, Future and Imperative are Portuguese-only
  strings, so German and Russian tables keep theirs.
- **The overrides file** (both lists merged by the adjudicator): about a hundred lines: Brazilian spellings with a
  consonant Portugal keeps or dropped (contatar, seção; recepção, aspecto, perspectiva …), the double accentuation
  (académico, género, prémio, fenómeno, comité …), Brazilian forms of numerals and pronouns (dezasseis, catorze,
  connosco), and spellings from before 1990 (actual, direcção, objecto, pêra, fim-de-semana, idéia, tranqüilo …). An
  unknown part of speech now fails the build (adjudicator, blocking: a numeral line must not vanish silently); a
  spelling target resolves to the headword of the line's part of speech, and two such headwords are counted as
  ambiguous.

Not applied, and why (adjudicator):

- equipe → equipa, planejar/planear, esporte/desporto, registrar/registar, xampu/champô, gol/golo, suco/sumo,
  aterrissar/aterrar: different words of each country, not spellings. bilião/bilhão, trilião/trilhão: different
  numbers, never linked. metrô → metro and câmera → câmara: wait for overrides that can address one homograph (metro is
  also "metre", câmara the town hall).
- IPA for words only German Wiktionary has (bica, saudade): German Wiktionary's IPA names no country (ruling 8.1).
- trem and bica are whole-word BR / PT only because the sample gives one sense each; the real data's other senses
  (trem de aterragem, bica de água) leave the words unlabelled. To check in the 300-word review.

For later items:

- **P8 (#745)**: the word page's order of homographs, gender per sense (o capital / a capital), notes on the tables
  (the pluperfect is literary, "≠ tenho falado" for German speakers, você sounds distant in Portugal, "que eu / se eu /
  quando eu" in subjunctive rows, *estou a falar* beside the gerund), a tooltip with Portugal's 2009–2015 dates on the
  former-spelling line, the typed-answer feedback naming both fato and facto.
- **P1 / owner**: typed "fato" for facto stays wrong (contract 233: fato is another pt-PT word); dêmos, falamos for
  falámos and capitalised months stay as P1 ruled.
- **The 300-word review of the first real build**: whether trem and bica come out unlabelled; that no AO1990 pair
  (acção, óptimo) gets the obsolete line; the participles of pagar, ganhar, gastar, entregar (both kept) and aceitar
  (aceite, never aceito alone); hei-de as AO1990 "hei de"; the plural of carácter/caráter (caracteres or carateres,
  never carácteres); autocarro and telemóvel as Wiktionary transcribes them.

The adjudicator's blocking points are applied, except the VOP lookup for caráter (an owner check, above).

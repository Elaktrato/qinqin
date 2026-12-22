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

## P4: the fill-in from translation tables (#742, 2026-12-22)

What was reviewed: the rules by which a Portuguese word with no German (English) meaning takes the German (English)
words whose translation table lists it, and their output on the test sample (`testdata/dewiktionary-de.jsonl`,
`testdata/enwiktionary-en.jsonl`). The bulk fill itself is Wiktionary's text and is not reviewed line by line (plan P4:
no teacher review for bulk data); the first real build's `filled.tsv` is read instead (below). Reviewers, as above:
**pt-teacher-1**, **pt-teacher-2**, **pt-adjudicator**, and for the German two native-German reviewer agents (**de-1**,
a Portuguese–German dictionary editor; **de-2**, an Austrian translator and German-as-a-foreign-language teacher).
**Reviewed by agents acting as native-speaker teachers, not yet by a person** (`humanReviewed: false`). The inputs and
outputs were kept beside the worktree (`review-742/`); what matters is summarised here.

### Round 1 (rules and sample; all four reviewers, then the adjudicator)

The first rules (fill only words without a meaning; German headword plus the table's sense gloss; the table's
Brazil/Portugal qualifier; a rude German sense labelled and last; longest table first; at most eight) were judged sound,
with blocking points from every reviewer. The adjudicator decided D1–D26; applied:

- **D1 Labels in front describe the Portuguese word.** Its register comes from its meanings in the other language: all
  rude → every filled meaning gets the first meaning's strongest label, rude German words first (merda: "(vulgär)
  Scheiße"); none rude → a rude German word is dropped and listed (chover: "pissen"), unless the table line marks the
  Portuguese word; mixed or unknown → the German word's own mark, last, listed. D2 (a hand-made rude list) rejected.
- **D3, D4 Marks:** slur, diskriminierend, rassistisch → "(diskriminierend)"; Schimpfwort → "(beleidigend)"; obszön,
  derb, vulg. → "(vulgär)"; pejorativ, abw. → "(abwertend)"; country first, then one register label.
- **D6–D8 Brazil:** a Brazilian word's meanings all carry "(Brasilien)" (a Portugal line on it is dropped); a word with
  only Brazilian meanings but a sense of Portugal in the other language is held; a Brazilian spelling's qualifier is
  dropped only when the table names the European spelling beside it (bebê/bebé).
- **D10 Check words:** `fill-checks.tsv` (constipação, propina, apelido, camisola, fato, banheiro, puxar, pretender):
  the meaning of Portugal first, the Brazilian one labelled, the wrong one dropped; else the word is held.
- **D13 Gender:** a line of the other gender is dropped; an entry with no one gender shows the line's article ("(a
  capital) Hauptstadt | (o capital) Kapital").
- **D14** "to be checked" tables are not read; matching stays whole and exact (prisão de ventre never gives prisão).
- **D16–D18 Sense glosses:** counted over every entry of the German spelling and part of speech (Kiefer); at most 40
  characters, no "[1]", not the headword; a homograph without one is dropped and listed; two senses of one German word
  stay two meanings.
- **D19–D21:** "sich" for a reflexive sense; veraltet dropped, veraltend and regional after, Austrian and Swiss marked
  behind; "to" before English verbs.
- **D22, D23 Order and cap:** normal, dated/regional, Brazil-only, rude; the sense's table length, then the line's order;
  at most five, a rude meaning keeping the fifth place.
- **D25** `filled.tsv` lists every filled word and, by reason, what was held, dropped or should be read, with the word's
  meanings in the other language.

Not applied, as decided: the English sense order for ranking (the program cannot match senses), checking unlabelled
lines against English senses, pointers from trem to comboio, removing "(Portugal)", prepositions (gostar de), changing
the sample's bica and saudade (made-up test lines), "Kiefer (die)". LATER, for the first real build's read: colloquial
words (D5), Brazilian words neither source marks, possible Brazilian senses (D9), skipped homographs (D15, sede by hand),
the words rapariga, bicha, puto, pica, broche, durex, terno, cueca, facto (D11).

### Round 2 (the adjudicator and both German reviewers on the new output)

The adjudicator found every decision applied: **no blocking point left**. de-1 raised one blocking point: haver
"geben (vorhanden sein)" reads as *dar* ("geben" means *haver* only with "es"). Applied with de-1's and de-2's
advisory points: a German verb sense marked impersonal (unpersönlich) is dropped and listed when the verb has personal
senses too (a verb impersonal in every sense, regnen, schneien, stays its own meaning: de-1, round 3); a meaning that
only repeats the bracket gloss of an earlier one is left out (merda: "(vulgär) Kot"); a regional word that is also
colloquial says so ("leiwand (österreichisch, umgangssprachlich)"); the skipped homographs' rows show each entry's
meaning. Not applied: keeping a line of the other gender without its mark (de-2; D13 stands); "(feminin: a capital)"
(the pair is clear as shown, de-2 and the adjudicator).

### Round 3 (de-1)

de-1 confirmed the haver change: **no blocking point left**. Advisory: haver keeps only "sich ereignen" until the
teachers add "es gibt"; setor (held as Brazil-only in the sample) can be released by the teachers.

### Before the packs are pinned

The `portuguese-packs` job prints `filled.tsv` and `gaps.tsv` into its log. The teachers read the held, dropped and
"read:" groups, the D11 words and the 200 most frequent filled words (D26). Fixes the check words can express (a meaning first, a Brazil label, a meaning dropped, a word held) go
into `fill-checks.tsv`; a meaning to add by hand (haver "es gibt", sede "Durst") needs a new column, a follow-up if the
read asks for it.

## P2/P4: the first real build (2026-12-22)

The first real build (workflow run 51006848694, kaikki 2026-12-22) was read mechanically by the builder before the
teacher rounds. The rounds were **not run**: the build has faults in the tool that a teacher read cannot fix and that
change most of what the reads cover, and the reviewer agents could not be started in that session. Nothing was
changed in `fill-checks.tsv` or `variety-overrides.tsv`. The review batches and prompts are kept for the next round
(`review-pt-reads.tgz` in the handoff folder).

Faults found (tool follow-ups, in order of weight):

1. **11 100 lines of the English extract do not decode** (`kEntry` unmarshal fails; REPORT.md "11100 unreadable").
   They are common words' pages: contato, contacto, fato, setor, objeto, objetivo, projeto, fatura, arquiteto,
   perspetiva, bica, bicha, pica, broche are missing from pt-words entirely; ten override lines name words "not in the
   extracts" for this reason. The failing field is unknown (kaikki.org cannot be reached from the cloud); the build
   should report the first decode errors (field path and word) so the next run names it.
2. **1 865 headwords whose only English meanings are pointers** ("European Portuguese standard spelling of econômico"
   352, "Brazilian Portuguese standard spelling of …" 610, others): the pages carry no `alt_of`/`form_of`, so they are
   not read as spelling pages and nothing is inverted. económico, connosco, planear, registar, camião, quilómetro,
   secção, cerimónia, húmido show no meaning; with the override `econômico BR económico`, económico's real meanings are
   lost on both entries. acção and óptimo stay unlinked entries whose meaning is the pre-reform note.
3. **Portugal-labelled alternative forms that are not spellings invert real headwords**: estar became "Brazilian
   spelling of tar", bem of bãim, cheio of tcheio, telemóvel of tlmv, chover of tchover, outubro of oitubro, Madrid
   of Madride, manifestação of manife; tar, bãim, tlmv and the rest took the real words' meanings. pt-frequency
   therefore ranks estar, bem, cheio and telemóvel as Brazilian words.
4. **Brazil-labelled abbreviations and contractions become "Brazilian spelling of"**: SE → Sergipe, BA → Bahia,
   PM → polícia militar, xô → deixa, até (interjection) → "any farewell containing até", acabo → acabado.

The P4 fill groups (held, dropped, "read:"), the D11 words, the 200 most frequent filled words, the gaps and the
300-word sample are to be read on the first build without these faults.

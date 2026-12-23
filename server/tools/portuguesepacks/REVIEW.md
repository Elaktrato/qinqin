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

## Fixes after the first real build (2026-12-22)

The first real build (workflow run 51006848694, kaikki.org 2026-12-22) showed four faults in the tool, not in the
reviewed rules. Fixed before any teacher read of real data (the teacher round on these changes is still to come):

1. **11 100 English lines did not decode**: the extract now writes `etymology_number` as a string ("1"), which the
   tool read as a number; every page with numbered etymologies was lost (contacto, contato, fato, setor, objeto,
   projeto, fatura, bica, bicha, pica, broche …). Both shapes read; REPORT.md names the first five unreadable lines
   with their error.
2. **Pages whose only meaning is a pointer** ("European Portuguese standard spelling of econômico", "Brazilian
   Portuguese standard spelling of oxigénio", "pre-reform spelling (used until 1943 in Brazil and 1990 in Portugal) of
   ação") carry no `alt_of` link; they are now read as the link they state, so económico, connosco, quilómetro,
   cerimónia take the meanings and acção, acto, óptimo are `pre1990` spellings. The date for Portugal decides the
   line: until 1990 "former spelling", earlier (1911, 1945, 1973) "obsolete spelling". Wiktionary also says
   "European Portuguese standard *form* of": a pair that differs only in accents or in a c or p (contacto/contato,
   perspetiva/perspectiva, bidé/bidê, secção/seção) is a spelling as above; another pair (planear/planejar,
   registar/registrar, camião/caminhão, golo/gol, Madrid/Madri) is two words (the overrides' ruling): the European
   word takes a copy of the meanings and `PT`, the Brazilian one keeps them and takes `BR`. An override line that joins
   such a pair makes the European word the headword of both countries.
3. **Variant forms are no spellings**: a sense labelled abbreviation, initialism, acronym, clipping, ellipsis,
   contraction, eye dialect or pronunciation spelling, misspelling, nonstandard, dialectal, regional, colloquial,
   informal, slang and the like (or whose gloss says so) is a word of its own with Wiktionary's line ("(chiefly
   Portugal) clipping of estar"), never a spelling entry and never a headword over the standard word; a European
   spelling with any label beyond the country and grammar (uncommon, proscribed, idiomatic, a region) likewise stays a
   word of its own (Madride). estar, bem, cheio, telemóvel, chover, outubro, Madrid, manifestação keep their meanings;
   tar, bãim, tcheio, tlmv, tchover, oitubro, Madride, manife have their own line. The country is read from the gloss
   only before "spelling of" / "form of" ("eye dialect spelling of bem, representing Portugal Portuguese" names no
   country of the spelling), and a link labelled both Brazil and Portugal is no variety's spelling.
4. **Abbreviations and contractions labelled Brazil** (SE, BA, PM, xô, até "see you", acabo) follow 3: their own line,
   variety BR when Wiktionary labels them so. Contractions read from their line now name their parts (ao: a + o; 101
   in the real build, none before).

Rulings rechecked on the real build: setor is the headword with sector `pre1990` (setor's "(Portugal, colloquial)
teacher" homograph is `setor|noun|2`); fato "suit" is `fato|noun`, the goatherd homograph `fato|noun|2`, the
Brazilian spelling of facto `fato|noun|3` (the key rule: words of both countries and Portugal first, then Brazilian
words, then spellings); acção and óptimo get the "former spelling" line, never "obsolete". The override `conosco` named
the part of speech `pronoun`; Wiktionary files conosco and connosco as adverbs, so the line now says `adverb`.
espetador and espectador name each other as spellings; the override `espectador BR espetador` now makes espetador the
headword with the meanings (before, neither had any).

## Round 1 on the real build (2026-12-22)

Two agents acting as native European Portuguese teachers (Lisbon; Porto, living in Germany) read the rules of the
fixes above and the 185-row before/after sample of the real build (kaikki.org 2026-12-22); a third, as adjudicator,
checked their points against the build and the extract and ruled D1–D19 (binding). Both teachers agreed with rules 1–5
and 7–9 (variant forms as words of their own "strongly"); both found rule 6 ("(Portugal) alternative form" makes the
other word a Brazilian spelling) too wide, and blocked on nos (shown only as "obsolete spelling of nós"), pêras and
coadopção (Portugal's pre-1990 spellings shown as misspellings), anarcopunk (PT from "proscribed in Portugal"),
friorento ("Brazilian spelling of friolento": both are used in Portugal), pica (a South-East Brazil label read as no
country) and the "former spelling … 1990" line on Brazil-only spellings (traquéia) and on archaic forms; teacher 1 also
on scanner, teacher 2 on fato|noun|2's meaning. The adjudicator found bicha, pica|noun, broche and lama/lhama sound as
built.

Applied (round 2 build: `round2-counts.md` and `round2-sample.tsv`, the orchestrator's files; numbers are entries
changed against the first fixed build):

- **D1** "(Portugal) alternative form of X" names X's Brazilian spelling only when the pair passes rule 2's test (accents,
  a c or p before c, ç or t): aspeto, infeção, espetro, conetar, caraterística stay. Another pair is two words: when
  every sense of X is Brazilian the European word takes a copy of them with PT, X keeps them with BR (brócolos,
  carroçaria, hidroelétrico); otherwise the European word keeps Wiktionary's line "(Portugal) alternative form of X"
  with PT and X keeps its meanings with only its own labels (terrar, friolento, pírcingue, slôgane, neão, cobói; 15
  pages). friorento has no variety. A page that calls itself a spelling ("European Portuguese standard spelling of X")
  is not affected. 37 entries.
- **D2** "former spelling of X (before the 1990 spelling reform)" only when Wiktionary's line names 1990 for Portugal
  or an override sets `pre1990` (sector, carácter); a date before 1990 (1911, 1920, 1945, 1971, 1973), no date, the
  1931 agreement or an archaic or obsolete spelling (Mecca) reads "obsolete spelling of X". An archaic, dated or
  obsolete *form* (pera "archaic form of pedra", per, felice, contento, auga with "(Northern Portugal, Central
  Portugal)", durmir|verb|2 "obsolete form of dormir"), or an "alternative form" labelled archaic, dated or obsolete,
  is a word of its own with Wiktionary's line and labels: no `pre1990`, no spelling link (the same rule as the variant
  forms of rule 3; an "alternative form" with no such label keeps its link as before). An obsolete "rare form of"
  page linked by `form_of` (oabaçu, uaçu, alvacá) is such a word too, not an inflected form. 449 entries (350 lose a
  false `pre1990`).
- **D3** An obsolete spelling whose written form is a form of *another* word of the same part of speech in pt-forms is
  left out (the form link stays), and REPORT.md lists them: nos, veem, chegarão, passarão, acontecerão, amanhecerão,
  assombrarão, ajuntarão, cativarão, fossemos, abobada, viajão|2, pintão, and also anus (plural of anu; its
  obsolete spelling of ânus came with D14), conhoceu, mãdado, mãdara (obsolete scribal forms). araçás, which D2 now
  reads as "obsolete form of araçá", is left out by the same rule for an entry whose every sense is an obsolete form.
  estropear|verb|2 (obsolete spelling of estropiar) stays: estropear is a form of its own verb only. Former spellings
  stay (dêem, lêem, crêem, pára). 19 entries. nos|pronoun is now "alternative form of os"; its own meanings are
  follow-up (a).
- **D4** Region labels count as their country: South, Southern, North, Northeast, Southeast Brazil, Rio Grande do Sul,
  Paraná, Santa Catarina, Bahia, Minas Gerais, Rio de Janeiro, São Paulo, Caipira (and the other Brazilian states the
  extract's labels name: Pernambuco, Ceará, Goiás, Amazonas, Rio Grande do Norte, Porto Alegre) for Brazil; Azores,
  Madeira, Minho, Douro, Trás-os-Montes, Beira, Alentejo, Algarve, Estremadura, Lisbon, Porto for Portugal; read from the
  tags and from the gloss's leading label ("chiefly", "now" before it change nothing). The whole word takes a variety
  only when every sense carries one country. A region label is not doubled with the country ("(Azores) mug", not
  "(Portugal) (Azores) mug"), and a European spelling that takes a Brazilian page's meanings keeps a region's label and
  variety (bidé "(South Brazil) nightstand"); only the label Brazil itself names the spelling. 732 entries (324 PT, 303
  BR).
- **D5** A country inside a phrase is no label: the English extract's raw tags ("in Portugal" of "proscribed in
  Portugal", "pronominal in Portugal", "archaic in Portugal", "dated in Brazil") are not read (anarcopunk ×3, logar,
  Góes have no variety; apelido's "(Brazil, dialectal in Portugal) nickname" is Brazilian). The German extract's raw
  tags are read as before (German Wiktionary writes "in Portugal" as the region label). 36 entries.
- **D6** `variety-overrides.tsv`: `pêras noun pre1990 peras` and `coadopção noun pre1990 coadoção`; an override on a
  variant-form entry gives the "former spelling … 1990" line (test `TestOverrideOnVariantForm`).
- **D7** "(Brazilian Portuguese spelling) pre-reform spelling (used until 1990) of X" reads "former Brazilian spelling
  of X (before the 1990 spelling reform)"; German "alte brasilianische Schreibweise von X (vor der Rechtschreibreform
  von 1990)". Variety stays `pre1990`. 150 entries (traquéia, idéia, européia, assembléia, vôo, enjôo). The 12
  Brazilian lines dated 1943 or 1971 read "obsolete spelling of X" (D2). **The German line is new German prose and
  was read by two native-German reviewers in round 2**.
- **D14** "prescribed spelling of X under the Orthographic Agreement of 1931, …" is a pointer: `pre1990`, "obsolete
  spelling of X", the spelling link (taxi, penis → pénis through pênis). 67 entries.
- **D15** A misspelling takes no variety (Azerbeijão, estámos, pró|2; rítimo, compania). 16 entries.
- **D16** An eye-dialect or pronunciation spelling "representing … Portuguese" takes the country of the region named
  (bãim, tcheio, tchover, Caixodré: PT; Caipira, Brazil, Northeast Brazil, Rio de Janeiro: BR), the gloss naming it.
  112 entries (100 BR, 11 PT).

Not changed: D8 bicha, D9 pica|noun, D10 broche, D11 lama/lhama (the 57 other rule-1 pairs too); D12 scanner and D13
fato|noun|2's text wait for follow-up (a); D17 acabo for (c); D18 rejected (connosco as pronoun, SE/BA as BR, fação PT,
caminhão|verb, niver, espetador "skewers"); D19 rules 2, 3, 4, 5, 8, 9 stand with the D2 and D7 corrections.

Follow-ups (#835): (a) a hand-meaning column in the overrides (nos, scanner, fato|noun|2 "a small herd of goats",
dar/ter pica); (b) a sense-first override (bicha, fato, fação, manifestação); (c) the word page shows the inflection
link before an entry that is only a variant form (acabo); (d) native-German review of D7's German line (done in round 2, below).


## Round 2 on the real build (2026-12-22)

**pt-adjudicator** checked the new build against the previous one and the extract: D1–D7 and D14–D16 are applied as
decided, the three extra fixes (bidé keeps "(South Brazil)", the obsolete "rare form of" pages stay entries, carácter
"former" again) are right, and all 929 "former … 1990" lines were checked: none makes a false claim. A spot check of 32
random changed entries found no wrong headword and no false spelling claim. **No blocking point left.**

The builder's two readings were accepted: D2's "plain alternative form" meant the false date claims, so the 4,080
unlabelled "alternative form of X" pages keep linking to X (Wiktionary's own line, no variety); "proscribed" not yet
keeping a page its own word (74 entries, unchanged from the previous build) is a follow-up.

**de-1** and **de-2** (native German) read D7's new line: "alte brasilianische Schreibweise von X (vor der
Rechtschreibreform von 1990)" is correct and natural, and "alte" keeps the series parallel with "alte Schreibweise"
("frühere" rejected by both). Advisory (de-2): if a screen ever drops the parenthesis, keep it on both "alte" lines.

Follow-ups, added to #835: "proscribed" as a label that keeps a page its own word (Myanmar, Helsinki, mussarela,
câimbra, Nuremberg); síndrome tagged PT from a gender note (an override); salto à vara and cavalo com arções as
Portugal's terms (hand overrides to rule 1); spelling targets joined by a slash ("Quênia /Quénia"); carácter, which
AO1990 Base IV 1c still admits beside caráter, so "former spelling" overstates (owner and teachers, with the open VOP
check); estalinismo and Nova Jersey pointing to Brazilian forms.

## P2/P4: the second real build (2026-12-22)

The reads the plan asks of a real build (P2: the 300-word review; P4: "Before the packs are pinned"; the LATER items D5,
D9, D11, D15, D26) were done on the second real build: GitHub run 51033609052 on develop b95a9a00e, kaikki.org extracts
of 2026-12-22. They replace the note on the first real build (run 51006848694), whose reads were not run because of the
tool faults fixed above (that note was never merged). Reviewers, as above: **pt-teacher-1** (Lisbon), **pt-teacher-2**
(Porto, lived in Germany), for the German of the fill **de-1** and **de-2**, and **pt-adjudicator**, who decided every
point raised (APPLY, REJECT or FOLLOW-UP; binding). **Reviewed by agents acting as native-speaker teachers, not yet by a
person** (`humanReviewed: false`).

| batch | what was read | rows | APPLY | REJECT | FOLLOW-UP |
|---|---|---|---|---|---|
| p2-01 … p2-03 | the 300 words of `review-sample.tsv` (253 BR, 47 PT) | 300 | 15 | 4 | 35 |
| p2-spot-01 | whole entries of the words this file names for a real build | 89 | 3 | 1 | 10 |
| p2-links-01, -02 | the 200 most frequent spelling links | 200 | 15 | 4 | 12 |
| p4-01 … p4-03 | `filled.tsv`: held, dropped and "read:" groups (D5 colloquial words, unknown qualifiers); de-1, de-2 too | 363 | 50 | 4 | 46 |
| p4-04 | D11: rapariga, bicha, puto, pica, broche, durex, terno, cueca, facto | 25 | 1 | 1 | 10 |
| p4-05 … p4-07 | D9: every "possible Brazilian sense" (316) | 316 | 72 | 3 | 30 |
| p4-08, p4-09 | D26: the 200 most frequent filled words (212 rows); de-1, de-2 too | 212 | 65 | 0 | 31 |
| p4-10 | D15: the 100 most frequent homographs with no gloss, 20 "two entries" | 120 | 0 | 1 | 59 |
| gaps | the 150 most frequent words still without a German meaning | 150 | 0 | 0 | 142 |
| **total** | | | **221** | **18** | **375** |

Applied (`variety-overrides.tsv`, `fill-checks.tsv`; checked on a local build of the same extracts with the fill):

- **48 override lines** (47 new, clichê replaced; 153 applied): words common to both countries that Wiktionary labels
  Brazilian (bastante adjective, combinado, mate, hein, jacaré, opa, curry, pelúcia, cismado, sem-vergonha, cabeçudo,
  síndrome …), Brazilian spellings and words (sutil → subtil, Madri → Madrid, papel higiênico → papel higiénico; Davi,
  gol contra, pasta de dente, eu te amo, café da manhã, pedágio, meio-fio, porta-malas, ônibus, cuzão, pagar boquete),
  Portugal's double spellings as alternative forms (espectro, característica, característico, conectar, cacto, séptico;
  xixi, anime, ticket, toner, friolento), optimismo `pre1990`, and headwords restored (média, portfólio, Bahia, nos).
  clichê replaces its line: it is Wiktionary's lemma and cliché only points back to it, so the link lost the meanings.
  Every line takes effect.
- **162 check words** (172 decided lines; ver, sair, ligar, aqui, nada, rápido, arame, geleira, magrela, xota merged):
  83 are filled with the ruled first meaning, the wrong one dropped and the Brazilian one labelled (limão "Zitrone",
  "(Brasilien) Limette"; legal "rechtlich", "(Brasilien) toll"; frigorífico without Gefrierschrank); 79 are held until a
  meaning is added by hand, as ruled ("held until sehen is offered": ver, boca, fogo, tia …). Three lines were written
  so that they take effect: the tables write a reflexive verb without "sich" (sair drops ausloggen, desaparecer
  verlaufen), and papel higiênico's line names papel higiénico, the headword the fill reaches after the override.
- **Tool**: an override that makes a spelling a headword again takes its meanings back from the European page that
  took them, also when that page has a homograph (Bahia from Baía|name|2, not the surname Baía); without it Bahia had
  no meaning (test `TestOverrideRestoresHeadwordAmongHomographs`).

The local build: German fill 9,804 → 9,714 words; "held: check word" 2 → 86; "held: only Brazilian meanings" 44 → 53.

Not applied: **facto PT** (p4-04, one teacher, advisory): round 1 kept the headword of a Brazilian spelling without a
variety (facto, contacto, ténis, bebé, económico; `TestDoubleSpellings`); PT would call "fact" a word of Portugal only.
Open for the owner (#835).

Checks after the build, as the adjudicator asked: **Bahia** shows the state ("Bahia (a state of the Northeast Region,
Brazil; capital: Salvador)"). **nos|pronoun** is a headword with "us", but the meanings it takes back are those of
*nós* ("we" first, "(colloquial, proscribed) … us"), and "them" (os after a nasal ending) is `nos|pronoun|2`: the clitic
"us" first needs a hand meaning, #835 (a). média|noun|2 and clichê show their own meanings; portfólio shows "synonym of
porta-fólio" (a tool point: follow "synonym of X").

Consequences to know: the whole-word BR lines make the fill hold ônibus, café da manhã, pedágio, meio-fio,
porta-malas, cuzão, pagar boquete, magrela, xota and clichê ("only Brazilian meanings", D7, because their English
senses are not all labelled), and cliché, which only points to clichê, has no German meaning. The adjudicator's tool
follow-up (do not apply the D7 hold to a BR entry) lifts this; until then these words have only English meanings.

Follow-ups (all 375 rows and the adjudicators' lists, in #835 and the handoff's `followups-2026-12-22.tsv`): (a) hand
meanings, the largest group: the 142 gaps with the teachers' German (the A1 function words first: e, que, de, em, do,
os …), the held check words, the top-frequency words whose fill lacks the core sense, nos "us" first; (b) sense order
and labels: duche gender m and "shower" first, buceta, boiola, perereca, picudo, punhetagem vulgar or derogatory labels,
esporro scolding first, bicha, pica, fato; the "(Brazil)" label left on senses of words now common (combinado, hein,
jacaré, opa, Belize, traje de banho); tool: strip "metaphonic" and like tags from form lists (jogos da velha), link
metrô to metro "underground" only (it lands on metre: an override cannot address one homograph), follow or flag
"synonym of X" links (portfólio, rutura, arsénico, hormónio), "Brazilian form of X" wording for pairs of two words,
regional and archaic German table words (Schickermoos, Matte, Orlog, Deern, auserkiesen), the rude filter only for
vulgär, derb and Schimpfwort, the gender and impersonal-verb drops, the D7 hold on BR entries, a form's frequency rank
on its lemma.

## #799: register labels and region warnings (2026-12-22)

**Agent reviews only; `humanReviewed` stays false.** Material: the meaning packs of the second real build
(51033609052): every word in the subtitle Top 15,000 with a region-marked rude label or an unlabelled coarse English or
German word, plus the words the issue and the teachers named (rapariga, bicha, broche, paneleiro, cu, merda, porra,
gajo/gaja, pica, veado, camisola, durex, puto …). Two native European Portuguese teacher agents (Lisbon; Porto, with
years of Brazilian learners), two rounds each, and an adjudicator. The owner's rules were fixed: rude meanings stay,
labelled, never first; common slang is a normal meaning. Result: `gloss-overrides.tsv`, 87 lines, read by the build
(`--gloss-overrides`; a line that finds no gloss is listed in REPORT.md).

- **Unlabelled vulgar meanings now labelled**, so they are folded and never first: cu (its "buttocks; arse" came
  first), merda (every English and German line), foder (senses 2–4; "to sexually penetrate" came first), fodido, puta
  (noun; German Schlampe, Fotze), leite (semen), picha, periquito, punheta, tesão, desistir, bimbar, caneco, rosca,
  banana, rata (German "derb" alone does not fold), vagabunda, cadela, galdéria, polaca and bicha "prostitute", veado
  (the slur), larilas, viado "bro" (else the first visible meaning of a slur), moleque "pickaninny".
- **Region warnings on neutral meanings**, as plain text after " — " (never a rude label note, which would fold the
  neutral meaning): rapariga (girl; rude in Brazil, say moça), broche (brooch; vulgar in Portugal, say pregadeira),
  bicha (queue; a slur in Brazil, say fila), veado (deer), pica (jab, energy), polaca, puto (kid, son), gozar, paneleiro
  (the rare craft meaning), rabo (the everyday word in Portugal), camisola and durex (false friends).
- **English coarser than the Portuguese:** bichano ("pussycat, kitty"), teto ("teat"), ejacular, caca ("(childish)
  poo"), gaja ("bitch" dropped; common slang keeps its place), transar (and German "tun", which was wrong), pila
  ("colloquial", the everyday word in Portugal).
- **Ruled by the adjudicator:** porra (interjection) keeps "fuck; crap" beside "damn!, bloody hell!", marked; the
  bicha adjective's "often derogatory" (which cancels the mark) becomes "usually derogatory"; mouro's north–south
  banter becomes "teasing, sometimes derogatory"; one gozar warning, on "to enjoy oneself". Left out: negada "(often
  derogatory)", not certain enough of current Brazilian usage (a second look later).

## #750: the theme decks' words and meanings (2026-12-22)

The review of the Portuguese theme decks (`plugins/data/pt-decks/REVIEW.md`, four rounds: the two teachers, native
German and English reviewers, the adjudicator) corrected the meanings the decks' words show, in the lines of
`gloss-overrides.tsv` whose reason ends "(#750)" (about 500): the sense used in Portugal first (bica, galão, conta,
ementa, renda, pois), the Brazilian word of each Portugal and Brazil pair with its pair sense first, labelled and
naming the word of Portugal (legal "— in Portugal fixe", carona "— in Portugal boleia"), false friends whose meanings
no longer repeat the look-alike and name it ("— lunch is almoço", „— ein Sakko ist um casaco“), vulgar senses labelled
(bacalhau, ovo), German definitions replaced by the plain German word, and wrong senses removed (rato „Hunger“,
frango „Gurke“). For this the file gained two rules: the replacement `-` removes a gloss (a sense left with none goes),
and a gloss a line replaced is final, so a later line only matches text the extract wrote (two lines can swap senses).
Every line was checked against the build of 2026-12-22 (run 51056719839) together with the lines before it: all found.

## Starter meanings and the fill fix (2026-12-22)

The Portuguese Starter review (P15 round 1, #748) found core words with no German meaning (mesa, filha, pé, família,
cão …) and wrong first meanings (médico "consulting room", carro "cart", chá "tea plant"). Causes and fixes, checked
on a local build of the extracts of 2026-12-22 against develop (tests `starter_test.go`, red first):

- **The fill's D16 drop was too wide.** A table line that names a German word with several senses and no short sense
  gloss was dropped (5,493 lines: Tisch for mesa, Tochter for filha, Fuß for pé). A line that names, by its sense
  index, the first sense of a German word with one entry now gives the bare word, which a reader takes in its main
  sense; a German word with two entries (Kontakt, Rock, Kiefer) keeps D16's protection unless a check word names it
  (saia: Rock). Drops 5,493 → 2,156.
- **Portuguese homographs took no fill** ("two entries"; metro, cão, irmã, jornal, mala, cavalo, bola). German
  Wiktionary's table names the English words of each sense; the homograph whose English meanings name one of them is
  meant (U-Bahn: subway, so metro|noun|2). 564 lines; "two entries" 517 → 257. The same moves a German Wiktionary page
  joined to the first homograph for lack of IPA (meia "die Socke" from the old unit to meia|noun|2 "sock"; 2 pages).
- **English main meanings were lost.** wiktextract writes only the sub-senses of a sense that has them, the parent's
  gloss first in their glosses; the build read the last gloss, so médico lost "doctor, physician", casa "house", comer
  "to eat". The parent now comes first as its own meaning (297 senses; a proper name's list headings and pointers
  left out).
- **gloss-overrides.tsv adds and removes**: `+` (first), `+last` and `-`, so the Starter list's fixes are lines of the
  file: meanings moved (carro, chá, lua, rato, beber, amarelo labelled offensive), added where no table names the word
  (Kopf, Gesicht, Saft, Haltestelle, Toilette, Frühstück, rosa, weiß, Erdbeere, Gabel, Orange), words for
  definitions (Katze, Fisch, Winter, Lehrer, the numbers), one article style. The check words the fill now releases
  drop their coarse or obsolete German words (boca, arame, notícia, ver).

Result (local build): German meanings for 68.5 % of the 5,000 most frequent words (55.5 % before); every one of the
152 Starter words has a correct first meaning in both packs.

### The teacher round (2026-12-22)

pt-teacher-1, pt-teacher-2, de-1 and de-2 (personas as above) read 26 prompts: the 103 Starter words whose meanings
changed with the 109 override lines behind them and four questions (all four), the 1,439 German meanings that changed
among the 5,000 most frequent words (9 batches, each by one Portuguese teacher and one German reviewer) and the 118
English ones (2 batches, both Portuguese teachers). The adjudicator ruled per row: 255 APPLY, 15 REJECT, 300 FOLLOW-UP.

- **Q1, rule 1 (all four agree):** a line that names the first sense of a German word with one entry now gives the bare
  word even when the line carries a short gloss (Hund, Schwester, Ball, Musik, Zug; not "Hund (Haustier, …)"); the
  bracket stays on other senses and on words with two entries (Bank (Geldinstitut), Rock). No articles (one style).
  `fill.go`, tests in `fill_test.go` (comboio "Zug", aceitar "annehmen", merda, trem), seen red first; the golden
  sample changes with them. On the real build 6,195 lines take the bare word (3,972 before); 13 Starter override lines
  that did the same by hand (cão, irmã, ovo, batata, the numbers …) go, and four follow the new text (rabo, polaca,
  cenoura, bebé).
- **Q2** (avião): "(colloquial) attractive or well-endowed woman" is back, labelled and last (common in Portugal, never
  removed). **Q3** (praia): REJECT, "Meer (ir à praia: ans Meer fahren)" stays second. **Q4** (homem): "man" before
  "male".
- **APPLY rows** are `gloss-overrides.tsv` lines ("fill review S…/E…/G…"): meanings out (wrong, dated, repeated or
  misleading: Abend for tarde, Mister for senhor, Kreatur for criação, Hähnchen for galinha, Sessel for cadeira),
  reordered (rennen before laufen for correr, Rückfahrt for volta, the spice first for pimenta, génio's temper before
  the Roman spirit), labelled ((Brasilien) dein, (umgangssprachlich) raffen, (vulgär) kommen, (Militär) Kompanie), a
  typo (professor), and five German Wiktionary meanings the five-meaning cap had pushed out put back (zustellen,
  aufladen, Masse, gleichmütig). English beber undoes the earlier move: the alcohol sense is the everyday second
  meaning (S37, E21), in German too. mão (S5) and música (S53) needed no line (already last; Q1 gives Musik).
- **Hand-added meanings (61 lines, 48 words; single dictionary words, not Wiktionary text, `humanReviewed` false):**
  the core German words no table gives, which both readers proposed or the adjudicator named: em in, muito sehr,
  apenas nur, perceber verstehen, mal schlecht, lembrar and recordar sich erinnern, atrás hinten, sítio Ort, Stelle,
  negro schwarz and Schwarzer, Schwarze (the labelled slur stays last), companhia Gesellschaft, Firma, nível Niveau,
  código Code, mover bewegen, poupar sparen, buraco Loch, esgotar erschöpfen, ausverkauft sein; the words an APPLY drop
  left with no German meaning get the readers' plain word (quarteirão Häuserblock, bastardo unehelich, encarar sich
  stellen, gota Tropfen, ajustar anpassen, inferior untere(r, s), engravidar schwanger werden, boneco Puppe, liberar
  freigeben, canto Ecke, ressaca Kater, atalho Abkürzung, isso das, só and sozinho allein, logo also, mente Geist,
  idade Alter, gelo Eis, privar berauben, arrastar schleppen, pânico Panik, lamentar bedauern, vingar rächen, preencher
  ausfüllen; Gicht, schwängern, Eckball, Zeitalter and jammern then stay behind them); and on the Starter card Vogel
  (pássaro), Lied (música), Handtasche (mala), Professor (Hochschule) and Fach (Universität) (cadeira). reis keeps no
  German meaning (a form of rei); the build now drops a word's line when overrides remove its last gloss (test
  `TestGlossOverridesRemoveLastGloss`, red first).
- **FOLLOW-UPs that only needed English Wiktionary's own lines moved:** banco bench, mala handbag, novo young, rede
  network, quadro board second; seu's polite your (de você) second, its "Third-person … possessive determiner."
  descriptions out (E8, E9), dar's grammar notes out (E6).
- **Left (247 FOLLOW-UPs, none release-blocking):** meanings no table or Wiktionary line gives that are not single
  core words, or need a gloss text checked first (boca's Maul label, chá Teestrauch, guitarra Portuguese guitar, tipo
  guy, a gente we, depósito tank, and per word among the 5,000). fill-checks.tsv is unchanged (no ruling touched it).

Result (local build, the extracts of 2026-12-22): every override line applies (en 137, de 519; none finds no gloss),
every APPLY row's meanings stand in the ruled order (a check script over the build), German meanings for 68.5 % of the
5,000 most frequent words, and every Starter word has a German meaning (35 of the 151 had none on develop;
paragem, out of the set now, has one too). The Starter
list's round-2 points hold: chá "tea", pássaro "bird", cinema "Kino".

## Merging #750 and the Starter rounds (2026-12-22)

The theme decks' lines (#750) were written against develop's build; the Starter rounds' fill fix changed the text the
build writes. On merging, one rule for `-` serves both: it removes the gloss alone, a sense left with none goes, and a
word left with no sense keeps no line; every other line applies in file order to a gloss the extract wrote (a
replacement is final). The #750 lines follow the Starter lines, and:

- **Both rewrote a word (the later Starter teacher round stands, the #750 lines go):** en carne, chá, homem, paragem,
  rato ("rat" line); de bebé, bolo ("Torte; Kuchen"), colega, comboio, contacto, massa ("Moos", "Teig"), ovo ("Ei (die
  Hoden)"), pasta, perceber, professor (three lines; "Expert" and "Orchester" stay), senhor. Lines both wrote the same
  were kept once (avó, avô, carne, chá, dois, hospital, irmão, leite, manteiga, massa's two, mulher, peixe, pão, rato's
  "mouse", sete).
- **The fill fix already writes the word (the line went):** de três, quatro, nove, dez, onze, oitenta, batata, cunhado,
  cunhada, ovo ("Ei (Biologie …)"), entrada ("Einfahrt", Vorspeise already second).
- **The line follows the fill fix's text** (the bare word): de entrada (Eingang), presunto, peão, menina, carta, local,
  suco, sorte, legal, registo, chuveiro.
- **No card doubled:** where a #750 line now wrote the word the fill fix gives as its own sense, the #750 line drops its
  sense (en mapa, bolo; de ano, vinte); where the #750 sense says more, a `-` line drops the fill's bare word (en dia,
  prato; de aberto, farmácia, ecrã, bilhete).

Result (local build, the extracts of 2026-12-22): every override line applies (en 435, de 671; none finds no gloss),
and `decks --words` over the build's pt-words writes the committed `plugins/data/pt-decks/decks.json` unchanged.

## The decks' word data (2026-12-22, #750 follow-ups)

The reviewers of the ready-made decks (`plugins/data/pt-decks/REVIEW.md`) left points outside that pack: the genders of
duche and mapa, the IPA of dezassete, camião, amanhã and equipa, odd plural fields (filha, avó), deck words with no
German meaning (the card shows English) and repeated German senses (conta, esposa, receção). Each was traced to its
cause and fixed there, red tests first (`deckwords_test.go`); the golden sample changes only by equipa's IPA (the
sample's `ipa-overrides-sample.tsv`).

- **duche f (should be m): the parser.** English Wiktionary files duche as "European Portuguese standard form of
  ducha" with its gender on the sense; the European form took ducha's senses, and with them ducha's feminine. The
  European page now keeps the gender its own page gives (`spellings.go`; also hormona adrenocorticotrófica f, mole
  "mol" f, tempura f, caqui uniform). One Wiktionary page is itself wrong and now shows it: mestre de cerimónias is
  marked f on its page (a follow-up for Wiktionary, not overridden).
- **mapa common (should be m): the parser.** The head "mapa m or (obsolete) f" puts both genders on the senses. A
  pt-noun head that qualifies a gender (`m,f<l:obsolete>`, `m<l:Brazil>,f<l:Portugal>`, `f,m<l:nonstandard>`) now gives
  the genders with no qualifier or one naming Portugal (`tables.go`, `headGender`): about 90 nouns go from common to
  one gender (drive, app, sitcom, quiche f; cônjuge, ioga, grama "gram" m). The fill's gender check (D13) still takes a
  table line of either gender such a head names (Kaugummi: o chiclete, Brazil), so no meaning is lost.
- **filha "filhas/filhos", avó "avós/avôs": the parser.** A feminine noun's masculine forms (its counterpart: filho,
  filhos) were read as plurals. They are left out (`tables.go`); 49 nouns (filha, avó, tia, neta, rainha, égua …).
- **IPA: the data.** Wiktionary's Portugal transcriptions are wrong for camião (/kaˈmjɐ̃w̃/: the unstressed a is [ɐ])
  and amanhã (/a.mɐˈɲɐ̃/), equipa's first is the Brazilian /eˈki.pɐ/, and dezassete's first phonetic one is the
  fast-speech [d͡zɐˈsɛt]. The tool had no IPA fix; `ipa-overrides.tsv` (new, the pattern of `variety-overrides.tsv`,
  `--ipa-overrides`) gives six entries their transcriptions: dezassete /dɨ.zɐˈsɛ.tɨ/ [d͡zɐˈsɛ.tɨ], camião /kɐˈmjɐ̃w̃/,
  amanhã /ɐ.mɐˈɲɐ̃/, equipa /iˈki.pɐ/. A line that finds no entry is listed in REPORT.md.
- **Repeated German senses: the fill.** A Portuguese word named in several sense tables of one German word took each
  as a meaning (conta: Konto (Bankwesen), Konto (Buchhaltung), Konto (EDV); Berlin five times). The fill now leaves
  out another sense of the same German entry after one with a bracket, the bare word after it, and a word an earlier
  bracket names (esposa: Ehefrau after "Frau (verheiratete Frau, Ehefrau)"); a bracketed sense after the bare word
  stays (merda) and so does another German entry of the same word (Bank, Bank) (`fillapply.go`, `repeatsEarlier`).
  About 180 words' German meanings get shorter. Nine override lines followed: the repeats they removed are gone (chá,
  arroz, metro, carregar "belasten"), governo's and conta's lines now name the gloss the fill writes, and three senses
  the rule left out are added back last as reviewed (vir's labelled "(vulgär) kommen", sorvete "(Portugal) Sorbet",
  xícara "Tasse (Inhalt)"); a bare repeat the rule let in goes (carregar "aufladen").
- **Deck words with no German meaning: the data** (no German table names them). **Hand-added (84 lines, 81 words;
  plain German words or the deck's pair pattern, not Wiktionary text, `humanReviewed` false):** the survival and
  number words (olá hallo, sim ja, não nein, por favor bitte, de nada gern geschehen, desculpar entschuldigen, polícia
  Polizei, cem hundert, mil tausend, segundo zweiter …), family (sobrinho Neffe, namorado Freund, miúdo Kind), food
  (salada Salat, ementa Speisekarte, fiambre Kochschinken, tosta Toast), the Portugal half of the pairs (travão Bremse,
  duche Dusche, montra Schaufenster, equipa Mannschaft, Team …) and the Brazilian half as the deck's other Brazilian
  words ("(Brasilien) Bus — in Portugal autocarro"). **Left** (38 deck rows): words whose German needs a description or
  a trap note, for the teachers to write: the café and dishes (bica, pingado, meia de leite, imperial, fino, vinho
  verde, pastel de nata, caldo verde, bifana, prego, francesinha, lanche), the forms of address (o senhor, senhora, a
  gente, dona, doutor, excelentíssimo, atenciosamente, pá), the false friends (excitado, educado, assistir, atender,
  colégio, deceção, intoxicação, novela, oficina, marmelada, renda, pastel), rapariga and camisola (a Brazil warning).

Result (local build, the extracts of 2026-12-22): every override line applies (en 435, de 753; none finds no gloss),
every IPA line applies, and `decks --words` over the build's pt-words writes the committed
`plugins/data/pt-decks/decks.json` unchanged. The changed rows went to the teachers (pt-teacher-1, pt-teacher-2) and
de-1 for review (prompts outside the repository); their outcome follows in a later round.

### Round 1 outcome and round 2 (2026-12-22, #860)

Nine prompts (99 deck rows with Q1–Q4, 137 word-data rows, 169 German rows) went to pt-teacher-1, pt-teacher-2 and
de-1; pt-adjudicator ruled 79 APPLY, 7 REJECT and 24 FOLLOW-UP. Applied, tests red first (`deckwords_test.go`):

- **The repeat rule was too wide: narrowed (`fillapply.go`, `repeatsEarlier`).** The adjudicator found it kept only
  the first sense table of each German word, dropping distinct real meanings (apagar: löschen the light and the data;
  afundar, espírito, surfar, página, quieto, tom, representativo, pessoa, tratamento, vestir …), and that the places it
  freed under the five-meaning limit (D23) let lower-ranked wrong meanings up (comum "platt (umgangssprachlich: sehr
  erschöpft)", cacau "Schickermoos", posição "Stellung", trabalho's second "Job"). A filled meaning is now left out
  only as a true repeat: the same German text, the same sense of the same German entry named by two table lines (the
  line's sense indexes, else its table's gloss: `lineSense`), or the word an earlier meaning's bracket is ("Scheiße
  (Kot)", then "Kot"; round 2). Another sense of a German entry, the bare word beside a bracketed sense and a word
  named among others in a bracket (de novo: wiederum) are meanings again and take their places under the limit
  (`TestRepeatedMeaningUnderCap`: apagar keeps its three löschen and the sixth candidate stays cut). The first build's
  compensating override lines go back to their earlier form (vir, governo, carregar "belasten", sorvete, xícara, metro,
  chá, arroz); conta keeps its bill line.
- **German meanings (APPLY, 46 words):** each ruled list, written as `-` and `+` lines on the fill's own glosses
  (reason "the decks' review <ID> (#860)"): the deck words café, conta, esposa, família, neta, receção, and G9–G165
  (afundar, animado, aquisição, artigo, atmosfera, autêntico, cacau, cambiar, cerejeira, clarear, como, comum, de novo,
  depois de, droga, em cima de, equipamento, espírito, gratuito, groselha, grão, imaturo, maciço, mesmo, metropolitano,
  permanente, pessoa, ponto de vista, posição, quieto, recatado, representativo, seco, seguro, sentido, surfar, tom,
  trabalho, tratamento, vestir). Where the narrowed rule brings a sense back that the ruled list leaves out, the line
  removes it. apagar, cápsula, em ("auf (in einer bestimmten Sprache)"), esmalte and página need no line: the narrowed
  rule restores exactly the ruled list. chiclete is labelled "(v. a. Brasilien)" (D19); polícia's officer meaning names
  its articles, "Polizist, Polizistin (o polícia, a polícia)" and in English "police officer (o polícia, a polícia)"
  (D70), and polícia|noun|2 reads "Polizist, Polizistin"; tosta reads "Toast, getoastetes Sandwich (…)" (D93).
- **Hand-added German meanings (not Wiktionary text, `humanReviewed` false):** the 34 deck words still without German
  (Q3: rapariga, bica, meia de leite, pingado, imperial, fino, vinho verde, lanche, pastel de nata, caldo verde, bifana,
  prego, francesinha, camisola, o senhor, senhora, a gente, dona, doutor, excelentíssimo, atenciosamente, pá, excitado,
  educado, assistir, atender, colégio, deceção, intoxicação, novela, oficina, marmelada, renda, pastel|noun|2), in the
  readers' agreed wording; constipação's Brazilian "Verstopfung" (D24), tela "Leinwand; Gemälde" (D89) and técnico
  "Techniker; Fachmann" (D96) last. Three release-blocking follow-ups, plain everyday words added by hand: **martelo
  "Hammer"** first (the tool; every German table names only the ear bone and the sport), **melhorar "verbessern"**
  first, and **depois de "nach"**, its only German meaning once every "hinter" goes (overrides apply after the fill,
  so nothing refills it).
- **Grammar (APPLY, 8 entries): the data.** Wiktionary's heads give genders of Brazil or of rare use for cookie (Portugal
  f), patinete, time-lapse and wok (f first), síndrome da imunodeficiência adquirida (Portugal m), mestre de
  cerimónias (f) and cover (plural coveres). `grammar-overrides.tsv` (new, `--grammar-overrides`, keyed by the packs'
  key) gives cookie, patinete, time-lapse and wok m, the síndrome f, mestre de cerimónias common, cover m and cover|noun|2
  common, both with plural covers.
- **"metaphonic" as a plural: the parser.** wiktextract reads the head label of a metaphonic plural (desporto's open ó)
  as a form; it stood in 570 plural and feminine lists (desporto "desportos/metaphonic"). Such labels are no form
  (`tables.go`, `formLabels`; no other label word stands in a form list of the extract).
- **English reorders:** comadre's godmother senses before "midwife" (dated, regional) and "bedpan"; diva's celebrity
  before the goddess.
- **Rejected** (kept as built): garota's German line, avestruz f, crisma f, tapa f, videocassete f, the four IPA lines
  (Q4). **Follow-ups** (open, not applied): hand German lines the readers asked for outside the decks (abaixar,
  afundar "versenken", apagar "ausschalten", baixo, banco "Hocker", cápsula "Kaffeekapsel", como "wie", esmalte, gratuito
  "grundlos", grão "Kichererbse", melhorar's other senses, mesmo "sogar, selbst", número "Nummer", ponto de vista
  "Standpunkt", posição "Haltung", quando "als", recatado "zurückhaltend", sentido "Richtung", tratamento "Anrede",
  vestir "tragen"), comadre's German (only "Hebamme"), síndroma's gender (to check against VOP, Priberam, Infopédia).

Result (local build, the extracts of 2026-12-22): every gloss override line applies (en 438, de 922; none finds no
gloss), every IPA and grammar line applies, every APPLY list reads as ruled, no deck word lacks German, no form list
holds "metaphonic", and `decks --words` writes the committed `plugins/data/pt-decks/decks.json` unchanged. Among the
5,000 most frequent words 125 German lists differ from the first build: 44 are ruled words, 81 changed by the
narrowed rule alone (a sense back, none with a new first meaning). Those 81 rows went to de-1 and pt-teacher-1 for a
second round (prompts outside the repository); its outcome follows.

## #835: hand meanings, sense order, melhor, pior and vários (2026-12-22)

Issue #835 and its comments (the first and second real builds' follow-ups). Applied with the existing mechanisms
(`gloss-overrides.tsv` `+`, `+last`, `-` and replacements; `variety-overrides.tsv`; `grammar-overrides.tsv`) and one
rule of the extract reading; not yet reviewed (prompts outside the repository, `humanReviewed` false).

- **Words of their own (the rule, `ownforms.go`).** English Wiktionary files melhor and pior as form pages
  ("comparative degree of bom: better") and vários as one ("masculine plural of vário"), so pt-words had no headword
  for three A2 placements of `levels-placements.tsv`. A form page with a comparative sense (only melhor and pior are
  written so; maior and menor are entries already) and a determiner's form page whose word has no determiner page
  (only vários: vário is an adjective; minha, meus of the determiner meu, and meos of the old spelling meo, stay
  forms) are now entries; their form-index lines stay. Their meanings are written by hand: "better (comparative of
  bom)", "(with the definite article: o melhor, a melhor) best", "several, various (feminine várias)", German "besser",
  "schlechter, schlimmer", "mehrere, verschiedene".
- **Hand meanings:** nos|pronoun "(unstressed) us; to us; (reflexive) ourselves" in place of nós's "we", "us" and
  "(proscribed) us"; scanner the headword of Portugal (with "scanner" and German "Scanner"), scâner its Brazilian
  spelling; fato|noun|2 "a small herd of goats" (not a goatherd); pica "kick, buzz, excitement (dar pica, ter pica)".
- **Sense order:** Portugal's sense first for bicha (queue; the derogatory sense explicitly last), pica (its three
  colloquial senses of Portugal before "act of mincing"), fação (faction before militia) and manifestação
  (demonstration first). fato's suit was first already (#750).
- **Labels (the second build's blocking rows):** buceta and perereca vulgar (EN and DE), boiola derogatory and
  offensive (German "Schwuchtel"), esporro's scolding first and its vulgar sense last, picudo's vulgar sense labelled and
  last, punhetagem "vulgar slang"; síndrome loses the "(Portugal)" of a gender note and is f.

Result (local build, the extracts of 2026-12-22): every override line applies (gloss en 471, de 933; variety 155;
grammar 9; none finds nothing); pt-words gains exactly melhor|adjective, melhor|adverb, pior|adjective, pior|adverb
and vários|determiner, and changes only scanner, scâner and síndrome; the meaning packs change only the listed words.
The level placements melhor, pior and vários (A2) now find their words (A2: 766 words); em frente, grelhado and
calções still find none. `decks --words` writes the committed `plugins/data/pt-decks/decks.json` unchanged.

Still open (#835): the inflection link before a variant-only entry on the word page (acabo): the reader's look-up
already lists acabar first when pt-frequency is installed (acabo has no rank, acabar 146), but the Dictionary search
reads no form index, so the word page would need a new section; the second build's other follow-ups (German gaps,
held check words, fill filters, link rules, frequency of forms) and the first comment's (proscribed label, the slash
targets, salto à vara, estalinismo, Nova Jersey).

### #835 review round (2026-12-22)

**Agent reviews only; `humanReviewed` stays false.** Two native European Portuguese teacher agents (pt-teacher-1,
pt-teacher-2) read the 20 changed words (old and new meanings, variety and gender) and four questions; one German
reader (de-1) read the 10 changed German meanings (prompts outside the repository). 0 blocking findings, 9 advisory
(pt-teacher-1 4, pt-teacher-2 3, de-1 2). Ruled as the adjudicator rules: applied where two readers agree, or where a
finding is plainly right and uses Wiktionary's text or a plain hand-added word.

Questions: melhor, pior and vários as entries (vários with várias in the form index), scâner "Brazilian spelling of
scanner" and nos's three meanings are right for all three readers; Schwuchtel and "Muschi (vulgär)" are the right
German words (de-1).

Applied (`gloss-overrides.tsv`, 5 new lines and 3 changed):

- **fação** (R06, both teachers): "clipping of facção criminosa" is Brazilian usage: "(Brazil) clipping of facção
  criminosa (criminal gang)" ("criminal gang" hand-added).
- **pica** (R12 and question 4, both teachers): the injection sense is everyday Portuguese at every age, not childish:
  "(Portugal, colloquial) jab (medical injection)", moved before "act of mincing" and "pike" (after Portugal's other
  colloquial senses). "ter pica" reads "to be exciting, to be a thrill" (pt-teacher-2: a thrill, not plain fun; the
  line is hand-added).
- **bicha** (R01): worm and roundworm come right after queue, before the "(uncommon) female bicho" (pt-teacher-2:
  worms, ter bichas, are the commoner sense in Portugal; Wiktionary's text); worm loses its dangling "especially"
  (pt-teacher-1).
- **boiola** (de-1 R01): German "(Brasilien, abwertend, beleidigend) Schwuchtel", as the English "derogatory,
  offensive".

Local build (the extracts of 2026-12-22): every override line applies (gloss en 476, de 933; none finds nothing);
against the build before the round only bicha|noun, fação|noun and pica|noun (English) and boiola|noun (German)
change; pt-words unchanged; `decks --words` writes `plugins/data/pt-decks/decks.json` unchanged.

Follow-ups (one reader, not plainly settled):

- síndrome (R19, pt-teacher-1): o síndrome is common in Portugal; the entry stays f (the norm for both teachers); a
  gender note "also m in Portugal" would need a grammar field.
- perereca (de-1 R05): the German lines from the fill are definitions, not words ("Laubfrosch", "Gebiss,
  Zahnprothese" proposed; "künstlicher Ersatz für Körperteile" does not say denture). One reader rewriting seven
  meanings: for the German hand-meanings round.
- bicha (pt-teacher-1): in Portugal too bicha is heard as a slur for a gay man, so the warning "in Brazil bicha is a
  slur" understates it; the wording of the #799 warning is the teachers' and the owner's to change.
- pica (pt-teacher-1): injection second, before "energy" and "enthusiasm"; pt-teacher-2 placed it after Portugal's
  colloquial senses (applied).
- nos (question 3, both teachers, optional): "(reciprocal) each other" (vemo-nos amanhã) could be added.

## The course review's follow-ups: dictionary labels and false lemmas (2026-12-22)

The Portuguese course's review (`plugins/data/pt-course/REVIEW.md`, "Follow-ups (outside this pack)") named dictionary
labels and the form index's false lemmas. **Builder's change, not yet read by the teachers** (`humanReviewed: false`).

**Labels** (`gloss-overrides.tsv`, 5 English and 8 German lines, one German line changed; English and German alike):
*rapariga*'s Brazilian sense "(Brazil, vulgar, derogatory)" / "(Brasilien, vulgär, abwertend)", second and folded;
*garoto*'s coffee "(Portugal) small coffee with milk (…)" (was "(Portugal, regional) café au lait, latte"), German
added last; *propina* in German "(Portugal) Studiengebühr" first, "(Brasilien, umgangssprachlich) Bestechungsgeld" last
(the check word is held by the fill; the English already had both); *baixa* "(Portugal) sick leave (estar de baixa …)"
first, then downtown, German both; *cabra*'s insult "(chiefly Portugal, vulgar, offensive) bitch" (was "regional"),
last and folded, German "(v. a. Portugal, vulgär) Miststück" last; *mano* in German "Bruder", "Kumpel, Alter" (the
English "(informal) brother" stood). *bica* needed nothing: "(Portugal, chiefly Lisbon) espresso" is first in both
languages since #750.

**False lemmas of pt-forms** (`rarelemmas.go`, tests `rarelemmas_test.go`). English Wiktionary conjugates every verb it
lists, so a rare verb's forms are spelt like common words (aquela of aquelar, quarto of quartar, humana of humanar,
começo of comedir), and an obsolete form of a verb gets a table of invented forms (far, "obsolete form of fazer": fada,
fado, fava). pt-frequency already gave such verbs no count (#873), but the form index still named them beside the word
in lookups, and Tatoeba's sentences were filed under them. Two rules, pt-words unchanged:

- an entry every sense of which is an obsolete form of another word gives no forms (1,471 rows: far, poer, pidir,
  conhocer …);
- a verb's form that is another part of speech's word (a headword, or a form of a noun, adjective, determiner, pronoun
  or contraction) is left out for that verb when FrequencyWords' pinned list counts the verb's own forms (those no other
  word shares) under a hundredth of the form's count (`--frequency-list`; the workflow now downloads the list before
  the build). 850 forms of 462 verbs (1,064 rows): coisa → coisar, vida → vidar, aquela → aquelar, quarto → quartar,
  humana → humanar, rua → ruar, china → chinar, objetivo → objetivar, começo → comedir, aposto → apor, posto → poer.
  A form the list does not count stays, and so does every form of a verb in use: nada of nadar (own forms 7,554
  against 438,483), casa of casar, sobre of sobrar, porta of portar, obrigado of obrigar, bomba of bombar, vela of
  velar, tarde of tardar. A rule on the absolute count (a verb under 100 own forms) was measured and rejected: it
  would cut real participles (obcecado, apropriado, arguido, dourado, civilizado).

Measured on a local build of the extracts of 2026-12-22 against the same build without the rules (which matches the
release build 51154829890's pt-forms but for 9 rows): pt-forms 476,347 → 473,812 rows, nothing added; of the 2,373
verb links of the 5,000 most frequent list forms, 199 go, all to rare or obsolete verbs (the full list was read), and
the 31 common pairs checked stay (nada nadar, casa casar, como comer, tão and tá estar …). Of the course's named
verbs, aquelar, humanar, amantar, frescar, rotar and far lose every shared form, quartar, secretar, bolar and chinar
their frequent ones; finar, irar, ruas → ruar, locar, ratar, velar, bombar, peitar and objetivar keep forms their own
use supports (their own forms counted over a hundredth of the shared form). pt-levels: **0 rows change** (#873 had
already taken these verbs out); pt-frequency: no rank in the top 5,000 changes, 21 in the top 10,000.

### Teacher round on the follow-ups

Two agents acting as native teachers of European Portuguese, two acting as native German dictionary editors and an
adjudicator read the new labels, the 199 form links the rare-verb rule removes from the 5,000 most frequent forms, and
the meanings of the seven words. No removed link was named (both asked that *tá* and *tão* keep their link to *estar*,
which they do). Applied: *baixa*'s "medical discharge" (in Portugal leaving hospital is *ter alta*, and *dar baixa*
means being admitted) is now "(military) casualty; a drop, fall" (both teachers); *garoto* is "boy, kid (child)", as
"young man" is the Brazilian sense (adjudicator); German: *propina* "(Portugal) Studiengebühren" and "(Brasilien)
Bestechungsgeld, Schmiergeld" (a normal word there, not colloquial), *cabra* "vulgär, abwertend", *garoto* "Junge,
(süddt., österr.) Bub" and "(umgangssprachlich) Stöpsel, Knirps (kleiner Junge)", and German meanings for *cabra* (2)
and the interjection *mano* (both German reviewers). Rejected by the adjudicator: a Lisbon label on *garoto* (ordered
all over Portugal; *pingo* is another drink), a Brazil label on *mano* "bro" (everyday youth speech in Portugal too), and
a shorter German first sense of *rapariga* (the warning on the neutral sense is there by design).


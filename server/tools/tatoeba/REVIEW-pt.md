# European Portuguese example sentences: teacher review notes (#744)

`pt-sentences-tatoeba-en` and `pt-sentences-tatoeba-de` show Tatoeba's sentences as their owners wrote them; the
project chooses which ones a learner meets and under which word. Tatoeba has one code (`por`) for Portugal and Brazil
and most of its Portuguese is Brazilian, so the choice has two parts: the **variety filter and the filing rules** in
`rules.json` ("portuguese"), which run on every sentence, and the **sentence review** of what the filter keeps for the
most frequent words, whose removals go into `skip-pt.tsv` beside this file with the reason. Tatoeba's text is never
edited. **Reviewed by agents acting as native-speaker teachers of European Portuguese, not yet by a person**
(humanReviewed: false; the packs' notice says so).

## Who reviews

Two teachers, independently, and an adjudicator who sees both answers (`claude -p --effort high`, no tools; plan §4;
the prompts of the sentence review are in `scripts/pt-sentence-review.mjs`):

- `pt-teacher-1`: a native speaker from Lisbon, fifteen years teaching Português Língua Estrangeira to adults (A1–B2,
  CAPLE), strict about European usage, the 1990 spelling as Portugal applies it, clitic placement and register;
- `pt-teacher-2`: a native speaker from Porto who lived in Germany, teaches Portuguese to German- and English-speaking
  adults and writes graded readers; checks the English and German translations and false friends too;
- `pt-adjudicator`: the head of a Português Língua Estrangeira department at a Portuguese university; decides every
  point the teachers raised.

## The rules (rules round 1, 2026-12-22)

The first filter (Brazilian words, the progressive with *estar*, five pronouns at the start, two *fato* phrases, a
filing rule by the word before) went to both teachers with the fixture's results; the adjudicator decided every point
they raised (the prompts and answers stayed in the builder's session; this section is their summary). What changed:

- **False positives fixed.** *Fato* phrases now need the "fact" reading (*o fato é que*, *de fato,*): *O fato é novo*
  (the suit) stays. A sentence start after . ! ? … needs a capital (*O Dr. me disse* is no start). *estado* counts as
  *estar* only after *ter*/*haver*; *estada*, *estados*, *tão* never. *Orlando* and *o formando* are no gerunds (a
  capital, or after an article, possessive or preposition); *bem-estar* is one word; *ficar sabendo* is exempt; a stop
  word (*e*, *que*, *quando* …), a form of *ir* or *vir* or *a* + infinitive ends the search for the gerund.
  `neverMarkers` (*sector*, *facto*, *contacto*, *estômago*, *trem de aterragem*, *abacaxi*, forms in *-ámos*) are never
  markers.
- **Missed Brazilian sentences added.** The progressive with *ficar*, *continuar* and *andar* (gerund next) and spoken
  *tá*, *tava*; a subject before the pronoun (*Eu te amo*, *Ele nos ajudou*, *nos* only before a verb in *-mos* or
  without *-s*); `brazilianWords` (*ônibus*, *banheiro*, *Moscou*, *quatorze* … whatever the dictionary says); and 45
  phrases (*todo mundo*, *café da manhã*, *Por que você*, *Meu nome é*, *pode me ajudar*, *com você*, *para você* at a
  clause's end, *o celular*, *suco de laranja* …), matched against each sentence of a text with Unicode word bounds.
- **Tags.** The lists of European and Brazilian tags, compared without case, accents and brackets. A European tag
  saves a sentence from every marker except a spelling from before 1990; a sentence with both kinds goes through the
  markers; the bare tag *Portugal* is not used (*Brazil* and *Brasil* joined `brazilTags` in rules round 4).
- **Filing.** A verb form spelled like another word (*como*, *gosto*, *casa*, *jantar*) is the noun only after an
  article, determiner or preposition it agrees with (*esta casa*, *os gostos*; never an infinitive after *a*, *para*,
  *sem o* …), the verb only after a subject, *não* or an object pronoun it agrees with (*ele casa*); *o*, *a*, *os*,
  *as*, *nos* after *não*, *que* or a subject are pronouns and say nothing; *já* counts only first or after a subject;
  *Gosto de* first in a sentence is the verb. *Como*, *para*, *era*, *são*, *vale* and other function words are never
  filed this way. In every other case the word is not filed.
- **Held words.** *fato*, *apelido*, *propina*, *camisola*, *rapariga*, *bicha*, *terno*, *legal*, *tela*, *grama*,
  *suco*, *dirigir*, *pegar*, *peão*, *sítio*, *concreto* have a meaning only Brazil uses: their sentences go to the
  review sample (rank 0) and into no pack until the teachers have read them (`heldWords`).
- **Later (a follow-up issue):** ranking sentences by European evidence and by owner, limiting *você*, ranking a
  missing article lower, keeping *óptimo* sentences as evidence of a European owner, fixed frames for *para*, *como*,
  *nada*.

**Not applied as decided, and why:** the adjudicator asked to file *fato* as "suit" only with a clothing signal
(*gravata*, *vestir* …). *Fato* is on `heldWords` instead, which is stricter (no example until reviewed); the
adjudicator accepted it in round 2.

## The rules (rules round 2, 2026-12-22): the implementation checked

The adjudicator compared the implemented `rules.json` section with the decision, given ten points where the builder
deviated or chose a detail. Verdict: **no blocking issue**. Accepted: *fato*
held (above); a two-word `neverMarker` exempts its words in the whole sentence; the tag precedence; the context rule
only for words whose readings mix a verb and another word, and two readings that both agree are not filed (*o
seguro*); a held word with two entries of one part of speech gets no sentence. Changed as asked:

- `gerundNotAfter` leaves out *nos*, *os* and *as* (before a gerund they are the Brazilian pronoun: *está nos
  ajudando*) and adds the contracted demonstratives (*neste*, *daquele* …);
- the one-word `neverMarkers` are hidden from the ê/ô phrase only (`"masked": true`), so *suco de abacaxi* still matches
  its phrase;
- *trem* is on `heldWords` for good: the sentences that pass the filter say *trem de aterragem*, and the dictionary's
  *trem* is the Brazilian train;
- the random sample of dropped sentences takes those with at least one word outside the first 1,500;
- the report names every held word that has no sentence to review (to hand-pick its examples);
- the report's tag list matches the normalised tag and also lists *ptbr*, *angol…*, *moçambi…* and every check tag.

The shared filter already drops the quality tags `@change`, `@check`, `@delete` and `@needs native check` (also when a
European tag is present), as the adjudicator required.

## Rules round 3 (2026-12-22): the real data

The first `portuguese-packs` run on the real export (workflow run 51033609052, Tatoeba of 2026-12-22) wrote
`report-pt.txt` and `check-pt.tsv`; both teachers read them independently and the adjudicator decided every point
(the prompts and answers stayed in the builder's session; this section is their summary). What was read:

- **The tag names**: the 25 tags of `report-pt.txt`, "tags that may name a variety", with their counts (*@change* 703,
  *@check* 166, *brazilian portuguese* 110, *portuguese from portugal* 90, *brazil* 37, *portuguese from brazil* 35,
  *@check translation* 27 … down to *@delete* 2).
- **`check-pt.tsv`**: 300 "word" lines (the words that drop the most sentences by the dictionary rule, each with its
  marker and one example), 397 "phrase" lines (up to 10 sentences for each of the 43 phrases that matched), 200 "kept"
  sentences (of 35,454) and 200 "dropped" ones (of 11,718) with a word outside the first 1,500.

`pt-teacher-1` raised 44 points (21 blocking), `pt-teacher-2` 45 (19 blocking). The adjudicator merged them into 50
decisions: **42 applied, 5 rejected, 3 follow-ups**; no blocking point is left.

**Applied** (all in `rules.json` unless said otherwise):

- **Tags.** `brazilTags` gets *brazilian saying* and *regionalism:brazil* (3 sentences each). The check tags are
  matched by their exact name, so the real names are added: *@check translation* (the configured *@translation check*
  never occurs), *@possible copyright infringement*, *@unlink*, *@change or unlink*, *@check link*, *@check links*,
  *@change or delete*, *@change homoglyphs*, *@change hidden characters*.
- **Words that are no marker** (`neverMarkers`): *Rio de Janeiro*, *Primeiro de Abril*, *carácter* (Portugal keeps the
  c), *bastantes*, *periferia(s)*, *ilha(s)*, *mina(s)*, *xixi*, *jacaré(s)*, *mp* (MP3), *hein*, *experimento(s)*,
  *conectar*, *curry*, *suco(s) gástrico(s)*, *cachorro(s)-quente(s)*, and the names *Bahia*, *Antonio*, *Magdalena*,
  *Lingua Franca Nova*, *Van Buren*, *Van Gogh* (until the names rule below). *infeccioso* and its forms leave the
  list: Portugal writes *infecioso* under the 1990 agreement.
- **Brazilian words** (`brazilianWords`): *caráter*, *suco(s)* (Portugal: *sumo*; *suco* leaves `heldWords`, the
  evidence settles it), *cachorro(s)* (dog; Portugal: *cão*), *saquê*.
- **A month name first in a sentence** (*Janeiro é o primeiro mês do ano.*, 405337, 736202, 870590) is no spelling
  from before 1990: a capital for the start. No value can say this, so it is code (`variety.go`); a capitalised month
  inside a sentence stays a marker.
- **Pronoun before the verb**: `subjectProclisis.objects` gets *se* (*Eles se apaixonaram*), `subjects` gets *isso*,
  *isto*, *aquilo* (*Isso me fez*). The possessive phrase takes any noun and the plural possessives (*Meus colegas me
  receberam*). *tu* leaves the subjects of the two question phrases (*O que tu me deste?* is colloquial European). The
  closed list after a modal + *se* gets *safar*, *sentir*, *lembrar*, *esquecer*, *preocupar*, *acostumar*, *sentar*,
  *levantar*, *mudar*, *deitar*, *vestir*, *despedir*, *apaixonar*.
- **New phrases**: *precisar* + infinitive after a subject (*Eu preciso estudar*; *é preciso fazer* is European), the
  greeting *Oi* (not *Oi?*, pardon?), *rotatória* after an article or preposition (the adjective *força rotatória* is
  European), *bravo* = angry in the first and second person or with *com* (*O mar está bravo* is European), *dar a
  mínima* at a clause's end or before *para*.
- **Held words.** *esteira* joins `heldWords` (treadmill, conveyor: Brazil only; mat, wake: European). **A sentence
  with a held word now goes to the review sample only, under every word it is filed under, and into no pack** (code,
  `filed_build.go`): before, it still reached the pack under its other words (2,844 held filings, only 131 sentences
  held back; *Gato de luvas não pega rato.* 13365400 under *luva*). `review-pt.tsv` lists such a sentence under rank 0
  for each of its words, and the review prompt says that a word of the sentence is held.

**Rejected**: *opa* (mainly Brazilian as an interjection, and the example is Brazilian anyway; unsure, so no change),
*ensolarado* (no regional label in European dictionaries, used beside *soalheiro*), *acostumar com* (European grammars
admit it), *ao invés de* (correct European Portuguese; a regex cannot tell the "instead of" reading, so ranking only),
*tão … quanto* (accepted in European grammars, only less usual than *como*).

**How the builder applied it, where it differs in detail:**

- The new check tags are a `dropTags` list in the Portuguese section, added to the shared one for the Portuguese packs
  only. The shared list is also the Russian packs', whose fixture uses *@translation check*; the Russian review decides
  whether the Russian packs take the real names too (#837). The shared list is unchanged.
- The *precisar* phrase is applied without its last group `(?:[ .,;:!?…]|$)`: every phrase is already bounded by a
  non-letter, and with the group the phrase matched only at a clause's end (*Eu preciso estudar mais.* did not match).

**Follow-ups** (#837; the build is run again before the packs are pinned; applied in rules round 4 below):

- Names: one rule in `variety.go` so that capitalised names pt-words does not know (*Van Buren*, *Antonio*, *Oscar
  Wilde*, *Bahia*) are never dictionary or pre-1990 markers; then this round's name entries leave `neverMarkers`.
- The 37 sentences tagged bare *brazil*: sample them and decide whether owners use the tag as a variety tag (never into
  `keepTags`).
- A clause-level rule for the pronoun before the verb after a noun subject with no attractor (*As coisas se
  acalmaram* 4031495, 8076602, 8463494), then measured.
- The 1990 agreement's silent consonants (*recepção*, *aspecto*, *perspectiva*, *excepcional* …) are classed Brazilian
  but are European spellings from before 1990: reclassify them as pre-1990; decide *espectador* (Portugal's vocabulary
  gives *espetador*) with them.
- Ranking (round 1's later list): *você* without another marker (before the packs are pinned if possible), *em um*,
  *ao invés de*, *tão … quanto*, *colocar* for *pôr*, *leva para*, a missing article before a possessive (6177155).
- For the sentence review, not the rules: 904095, 5812556, 1459696, 13365400, 11061192 (*eventualmente*, a false
  friend), 12071183 (*Presentemente*); the minor quality tags (*@change punctuation* 23, *@change capitalization*,
  *@change spacing*, *@punctuation*) are not dropped, the review sees them.
- `report-pt.txt` labels *taxi* pre-1990; it is a missing accent (*táxi*). The drop is harmless, only the label is
  wrong.
- After these changes the build runs again: compare the per-marker counts (pre-1990: *Rio de Janeiro*, the months;
  the pronoun at the start: *se*, *isso*; how many sentences the held-word rule takes out of the packs) and check that
  the new *se* subject rule drops no sentence where *se* means "if".

## Rules round 4 (#837): the follow-ups of round 3

The builder applied the follow-ups of rules round 3; the teachers have not read this round yet (the sentence lists at
the end are for them). What changed:

- **Names are no markers** (`variety.go`, `nameWord` and `wordVariety`). pt-words' labels never make a name a marker:
  a word with a capital next to another with no punctuation between them (*Van Buren*, *Oscar Wilde*, *Lingua Franca
  Nova*, *Antonio Guzmán*; a particle between two, *Vincent van Gogh*), or a word with a capital whose entries are all
  names from before 1990 (*Antonio*, *Magdalena*: today foreign names). The first word of a sentence counts only as
  the first of a run (*O Havaí*, *Em Abril* stay markers). `brazilianWords` and `pre1990Words` still count (*Moscou*,
  *Egipto*), and so does a lone *Oscar* (the award; Portugal: *Óscar*). The names left `neverMarkers` (*Bahia*,
  *Antonio*, *Magdalena*, *Lingua Franca Nova*, *Van Buren*, *Van Gogh*). *Coréia*, a name pt-words labels before
  1990, joins `brazilianWords` (Portugal has written *Coreia* since 1945; Brazil until 2009).
- **The 1990 agreement's silent consonants** are a new list, `pre1990Words`, which counts as before 1990 whatever
  pt-words says (as `brazilianWords` counts as Brazilian): the nine of round 3 (*recepção*, *aspecto*, *perspectiva*,
  *excepcional*, *respectivamente*, *decepção*, *detectar*, *percepção*, *espectro*), their family (*decepcionar*,
  *decepcionado*, *excepcionalmente*, *recepcionista*, *perceptível* …), the other pairs where Portugal dropped the
  consonant and Brazil kept it (*concepção*, *infecção*, *interceptar*, *óptico* …) and *Egipto*. **Decided:**
  *espectador*, *espectadora*, *telespectador* go with them (Portugal's vocabulary gives *espetador*): they leave
  `neverMarkers` and are spellings from before 1990. A European tag no longer keeps such a sentence.
- **A missing accent** is its own marker, "a word written without its accent": a pt-words entry labelled before 1990
  whose spelling of today only adds an accent (*taxi*: *táxi*, *lingua*: *língua*). `report-pt.txt` no longer calls
  *taxi* a spelling from before 1990; a European tag does not keep it either. *idéia* (the accent went) stays before
  1990.
- **The pronoun before the verb after a noun subject** (`nounSubjectProclisis`, `variety_clause.go`): an article first
  in a sentence, a noun phrase of at most four words (nouns, adjectives, names, *de*/*do*/*da* … inside), *se* and a
  verb form all of whose readings are a past tense of the indicative (preterite, imperfect, pluperfect) and none a
  subjunctive (*As coisas se acalmaram*, *A saúde mental de Tom se deteriorou*). Never after an attractor (*não*,
  *já*, *também*, *só*, *quase* …), before *calhar* (*se calhar*), across a comma, or before a subjunctive or a
  present: *se* = "if" takes those (*A casa se fosse minha*, *O carro se chover*). Its marker is the existing "a
  pronoun before the verb at the start of a sentence".
- **Ranking** (`rankLower`): eight phrases drop nothing; under each word a sentence with fewer of them comes first,
  before the length (`filed_build.go`): *você*/*vocês*, *em um*/*em uma*, *ao invés de*, *tão … quanto* (up to three
  words between), the forms of *colocar*, *levar* + a time + *para* (*Quanto tempo leva para*, *leva anos para*), a
  possessive without its article at a sentence's start (*Minha mão*, 6177155; not *Meu Deus*) or after a preposition
  (*com minha mãe*). `report-pt.txt` counts each with three examples.
- **The bare *brazil* tag.** The tags are not among the artifacts the sandbox can read (Tatoeba's downloads are
  blocked there), so its 37 sentences could not be sampled here. `report-pt.txt` now lists every sentence with a bare
  country tag (*brazil*, *brasil*, *portugal*) with what the filter found. **Decided for now:** it stays a topic tag,
  used for nothing (never in `keepTags`); the teachers read that list in the next run and decide whether it joins
  `brazilTags`. **Decided after the run on this branch (2026-12-22):** both teachers read the 40 sentences with a bare
  country tag: owners use *brazil* and *brasil* for the variety (nearly every one is Brazilian Portuguese about
  something else: *legal*, *grana*, *vem vagando*, *câmera*, proclisis), so both joined `brazilTags` and the seven
  such sentences that passed the filter leave the packs. *portugal* marks European Portuguese too, but stays out of
  `keepTags` (its two sentences pass anyway); the report lists only it now.
- **Shared check tags (Russian):** left alone. The real tag names stay in `portuguese.dropTags`; the shared
  `dropTags` keeps *@translation check*, which the Russian fixture uses. The Russian review decides.

**Measured** on the data of the last runs, not a new export: the sandbox cannot download Tatoeba, so the corpus is
every sentence of `variety-pt.tsv` and `review-pt.tsv` of run 51033609052 and of the packs of run 51056719839 (84,392
sentences, no tags, so neither tag rule counts), checked with the pt-words and pt-forms of run 51056719839. "Round 2"
is the filter of develop at b95a9a00e (what run 51033609052 built with), "round 3" develop before this change. Sentences
that round 3 newly dropped and that neither run kept are missing from the corpus, so the round 2 → 3 columns are a
lower bound.

| Marker | Round 2 | Round 3 | Round 4 |
| --- | --- | --- | --- |
| a Brazilian word or spelling | 7,600 | 7,795 | 7,621 |
| a spelling from before 1990 | 242 | 184 | 344 |
| ↳ *Janeiro* of *Rio de Janeiro* | 29 | 0 | 0 |
| ↳ a capitalised month (inside a sentence from round 3) | 42 | 30 | 30 |
| a word written without its accent | – | – | 13 |
| the progressive with a gerund | 14,224 | 14,124 | 14,124 |
| a pronoun before the verb at the start of a sentence | 3,456 | 3,735 | 3,861 |
| ↳ a subject pronoun + *se* (*Eles se apaixonaram*) | – | 264 | 264 |
| ↳ *isso*, *isto*, *aquilo* + pronoun | – | 19 | 19 |
| ↳ a noun subject + *se* | – | – | 126 |
| a phrase on the teachers' list | 12,263 | 11,959 | 11,959 |
| kept | 46,607 | 46,595 | 46,470 |

- From round 3 to 4: 135 sentences are newly dropped (126 by the noun subject, 9 by *espectador*, *espectro*,
  *telespectador*), 10 newly kept (names), and 193 change only their label (173 silent consonants from Brazilian to
  before 1990, 13 to a missing accent, 7 *Coréia* from before 1990 to Brazilian).
- **The noun-subject rule** matches 144 sentences (126 of them have no other marker). All 144 were read: every one is
  the reflexive *se* (*O sol se pôs*, *Os olhos de Tom se arregalaram*, *O senhor se molhou?*); **none has *se* =
  "if"**.
- **Ranking:** 4,400 of the 46,470 kept sentences rank lower: *você* 2,554, *em um* 220, *ao invés de* 6, *tão …
  quanto* 59, *colocar* 155, *levar … para* 6, a possessive without its article first 883 and after a preposition 624.
- **Not measured here:** the held-word rule (how many sentences leave the packs) needs the whole build. Run
  51033609052 held back 131 (English pack) and 13 (German) sentences under the old rule.

**On the next `portuguese-packs` run**, compare `report-pt.txt` with run 51056719839's: each marker's count in both
packs (above all "a spelling from before 1990", the new "a word written without its accent" and "a pronoun before the
verb at the start of a sentence"), "a word held for the teacher review (heldWords)", the new "ranked lower" counts,
and the list of sentences with a bare country tag (the *brazil* decision). Check in `variety-pt.tsv` that no sentence
dropped with a detail "<article> … se <verb>" has *se* = "if".

**For the teachers** (sentence review, not the rules), with the round 3 list (904095, 5812556, 1459696, 13365400,
11061192, 12071183):

- Newly kept (names): 1412404 and 8155939 (*Pizza Havaí*: the Brazilian spelling inside a name), 4652619 (*Borneo*),
  7724557, 11852578, 11871971, 11889642, 12537460, 13996813, 13998934 (*India*, a missing accent in a name).
- Newly dropped, *espectador* & co: 2616797, 8006331, 8006337, 9090255, 10775716, 11037500, 11510563, 11690377,
  13463408.
- Newly dropped, the noun subject: 381701, 382017, 405405, 406500, 749453, 756818, 874873, 880969, 897386, 999764,
  1032618, 1210277, 1212831, 1299203, 1320555, 1336243, 1413130, 1501372, 1534383, 1544898, 1558954, 1649417,
  1687574, 1701055, 1732339, 1825796, 2490552, 2593255, 2593256, 2633024, 2652935, 2660261, 2665436, 2668865,
  2668885, 2680721, 2688053, 2720565, 2726611, 2812575, 2939086, 3029704, 3044436, 3086529, 3265779, 3672840,
  3878551, 3902341, 4031495, 4042419, 4464606, 4537287, 4606058, 4760935, 4830131, 4879484, 4937727, 4964643,
  4997751, 5175182, 5311161, 5410253, 5474482, 5541779, 5551996, 5560290, 5655599, 5699319, 5878290, 6016988,
  6104162, 6197873, 6215248, 6216475, 6216476, 6216477, 6216478, 6367030, 6367034, 6534467, 6536409, 6558954,
  6573503, 6604189, 6606513, 6970274, 6970275, 6993861, 7028791, 7033273, 7157313, 7189089, 7208105, 7254435,
  7285625, 7308961, 7308965, 7441345, 7553309, 7584928, 7589441, 7683969, 7833732, 8076602, 8290421, 8463494,
  8556885, 8642284, 10005621, 10021995, 10101033, 11008537, 11011421, 11255809, 11255811, 11387750, 11469333,
  11469334, 11710364, 11733725, 12375669, 12548747, 13036752, 13916580, 13916581, 14105034.

## Before the first release (blocking)

Before the packs are pinned, the teachers read:

1. **The real tag names**: `report-pt.txt`, "tags that may name a variety"; the tag lists are corrected against it.
   **Done** in rules round 3 (above).
2. **`check-pt.tsv`**, which the build writes: the 300 words that drop the most sentences by the dictionary rule, each
   with its marker and one example (a wrong one goes into `neverMarkers`); up to 10 sentences per phrase (a phrase that
   drops a correct, ordinary European sentence is narrowed or removed); 200 kept and 200 dropped sentences with words
   outside the first 1,500. **Done** in rules round 3 (above).
3. **`review-pt.tsv`**: the sentence review below, held words included. **Done** in sentence round 1 (below), on
   the `review-pt.tsv` of the run built with rules round 3.

## Round 0 (2026-12-22): the fixture

The real files cannot be downloaded from the cloud sessions (Tatoeba answers 403), so the review step was built and
run on the hand-made fixture (`testdata/portuguese/`, before rules round 1): 112 lines (sentences shown under 54 words).
The batches with every answer are in `testdata/portuguese/review/`, the skip list `apply` wrote is
`testdata/portuguese/review/skip-pt.tsv`, and `TestPortugueseReviewSkipList` checks the build reads it.

- Each teacher wanted 22 lines skipped; they agreed on 21. The adjudicator decided the 23 lines either flagged: 22
  skipped (13 for the Portuguese, 7 for the English translation, 2 for the German one), 1 kept. They became 8 skip
  lines (a sentence shown under several words is one line).
- **The Portuguese:** *É uma ação boa* (unidiomatic word order: *uma boa ação*), *Ele está comendo pão* (the Brazilian
  progressive, kept by its European tag: the review catches what a wrong tag lets through), *Estamos em casa, comendo
  pão* (the Brazilian gerund after a comma, which the filter's punctuation rule lets through), *O gosto é bom* (for
  food, Portugal says *sabe bem*), *Dar-lhe-ei o livro* (correct, but literary mesoclisis learners should not copy).
- **The translations:** *Eu leio* and *Eu falo* translated as "I'm reading", "I'm talking" (the progressive is *estou
  a*); *Diga-me a verdade* as German *Sag mir* (the register is *Sagen Sie*).
- **What this says about the real data:** the filter cannot see word order or register; the review has to. The
  gerund after a comma is common in Brazilian Portuguese and rare in Portugal; if the first real round finds many, a
  rule is a follow-up.

## Sentence round 1 (2026-12-22): the first real sample

`review-pt.tsv` of `portuguese-packs` run 51056719839 (develop at 13662049, built with rules round 3): 16,218 lines,
every one new (`skip-pt.tsv` was empty). 13,895 lines are the sentences shown for the 1,500 most frequent words (1,872
words with their ties), 2,323 lines (rank 0) the sentences with a held word, under each word they are filed under.
`plan` wrote 406 batches of 40 lines.

**How it was run.** `claude -p` is not signed in on the cloud sandbox, so the three roles ran as agents, each given a
self-contained prompt file as its whole task (the persons and the task text of `scripts/pt-sentence-review.mjs`;
at most 40 KB, whole batches): 54 files a teacher (and one extra for batch 124), in five waves of 12, and 98
adjudicator files holding the lines either teacher flagged with both answers. A teacher answered with a TSV row for
each line that is not OK (`skip` with a note on the Portuguese or the word, or `fix-translation` for the English or
German) and a closing `# reviewed <first>-<last>` line; silence is keep. The adjudicator answered every flagged line
(`keep`, or `skip` with a scope and a reason) and a closing `# decided <count>` line. Small one-off scripts (in the
builder's session, not kept: the `run a|b|c` stages do the same where `claude -p` works) wrote the prompts and
imported the answers into the batch files as the JSON lines `run` writes, refusing an unfinished file, a row that
does not parse, a flagged line answered twice or not at all, a count that does not match, and an `en` or `de` skip for
a line without that translation. Every flagged line was decided; `apply` found none undecided. The batch files are not
committed (as for the Russian round 1): `skip-pt.tsv` holds each removal with the adjudicator's reason.

| Wave | Lines (IDs) | Flagged by teacher 1 / 2 / either | Kept by the adjudicator | Skipped: pt / en / de / word |
| --- | --- | --- | --- | --- |
| 1 | 4,920 (1–4,920; ranks 1–519, the starter words) | 1,076 / 1,012 / 1,211 | 108 | 805 / 99 / 127 / 72 |
| 2 | 4,080 (4,921–9,000) | 960 / 981 / 1,086 | 87 | 806 / 69 / 78 / 46 |
| 3 | 3,520 (9,001–12,520) | 905 / 828 / 983 | 71 | 760 / 73 / 54 / 25 |
| 4 | 2,680 (12,521–15,200; held lines from 13,896) | 1,496 / 1,485 / 1,549 | 28 | 1,410 / 40 / 31 / 40 |
| 5 | 1,018 (15,201–16,218; held lines) | 859 / 841 / 868 | 9 | 826 / 14 / 17 / 2 |
| All | 16,218 | 5,296 / 5,147 / 5,697 | 303 | 4,607 / 295 / 307 / 185 |

- **Kept 10,824 lines, skipped 5,394.** Of the frequent words' 13,895 lines, 10,477 were kept and 3,418 skipped (2,700
  for the Portuguese, 261 for the English translation, 280 for the German one, 177 under the wrong word); of the
  2,323 held lines, 347 were kept and 1,976 skipped (1,907, 34, 27, 8).
- **What the Portuguese skips say.** Most (about 2,700 reasons say "Brazilian") are Brazilian usage the filter cannot
  see: Brazilian words and meanings (*pegar* for *apanhar*, *buscar*, about 600; *dirigir* "to drive", *tela*
  "screen", *legal* "nice"), a possessive without its article (*seu peão*; Portugal: *o seu*, about 580), the pronoun
  before the verb where Portugal puts it after (about 280), *você* in ordinary address, *em um* for *num*, the gerund
  (*tentando*), a bare first name as the subject (*Tom riu.*; Portugal: *O Tom*). The rest are unnatural or
  ungrammatical sentences, sentences too long or too puzzling for a learner, and unsuitable content. The patterns that
  recur (the possessive without its article, *em um*, the bare first name) are candidates for filter rules in a
  follow-up; until then the skip lines carry them.
- **Applied:** `apply` added **4,277 lines** to `skip-pt.tsv` (4,261 sentences: 3,564 left out of both packs under
  every word, 265 out of the English pack and 263 out of the German one, 185 under one word only; a sentence shown
  under several words is one line). The next run's `report-pt.txt` shows which lines matched.

**Held words.** A held word leaves `heldWords` when the teachers found its sentences European (most of them kept),
counting the distinct rank-0 sentences that use the word in any form:

| Word | Sentences | Kept | Skipped for the Portuguese | Decision |
| --- | --- | --- | --- | --- |
| *rapariga* | 25 | 24 | 1 (*em uma*, not the word) | leaves |
| *peão* | 32 | 19 | 13 (article-less possessives, *em um*, long chess notation; none for the Brazilian "farmhand") | leaves |
| *camisola* | 6 | 4 | 2 (the Brazilian "nightgown") | leaves; the two are in `skip-pt.tsv` |
| *pegar* | 623 | 27 | 596 | stays |
| *dirigir* | 313 | 31 | 282 | stays |
| *legal* | 118 | 8 | 110 | stays |
| *tela* | 25 | 4 | 21 | stays |
| *apelido* | 21 | 2 | 19 | stays |
| *esteira* | 5 | 1 | 4 | stays |
| *propina* | 4 | 0 | 4 | stays |
| *concreto* | 2 | 1 | 1 | stays |
| *sítio* | 1 | 0 | 1 | stays |
| *trem* | 1 | 1 | 0 | stays (rules round 2: the dictionary's *trem* is the Brazilian train) |
| *fato*, *bicha*, *terno*, *grama* | 0 | | | stay (no sentence to review) |

Sentences that leave the review with *rapariga*, *peão* or *camisola* reach the packs through the usual filing; a
later build's new sentences with them are no longer held.

## Running the real review (after the first `portuguese-packs` run)

1. **Get the files.** From the run's `portuguese-packs-report` artifact (`review-pt.tsv`, `variety-pt.tsv`,
   `check-pt.tsv`), or from the job log, where the build step prints each gzipped and base64-encoded between markers:

   ```sh
   gh api repos/Elaktrato/qinqin/actions/jobs/<job id>/logs > job.log
   for f in review-pt.tsv variety-pt.tsv check-pt.tsv; do
     sed -n "/--- $f.gz.b64 begin ---/,/--- $f.gz.b64 end ---/p" job.log | sed '1d;$d' \
       | sed -E 's/^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9:.]+Z //' | base64 -d | gunzip > "$f"
   done
   ```

2. **The blocking checks** above: the tags and `check-pt.tsv` go to the two teachers and the adjudicator as a rules
   round; their changes go into `rules.json` (and are recorded here).
3. **Review the sentences** (from the repository root; the work folder is git-ignored; 40-line batches):

   ```sh
   node scripts/pt-sentence-review.mjs plan --sample review-pt.tsv
   node scripts/pt-sentence-review.mjs run a --jobs 4
   node scripts/pt-sentence-review.mjs run b --jobs 4
   node scripts/pt-sentence-review.mjs run c --jobs 4
   node scripts/pt-sentence-review.mjs apply
   ```

   `run` asks a batch again (up to three times) for answers that are missing or do not parse; run a stage again to
   finish what is left. `apply` refuses while a line is undecided, adds one line to `skip-pt.tsv` for every decided
   removal and prints the counts. A held word (rank 0) whose sentences the teachers found European leaves `heldWords`
   in the same change (*trem* stays).
4. **Record the round here**, commit `skip-pt.tsv`, `rules.json` and this file in a pull request, and run the workflow
   again on it (label `portuguese-packs`). `report-pt.txt` of that run shows the skip lines that matched; the zips of
   that run are the ones to pin (gloss `-` for the English pack, `de` for the German one).
5. **Later builds** bring new and changed sentences: review the lines of the new `review-pt.tsv` whose id is not in the
   last round's sample, and add a round here.

### Rules round 4: the teachers' round

Two agents acting as native teachers of European Portuguese read the 135 sentences round 4 newly drops, the 10 it newly
keeps and the notice's wording; an adjudicator decided the point only one raised. Applied: *India* (Portugal:
*Índia*; both teachers, blocking), *Borneo* (*Bornéu*) and *Havaí* (*Havai*; Pizza Havaí twice) are markers again
(on `pre1990Words` and `brazilianWords`, which count inside a name), so those four sentences stay out; *espectro* left
`pre1990Words` (adjudicator: AO90 gives Portugal both *espectro* and *espetro*), so 2616797, 10775716 and 11690377 come
back; 11510563 joined `skip-pt.tsv` (*transtorno do espectro autista* is Brazil's term, Portugal says *perturbação do espetro do autismo*). No sentence
of the noun-subject rule was named, and the notice's wording stands.

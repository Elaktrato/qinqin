# pt-frequency: teacher review (P5a, #737)

Two teachers, independently, and an adjudicator who saw both reviews and the builder's hard facts (`claude -p --effort
high`, no tools; Portuguese plan §4). They are agents acting as native-speaker teachers of European Portuguese, not yet
a person; the pack's notice says so.

- `pt-teacher-1`: a native speaker from Lisbon, fifteen years teaching Português Língua Estrangeira to adults (A1–B2,
  CAPLE), strict about pt-PT usage, AO1990 spelling as Portugal applies it, clitics and register, quick to flag
  Brazilianisms;
- `pt-teacher-2`: a native speaker from Porto who lived in Germany, teaches Portuguese to German- and English-speaking
  adults and writes graded readers;
- `pt-adjudicator`: the head of a PLE department at a Portuguese university.

## Round 1 (2026-12-20): the Top 500 material

**What was reviewed.** `pt-words` (P2, #736) is not built yet, and the cloud cannot reach kaikki.org, so the lemma
ranking itself could not be produced here. The teachers reviewed the **1,200 most frequent forms** of the pinned list
(rank, form, count; they hold the main forms of almost every word of the future Top 500) and 150 rarer forms chosen for
the spelling and Brazilianism questions, as the material of a Top 500 deck for adult A1–A2 learners: junk, names,
vulgarity, Brazilianisms, old spellings the automatic rule misses, and missing core words. The builder's hard facts given
to the adjudicator: a line that names a word the dictionary lacks matches nothing (and is reported); the automatic
pre-1990 rule never moves a word that exists (facto, contacto, secção, pacto stay: ruling P1.5); a spellings line has
one target; a form shared by several words counts for each established one, with no hand split and no cap; a Brazilian
line removes a word's count unless the dictionary marks it; the list is never edited.

**Both teachers:** the list is clearly European (tu-forms estás, tens, sabes above você; equipa, telemóvel, rapariga,
miúdo, fixe, pronto, sítio, altura, connosco, facto, contacto, bebé); Brazilian leakage (pra, idéia, garota, the gerund
fazendo) is small. The distortions are the subtitle ones: names, English, dubbing translationese (você, lamento,
esposa, Sr.), crime/war/sci-fi words (polícia, arma, capitão, dólares), and too little everyday A1 life.

**Decided by the adjudicator** (all applied; the files carry each line's reason):

- `stoplist.tsv`: 26 names (John, Jack, Sam, Michael … Maria, João; Jesus and Cristo, mostly dubbed exclamations;
  América; Deus stays: meu Deus, graças a Deus) and 8 very strong obscenities and slurs (puta, foder, foda, foda-se,
  caralho, cabrão; cona and paneleiro as a precaution for the Top 2000) as words; 32 listed forms (English: the, i, you,
  and, to, of, yeah, okay, hey; interjection noise: ok, oh, ah, ei, uau, uh, hmm, hum; fragments s, á, iorque; mr, mr.,
  mrs., miss; fbi; tom, whose count is the name Tom; tradução, inflated by subtitle credit lines; and the strong
  obscenities again as forms, so that puta cannot land on puto, "kid").
- `spellings.tsv`: 56 forms the automatic rule misses: accents the 1990 agreement dropped (pára → parar, vêem → ver,
  dêem, lêem, crêem, vôo, enjôo, abençôo, pêlo → pelo the noun, pêra, pólo, jóia, bóia, heróico), hyphens it dropped
  (hei-de, há-de, hás-de, hão-de → haver; fim-de-semana, casa-de-banho, dia-a-dia, auto-estrada, pára-quedas,
  pára-choques), old Brazilian spellings (idéia, estréia, platéia, assembléia, européia, geléia, apóio, the trema:
  tranqüilo, freqüência, agüentar, cinqüenta, conseqüência, lingüiça; registro → registo), abbreviations (sr., sra.,
  dr., dra.), clipped forms (pra, pro → para; tá, tô → estar) and broken forms (nao, näo → não).
- `brazilian.tsv`: 8 Brazilian-only words with the pt-PT word instead: cadê (onde está?), né (não é?), geladeira
  (frigorífico), xícara (chávena), grana (dinheiro), ônibus (autocarro), esporte (desporto), time (equipa).

**Disputed points, as decided:**

- *ok, oh, ah, ei, uau*: all stopped (teacher 2). Learners know them, ei is dubbed "hey"; the pt-PT equivalents (está
  bem, pronto, olha) count anyway. *ai* stays, a genuine pt-PT interjection.
- *pra, pro, tô*: counted for para and estar (teacher 1), not branded Brazilian: they are clipped uses also heard in
  pt-PT speech ('tou, p'ra) and can never surface as cards. *tá* → estar, confirmed.
- *banheiro*: not Brazilian (teacher 1): pt-PT banheiro is a beach attendant; listing it would delete the word. The
  "bathroom" sense is a sense label for P2.
- *foda, foda-se*: stopped as words beside foder, and as forms (Wiktionary gives them their own headwords).
- *dra.* → doutora (the build reaches doutor if doutora is only its form).
- *tradução*, *tom*: stopped as forms; the losses (tradução as a word, tom "tone") are recorded for the level lists.
- *registro*: a spelling of registo, not a Brazilian word.
- *homographs* (para, como, consigo, foi, pelo, casa, era): left to the build's established-word rule; sente-se may
  count for sentir only, accepted since sentar keeps senta-te and its other forms.
- *Brazilian senses* of garota, garoto, moça, moço, cara, legal, celular, trem: not listed (both teachers): sense labels
  are P2's variety overrides. Cards must give the pt-PT words (rapariga/miúda, casa de banho, telemóvel, comboio).
- *você* keeps its count; its card teaches tu and o senhor/a senhora first and says você can sound blunt in Portugal.

**Missing core words** (recorded for the estimated level lists, P5b, and the theme decks, P17; the frequency list is
never edited): euro, preço, custar, barato, comboio, autocarro, metro, bilhete, estação, pequeno-almoço, almoço,
almoçar, pão, leite, peixe, restaurante, supermercado, morar, morada, casa de banho, fim de semana, estudar, aula,
cadeira, português, férias, praia, chuva, chover, calor, calhar (se calhar), giro, the days of the week, the months, the
numbers (the adjudicator: the full set 0–100), the basic colours, and tom and tradução at B1. Both teachers: the Top 500
of a film corpus must be paired with a hand-made A1 core list.

**Notes for other items** (not this pack's): register labels on bué, fixe, pá, gajo, gaja, merda, porra (P8 cards);
cross-variety warnings on rapariga and puto; obrigada as a form of obrigado; multiword headwords (fim de semana, casa de
banho, se calhar, por favor, com licença) need dictionary support (P2/P3), or their counts scatter onto the parts.

**Blocking left: none.**

**To check at pin time** (owner, §6): the build's `REPORT-frequency.md` lists "The Top 500 as the decks take it",
the lemma ranking this round could not see. Before the pack is pinned, that list gets the same review (round 2): junk
that reaches it through a lemma the forms did not show, Brazilian words `pt-words` does not mark, and the stoplist and
spellings lines that matched nothing.

## Builder fix (2026-12-22): the decontaminated count (#812, plan P5a.8)

The P3 adjudicator asked for counts that leave out the forms that are another word written without its accents:
subtitles write *numero* and *historia* for *número* and *história*, and the old count gave them to the rare verbs
*numerar* and *historiar*, which then ranked among the 5,000 words whose forms block a typed answer. `unaccented.go`
now counts such a form for the accented word when the form is rarer than the accented one, is no headword of its words
(but a spelling from before 1990), and none of its words has a twentieth of the accented form's count as evidence of
its own. The report lists every move ("forms counted for the word they are written without its accents").

**Result** on the local build (pt-words of the round-2 deck fix, pinned list): 293 forms move (policia 9,548 →
polícia, sitio → sítio, familia → família, numero 1,488 → número, historia 1,236 → história …). Eleven words leave the
top 5,000: policiar (1,259 → 15,424), sitiar (2,086 → 14,416), noticiar (2,738 → 11,506), gloriar (2,955 → 25,322),
ultimar (3,145 → 20,745), fossar (3,347 → 29,153), seriar (3,977 → 19,408), vitimar (4,196 → 13,129), vero (4,340 →
16,683), to (4,413 → 17,696), numerar (4,512 → 11,602); musicar, politicar, obviar, amanhar, aguar, principiar,
maquinar and magnificar fall from 5,000–8,000 to past 15,000. praticar (1,793), fabricar (3,149), criticar (3,423) and
copiar keep their ranks. The Top 500 changes by one word (sítio in, magoar out).

## Round 6 (2026-12-22): the blocking pairs ranked 2,000–8,000 (#812)

With `pt-frequency` in `api.OthersFrequencyPacks`, a form of another word among the 5,000 most frequent blocks a typed
answer. Before it does, two teachers (pt-teacher-1, Lisbon, PLE; pt-teacher-2, Porto) read the 128 pairs whose lemma
ranks 2,000 to 8,000 on the decontaminated build: a card's answer, the form a learner might type for it, and that
form's word. Each pair is *block* (another word: wrong) or *slip* (right with a correction).
`server/internal/lemmaforms/reviewed-pt.tsv` takes their verdicts; a verdict stands over the 5,000 cut. The prompts
are kept beside the worktree (`review-812/prompts/`, not committed).

The teachers agreed on 110 pairs and split on 18. An adjudicator (head of a PLE department, Lisbon; same panel) took
every agreed verdict and judged the splits: a typed form that is a real, common form of a different everyday word
blocks (citará of citar, destroçar, fluído of fluir, mascara of mascarar, providencia, hospede, peca, matricula,
distancia); a form only the first person singular has (anuncio, circulo, fotografo, deposito, acumulo, edito) or a
form of a rare word (res and rês for rés) slips. Both teachers kept eu calculo and eu critico blocking.

**Result**: 53 block, 75 slip (`server/internal/lemmaforms/reviewed-pt.tsv`, one line a pair, the reason in its note).
Of the 77 pairs within the 5,000, 38 now slip (até/ate, vário/vario, médico/medico, hábito/habito, silêncio/silencio
…) and 39 block; of the 51 beyond it, 14 now block (mama, seda, pasto, gala, troça, troçar, troço, vós for the common
word the row names or misses; peca, tender, patina, matricula, distancia, mascara as common forms).

- **Rows the teachers found wrong** (the form index or the dictionary, not this list): sua is above all the
  possessive, not suar; gala, pia, seda, pasto, mama, saque and troço are common nouns the row did not show (the pair
  blocks for the noun); aça is no form of aço; rés is the plural of ré, not of réu; vós is the pronoun, not the
  plural of vó; remedio is no standard form of remediar (remedeio); SOs is a Brazilian acronym plural. galar (2,717)
  and mainar (6,214) rank implausibly high.
- **First meanings that mislead** (dictionary, P8): cálculo (calculation), citar (to quote), circular, auxiliar and
  titular (the verb, not the adjective), vilão (villain), assédio (harassment), roçar (to brush, graze), cocó (pt-PT:
  poo, childish).
- **Cards that should not be cards** (Brazilian, obsolete or nonsense): atá, furô, balanco, colorê; Brazilian
  spellings consomê, saquê, cômpito, tônica, câmpus, tênder, bufê, piá, sedã, ará.
- **Rules the summaries point to (not built here)**: (1) a spelling variant of the same word never blocks (câmpus for
  campus, tónica, führer); the list makes these three slips, but the form index cannot tell a variant from another
  word written alike (trocar/troçar, calcar/calçar must block), so a general rule needs the dictionary's variety
  marks. (2) A form only the first person singular has slips by default; the teachers kept calculo and critico
  blocking, and the pairs ranked under 2,000 (which block unread) were not reviewed, so a default from the form's
  tags would change unreviewed pairs. Both are follow-ups, to be read by the teachers on the pairs under 2,000.

# pt-levels: level placements (P5b, #743)

`pt-levels` is **Portuguese levels, estimated (not official Camões levels)**: four level decks, "≈ A1" to "≈ B2"
(`levels.go`). A1 and A2 are exactly the words placed in `levels-placements.tsv`; B1 and B2 take their lines and then
the most frequent remaining taught words of `pt-frequency` (1,300 and 2,000 words). Brazilian words and spellings from
before 1990 never get a level (the build refuses such a line and reports it). A `-` line keeps a word out of the level
decks only: it stays in the dictionary (swear words and slurs included, owner 2026-12-21). The teachers placed the words
from their own experience and were told **not to consult or reproduce** the Camões, CAPLE, QuaREPE or *Português
Fundamental* lists. Same panel as above (`claude -p --effort high`, no tools). **Placed and reviewed by agents acting as
native-speaker teachers of European Portuguese, not yet by a person** (`humanReviewed: false`; the pack's notice says
so).

## Round 1 (2026-12-21): placing A1 and A2

**Material.** `pt-words` cannot be built in the cloud (kaikki.org is not reachable), so the lemma ranking of
`pt-frequency` was not available. Each teacher had the pinned list's **6,000 most frequent forms** (rank, form, count;
the stoplist's forms removed), lemmatised them, and placed A1 (target 450–600) and A2 (600–800) theme by theme, with a
set name per line; they could place B1/B2 words to keep a set together, and keep with `-` the forms up to rank 6,000
that would otherwise reach B1/B2 (names, English, noise, Brazilianisms, old spellings). The builder's hard facts were
in the brief: A1–A2 are the lines alone, B1–B2 are filled by frequency, Brazilian and pre-1990 words are refused,
lines name dictionary headwords (multiword headwords such as *bom dia*, *casa de banho*, *se calhar* allowed), one card
per written form.

**Result.** Teacher 1: A1 465, A2 667, `-` 680. Teacher 2: A1 461, A2 705, `-` 682. They agreed on 1,594 lines (A1 406,
A2 532, `-` 656); 99 words got different levels and 274 were one teacher's alone. The adjudicator decided all 373:

- **A1 is survival in Portugal**: the café and pastelaria set (bica, galão, tosta, sandes, fiambre, manteiga, chávena,
  gelado, pastelaria), paragem, apanhar, faz favor, parabéns, gosto (muito gosto), repetir; the high-frequency verbs
  deixar, dever, encontrar, olhar, passar, procurar, responder, trazer; sobre, entre, problema, ajuda, lugar, sítio;
  melhor, pior and maior together.
- **Closed sets complete**: the plural contractions (dos, das, nas, aos, às) with do/da/no/na/ao/à; the polite pronouns
  (senhora, si, consigo, connosco) with senhor, comigo, contigo; the possessives (vosso, deles, delas) with nosso,
  dele, dela; convosco stays with vos at A2.
- **Sets kept whole**: the body and clothes at A2 (the stricter Lisbon placement); seasons and basic weather (chover,
  vento) at A1 beside the months, detailed weather at A2; nationalities and marital status (divorciado, viúvo) at A1
  with the introductions.
- **Spelling**: *rés-do-chão*, *fim-de-semana*, *pára*, *vêem*, *dêem*, *hei-de*, *há-de* are old spellings (`-`);
  *rés do chão* and *fim de semana* are placed. *compras* is a plural: its headword *compra* is placed.
- **Swearing**: merda, porra, cu, cagar, mijar, pila at **B2 "rude/informal"** (everyday speech in Portugal); fodido,
  foder, cabrão (strong) and maricas (slur) `-`.
- vós, mo and ma at B2 (pronouns: alive in the north, formal and liturgical use; genuine pt-PT clitic contractions);
  covarde `-` (cobarde is the pt-PT norm); chance and ena left to frequency.
- **Blocking left: none.**

## Round 2 (2026-12-21): the A1 and A2 decks as merged, and a B1/B2 sample

Both teachers read the merged decks in full (A1 504, A2 755), the hand-placed B2 words, and two samples of the forms no
line names: the 300 most frequent (B1's start) and every tenth from rank 3,000 (B1's end and B2). Teacher 1 proposed 13
lines, teacher 2 15. Both verdicts: no Brazilian headwords, no pre-1990 spellings, sizes in range; the samples need no
exclusions (crime and war words inflated by dubbing are still real B1 vocabulary).

- **Applied (adjudicator):** pelos, pelas to A1 (with pelo, pela); àquele, àquela, àquilo, nele, nela, tal, direito
  (*siga a direito*) to A2; acordo, calma, volta and ida to A2 (*estar de acordo*, *tem calma*, *ida e volta*); filha,
  irmã, tia stay A1 (English Wiktionary has their own entries: teacher 1's "not a headword" premise was wrong); dólar
  to B2 (dubbing inflates it); `-` lines documenting the strong obscenities and slurs (caralho, foder, puta, cabrão,
  paneleiro), which take no frequency count anyway.
- **Removed:** obrigada (only a form of obrigado: the obrigado card and the course must teach *obrigada*); bolsa (the
  pt-PT handbag is *mala*; frequency decides the rest).
- **Blocking left: none.**

## Round 3 (2026-12-21): four "Brazilian" lines (builder's point)

The round-1 brief had listed "legal for fixe" among Brazilianisms, and four lines kept words out as Brazilian: legal,
garoto, garota, ruim. The pt-frequency review above had decided that legal, garoto and garota have pt-PT senses. The
adjudicator removed those three lines (they fall where frequency puts them; the dictionary labels their Brazilian
senses) and kept ruim `-` (in pt-PT it is marked, "wicked"; its subtitle frequency comes from the Brazilian "bad").
**Blocking left: none.**

**Result** (`levels-placements.tsv`): 1,976 lines: A1 505, A2 765, B2 10, `-` 696 (526 names, 46 old spellings, 42
English, 22 Brazilian, 19 abbreviations, 11 misspellings, 10 interjections, 8 subtitle-credit words, 7 strong
obscenities and slurs, and a few others).

## Builder fix (2026-12-22): forms, false lemmas and names in ≈ B1 (plan P5b.8)

Two reviewer sets and the course's skip list (PR #848, 241 ≈ B1 words) found the ≈ B1 frequency fill full of inflected
forms (é, estou, vamos, passa), rare verbs that took the count of common words (aquelar, quartar, humanar, soldar,
secretar, ratar, inteirar, bolar), feminine nouns (velha, clara), English names filed as nouns (jack, henry, paul,
nick), an obsolete form (far) and the letter *a*. The build now counts a form toward its real word
(`formentries.go`, `evidence.go`, ruling P5b.8), keeps a stoplisted name's lower-case form out, and passes rude words
over in the fill. Entries the counts cannot tell from real nouns (essa the catafalque, olha the stew, preciso the
adjective, quero, era, boa, chega …) are key lines in `stoplist.tsv`, marked as the builder's. On the local build of
develop's packs: ≈ A1 502, ≈ A2 762, ≈ B1 1,300, ≈ B2 2,000 (sizes unchanged); 149 ≈ B1 words changed; of the 241 skip
words, 137 left the level decks (104 stay: the genre words the round-2 teachers kept as real B1 vocabulary, the
contractions, garoto/garota, curtir, chance, and phrases such as chamo-me). Round 4 below read the changed rows
and a sample of the new ≈ B1.

Left for other items: `melhor`, `pior` and `vários` are no `pt-words` headword (melhor and pior are only forms of bom
and mau there, vários of vário), so their A1/A2 lines match nothing; *em frente*, *grelhado* and *calções* likewise.
The server's level import takes a form's first `pt-words` entry, which for *a* is the letter (P2's entry order).

## Round 4 (2026-12-22): ≈ B1 after the forms fix

Both teachers read the 149 words that left ≈ B1 and the 149 that entered, the builder's 37 stoplist lines, the 104
course skip-list words still in ≈ B1, a random sample of 150 unchanged ≈ B1 words, and three questions (rude words,
feminine nouns, melhor/pior/vários). The adjudicator ruled 135 rows: 123 APPLY, 9 REJECT, 3 FOLLOW-UP; six were
blocking (ama, mate, mora, fala, puto, irar), and all six are applied.

- **Kept out** (`-`, 33): forms and inflected contractions (feito, quantos, santa, gira, vário, daquelas, daqueles,
  dessas, desses, destas, destes, duma, noutra), clitic phrases (amo-te, chamo-me), rare or archaic verbs whose rank
  was a common word's count (finar, policiar, irar, minar, papar, sarar, danar, ripar), Brazilian-led cards (puto,
  garoto, garota, curtir, mate, mama, super), and áfrico, sós, surpreendido. puto stays out until its card leads
  with the pt-PT "kid".
- **To ≈ B2** (34): the genre words the course skips (vampiro, feitiço, dragão, nave, maldição, senador, federal,
  policial, meritíssimo …), chance, somente, quão, necessitar, mano (informal), sacana and imbecil (rude/informal),
  prostituta (society), solo and chama (nature).
- **Placed**: pais A2 (family; the card must lead with "parents"), grave and empregada B1; melhor and pior from A1 to
  A2 beside vários (comparing, quantities). giro stays A1.
- **Stoplist**: the builder's 37 lines confirmed (ás reason corrected: the count is misspelt *às*); added ama|noun,
  mate (every entry), mora|noun, chama|noun, fala (every entry: the Brazilian greeting's entry had taken the row, so
  fala|noun alone matched nothing), vazia|noun.
- **Rejected** (stay in ≈ B1): velhote, assassinato, coronel, major, sargento, tenente, dum, noutro, suar; cabra and
  maldito stay too (cabra leads with "goat").
- **Builder changes** (red first, `formentries_test.go`): an inflected contraction counts for its masculine singular
  (daquelas for daquele; da, na, pela, dela take no row of their own, as os); a hyphenated entry that pt-lemma's
  clitic rules read as a verb with clitic pronouns counts for the verb (amo-te, chamo-me, ajudá-lo, chamar-se); the
  personal infinitive's -es and -em forms (ires, irem; teres) count for their verb (irar's rank was ir's personal
  infinitive, not irá); `spellings.tsv` leads grave and graves to the adjective (the counts cannot tell it from
  gravar's subjunctive); a word whose card leads with a vulgar sense (puto, "(Brazil, vulgar) furious") is never
  filled.
- **Follow-ups (not this pack's)**: melhor, pior and vários have no pt-words entry (English Wiktionary files them as
  forms of bom, mau and vário, and portuguesepacks makes no entry of a form page), so their A2 lines match nothing
  until the dictionary gives them entries; preciso (lead with "necessary") and graças ("thanks", *graças a*) get B1
  lines once their senses lead so; risco should lead with "risk"; giro to B1 once the pt-PT adjective leads;
  empregada's card leads with "female equivalent of empregado"; escalar, branca and pais need their pt-PT sense first.

**Result** on the local build (develop's packs): ≈ A1 502, ≈ A2 763, ≈ B1 1,300, ≈ B2 2,000; 69 words left ≈ B1 and
69 entered (67 by frequency from the top of ≈ B2, grave and empregada by placement). **Round 5** (both teachers, the 69
entrants only) follows.

## Round 5 (2026-12-22): the round-4 entrants

Two teachers read the 69 words that entered ≈ B1 in round 4. Both agreed on every blocking row; the orchestrator,
acting as adjudicator, applied every change both proposed, and a change only one proposed when it moves a word to
≈ B2 or keeps out a word whose card misleads or is rude.

- **Kept out** (`-`, blocking, both teachers): adivinha (the count is adivinhar's "adivinha!", the card teaches the
  noun "riddle", as ama, mate and mora in round 4), tecido (the card leads with "woven", tecer's participle, not the
  noun "fabric; tissue"), travar (the card leads with a carpentry sense, "to join pieces of wood", not "to brake",
  "to wage"). Each may come back once its card leads with the everyday sense.
- **To ≈ B2** (film-inflated words and insults): desgraçado and besta (rude/informal: in speech both are insults),
  algemar, lorde, conde, curvar (both teachers); cerebral (teacher 2 only: medical-drama count, relational gloss).
- **Left, gloss notes for the cards (dictionary, P8)**: enfim should lead with the discourse marker "anyway, in
  short" (both); procedimento with "procedure" (both); cobertura with topping, coverage, insurance cover (teacher 2);
  empregada with *empregada de mesa*, *empregada (doméstica)*, employee (teacher 2; round 4's follow-up).

**Result** on the local build: ≈ A1 502, ≈ A2 763, ≈ B1 1,300, ≈ B2 2,000 (unchanged); the 10 words that left ≈ B1
were replaced by the next 10 by frequency from the top of ≈ B2: tranquilo, multidão, endereço, feia, decente,
tradição, camarada, despedido, viciado, valioso. They have not been read by the teachers.

## To check at pin time (round 4, owner check)

The real build's `REPORT-levels.md` lists the placements naming no `pt-words` word (feminine forms, multiword phrases
the dictionary lacks, contractions), those refused as Brazilian or pre-1990, the levels of each set, and the first 150
B1 and B2 words by frequency (the lemma ranking this review could not see). Before the pack is pinned, the teachers
read it: unmatched lines get their headword, and B1/B2 words that are noise or too hard get a line.

## Notes for other items (not this pack's)

- Sense notes for the cards (dictionary, P8; course, P15): bolsa (pouch; handbag is *mala*), gente (people; *a gente*
  for *nós* is colloquial), remédio (remedy; medicine is *medicamento*, *comprimido*), apelido (surname), fato (suit),
  camisola (jumper), propina (tuition fees), cara (face), constipação (a cold), rapariga (neutral "girl" in pt-PT); the
  plurals *pais* "parents" and *filhos* "children" on the pai and filho cards; *você* glossed with care (the polite
  default is *o senhor / a senhora*); *obrigada* on the obrigado card.
- Homographs share one card (P5a.5): colher (verb and noun), acordo (noun and form of acordar), volta.

# es-frequency and es-levels (Spanish plan S3, #207, #203)

The Spanish of Spain taught; built with `--language es` from FrequencyWords' `es_full.txt` (es/pin.json) and the
es-words/es-forms of a local build of `spanishpacks` on kaikki.org's extracts (2026-12-23). The teachers are agents
acting as native teachers of Spanish from Spain, not yet a person (humanReviewed: false).

## Builder pass (2026-12-23): what the first Top 500 showed

- *me* was Latin American in es-words (its one kept sense was the Latin American expletive; "accusative of yo" is a
  form sense): spanishpacks now looks at the form senses too before it calls a word Latin American.
- German Wiktionary's "Konjugierte Form" pages (*estás*, *estamos*) made entries of their own: dropped.
- *eso*, *ellos*, *ti*, *aquello*, *sobrina*, *enfermera*, *peor* were form pages only, so no entry: a pronoun's
  neuter, prepositional or plural form, a "female equivalent" and a comparative are now entries too.
- Apocopes (*muy*, *gran*, *buen*, *primer*, *algún*, *mi*, *tu*) took no count ("apocopic form of"): for Spanish they
  keep their count (lang.go `apocopesAreWords`).
- *sólo* ("superseded spelling of solo") counted for nothing: an es-words entry of variety `old` counts for its
  `spelling`.
- es/stoplist.tsv, first pass: the noun and interjection entries that take a verb's count (*son*, *he*, *hay*,
  *mira*, *pasa*, *toma*, *espera*, *dicho*, *ido*, *dije*...) and `list:mas` (subtitles' *más* without its accent).

## Round 1 (2026-12-23): placing A1 and A2

One teacher drafted A1 (518) and A2 (774) with sets and 232 kept-out lines from the 4,000 most frequent taught words
and the Portuguese placements as a model; the builder added the pronouns the dictionary lacked at draft time (*eso*,
*ellos*, *ti*, *aquello*, *peor* and five female nouns). A second teacher reviewed it: 68 additions (*cosa*, *verdad*,
*vida*, *problema*, *lugar*, *gran*/*buen*, *tener sueño*/*ganas*/*prisa*, *tapa*...), 31 moves (A2 to A1: *música*,
*película*, *perro*, *primero*, *precio*, *rubio*/*moreno*...; A2 out to B1+: *ello*, *ambos*, *sino*, *incluso*,
*existir*...), 22 removals and 17 keep-outs (Latin American words es-words does not mark: *auto*, *celular*, *jugo*,
*estacionar*, *empacar*, *vos*; forms: *segunda*, *perra*, *ama*, *tenia*). All applied: A1 559, A2 790, kept out 247.

Not es-words headwords, so not placed: *mis*, *tus*, *padres*, *vacaciones* (*vacación* placed), *ducharse*
(*duchar* placed); *regresar* is Latin American in English Wiktionary (`Latin-America, colloquial`), so it gets no
level although it is used in Spain.

## Round 2 (2026-12-23): the B1/B2 fill and the Top 500

A teacher read the whole automatic fill (B1 1,300, B2 2,000 words) and the Top 500 of the CI build on the round 1
placements: 236 keep-outs (feminine and plural forms such as *casada*, *esposas*; diminutives; participles whose
infinitive is the card; names; English words; film interjections; Latin American words es-words does not mark: *acá*,
*enojar*, *chequear*, *voltear*, *lastimar*, *billetera*, *refrigerador*), 21 moves (13 to A2: *acuerdo*, *razón*,
*favor*, *tele*, *bici*...; 8 to B2: *dólar*, *señoría*, *majestad*, *alteza* and the informal *mierda*, *culo*,
*cagar*, *teta*, as pt-levels does) and 23 stoplist lines (the strongest obscenities and slurs; *Sr.*, *Dr.*, *OK*,
*hey*, *oh*, *ah*, *eh*, *ése*, *éste*, *sus*, *auto*; and entries that take another word's count: *dado*, *lamento*,
*ruego*, *sospecho*, *largar*). *sentar* and *casar* stay: their own forms (*siéntate*, *casarse*) earn their place;
only their rank is raised by *siento* and *casa*. All applied: A1 559, A2 803, B2 8 by hand, 483 kept out.

Still to do: a person's look at the levels (humanReviewed: false).

# Level keys: the word a shared form means (2026-12-24)

pt-levels and es-levels name a word by its written form, and the server took the dictionary's first entry of that form,
which is sometimes a rare sense: *sumo* "highest" for the juice, *teste* "(obsolete) witness", *rádio* radium; in
Spanish *de*, *a*, *te*, *o* the letter names, *vale* "voucher" for "okay". `level-keys.tsv` (and `es/level-keys.tsv`)
name the entry the list means for such a form; the build writes it as the level entry's `key` and refuses a key that
is not a word of the words pack written as that form.

**Method**: every levelled form with more than one entry (910 Portuguese, 888 Spanish) was shown with each entry's
first meanings and the entry the server picked to an agent acting as a native-speaker teacher of European Portuguese,
and one for the Spanish of Spain, who named the right entry only where the pick would mislead or puzzle a learner:
78 Portuguese and 136 Spanish forms. Left alone on purpose: two everyday senses (*quarto*, *elétrico*; *tarde*,
*cuarto*), an adjective and noun with one meaning, and forms with no entry for the learner meaning (*tais*, *câmara*,
*termo*; *val*). The re-pointed entries got topic labels from a labeller agent (`scripts/topics/pt/batch-21.json`,
`es/batch-19.json`, review "suggested", not yet reviewed by teachers). Reviewed by agents, not yet by a person.

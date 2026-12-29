# Italian course: review notes

`course.json` (a start section "Sounds and spelling" of 8 units, ≈ A1 11 units, ≈ A2 16 units, ≈ B1 15 units, 42
reading texts) was written for qinqin by an AI model (Claude, by Anthropic) acting as a native teacher of Italian as a
foreign language, and **reviewed by two agents acting as native-speaker teachers of Italian (one from Bologna, strict
about standard Italian and the grammar explanations; one from Milan who lived in Germany, teaches English- and
German-speaking adults and checked the translations and the start-section notes) and an adjudicator, not yet by a
person** (round 1 below); the manifest's attribution and notice say so, and `humanReviewed` is false. The owner checks
the first units in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

Built as the Spanish course was (`plugins/data/es-course`, #207), from the Italian packs (`it-words`, `it-forms`,
`it-frequency`, `it-levels`, the `it-grammar` and `it-grammar-de` lessons) and the Italian topic labels
(`server/internal/topics/labels/it.json`):

1. **The start section.** A welcome note on standard Italian (from the Tuscan of Florence, spoken almost everywhere
   with regional accents beside dialects and regional languages; *anguria* in Milan, *cocomero* in Rome; 21 letters,
   j k w x y only in loan words; the written accent on a stressed last vowel, *città*, *caffè*, *perché*; the
   apostrophe, *l'acqua*, *un'amica*, *c'è*; every vowel said, double consonants held, *pala* / *palla*; open and
   closed e and o), the 9 `it-grammar` sounds lessons in five units (stress and the written accent; double consonants
   and the rolled r; c and g, ch and gh, h and qu; gli, gn, sc, s and z; linking, *raddoppiamento* and melody), first
   phrases (*ciao*, *buongiorno*, *buonasera*, *buonanotte*, *salve*; *tu*, *Lei* and *voi*, *Diamoci del tu!*; *mi
   chiamo*, *Piacere!*; *per favore*, *grazie*, *prego*, *scusa* / *scusi*, *permesso*, *mi dispiace*; *un caffè* is an
   espresso) and numbers 0–20 (*un / uno / una / un'*, *sette*, *otto*, the z of *zero*, *diciassette*), each note with
   its checks, in English and German.
2. **The level sections.** Their units' themes (topic ids) and the placement of every `it-grammar` lesson of the level,
   once each: ≈ A1 33 lessons in 11 units (from *essere* and the question words to the *passato prossimo* with
   *avere* and first *ne* and *ci*), ≈ A2 30 lessons in 16 units (the *passato prossimo* with *essere*, *già* and
   *ancora*, object and combined pronouns, the *imperfetto* against the *passato prossimo*, comparatives, the
   conditional, the future, the imperatives with *tu*, *voi* and *Lei*, impersonal *si*, relative *che* and *cui*),
   ≈ B1 28 lessons in 15 units (the present subjunctive in its uses, the conjunctions that take it, real and
   hypothetical *se*-clauses, the *futuro anteriore*, the *passato remoto* and *trapassato prossimo*, the imperfect
   subjunctive and *come se*, the *condizionale passato*, reported speech, the passive and *si passivante*, *fare* +
   infinitive, suffixes, connectors).
3. **One reading text per unit in ≈ A1–B1**, set in Italy (Roma, Firenze, Bologna, Milano, Napoli, Torino, Venezia,
   Verona, Palermo, Perugia, Puglia, Sardegna, the Dolomites, Toscana, Liguria; in b1-stories a Sicilian grandfather
   who emigrated to Germany), each in its unit's grammar and themes, with English and German translations: ≈ A1 29–75
   words, ≈ A2 69–94, ≈ B1 82–96. A false-friends note in a2-study (*camera*, *parenti*, *libreria*, *attualmente*,
   *fattoria*; for German speakers *caldo*, *bravo*, *firma*, *ginnasio*, and *Gymnasium* is *liceo*).
4. **The skip list** (7 forms in the draft, 27 after the real fill and the review; below).
5. **The real fill**, run after each change until every text met the limit (below).

## The skip list

≈ B1 of `it-levels` is, like `es-levels`, partly the next most frequent words of the OpenSubtitles list, so the
Spanish rationale applies; the draft kept the list minimal and the real fill decided the rest. The fill leaves out 27
forms:

- offensive or vulgar words (*incazzare*, *negro*, *prostituta*, *sbirro*, *stuprare*, *troia*, *violentare*);
- names and subtitle noise of the corpus: *alice*, *carter*, *martin*, *carolino*, *marco*, *el* and *red* (a Spanish
  article and an English word), *ione* (a tokenising artefact), *sottotitolare* and *sottotitolo* (subtitle credits),
  *starare* (a broken form);
- verb forms listed as their own word: *averla*, *farla*, *stammi* (verb + clitic), *cerco* (a form of *cercare*);
- forms whose dictionary entry is another word, added in the review: *roma* ("a type of rice"), *fiori* ("clubs", the
  card suit), *bianca* ("cue ball"), *bisogna* (the noun "matter") and *una* (the noun "one o'clock", with no English
  meaning). A learner would have got them as cards for *Roma*, *fiori*, *bianca*, *bisogna* and the article *una*.

Left in on purpose: the real pronominal verbs and idioms (*esserci*, *metterci*, *farci*, *provarci*, *andarsene*,
*piantarla*, *farcela*), the loan words (*team*, *killer*, *coach*, *file*), and the crime, war and fantasy words of the
corpus that are still real B1 words. The reviewers may move words either way.

## The real fill

The fill ran on a scratch database seeded from `plugins/data` and the Italian release packs of 2026-12-25 (`it-words`,
`it-forms`, `it-frequency`, `it-levels`, `enwiktionary-it-en`, `dewiktionary-it-de`, the Tatoeba sentence packs), with
the Italian topic labels, and `server/internal/courses/realdata_test.go` (`QINQIN_COURSE_DB=<db> go test
./internal/courses/ -run 'TestBundledCoursesRealFill/it-course'`).

Before the rewrite 17 texts had more than four new words (up to 21): most A1 texts needed words the fill only places
late in A1 (*fare*, *prendere*, *lavorare*, *dormire* in a1-day; *sempre*, *oggi*, *domani* in a1-time; the food words
in a1-bar; *una*, *due*, *poco* in a1-numbers). Those 17 texts were rewritten round the fill (body and both
translations; a1-hello is now a short dialogue of 29 words, a1-bar orders at a bar instead of a night in Naples, b1-plans
opens a country hotel), and a1-hello's topics became `greetings` alone, so the unit gets *come*, *ti* and the other
most frequent words (*come ti chiami* is known) and the people words move to a1-who. Grammar placements did not change.

After the review (round 1): 2635 candidates, all placed (1852 by topic), none unplaced, every grammar point installed,
**every text within four new words**; most new words are names (*Giulia*, *Torino*, *Bologna*, *Roma*) or the word the
text is about (*cassata*, *portici*, *sciopero*, *Colosseo*, *elettricista*).

| Section | Units | Words placed | Words a unit | Texts: new words (0 / 1 / 2 / 3 / 4) |
| --- | --- | --- | --- | --- |
| ≈ A1 | 11 | 558 | 50–51 | 1 / 3 / 3 / 2 / 2 |
| ≈ A2 | 16 | 803 | 50–51 | 1 / 1 / 8 / 4 / 2 |
| ≈ B1 | 15 | 1274 | 84–85 | 0 / 1 / 1 / 7 / 6 |

`bundled_test.go` checks the pack without a database: every `it-grammar` lesson of a level once in its section, a text
with English and German in every unit of ≈ A1–B1 and none in the start, every title, note, example and check in both
languages.

## Review

The review packet (every unit with its themes, grammar lessons, filled words, its text in Italian, English and German,
and the fill result) was written for the reviewers beside the worktree, not in git; the teachers' findings and the
adjudication are kept with the project's files (`italian/course/`).

### Round 1 (2026-12-25)

Two agents acting as native-speaker teachers of Italian reviewed the packet: teacher 1 (Bologna, strict about standard
Italian and the grammar explanations) with 23 findings, teacher 2 (Milan, lived in Germany, teaches English and German
speakers; the translations and the start-section notes) with 28; the two lists overlap on 3 points (*parenti*, *Noi
vogliamo*, the a2-plans phrasing). An agent acting as the adjudicator ruled where they differed: 42 accepted, 2 accepted
in another form, 7 rejected. Applied:

- **Italian.** *ci sono un letto e due armadi* (a1-home: *c'è* / *ci sono* bring in something new, the unit's own
  lesson); *Per noi due panini…* for the blunt *Noi vogliamo* to a waiter (a1-bar; the modals stay in *voglio*, *non
  puoi bere*, *possiamo avere*); *dalle sette alle undici* (four o'clock is *pomeriggio*, a1-time); *abbiamo visitato
  la città* (a *gita* is out of town; the adjudicator chose *visitare* over teacher 1's *un giro*, whose first meaning
  is "turn, rotation"); *molte chiese e molti palazzi* and *a maggio* (a2-lately: the narrator came six months ago, in
  September); *come Le sta?* for a garment (a2-clothes); *i paesi di montagna* (a2-plans); a time line that holds in
  a2-free-time (*Ho appena finito di lavorare e adesso vado a un concerto…*); *ne vale la pena* (b1-advice); *un
  prestito*, not *un credito*, and *Benché non sia facile* (b1-plans); *fermo mezz'ora* and *Ha ragione: infatti la
  vedo già sul binario!* (b1-waiting); *alberi da frutto* (b1-if-only); *furono usate* in a historical account
  (b1-art); *solo con suo fratello* (b1-services).
- **Start section.** "Almost everyone" in Italy speaks standard Italian; the written accent stands on a *stressed* last
  vowel (*casa* has none), in the note and the check; *Permesso?* also as you step into someone's home; the German
  tu/Lei note („zwei Arten, eine einzelne Person anzusprechen“), *Diamoci del tu!* as „Wollen wir uns duzen?“ / "Let's
  use tu.", *prego* „ein vielseitiges kleines Wort“; the z of *zero* is „nicht wie das deutsche z /ts/ in „Zeit““.
  Teacher 1 checked the grammar in the notes (the seven vowels, the numbers, *tu* / *Lei* / *voi* and *Loro*) and
  teacher 2 the rest of the start notes: right, and in agreement with the `it-grammar` lessons.
- **False friends (a2-study).** *parenti* are relatives, "not parents" (not "not just parents"); *ginnasio* says what it
  is (the first years of a classical *liceo*), and a German *Gymnasium* is a *liceo*.
- **English and German.** "what are you having?", "by metro" (Turin has a metro), *ne ho preso tanto* "I bought loads"
  („jede Menge gekauft“), „Zum Frühstück nehme ich einen Kaffee und ein Hörnchen“, „aufgebrochen“, „Stelle“, „zur Oma
  nach Neapel“, "Certainly, this way", „Dann würde ich die Carbonara nehmen“, "your temperature" throughout a2-health,
  „Eintrittsgeld“, „ist es leicht, zu Fuß zu gehen“, „als ich zur Haltestelle rannte“, „ausnahmsweise pünktlich“, „von
  zu Hause aus arbeiten könne“, „soll mir bitte schreiben!“, „mehr Radwege entstanden“; *Porto la quaranta* stays, and
  the translations say "I'm an Italian size forty" / „Ich habe italienische Größe 40“ (the adjudicator's form).
- **Skip list.** *roma*, *fiori*, *bianca*, *bisogna* and *una* left out (27 forms); this overrides the fill notes,
  which had kept *roma*: the city is better counted as a name than taught through a card that says "a type of rice".
  Cost: *Roma* is new in b1-mishaps, b1-art and b1-society, and the B1 fill reshuffled a few words (*soluzione*,
  *accorto*, *trasloco*), all within four.

Rejected: *Questa è la cucina* for a1-home's *Qui c'è la cucina* (natural in a flat tour); *Ci porta…?* for *Ci
porterebbe…?* (a polite order is normal in a trattoria and it is the unit's `a2-conditional`); *cassata* only at Easter
(Palermo makes it for Christmas too); *revocato* for the strike (*annullato* is common in the news, *revocare* beyond
≈ B1); „hundemüde“ for *ho sonno* (sleepy, not tired); "café" for *bar* (the course teaches the Italian bar); "used to
go" for the *imperfetto* in a2-childhood.

The fill ran again on the same scratch database: every text still has at most four new words (table above).

### First meanings

For words of the texts and notes whose first sense in `enwiktionary-it-en` or `dewiktionary-it-de` misleads a learner
of these texts (*stare*, *allora*, *fra* in time, *soggiorno* "living room", *carta* the bank card, *economico*
"cheap", *servire* in *mi serve*, *ragione* in *avere ragione*, *professore* „Lehrer“, *pena* in *ne vale la pena*,
*raccomandare* in *mi raccomando*, *darsi* in *può darsi* …), the review named 62 meanings to put first. 60 of them are
fixed in `server/tools/romancepacks/gloss-overrides-it.tsv`: 55 lines marked "course review" (English *presto* leads
with "soon; early", in the German order, since the course uses both), 4 shared with the theme
decks' review (*bagno*, *pranzo*, *stazione*, *ordinare*) and German *presto*, which the A1–B1 review already leads with
„bald“; English *sentire* and *torta* already had a line from the Starter set. The Italian packs pinned on release
data-2026-12-25.2 apply them.

## Follow-ups (outside this pack)

- **Homographs the reading lands on** (not fixable by reordering meanings; an engine or form-index matter, as in the
  Spanish follow-ups): *terzo piano* reaches `piano|adverb` "slowly", *Secondo me* reaches `secondo|adjective`
  "second", *le sia successo* reaches `successo|noun` "success"; also *solo un panino* (`solo|adjective` "alone") and
  *abito a Milano* (`abito|noun` "garment"). Open.
- **Gaps in `it-forms`**: *tutta*, *tutte*, *bel*, *buon*, *quel*, *ed*, *ad* and *conosciuti* lead to no word, so the
  texts count them new or were written round them; pronoun-joined forms (*Glielo*, *Prendila*, *digli*, *portarne*)
  are new words where they are the lesson's point. A form-index fix in `server/tools/romancepacks`.
- **The fill** (not changed here, as it changes every course): the same follow-up as the Spanish and Portuguese courses
  (keep a unit's grammar headwords and closed sets in the unit that teaches them).
- **Further review**: no separate pass by agents acting as native German editors was run (teacher 2 checked the
  German); one is still worth doing, and a person has not reviewed the course (`humanReviewed` false).

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of standard Italian, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/it-course.md` in the project files).

0 blocking, 3 minor fixed in the start notes: Italian has 21 letters *of its own*; *Mi dispiace* also for everyday regret (*Mi dispiace, non lo so*); German „sich spät in der Nacht verabschiedet“.

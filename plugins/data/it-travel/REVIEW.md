# Italian for travellers: review notes

`course.json` (a specialised course of 12 units in 3 sections: getting there, out and about, when things go wrong)
was written for qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the
manifest's attribution and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0
(`LICENSE`).

## How it was made

1. **Draft (the writer, December 2026).** Sections, units, notes, build items, checks and one dialogue per unit, for
   learners at about A1–A2, with explanations in English and German and local tips for Italy (a line on Ticino). Lei
   to strangers and staff, voi to couples and groups. Each unit lists its own words (`words`), looked up in the
   Italian dictionary on the server; twelve `it-grammar` lessons are reused, one per unit (c'è / ci sono, telling
   the time, the Lei imperative, modal verbs, the conditional, demonstratives, impersonal si, piacere, indirect
   object pronouns, the passato prossimo with avere and with essere, negation).
2. **Two teachers, independently**, with the whole course and the gloss output:
   - `it-teacher-1`: a native Italian teacher from Bologna with 15 years of teaching Italian to English-speaking
     adults; strict on natural spoken Italian and on what a British or American traveller needs.
   - `it-teacher-2`: a bilingual Italian and German teacher from Bolzano who teaches Italian to German speakers in
     Munich; strict on the German translations and on regional usage.
   They raised 80 items (9 must-fix) and two lists of larger gaps.
3. **Adjudicator** (an agent), who decided every item: 79 applied, 16 of them in another form than proposed; 1
   rejected. Facts a teacher marked as unsure or recently changed were checked on the web first; where the current
   state could not be confirmed, the tip was written so that it stays true.

## What the review changed

- **Contradictions and mistranslations.** The trattoria couple no longer ask to pay by card and then hand over
  cash (Max: Paghiamo in contanti, va bene?). The museum clerk says Basta un documento della ragazza (Le serve meant
  "you need", not "she needs"). The taxi order "in via Manzoni dodici" is the pick-up address, not the destination,
  in both translations. The tax-free example says fuori dall'Unione europea, not dall'Europa. The false claim that
  street numbers restart in each section is replaced by the real traps: red numbers for shops in Florence and Genoa,
  numbering by sestiere in Venice; the German now has the sentence too.
- **Facts, checked on the web (December 2026).** Trenitalia delay rules: the rimborso (refund when you don't
  travel) is told apart from the indennizzo (25 % from 60 minutes, 50 % from 120, claimed with a form; on regional
  trains only for fares of at least €16 / €8), plus the 25 % bonus for 30–59 minutes on a Freccia; the dialogue
  uses indennizzo and the online form instead of a reclamo. The out-of-hours doctor is on 116117 in many regions.
  Key boxes for holiday flats are banned in Florence's centre (since February 2025) and in Milan (from 2026). The
  coperto: Lazio (Rome) banned it by a regional law in 2006; whether the 2019 Lazio commerce code kept the ban could
  not be confirmed, so the tip states the 2006 law and that bills there may show pane or servizio instead. The UK
  GHIC is accepted for state care in Italy. Already right and confirmed: the strike guarantee bands, the POS
  obligation, tax-free from €70, self-validating digital regional tickets.
- **Travellers from outside the EU.** The tips no longer assume an EU reader: EES applies to every non-EU passport
  (UK and US included; Swiss, Norwegians, Icelanders and Liechtensteiners excepted); tax-free is open to UK, Swiss
  and US residents but not to EU ones; UK, Swiss and US phone contracts may charge roaming; Italian sockets are type
  L, British and US plugs need an adapter; UK travellers use the GHIC, Swiss and Norwegians the EHIC, others need
  insurance; Italian 42 is a UK 10, US 6, German 36; the small-talk note gives inglese, scozzese, gallese,
  irlandese, americano.
- **More precise facts.** A doppia is a room for two, often with a double bed (two beds: letti separati); the
  tassa di soggiorno is charged by many towns and nearly all big cities and resorts (Südtirol: Ortstaxe); Trenord runs
  Lombardy's regional trains; the pronto soccorso gives a colour or a number code depending on the region; the
  allergen information must be available in writing; a metro station is a stazione or fermata della metro; the
  return ticket costs ventitré euro; "Nulla da dichiarare" beside Niente.
- **More natural Italian.** Buonasera e benvenuti! and Volete cambiare camera? (to a couple), una camera che dà sul
  cortile; il talloncino del bagaglio; Quant'è? for a total (and Quanto Le devo? in the note); la caserma dei
  carabinieri (commissariato / questura named); il cellulare è quasi scarico and Ho il telefono scarico; a business
  answers "Hotel Bellavista, buonasera" without Pronto; La sento male; c'è poco campo in treno; si sieda dove trova
  posto; Me lo segno!; buone vacanze; La chiamiamo (capital La); al consolato tedesco: il più vicino è a Milano;
  attraversi il ponte now appears in the first directions too; gentili rather than simpatico for kindness to
  visitors; Piove is a verb, not a noun; Sono arrivato tardi (a woman: arrivata). New lines: Sono allergico alla
  frutta a guscio; una caraffa d'acqua del rubinetto; Pago con il bancomat; Parla inglese?; denuncia di furto /
  di smarrimento; brioche in the north; set-phrase notes for the early essere past and for credo che ci sia; the
  essere past and c'era in the lost-things note; farmaco beside medicina.
- **English and German.** "Just the two of you?", "House wine", "Yes, go ahead."; German polite requests instead of
  imperatives with a question mark (Können Sie mir bitte … geben?, Kann ich bitte Ihre Ausweise sehen?, Darf ich
  bitte Ihre Fahrkarte sehen?); einen Ausweis (not ihn), einen scontrino … gibst ihn, die Wanne, ungültig / schwarz
  fahren, the 24-hour line, Reiseversicherung, vieler deutscher Krankenkassenkarten, fragen nach (not verlangen),
  sind es gewohnt, Die Märkte hier, Ach, Moment for Anzi, Das nächste ist in Mailand.
- **Word cards.** Added noce, frutta a guscio, brioche, singolo, doppio, scarpa, commesso, guardaroba, cognome,
  farmaco, indennizzo, guasto, scarico, inglese (14); none dropped. 228 words, all in the dictionary, each used in
  its unit. The real fill was run with `QINQIN_COURSE_GLOSSES=1` and every gloss line was read; where the card would
  show another sense, the word now carries the meaning its unit shows: primo (first course, not "starter"), contorno
  (side dish), asciugamano (towel, not hand towel), simpatico (likeable, not "popular, cute"), imbarco (boarding),
  zaino (rucksack), convalidare (to validate a ticket), regionale (also the regional train), ingresso (entrance;
  admission), riduzione (price reduction), paese (country; home village), bancomat (cash machine; debit card),
  guardaroba (cloakroom, not wardrobe), guasto (fault, not the obsolete "devastation"), scarico (flat battery),
  indennizzo, frutta a guscio (nuts, not "nuts in their shells").
- **Title.** The course title is "Italian for travellers (Italy)", matching the manifest name.
- **Not applied, and why.** One item: the guided-tour question stays "in inglese" in the English note and "in
  tedesco" in the German one, because each note gives its reader the sentence they will use. Where the teachers'
  fixes differed, one was chosen: teacher 1's dialogue fix for the trattoria, teacher 1's Italian for the museum
  line, talloncino (teacher 1) over tagliando, Gepäckschein kept (it is the wrong answer of an existing check), and
  the key-box tip names the bans without saying hosts must check guests in person, which I could not confirm as a national rule.

## Left for the owner

Larger additions both teachers asked for, which need new units or notes (my recommendation in brackets):

- Driving: ZTL camera zones, car hire, fuel (self / servito, fai da te), motorway tolls (casello, Telepass lanes).
  [Yes, as its own unit if the course grows; at least one page on the ZTL, the fine rental drivers most often get.]
- Shop and opening hours: the lunch break against orario continuato, Sunday, Monday-morning and August closures
  (chiuso per ferie). [Yes, one page in tr-shopping.]
- Bars and toilets: the toilet is for customers (Posso usare il bagno? after a coffee); the aperitivo. [Yes, one
  page in tr-cafe; the aperitivo may belong in the culture course.]
- Drinking water: public fountains (nasoni in Rome, acqua potabile / non potabile). [Yes, a line in tr-sights.]
- The beach: stabilimento / lido with ombrellone and lettino against the spiaggia libera. [Yes, one note.]
- Ferries, lakes and Venice's vaporetto (traghetto, aliscafo), Italo's stations and app. [Yes, a page in
  tr-tickets.]
- Numbers and dates on tickets and bills (11,50 €; 03/04 = 3 April; il 3 agosto for a booking). [Yes, short; it
  prevents real booking mistakes.]
- Menu food words (carne, pesce, verdure, vegetariano, vegano, piccante). [Yes, a second tr-cafe note.]
- Scams and fake helpers: unofficial taxis, the friendship-bracelet trick. [Yes, a line in tr-lost.]
- The codice fiscale, asked for an Italian SIM or some bookings. [A line in tr-phone.]
- Car or bike sharing and e-scooters; Swiss francs in Ticino. [Lower priority.]

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of standard Italian, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and the facts. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/it-travel.md` in the project files).

2 blocking fixed: the check-in check asking for a double bed also accepted *doppia* (the note says a doppia often has one); a build item had a second correct order (*Sono qui in vacanza* / *Sono in vacanza qui*), now without *qui*. 3 minor fixed: clothing sizes are women's sizes, German emergency note, Lisa arriving after midnight says *a più tardi*. EES in force and ETIAS still without a start date (checked).

# English for travellers: review notes

`course.json` (a specialised course of 12 units in 3 sections: getting there, out and about, when things go wrong)
was written for qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the
manifest's attribution and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0
(`LICENSE`).

## How it was made

1. **Draft (the writer, December 2026).** Sections, units, notes, build items, checks and one dialogue per unit, for
   learners at about A1–A2, in British English, with explanations in English, German and Croatian, the English
   lines translated into German and Croatian, and local tips for the United Kingdom. Each unit lists its own words
   (`words`), looked up in the English dictionary on the server; twelve `en-grammar-de` lessons are reused, one per
   unit (question words, the present simple for timetables, imperatives, there is / there are, like and would like,
   one / ones, can, present simple questions, should, the irregular past simple, will, polite requests), with
   `en-grammar-hr` for Croatian readers. Every listed word was checked against a real fill
   (`TestSpecialCoursesRealFill`).
2. **Two teachers, independently**, with the whole course:
   - `en-teacher-1`: a native British English EFL teacher from Manchester, fluent in German, who has taught English to
     German speakers for 15 years; strict on the English lines and the German.
   - `en-teacher-2`: a bilingual British–Croatian English teacher in Zagreb who grew up in London; strict on the
     English lines and on the Croatian (ijekavian) standard.
   They raised 88 items (16 must-fix) and two lists of larger gaps.
3. **Adjudicator** (`en-adjudicator`: the director of studies at an English language school in London, a native
   speaker who reads German and Croatian), who decided every item: all 88 applied, 16 of them in another form than
   proposed; none rejected. Facts a teacher marked as changeable were checked on the web first.

## What the review changed

- **Facts, checked on the web (December 2026).** Pharmacy First treats earache only in children (1–17), so the
  examples are now a sore throat, sinusitis and an infected insect bite (NHS England's table). The ETA (£20) is
  needed on Eurostar too, and by law even from Ireland into Northern Ireland, although nobody checks at that border
  (Home Office factsheet, February 2026); the ETA is not a visa. The single bus fare in England outside London is
  capped (£3 in 2026; a £2 cap was announced on 22 July 2026 for 2027), written with "check the current price".
  Prescriptions are free in Scotland, Wales and Northern Ireland; police are routinely unarmed in Great Britain, not
  in Northern Ireland. A zebra crossing now says drivers should stop and you wait until they have (the Highway Code
  obliges them once you are on it). The ETA price and enforcement date, the Edinburgh visitor levy, no tax-free
  shopping, 999/112/111/101, the tipping law and Delay Repay were confirmed by both teachers and left as they were.
- **English that was not English or misled.** "give directions using landmarks" (was "give the way"); Luka echoes
  "To the lights, OK." (was the calque "Until the lights"); off-peak starts after 9.30, so the clerk advises the
  9.35 (arriving 11.25); "the platform usually comes up about ten minutes before"; hand luggage is what you take
  into the cabin; "Does your family live in Split too?" (a do-question a traveller would ask); the returns-policy
  sentence; "an en-suite double room"; "Are there any nuts in the pie?"; the baggage receipt; the High Street as a
  street name; "How did it fit?", "Would you like your receipt?".
- **Safety and register.** The barman no longer says "no nuts" before checking ("I don't think so, but I'll check
  with the kitchen"); paracetamol is "every four to six hours" in the note as in the dialogue; "Can I get ...?" is
  heard but some British people find it American, "Could I have ...?" is the safe choice; Challenge 25 (carry ID if
  you look under 25); the service charge is optional; choose pounds, not euros, when a card machine asks; some shops
  in England are reluctant to take Scottish and Northern Irish notes; many police front desks have short hours, so
  thefts are reported on 101 or online.
- **British words a traveller needs.** "half seven" = 7.30 (not halb sieben / pola sedam) is explained in the train
  note, with a check, before the hotel and phone dialogues use it; "the loo" (US restroom); Wi-Fi, since nobody says
  WLAN; touch in / touch out named in the English too; a British purse is a wallet, usually a woman's.
- **Checks with two right answers.** "at the chemist" is everyday British English, so the wrong answer is now "at the
  chemistry"; "Ask for it to be removed" is allowed for a service charge, so it became "Leave another 12.5 % in
  cash"; the timetable check asks which sentence is correct.
- **German.** Einen kleinen Cider; Ach, doch eine Frage: Was kostet dieser Pullover?; Sale / Schlussverkauf instead of
  Ausverkauf; drei Meilen von hier entfernt; touching in at the station gates, not "beim Ein- und Aussteigen"; Bitte
  achten Sie auf den Spalt; Auf den Namen Horvat; gegen eine Nummer größer umtauschen; Und, passt er?; Ja, wirklich!
  for "Yes, isn't it?"; das Portemonnaie instead of the southern Geldbeutel.
- **Croatian.** Nalazi se nasuprot pošte (the clitic no longer splits the preposition); Tražiti od strojovođe
  gotovinu; Pravila svake trgovine navedena su u ...; soba s bračnim krevetom for a double room (dvokrevetna also
  covers twin); Mislim da nema, ali ...; Neki me čovjek očešao u prolazu; Nemam ništa za prijavu; bogoslužje (not misa)
  in Anglican cathedrals; Da, stvarno!; da će padati kiša; a nije mi ostalo puno podataka; košta (not stoji); u
  blizini; svaka četiri do šest sati; Off-peak / Anytime karta.
- **Word cards.** Added loo, turn, cross, kettle, dessert, jumper, surgery, ill, lozenge, theft, accident; dropped
  crossroads, receptionist, hobby and apology (listed but never used in their unit, or a near-duplicate). Words that
  were listed but unused now have a line: terminal, visa, check-in, return ticket, bus stop, check in, cuppa,
  allergy, palace, closed, drizzle, weekend, noisy, cancellation. "GP" is not a dictionary entry for the doctor (the
  dictionary's GP is "general purpose"), so general practitioner stays listed with the meaning "people say GP".
  235 words, all found in the dictionary; every listed word is used in its unit.
- **Word cards show the meant meaning.** The real fill was run with `QINQIN_COURSE_GLOSSES=1` and every gloss line
  was read. Where the first gloss was another sense, the word now carries a meaning: floor (storey, not the surface
  of a room), check out (the guest leaving, not staff recording it), password (Wi-Fi, not the sentry's word), data
  (mobile data), delay (a late train, not procrastination), corner (where streets meet), turning (a side road),
  guided tour (a visit with a guide, not a package holiday), lovely (UK: very nice; also thanks), vegetarian (the
  adjective entry), and the new words above. The remaining glosses match the scenes.

## Not applied, and why

Nothing was rejected. Where the teachers' fixes differed, one was chosen: "To the lights, OK." (teacher 2) over "Up
to the lights"; Split (teacher 2) over Hamburg for the family question, because the example before it is "I'm from
Croatia, from Split"; teacher 1's timetable prompt; teacher 2's returns-policy wording; the loo in the airport note
(teacher 2), where the toilets example already is, rather than the café. Three unused words were dropped instead of
being given a line (crossroads, receptionist, hobby), which the teachers allowed.

## Left for the owner

Larger additions the teachers asked for, which need new units or notes (my recommendation in brackets):

- Railcards (16–25, Two Together, Family & Friends: a third off, buyable by visitors), split tickets and booking-app
  fees. [Yes: one page in tr-tickets, prices written as "check the current price".]
- Contactless pay-as-you-go outside London (Manchester, Birmingham trams and buses). [Yes, a line beside the bus cap.]
- Pub life: last orders and closing time, ordering by app at the table. [Yes, a page in tr-cafe.]
- Public toilets (the gents / the ladies, 20p–50p or contactless at some stations). [Yes, one page in tr-sights or
  tr-airport; the loo is now taught.]
- Tipping beyond restaurants: black cabs (round up, about 10 %), app minicabs, hairdressers. [Yes, a line in tr-cafe
  or tr-phone.]
- Northern Ireland specifics (pounds not euros, its own notes, no full 111 service) and Wales (bilingual signs).
  [Yes, one page; the culture course can carry more.]
- Driving: petrol, motorway, services, car park, pay-and-display, give way, the London congestion charge, ULEZ and
  Clean Air Zones. [Later, as its own unit if the course grows; it does not fit the 12-unit shape.]
- Accessibility and help: step-free access, priority seats, help with luggage on stairs. [Yes, a page in tr-tickets.]
- Hotel extras: left luggage until check-out, card deposits and pre-authorisation; station left-luggage offices.
  [Yes, a page in tr-hotel.]
- Weather and clothing (layers, "it's pouring", sunscreen) and short winter days in Scotland. [Yes, a line in
  tr-smalltalk.]
- Queueing for buses and boarding, "Please have your ticket ready". [Lower priority; queueing is already in
  tr-airport.]

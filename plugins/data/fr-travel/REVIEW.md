# French for travellers: review notes

`course.json` (a specialised course of 12 units in 3 sections: getting there, out and about, when things go wrong)
was written for qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the
manifest's attribution and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0
(`LICENSE`).

The French phrasebook is a separate pack (`plugins/data/fr-phrasebook/`) with its own review; this review did not
touch it.

## How it was made

1. **Draft (the writer, December 2026).** Sections, units, notes, build items, checks and one dialogue per unit, for
   learners at about A1–A2, with explanations in English and German and local tips for metropolitan France (a few
   labelled lines on Belgium, Switzerland and Quebec). Each unit lists its own words (`words`), looked up in the
   French dictionary on the server; twelve `fr-grammar` lessons are reused, one per unit (il y a, telling the time,
   the imperative, negation, the polite conditional, demonstratives, modal verbs, likes, avoir, the passé composé
   with avoir, question words, more negatives).
2. **Two teachers, independently**, with the whole course:
   - `fr-teacher-1`: a native French teacher from Lyon who has taught English-speaking adults for 15 years and
     travels around France often; strict on facts and on what the English-reading learner needs.
   - `fr-teacher-2`: a bilingual French–German teacher in Strasbourg who teaches French to German speakers; strict on
     the German, on the checks and on the word lists.
   They raised 66 items (10 must-fix, several of them the same) and two lists of larger gaps.
3. **Adjudicator** (`fr-adjudicator`, an agent), who decided every item: 65 applied, 9 of them in another form than
   proposed; 1 rejected. Facts a teacher marked as wrong or changeable were checked on the web first (December 2026).

## What the review changed

- **Facts, checked on the web.**
  - 112: free and works from any mobile with a SIM card, even with no credit, from a locked phone or through
    another network; in France a phone with no SIM at all cannot call it (blocked since 2004). The health note no
    longer says "from any phone".
  - Tax-free (la détaxe): more than 100 € in the same shop **on the same day** (not "within three days"), only for
    residents outside the EU (the UK, the US, Canada…), passport shown, PABLO kiosk before check-in (douane.gouv.fr).
  - Paris house numbers: odd on the left, even on the right as the numbers go up; from the river end on streets
    running away from the Seine, upstream (east) first on streets along it.
  - Paris contactless: on buses a bank-card tap buys one trip, dearer than a Navigo Easy ticket and with no change
    included; the métro starts in 2027, line by line (Île-de-France Mobilités).
  - SNCF delay compensation (G30): 25 % from 30 minutes, 50 % from 2 hours, 75 % from 3 hours, claimed within 90 days.
  - Louvre: from 14 January 2026 visitors from outside the EU, Iceland, Liechtenstein and Norway pay more; free entry
    under 26 is for EU citizens and residents. Only the principle is written, no price.
  - Receipts are printed only on request since August 2023 (Vous voulez le ticket?).
  - The EU Entry/Exit System (fingerprints and photo at the first entry from outside the EU) is now mentioned.
  - Hospitals: "in some areas, especially at night", they ask you to call 15 first (regulated access is regional,
    so not "many").
  - Airport security: liquids and laptop go in the tray "unless the staff tell you they can stay in the bag"; only
    about ten new scanners serve some lanes at CDG and Orly, so no airport is named.
- **Safety.** The allergy line now teaches fruits à coque (tree nuts, the allergen-label word) and arachides
  (peanuts) instead of noix, which a waiter hears as walnuts: note, build sentence, dialogue, a new example.
- **The English-reading traveller.** UK SIMs are outside EU roaming; the GHIC beside the European health card;
  travel insurance from outside Europe; a guided tour en anglais; aux États-Unis / des États-Unis with the English-
  speaking countries in the country rule; the bank-card note no longer assumes a German bank.
- **French.** un ticket (de métro) / titre de transport in town, billet on trains (build: Il faut valider son
  ticket.); voie 3 instead of a lettered track; On peut arriver à partir de quelle heure?; Nous voudrions faire une
  visite guidée; Je n'ai presque plus de batterie; J'ai surtout besoin de données, pour le GPS…; Je prends votre
  plainte; S'il est retrouvé, il sera déposé aux objets trouvés. On vous appellera; Fribourg-en-Brisgau; the lost ID
  card is replaced at home (the passport gets Felix home), not at a consulate. New notes lines: faire opposition (J'ai
  fait opposition sur ma carte), en raison d'un mouvement social, un SMS / un texto, la clim, un grand crème, Quelle
  cuisson? and how rare French meat is, the partitive after pas (pas d'eau), un mal de tête as a noun, Quel est votre
  métier?, Ça vous plaît?, la carte de fidélité. Tipping now reads "a few euros, or 5–10 % for very good service".
- **Checks.** The SAMU check offers 3237 instead of 18 (the pompiers also come to medical emergencies, so 18 was not
  wrong); the polite-order check has s'il vous plaît in every answer; J'ai la tête mal replaces J'ai mal de tête (close
  to the correct J'ai un mal de tête); "Only for calls, not for data" replaces "Only on Sundays".
- **German and English.** Es wird … serviert; Und das Essen, schmeckt es Ihnen?; Mit pouvoir und vouloir plus
  Infinitiv stellst du …; Mein Flug fällt aus; die Reinigungskraft; die Touristeninformation (not
  Fremdenverkehrsamt); am arrêt, der bagage à main, durch den Zoll (douane); "an SMS"; "It's been hurting here for
  three days"; porter plainte = "report a crime" (not only a theft).
- **Word cards.** Added ticket, en face, clim, poubelle, fruit à coque, arachide, espèce (cash, en espèces), solde (the
  sales), vestiaire, plaire, vacance (les vacances), opposition, texto, mouvement social, supprimer, complet, hors
  service; problème moved from tr-problems (unused there) to tr-hotel. Words a teacher found unused in their unit are
  now used there: pluie, pays, métier, exposition, fermé, prix, carte bancaire, mal de tête, mal de gorge, annulation,
  urgence. 242 words, all found in the dictionary.
- **Not applied, and why.** Geldbeutel stays (teacher 2 marked it optional; it is understood everywhere). Where the
  teachers' fixes differed, one was chosen: noix replaced (teacher 1) rather than explained beside it, with teacher 2's
  example added; teacher 2's lost-property line over teacher 1's; teacher 1's 112 sentence with teacher 2's locked
  phone; vacances is listed by its dictionary entry vacance with the meaning "holidays (les vacances)".

## Word cards: meanings checked

The real fill was run with `QINQIN_COURSE_GLOSSES=1` and every one of the 242 gloss lines was read. Where the first
gloss was not the meaning the unit means, the word now carries a course meaning (English and German): médicament
(not "prescription"), appeler (to phone), wifi (not "alternative spelling"), pays (country), habiter (to live in a
place), aller-retour / aller simple (return / single ticket), continuer, gendarmerie, allemand (also the language),
musée (a one-line gloss), and the new espèce (cash, not species), solde (sale, not balance), opposition, mouvement
social (industrial action, not a social movement), supprimer (cancelled, not deleted), complet (full), texto (the
noun), clim, fruit à coque, arachide, vestiaire, plaire, vacance. Dictionary keys pin solde, vestiaire, complet and
texto to the right entry.

## Left for the owner

Larger additions the teachers asked for, which need new units or notes (my recommendation in brackets):

- ETIAS for UK, US and Canadian visitors (not running yet; its start date has moved several times) and France's continued internal border
  checks. [Yes, one line in tr-airport once ETIAS has a fixed start date.]
- The tabac: stamps, SIM top-ups, some tickets and fines. [Yes, a page in tr-shopping.]
- Toilets: free sanisettes in Paris, café toilets "réservées aux clients". [Yes, one page in tr-sights or tr-airport.]
- Driving and car hire: péage, priorité à droite, Crit'Air stickers, petrol-station words and card-only pumps.
  [Later, as its own unit if the course grows; it does not fit the 12-unit shape.]
- Bikes, scooters and VTC (Vélib', Vélo'v, BlaBlaCar, Uber). [Yes, a short page in tr-tickets.]
- Paris passes: Navigo Semaine, Paris Visite, the Paris Museum Pass. [Yes, in tr-tickets / tr-sights, prices written
  as "check the current price".]
- SOS Médecins (3624) and Doctolib. [Yes, one paragraph in tr-health; check the number when written.]
- Closures: Sundays, jours fériés, August, the restaurant's fermeture hebdomadaire. [Yes, a page in tr-shopping.]
- Numbers 70–99 (soixante-dix, quatre-vingt-neuf) as a short drill. [Yes, in tr-shopping; the text uses 89.]
- Heat and water (canicule, eau non potable), la bise by region, bakery and market language (une tradition, bien
  cuite, c'est pour offrir?), strike plans published the evening before, the laverie for long stays. [Lower
  priority; la bise and the bakery belong in the culture course rather than here.]
- Four words have no IPA in the dictionary (service compris, comprimé, mal de gorge, wifi). [A dictionary gap, not a
  course fix.]

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of the French of France, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and the facts. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/fr-travel.md` in the project files).

1 blocking fixed: the delay note said trains are *supprimés* and then modelled *Le train … est annulé ?*. 9 minor fixed: two checks with a second plausible answer (*C'est près ?*, *Où est le mot de passe du wifi ?*), *ce n'est pas un problème* after *être*, a museum closed while its exhibition was open, French spacing before ? and !, English and German wording. SNCF G30 refunds and card payment on Paris transport checked again (December 2026).

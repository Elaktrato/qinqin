# French theme decks: review

**State: first draft (2026-12-26), review rounds 1 and 2 done (teacher agents, below); a second, strict reader of France French register still to do.** An AI model drafted the eight decks of
`server/tools/romancepacks/theme-decks-fr.json` from `fr-words` (the build pinned on 2026-12-25); every key was checked
against that build by `go run ./tools/romancepacks decks --language fr --words …` (no missing, regional or old word, no
other spelling).

## The review still to do

As `plugins/data/it-decks/REVIEW.md` did for Italian: two agents acting as native-speaker teachers of French (one
strict on the standard French of France and its register; one who teaches English- and German-speaking adults and reads
the English and German notes and the false friends), each reading every deck, then the fixes and a second round.

Points for the reviewers:

- Word choice and size: 541 deck words (numbers and time is the largest deck at 98, false friends for German speakers
  the smallest at 29); some words sit in two decks on purpose (entrée, car, essence, stage, agenda, gentil).
- The homographs the decks pick: `crêpe|noun|2` (pancake, not the fabric), `chef|noun|2` (boss, chef), `mine|noun|2`
  (expression), `bise|noun|2` (the kiss, not the wind).
- Register: mademoiselle (named as old-fashioned), copain/copine, apéritif, bisou.
- The first meanings the cards show: the lines added to `gloss-overrides-fr.tsv` on 2026-12-26 (assiette, à point,
  guichet, droite, essence, partir, librairie, formidable, gentil, divorcé, enceinte); the reviewers should read each
  deck word's first English and German meaning and add lines where the card would teach the wrong word.
- Notes: at most 600 bytes each (a format limit), so they name only the main traps.

## Round 1 (2026-12-26): a fresh teacher agent

One agent acting as a native teacher of French (France) for adult English- and German-speaking beginners read every
deck word with its key, homograph twins, gender and first two English and German meanings, and every note. The keys
were all right (the |2 picks crêpe, chef, mine, bise hold; cousin|noun|2 is the crane fly, salade|noun|2 the sallet,
police|noun|2 the policy and font), no deck holds a word twice, every word is common France French at its level.

### Deck fixes (theme-decks-fr.json): 4 words moved or removed, 1 added, 5 notes corrected

- **false-friends-de**: removed chef (German Chef is boss too: no trap; moved to the English deck, where chef is only
  the cook), mine|noun|2 (it is German Miene: a helper, not a trap) and portable (no German look-alike); added costume
  (a man's suit, German Kostüm). The note named stage, which is not in the deck, and left out promotion, régime,
  tablette and parfum, which are; it now names them (promotion Beförderung or special offer, régime diet, tablette bar
  of chocolate, costume man's suit, parfum also flavour) and drops hasard and spirituel (only partly false) for space.
- **false-friends-en**: added chef|noun|2 (boss, not only cook); note: collège is the school for ages 11–15, not
  "secondary school" (German "Mittelschule" was wrong too: a school type of some German states).
- **getting-around** note: "composter on older trains" was wrong (composter is the yellow machine on the platform for
  some paper train tickets; bus, tram and métro tickets are validated on boarding); German "eine péage" is einen
  péage (masculine).
- **food-cafe** German note: "die Jause" is Austrian; now „der Nachmittagsimbiss“. The steak words gained their German
  (blutig, medium, durch).

Sizes now: survival 72, numbers-time 98, family 62, food-cafe 88, address 49, getting-around 81, false-friends-en 63,
false-friends-de 27 (540 words).

### First meanings (gloss-overrides-fr.tsv): 179 lines (47 English, 132 German)

All apply to the pinned extracts (checked with packkit.ApplyGlossOverrides: none missed). The pinned packs do not
have them yet; the next French data build applies them.

- **The trap itself came first** (the false-friend deck would teach the wrong word): préservatif "preserver",
  assister "to assist", promotion „Promotion“ (doctorate), brave „brav“, droguerie "drugstore (medications)" (a
  droguerie sells none), essence „Essenz“, régime „Rektion“ (diet was missing), tablette and parfum (the bar of
  chocolate and the flavour were missing in German), menu „Speisekarte“ (the classic mistake: le menu is the set
  meal), formidable „furchterregend“.
- **Wrong German translations**: votre „dein“ (votre is never du), vous without Sie, cordialement „zutiefst“, midi
  „Süden“, aujourd'hui „heutzutage“, pourquoi ending in „woher“, bonne chance „Mazel tov“, partir „verschwinden …
  sterben“, monter „zusammenbauen“, âge „Leben“, interdit „sprachlos“, déjeuner „Diner“ first, bagage „Bagage“
  (pejorative in German), chef|noun|2 „Führer“, tarte „Torte“, gendre „Eidam“; stray labels and wrong-word senses
  removed (blesser „transitiv:“, rue's grammar note, bière „Sarg“ and police „Versicherungspolice“, which belong to the
  |2 twins).
- **Wrong or archaic English first**: il y a only "ago" (now there is, there are), bonjour "good day", plat "a flat
  area of ground", addition (arithmetic), goûter "nuncheon", glace "ice", bœuf "ox", croissant "crescent", baguette
  "stick", boulevard "bulwark", garer "to cover", devant "confronted with", tout droit "to the front", coin "wedge",
  collège "academy", tutoyer "to thou", je vous en prie / je t'en prie "I beg you", serrer "to tighten (a screw)",
  billet "a brief message", quai, correspondance, arrêt, saignant, parent ("relative" before mother or father);
  dating and editing notes cut (urgence, mois, minute), long region lists cut (déjeuner, petit déjeuner).
- **German definitions instead of words, or no German at all**: 48 deck words had no German meaning (d'accord,
  désolé, voilà, ça va, s'appeler, tard, date, couple, petit ami, aîné, cadet, orange, pâtes, ta, allez-y, santé,
  félicitations, composter, à côté, local, meeting …) and about 20 only a definition (vendredi without „Freitag“, deuxième,
  million, cousin, repas, serveur, gauche, droite, aller, descendre …); each now has a short German word first.

### Left for round 2

- entrée sits in three decks with "entry"/„Eintritt“ first; the starter is the third meaning. Left as is (entry is
  right for the survival deck); a reader may want the starter first for the false-friend card.
- Contrast words in the false-friend decks (bibliothèque, lycée, ordonnance, retraite) are not false friends
  themselves; kept because the notes point to them.
- Many German month and season meanings are still definitions ending in the word („erster Monat des Jahres …;
  Januar“); right, but a short override would read better.

## Round 2 (2026-12-26): a second teacher agent

One agent acting as a native teacher of French (France) for adult English- and German-speaking beginners read every
deck word again with its key, homograph twins and first three English and German meanings after
`gloss-overrides-fr.tsv` (checked with packkit.ApplyGlossOverrides: en 79, de 263 lines apply, none missed), and every
note. Keys, deck fit and the |2 picks hold (no deck word missing from fr-words, no wrong twin); no word was moved.
100 fixes: 99 meaning lines (13 English, 86 German) and the German-speakers' false-friend note.

### The three open points, settled

- **entrée**: the card now reads "entrance, way in | starter (of a meal) | entry" and „Eingang | Vorspeise | Eintritt":
  the sign meaning first for the survival deck, the starter second, so the food and false-friend cards show it
  (an American entrée is le plat).
- **Contrast words** (bibliothèque, lycée, ordonnance, retraite) stay: they are the word to use instead, and both
  false-friend notes now say what the brackets hold ("in brackets the French for the German word").
- **Months and seasons**: the twelve German calendar definitions are now der Januar … der Dezember, automne der Herbst,
  été's repeated „Jahreszeit; Sommer“ removed; the English avril and septembre definitions are now April, September.

### Meaning fixes (gloss-overrides-fr.tsv)

- **False friends whose trap came first or was missing**: supporter "to support" (now to bear, to stand), ignorer (to
  not know / „nicht wissen“ first), blâmer „blamieren“ and „bloßstellen“ removed (the very trap), rente's definition
  (now Leibrente, with la retraite for the German Rente), avertissement without „Warnung“ (Zuspruch was wrong),
  résumer „summieren“, large's list (überflüssig, versehen), direction "government" (now management, „Leitung“),
  serviette, bureau, agenda and collège definitions replaced by words.
- **Wrong first meanings**: anniversaire „Jahrestag“ before Geburtstag, police „Schriftart“ (the font is
  police|noun|2), sortie mixing Ausgang with expenses (Aufwand, Auslage), près „beiläufig“, loin's particle list,
  toilettes „Kapelle“, manger „fressen“, restaurant „Wirtshaus“ first, hôpital „Hospital“ first, bien sûr „gewiss“ and
  „freilich“ before natürlich, eau gazeuse „Mineralwasser“ (now Sprudelwasser), porc das Schwein in the food deck
  (now Schweinefleisch first), pâtisserie without the shop (Konditorei), divorcer „scheiden“ (sich scheiden lassen),
  changer (to change trains / umsteigen first), toi only „du“, quel only „welche?“, dernier „letzt“.
- **Definitions instead of words** (German, about 40): à bientôt, à demain, coûter, payer, ici, anglais, heure, minute,
  nuit, semaine, an, demain, marié, pacs, enceinte, crêpe, assiette, fourchette, on, taxi, à pied, vol, guichet, trajet,
  feu rouge, est, covoiturage, venir, arriver, rester …; English eau, sel, bouteille, couple, excuse-moi.

### Left as is

- Third meanings that a card rarely reaches (rue „Hubpodium“, occasion „Mezzie“, blâmer „abputzen“) and long but
  correct lists (aider, toujours, il y a).
- spirituel keeps „geistreich“ first (the trap for German speakers) though the French first sense is spiritual.


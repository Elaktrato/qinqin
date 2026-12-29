# French theme decks: review

**State: reviewed by agents acting as native-speaker teachers of French, not yet by a person.** An AI model (Claude,
Anthropic) drafted the eight decks of `server/tools/romancepacks/theme-decks-fr.json` from `fr-words` (the build pinned
on 2026-12-25), then three agents acting as native teachers of French read them in three rounds (below). No person
has reviewed them (`humanReviewed` false; the manifest notice says so). Every key was checked against that build by
`go run ./tools/romancepacks decks --language fr --words …` (no missing, regional or old word, no other spelling). The
draft and the review followed `it-decks` (`plugins/data/it-decks/REVIEW.md`).

Sizes now: survival 74, numbers-time 99, family 62, food-cafe 88, address 49, getting-around 82, false-friends-en 63,
false-friends-de 27: 544 deck words, 535 different words (entrée, car, essence, stage, agenda, gentil … sit in two
decks on purpose).

## What the reviewers were asked

- Word choice and size, and the words that sit in two decks.
- The homographs the decks pick: `crêpe|noun|2` (pancake, not the fabric), `chef|noun|2` (boss, chef), `mine|noun|2`
  (expression), `bise|noun|2` (the kiss, not the wind).
- Register: mademoiselle (named as old-fashioned), copain/copine, apéritif, bisou.
- The first meanings the cards show: each deck word's first English and German meaning, with a line in
  `gloss-overrides-fr.tsv` where the card would teach the wrong word. The lines wait for the next French data build,
  which applies them; until then the installed packs show the old first meanings.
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
have them yet; the next French data build applies them (it did: the meaning packs of `data-2026-12-26`).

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

## Round 3 (2026-12-26): a strict reader of register

One agent acting as a strict native teacher of French (France), attentive to register, for adult English- and
German-speaking learners read every deck word and both notes of each deck (not the meaning lines, which rounds 1 and 2
covered). Register holds: the familiar words (salut, copain, copine, papa, maman, bisou) and the formal ones
(mademoiselle, cordialement, je vous en prie) are each named in a note now; no slang, no regional or very formal word
without one; every false friend is one (partial ones, such as terrible, chance, bureau, direction, hasard, kept: the
trap is the common sense). 2 words added, the notes of 6 decks corrected (14 edits); sizes now survival 72, numbers-time 99,
family 62, food-cafe 88, address 49, getting-around 82, false-friends-en 63, false-friends-de 27 (542 words).

- **Missing essentials**: prendre (getting-around: prendre le train, le bus; no deck had it) and prochain
  (numbers-time, beside dernier: la semaine prochaine). survival already holds au secours, pharmacie, police, urgence;
  getting-around billet, quai, voie, composter.
- **false-friends-de**: serviette is the napkin as well as the towel (German Serviette is right for the table), so the
  note now says serviette "also towel" / „auch Handtuch“ (the English note drops "word" from "Each word looks German"
  to stay under 600 bytes).
- **survival**: bonsoir "from the late afternoon" / „ab dem späten Nachmittag“: at 4 or 5 p.m. France still says
  bonjour; now "from about 6 p.m." / „ab etwa 18 Uhr“.
- **family**: the card shows marier as "to marry (off)"; the note now says se marier (to get married, heiraten) is filed
  under marier. German „copain und copine sind Freunde, mon copain …“ gained its „aber“.
- **address**: bisou had no register note; now "un bisou is a familiar kiss; bisous signs off to friends".
- **getting-around**: métro tickets are validated at the gate, not on boarding ("on boarding or at the gate", „beim
  Einsteigen oder an der Sperre“); German „Ihn beim Einsteigen entwerten“ (an infinitive) and „sonst straft der
  contrôleur“ (not idiomatic) now „Man entwertet ihn …“ and „sonst droht beim contrôleur eine Strafe“.
- **numbers-time** German: „Fahrpläne zählen 24 Stunden“ now „Fahrpläne nutzen die 24-Stunden-Uhr“.

### Left for a meaning line (gloss-overrides-fr.tsv, not edited in this round)

- prochain shows "upcoming | nearby | next" and „baldig | nächst“: next / „nächst“ should come first.
- Candidates left out because their first meaning would mislead without a line: argent ("silver" before money),
  hôtel ("mansion" before hotel), boisson (an obsolete sense first). argent and carte bancaire would suit survival.

### After round 3

- argent and hôtel are in survival now (survival 74, 544 deck words): the Starter words' lines already put money / „das Geld“ and hotel first
  (German Wiktionary has Hotel first already). prochain has its line (next / „nächst“ first). boisson and carte
  bancaire stay out. Like the other lines, these apply at the next French data build.

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of the French of France, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/fr-decks.md` in the project files).

0 blocking, 4 minor fixed (in `server/tools/romancepacks/theme-decks-fr.json` too): *la carte* is the menu; German „Grundzahl“; „für den TGV vorab reservieren“; *déception* added to the German false-friends note.

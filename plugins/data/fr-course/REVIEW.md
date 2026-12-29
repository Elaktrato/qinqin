# French course: review notes

`course.json` (a start section "Sounds and spelling" of 8 units, ≈ A1 11 units, ≈ A2 15 units, ≈ B1 14 units, 40
reading texts set in France) was written for qinqin by an AI model (Claude, by Anthropic) acting as a native teacher of
French as a foreign language, and **reviewed by agents acting as native-speaker teachers of French, not yet by a
person** (three rounds below: in round 1 agents acting as native-speaker teachers read the start and ≈ A1, then ≈ A2
and ≈ B1; in rounds 2 and 3 a strict native-speaker teacher read the whole course again); the manifest's attribution and notice say
so, and `humanReviewed` is false. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

As the Italian course (`plugins/data/it-course`):

1. **The start section.** A welcome note on the French of France (the other French-speaking countries' words labelled;
   26 letters and five marks; the apostrophe of elision; silent letters, nasal vowels, liaison; IPA and a French
   (France) voice), the 10 `fr-grammar` sounds lessons in six units (vowels; nasal vowels; silent letters and accents;
   r, c and g; liaison and elision; rhythm and intonation), first phrases (*bonjour*, *bonsoir*, *salut*, *bonne nuit*,
   *au revoir*, *à bientôt*; *tu* and *vous*, *On peut se tutoyer ?*; *s'il vous plaît*, *merci*, *de rien*, *pardon*,
   *désolé*) and numbers 0–20 (*un / une*, the final consonants of *six*, *dix*, *neuf*, *dix-sept*), each note with
   its checks, in English and German.
2. **The level sections.** Their units' themes (topic ids) and the placement of every `fr-grammar` lesson of the level,
   once each: ≈ A1 33 lessons in 11 units, ≈ A2 30 lessons in 15 units, ≈ B1 28 lessons in 14 units.
3. **One reading text per unit in ≈ A1–B1**, set in France (Lyon, Toulouse, Lille, Nantes, Marseille, Bordeaux,
   Strasbourg, Colmar, Annecy, Chamonix, the Dordogne, Corsica, Brittany's legend of Ys …), each in its unit's grammar
   and themes, at most four new words on the real fill, with English and German translations.
4. **The skip list** (10 forms in the draft, 12 after the real fill; below).
5. **The real fill**, run after each change until every text met the limit (below).

## The skip list

≈ B1 of `fr-levels` is, like `it-levels`, partly the next most frequent words of the subtitle list, so it reads like
film vocabulary (*tuer*, *arme*, *cadavre*); those crime and war words are still real B1 words and stay, as do the
informal words a learner hears (*mec*, *pote*, *bosser*) and the loan words (*job*, *boss*, *coach*). The fill leaves
out 12 forms:

- vulgar and offensive words (*abruti*, *crétin*, *débile*, *défoncer*, *péter*, *sucer*, *viol*, *violer*);
- English subtitle noise (*bye*, *mile*);
- forms whose dictionary entry is another word, added after the real fill: *sommer* (counted from *nous sommes*, the
  card would teach "to sum up" or "to summon") and *mater* (in subtitles the slang "to ogle"; the card would teach "to
  checkmate").

A follow-up for the levels data (the subtitle tail of ≈ B1, `scripts/topics/fr/REVIEW.md`) would make most of the list
unneeded.

## The real fill

The fill ran on a scratch database seeded from `plugins/data` and the French release packs of 2026-12-25 (`fr-words`,
`fr-forms`, `fr-frequency`, `fr-levels`, `enwiktionary-fr-en`, `dewiktionary-fr-de`, the Tatoeba sentence packs), with
the French topic labels, and `server/internal/courses/realdata_test.go` (`QINQIN_COURSE_DB=<db> go test
./internal/courses/ -run 'TestBundledCoursesRealFill/fr-course'`).

After round 2 and the skip list: 2835 candidates, all placed, none unplaced (≈ A1 595 words, 54–55 a unit; ≈ A2 952,
63–64 a unit; ≈ B1 1288, 92 a unit), every grammar point installed, **every text within four new words**; most new
words are names (*Lyon*, *Léa*, *Bordeaux*) or the word the text is about (*rugby*, *bourguignon*, *grève*,
*horloge*). Some cards of the fill still show a misleading first meaning (*assiette*, *voiture*, *argent*, *hôtel*,
*prochain*): their lines in `server/tools/romancepacks/gloss-overrides-fr.tsv` are applied in the meaning packs of `data-2026-12-26`.

## Round 1 (start and ≈ A1)

A native-speaker teacher's review (an AI model acting as one) of the start section's notes and checks and of the 11
units of ≈ A1: titles, grammar order, the reading texts and their English and German translations. The notes are
correct for standard French (silent final consonants of *six* and *dix*, /z/ liaison of *deux*, *trois*, *six*,
/v/ in *neuf ans*, *neuf heures*; *bonjour* on entering a shop; *tu* and *vous*), and the texts are correct, idiomatic
and in their unit's grammar; du/Sie follow the French. 9 fixes, each text still within four new words on the real fill:

- **Grammar order.** *a1-negation* moved from *a1-family* (unit 7) to *a1-who* (unit 2, after the indefinite articles
  its *pas de* needs): *ne … pas* is in the texts from the first unit on (*il ne parle pas allemand*, *Ce n'est pas mon
  jardin*, *je n'ai pas sommeil*).
- **Start notes.** The welcome note's "four vowels are nasal" now adds that most speakers in France say *un* like *in*,
  as the nasal-vowels lesson says; the diaeresis also stands on ü (*Saül*, *aigüe*), now "ë, ï, rarely ü".
- **French usage.** *a1-hello*: Tom's bare *Je ne suis pas de Lyon* after *Tu es de Lyon ?* became *Moi ? Je ne suis
  pas de Lyon.* *a1-numbers*: the stallholder's *Oui, merci !* in answer to *Je peux payer avec vingt euros ?* became
  *Oui, très bien !* *a1-town*: *Nous allons sur le pont à pied* ("we go onto the bridge") became *Nous traversons le
  pont à pied*; to stay within four new words the ride to the bridge is now *en bus* (was *en tram*). *a1-day*:
  *Salut, Hugo !* with the comma before the name, as *Salut, Léa !* in *a1-hello*.
- **English.** *I'm from Lyon* (not *Me, I'm from Lyon*); *Here's nine euros fifty change*.
- **German.** *Ich wohne mit einem Freund in Toulouse* (word order); *Und neun Euro fünfzig zurück* (not *für Sie*).

Left as they are: *Il lit et il écrit* in *a1-who* before the irregular present of *a1-time* (two common verbs, not far
above the unit); *Vous voulez manger ?* in *a1-cafe* (a waiter would rather say *quelque chose à manger ?*, but that is
a fifth new word); the bill asked for straight after ordering in *a1-cafe* (no time word without a new word); *très
vieille* for the grandmother in *a1-family* (*âgée* is more polite, but the narrator speaks fondly and simply);
*Je pars au bureau* in *a1-day* (everyday France French, purists write *pour*).

## Round 1 (≈ A2 and ≈ B1)

A native-speaker teacher's review (an AI model acting as one) of the 29 units of ≈ A2 and ≈ B1: titles, grammar
order, the reading texts and their English and German translations. The French is correct and idiomatic throughout,
each text uses its unit's grammar, and du/Sie follow the French. 14 fixes, each text still within four new words on
the real fill:

- **Facts.** *a2-plans*: the Île de Ré has been reached by bridge since 1988, so *nous prendrons le bateau pour l'île
  de Ré* became *nous irons sur l'île de Ré … nous y louerons des vélos*. *b1-art*: at the Musée d'Orsay you see the
  city through the big clock from the café behind it, not "behind" it; now *derrière la grande horloge, d'où on voit
  toute la ville*. *b1-stories*: the colour of King Gradlon's horse varies between versions of the legend, so
  *son cheval blanc* became *son cheval*.
- **Logic.** *b1-advice*: *Vous partez marcher demain* followed by "start training several weeks before" became
  *Vous partez bientôt marcher*. *b1-mishaps*: in the evening rush, *courant vers le dernier train* (the last train
  of the night) became *courant vers le quai*.
- **French usage.** *b1-register*: a formal French letter opens with *Monsieur,* and not *Monsieur Garnier,*; the
  name moved to the heading (*Mail au propriétaire, M. Garnier :*), and *L'état des lieux pourrait avoir lieu* (lieux …
  lieu) became *pourrait se faire*. *a2-study*: a university student eats *au restaurant universitaire*, not *à la
  cantine* (schools and firms). *b1-advice*: *des lunettes* became *des lunettes de soleil*.
- **German.** *An jedem Stand* (not *Auf*); *mein RER-Zug* (der RER, not *meine RER*); *Colmar ist schon festlich
  geschmückt* (*ganz schön* reads as "quite"); *Dabei habe ich erfahren* in place of a second *Ich habe gehört*
  (*b1-news*); the Île de Ré and Orsay sentences and the letter heading follow the French.
- **English.** *I've had a sore throat and a temperature for three days* (word order); the Île de Ré, Orsay,
  Chamonix, Dahut, strike and letter-heading sentences follow the French.

Left as they are: *la mer est très chaude* in Corsica (a postcard's exaggeration); *Je viens de visiter une piscine*
(*visiter* is usual for checking out a place); the studio visited at the end of *b1-looking* after asking for two
rooms (the narrator's need to find something); *prend toujours la voiture à cause de la pluie* in *b1-society* (the
husband's excuse, meant as a joke).

## Round 2

A second, strict native-speaker teacher's review (an AI model acting as one) of the whole course: the start section's
notes and checks, the 40 unit titles, the grammar order and the reading texts of ≈ A1–B1 with their English and German
translations. The start notes hold for standard French (*six* /sis/, /si/, /si.z‿/; *neuf ans* /v/; *vingt* /vɛ̃/;
*bonjour* until the late afternoon; *tu* and *vous*), the facts check out (Orsay built for 1900 and opened in 1986,
the café behind its clock; Strasbourg's 600 km of cycle lanes; one month's notice in Lyon, a *zone tendue*; the man in
red of the Ys legend), and du/Sie follow the French. 10 fixes, each text still within four new words on the real fill:

- **Typography.** The dialogues of *a1-hello*, *a1-numbers* and *a1-cafe* wrote the dash without its space
  (*—Bonjour !*); French sets *— Bonjour !*, as *a2-restaurant* and *b1-opinions* already did.
- **Logic.** *a2-food*: *des fruits, des légumes, du fromage et du pain sur chaque stand* had every stall sell
  everything, then the narrator goes to the baker for bread; now *Il y a des stands de fruits, de légumes, de fromage
  et de pain* (*certains*, *chacun*, *quelque chose*, *tout* still carry the unit's indefinites). *a2-lately*: six
  months in Montpellier, two of them at a friend's, then *je viens enfin de trouver* left four months unaccounted
  for; now *Pendant cinq mois*. *b1-regrets*: *un ancien camarade … m'a dit qu'il s'était marié* read as the
  classmate's wedding; now *que Thomas s'était marié*.
- **French usage.** *a1-time*: *Le mardi et le jeudi* ("every Tuesday") in a single week's stay became *Mardi et
  jeudi*, as *Mercredi* and *samedi matin* beside it.
- **English.** *Those are my father and my mother* (*There are …* read as "there exist"); *Which one is better?* (two
  starters); *On Tuesday and Thursday I'm going to the beach*; the Montpellier, market and Thomas sentences follow the
  French.
- **German.** *Daumen drücken!* (not *Ich drücke mir die Daumen*); *ein sehr schönes Weihnachtsfest* (*ein schönes
  Weihnachten* is regional); the *tu/vous* check now asks *Welches Wort für „ihr“?* (was a bare *Welches Wort?*); the
  Tuesday, Montpellier, market and Thomas sentences follow the French.

Left as they are: *ce qu'elle cuisine* in *a2-family* before *ce que* of *b1-looking* (a common reported question,
not far above A2); *parcels* for the wrapped presents in *a2-gifts* (British usage); *Il est important de pratiquer*
in *a2-study* (*pratiquer une langue* is standard); the painters found at once in *b1-services* although *les bons
ouvriers ne se trouvent pas facilement* (the narrator's *Mais finalement* makes it a lucky week); *Cordialement* to
close the landlord's e-mail in *b1-register* (usual for an e-mail; a letter would take a full formula).

## Round 3

A third, strict native-speaker teacher's review (an AI model acting as one) of the whole course: the start notes and
checks, unit titles, grammar order, and the ≈ A1–B1 texts with their English and German translations. The start
notes, the facts and the French of the other 39 texts hold. 4 fixes, each text still within four new words on the real
fill:

- **Logic.** *a2-gifts*: the children had already opened their parcels on the morning of the 25th, but the text ended
  with *ils ont ouvert leurs cadeaux ensemble*. Also, *deux paquets pareils* could not be told apart by *Le mien est
  rouge, le tien est bleu*. Now *deux cadeaux pareils* (the same present in two colours) and *Ils ont ri et ils ont
  joué ensemble*. The English (*had got the same present*, *played together*) and German (*das gleiche Geschenk
  bekommen*, *zusammen gespielt*) follow.
- **German.** *a2-free-time*: *Für dieses Wochenende steht fest:* (the bare *Dieses Wochenende steht fest* read as
  "this weekend is fixed").
- **English typography.** *a2-gifts* and *b1-looking* used straight quotes in the English; they now use curly quotes,
  like the other texts.

Left as they are: the landlord's notice sent by e-mail in *b1-register*. Under French law a tenant's notice must go by
registered letter or be handed over, but the text is about register, not procedure. Switching it to a letter would
also change the closing formula. Also left: *la recette … la recette* in *a2-family* (*me la lit* would need the
pronoun order of the next unit). *Laquelle est la meilleure ?* for two starters in *a2-restaurant* is usual spoken
French.

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of the French of France, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/fr-course.md` in the project files).

0 blocking, 1 minor fixed (three dots made one ellipsis in *b1-if-only*). Every check has one right answer; the 40 texts and their translations held up.

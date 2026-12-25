# Italian course: draft review notes

Draft of `plugins/data/it-course/course.json` (not in the repository yet): standard Italian as taught in Italy, for
English- and German-speaking adults, built as the Spanish course was (`plugins/data/es-course`, #207). Written by an AI
model (Claude, by Anthropic) acting as a native teacher of Italian; **not reviewed yet** (no agent review, no real fill).

- File: `/mnt/project-files/italian/course/course.json` (`"language": "it"`, levels scheme `it-levels`,
  `grammarLanguages` `it-grammar` → `de`: `it-grammar-de`, checkpoints as the Spanish course: lesson 5 questions, unit
  12 at 80 %, section 30 at 75 %).
- Shape: a start section "Sounds and spelling" of **8 units**, **≈ A1 11 units**, **≈ A2 16 units**, **≈ B1 15 units**
  (50 units), **42 reading texts** with English and German translations.
- Every `it-grammar` lesson placed once: the 9 sounds lessons in the start section, A1 33, A2 30, B1 28 (100).
- Checked: the shipped `TestBundledCourses` passed on the draft in a scratch copy of the server (`/tmp/qq`, the
  repository untouched) with an `it-course` entry (`grammarPack: "it-grammar"`, `wordScheme: "it-levels"`,
  `written: a1, a2, b1`, `languages: en, de`, `latin: true`) and a stand-in manifest: the pack loads, passes
  `CheckPack`/`Parse` (ids, topics from `docs/contracts/topics/topics.json`, grammar refs, checkpoints, skip list,
  `grammarLanguages`), every A1–B1 lesson once in its section, a text with English and German in every level unit and
  none in the start, every title, note, example and check in English and German. `it-grammar-de` has the same 100
  lesson ids.
- Not written: `manifest.json`, `LICENSE`, `ATTRIBUTION.md`, `REVIEW.md` of the pack (copy the Spanish ones and adapt;
  the manifest's attribution must contain "qinqin contributors, CC BY-SA 4.0" and "reviewed by agents").

## Start section

Exactly the Spanish shape: a welcome unit with a note and the first sounds lesson, sounds units that only open
`it-grammar` lessons, then two units of notes (first phrases; numbers 0–20). All start units have `"test": false`.

- **Welcome** (`italy`, 2 pages, 3 checks): standard Italian from the Tuscan of Florence, spoken everywhere with
  regional accents beside dialects and regional languages (Neapolitan, Venetian, Sicilian); the course teaches the form
  most Italians use and names the regional one (*anguria* Milan / *cocomero* Rome); 21 letters, j k w x y only in loan
  words; the written accent only on a final vowel (*città, caffè, perché, più*); the apostrophe (*l'acqua, un'amica,
  c'è*); every vowel said, double consonants held (*pala / palla*), seven vowels with open and closed e and o (*è* /
  *e*), regional use of them understood; IPA; install an Italian (Italy) voice.
- **Sounds units**: stress and accents; double consonants + the rolled r; c/g, ch/gh + silent h and qu; gli/gn/sc +
  s/z; linking, raddoppiamento and intonation.
- **First phrases** (3 notes, 3 checks each): *ciao* (hi and bye), *buongiorno*, *buonasera* (from mid-afternoon, in
  many places after lunch), *buonanotte* (only going to bed or leaving late), *salve*, *arrivederci, a presto, a
  domani, a dopo, ci vediamo*; *tu* and *Lei* (verb of *lei*, capital L in writing), *voi* for several people (*Loro*
  only very formal), *Diamoci del tu!*, *mi chiamo / sono*, *Come ti chiami? / Come si chiama?*, *Piacere! / Piacere
  mio!*; *per favore / per piacere, grazie (mille), prego* (and *Prego?* in a shop, *Prego!* come in), *scusa / scusi,
  permesso, mi dispiace, sì, no, va bene*; *un caffè* is an espresso.
- **Numbers 0–20** (2 notes, 2 checks each): *un / uno / una / un'* before a noun, the double t of *sette, otto*, voiced
  z of *zero*; 11–16 in *-dici*, 17–19 with the ten first (*diciassette, diciotto, diciannove*).

## Units, themes, grammar and texts

"Words above the level" is my own approximation, not the real fill: a word counts when neither it nor its dictionary
form (via `it-forms`) is in `it-levels` at the section's level or below (A1 texts: A1; A2: A1–A2; B1: A1–B1); names the
level list lacks count. The real check counts a word new when the units *so far* have not reached it, so an A1-list
word that the fill places in a later unit will add to these counts; the real fill run decides
(`/tmp/itcourse/checkwords.py` is the script, outside the repo). Word counts are whitespace words, as in the Spanish
REVIEW.md: **≈ A1 45–70, ≈ A2 69–94, ≈ B1 84–96**.

### Start section: Sounds and spelling (it-start, 8 units)

| Unit | Title | it-grammar lessons | Notes (checks) |
| --- | --- | --- | --- |
| it-start-welcome | Welcome to standard Italian | `sounds-vowels` | italy (3) |
| it-start-stress | Stress and the written accent | `sounds-stress` | – |
| it-start-double | Double consonants and the rolled r | `sounds-double-consonants`, `sounds-r` | – |
| it-start-c-g | c and g, ch and gh, h and qu | `sounds-c-g`, `sounds-h-qu` | – |
| it-start-gl-gn-sc | gli, gn, sc, s and z | `sounds-gl-gn-sc`, `sounds-s-z` | – |
| it-start-melody | Linking and melody | `sounds-linking-intonation` | – |
| it-start-greetings | First phrases | – | hello (3), tu-lei (3), please-thanks (3) |
| it-start-numbers | Numbers from 0 to 20 | – | to-ten (2), to-twenty (2) |

### ≈ A1 (a1, 11 units, 33 lessons, texts 45–70 words)

| Unit | Title | Topics | it-grammar lessons | Text (setting) | Words | Words above the level (approx.) |
| --- | --- | --- | --- | --- | --- | --- |
| a1-hello | Hello! | greetings, people | `a1-subject-pronouns`, `a1-essere`, `a1-questions` | *Il primo giorno* | 45 | 3: Giulia, Paul, Roma |
| a1-who | Who is it? | people, geography, language | `a1-gender-nouns`, `a1-indefinite-articles`, `a1-present-are` | *Una classe a Firenze* | 61 | 3: Firenze, Anna, Marco |
| a1-home | At home | home, position | `a1-definite-articles`, `a1-plural-nouns`, `a1-ce-ci-sono`, `a1-demonstratives` | *Un appartamento a Bologna* | 69 | 0: – |
| a1-how | How are you? | feelings, body, qualities | `a1-adjectives`, `a1-avere`, `a1-molto-tanto-poco` | *Come stai?* | 59 | 2: Luca, Milano |
| a1-numbers | Numbers and prices | numbers, money, shopping | `a1-numbers`, `a1-present-ere-ire` | *Al mercato* | 63 | 4: Palermo, chilo, chili, resto |
| a1-bar | At the bar | drink, food | `a1-irregular-present-2`, `a1-modal-verbs` | *Una sera a Napoli* | 67 | 3: Sara, Marco, Napoli |
| a1-family | My family | family, relationships | `a1-possessives`, `a1-negation` | *Una foto di famiglia* | 68 | 3: foto, Verona, Elena |
| a1-town | In town | city, transport, travel | `a1-irregular-present-1`, `a1-articulated-prepositions`, `a1-prepositions-place` | *Domenica a Torino* | 63 | 2: Torino, Marta |
| a1-likes | What I like | hobbies, sports, feelings | `a1-piacere`, `a1-present-isc`, `a1-stare-per`, `a1-connectors-basic` | *Il fine settimana* | 70 | 1: Terre |
| a1-time | Time and days | time, calendar, weather | `a1-time`, `a1-days-dates`, `a1-frequency-adverbs` | *Una settimana a Venezia* | 68 | 2: Giulia, Venezia |
| a1-day | My day | routine, actions, work | `a1-reflexive-verbs`, `a1-stare-gerund`, `a1-passato-prossimo-avere`, `a1-ne-ci-basics` | *Una giornata di Davide* | 69 | 2: Davide, Milano |

### ≈ A2 (a2, 16 units, 30 lessons, texts 69–94 words)

| Unit | Title | Topics | it-grammar lessons | Text (setting) | Words | Words above the level (approx.) |
| --- | --- | --- | --- | --- | --- | --- |
| a2-weekend | Last weekend | routine, time, travel | `a2-passato-prossimo-essere`, `a2-irregular-participles`, `a2-avere-or-essere` | *Un fine settimana a Firenze* | 89 | 2: Firenze, Duomo |
| a2-lately | New in town | work, routine, city | `a2-gia-ancora`, `a2-time-past` | *A Milano da sei mesi* | 81 | 2: Milano, Alpi |
| a2-family | Family Sundays | family, relationships, food | `a2-direct-object-pronouns`, `a2-indirect-object-pronouns` | *Il pranzo della domenica* | 80 | 2: Napoli, ragù |
| a2-gifts | Presents | festivals, shopping, relationships | `a2-combined-pronouns`, `a2-possessive-pronouns` | *Un regalo per la mamma* | 85 | 3: Bologna, Glielo, Ce |
| a2-childhood | When I was little | family, school, character | `a2-imperfetto`, `a2-imperfetto-vs-passato` | *Le estati in Puglia* | 94 | 1: Puglia |
| a2-meeting | How we met | relationships, feelings | `a2-reflexive-reciprocal` | *Come ci siamo conosciuti* | 85 | 3: Pietro, conosciuti, Roma |
| a2-clothes | Clothes | clothing, colours, shopping | `a2-comparatives`, `a2-superlatives` | *I saldi a Milano* | 85 | 1: Milano |
| a2-food | Cooking for friends | food, shopping, measures | `a2-indefinites`, `a2-ci-ne-more` | *La cena di sabato* | 81 | 3: farina, ce, n' |
| a2-restaurant | At the restaurant | food, drink, money | `a2-conditional`, `a2-piacere-type` | *In trattoria* | 69 | 1: carbonara |
| a2-plans | Summer plans | travel, calendar, time | `a2-future`, `a2-future-uses` | *L'estate in Sardegna* | 75 | 2: Sardegna, Genova |
| a2-city | Asking the way | city, position, movement | `a2-imperative-tu-voi`, `a2-imperative-lei` | *All'Arena di Verona* | 77 | 2: Verona, Arena |
| a2-health | At the doctor's | body, health | `a2-imperative-pronouns`, `a2-adverbs-mente` | *Dal medico* | 86 | 3: mal, Prendila, digli |
| a2-study | Learning Italian | school, language, communication | `a2-si-impersonale`, `a2-sapere-conoscere` | *Un corso a Perugia* | 83 | 2: Perugia, Italia |
| a2-work | Work | work, business, people | `a2-relative-che-cui`, `a2-prepositions-more` | *Un lavoro a Torino* | 84 | 1: Torino |
| a2-free-time | Free time | hobbies, sports, arts | `a2-periphrases` | *La chitarra e il nuoto* | 83 | 2: Massimo, Palermo |
| a2-nature | Mountains and weather | nature, weather, animals | `a2-narrative-connectors` | *Una gita nelle Dolomiti* | 94 | 1: Dolomiti |

### ≈ B1 (b1, 15 units, 28 lessons, texts 84–96 words)

| Unit | Title | Topics | it-grammar lessons | Text (setting) | Words | Words above the level (approx.) |
| --- | --- | --- | --- | --- | --- | --- |
| b1-wishes | Hopes and wishes | festivals, family, feelings | `b1-subjunctive-present-forms`, `b1-subjunctive-will-emotion` | *Auguri da lontano* | 85 | 3: Palermo, cassata, Giulia |
| b1-opinions | What do you think? | thinking, society, city | `b1-subjunctive-opinion`, `b1-indicative-or-subjunctive` | *Troppi turisti a Venezia?* | 91 | 2: Venezia, veneziani |
| b1-advice | Good advice | health, body, sports | `b1-subjunctive-impersonal`, `b1-infinitive-uses` | *Sotto i portici di Bologna* | 84 | 2: Bologna, portici |
| b1-plans | A project | work, home, money | `b1-subjunctive-conjunctions`, `b1-if-clauses-real` | *Un progetto in Puglia* | 85 | 3: Puglia, affinché, Benché |
| b1-waiting | Waiting | transport, communication, time | `b1-subjunctive-passato`, `b1-futuro-anteriore` | *Ma dov'è Laura?* | 87 | 2: Laura, Bologna |
| b1-stories | A family story | family, work, geography | `b1-passato-remoto`, `b1-trapassato-prossimo` | *Il nonno racconta* | 85 | 3: Sicilia, remoto, Germania |
| b1-mishaps | A day to forget | routine, actions, transport | `b1-gerund-periphrases`, `b1-pronominal-verbs` | *Una mattina da dimenticare* | 96 | 1: ce |
| b1-if-only | If only… | thinking, nature, home | `b1-subjunctive-imperfect-forms`, `b1-if-clauses-hypothetical`, `b1-come-se` | *Se avessi una casa in Toscana* | 86 | 2: Toscana, Milano |
| b1-regrets | Regrets | feelings, work, relationships | `b1-condizionale-passato`, `b1-subjunctive-imperfect-uses` | *Avrei dovuto dire di sì* | 89 | 1: Napoli |
| b1-news | In the news | media, communication, transport | `b1-reported-speech-present`, `b1-reported-speech-past` | *Sciopero dei treni* | 94 | 2: sciopero, Milano |
| b1-art | Monuments | culture, arts, travel | `b1-passive`, `b1-si-passivante` | *Il Colosseo* | 87 | 2: Colosseo, monumento |
| b1-services | Moving house | home, work, actions | `b1-fare-causativo`, `b1-ne-ci-advanced` | *Il trasloco* | 86 | 2: Torino, elettricista |
| b1-looking | Looking for a flat | home, money, people | `b1-relative-extended` | *Cerco casa a Bologna* | 92 | 1: Bologna |
| b1-character | People and pets | character, family, animals | `b1-suffixes` | *La casetta dei nonni* | 93 | 3: Liguria, gattini, tempaccio |
| b1-society | City and environment | society, transport, nature | `b1-connectors-argument` | *In bicicletta a Roma?* | 87 | 1: ciclabili |

A false-friends note sits in **a2-study** as in the Spanish course (`false-friends`, 3 checks): *camera* (room),
*parenti* (relatives), *libreria* (bookshop) / *biblioteca*, *attualmente* (currently), *fattoria* (farm) / *fabbrica*;
for German speakers *caldo* (hot; the C on a tap), *bravo*, *firma* (signature) / *ditta, azienda*, *ginnasio* /
*palestra*.

Settings: Roma (a1-hello, a2-meeting, b1-mishaps, b1-art, b1-society), Firenze, Bologna (a1-home, a2-gifts, b1-advice,
b1-waiting, b1-looking), Milano, Palermo, Napoli, Verona (a1-family, a2-city), Torino, the Cinque Terre, Venezia,
Puglia, Sardegna (from Genova), the Dolomites, Perugia, Toscana, Liguria, Sicily (b1-stories, emigration to Germany).

## Skip list

`it-levels` ≈ B1 is, like `es-levels`, partly the next most frequent words of the OpenSubtitles list, so the Spanish
rationale applies. The draft keeps the list **minimal, 7 offensive or vulgar forms** that are all in `it-levels` ≈ B1:
*incazzare, negro, prostituta, sbirro, stuprare, troia, violentare*. To decide after the real fill (candidates seen in
the ≈ B1 list, not skipped yet):

- crime, war and police drama: *uccidere, ammazzare, sparare, pistola, fucile, proiettile, omicidio, assassino,
  ostaggio, rapire, cadavere, sergente, colonnello, sceriffo, procuratore, detective, killer*;
- fantasy and religion of the corpus: *vampiro, strega, demone, mostro, diavolo, angelo, incantesimo, maledizione,
  inferno, paradiso, santo*;
- swearing and slang: *cavolo, oddio, dannazione, dannato, maledetto, porco, diamine, caspita, figo, schifo, cretino*;
- subtitle artefacts, foreign units and names: *sottotitolare, sottotitolo, dollaro, sterlina, miglio, percento,
  governatore, senatore, federale, sissignore*, and the lowercase names and fragments *martin, carter, alice, marco,
  roma, red, el, van, don, san, carolino, liso, ione, starare*;
- forms of A1 words: A1 lists *uno, una, un, un'* as four entries (the Spanish course skipped *una, unos*); check where
  the fill puts them.

## Doubts

1. **The new-word counts are an estimate** (above). One text sits at 4 by my count (a1-numbers, where *chilo / chili*
   is one word, so likely 3); every other text is at 3 or fewer. Names are the usual new words; texts keep to 2–3.
2. **Elided forms.** `it-levels` has *l', un', c'è* and *un po', mezz'ora, d'accordo*, but not *all', dell', nell',
   sull', dall', quest', d'*. They are dictionary entries; whether the reading counts them as met (through *alla*,
   *questa*…) depends on the segmenter. Used in about 15 texts; check the fill log.
3. **Pronoun-joined forms are the lesson's point but probably new words**: *Glielo, Ce (la porta)* in a2-gifts,
   *Prendila, digli* in a2-health, *ce n'è* in a2-food, *ce la facevo* in b1-mishaps. `it-forms` has no line that leads
   *prendila*, *digli*, *glielo* to their verb.
4. **Gaps in `it-forms` found while writing** (as the Spanish *sus*): *tutta, tutte, bel, buon, quel, ed, ad,
   bellissime* and *conosciuti* (participle of *conoscere*) lead to no word. The texts were rewritten round all but
   *conosciuti* (a2-meeting, *ci siamo conosciuti*, the unit's phrase). A form-index fix in the Italian pack tooling
   would let texts use them freely.
5. **Lesson words above the level**: *affinché, benché* (b1-plans, B2 in `it-levels`), *remoto* in *passato remoto*
   (b1-stories), the altered nouns *gattini, tempaccio* (b1-character; *casetta* leads to *casa*), *sciopero* (b1-news).
   *Italia* is in no level of `it-levels` (a2-study counts it new); *Roma, Marco* appear only as lowercase ≈ B1 entries.
6. **Regional and register choices** for the reviewers: *buonasera* "from mid-afternoon, in many places after lunch";
   *salve* as neutral; *Loro* only very formal; *un caffè* = espresso; *Porto la quaranta* (size); *Ci porterebbe…?*
   (the conditional of courtesy, maybe a touch formal for a trattoria); *in agosto* (not *ad agosto*); *siamo salite fino
   in alto* (a2-weekend; *in cima* is B1 in `it-levels`); the passato remoto framed as southern storytelling
   (b1-stories), as the grammar lesson does.
7. **Grammar placement**: *a1-ne-ci-basics* in a1-day (the last A1 unit) rather than with shopping; the A2 imperatives
   with Lei in a2-city come before a2-health, which uses them heavily; the futuro anteriore with the subjunctive past in
   b1-waiting; *b1-infinitive-uses* with the impersonal subjunctive in b1-advice. Unit topics are 2–3 each, all in the
   topic list.
8. **Translations**: English is British (*flat, mum, lorry*), German standard (*Mama, Brötchen, Sauwetter*, *Herr
   Doktor*); a native German editor's pass is still worth doing, as for the Spanish course.
9. **Not yet done**: the agent review (two native-teacher agents and an adjudicator), the real fill against a scratch
   database seeded with `it-words`, `it-forms`, `it-frequency`, `it-levels`, `enwiktionary-it-en`, `dewiktionary-it-de`
   (`QINQIN_COURSE_DB=<db> go test ./internal/courses/ -run 'TestBundledCoursesRealFill/it-course'`), and the
   repository side: the pack files, an `it-course` line in `bundled_test.go`, the Courses wiki entry and
   `docs/releases/NEXT.md`.

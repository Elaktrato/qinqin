# Spanish course: review notes (#207)

`course.json` (a start section "Sounds and spelling" of 8 units, ≈ A1 11 units, ≈ A2 16 units, ≈ B1 15 units, 42
reading texts) was written for qinqin by an AI model (Claude, by Anthropic) acting as a native teacher of Spanish as a
foreign language from Spain, and **reviewed by two agents acting as native-speaker teachers of the Spanish of Spain
(one from Salamanca, strict about Castilian usage; one from Madrid who teaches German-speaking adults and checked the
translations and the sound explanations) and an adjudicator, not yet by a person** (round 1 below); the manifest's
attribution and notice say so, and `humanReviewed` is false. The owner checks the first units in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

Built as the Portuguese course was (`plugins/data/pt-course`, #749), from the Spanish packs of plan items S2–S5 and the
topic labels of S7:

1. **The start section.** A welcome note on the Spanish of Spain (Castilian as spoken in Madrid; *vosotros*, *coger el
   autobús*, *el ordenador*, *el móvil* against Latin American *ustedes*, *tomar*, *la computadora*, *el celular*; the
   inverted ¿ and ¡; the *distinción* /θ/ and the jota /x/), the 11 `es-grammar` sounds lessons grouped in six units
   (vowels; stress and the written accent; b, v, d and the two r sounds; c, z, s and the jota; ll, y, ch, ñ, h and x;
   diphthongs, linking and intonation), first phrases (greetings and the Spanish lunch hour, the four forms of
   address *tú*, *vosotros*, *usted*, *ustedes*, *me llamo*, *encantado / encantada*, *por favor*, *perdón*, *lo
   siento*, *vale*, *¿Me pones un café?*) and numbers 0–20 (*un / una*, *dieciséis* with its accent), each note with
   its checks, in English and German.
2. **The level sections.** Their units' themes (topic ids) and the placement of every `es-grammar` lesson of the
   level, once each: ≈ A1 33 lessons in 11 units (from *ser* and the question words to the *pretérito perfecto* of
   *hoy me he levantado*), ≈ A2 30 lessons in 16 units (object pronouns and *leísmo* first, the perfect of
   experiences, the *indefinido* with the Spain rule for *perfecto* or *indefinido*, the *imperfecto*, the future,
   the conditional of courtesy, the imperatives, *por* and *para*, *se*), ≈ B1 28 lessons in 15 units (the present
   subjunctive in its uses, relatives, time clauses and the future of probability, the imperfect subjunctive with
   *si*-clauses, the *pluscuamperfecto*, reported speech, the perfect subjunctive, accidental *se*, the periphrases
   with the gerund and the verbs of change, connectors, neuter *lo*, *por* and *para*, *ser* and *estar* for the
   passive and events).
3. **One reading text per unit in ≈ A1–B1**, set in Spain (Madrid, Salamanca, Valencia, Toledo, Asturias, Zaragoza,
   Granada, Bilbao, Cádiz, Sevilla, the Picos de Europa, the Rastro, the Prado, the Retiro, the Alhambra), each in its
   unit's grammar and themes, with English and German translations: ≈ A1 36–69 words, ≈ A2 66–93, ≈ B1 68–106. A
   false-friends note in "Learning languages" (*embarazada*, *constipado*, *éxito*, *librería*, *largo*,
   *actualmente*, *sensible*; for German speakers *gimnasio*, *firma*, *carta*).
4. **The skip list** (131 forms in the draft, 128 after the review; below).
5. **The real fill**, run after each change until every text met the limit (below).

## The skip list

≈ B1 of `es-levels` is partly the next most frequent words of a subtitle corpus, and ≈ A1 names two inflected forms
of *un*. The fill leaves out 128 forms:

- *una*, *unos*: forms of *un*, which ≈ A1 already teaches (the form index leads them to it);
- vulgar or offensive words (*cagar*, *bastardo*, *maldito*, *prostituta* and others);
- fantasy and legend of the subtitle corpus (*vampiro*, *dragón*, *bruja*, *demonio*, *conde*, *princesa*, *espada*,
  *tesoro* and others);
- the war, crime and police drama of the subtitle corpus (*sargento*, *teniente*, *pistola*, *asesinato*,
  *secuestrar*, *rehén*, *forense*, *poli* and others);
- Latin American or foreign units and usage (*camioneta*, *milla*, *cheque*, *cuán*; *reportar* for *informar*,
  *gobernador*, both added in the review);
- religions and peoples the corpus ranks high (*judío*, *cristiano*, *romano*, *indio*, *papa*, *virgen*);
- a few film words and drinks (*whisky*, *ron*, *camarada*).

The review took *ruso*, *británico*, *americano*, *estadounidense* (nationalities a learner needs) and *subtítulo*
off the list.

Kept as real B1 words, although the corpus ranks them high for its crime films: *guerra*, *ejército*, *soldado*,
*arma*, *enemigo*, *vencer*, *militar*, *agente*, *detective*, *sospechoso*, *disparar*, *bomba*, *explosión*,
*juez*, *ley*, *crimen*, *robo*, *ladrón*, *cárcel*, *policía* (≈ A1). The reviewers may move words either way.

## The real fill

The fill ran on a scratch database seeded with `qinqin seed --languages es --meanings de` from `plugins/data` and the
Spanish release packs (`es-words`, `es-forms`, `es-frequency`, `es-levels`, `enwiktionary-es-en`,
`dewiktionary-es-de`, `es-sentences-tatoeba-en`, `es-sentences-tatoeba-de`, the builds of 2026-12-23,
`kaikki-2026-12-23+qinqin@eb61fbf71`), with the Spanish topic labels (`server/internal/topics/labels/es.json`), and
`server/internal/courses/realdata_test.go` (`QINQIN_COURSE_DB=<db> go test ./internal/courses/ -run
'TestBundledCoursesRealFill/es-course'`); the demo pack `es-demo` was left out, as a server with the real packs has it
retired. Result:

| Section | Units | Words placed | Words a unit | Texts: new words (0 / 1 / 2 / 3 / 4) |
| --- | --- | --- | --- | --- |
| ≈ A1 | 11 | 557 | 50–51 | 2 / 2 / 2 / 4 / 1 |
| ≈ A2 | 16 | 803 | 50–51 | 1 / 4 / 7 / 4 / 0 |
| ≈ B1 | 15 | 1174 | 78–79 | 1 / 6 / 0 / 5 / 3 |

After the review (round 1): 2534 candidates, all placed (1875 by topic), none unplaced, every grammar point installed, **every text within four
new words**; most new words are names (*Lucía*, *Madrid*, *Toledo*, *Álvaro*) or the word the text is about
(*pincho*, *croquetas*, *catedral*, *atasco*, *lotería*, *flamenco*). To get there, *Madrid* and *García* came out of
two texts, *muertos de cansancio* became *muy cansados*, and *para sus hijos* became *para los niños* (below).

`bundled_test.go` checks the pack without a database: every `es-grammar` lesson of a level once in its section, a
text with English and German in every unit of ≈ A1–B1, every title, note and check in both languages.

## Review

The review packet (every unit with its themes, grammar lessons, filled words, its text in Spanish, English and German,
and the fill result) was written for the reviewers beside the worktree, not in git; the teachers' findings and the
adjudication are kept with the project's files (`spanish-207/course-review/`).

### Round 1 (2026-12-23)

Two agents acting as native-speaker teachers of the Spanish of Spain reviewed the packet independently: teacher 1
(Salamanca, strict about Castilian usage, *vosotros* and register) with 30 findings (6 blocking), teacher 2 (Madrid,
teaches German-speaking adults; the translations and the sound explanations) with 27 (7 blocking). An agent acting
as the adjudicator, a native speaker of the Spanish of Spain heading an ELE department for English and German
speakers, ruled each of the 57: 37 accepted, 16 changed (applied in another form), 4 rejected; the two lists
overlap on 17 points. Applied:

- **Spanish of Spain.** *Los sábados nunca tengo clase* (habitual *nunca* needs the plural; a1-time); the perfecto
  rule the course teaches kept in its own texts (b1-mishaps moved to yesterday, *¡Qué día el de ayer!*; a2-lately
  without *el lunes he tenido*); *la carta*, not *el menú*, for the list of dishes (b1-plans); *espectáculo de
  flamenco* (b1-travel); *el año que viene* in reported speech about a year still ahead (b1-news); natural turns:
  *¡Qué tarde!*, *De lunes a viernes*, *ya he empezado a buscar piso*, *la más bonita de la tienda*, *acabo de*
  without *hoy*, *llámeme* alone (a2-health), the e > i *¿Y usted qué pide?* and *¿Me puede poner también…?*
  (a1-bar); b1-when's last line split so *¿Ves? Ya te lo decía yo* goes to the right speaker; b1-wishes' title
  *Por Reyes no voy a casa* (*Una carta para Reyes* reads as the children's letter to the Kings).
- **Start section.** *Buenas tardes* until about eight or nine, around dinner, even after dark (not "until it gets
  dark"); *chao*, not *chau*; *ustedes* as the only plural also in the Canary Islands and western Andalusia; only /θ/
  is Spain's own sound, the jota is "often rougher in Spain".
- **German and English.** *Fahrkarte* is *billete*, not *tarjeta* (a2-study note); *zum Dreikönigstag*; *noch nie*
  (a2-lately, b1-stories); *zwei Schlafzimmer*; „Ich.“ for „Ich, gnädige Frau.“ (EN “Me.”); *Sale* for
  *Schlussverkauf*; *Kommt doch auch* / "Come along too"; „Elena ist da, die Neue aus der WG.“; *ist mir der Kaffee
  übers Hemd gekippt*; *Wie ich Ihrer Anzeige entnehme*; "ham roll", "That's great!".
- **Skip list.** *ruso*, *británico*, *americano*, *estadounidense* and *subtítulo* taught; *reportar* and
  *gobernador* left out (128 forms). *una*/*unos* stay out: unskipped, the fill puts them in a1-day as cards beside
  *un* and the texts still count them new, so the fix is the fill (follow-ups).

Rejected: moving *cómo* into a1-hello (a course cannot pin a word; the fill places it), *¿Ortega es tu apellido?*
(*el apellido* is the natural Spanish, the translations rightly say "your"), *que había comprado* in an A2 text (the
indefinido is natural there, the pluperfect is B1), *estas chaquetas* (one model in two colours). Kept against a
proposal to skip them: *afuera*/*adentro* (used in Spain, normal with verbs of motion), *patear* (*patearse Madrid*),
*federal*.

The fill ran again on the same scratch database (as above, `enwiktionary-es-en` split in two): every text still has
at most four new words (a1-bar now *pide*, *pincho*, *poner*).

## Follow-ups (outside this pack)

- **`enwiktionary-es-en` does not seed on this branch.** The release pack has 128,087 gloss lines and the dictionary
  importer takes at most 100,000 (`maxGlossLines`, `server/internal/dict/glosses.go`), so `qinqin seed` stops at it
  (`want 1 to 100000 lines`). The fill check split it into two packs of 64,044 and 64,043 lines in the scratch
  directory; the pack build or the limit has to change before the packs are pinned.
- **`es-forms` has no line for *sus*.** *mis*, *tus*, *nuestros* lead to their word, *sus* does not, so the reader
  and the fill check count *sus* as a new word where *su* is reached (*a1-likes*). A form-index fix in
  `server/tools/spanishpacks`.
- **The reading lesson marks some reached words** whose first dictionary entry is a homograph of the reached one:
  *casa* (also a form of *casar*), *las*, *Encantada*, *Gracias* at the start of a sentence. The check's own reading
  counts them as met; the client's choice of entry is an engine matter, the same for every course.
- **The fill** (not changed here, as it changes every course): closed sets are spread over several units by quota
  (the numbers 16–29 and the months fall in "What I like" and "My day", after "Numbers and prices"), and *querer*
  comes in "My family", after the unit that teaches *quiero* (e > ie); the same follow-up as the Portuguese course's
  (keep a unit's grammar headword and closed sets in the unit that teaches them). The review adds: *un* falls in
  a1-numbers and *cómo* in a1-who, after the texts that use them; the nationalities taken off the skip list land in
  b1-travel, not with the others in a1-who. Once the articles go to a1-who, *una* and *unos* can leave the skip list.
- **`es-grammar`, reported speech in the past**: check that the lesson does not teach *el año siguiente* / *al día
  siguiente* as an automatic shift when the time is still ahead (the review's b1-news point).
- **Further review**: no separate pass by agents acting as native German editors was run in round 1 (teacher 2
  checked the German); one is still worth doing, and a person has not reviewed the course (`humanReviewed` false).

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of the Spanish of Spain, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/es-course.md` in the project files).

0 blocking, 2 minor fixed: the check “How do you write 16?” offered *diez y seis*, an old spelling the RAE still allows, so it had two right answers; the wrong option is now *dieziséis*. The English false-friends note now says *una carta* is not a card *such as a credit card* (a playing card is *una carta*).

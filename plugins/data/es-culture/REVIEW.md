# Spanish culture: review notes

`course.json` (a specialised course of 12 units in 3 sections: people, everyday life, the country) was written for
qinqin and **reviewed by agents acting as native-speaker teachers, not yet by a person**; the manifest's attribution
and notice say so. The owner reviews and corrects it later, in use. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Draft (the writer, 2026-12-24).** Sections, units, two notes per unit with examples and quick checks, build
   items and one reading text per unit (a first-person story, dialogues, a letter, an interview, a magazine survey,
   postcards, a quiz show), for learners at about A2–B1 in Spain, with explanations in English and German. Each unit
   lists its own words, looked up in the server's Spanish dictionary; twelve `es-grammar` lessons are reused, one per
   unit. 187 words, every one checked against a real fill (`TestSpecialCoursesRealFill`).
2. **Two teachers, independently**, with the whole course:
   - `es-teacher-1`: a native-speaker teacher of Spanish who checked the changeable facts on the web (Eurostat,
     Banco de España, the Sagrada Família, the surname laws, the PAU, the Feria de Abril dates) and read every word
     card.
   - `es-teacher-2`: a native Spanish teacher from Seville who teaches in Germany (Spanish, German, English), strict
     about natural spoken Spanish of Spain and Andalusian speech, and who also ran the gloss fill and read every card.
   They raised 59 items (31 and 28; 9 must-fix, the Cádiz «estái», the *táper* card and the surname law found by
   both).
3. **Adjudicator** (`es-adjudicator`: the director of studies at a Spanish language school in Salamanca), who decided
   every item: 54 applied (7 of them in another form, overlaps merged into one fix), 5 not changed (4 of them cards
   the teachers themselves called acceptable); the teachers' lists of missing topics are left for the owner. Changed
   facts were checked on the web first.

## What the review changed

- **Story errors.** cu-greetings: Lucía is a *compañera de clase* (classmate, Kommilitonin), not a flatmate, since the
  narrator goes home at the end. cu-regions: the Cádiz aunt no longer says «¿Qué tal estái?» (the written form of
  Chilean voseo, and a plural to one person); she now drops the final «s» and says «ustedes» to Elena and her cousins
  instead of «vosotros», which is what the note teaches about western Andalusia.
- **Facts made exact (checked on the web).** Surnames: parents could put the mother's surname first from 1999 (Ley
  40/1999); since 30 June 2017 the father's surname is no longer first by default, and the registry decides if the
  parents disagree. Sagrada Família: the Tower of Jesus Christ made it the tallest church in late 2025, and the tower
  was finished in 2026, a hundred years after Gaudí's death. The Feria de Abril is "usually two weeks after Easter
  (some years in early May)", as in 2025. Leaving home: Eurostat's 2025 figures (about 30 in Spain, 26 in the EU).
  School is compulsory from six to sixteen (not "the ESO is compulsory"). Most people live in flats "especially in
  cities". Lorca is "the best-known Spanish poet abroad". Maundy Thursday is a holiday in most regions, while Catalonia
  has Easter Monday; San Juan bonfires are big in Galicia too.
- **Variation added.** Reyes: many families also have Papá Noel on 25 December, and some regions have the Olentzero or
  the Tió. Ceceo beside seseo; Andalusian and Canarian Spanish as ways of speaking Spanish (loosely *dialectos*), while
  Catalan, Galician and Basque are languages, not dialects. La Rioja, Navarre, Aragón and Extremadura on the rough map.
  The kiss greeting: "many people start with the right cheek, but it varies".
- **Unnatural lines.** «Venid con hambre» (not «Traed solo hambre»); «Llévatelo: ¡a una abuela no se le dice que no!»
  (not «¡es un honor!»); «Si yo fuera tú, me lo apuntaría»; «soñar es gratis»; «oposiciones a profesora»; the
  grandmother's «¿Por Bizum?»; the build «El jueves es fiesta y hacemos puente» (the old «El jueves hacemos puente»
  made no sense); Tom's two lines at the end of cu-table merged into one, with «Ojalá pueda volver el verano que
  viene»; the grandmother in cu-family pinches a cheek rather than tugging an ear (the note teaches the ear tug as a
  birthday custom); the quiz presenter says «¡errar es humano!» after a wrong answer, where «no hay mal que por bien
  no venga» did not fit.
- **Translations and checks.** "There's building work going on at the cathedral"; „auf den Rücken klopfte“; the
  *te invito* check now has the bar context, so "Come to my party" is clearly wrong.
- **Small additions inside units.** *pagar a escote* (cu-table), *décimos* of the Christmas lottery (note and text),
  godparents at a christening (cu-family), video games and cards (el mus, el tute) at the weekend (cu-media), the
  *táper*/*fiambrera* leftovers custom (cu-home), *la basura orgánica* (cu-today).
- **Graded stories named** (the final titles of PR 967, one line each): «Las Fallas de Valencia» (cu-year, at the
  Fallas), «De viaje por Asturias» (cu-regions, the map), «Un año en Salamanca» (cu-work, university and Erasmus).
- **Word lists.** Swapped for cards that show the meant meaning: *táper* → *fiambrera* ("lunchbox"), *zapatilla* (a
  "(Catalonia) slipper" card) → *pantufla*, *Navidad* ("Nativity") → *Navidades*, *serie* → *serie de televisión*,
  *molino* → *molino de viento*, *orgánico* → *restos*, *compromiso* ("commitment") → *sonrisa*. *recoger* ("to pick
  up") moved from cu-home to cu-family, where it means picking a child up from school. cu-gestures: the A1 words
  *trece* and *amarillo* gave way to *espejo* and *corte de mangas*, and *mogollón* was added. Added *Papá Noel* and
  *pagar a escote*. *vacación* dropped. *excusa* and *dialecto* are now used in their units. 189 words, all found in
  the dictionary.
- **Word cards checked.** The real fill was run with `QINQIN_COURSE_GLOSSES=1` and all 189 gloss lines were read.
  Every card now shows the meaning the unit means. Some are loose but acceptable, and no better entry exists: *envase*
  ("bottle, jar"; the unit means packaging), *concurso* ("competition"; a TV quiz show), *disfraz* ("disguise";
  costume), *jornada* ("day"; the working day). *recreo* was tried in place of *vacación* but its card says only
  "recreation", so it was left off. (All of these now show the meant meaning: see "Word cards after contract 295".)
- **Not applied, and why.** Teacher 2's *El viernes hacemos puente* lost to teacher 1's wording, which keeps the
  note's Thursday holiday and is unambiguous. Teacher 2's *oiga*, *encantado* and *escalera* were not added: *oiga*
  and *encantado* belong to other units, and the ladder appears in the unit only in English. Teacher 2 would have left
  «no hay mal que por bien no venga» in the quiz; it was changed (see above), and the saying is still taught in the
  note.

## Word cards after contract 295

A listed word can now name its dictionary entry (`key`) and the meaning lessons show (`meaning`, English and German),
so the words that were held back for a misleading first gloss are listed again:

- Put back: *sobremesa* (cu-table; key `sobremesa|noun`, "after-meal chat at the table"), *compromiso* (cu-polite; key
  `compromiso|noun`, "prior engagement"), *táper* (cu-home, beside *fiambrera*; "plastic food box"), *instituto*
  ("secondary school"), *recreo* ("break (at school)"), *aprobar* ("to pass (an exam)"), *suspender* ("to fail (an
  exam)") and *oposición* ("public-service exam", used as *oposiciones*) in cu-work, *contenedor* (key
  `contenedor|noun`, "(rubbish) bin") and *orgánico* ("organic (waste)") in cu-today.
- Meanings added to words already listed whose card was loose: *jornada* ("working day"), *concurso* ("quiz show,
  game show"), *disfraz* ("costume"), *envase* ("packaging, container"), *restos* ("leftovers, food scraps").
- New example lines so each of these words has a Spanish line in its unit: «Lo siento, no puedo: ya tengo un
  compromiso.», «Mi hermano ha suspendido Física.», «Las cáscaras van al marrón, con la basura orgánica.»,
  «Pasapalabra es un concurso de la tele.», «En carnaval mucha gente lleva disfraz.».
- Still off the list: *vacaciones*, which is not an entry (only the singular *vacación* is, and a meaning cannot
  change the headword the card shows).
- 199 words; the gloss fill shows the course meaning (`[course] …`) for every word above, 0 unplaced.

## Left for the owner

The teachers' lists of what a learner would still miss, with a recommendation:

- **Yes, a new note:** the siesta as it is lived today (rare on workdays, real in summer and villages) together with
  bars as a social space (*la caña*, free tapas in Granada, Jaén or León, *el menú del día*, *el bar de abajo*), in
  cu-table or cu-media. Both teachers name these first.
- **Yes, one line each:** regional days in cu-year (Día de Andalucía 28 February, Diada 11 September, Día de Galicia 25
  July), described as holidays only; *vosotros* versus *ustedes* in Latin America in cu-regions; the *comunidad de
  vecinos* and the *portero* in cu-today.
- **Owner's call:** one neutral sentence on bullfighting beside San Fermín (it exists, opinion is divided, it varies by
  region); the Camino as something Spaniards walk too; religion today as everyday tradition (*hermandades*,
  *romerías*, el Rocío); Moros y Cristianos.
- **Later, if at all:** summer culture (*veranear*, *chiringuitos*, *el fresco*), *la quiniela* and the ONCE, pets in
  cities, older people's lives (*centros de mayores*, Imserso trips), TV and radio habits, and adult paperwork
  (*centro de salud*, *empadronarse*, the *gestoría*).
- `ATTRIBUTION.md` gives `sobremesa` as an example of a listed headword; since contract 295 it is listed (cu-table).

## Second teacher review (2026-12-29)

One fresh agent acting as a native teacher of the Spanish of Spain, who had not seen the material, read every item again for the owner's second review of all French, Italian, Spanish and Portuguese courses, grammar lessons and decks: the target language, the English and German explanations and translations, every check or distractor (exactly one right answer), the level and the facts. Blocking findings were fixed; minor ones were fixed where the reviewer was sure. The pack's version was raised so installed servers reimport it. The full log is kept with the project's review files (`second-review/es-culture.md` in the project files).

0 blocking, 2 minor fixed: *nadie se levanta con hambre* is now translated as nobody leaves the table hungry; the German regions note no longer reads as if the Pyrenees were known for jamón ibérico. Facts checked again, among them the Sagrada Família's full height (February 2026) and the *fregona*.

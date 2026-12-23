# Spanish course: review notes (#207)

`course.json` (a start section "Sounds and spelling" of 8 units, ≈ A1 11 units, ≈ A2 16 units, ≈ B1 15 units, 42
reading texts) was written for qinqin by an AI model (Claude, by Anthropic) acting as a native teacher of Spanish as a
foreign language from Spain. **It awaits its independent review** by agents acting as native-speaker teachers of the
Spanish of Spain and as native German editors (the run's orchestrator starts that review from the review packet; see
"Review" below), **and it is not yet reviewed by a person**; the manifest's attribution and notice say so, and
`humanReviewed` is false. The owner checks the first units in use. Licence: CC BY 4.0 (`LICENSE`).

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
4. **The skip list** (131 forms; below).
5. **The real fill**, run after each change until every text met the limit (below).

## The skip list

≈ B1 of `es-levels` is partly the next most frequent words of a subtitle corpus, and ≈ A1 names two inflected forms
of *un*. The fill leaves out 131 forms:

- *una*, *unos*: forms of *un*, which ≈ A1 already teaches (the form index leads them to it);
- vulgar or offensive words (*cagar*, *bastardo*, *maldito*, *prostituta* and others);
- fantasy and legend of the subtitle corpus (*vampiro*, *dragón*, *bruja*, *demonio*, *conde*, *princesa*, *espada*,
  *tesoro* and others);
- the war, crime and police drama of the subtitle corpus (*sargento*, *teniente*, *pistola*, *asesinato*,
  *secuestrar*, *rehén*, *forense*, *poli* and others);
- Latin American or foreign units (*camioneta*, *milla*, *cheque*, *cuán*);
- nationalities and religions the corpus ranks high (*judío*, *ruso*, *americano*, *papa* and others);
- a few film words and drinks (*whisky*, *ron*, *subtítulo*, *camarada*).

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
| ≈ A1 | 11 | 557 | 50–51 | 2 / 2 / 3 / 3 / 1 |
| ≈ A2 | 16 | 803 | 50–51 | 1 / 4 / 7 / 4 / 0 |
| ≈ B1 | 15 | 1171 | 78–79 | 1 / 6 / 0 / 5 / 3 |

2531 candidates, all placed (1872 by topic), none unplaced, every grammar point installed, **every text within four
new words**; most new words are names (*Lucía*, *Madrid*, *Toledo*, *Álvaro*) or the word the text is about
(*pincho*, *croquetas*, *catedral*, *atasco*, *lotería*, *flamenco*). To get there, *Madrid* and *García* came out of
two texts, *muertos de cansancio* became *muy cansados*, and *para sus hijos* became *para los niños* (below).

`bundled_test.go` checks the pack without a database: every `es-grammar` lesson of a level once in its section, a
text with English and German in every unit of ≈ A1–B1, every title, note and check in both languages.

## Review

Not done yet. The review packet (every unit with its themes, grammar lessons, filled words, its text in Spanish,
English and German, and the fill result) was written for the reviewers beside the worktree, not in git. As for the
Portuguese course, the review is to be done by two agents acting as native teachers of the Spanish of Spain (one
strict about Castilian usage, *vosotros*, *leísmo* and register, one who teaches German- and English-speaking adults
and checks the translations and the sound explanations), two acting as native German editors, and an adjudicator who
decides every point with exact texts; the builder then applies the decisions and runs the course checks and the fill
again. This section records the rounds once they are done.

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
  (keep a unit's grammar headword and closed sets in the unit that teaches them).

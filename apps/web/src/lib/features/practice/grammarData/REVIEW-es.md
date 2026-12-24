# Spanish grammar drills: review notes (#207, Spanish plan S6)

`es.json` holds the project's part of the three Spanish drills of Practice (Noun gender, Plurals, Verb forms) for the
Spanish of Spain: each gender's definite articles, the tenses the verb drill asks with one person cue per tense and
person, and the skip lists. The words, their genders, plurals, tables and meanings are not in it: the drills read them
from the installed `es-words` and meaning packs (Wiktionary via kaikki.org, CC BY-SA 4.0). Licence: CC BY-SA 4.0
(`NOTICE`).

**Status: reviewed by agents, round 1.** The file was written for qinqin, checked against real data and reviewed by
two agents acting as native teachers of the Spanish of Spain and an adjudicator (round 1 below), not yet by a person
(`humanReviewed: false`). The review follows the Portuguese one (`REVIEW-pt.md`).

## How the file was made

Samples from the drill code itself (`genderItems`, `pluralItems`, `verbFormItems`) on an es-words build of the
`spanishpacks` tool (128,577 entries, English meanings from `enwiktionary-es-en`) and the `es-frequency` list: every
noun and verb among the 8,000 most frequent words (Latin American entries left out, as a learner of Spain's Spanish
rarely studies them): 4,512 gender questions, 556 plural questions and 1,549 verbs.

- **Articles**: `m` el, los; `f` la, las.
- **Persons**: yo, tú, él, nosotros, vosotros, ellos (`1s` … `3p`): vosotros is the plural you of Spain and is asked,
  unlike Portuguese vós. The cue is the bare pronoun with a gap (`vosotros ___`), as `pt.json` after the Portuguese
  teachers' round 1: frames with a time adverb (`Normalmente yo ___ a las ocho.`, `Ayer yo ___.`,
  `De niño yo ___.`) make non-sentences for copulas, auxiliaries and verbs that need a complement (`Normalmente yo
soy a las ocho.`, `Ayer yo puse.`) and false ones for event verbs, since one frame serves every verb. The tense is
  named above the cue with its Spanish name (presente, pretérito indefinido, pretérito imperfecto).
- **Tenses**: the present, the preterite (indefinido) and the imperfect. Not the pretérito perfecto (he hablado: a
  compound form the tables do not hold).
- **Feminine nouns that take el** (el agua, el águila, el hacha, el aula, el arma, el alma, el hambre): never asked.
  The code leaves out every feminine noun whose IPA reading begins with a stressed a (`/ˈaɡwa/`; without IPA, a
  written á or há), in the gender and the plural drill; the common ones are in the `genders` skip list as well. The
  data sample found 28 such entries among the frequent words (also área, ala, ave, hada, alma, ancla, alga, asma,
  aula, acta, alba, arca, aria, aura, ansia).
- **Gender skips** (266 before round 1, 297 after; by rule and by hand): plural forms the dictionary lists as nouns (piernas, letras, flores,
  gafas, vacaciones' singular vacación), infinitives used as nouns (el comer, el andar; kept: el ser, el poder, el
  deber, el placer, el amanecer, el atardecer, el anochecer), numerals, letters and note names (la be, la ese, el mi),
  function words and adverbs also listed as nouns (el no, el sí, la nada, el bien, el algo, el cómo), odd senses of
  adjectives (el guapo "arrowroot", el bonito "tuna", el ante "elk"), abbreviations, vulgar words, and homograph
  entries with a wrong or unhelpful gender by `word:gender` (el mano "bro" of Latin America, el cabeza "dude",
  la mayor "mainsail", la par, el corona "corona virus", el barba, el moto "milestone", el mañana "the future").
- **Plurals**: the drill asks a noun ending in a consonant (not -s, -x) whose plural changes a letter or an accent:
  -z (luz, luces), an accented last syllable before -n (canción, canciones; the sample is mostly -ión), an unaccented
  -n of a word stressed on its next-to-last syllable (examen, exámenes; imagen, origen, crimen, volumen) and a written
  accent kept before the ending (árbol, árboles; cárcel, ángel, móvil, césped, líder). The wrong choices add -es or -s
  to the word as written and without its accents. A noun whose plural is just -es (ciudad, tren, papel) or -s gives
  fewer than three choices and is not asked. Skips (29 before round 1, 34 after): loanwords and names (lord, lady, hockey, récord, sándwich,
  jersey, cómic, newton, klingon, currículum, nobel, esmoquin), proper names in lower case (ramón, simón, martín, adán,
  satán, tarzán, napoleón, césar), rare or plural-only words (vacación, carmen, val, fez, común), numerals (diez) and
  an offensive word.
- **Verb skips** (82 before round 1, 93 after): verbs said of no person (llover, nevar, granizar, tronar, amanecer, anochecer, atardecer,
  haber, acontecer, ocurrir, suceder, atañer, concernir, soler), verbs like gustar whose yo form misleads a beginner
  (gustar, encantar, doler, apetecer, importar, interesar, preocupar, molar, agradar, resultar, durar, costar,
  bastar, sobrar …), verbs used only or mostly with a pronoun (quejar, atrever, arrepentir, suicidar, equivocar,
  enterar, comportar, fugar, desmayar, burlar, divorciar, casar, enamorar, acostumbrar …), homograph verbs matched
  from a noun or adjective (militar, solar, pilar, normar, nuclear, placer, portar …) and vulgar verbs.

## Open points for the teachers (round 1)

1. The bare person cue against sentence frames per tense (see Persons): keep the cue, or name frames that work for
   every verb?
2. `él ___` for the third person singular (not `usted`, not `él/ella`), and `ellos ___` for the plural.
3. The verb skip list: too strict or too loose (importar, interesar, costar, divorciar, casar, enamorar, acostumbrar
   each have an ordinary transitive use)?
4. The gender skips by hand: entries whose gender is right but whose first meaning is Latin American or odd (la papa
   "potato", el carro, el chino senses, la india "female equivalent") stay; should a word of Latin America be left out
   of the drills altogether (an entry `variety: LatAm` is studied only if the learner adds it)?
5. The plural drill's wrong choices: are luzs, cancións and examens plausible enough as learner errors, or should the
   drill offer only the accent errors (canciónes, examenes, arboles) and the -zes/-ces pair?
6. Nouns whose plural is just -es (ciudad, ciudades) are not asked: add a fourth rule (a written accent dropped by
   mistake, or -s for -es) to ask them, or leave the consonant rule to the cards?
7. The future subjunctive on the word page is marked "archaic"; should it be folded like Portuguese vós?

## Rounds

### Round 1

Material: the design and the lists the drill code wrote from the real packs (es-words, enwiktionary-es-en, es-levels):
every gender question of the ≈ A1–B1 nouns (1,204), every plural question of the ≈ A1–B2 nouns (311), the right forms
of the ≈ A1–B1 verbs for the six persons in the three tenses (627 verbs, 11,286 questions) and the level words left
out. The review files are kept outside the repository (`es-drills/round1/`: design, samples, the two reviews, the
adjudication).

- `teacher-1`: Madrid, twenty years teaching adults, strict about the norm (RAE/ASALE, Plan curricular del Instituto
  Cervantes): 15 blocking, 64 minor findings.
- `teacher-2`: Seville, fifteen years teaching English and German speakers, writes practice materials: 15 blocking,
  42 minor findings.
- `adjudicator`: head of a Spanish department in Madrid and the drills' maintainer; decided every finding.

Both found **no wrong verb form, no wrong right plural and no wrong choice that is in fact accepted** (the 2010
spellings rio, crio, guio, hui stay). Every blocking finding was a wrong article for Spain, a noun with both articles
or a gloss teaching a wrong meaning. Decided and applied:

- **Kept**: the bare person cue with `él ___`, `ellos ___` and `vosotros ___`; the present, indefinido and
  imperfecto; the stressed-a rule; Latin American words stay (the problem is the gloss, not the word). The verb
  drill's description now says once that the él form serves ella and usted, the ellos form ellas and ustedes.
- **Glosses**: a drill shows, for Spanish, the first meaning not labelled archaic, obsolete or dated or as Latin
  America's or one of its countries' (unless the label names Spain too), and the first one when every meaning is
  labelled (`drillGloss`, romance.ts; Portuguese and Russian unchanged). curar shows "to cure, heal"; tomar stays
  asked without "chiefly Latin America". Verbs whose wrong first meaning carries no label (callar "to calm", confiar
  "to reassure", fastidiar "to cloy") and novia (its only meaning: an El Salvador sweet roll) are skipped until a
  gloss override exists.
- **Both articles for a person**: a masculine noun whose feminine forms name the word itself (cliente: cliente,
  clienta) is not asked (`takesBothArticles`, Spanish only): cliente, líder, asistente, teniente, miembro, jefe,
  coronel (and secretario, a data oddity). By name too: guardia, policía, presidente.
- **Gender skips added**: the twelve months (no article: en julio), pijama:f (el pijama in Spain), disco:f (the word
  studied is el disco), vale (the interjection), embargo and bordo (sin embargo, a bordo), franco, don (a title),
  media:f, teta, nena, prostituta. `cuarto` is no longer skipped (every noun cuarto is masculine).
- **Plurals**: the plain -s form (luzs, cancións) is offered only when the -es forms leave fewer than three choices
  (lápiz, raíz, maíz, régimen lose it); suéter, ajedrez, compasión, desesperación, perfección skipped.
- **Verb skips added**: graduar and referir (pronominal in use), callar, confiar, fastidiar, picar (gustar-type
  gloss), latir, arder, surgir, pudrir (said of things), reportar (anglicism in Spain), violar. `parir` is no
  longer skipped (the ordinary verb, not vulgar).
- **Rejected**: negro (the gloss is the colour), orden, frente, modelo (right with the gloss shown), acordar,
  marchar, duchar, afeitar (right forms and glosses; see the pronominal frame), faltar, the other abstract -ión
  nouns, the other crime verbs, and an ending rule for person nouns (no data says which nouns name persons).

After round 1 the drill code asks 1,169 of those nouns by gender, 306 plurals and 615 verbs (11,070 questions).

Follow-ups:

1. A pronominal frame (`yo me ___`, `tú te ___` …) for verbs learnt with se (acostarse, levantarse, ducharse,
   marcharse …); then reconsider graduar and referir.
2. A per-word gloss override for the off-sense first meanings (tienda "tent", piso "floor", bolso "purse", ruta
   "highway", venir's sense heading, probar "to prove", encontrar "to meet" …); then ask novia, callar, confiar,
   fastidiar and picar again and give tomar "to take; to have".
3. Data: el color (marked common), el vídeo (no gender) and explotar (an incomplete table) should be asked.
4. Level matching: a level word is matched to its first entry, so café, mañana, tarde and chico reach the drills as an
   adjective or adverb; match the first noun entry for nouns, and list every level word left out with its reason
   (server level import and the sample script, not the drill code).
5. A participle drill for the pretérito perfecto (hecho, dicho, visto, puesto …); the future and conditional at B1.
6. Word page: fold the future subjunctive (and any voseo form) as Portuguese vós is folded; the page folds persons
   only today.
7. A line on the 2010 spellings (crio, guio, rio without an accent) in the explanation.

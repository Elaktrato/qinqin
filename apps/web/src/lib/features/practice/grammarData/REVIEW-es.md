# Spanish grammar drills: review notes (#207, Spanish plan S6)

`es.json` holds the project's part of the three Spanish drills of Practice (Noun gender, Plurals, Verb forms) for the
Spanish of Spain: each gender's definite articles, the tenses the verb drill asks with one person cue per tense and
person, and the skip lists. The words, their genders, plurals, tables and meanings are not in it: the drills read them
from the installed `es-words` and meaning packs (Wiktionary via kaikki.org, CC BY-SA 4.0). Licence: CC BY 4.0
(`NOTICE`).

**Status: awaiting teacher review.** The file was written for qinqin and checked against real data, but no agent
acting as a native teacher of the Spanish of Spain, and no person, has reviewed it yet (`humanReviewed: false`). The
review follows the Portuguese one (`REVIEW-pt.md`): two teachers and an adjudicator on the design and on samples the
drill code writes from the real packs; its rounds go below.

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
- **Gender skips** (266, by rule and by hand): plural forms the dictionary lists as nouns (piernas, letras, flores,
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
  fewer than three choices and is not asked. Skips (29): loanwords and names (lord, lady, hockey, récord, sándwich,
  jersey, cómic, newton, klingon, currículum, nobel, esmoquin), proper names in lower case (ramón, simón, martín, adán,
  satán, tarzán, napoleón, césar), rare or plural-only words (vacación, carmen, val, fez, común), numerals (diez) and
  an offensive word.
- **Verb skips** (82): verbs said of no person (llover, nevar, granizar, tronar, amanecer, anochecer, atardecer,
  haber, acontecer, ocurrir, suceder, atañer, concernir, soler), verbs like gustar whose yo form misleads a beginner
  (gustar, encantar, doler, apetecer, importar, interesar, preocupar, molar, agradar, resultar, durar, costar,
  bastar, sobrar …), verbs used only or mostly with a pronoun (quejar, atrever, arrepentir, suicidar, equivocar,
  enterar, comportar, fugar, desmayar, burlar, divorciar, casar, enamorar, acostumbrar …), homograph verbs matched
  from a noun or adjective (militar, solar, pilar, normar, nuclear, placer, portar …) and vulgar verbs.

## Open points for the teachers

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

(none yet)

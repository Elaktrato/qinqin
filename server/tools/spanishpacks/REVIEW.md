# Spanish packs: teacher review (Spanish plan S2, #207)

The packs' reviews by agents acting as teachers of the Spanish of Spain, not yet by a person. The frequency and level
rounds are in `server/tools/ptfrequency/REVIEW.md` ("es-frequency and es-levels"), the sentence rounds in
`server/tools/tatoeba/REVIEW-es.md`.

## Fill round 1 (2026-12-23): the German meanings filled from German Wiktionary's translation tables

The first CI build (run 51305655591) filled 19,224 Spanish words with German meanings. A bilingual teacher (German
first language) read the held group (54 words with only Latin American meanings), the "read:" groups (possible Latin
American sense 621, unknown qualifier 191, colloquial 115, mixed register 15) and the 300 most frequent filled words,
and wrote 199 lines of `fill-checks.tsv`: the main meaning in Spain first (*noticia*: Nachricht; *intentar*:
versuchen), Latin American senses labelled (*carro*: Auto; *celular*, *pasaje*, *boleto*, *departamento*), and wrong,
obsolete, Austrian, Swiss or dialect words dropped (*venir*: ausbleiben; *tronar*: thronen; hackeln, sekkieren). Seventy
words whose every filled meaning was wrong keep no German meaning (first `-`): among them *muy* (hoch, hellauf),
*ustedes* (only "ihr"; Spain's *ustedes* is the polite plural), *pitar* (rauchen), *urna* (Sarg).

Still missing a correct German meaning, because the tables offer none: *en*, *muy*, *olvidar* (only verlernen), *quién*
(only wen). The fill can only reorder, label or drop what the tables give; a meaning added by hand goes into
`gloss-overrides.tsv` (below).

## Starter and decks review (2026-12-23): the meaning fixes, `gloss-overrides.tsv`

Two agents acting as teachers of the Spanish of Spain (`es-teacher-1` from Salamanca; `es-teacher-2` from Madrid,
German-speaking) and an adjudicator read the Starter set and the theme decks with the first English and German meanings
their cards show (`server/internal/starter/sets/REVIEW.md` "Spanish (#207)", `plugins/data/es-decks/REVIEW.md`). The
meaning fixes they decided are the 339 lines of `gloss-overrides.tsv`, which `build` applies to the meaning packs
(`--gloss-overrides`, the Portuguese file's format and code, now `tools/internal/packkit`): vulgar and slang senses of
beginner words removed where regional or marginal and labelled where they are Spain's usage, Latin American senses
labelled, the sense a card teaches put first, definitions before the word dropped, and missing German meanings added
(many deck words had none). Every line was checked against the release packs of 2026-12-23: all 339 apply (en 103,
de 236). REPORT.md lists a line that finds no gloss after a new extract.

Follow-ups the adjudicator named, beyond these words (not yet done):

1. **Archaic participles in the conjugation tables**: escribir offers *escripto* beside *escrito* (Starter S101). Scan
   the tables for verbs with two participles and keep the modern one (escrito, roto, visto, puesto), keeping the real
   doubles (frito/freído, impreso/imprimido, provisto/proveído). Resolved: "Follow-ups round 1" below.
2. **Wiktionary markup in German meanings**: `[1]` cross-references, `^([2])` footnotes, „Koseformen zu [1]“; strip
   them in the build.
3. **A definition before the word in German meanings** („Kardinalzahl zwischen 1 und 3; drei“, months, weekdays,
   „Person, die lehrt; Lehrer“): fixed here only for the words reviewed; a build rule should drop a leading definition
   when the word follows.
4. **Deck words with no German meaning**: added by hand here, which does not scale; a check that every deck word has
   one.
5. **Wrong or missing region labels in the German pack** („(Spanien) Natel“; Butter for manteca and Sahne for crema
   unlabelled).
6. **Austrian or regional German words** (Geldbörsl, Börsl, Obers, Binokel): prefer Germany's standard word.

## Follow-ups round 1 (2026-12-23): object pronouns, me, the participles of the Americas, German meanings

Checked against the release packs of 2026-12-23 and a build of the same day's English and German extracts (without the
fill's extracts).

- **Object and reflexive pronouns** (*lo*, *la*, *los*, *las*, *les*, *me*, *te*, *nos*, *os*): English Wiktionary
  writes their senses as forms of the subject pronoun ("accusative of él and usted; him, you (formal), it", "(personal)
  dative of yo: to me"), so the build left them out: *lo*, *les* and *os* had no pronoun entry (only *lo|article*,
  *les|article*, *os|interjection*), and *me*, *te*, *nos*, *la*, *los*, *las* kept only their other senses (*me*: the
  Latin American expletive). An "accusative / dative / reflexive (and …) of" sense of a pronoun is now a meaning of the
  word (`pronounFormRe`), as the neuter and prepositional forms were; the form index still leads them to the subject
  pronoun. *le* and *se* were already whole.
- **me**: its first meaning is "me (direct/indirect object), myself", German „mich, mir“ (`gloss-overrides.tsv`); the
  object pronouns have German meanings (`pron:` lines; *le* „ihm, ihr; (höflich) Ihnen“ before the leísmo „ihn“).
- **Participles of the Americas** (follow-up 1): *escripto* is not tagged archaic but Argentina and Uruguay, like
  *descripto*, *inscripto*, *suscripto* and the other -scribir verbs, and Uruguay's *pago* and *apago*
  (pagar, apagar and their compounds); *erro* beside *yerro* (errar) likewise. The tables leave out a form of the
  Americas only, as they leave out voseo's (178 forms in the build, 29 verbs' second participle); the form index keeps
  them for a reader of Argentine text. Archaic, obsolete and dialectal forms were left out
  already. Kept, untagged doubles: freído/frito, imprimido/impreso, proveído/provisto, elegido/electo,
  bendecido/bendito, maldecido/maldito (with their compounds). *llamar al pan, pan, y al vino, vino* shows "pan, vino"
  as participles (a source table of a phrase), not fixed here.
- **German meanings** (fill round 1's four, and a scan): *en* „in, an, auf“ before the fill's „auf“, *muy* „sehr“,
  *olvidar* „vergessen“ before „verlernen“, *quién* „wer?, wen?, wem?“. Of the 1,362 ≈ A1–A2 words of es-levels, 87
  had no German meaning in the release packs (articles, possessives, pronouns, apocopic forms such as *buen*, *gran*,
  *primer*, ordinals, reflexive verbs such as *alegrar*, *enfadar*, *mudar*, and *palabra*, *edad*, *idioma*, *madera*,
  *tos*, *microondas*…); each has a `levels:` "+" line, written by an agent acting as a native German-speaking teacher
  of Spanish, short dictionary glosses with the use a learner needs („(enfadarse) sich ärgern“). With them every
  ≈ A1–A2 word has a German meaning. 113 lines added (en 1, de 112).
- **Tatoeba notice**: the sentence packs' notice and ATTRIBUTION.md said "a English translation" for every filed
  language (Spanish, Portuguese, Russian, Lithuanian, Korean, Malay); now "an English" (`tools/tatoeba` `withArticle`).

## Follow-ups round 2 (2026-12-24): new-learner test

A test as a new learner on a Spanish-only server found:

- **IPA of one region.** el showed /eɾ/ and estar an aspirated Andalusian transcription, because a sound tagged with
  a region of Spain counted as Spain's. `spainIPA` now leaves out sounds of one region (Andalusia, Southern-Spain …),
  dialectal ones and the "[…]" placeholder: el /el/, estar /esˈtaɾ/ (`ipa_test.go`).
- **Rare meanings on A1–A2 cards** (mayo "maypole", bicicleta a football move, abuelo "loose tufts of hair"). The
  3,954 senses of the 679 ≈A1–A2 words that have three or more were read by four teacher agents (one batch each), who
  proposed 475 drops (obscure, archaic, jargon, folk customs, rare slang). A second teacher undid 8 (levantar 19,
  número 5, jardín 4, huevo 7, entrar 12, centro 7, ventana 5, ir 15). The other 467 glosses are `-` lines marked
  "S-levels". No sense 1 was dropped and every entry keeps a meaning.
- **lo** had only its article sense: fixed by round 1's object pronouns.

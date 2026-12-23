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
   doubles (frito/freído, impreso/imprimido, provisto/proveído). The build has no override for table forms yet.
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

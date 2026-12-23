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
(only wen). The fill can only reorder, label or drop what the tables give; adding a meaning by hand needs a new
override file (follow-up).

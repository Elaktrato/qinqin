# es-sentences-tatoeba: teacher review (Spanish plan S4, #207)

The Spanish of Spain is taught (owner, 2026-12-23). Tatoeba has one code (spa) for the Spanish of Spain and of Latin
America, so `go run ./tools/tatoeba spanish` drops, with rules.json's `spanish` section, the sentences:

- tagged Latin American Spanish (`brazilTags`: a country of the Americas, voseo), unless also tagged Spanish of Spain
  (`keepTags`);
- with a word all of whose es-words entries are Latin American (variety `LatAm`: *computadora*) or a spelling no
  longer used (variety `old`), or on `brazilianWords` (*vos*, *celular*, *carro*, *jugo*...);
- with a phrase on the list (*qué onda*, *ahorita*, *no más*).

A sentence with *ustedes* is kept but comes after the others of its word (`rankLower`): Spain says *vosotros* among
friends, but *ustedes* is also its polite plural. The progressive, pronoun-position and context rules of the Portuguese
filter do not apply (the spanish section may not name them).

What the filter cannot see (a Latin American usage of a common word, *coger*-free Mexican slang, the perfect/preterite
split) is the teacher review's to find: skip-es.tsv, from review-es.tsv of a spanish-packs run, and the dropped list
variety-es.tsv to check the filter is not too strict. The report lists the tags that may name a variety, to check
`keepTags` and `brazilTags` against the real export.

## Rules round 0 (2026-12-23): the builder's first values

First lists by the builder, before any review: the tags of the main Latin American varieties and of Spain as Tatoeba
users write them in English and Spanish, twelve words, three phrases and *ustedes*. *manejar*, *pararse*, *lindo* and
*plata* were left off `brazilianWords` (each has a common meaning in Spain).

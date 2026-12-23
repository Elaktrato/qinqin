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

## Builder pass (2026-12-23): the first CI build (run 51307770850)

45,086 sentences under 15,960 words (English) and 26,084 under 10,567 (German). The filter dropped 961 tagged Latin
American (voseo 841, Mexican Spanish 170), 1,774 with a Latin American word (vos, carro, jugo, celular, boleto) and 925
for a spelling no longer used, almost all *sólo*. Changes:

- *sólo* and the accented demonstratives (*éste*, *ése*, *aquél*...) are `neverMarkers`: Spain still writes them, and
  they are no sign of Latin American Spanish.
- *herir*, *arrojar*, *cabello*, *demorar* were Latin American in es-words: wiktextract copies a head label such as
  "colloquially chiefly Latam" or "Latin America or formal" onto every sense. spanishpacks now drops the Americas tags
  when the head label names them only as a preference.
- 41% of the words were not filed as forms of several words: mostly function words with a letter's name or an
  interjection beside them (*de*, *a*, *la*, *que*, *es*: *e* or *ser*). `preferPos` breaks such a tie by part of
  speech (conjunction, preposition, article, pronoun, determiner, verb, adverb, adjective, noun, numeral,
  interjection) when one reading alone has the first. Two verbs (*fue*: *ir*, *ser*) stay unfiled.
- Words with two entries of one part of speech (*gato*, *mano*, *parte*, *cabeza*: other etymologies) were not filed:
  `firstHomograph` files them under the first entry.

Still to do: the teacher review of review-es.tsv (the sentences of the 1,500 most frequent words) on the next build.

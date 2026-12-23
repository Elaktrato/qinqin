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

## Sentence round 1 (2026-12-23): run 51312264772, first half of the sample

Four agents acting as native Spanish teachers from Madrid read the first half of review-es.tsv (6,418 sentence lines,
about the 750 most frequent words). 1,159 lines went into `skip-es.tsv`: 306 for the sentence or a translation
(voseo forms such as *sos*, *tenés*, *mirá*; Latin American words such as *auto*, *manejar*, *extrañar* for "miss";
calques; missing accents; wrong translations) and the rest for a sentence filed under the wrong word.

That last group showed a filing fault more than bad sentences: the lemma spelled like the word won every tie (*son*
under the noun, not *ser*; *la* and *los* always the article; *trabajo*, *mira*, *espera* always the noun), and
`preferPos` put adjectives before nouns (*padre*, *pueblo*, *señor* under rare adjectives). So the Spanish rules now
use the Portuguese context rule (context.go): a verb form spelled like another word is told by the word before it
(*ellos son*, *mi trabajo*, *he ido*); *lo*, *la*, *los*, *las* by the word after them (`articleOrPronoun`: *la veo*,
*la casa*); `preferReadings` names the reading of frequent words when nothing tells (*son*: *ser*; *más*: the
adverb; *vale*: the interjection; *padre*, *pueblo*: the noun). The skip lines whose sentence is
no longer filed under their key match nothing and are dropped after the next build.

## Sentence round 2 (2026-12-23): run 51319191074, the rest of the sample

Eight agents read the 8,402 lines of review-es.tsv that round 1 had not seen (the second half, and what the new filing
put under the reviewed words). 1,002 more lines went into `skip-es.tsv`; the 767 round 1 lines whose sentence was no
longer filed under their key were dropped. The new filing had fixed *son*, *la*, *lo*, *trabajo*, but putting nouns
before adjectives had moved ordinary adjectives under rare noun entries (*grande*, *joven*, *azul*, *real*), and
adverbs before adjectives put *normal*, *bonito*, *caro* under adverbs. `preferPos` now has adjectives before adverbs
and nouns, and `preferReadings` names the noun for the nouns with a rare adjective entry (*padre*, *pueblo*, *señor*,
*amigo*, 85 words in all). The skip lines filed under a key the next build no longer uses match nothing there.

Left for a later round (not blocking): voseo and Latin American words the variety filter does not know yet (*auto*,
*manejar*, *lentes* are now skip lines; a later rules round can turn them into `brazilianWords`).

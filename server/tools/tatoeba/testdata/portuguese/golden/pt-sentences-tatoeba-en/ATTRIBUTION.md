# Tatoeba European Portuguese sentences with English translations

European Portuguese example sentences with English translations from
Tatoeba (https://tatoeba.org), a collection of sentences and translations
written by its contributors.

- Licence: sentence text CC BY 2.0 FR
  (https://creativecommons.org/licenses/by/2.0/fr/); sentences Tatoeba also
  releases under CC0 1.0 are marked "CC0 1.0" in credits.tsv. See LICENSE.
- Owners: the app shows, under every Tatoeba sentence, "Tatoeba · <owner>"
  linked to the sentence's page on Tatoeba; the pack carries them on every
  sentence of sentences.json ("id" and "by": its Tatoeba id and owner; "tid" and
  "tby": the id and owner of its translation), so they are available offline.
  credits.tsv lists every sentence of this pack with its Tatoeba id, page
  (https://tatoeba.org/en/sentences/show/<id>), licence and owner (the Tatoeba
  username listed for it), and the same for its translation.
- Filing: the sentences are filed under the words of pt-words fixture
  through the form index pt-forms fixture (English and German Wiktionary via
  kaikki.org, CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/),
  by each entry's key; words joined to pronouns by a hyphen (chama-se) are led
  to their verb by qinqin's pt-lemma rules (CC BY-SA 4.0).
- Source: Tatoeba's files downloaded on 2026-12-22 by the
  portuguese-packs workflow (their URLs, sizes and SHA-256 are in that run's
  summary).
- Licence check: Tatoeba's downloads page as read on 2026-12-22:
  These files are released under CC BY 2.0 FR. A part of our sentences are also available under CC0 1.0.
- Changes: qinqin's tool server/tools/tatoeba selected the sentences with
  rules.json (SHA-256 8c77a1efb21f7043217ced6fd3a12de21f00c8af23fd4c1712c780f992659386): only sentences with an English
  translation; orphaned, flagged, negatively reviewed, deny-listed,
  near-duplicate and too short or long (over 200 characters)
  sentences dropped, and those with a word the form index does not know.
  Tatoeba has one code for the Portuguese of Portugal and of Brazil, so a
  variety filter dropped the sentences tagged Brazilian Portuguese and those
  with a Brazilian word or spelling, a spelling from before 1990 or without
  its accent, the progressive with a gerund, a pronoun before the verb at the start of a
  sentence or a phrase that agents acting as native-speaker teachers of
  European Portuguese listed as Brazilian. At most 5 sentences
  per word: first those without a usage less common in Portugal (você, em
  um, colocar), then the shortest. A word that could be a form of several dictionary
  words, or of a word with several entries of its part of speech, is not
  filed. The sentences of the skip list (server/tools/tatoeba/skip-pt.tsv,
  SHA-256 43e3f8126ef322ceaac4ee49292beeacf94ef68be33e80e1f3c586ec6135c880, 3 lines), which a review by agents acting
  as native-speaker teachers of European Portuguese found Brazilian,
  unnatural, wrong or unsuitable, are left out; no person has reviewed them
  yet. The selection and the filing were made by a program and may contain
  errors.
- Contents: 45 sentences under 64 words.

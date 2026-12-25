# Tatoeba English sentences with Croatian translations

English example sentences with Croatian translations from Tatoeba
(https://tatoeba.org), a collection of sentences and translations written by
its contributors.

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
- Filing: the sentences are filed under the words of en-words fixture
  through the form index en-forms fixture (English Wiktionary via kaikki.org,
  CC BY-SA 4.0, https://creativecommons.org/licenses/by-sa/4.0/), by each
  entry's key.
- Source: Tatoeba's files downloaded on 2026-12-25 by the english-packs
  workflow (their URLs, sizes and SHA-256 are in that run's summary).
- Licence check: Tatoeba's downloads page as read on 2026-12-25:
  These files are released under CC BY 2.0 FR. A part of our sentences are also available under CC0 1.0.
- Changes: qinqin's tool server/tools/tatoeba selected the sentences with
  rules.json (SHA-256 f68c9cd13f23f4002b2c7839e265de201dac06ef059b86624a99ffda82ce5398): only sentences with a Croatian
  translation; orphaned, flagged, negatively reviewed, deny-listed,
  near-duplicate and too short or long (over 200 characters)
  sentences dropped, and those with a word the form index does not know; at
  most 5 sentences per word, shortest first. A word that could be
  a form of several dictionary words, or of a word with several entries of
  its part of speech, is filed under the one the rules in
  server/tools/tatoeba/rules.json name (a part-of-speech order, named readings
  and lemmas), or not at all. The sentences of the skip list
  (server/tools/tatoeba/skip-en.tsv, SHA-256 d7b36312830d9296cec279cd84dd3dc975b5cd1c014d02ad9b667ec41e0ae467, 1 lines,
  each with its reason) are left out; no person has reviewed the sentences. The selection and
  the filing were made by a program and may contain errors.
- Contents: 2 sentences under 10 words.

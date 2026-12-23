# Tatoeba Lithuanian sentences with English translations

Lithuanian example sentences with English translations from Tatoeba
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
- Filing: the sentences are filed under the words of lt-words fixture and lt-words-ai fixture
  through the form index lt-forms fixture and lt-forms-ai fixture (lt-words and lt-forms: English and German
  Wiktionary via kaikki.org; lt-words-ai and lt-forms-ai, when given: written
  by an AI model for qinqin; all CC BY-SA 4.0,
  https://creativecommons.org/licenses/by-sa/4.0/), by each entry's key; a
  group's reading is its entry's accented form.
- Source: Tatoeba's files downloaded on 2026-12-23 by the
  lithuanian-packs workflow (their URLs, sizes and SHA-256 are in that run's
  summary).
- Licence check: Tatoeba's downloads page as read on 2026-12-23:
  These files are released under CC BY 2.0 FR. A part of our sentences are also available under CC0 1.0.
- Changes: qinqin's tool server/tools/tatoeba selected the sentences with
  rules.json (SHA-256 5da4f4a130ca03904b672e2ad3ca7311e68745cb694950b281cfe0314014bfdf): only sentences with a English
  translation; orphaned, flagged, negatively reviewed, deny-listed,
  near-duplicate and too short or long (over 200 characters)
  sentences dropped, and those with a word the form index does not know; at
  most 5 sentences per word, shortest first. A word that could be
  a form of several dictionary words, or of a word with several entries of
  its part of speech, is not filed. The sentences of the skip list
  (server/tools/tatoeba/skip-lt.tsv, SHA-256 82771881a1b674df19d5c6be8731ef8673cae7998a84f43babcdaabdaa29ce3d, 1 lines),
  which a review by agents acting as native-speaker teachers of Lithuanian
  found unnatural, wrong or unsuitable, are left out; no person has reviewed
  them yet. The selection and
  the filing were made by a program and may contain errors.
- Contents: 8 sentences under 13 words.

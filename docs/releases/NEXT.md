# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut.

## Upgrading

- Migration 065 adds the search index of the learners' own texts (#308). The first start after the upgrade indexes
  every journal entry, library book, note and own sentence in the background; the database grows by about three to
  five times the indexed text.

## New

- **Character origins** (#230): the entry page of a hanzi or kanji, and a course lesson's character card, show how
  the character's shape came about — its kind (pictogram, phono-semantic compound, …), its parts with their roles
  (meaning, sound) linked to their own entries, and Wiktionary's explanation, credited and linked (CC BY-SA 4.0); a
  simplified character without its own origin shows its traditional form's. New pack type `origins` (uploadable),
  routes `GET /api/entries/{id}/origin` and `GET /api/origin-packs` (contract 74). The data pack is generated from
  Wiktionary on a maintainer's machine; until it is installed nothing is shown.
- **Wiktionary converter** (#202, maintainers): `server/tools/wiktionary` turns kaikki.org extracts of English
  Wiktionary into packs: the character origins for #230 (`han-origins-wiktionary`, CC BY-SA 4.0, generated once the
  owner pins the Chinese extract) and, for local use, a dictionary from any language. The origin record is contract 74.
- **Find a character by drawing it** (#70): Search → Draw a character, in any stroke order; results follow every stroke
  and open the entry. Dictation cards can be answered by hand (**Write by hand**). New public route
  `GET /api/stroke-shapes?language=` (contract 68).
- **Translation exercises** (Practice → Translation, Chinese and Japanese workspaces, #307): pick a sentence (a Tatoeba
  example sentence of a word in your cards, credited; a line of a course unit you started; or a sentence your own AI
  writes at a level, marked as AI), translate it into the language you study, and your AI (your own key, Settings → AI)
  marks mistakes and suggestions in the journal's style, explains them in your explanation language and gives model
  translations; ask follow-up questions about each correction. Every exercise counts like a drill answer (heatmap,
  goals, XP, streak); a mistake puts the sentence into the mistake notebook and the **Translation** drill brings it
  back, self-graded against the model translations. Only the sentence, its original and your translation are sent.
- **Search your own texts** (#308): the search page also finds the query in your journal, books and imported texts,
  notes and own sentences, inside words too, by kana, romaji or pinyin and in every form of a Japanese verb; results
  open at their place (the reader at the paragraph). Contract 70.

# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut.

## Upgrading

- Migration 065 adds the search index of the learners' own texts (#308). The first start after the upgrade indexes
  every journal entry, library book, note and own sentence in the background; the database grows by about three to
  five times the indexed text.

## New

- **Search your own texts** (#308): the search page also finds the query in your journal, books and imported texts,
  notes and own sentences, inside words too, by kana, romaji or pinyin and in every form of a Japanese verb; results
  open at their place (the reader at the paragraph).

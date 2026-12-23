# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.14.0's are in
[`v0.14.0.md`](v0.14.0.md).

## Upgrading

(nothing yet)

## New

- **Lithuanian, first step** (#206): the language itself. A Lithuanian word's accented spelling (vaĩkas, rankà) is
  drawn in the word, search and typed answers ignore the accents, and search finds a word typed without the Lithuanian
  letters (zmogus finds žmogus). Lithuania's flag marks Lithuanian workspaces. The dictionaries follow.
- **Lithuanian dictionaries** (#206): `server/tools/lithuanianpacks` and the `lithuanian-packs` workflow build the
  Lithuanian words with their accent marks, gender and tables (lt-words, about 7,500 words), their English and German
  meanings from Wiktionary, the form index that leads vaiko to vaikas and ėjo to eiti (lt-forms) and the subtitle
  frequency ranks (lt-frequency), and, kept apart and labelled AI-written, about 1,700 frequent words Wiktionary lacks
  with English and German meanings and German meanings for 5,600 Wiktionary words (lt-words-ai, lt-forms-ai, lt-en-ai,
  lt-de-ai), and Tatoeba's Lithuanian example sentences with English or German translations, filed under the words
  (lt-sentences-tatoeba-en, lt-sentences-tatoeba-de). A word page shows the Lithuanian tables: seven cases (the locative and the vocative
  are new rows), an adjective's genders in the singular and the plural, and the past frequentative (eidavau). The zips
  are uploaded and pinned in a later step. Estimated levels (#203, lt-levels, "not official") give a Lithuanian
  workspace ≈ A1 to ≈ B2 level decks: 4,730 words placed by agents acting as teachers of Lithuanian.
- **Spanish groundwork (#207).** Search in a Spanish workspace ignores accents: `arbol` finds árbol and `nino` finds
  niño, after the words written exactly as typed (`ano` shows ano first, then año), on the server and in the offline
  dictionary. Typed answers on cards accept a missing accent with a correction unless it spells another word (ano for
  año is wrong). Spanish text is marked as the Spanish of Spain (`es-ES`), the variety the coming Spanish course
  teaches, so a voice from Spain reads it when the device has one; Settings → Audio says when only a Latin American
  voice is there. Project Gutenberg's Spanish books show up in the Reader's sources.

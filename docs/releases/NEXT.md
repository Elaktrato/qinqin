# qinqin: next release

Notes collected for the next release; they move into its `vX.Y.Z.md` when it is cut. v0.14.0's are in
[`v0.14.0.md`](v0.14.0.md).

## Upgrading

(nothing yet)

## New

- **Spanish groundwork (#207).** Search in a Spanish workspace ignores accents: `arbol` finds árbol and `nino` finds
  niño, after the words written exactly as typed (`ano` shows ano first, then año), on the server and in the offline
  dictionary. Typed answers on cards accept a missing accent with a correction unless it spells another word (ano for
  año is wrong). Spanish text is marked as the Spanish of Spain (`es-ES`), the variety the coming Spanish course
  teaches, so a voice from Spain reads it when the device has one; Settings → Audio says when only a Latin American
  voice is there. Project Gutenberg's Spanish books show up in the Reader's sources.
- **Malay in the Reader.** A Malay workspace reads books, pages and feeds: pointing at a word with an affix opens its
  root (membaca is baca, dimakan is makan, buku-buku is buku) once the `ms-forms` data pack is installed, and the Words
  tab counts words by their root. Two Malaysian news feeds are suggested: Kosmo! (from B1) and Utusan Malaysia.
- **Ready-made Malay decks.** A Malay workspace gets seven theme decks under Flashcards → Ready-made decks: survival
  words and phrases, numbers, days and time, family and forms of address, food and drink at the stall, Malaysian words
  that differ from Indonesian, words from English, and counting words, each with a short note in English or Malay.
  Chosen for qinqin and reviewed by an agent acting as a teacher of Malaysian Malay.
- **The interface in Malay.** qinqin now speaks Bahasa Melayu (Standard Malay of Malaysia): the web app, the server's
  mails, the Android widget and shortcuts, and the Android first-run screen. A browser or phone set to Malay gets it by
  default (Indonesian keeps English); anyone can choose it in Settings → Account (Interface language) or per
  workspace. Malay is also an explanation language for the journal's AI. Translated and reviewed by AI agents acting as
  Malaysian localisers and teachers; no person has reviewed it yet (`docs/i18n/ms/`).

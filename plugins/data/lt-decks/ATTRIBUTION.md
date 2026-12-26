# Lithuanian theme decks (`lt-decks`)

Seven ready-made Lithuanian decks for Flashcards → Ready-made decks (#206, using the deck packs of #726): survival
words and phrases (54 words), numbers and time (75), family and people (39), food and drink (63), home and town (56),
everyday verbs (57) and describing words in pairs (57).

## Authorship and licence

- The choice of words, their order and the deck titles and notes (English and German) were written for qinqin: an AI
  model (Claude, Anthropic) drafted the lists from the Lithuanian dictionary packs, then they were reviewed.
- **Reviewed by agents acting as native-speaker teachers of Lithuanian, not yet by a person** (`REVIEW.md`).
  Corrections are welcome.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International), https://creativecommons.org/licenses/by-sa/4.0/,
  see `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## What the pack holds, and what it shows from other packs

- `decks.json` (format `decks-json`, `docs/contracts/deck-packs/README.md`) names each word by its entry key in
  `lt-words` or `lt-words-ai` (`<word>|<part of speech>`), with its written form and, where the dictionary gives
  them, its accent marks as the reading.
- A learner sees a word's accents, forms and meanings from the installed packs: `lt-words`, `enwiktionary-lt-en` and
  `dewiktionary-lt-de` (English and German Wiktionary via kaikki.org, Wiktionary contributors, CC BY-SA 4.0) and the
  AI-written `lt-words-ai`, `lt-en-ai` and `lt-de-ai` (labelled AI). Wiktionary's text is never edited by hand.
- Words a learner uses in the plural (tėvai, ryžiai, cepelinai) are listed in the singular, as the dictionary has
  them; the notes say so.

## How it is built and checked

The reviewed source is `server/tools/lithuanianpacks/theme-decks.json` (each deck's id, titles, note and its words as
keys). From `server/`, with `<dir>` the directory the lithuanian-packs build wrote:

```sh
go run ./tools/lithuanianpacks decks --packs <dir>           # writes plugins/data/lt-decks/decks.json
go run ./tools/lithuanianpacks decks --packs <dir> --check   # fails when the file no longer matches the packs
```

The lithuanian-packs workflow runs the check against each new build, so a rebuilt dictionary that drops a deck word or
changes its accents fails there. Never edit `decks.json` by hand.

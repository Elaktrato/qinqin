# Italian theme decks (`it-decks`)

Eight ready-made decks for standard Italian for Flashcards → Ready-made decks (using the deck packs of R17, #726, as
`es-decks` does, #207): survival words and phrases (69 words), numbers and time (86), family (62), food, drink and the
bar (84), forms of address (46), getting around (79), false friends for English speakers (68) and false friends for
German speakers (32).

## Authorship and licence

- The choice of words, their order and the deck titles and notes (English and German) were written for qinqin: an AI
  model (Claude, Anthropic) drafted the lists from `it-words`, then they were reviewed.
- **Reviewed by agents acting as native-speaker teachers of Italian (one from Bologna; one from Milan who teaches
  German and English speakers and read the English and German notes and the false friends), not yet by a person**
  (`REVIEW.md`; `humanReviewed` false). Corrections are welcome.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International), https://creativecommons.org/licenses/by-sa/4.0/,
  see `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## What the pack holds, and what it shows from other packs

- `decks.json` (format `decks-json`, `docs/contracts/deck-packs/README.md`) names each word by its `it-words` entry key
  (`<word>|<part of speech>[|n]`, such as `lei|pronoun|2` for the polite Lei and `riso|noun|2` for rice) with its
  written form and no reading. These are identifiers of the words of the Wiktionary-based dictionary (English and
  German Wiktionary via kaikki.org, CC BY-SA 4.0), as the meaning packs' keys are.
- A learner sees a word's pronunciation (the IPA of Italy) and meanings from the installed packs: `it-words`,
  `enwiktionary-it-en` and `dewiktionary-it-de` (Wiktionary contributors, CC BY-SA 4.0). The review named 69 deck words
  whose first meaning is not the one the deck teaches (cassa, coperto, corsa, binario, golf, box, casino …); the fixes
  are lines of `server/tools/romancepacks/gloss-overrides-it.tsv`, which the Italian packs of release
  data-2026-12-25.2 apply.
  Wiktionary's text is never edited by hand.
- Every word is a word of standard Italian: no deck holds a word `it-words` marks regional or old, nor another spelling
  (`go run ./tools/romancepacks decks` stops otherwise).

## How it is built

The source is `server/tools/romancepacks/theme-decks-it.json` (each deck's id, titles, note and words as `it-words`
keys). From `server/`:

```sh
go run ./tools/romancepacks decks --language it --words <build>/it-words --out ../plugins/data/it-decks/decks.json
```

writes `decks.json` and, with `--words`, stops on a word that is not in `it-words`. A test checks that the committed
file is what the source gives (`TestCommittedItalianDecksFollowTheSource`), and the romance-packs workflow rebuilds it
against each new `it-words` build.

# Spanish theme decks (`es-decks`)

Eight ready-made decks for the Spanish of Spain for Flashcards → Ready-made decks (#207, using the deck packs of R17,
#726, as `pt-decks` does, #750): survival words and phrases (61 words), numbers and time (81), family (51), food and
drink and the bar (77), Spain and Latin America (55 pairs, 110 words), forms of address (25), false friends for
English speakers (51) and false friends for German speakers (30).

## Authorship and licence

- The choice of words, their order and the deck titles and notes (English and German) were written for qinqin: an AI
  model (Claude, Anthropic) drafted the lists from `es-words`, then they were reviewed.
- **Reviewed by agents acting as native-speaker teachers of the Spanish of Spain (one of them German-speaking, who read
  the German meanings and notes) and an adjudicator, not yet by a person** (`REVIEW.md`; `humanReviewed` false).
  Corrections are welcome.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International), https://creativecommons.org/licenses/by-sa/4.0/,
  see `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## What the pack holds, and what it shows from other packs

- `decks.json` (format `decks-json`, `docs/contracts/deck-packs/README.md`) names each word by its `es-words` entry key
  (`<word>|<part of speech>[|n]`) with its written form and no reading. These are identifiers of the words of the
  Wiktionary-based dictionary (English and German Wiktionary via kaikki.org, CC BY-SA 4.0), as the meaning packs' keys
  are.
- A learner sees a word's pronunciation (the IPA of Spain) and meanings from the installed packs: `es-words`,
  `enwiktionary-es-en` and `dewiktionary-es-de` (Wiktionary contributors, CC BY-SA 4.0). The review corrected the
  meanings of these decks' words (the sense of Spain first, Latin American senses labelled, vulgar senses removed or
  labelled, missing German meanings added) in `server/tools/spanishpacks/gloss-overrides.tsv`; the build of those packs
  applies them, and Wiktionary's text is never edited by hand.
- Every word is a word of Spain: a word `es-words` marks as Latin American (`variety` LatAm) appears only in the Spain
  and Latin America deck, and only as the second word of a pair; no deck holds an obsolete word or another spelling
  (`go run ./tools/spanishpacks decks` stops otherwise).

## How it is built

The source is `server/tools/spanishpacks/theme-decks.json` (each deck's id, titles, note and words as `es-words`
keys). From `server/`:

```sh
go run ./tools/spanishpacks decks --words <build>/es-words --out ../plugins/data/es-decks/decks.json
```

writes `decks.json` and, with `--words`, stops on a word that is not in `es-words`. A test checks that the committed
file is what the source gives (`TestCommittedDecksFollowTheSource`), and the spanish-packs workflow rebuilds it against
each new `es-words` build.

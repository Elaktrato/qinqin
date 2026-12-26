# Portuguese theme decks (`pt-decks`)

Eight ready-made European Portuguese decks for Flashcards → Ready-made decks (#750, using R17's deck packs, #726):
survival words and phrases (53 words), numbers and time (76), family (46), food and drink and the café (71), Portugal
and Brazil (61 pairs, 122 words), forms of address (25), false friends for English speakers (46) and false friends for
German speakers (34).

## Authorship and licence

- The choice of words, their order and the deck titles and notes (English and German) were written for qinqin: an AI
  model (Claude, Anthropic) drafted the lists from `pt-words`, then they were reviewed.
- **Reviewed by agents acting as native-speaker teachers of European Portuguese and, for the false friends, the
  meanings and the titles and notes, by agents acting as native German and English speakers, not yet by a person**
  (`REVIEW.md`; `humanReviewed` false). Corrections are welcome.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International), https://creativecommons.org/licenses/by-sa/4.0/,
  see `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## What the pack holds, and what it shows from other packs

- `decks.json` (format `decks-json`, `docs/contracts/deck-packs/README.md`) names each word by its `pt-words` entry key
  (`<word>|<part of speech>[|n]`) with its written form. These are identifiers of the words of the Wiktionary-based
  dictionary (English and German Wiktionary via kaikki.org, CC BY-SA 4.0), as the meaning packs' keys are.
- A learner sees a word's pronunciation and meanings from the installed packs: `pt-words`, `enwiktionary-pt-en` and
  `dewiktionary-pt-de` (Wiktionary contributors, CC BY-SA 4.0). The review corrected the meanings of these decks'
  words (the Portugal sense first, the Brazilian sense labelled, the false friends' meanings no longer repeating the
  look-alike, vulgar senses labelled) in `server/tools/portuguesepacks/gloss-overrides.tsv`; the build of those packs
  applies them, and Wiktionary's text is never edited by hand.
- Every word is a word of Portugal: a word `pt-words` marks as Brazilian (`variety` BR) appears only in the Portugal
  and Brazil deck, and only as the second word of a pair (`go run ./tools/portuguesepacks decks` stops otherwise).

## How it is built

The source is `server/tools/portuguesepacks/theme-decks.json` (each deck's id, titles, note and words as `pt-words`
keys). From `server/`:

```sh
go run ./tools/portuguesepacks decks --words <build>/pt-words --out ../plugins/data/pt-decks/decks.json
```

writes `decks.json` and, with `--words`, stops on a word that is not in `pt-words`. A test checks that the committed
file is what the source gives (`TestCommittedDecksFollowTheSource`), and the portuguese-packs workflow rebuilds it
against each new `pt-words` build.

# French theme decks (`fr-decks`)

Eight ready-made decks for the French of France for Flashcards → Ready-made decks (the deck packs of R17, #726, as
`it-decks` and `es-decks` use them): survival words and phrases (74 words), numbers and time (99), family (62), food,
the café and the restaurant (88), tu, vous and politeness (49), getting around (82), false friends for English speakers
(63) and false friends for German speakers (27); 544 deck words, 535 different words (some sit in two decks on purpose).

## Authorship and licence

- The choice of words, their order and the deck titles and notes (English and German) were written for qinqin: an AI
  model (Claude, Anthropic) drafted the lists from `fr-words`, then they were reviewed.
- **Reviewed by agents acting as native-speaker teachers of French (three rounds: two teachers of English- and
  German-speaking adults, then a strict reader of France French register), not yet by a person** (`REVIEW.md`;
  `humanReviewed` false). Corrections are welcome.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International), https://creativecommons.org/licenses/by-sa/4.0/,
  see `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## What the pack holds, and what it shows from other packs

- `decks.json` (format `decks-json`, `docs/contracts/deck-packs/README.md`) names each word by its `fr-words` entry key
  (`<word>|<part of speech>[|n]`, such as `crêpe|noun|2` for the pancake and `chef|noun|2` for the boss) with its
  written form and no reading. These are identifiers of the words of the Wiktionary-based dictionary (English and
  German Wiktionary via kaikki.org, CC BY-SA 4.0), as the meaning packs' keys are.
- A learner sees a word's pronunciation (the IPA of France) and meanings from the installed packs: `fr-words`,
  `enwiktionary-fr-en` and `dewiktionary-fr-de` (Wiktionary contributors, CC BY-SA 4.0). Deck words whose first English
  meaning is archaic, literary or missing (assiette, guichet, droite, essence, librairie, gentil, argent, hôtel …) have lines in
  `server/tools/romancepacks/gloss-overrides-fr.tsv`, applied in the meaning packs of the `data-2026-12-26` release. Wiktionary's text is
  never edited by hand.
- Every word is a word of the French of France: no deck holds a word `fr-words` marks regional or old, nor another
  spelling (`go run ./tools/romancepacks decks` stops otherwise).

## How it is built

The source is `server/tools/romancepacks/theme-decks-fr.json` (each deck's id, titles, note and words as `fr-words`
keys). From `server/`:

```sh
go run ./tools/romancepacks decks --language fr --words <build>/fr-words --out ../plugins/data/fr-decks/decks.json
```

writes `decks.json` and, with `--words`, stops on a word that is not in `fr-words`. A test checks that the committed
file is what the source gives (`TestCommittedFrenchDecksFollowTheSource`), and the romance-packs workflow rebuilds it
against each new `fr-words` build.

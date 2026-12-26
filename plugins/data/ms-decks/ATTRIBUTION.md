# Malay theme decks (`ms-decks`)

Seven ready-made Malay decks for Flashcards → Ready-made decks (#210, using the deck packs of #726): survival words
and phrases (55 words), numbers, days and time (65), family and forms of address (45), food and drink at the stall
(61), Malaysian words, not Indonesian (50), words from English (52) and counting words (20).

## Authorship and licence

- The choice of words, their order and the deck titles and notes (English and Malay) were written for qinqin: an AI
  model (Claude, Anthropic) drafted the lists from the Malay dictionary packs, then they were reviewed.
- **Reviewed by agents acting as native-speaker teachers of Malay, not yet by a person** (`REVIEW.md`). Corrections
  are welcome.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International), https://creativecommons.org/licenses/by-sa/4.0/,
  see `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## What the pack holds, and what it shows from other packs

- `decks.json` (format `decks-json`, `docs/contracts/deck-packs/README.md`) names each word by its written form, which
  is also its entry key in the Malay dictionary packs (`key` and `form` are the same).
- A learner sees a word's pronunciation and meanings from the installed packs: `enwiktionary-ms-en` (English
  Wiktionary via kaikki.org, Wiktionary contributors, CC BY-SA 4.0) and `ms-en-ai` (AI-written meanings for frequent
  words Wiktionary lacks, labelled AI). The meaning a card shows first follows
  `server/tools/malaypacks/sense-first.tsv`, which the review of these decks added to; Wiktionary's text is never
  edited by hand.
- Every word is a word of Malaysia: the ms-id deck lists the Malaysian words whose Indonesian counterparts differ, and
  its note names the Indonesian words; no Indonesian-only word is in a deck.

## How it is checked

`decks.json` is written by hand. From `server/`:

```sh
go run ./tools/malaypacks decks --dict <build>/enwiktionary-ms-en --dict <build>/ms-en-ai
```

fails on a deck word that no dictionary pack has, and the malay-packs workflow runs it against each new build.

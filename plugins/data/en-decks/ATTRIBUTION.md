# English theme decks (`en-decks`)

Ten ready-made English decks for Flashcards → Ready-made decks (English plan, using the deck packs of #726): survival
words and phrases (62 words), numbers and time (81), family and people (52), food and drink (69), home and town (69),
everyday verbs (66), describing words in pairs (58), British and American words (64), false friends for German
speakers (47) and false friends for Croatian speakers (35). British English is taught; the British and American deck
pairs the words, and the dictionary labels the American ones.

## Authorship and licence

- The choice of words, their order and the deck titles and notes (English, German and Croatian) were written for
  qinqin: an AI model (Claude, Anthropic) drafted the lists from the English dictionary pack, then they were reviewed.
- **Reviewed by agents acting as teachers of British English, not yet by a person** (`REVIEW.md`). Corrections are
  welcome.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International), https://creativecommons.org/licenses/by-sa/4.0/,
  see `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## What the pack holds, and what it shows from other packs

- `decks.json` (format `decks-json`, `docs/contracts/deck-packs/README.md`) names each word by its entry key in
  `en-words` (`<word>|<part of speech>`) and its written form.
- A learner sees a word's pronunciation, forms and meanings from the installed packs: `en-words`, `enwiktionary-en-en`,
  `dewiktionary-en-de` and `enwiktionary-en-hr` (English and German Wiktionary via kaikki.org, Wiktionary
  contributors, CC BY-SA 4.0) and the AI-written `en-hr-ai` (labelled AI). Wiktionary's text is never edited by hand;
  the meanings the review found wrong are fixed in `server/tools/englishpacks/gloss-overrides.tsv`.
- Words a learner uses in the plural (chips and crisps appear as chip and crisp) are listed in the singular, as the
  dictionary has them.

## How it is checked

From `server/`, with `<dir>` the `en-words` pack the english-packs build wrote:

```sh
go run ./tools/englishpacks decks --words <dir>   # fails when a deck names a word en-words does not have
```

The english-packs workflow runs the check against each new build, so a rebuilt dictionary that drops a deck word fails
there.

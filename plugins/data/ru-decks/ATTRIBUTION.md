# Russian theme decks (`ru-decks`)

Eight ready-made Russian decks for Flashcards → Ready-made decks (#726): survival words and phrases (56 words),
numbers (55), family (35), food and drink (49), verbs of motion (32), 100 common aspect pairs (200 verbs), false friends
for German speakers (32) and false friends for English speakers (37).

## Authorship and licence

- The choice of words, their order and the deck titles and notes (English and German) were written for qinqin: an AI
  model (Claude, Anthropic) drafted the lists; the 100 aspect pairs were first ranked by the frequency of the pair's
  rarer verb in `ru-frequency` (FrequencyWords, OpenSubtitles 2018) among the pairs `ru-words` records, then reviewed.
- **Reviewed by agents acting as native-speaker teachers of Russian and, for the false friends and the titles and
  notes, by agents acting as native German and English speakers, not yet by a person** (`REVIEW.md`; `humanReviewed`
  false). Corrections are welcome.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International), https://creativecommons.org/licenses/by-sa/4.0/,
  see `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## What the pack holds, and what it shows from other packs

- `decks.json` (format `decks-json`, `docs/contracts/deck-packs/README.md`) names each word by its `ru-words` entry key
  (`<stressed form>|<part of speech>`) with its written and stressed form. These are identifiers of the words of
  OpenRussian's dictionary (https://en.openrussian.org, CC BY-SA 4.0), as the meaning packs' keys are (Russian plan,
  ruling 8.1).
- A learner sees a word's stress and meanings from the installed packs: `ru-words`, `openrussian-en` and
  `openrussian-de` (OpenRussian, CC BY-SA 4.0), with Wiktionary's meanings where OpenRussian has none. The review
  corrected the meanings of these decks' words (above all the false friends' meanings, which must not repeat the
  look-alike) in `server/tools/russianpacks/gloss-overrides.tsv` and fixed two stresses (до́брый ве́чер, роди́тели) in
  `stress-overrides.tsv`; the build of those packs applies them, and OpenRussian's text is never edited by hand.

## How it is built

The source is `server/tools/russianpacks/theme-decks.json` (each deck's id, titles, note and words as `ru-words` keys).
From `server/`:

```sh
go run ./tools/russianpacks decks --out ../plugins/data/ru-decks/decks.json --words <build>/ru-words
```

writes `decks.json` and, with `--words`, stops on a word that is not in `ru-words`. A test checks that the committed
file is what the source gives (`TestCommittedDecksFollowTheSource`).

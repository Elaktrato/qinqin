# French theme decks: review

**State: first draft (2026-12-26), not yet reviewed.** An AI model drafted the eight decks of
`server/tools/romancepacks/theme-decks-fr.json` from `fr-words` (the build pinned on 2026-12-25); every key was checked
against that build by `go run ./tools/romancepacks decks --language fr --words …` (no missing, regional or old word, no
other spelling).

## The review still to do

As `plugins/data/it-decks/REVIEW.md` did for Italian: two agents acting as native-speaker teachers of French (one
strict on the standard French of France and its register; one who teaches English- and German-speaking adults and reads
the English and German notes and the false friends), each reading every deck, then the fixes and a second round.

Points for the reviewers:

- Word choice and size: 541 deck words (numbers and time is the largest deck at 98, false friends for German speakers
  the smallest at 29); some words sit in two decks on purpose (entrée, car, essence, stage, agenda, gentil).
- The homographs the decks pick: `crêpe|noun|2` (pancake, not the fabric), `chef|noun|2` (boss, chef), `mine|noun|2`
  (expression), `bise|noun|2` (the kiss, not the wind).
- Register: mademoiselle (named as old-fashioned), copain/copine, apéritif, bisou.
- The first meanings the cards show: the lines added to `gloss-overrides-fr.tsv` on 2026-12-26 (assiette, à point,
  guichet, droite, essence, partir, librairie, formidable, gentil, divorcé, enceinte); the reviewers should read each
  deck word's first English and German meaning and add lines where the card would teach the wrong word.
- Notes: at most 600 bytes each (a format limit), so they name only the main traps.

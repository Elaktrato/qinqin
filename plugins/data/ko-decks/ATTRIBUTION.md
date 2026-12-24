# Korean theme decks (`ko-decks`)

Eight ready-made Korean decks for Flashcards → Ready-made decks (#209, Korean plan K17, using the deck packs of #726):
survival words and phrases (53 words), numbers and counters (67), family and forms of address (52), food and the
restaurant (63), irregular verbs (57), particles (36), loanwords and Konglish (49) and false friends for English and
German speakers (27).

## Authorship and licence

- The choice of words, their order and the deck titles and notes (English and German) were written for qinqin: an AI
  model (Claude, Anthropic) drafted the lists from the Basic Korean Dictionary pack `ko-words`, then they were reviewed.
- **Reviewed by agents acting as native-speaker teachers (a Korean teacher of adult learners and, for the German
  notes and the false friends, a German teacher and translator who knows Korean), not yet by a person** (`REVIEW.md`).
  Corrections are welcome.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International), https://creativecommons.org/licenses/by-sa/4.0/,
  see `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin.

## What the pack holds, and what it shows from other packs

- `decks.json` (format `decks-json`, `docs/contracts/deck-packs/README.md`) names each word by its `ko-words` entry key
  (`krdict:<id>`) with its written form. Korean has many homographs, so the key decides which word a card is: 사과 the
  apple (`krdict:66371`), not the apology (`krdict:15830`); 차 the tea, 배 the pear, 듣다 to hear, 묻다 to ask, 쓰다
  to write. The keys are identifiers of the entries of the National Institute of Korean Language's Basic Korean
  Dictionary (한국어기초사전, https://krdict.korean.go.kr, CC BY-SA 2.0 KR), as the meaning packs' keys are.
- A learner sees a word's pronunciation and meanings from the installed packs `ko-words` and `krdict-en` (CC BY-SA 2.0
  KR). Where the dictionary's English equivalent of a deck word is only a romanization ("ga" for the particle 가, "mari"
  for the counter 마리), missing or misleading (생선 "raw fish", 린스 "rinse"), `server/tools/koreanpacks/overrides.tsv`
  gives that sense an English meaning restating krdict's own definition, which the build of `krdict-en` applies; the
  export's text is never edited by hand. A deck word carries no gloss of its own: a card shows the dictionary's meanings.
- Words are in their dictionary form (주다, not 주세요); the notes give the everyday forms.

## How it is built

The source is `server/tools/koreanpacks/theme-decks.json` (each deck's id, titles, note and its words as
`<written form>|krdict:<id>`). From `server/`:

```sh
go run ./tools/koreanpacks decks --words <build>/ko-words --out ../plugins/data/ko-decks/decks.json
```

writes `decks.json` and, with `--words`, stops on a key that is not in `ko-words` or that `ko-words` writes otherwise.
A test checks that the committed file is what the source gives (`TestCommittedDecksFollowTheSource`), and the
korean-packs workflow checks the source against each new `ko-words` build.

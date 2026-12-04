# Stages: how far a word or a character has come (#354)

One scale for words and characters, used by stage marks, mastery rings, the character map, the stage summary on
Home, deck bars and the donut (design `2026-11-30-v0.11.0-redesign-design.md` §6). Nothing is stored: a stage is
derived from the study history every time. Screens never compute a stage themselves; they ask the stage module
(web `apps/web/src/lib/stages/stages.ts`, Go `server/internal/stages`) and paint the stage's derived colour token
(`themes/README.md`, Derived tokens: `stages`). Fixture: `stages.json` (rule `stages/stages`; Go:
`internal/stages/stages_test.go`; web: `lib/stages/stages.test.ts`).

| Stage | Token | Words | Characters (score 0–100) |
| --- | --- | --- | --- |
| `none` (not studied) | `--stage-none` | no card | 0 |
| `new` | `--stage-new` | a card never reviewed (no schedule, or FSRS state New) | 1–24 |
| `learning` | `--stage-learning` | FSRS state Learning or Relearning (whatever the stability) | 25–49 |
| `young` | `--stage-young` | state Review, stability under 21 days | 50–64 |
| `mature` | `--stage-mature` | state Review, stability 21 days or more, under 180 | 65–79 |
| `mastered` | `--stage-mastered` | state Review, stability 180 days or more | 80 and up |

- **Words** are vocab cards; their schedule is the FSRS replay of the card's reviews (`scheduler/`). Sentence,
  writing and tone cards practise a word already counted and have no stage of their own.
- **Characters** use the mastery score of `decks/char-mastery.json` (the mean strength of the reviewed cards that
  contain the glyph). A score of 0 is not studied even when a card was reviewed (its stability rounds to no memory).
  80, the lower edge of Mastered, is `masteryThreshold`: the same edge as the deck "mastered" number
  (`decks/README.md`: a word whose card scores 80 or more), which is unchanged.
- **Mature or beyond** (`matureOrBeyond`): the weekly summary's "words reaching mature" and the milestones count
  Mature and Mastered together, as they did before Mastered existed (stability 21 days or more).
- The review forecast (`stats/README.md`) keeps its series Learning, Young and Mature: a Mastered card is drawn as
  Mature there.
- **Names:** every stage shows its name next to its colour (in the key, the accessible name of a mark, a table); the
  colour is never the only cue. New and Learning share the lighter bar on a stage mark (design §6).

Ruling: one scale and one set of names for words and characters — the design's stage scale — cost: the character
map's former names (Started, Growing, Solid, Learned) are gone.

Ruling: Mastered words need 180 days of stability, characters a score of 80 — the design's meanings; a score of 80
is about 112 days of stability on one card, so a mastered character is not the same bar as a mastered word — cost:
the two Mastered counts can differ for one word.

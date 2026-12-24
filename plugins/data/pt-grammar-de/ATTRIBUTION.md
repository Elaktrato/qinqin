# European Portuguese grammar explained in German (≈ A1–B1)

Grammar lessons for the Portuguese of Portugal, with the explanations, the summaries and the translations of the
example sentences in German, for German speakers who learn European Portuguese. 103 lessons: 12 sounds-and-spelling lessons (the level "Laute und Schreibung", #738) and 91 grammar lessons in three
levels (≈ A1, A2, B1), each with 4–8 example sentences that also make the fill-the-gap exercises and, where the word order is fixed, the
word-order exercises. They are the lessons of `pt-grammar` (explained in English), lesson for lesson, written again
for German speakers, with the same Portuguese examples except where this pack's own review changed one: the
explanations compare Portuguese with German (gender, sein for ser and estar, du and Sie, the German Perfekt) and name
the traps German speakers fall into. One explanation language per pack.

## Authorship and licence

- Author: written for qinqin. An AI model (Claude, Anthropic) wrote the lessons from the reviewed lessons of
  `pt-grammar`. Two agents acting as native European Portuguese teachers (teaching German speakers) and two agents
  acting as native German speakers reviewed every lesson independently, and an agent acting as the head of a PLE
  department decided every point, in rounds until no blocking point was left (`REVIEW.md`). Nothing was copied or
  paraphrased from a textbook, a website, a Camões publication, the QuaREPE reference or a published grammar list.
- **Reviewed by agents acting as native-speaker teachers, not yet by a person.** The Sources page says so (the
  manifest notice). Corrections are welcome.
- Licence of the lessons: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.

## Levels

As in `pt-grammar`: the choice of grammar points per level and their order are qinqin's own, the levels are estimates
("≈ A1" to "≈ B1"), and no Camões or QuaREPE list was used.

## How it is built

- The source is `authored/<level>-part-<x>.json` and `authored/sounds.json`, the same rows, English row labels (they only name the row in
  `COVERAGE.md`) and lesson ids as `pt-grammar`. Build `pt-grammar` first, then
  `node scripts/build-grammar-pack.mjs --pack pt-de`; the build refuses a lesson `pt-grammar` does not have. Never
  edit `lessons.json` by hand.
- The two packs do not name each other as `sameAs`: the Grammar page shows a lesson whose `sameAs` names a row of the
  same level only inside that row, which would hide this pack.
- IPA readings, the sounds-and-spelling lessons, cloze gaps and `noOrder` follow `pt-grammar`'s rules (its
  `ATTRIBUTION.md`); the sounds lessons compare the Portuguese sounds with German ones.

## Conventions

- Portuguese: as in `pt-grammar` (European Portuguese, the 1990 spelling as Portugal applies it; Brazilian forms only
  in the explanations, labelled as Brazilian).
- German: standard German, current spelling; the learner is addressed with du; the tenses and moods by their
  Portuguese names (pretérito perfeito, conjuntivo), with the German term the first time in a lesson; tu is
  translated du, o senhor, a senhora and você Sie.

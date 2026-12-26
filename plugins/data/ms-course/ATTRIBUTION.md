# Malay course (≈ A1–B1)

The course skeleton, the start section's explanations and the reading texts for Malay (the Malay of Malaysia), from
the first sounds to about B1 (#210; format: `docs/contracts/courses/README.md`).

## Authorship and licence

- Author: written for qinqin by the project. The sections, the units and their order, the unit themes, the placement
  of the grammar lessons, the words the fill leaves out, the checkpoints, the start section's notes and checks, the
  reading texts and their English translations are original; nothing was copied or paraphrased from a textbook, a
  course, a website or a published word list.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers of Malaysian Malay, not yet by a person (`REVIEW.md`).

## What the pack holds, and what it does not

- `course.json` names no unit words. Each server fills the units from its installed `ms-levels` level list (qinqin's
  estimated levels, CC BY-SA 4.0; not an official list), by topic (the Malay topic labels,
  `server/internal/topics/labels/ms.json`) and by the `ms-frequency` rank, so the list never travels inside this
  pack. The fill rule is `docs/contracts/courses/fill.json`.
- `skip` names the written forms of level-list words the fill leaves out: the level list comes from subtitle
  frequencies, so it holds film words (weapons, ranks, ghosts), words a beginner course in Malaysia leaves out
  (alcohol, gambling, pork), bare clitics, spelling variants and Indonesian forms whose Malaysian word is in the list
  too. The list is the project's choice of single words, not a copy of the level list.
- The grammar points are lesson ids of the bundled `ms-grammar` pack (English explanations, CC BY-SA 4.0, the project's
  own); the start section opens its "Sounds and spelling" lessons.
- The levels are estimates ("≈ A1"), not official levels.

## Conventions

- The Malay is that of Malaysia, in Rumi spelling, standard spoken register (saya / awak, encik / puan); the casual
  forms (tak, nak, dah) appear where people would use them and are taught in the unit "How people really talk".
- A text uses the words of its unit and the units before it, plus at most four new words (a name counts as one). The
  test `server/internal/courses/realdata_test.go` checks this against a database seeded with the Malay packs.

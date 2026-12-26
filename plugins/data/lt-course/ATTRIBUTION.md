# Lithuanian course (≈ A1–B1)

The course skeleton, the start section's explanations and the reading texts for Lithuanian, from the first sounds to
about B1 (#206; format: `docs/contracts/courses/README.md`).

## Authorship and licence

- Author: written for qinqin by the project, by an AI model (Claude, Anthropic). The sections, the units and their order, the unit themes, the placement
  of the grammar lessons, the words the fill leaves out, the checkpoints, the start section's notes and checks, the
  reading texts and their English translations are original; nothing was copied or paraphrased from a textbook, a
  course, a website or a published word list.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers of Lithuanian, not yet by a person (`REVIEW.md`).

## What the pack holds, and what it does not

- `course.json` names no unit words. Each server fills the units from its installed `lt-levels` level list (qinqin's
  estimated levels, CC BY-SA 4.0; not an official list), by topic (the Lithuanian topic labels,
  `server/internal/topics/labels/lt.json`) and by the `lt-frequency` rank, so the list never travels inside this
  pack. The fill rule is `docs/contracts/courses/fill.json`.
- `skip` names the written forms of level-list words the fill leaves out: the level list comes partly from subtitle
  frequencies, so it holds slang and loan words a course teaches later or not at all (fainas, vaifajus, ofisas, super,
  bomba, laptopas), a spelling a course should not teach (labanaktis for labanakt) and a word whose dictionary entry
  gives the wrong first meaning (pati, entered as a noun "wife"). The list is the project's choice of single words,
  not a copy of the level list.
- The grammar points are lesson ids of the bundled `lt-grammar` pack (English explanations, CC BY-SA 4.0, the project's
  own); the start section opens its letters and accents lessons.
- The levels are estimates ("≈ A1"), not official levels.
- The texts carry no stress marks: the reading shows each word's stress from the installed dictionary packs.

## Conventions

- The Lithuanian is the standard language, set in Lithuania (Vilnius, Kaunas, Palanga), with the forms of address of
  everyday life (tu among friends and family, jūs with strangers).
- A text uses the words of its unit and the units before it, plus at most four new words (a name counts as one). The
  test `server/internal/courses/realdata_test.go` checks this against a database seeded with the Lithuanian packs.

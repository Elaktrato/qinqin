# European Portuguese course (≈ A1–B1)

The course skeleton, the start section's explanations and the reading texts for European Portuguese, from the first
sounds to about B1 (plan: `docs/superpowers/plans/2026-12-20-portuguese-plan.md`, item P16, #749; format:
`docs/contracts/courses/README.md`).

## Authorship and licence

- Author: written for qinqin by the project. The sections, the units and their order, the unit themes, the placement
  of the grammar lessons, the words the fill leaves out, the checkpoints, the start section's notes and checks, the
  reading texts and their English and German translations are original; nothing was copied or paraphrased from a
  textbook, a course, a website, a CAPLE preparation book or a published word list.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers of European Portuguese, and its German by agents acting
  as native German editors, not yet by a person (`REVIEW.md`). `humanReviewed` is false: the owner checks the first
  units in use (plan §6).

## What the pack holds, and what it does not

- `course.json` names no unit words. Each server fills the units from its installed `pt-levels` level list (qinqin's
  estimated levels, CC BY-SA 4.0; not the official Camões / CAPLE levels), by topic (the Portuguese topic labels,
  `server/internal/topics/labels/pt.json`, CC BY-SA 4.0) and by the `pt-frequency` rank, so the list never travels
  inside this pack. The fill rule is `docs/contracts/courses/fill.json`.
- `skip` names the written forms of level-list words the fill leaves out: ≈ B1 of `pt-levels` is partly the next most
  frequent subtitle words, so the course leaves out what a course should not teach at that level. The list is the
  project's choice of single words, not a copy of the level list.
- The grammar points are lesson ids of the bundled `pt-grammar` pack (English explanations, CC BY-SA 4.0, the project's
  own); the start section opens its "Sounds and spelling" lessons. `grammarLanguages` names `pt-grammar-de`, the same
  lessons explained in German, which a German interface shows when it is installed.
- The levels are estimates ("≈ A1"), not official levels.

## Conventions

- The Portuguese is that of Portugal, in the spelling of the 1990 agreement as Portugal applies it (ação, ótimo, but
  facto, receção), with pt-PT grammar (estou a fazer, chamo-me, tu with second-person verbs, o senhor / a senhora).
- Sounds in the explanations are written in IPA between slashes, as in the `pt-grammar` sounds lessons.
- A text uses the words of its unit and the units before it, plus at most four new words (a name counts as one). The
  test `server/internal/courses/realdata_test.go` checks this against a database seeded with the Portuguese packs.

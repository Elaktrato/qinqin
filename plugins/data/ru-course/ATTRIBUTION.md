# Russian course (≈ A1–B1)

The course skeleton, the start section's explanations and the reading texts for Russian, from the Cyrillic alphabet
to about B1 (plan: `docs/superpowers/plans/2026-12-20-russian-plan.md`, item R16, #725; format:
`docs/contracts/courses/README.md`).

## Authorship and licence

- Author: written for qinqin by the project. The sections, the units and their order, the unit themes, the placement
  of the grammar lessons, the words the fill leaves out, the checkpoints, the start section's notes and checks, the
  reading texts and their English and German translations are original; nothing was copied or paraphrased from a
  textbook, a course, a website, a ТРКИ (TORFL) preparation book or a published word list.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers of Russian, and its German by agents acting as native
  German editors, not yet by a person (`REVIEW.md`). `humanReviewed` is false: the owner checks the first units in use
  (plan §6).

## What the pack holds, and what it does not

- `course.json` names no unit words. Each server fills the units from its installed `ru-levels` level list
  (OpenRussian levels with teacher-reviewed placements, CC BY-SA 4.0; not the official ТРКИ levels), by topic (the
  Russian topic labels, `server/internal/topics/labels/ru.json`, CC BY-SA 4.0) and by the `ru-frequency` rank, so the
  list never travels inside this pack. The fill rule is `docs/contracts/courses/fill.json`.
- `skip` names the written forms of level-list words the fill leaves out: ≈ B1 is a frequency band of OpenRussian's
  levels that leans to war, politics and literary words (R5b's follow-up), so the course leaves those out. The list is
  the project's choice of single common words, not a copy of the level list.
- The grammar points are lesson ids of the bundled `ru-grammar` pack (English explanations, CC BY-SA 4.0, the project's
  own); `grammarLanguages` names `ru-grammar-de`, the same lessons explained in German, which a German interface
  shows when it is installed.
- The start section's letter units open the Cyrillic trainer (`apps/web/src/lib/features/scripts`, its own data and
  licence).
- The levels are estimates ("≈ A1"), not official levels.

## Conventions

- Russian in examples and texts is written as normal Russian text; its stress is given separately, as the same text
  with a combining acute (U+0301) after the stressed vowel of every word of two or more vowels (none on ё), which the
  app draws over the text; the build checks that stripping the marks gives the text back exactly.
- Pronunciations in the explanations are written in Cyrillic ("хлеб is said хлеп"); Russian words are never written
  in Latin letters (the owner's rule: romanisation only in the Cyrillic trainer).
- A text uses the words of its unit and the units before it, plus at most four new words (a name counts as one). The
  test `server/internal/courses/realdata_test.go` checks this against a database seeded with the Russian packs.

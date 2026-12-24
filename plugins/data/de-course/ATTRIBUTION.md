# German course (≈ A1–B2)

The course skeleton, the start section's explanations and the reading texts for German, from the first sounds to
about B2, explained in Croatian for Croatian speakers and in English for English speakers (format:
`docs/contracts/courses/README.md`).

## Authorship and licence

- Author: written for qinqin by the project. The sections, the units and their order, the unit themes, the placement
  of the grammar lessons, the checkpoints, the start section's notes and checks, the reading texts and their English
  and Croatian translations are original; nothing was copied or paraphrased from a textbook, a course, a website, a
  Goethe or ÖSD exam preparation book or a published word list.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as Croatian-speaking teachers of German, and the English side of the start
  section by an agent acting as an English-speaking teacher of German, not yet by a person (`REVIEW.md`).

## What the pack holds, and what it does not

- `course.json` names no unit words. Each server fills the units from its installed `de-levels` level list, by topic
  (the German topic labels, `server/internal/topics/labels/de.json`) and by the `de-frequency` rank, so the list never
  travels inside this pack. The fill rule is `docs/contracts/courses/fill.json`.
- The grammar points are lesson ids of the bundled `de-grammar-hr` pack (Croatian explanations, CC BY-SA 4.0, the
  project's own); every lesson of ≈ A1 to ≈ B2 is placed once. `grammarLanguages` names `de-grammar-en`, the same
  lessons explained in English, which a workspace whose explanation language is English is shown instead.
- The levels are estimates ("≈ A1"), not official levels.

## Conventions

- Titles, explanations, checks and translations are in English and Croatian; a Croatian interface shows the
  Croatian, any other the English. The Croatian addresses the learner with ti.
- Pronunciations are described with the letters and sounds of the learner's language: in Croatian with Croatian
  letters ("z is Croatian c"), in English with English words ("z is the ts of cats", "ch as in Scottish loch");
  there is no phonetic alphabet.
- A text uses the words of its unit and the units before it, plus at most four new words (a name counts as one). The
  test `server/internal/courses/realdata_test.go` checks this against a database seeded with the German packs.

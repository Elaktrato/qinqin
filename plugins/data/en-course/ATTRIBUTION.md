# English course (≈ A1–B1)

The course skeleton, the start section's explanations and the reading texts for British English, from the first
sounds to about B1, for speakers of German and Croatian (format: `docs/contracts/courses/README.md`).

## Authorship and licence

- Author: written for qinqin by the project, by an AI model (Claude, Anthropic). The sections, the units and their
  order, the unit themes, the placement of the grammar lessons, the checkpoints, the start section's notes and checks
  (in English, German and Croatian), the reading texts and their German and Croatian translations are original;
  nothing was copied or paraphrased from a textbook, a course, a website or a published word list.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as teachers of British English to German- and Croatian-speaking adults, not yet
  by a person (`REVIEW.md`).

## What the pack holds, and what it does not

- `course.json` names no unit words. Each server fills the units from its installed `en-levels` level list (qinqin's
  estimated levels, CC BY-SA 4.0; not an official list), by topic (the English topic labels,
  `server/internal/topics/labels/en.json`) and by the `en-frequency` rank, so the list never travels inside this
  pack. The fill rule is `docs/contracts/courses/fill.json`.
- The grammar points are lesson ids of the bundled `en-grammar-de` pack (explained in German; `grammarLanguages`
  names `en-grammar-hr`, the same lessons explained in Croatian); the start section opens its sounds lessons. The ≈ B2
  lessons of the pack are not in the course (the course ends at ≈ B1); they stay on the Grammar page.
- An English course translates its texts and examples into German and Croatian only: an English interface shows the
  English with no translation.
- The levels are estimates ("≈ A1"), not official levels.

# Italian course (Spain, ≈ A1–B1)

The course skeleton, the start section's explanations and the reading texts for the Italian of Spain, from the first
sounds to about B1 (plan: `docs/superpowers/plans/2026-12-23-spanish-plan.md`, item S7, #207; format:
`docs/contracts/courses/README.md`).

## Authorship and licence

- Author: written for qinqin by the project, drafted by an AI model (Claude, by Anthropic) acting as a native teacher
  of Italian as a foreign language from Spain. The sections, the units and their order, the unit themes, the
  placement of the grammar lessons, the words the fill leaves out, the checkpoints, the start section's notes and
  checks, the reading texts and their English and German translations are original; nothing was copied or
  paraphrased from a textbook, a course, a website, a DELE preparation book, the Instituto Cervantes *Plan
  curricular* or a published word list.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by two agents acting as native-speaker teachers of the Italian of Spain (one from Salamanca, one
  from Madrid who teaches German speakers) and an adjudicator, not yet by a person (`REVIEW.md`). `humanReviewed` is
  false: the owner checks the first units in use.

## What the pack holds, and what it does not

- `course.json` names no unit words. Each server fills the units from its installed `it-levels` level list (qinqin's
  estimated levels, CC BY-SA 4.0; not the official Instituto Cervantes or DELE levels), by topic (the Italian topic
  labels, `server/internal/topics/labels/es.json`, CC BY-SA 4.0) and by the `it-frequency` rank, so the list never
  travels inside this pack. The fill rule is `docs/contracts/courses/fill.json`.
- `skip` names the written forms of level-list words the fill leaves out: ≈ B1 of `it-levels` is partly the next most
  frequent subtitle words, so the course leaves out what a course should not teach at that level. The list is the
  project's choice of single words, not a copy of the level list.
- The grammar points are lesson ids of the bundled `it-grammar` pack (English explanations, CC BY-SA 4.0, the project's
  own); the start section opens its sounds-and-spelling lessons. `grammarLanguages` names `it-grammar-de`, the same
  lessons explained in German, which a German interface shows when it is installed.
- The levels are estimates ("≈ A1"), not official levels.

## Conventions

- The Italian is that of Spain (Castilian as spoken in Madrid), in today's RAE spelling: *vosotros* with its verb
  forms, *usted* for the polite you, Spain's words (*coger el autobús*, *el móvil*, *el ordenador*, *el zumo*, *la
  patata*, *el piso*), the *pretérito perfecto* for today and this week, *leísmo de persona* where Spain accepts it
  (*a Andrés le conozco*). Latin American forms are mentioned, never taught as the norm.
- Sounds in the explanations are written in IPA between slashes, as in the `it-grammar` sounds lessons (Madrid:
  /θ/ for *c* before *e*, *i* and for *z*, /x/ for *j*).
- Quoted speech inside a paragraph uses «…» in Italian, “…” in English and „…“ in German; dialogue lines open with a
  dash (—).
- A text uses the words of its unit and the units before it, plus at most four new words (a name counts as one). The
  test `server/internal/courses/realdata_test.go` checks this against a database seeded with the Italian packs.

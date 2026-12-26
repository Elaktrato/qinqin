# Italian course (standard Italian, ≈ A1–B1)

The course skeleton, the start section's explanations and the reading texts for standard Italian, from the first
sounds to about B1, for English- and German-speaking adults (built as the Spanish course `es-course` was, #207; format:
`docs/contracts/courses/README.md`).

## Authorship and licence

- Author: written for qinqin by the project, drafted by an AI model (Claude, by Anthropic) acting as a native teacher
  of Italian as a foreign language. The sections, the units and their order, the unit themes, the placement of the
  grammar lessons, the words the fill leaves out, the checkpoints, the start section's notes and checks, the reading
  texts and their English and German translations are original; nothing was copied or paraphrased from a textbook, a
  course, a website, a CILS, CELI or PLIDA preparation book or a published word list.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by two agents acting as native-speaker teachers of Italian (one from Bologna; one from Milan who
  teaches English and German speakers) and an adjudicator, not yet by a person (`REVIEW.md`). `humanReviewed` is
  false: the owner checks the first units in use.

## What the pack holds, and what it does not

- `course.json` names no unit words. Each server fills the units from its installed `it-levels` level list (qinqin's
  estimated levels, CC BY-SA 4.0; not the official CILS, CELI or PLIDA levels), by topic (the Italian topic labels,
  `server/internal/topics/labels/it.json`, CC BY-SA 4.0) and by the `it-frequency` rank, so the list never travels
  inside this pack. The fill rule is `docs/contracts/courses/fill.json`.
- `skip` names the written forms of level-list words the fill leaves out: ≈ B1 of `it-levels` is partly the next most
  frequent subtitle words, and a few level-list forms lead to a dictionary entry that is another word (*roma* "a type
  of rice", *fiori* the card suit), so the course leaves them out. The list is the project's choice of single words,
  not a copy of the level list.
- The grammar points are lesson ids of the bundled `it-grammar` pack (English explanations, CC BY-SA 4.0, the project's
  own); the start section opens its sounds-and-spelling lessons. `grammarLanguages` names `it-grammar-de`, the same
  lessons explained in German, which a German interface shows when it is installed.
- The levels are estimates ("≈ A1"), not official levels.

## Conventions

- The Italian is standard Italian as taught in Italy: *tu* and *Lei* (the verb of *lei*, a capital L in letters), *voi*
  for several people, *Loro* only as very formal; the *passato prossimo* for the past of speech, the *passato remoto*
  in a grandfather's story of the past (b1-stories). Regional words and forms are named (*anguria* in Milan,
  *cocomero* in Rome), never taught as the norm.
- Sounds in the explanations are written in IPA between slashes, as in the `it-grammar` sounds lessons.
- Quoted speech inside a paragraph uses «…» in Italian, “…” in English and „…“ in German; dialogue lines open with a
  dash (—). The English is British (*flat*, *mum*), the German standard.
- A text uses the words of its unit and the units before it, plus at most four new words (a name counts as one). The
  test `server/internal/courses/realdata_test.go` checks this against a database seeded with the Italian packs.

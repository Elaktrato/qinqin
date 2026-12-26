# French course (the French of France, ≈ A1–B1)

The course skeleton, the start section's explanations and the reading texts for the standard French of France, from
the first sounds to about B1, for English- and German-speaking adults (built as the Italian course `it-course` was;
format: `docs/contracts/courses/README.md`).

## Authorship and licence

- Author: written for qinqin by the project, drafted by an AI model (Claude, by Anthropic) acting as a native teacher
  of French as a foreign language. The sections, the units and their order, the unit themes, the placement of the
  grammar lessons, the words the fill leaves out, the checkpoints, the start section's notes and checks, the reading
  texts and their English and German translations are original; nothing was copied or paraphrased from a textbook, a course, a website, a DELF or DALF preparation book or
  a published word list.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers of French (three rounds), not yet by a person
  (`REVIEW.md`). `humanReviewed` is false.

## What the pack holds, and what it does not

- `course.json` names no unit words. Each server fills the units from its installed `fr-levels` level list (qinqin's
  estimated levels, CC BY-SA 4.0; not the official DELF or DALF levels), by topic (the French topic labels,
  `server/internal/topics/labels/fr.json`, CC BY-SA 4.0) and by the
  `fr-frequency` rank, so the list never travels inside this pack. The fill rule is
  `docs/contracts/courses/fill.json`.
- `skip` names the written forms of level-list words the fill leaves out: ≈ B1 of `fr-levels` is partly the next most
  frequent subtitle words, among them vulgar and offensive words and English subtitle noise (*bye*, *mile*), and a few
  level-list forms lead to a dictionary entry that is another word (*sommer*, counted from *nous sommes*), so the
  course leaves them out. The list is the project's choice of single words, not a copy of the level list.
- The grammar points are lesson ids of the bundled `fr-grammar` pack (English explanations, CC BY-SA 4.0, the project's
  own); the start section opens its ten sounds-and-spelling lessons. `grammarLanguages` names `fr-grammar-de`, the same
  lessons explained in German, which a German interface shows when it is installed.
- The levels are estimates ("≈ A1"), not official levels.

## Conventions

- The French is the standard French of France: *tu* and *vous*, *on* for *nous* in speech, the *passé composé* for the
  past of speech, the *passé simple* only in a told legend (b1-stories). Belgian, Swiss and Quebec words are named
  (*septante*, *déjeuner* for breakfast), never taught as the norm.
- Sounds in the explanations are written in IPA between slashes, as in the `fr-grammar` sounds lessons.
- Quoted speech inside a paragraph uses « … » in French, “…” in English and „…“ in German; dialogue lines open with a
  dash (—). The English is British (*flat*, *mum*), the German standard.
- A text uses the words of its unit and the units before it, plus at most four new words (a name counts as one). The
  test `server/internal/courses/realdata_test.go` checks this against a database seeded with the French packs.

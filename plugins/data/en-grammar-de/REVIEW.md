# English grammar explained in German: review notes

`humanReviewed: false`. The 113 lessons were written for qinqin by an AI model and **reviewed by agents acting as
British teachers of English, exam writers and native German speakers who teach English, not yet by a person**; the
manifest's attribution and notice say so. Licence: CC BY-SA 4.0 (`LICENSE`).

## How it was made

1. **Syllabus.** One table of 113 rows (level, row, lesson id, label, scope), qinqin's own choice of points per level,
   with the typical mistakes of German and Croatian speakers named in the scope of each row.
2. **Drafts.** One writer agent per fragment, with a brief: British English, examples that work for any learner (the
   Croatian pack reuses them unchanged), the German contrasts in the German explanation only, whole-word gaps, wrong
   answers that are wrong in the whole sentence, a stated `noOrder` on every example, British IPA in the sounds
   lessons. Key words checked against the headwords of the app's English dictionary (`en-words`).
3. **Fresh reviewers, round after round.** Each round gave every fragment to a reviewer that had not seen it before,
   with two roles at once: a British teacher of English (natural British English, true rules, exactly one correct
   filler, the IPA) and a native German speaker who teaches English (correct German, true contrasts, right
   translations). Each round took a new persona (a Cambridge exam writer, an author of grammar books for German
   learners, a DELTA tutor, a school teacher who writes exam papers, a coursebook editor with a BDÜ translator, a
   Cambridge examiner with a Gymnasium teacher), read the logs of the earlier rounds, fixed what it found in place and
   logged every change. Rounds 2 to 7 looked for blocking points only.

## Rounds

| Round | Changes logged | Blocking |
|---|---|---|
| 1 | 197 | 40 |
| 2 | 93 | 81 (mostly `noOrder` flags) |
| 3 | 46 | 34 |
| 4 | 45 | 33 (incl. leftover Croatian references) |
| 5 | 34 | 22 |
| 6 | 37 | 25 (16 `noOrder` flags in one fragment) |
| 7 | 45 | 33 (26 `noOrder` flags) |

The blocking points of the late rounds were mostly `noOrder` flags (an example whose words also make a second
correct order, such as a fronted time phrase or two sentences that read as naturally the other way round, is kept out
of the word-order exercise; the code review of the pull request set 29 more such flags on two-sentence examples),
a few wrong answers that were also correct (Have you just eaten?, he's grown a beard) and over-general rules (may
only with I and we, the subject never left out, some and any never before a singular). The last rounds found no
problem in most fragments. Fixes to the English examples went into `en-grammar-hr` too, and fixes that the
Croatian reviewers found in a statement shared by both packs went into this pack (`en-grammar-hr/REVIEW.md`).

## Accepted on purpose

- Wrong answers that make a grammatical but senseless sentence and test exactly the lesson's point (Did you used to
  ...?, This soup is tasting wonderful, You are careful, the plate is hot) stay: a British marker rejects them.
- American forms are named, never the only wrong answer because they are American.
- Teaching simplifications that the body itself qualifies (yet at the end, all the day) stay.

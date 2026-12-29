# Korean course (Hangul to intermediate)

The course skeleton, the start section's explanations and the reading texts for standard Korean, from the first
letter of Hangul to the intermediate level of the Basic Korean Dictionary (the Korean plan of #209, item K16;
format: `docs/contracts/courses/README.md`).

## Authorship and licence

- Author: written for qinqin by the project, drafted by an AI model (Claude, by Anthropic) acting as a teacher of
  Korean as a foreign language. The sections, the units and their order, the unit themes and topics, the placement of
  the grammar lessons, the checkpoints, the start section's notes and checks, the reading texts and their English and
  German translations are original; nothing was copied or paraphrased from a textbook, a course, a website, TOPIK
  material or a published word or grammar list.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- Review: reviewed by agents acting as native-speaker teachers (a Seoul teacher of Korean and a German teacher of
  Korean, independent of the author), not yet by a person (`REVIEW.md`).

## What the pack holds, and what it does not

- `course.json` names no unit words. Each server fills the units from its installed `ko-levels` level list (the
  learner levels of the National Institute of Korean Language's Basic Korean Dictionary, CC BY-SA 2.0 KR; not TOPIK
  levels), by topic (the Korean topic labels, `server/internal/topics/labels/ko.json`, CC BY-SA 2.0 KR) and by the
  `ko-frequency` rank, so the list never travels inside this pack. The fill rule is `docs/contracts/courses/fill.json`.
- The course has no `skip` list: the dictionary's beginner and intermediate levels are a learners' selection, and
  every word of them has a unit.
- The grammar points are lesson ids of the bundled `ko-grammar` pack (English explanations, CC BY-SA 4.0, the project's
  own): its levels 1 and 2 in the beginner section and its levels 3 and 4 in the intermediate section, every lesson
  once. `grammarLanguages` names `ko-grammar-de`, `ko-grammar-hr`, `ko-grammar-ja`, `ko-grammar-zh`, `ko-grammar-es` and `ko-grammar-ru`, the same lessons
  explained in German, Croatian, Japanese, Chinese, Spanish and Russian, which a German, Croatian, Japanese, Chinese, Spanish or Russian interface shows
  when it is installed.
- The start section's script lessons open the Hangul trainer (Scripts, `hangul`); the trainer's data is not part of
  this pack.

## Conventions

- Standard Korean of Seoul (표준어, 한글 맞춤법). The texts start in the polite 해요체, the formal 합니다체 comes with
  work and with set phrases, and 반말 comes in the intermediate section (the plan's ruling 8.5).
- Korean is written in Hangul only: no romanization anywhere in the course (owner answer Q3). Where a note's example
  is said differently from its spelling, its `reading` is the standard pronunciation in Hangul (한국어 → 한구거), as in
  `ko-grammar`.
- Dialogue lines open with a dash (—); quoted speech uses “…” in English and „…“ in German. The German translations
  use du among friends and family and Sie with strangers, at work and at the doctor's.
- A text uses the words of its unit and the units before it, plus at most four new words (a name counts as one). The
  test `server/internal/courses/realdata_test.go` checks this against a database seeded with the Korean packs.

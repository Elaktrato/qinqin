# Korean practice exam (≈ TOPIK I)

Practice-exam questions for Korean in the style of the reading part of TOPIK I (levels 1 and 2; no listening). The
app draws an exam from them in the layout of `paper.json` and shows a report afterwards (#659).

## Authorship and licence

- Author: written for qinqin by the project. Every question, text, instruction, answer and explanation is original.
  Nothing is copied or paraphrased from a TOPIK paper, a TOPIK preparation book, a teacher's handout, a website or
  other published material. The public description of the TOPIK I paper (40 reading questions in 60 minutes, four
  choices, levels set by the total score) was used to learn its parts, numbers of questions and timing.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- TOPIK is run by the National Institute for International Education (NIIED). This pack is not connected with it;
  its scores are estimates.

## Files

- `authored/<type>.json`: the questions, one file per question type (`AUTHORING.md`).
- `paper.json`: the exam's layout: scoring, minutes, and how many items of each type a full and a short exam draw.
- `exam.json`: built from both by `node scripts/build-exam-pack.mjs --pack plugins/data/ko-exam-topik1`; never edit
  it by hand.

## State

Version 1.0 holds 640 questions (48 topic texts, 96 gap sentences, 48 notices, 48 short texts, 48 main-idea texts,
64 mid-length texts, 32 sentence-order sets, 16 texts to place a sentence in and 80 long texts), about sixteen full
exams with no question repeated. AI agents acting as strict native-speaker teachers reviewed every text and question
(the first 200 in four rounds, the 440 added in version 1.0 in five more), and blind solvers who did not see the
answers matched the key on every question in every round; the
questions they flagged were rewritten and solved again. The wording was checked against the app's beginner word list
(`ko-levels`). Not reviewed by a native speaker.

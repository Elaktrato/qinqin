# Korean practice exam (≈ TOPIK II)

Practice-exam questions for Korean in the style of the reading part of TOPIK II (levels 3 to 6; no listening or
writing). The app draws an exam from them in the layout of `paper.json` and shows a report afterwards (#659).

## Authorship and licence

- Author: written for qinqin by the project. Every question, text, headline, instruction, answer and explanation is
  original. Nothing is copied or paraphrased from a TOPIK paper, a TOPIK preparation book, a teacher's handout, a
  newspaper, a website or other published material; the places, organisations, studies and numbers in the texts are
  invented. The public description of the TOPIK II paper (50 reading questions in 70 minutes, four choices, levels
  set by the total score) was used to learn its parts, numbers of questions and timing.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- TOPIK is run by the National Institute for International Education (NIIED). This pack is not connected with it;
  its scores are estimates.

## Files

- `authored/<type>.json`: the questions, one file per question type (`AUTHORING.md`).
- `paper.json`: the exam's layout: scoring, minutes, and how many items of each type a full and a short exam draw.
- `exam.json`: built from both by `node scripts/build-exam-pack.mjs --pack plugins/data/ko-exam-topik2`; never edit
  it by hand.

## State

Version 1.0 holds 800 questions (32 grammar gaps, 32 similar expressions, 64 ads and notices, 64 notices, graphs and
news items, 48 sentence-order sets, 64 short cloze texts, 48 mid-length texts, 48 headlines, 64 long cloze texts, 48
short texts, 64 main-idea texts, 48 texts to place a sentence in and 64 long texts), about sixteen full exams of 50
questions with no question repeated. AI agents acting as strict native-speaker teachers reviewed every text and question
(the first 250 in four rounds, the 550 added in version 1.0 in three more). Blind solvers who did not see the answers
took every question; the one question they were unsure of and every question they flagged were rewritten and solved
again, and in the last round they matched the key on every question.
Not reviewed by a native speaker.

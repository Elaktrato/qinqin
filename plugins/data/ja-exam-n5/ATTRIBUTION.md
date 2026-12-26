# Japanese practice exam (≈ JLPT N5)

Practice-exam questions for Japanese at about JLPT N5: vocabulary, grammar and reading (no listening). The app draws
an exam from them in the layout of `paper.json` and shows a report afterwards (#659).

## Authorship and licence

- Author: written for qinqin by the project. Every question, reading text, instruction, answer and explanation is
  original. Nothing is copied or paraphrased from a JLPT paper, a JLPT preparation book, a teacher's handout, a
  website or other published material. Reference material may be read to learn the kinds of questions, their
  length and difficulty, never to take questions or texts over.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- JLPT is run by the Japan Foundation and JEES. This pack is not connected with them; its scores are estimates.

## Files

- `authored/<type>.json`: the questions, one file per question type (`AUTHORING.md`).
- `paper.json`: the exam's layout: minutes, and how many items of each type a full and a short exam draw.
- `exam.json`: built from both by `node scripts/build-exam-pack.mjs`; never edit it by hand.

## State

The questions, texts and explanations (in English and Japanese) were written by an AI model. AI agents checked every
question: two solved it without the answers, one read it as a strict native-speaker teacher, and changed questions
were solved and read again. Not reviewed by a native speaker.

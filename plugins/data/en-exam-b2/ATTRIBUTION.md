# English practice exam (≈ B2)

Practice-exam questions for English at about CEFR level B2, in the style of the Cambridge English exams and in British
English: vocabulary and grammar in sentences and in a short text, and reading (short messages, notices matched to
situations, a longer text and an article). There is no listening, writing or speaking part. Explanations are in English,
German and Croatian. The app draws an exam from them in the layout of `paper.json` and shows a report afterwards (#659).

## Authorship and licence

- Author: written for qinqin by the project. Every question, sentence, notice, text, instruction, answer and explanation
  is original. Nothing is copied, translated or paraphrased from a Cambridge English, IELTS or Trinity paper or sample
  test, a preparation book, a teacher's handout, a website or other published material. The pack follows only the
  general kinds of tasks common B2 English exams use.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- The pack is not connected with Cambridge University Press & Assessment, IELTS, Trinity College London or any other
  exam provider; its scores are estimates.

## Files

- `authored/<type>.json`: the questions, one file per question type (`AUTHORING.md`).
- `paper.json`: the exam's layout: scoring (`cefr`), choices per question (3), minutes, and how many items of each type
  a full and a short exam draw.
- `exam.json`: built from both by `node scripts/build-exam-pack.mjs --pack plugins/data/en-exam-b2`; never edit it by
  hand.

## State

Version 1.0 holds 560 questions (96 word-in-context and 96 sentence-grammar questions, 16 grammar texts, 48 short texts,
16 notice-matching sets, 16 longer texts and 16 articles), about 16 full exams with no question repeated. Three review
rounds: blind solvers who did not see the answers took every question, AI agents acting as strict native-speaker
teachers reviewed every item, and the items either flagged were rewritten and checked again. Written by an AI model and
checked by AI agents acting as strict native-speaker teachers and as blind test takers. Not reviewed by a native
speaker.

# Chinese practice exam (≈ HSK 6)

Practice-exam questions for Chinese at about level 6 of the new HSK (HSK 3.0, the 2025 syllabus, in force from July
2026): the reading part (no listening; the level's writing is free writing, left out). The app draws an exam from them
in the layout of `paper.json` and shows a report afterwards (#659).

## Authorship and licence

- Author: written for qinqin by the project, by an AI model (Claude). Every question, text, instruction, answer and
  explanation is original. Nothing is copied or paraphrased from an HSK paper, an HSK preparation book, a teacher's
  handout, a website or other published material. The official description of the new HSK papers (Chinese Testing
  International, "新版HSK（1-6级）考试结构与样题示例", 2025) was read to learn the parts, their numbers of questions and
  their timing; none of its sample questions or their topics is used.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- HSK is run by Chinese Testing International (CTI). This pack is not connected with it; its scores are estimates.

## Files

- `authored/<type>.json`: the questions, one file per question type (`AUTHORING.md`).
- `paper.json`: the exam's layout: scoring, choices per question, minutes (40 for a full exam), and how many items
  of each type a full and a short exam draw.
- `exam.json`: built from both by `node scripts/build-exam-pack.mjs --pack plugins/data/zh-exam-hsk6`; never edit it
  by hand.

## State

Version 1.0 holds 712 questions (36 cloze texts, 36 texts with sentences to put in, 88 long texts), about 17 full
exams with no question repeated. AI agents acting as strict native-speaker teachers reviewed every text and question,
and blind solvers who did not see the answers matched the key on every question; the questions they flagged as weak
were rewritten and solved again. The wording was checked against the HSK 1–6 word list; a few plain compounds the
list does not have (such as 而是) are used. Not reviewed by a native speaker.

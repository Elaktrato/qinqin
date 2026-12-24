# Chinese practice exam (≈ HSK 2)

Practice-exam questions for Chinese at about level 2 of the new HSK (HSK 3.0, the 2025 syllabus, in force from July
2026): reading, and writing characters from pinyin, with pinyin over every word as on the paper (no listening, no picture parts). The app draws an exam from them
in the layout of `paper.json` and shows a report afterwards (#659).

## Authorship and licence

- Author: written for qinqin by the project. Every question, sentence, instruction, answer and explanation is
  original. Nothing is copied or paraphrased from an HSK paper, an HSK preparation book, a teacher's handout, a
  website or other published material. The official description of the new HSK papers (Chinese Testing
  International, "新版HSK（1-6级）考试结构与样题示例", 2025) was read to learn the parts, their numbers of questions and
  their timing; none of its sample questions is used.
- Licence: CC BY-SA 4.0 (Creative Commons Attribution-ShareAlike 4.0 International),
  https://creativecommons.org/licenses/by-sa/4.0/. See `LICENSE`. Credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- HSK is run by Chinese Testing International (CTI). This pack is not connected with it; its scores are estimates.

## Files

- `authored/<type>.json`: the questions, one file per question type (`AUTHORING.md`).
- `paper.json`: the exam's layout: scoring, choices per question, minutes, and how many items of each type a full and
  a short exam draw.
- `exam.json`: built from both by `node scripts/build-exam-pack.mjs --pack plugins/data/zh-exam-hsk2`; never edit it
  by hand.

## State

Version 0.1 holds 100 questions (8 reply-matching and 4 word-bank sets, 20 short texts and 20 characters from pinyin, about four full exams). Every question was solved by a fresh reviewer who did not see the answers,
and every word is on the HSK 1–2 word list (names and numbers aside); the pinyin comes from that list, with the tone
changes of 不 and 一 as the paper prints them. Not reviewed by a native speaker.

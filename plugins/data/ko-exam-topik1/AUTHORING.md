# Writing questions for ko-exam-topik1

How to add practice-exam questions in the style of the reading part of TOPIK I. The format, every rule the check
enforces and the notation of each question type are in
[`docs/contracts/exam-packs/README.md`](../../../docs/contracts/exam-packs/README.md); this page is the practical side.

## Where questions go

- One file per question type in `authored/`, named `<type>.json`, each a JSON list of items, in paper order:
  `topic`, `blank`, `info-search`, `short-text`, `main-idea`, `medium-text`, `sentence-sequence`, `insert-sentence`,
  `long-text`.
- Only `authored/` is edited by hand. `manifest.json`, `paper.json` and `exam.json` (built) belong to the app.
- Ids: `topik1-<type>-0001` and up, in each file. Take the next free number; never reuse the id of a removed question,
  since past reports name it. A question inside an item is the item's id plus `-1`, `-2`, … in order.

## Check your work

```sh
node scripts/build-exam-pack.mjs --pack plugins/data/ko-exam-topik1 --validate
node scripts/build-exam-pack.mjs --pack plugins/data/ko-exam-topik1   # also writes exam.json
```

## What makes a good question

- **Your own words only.** Never copy, translate or lightly reword a question, text or list of choices from a TOPIK
  paper, a preparation book, a worksheet, a website or any other published material, and do not echo the well-known
  sample items. The pack is released under CC BY-SA 4.0, so everything in it must be ours to release.
- **Beginner words and grammar.** Words from the `Beginner` level of `ko-levels` (krdict 초급); names, places, dishes and
  common loanwords where nothing simpler fits, never as the asked word. Grammar of the `ko-grammar` lessons of levels
  1 and 2; no reported speech (-다고/-라고), -(으)ㄴ 지, -기로 하다 or -아/어 달라고 하다.
- **Correct standard Korean**, spaced as the dictionary spaces it (밤늦게, 잘되다, 우리나라, 시험공부), one register per text,
  honorifics kept through the choices about the same person. Dates match the real calendar's weekdays.
- **Exactly one right answer** that a reader can defend from the text, wrong choices that contradict the text (not only
  go beyond it) and are plausible on their own, so no question is answered by common sense alone.
- **Four choices** of similar length and form; the right one is not the longest and does not copy the text word for
  word. Spread the right answer's position.
- In a `blank`, the particle after the gap fits every choice (all end in a consonant, or all in a vowel), and every
  choice is in the same tense.
- In a `topic` item, the answer word does not appear in the text.
- `sentence-sequence`: two choices start with one sentence and two with another, both plausible openers; exactly one
  order is coherent; never `(가)-(나)-(다)-(라)`.
- `insert-sentence`: the sentence fits one place only (a pointing word or a cause that only one place gives).
- **One storyline per text** across all files: no two texts tell the same story or share a main character and a
  situation.
- **An English explanation for every question** (`explanation.en`), one or two sentences.
- **Tag what it tests.** In `blank`, `"tests": {"word": {"form": "병원"}}` (the dictionary form, no reading) or
  `"tests": {"grammar": "ko-grammar:l2-nikka"}`; leave `tests` out for reading questions.

## Review

Each batch goes through rounds of blind solvers (who see no answers) and a strict native-teacher review until a round
finds nothing that must or should change.

# Writing questions for ko-exam-topik2

How to add practice-exam questions in the style of the reading part of TOPIK II. The format, every rule the check
enforces and the notation of each question type are in
[`docs/contracts/exam-packs/README.md`](../../../docs/contracts/exam-packs/README.md); this page is the practical side.

## Where questions go

- One file per question type in `authored/`, named `<type>.json`, each a JSON list of items, in paper order:
  `blank`, `similar-meaning`, `topic`, `info-search`, `sentence-sequence`, `cloze`, `medium-text`, `headline`,
  `cloze-long`, `short-text`, `main-idea`, `insert-sentence`, `long-text`.
- Only `authored/` is edited by hand. `manifest.json`, `paper.json` and `exam.json` (built) belong to the app.
- Ids: `topik2-<type>-0001` and up, in each file. Take the next free number; never reuse the id of a removed question,
  since past reports name it. A question inside an item is the item's id plus `-1`, `-2`, … in order.

## Check your work

```sh
node scripts/build-exam-pack.mjs --pack plugins/data/ko-exam-topik2 --validate
node scripts/build-exam-pack.mjs --pack plugins/data/ko-exam-topik2   # also writes exam.json
```

## What makes a good question

- **Your own words only.** Never copy, translate or lightly reword a question, text, headline or list of choices from
  a TOPIK paper, a preparation book, a worksheet, a newspaper, a website or any other published material. Invent the
  places, organisations, studies and numbers (○○시, 한 조사 결과); never present a real statistic as fact. The pack
  is released under CC BY-SA 4.0, so everything in it must be ours to release.
- **Difficulty rises through the paper**: the first types (blank, similar-meaning, topic, info-search,
  sentence-sequence) at about level 3–4, the middle ones at 4–5, the last ones (cloze-long, main-idea,
  insert-sentence, long-text) at 5–6. Words from the `Beginner` and `Intermediate` levels of `ko-levels` as the base,
  advanced words where a real text of that level uses them; never test an obscure word.
- **Correct standard Korean**, spaced as the dictionary spaces it; written texts in the -다 style, headlines in
  headline style, one register per text. Dates match the real calendar's weekdays; a graph's numbers agree with its
  choices.
- **Exactly one right answer** that a reader can defend from the text; wrong choices contradict the text (no half-true
  choices) and are plausible on their own, so no question is answered by common sense or general knowledge alone.
- **Four choices** of similar length and form; the right one is not the longest and does not copy the text word for
  word. Spread the right answer's position.
- In a `blank`, the words after the gap fit every choice; a `similar-meaning` choice means the same as the underlined
  part in that sentence and no other does; a `topic` answer word does not appear in the text.
- `sentence-sequence`: two choices start with one sentence and two with another, both able to open a text; exactly
  one offered order is coherent; never `(가)-(나)-(다)-(라)`.
- `insert-sentence`: the sentence fits one place only.
- **One subject per text** across all files: no two texts on the same subject or story.
- **An English explanation for every question** (`explanation.en`), one or two sentences.
- **Tag what it tests** where a `ko-grammar` lesson fits exactly (`"tests": {"grammar": "ko-grammar:l4-neurago"}`);
  leave `tests` out for reading questions.

## Review

Each batch goes through rounds of blind solvers (who see no answers) and a strict native-teacher review until a round
finds nothing that must or should change.

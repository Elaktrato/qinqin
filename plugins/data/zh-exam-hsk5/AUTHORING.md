# Writing questions for zh-exam-hsk5

How to add practice-exam questions at about HSK 5 (the new HSK). The format, every rule the check enforces and the
notation of each question type are in [`docs/contracts/exam-packs/README.md`](../../../docs/contracts/exam-packs/README.md);
this page is the practical side.

## Where questions go

- One file per question type in `authored/`, named `<type>.json`, each a JSON list of items, all reading:
  `cloze`, `paragraph-order`, `long-text`.
- Only `authored/` is edited by hand. `manifest.json`, `paper.json` and `exam.json` (built) belong to the app.
- Ids: `hsk5-<type>-0001` and up, in each file. Take the next free number; never reuse the id of a removed question,
  since past reports name it. A question inside an item is the item's id plus `-1`, `-2`, … in order.

## Check your work

```sh
node scripts/build-exam-pack.mjs --pack plugins/data/zh-exam-hsk5 --validate
node scripts/build-exam-pack.mjs --pack plugins/data/zh-exam-hsk5   # also writes exam.json
```

## What makes a good question

- **Your own words only.** Never copy, translate or lightly reword a question, sentence, text or list of choices from
  an HSK paper, a preparation book, a worksheet, a website or any other published material, and stay away from the
  topics of the official sample paper. The pack is released under CC BY-SA 4.0, so everything in it must be ours to
  release.
- **Simplified characters.** The pack is written in simplified Chinese, as the HSK is. A learner whose workspace
  reads traditional gets each drawn exam converted when it starts.
- **Level 5 words.** The language stays within HSK levels 1–5 of the app's word list (`hsk-words`, the 2025
  syllabus); a higher word only where nothing simpler fits, and never as a tested word or a choice. A plain compound
  of listed words that the list happens to lack (而是, 变得, 慢慢) counts as in level.
- **Exactly one right answer.** Read every choice into its gap or place. Cloze distractors are real words of the
  same kind that fail in this sentence (meaning, collocation or grammar), never non-words or loose phrases.
- **Four choices** for `cloze` and `long-text` questions (the paper's `choices`). Wrong choices in long texts are
  believable: a detail the text mentions that does not answer the question, a view it moves past, a half-true
  paraphrase. No absurd or extreme options, and no question that common sense answers without the text. The right
  choice paraphrases rather than copies the text; spread its position.
- **An English explanation for every question** (`explanation.en`), one or two sentences.
- **One topic once.** Each text has its own topic; check the other files before adding one.

## Notation per type

- `cloze`: a `passage` whose text numbers its gaps `[1]`, `[2]`, … in order, and one question per gap with four
  word choices and no `stem` (five gaps per text).
- `long-text`: a `passage` with one text of several paragraphs and four questions.
- `paragraph-order`: no `passage`; a `bank` of five parts of one short text, out of order, and one question per place
  (no `stem`), whose answer is the part that comes there. The bank may not already be in order, and the links between
  parts (这, 后来, 从那天起, a name only one part introduces) must allow one order only.

## Review

Every new text is read by a strict native-speaker teacher (naturalness, level, one right answer), then solved by at
least one reader who has not seen the key. A question the solver gets wrong or flags is rewritten and solved again.

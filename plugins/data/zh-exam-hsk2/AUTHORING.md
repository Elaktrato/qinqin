# Writing questions for zh-exam-hsk2

How to add practice-exam questions at about HSK 2 (the new HSK). The format, every rule the check enforces and the
notation of each question type are in [`docs/contracts/exam-packs/README.md`](../../../docs/contracts/exam-packs/README.md);
this page is the practical side.

## Where questions go

- One file per question type in `authored/`, named `<type>.json`, each a JSON list of items: `match-reply`, `word-bank`, `short-text` (reading), `write-character` (writing).
- Only `authored/` is edited by hand. `manifest.json`, `paper.json` and `exam.json` (built) belong to the app.
- Ids: `hsk2-<type>-0001` and up, in each file. Take the next free number; never reuse the id of a removed question,
  since past reports name it. A question inside an item is the item's id plus `-1`, `-2`, … in order.

## Check your work

```sh
node scripts/build-exam-pack.mjs --pack plugins/data/zh-exam-hsk2 --validate
node scripts/build-exam-pack.mjs --pack plugins/data/zh-exam-hsk2   # also writes exam.json
```

## What makes a good question

- **Your own words only.** Never copy, translate or lightly reword a question, sentence, text or list of choices from
  an HSK paper, a preparation book, a worksheet, a website or any other published material. The pack is released
  under CC BY-SA 4.0, so everything in it must be ours to release.
- **Simplified characters.** The pack is written in simplified Chinese, as the HSK is. A learner whose workspace
  reads traditional gets each drawn exam converted when it starts, and a typed answer counts in either script.
- **Level 2 words.** Every word stays within HSK levels 1–2 of the app's word list (`hsk-words`, the 2025
  syllabus); names and numbers aside.
- **Pinyin over every word.** The paper sets `pinyin`, so every word of a stem, choice, bank option and text is written
  `{word|reading}` (`docs/contracts/exam-packs/README.md`, "Pinyin"), with the reading from `hsk-words` and the tone
  changes the paper prints (`{不|bú}{去|qù}`, `{一|yí}{个|gè}`; before a gap the plain `bù` and `yī`, which give nothing
  away); 过 after a verb is `guo`. Punctuation, gaps and a
  write-character question's pinyin gap stay outside the groups.
- **Exactly one right answer.** In a bank, every question must fit one option only: read each option into each
  stem. A bank has one option more than its questions, so the last answer is not free.
- **Three choices** for `short-text` questions (the paper's `choices`), with believable wrong
  choices that paraphrase rather than copy the text; spread the right answer's position.
- **An English explanation for every question** (`explanation.en`), one or two sentences.
- **Tag what it tests.** In `word-bank`, `"tests": {"word": {"form": "安静", "reading": "ānjìng"}}` (pinyin with tone
  marks); leave `tests` out for reading questions and when no single word fits.

## Notation per type

- `match-reply`: a `bank` of six replies and five sentences (questions), each answered by a different reply.
- `word-bank`: a `bank` of six words and five sentences with one gap `（　　）` each.
- `short-text`: a `passage` with one text of one or two sentences and one question.
- `write-character`: a sentence with one pinyin gap, `{我|wǒ}{很|hěn}（ài）{看|kàn}{书|shū}。`, and `accept`, the
  character. With 80 such items, a tested character may appear elsewhere in the pack; prefer a character the
  pack's other texts rarely use, so that a drawn exam seldom shows it.

# Writing questions for zh-exam-hsk4

How to add practice-exam questions at about HSK 4 (the new HSK). The format, every rule the check enforces and the
notation of each question type are in [`docs/contracts/exam-packs/README.md`](../../../docs/contracts/exam-packs/README.md);
this page is the practical side.

## Where questions go

- One file per question type in `authored/`, named `<type>.json`, each a JSON list of items, all reading:
  `word-bank`, `short-text`, `medium-text`, `passage-sentences`.
- Only `authored/` is edited by hand. `manifest.json`, `paper.json` and `exam.json` (built) belong to the app.
- Ids: `hsk4-<type>-0001` and up, in each file. Take the next free number; never reuse the id of a removed question,
  since past reports name it. A question inside an item is the item's id plus `-1`, `-2`, … in order.

## Check your work

```sh
node scripts/build-exam-pack.mjs --pack plugins/data/zh-exam-hsk4 --validate
node scripts/build-exam-pack.mjs --pack plugins/data/zh-exam-hsk4   # also writes exam.json
```

## What makes a good question

- **Your own words only.** Never copy, translate or lightly reword a question, sentence, text or list of choices from
  an HSK paper, a preparation book, a worksheet, a website or any other published material. The pack is released
  under CC BY-SA 4.0, so everything in it must be ours to release.
- **Simplified characters.** The pack is written in simplified Chinese, as the HSK is. A learner whose workspace
  reads traditional gets each drawn exam converted when it starts, and a typed answer counts in either script.
- **Level 4 words.** The asked words and the language around them stay within HSK levels 1–4 of the app's word list
  (`hsk-words`, the 2025 syllabus). Check every sentence against it; a level-5 word only where nothing simpler fits,
  never as the asked word.
- **Exactly one right answer.** In a bank, every question must fit one option only: read each option into each
  stem. A `word-bank` bank has one option more than its questions, so the last answer is not free. A
  `passage-sentences` bank has one sentence per blank, as on the paper; the grammar around each blank (虽然……但是,
  不但……也, a subject or object that only one sentence supplies) must make every sentence fit one blank only.
- **Four choices** for `short-text` and `medium-text` questions (the paper's `choices`), with believable wrong
  choices that paraphrase rather than copy the text; spread the right answer's position.
- **An English explanation for every question** (`explanation.en`), one or two sentences.
- **Tag what it tests.** In `word-bank`, `"tests": {"word": {"form": "安静", "reading": "ānjìng"}}` (pinyin with tone
  marks); leave `tests` out for reading questions and when no single word fits.

## Notation per type

- `word-bank`: a `bank` of six words and five sentences with one gap `（　　）` each; some or all of a set's
  sentences may be two-line dialogues (`A：…\nB：…`).
- `short-text`: a `passage` with one text of two or three sentences and one question.
- `medium-text`: a `passage` with one longer text and two questions.
- `passage-sentences`: a `passage` whose text numbers its blanks `[1]`, `[2]`, … in order, a `bank` with the sentence
  (or part of a sentence) for each blank, and one question per blank with no `stem`.

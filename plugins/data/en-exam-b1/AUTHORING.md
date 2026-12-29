# Writing questions for en-exam-b1

How to add practice-exam questions for English at about CEFR B1. The format, every rule the check enforces and the
notation of each question type are in
[`docs/contracts/exam-packs/README.md`](../../../docs/contracts/exam-packs/README.md); this page is the practical side.

## Where questions go

- One file per question type in `authored/`, named `<type>.json`, each a JSON list of items: `context` (vocabulary),
  `grammar-form`, `text-grammar` (grammar), `short-text`, `match-texts`, `medium-text`, `long-text` (reading).
- Only `authored/` is edited by hand. `manifest.json`, `paper.json` and `exam.json` (built) belong to the app.
- Ids: `b1-<type>-0001` and up, in each file. Take the next free number; never reuse the id of a removed question, since
  past reports name it. A question inside an item is the item's id plus `-1`, `-2`, … in order.

## Check your work

```sh
node scripts/build-exam-pack.mjs --pack plugins/data/en-exam-b1 --validate
node scripts/build-exam-pack.mjs --pack plugins/data/en-exam-b1   # also writes exam.json
```

## What makes a good question

- **Your own words only.** Never copy, translate or lightly reword a question, text, notice or task from a Cambridge
  English, IELTS or Trinity paper or sample test, a textbook, a worksheet, a website or any other published material,
  and don't reuse well-known model-test scenarios. The pack follows only the kinds of tasks of the Cambridge English
  exams. It is released under CC BY-SA 4.0, so everything in it must be ours.
- **B1 English.** Asked words are mostly common B1 words, some A2; the wording around them stays within A1 to B1 and
  obvious everyday words. A B2 word only rarely, never as the asked word or needed for the answer. B1 grammar (past
  perfect, present perfect continuous, the passive, zero to third conditionals and unless, wish, reported statements and
  questions, modals of deduction and in the past, gerund or infinitive, used to and be used to, non-defining relative
  clauses, phrasal verbs, question tags, so and such) plus A1 and A2. Correct, natural British English (spelling and
  usage) as written in the UK today.
- **Exactly one right answer**, with three choices (the paper's `choices`): wrong choices are believable (a typical
  learner mistake, a related word) but impossible in the sentence; no question can be answered by common sense alone.
  Spread the right answer's position evenly.
- **Explanations** in English, German and Croatian (`explanation.en`, `explanation.de` and `explanation.hr`), one or two
  sentences; never name a choice by its letter or position.
- **Gaps** are `（　　）` (full-width brackets around ideographic spaces); the app draws them as a blank line in English.
- **Tag what it tests.** `context`: `"tests": {"word": {"form": "station"}}` (nouns without article, verbs in the base
  form); `grammar-form` and `text-grammar`: `"tests": {"grammar": "en-grammar-de:<lesson id>"}` (the report links the
  same lesson in `en-grammar-hr` when only that pack is installed); reading questions have no `tests`.
- **One story per text.** Keep a list of the situations and stories of every text and notice set; no two items tell the
  same story, across all types.

## Notation per type

- `context`, `grammar-form`: a sentence (or a two-line dialogue) with one gap and three choices.
- `text-grammar`: a short text with blanks `[1]` … `[n]`, one question per blank with an empty stem.
- `short-text`: a short message, note or sign with one or two questions; `medium-text`: a longer text with four;
  `long-text`: an article or forum post of about 300 to 350 words with five.
- `match-texts`: a `bank` of up to 7 short notices on one theme and up to 5 situations (questions without `choices`),
  each fitting exactly one notice, no notice twice; the rest fit no situation.

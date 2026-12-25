# Writing questions for de-exam-b2

How to add practice-exam questions for German at about CEFR B2. The format, every rule the check enforces and the
notation of each question type are in [`docs/contracts/exam-packs/README.md`](../../../docs/contracts/exam-packs/README.md);
this page is the practical side.

## Where questions go

- One file per question type in `authored/`, named `<type>.json`, each a JSON list of items: `context` (vocabulary),
  `grammar-form`, `text-grammar` (grammar), `short-text`, `match-texts`, `medium-text`, `long-text` (reading).
- Only `authored/` is edited by hand. `manifest.json`, `paper.json` and `exam.json` (built) belong to the app.
- Ids: `b2-<type>-0001` and up, in each file. Take the next free number; never reuse the id of a removed question,
  since past reports name it. A question inside an item is the item's id plus `-1`, `-2`, … in order.

## Check your work

```sh
node scripts/build-exam-pack.mjs --pack plugins/data/de-exam-b2 --validate
node scripts/build-exam-pack.mjs --pack plugins/data/de-exam-b2   # also writes exam.json
```

## What makes a good question

- **Your own words only.** Never copy, translate or lightly reword a question, text, notice or task from a Goethe,
  telc or ÖSD paper or model test, a textbook, a worksheet, a website or any other published material, and don't
  reuse well-known model-test scenarios. The pack is released under CC BY-SA 4.0, so everything in it must be ours.
- **B2 German.** Asked words come mostly from the app's estimated B2 words (`de-levels`), some from B1; the wording
  around them stays within A1 to B2 and words of educated everyday use. B2 grammar (state passive and passive
  alternatives, Konjunktiv I in reported speech, participle attributes, nominal style, Futur II and modal verbs for
  assumptions, als ob, genitive prepositions, falls/sofern/sobald, noun-verb phrases, modal particles, concessive and
  causal connectors, haben/sein + zu, adjectives with prepositions) plus A1 to B1. Correct, natural standard German
  as written in Germany today.
- **One topic area per type**, so stories don't repeat: private emails and posts (`text-grammar`), work and official
  messages (`short-text`), offers and services (`match-texts`), personal experiences (`medium-text`), articles and
  interviews (`long-text`).
- **Exactly one right answer**, with three choices (the paper's `choices`): wrong choices are believable (a typical
  learner mistake, a related word) but impossible in the sentence; no question can be answered by common sense alone.
  Spread the right answer's position evenly.
- **Explanations** in English and Croatian (`explanation.en`, `explanation.hr`), one or two sentences; never name a
  choice by its letter or position.
- **Gaps** are `（　　）` (full-width brackets around ideographic spaces); the app draws them as a blank line in German.
- **Tag what it tests.** `context`: `"tests": {"word": {"form": "Bahnhof"}}` (nouns without article, verbs in the
  infinitive); `grammar-form` and `text-grammar`: `"tests": {"grammar": "de-grammar-en:<lesson id>"}` (the report
  links the same lesson in `de-grammar-hr` when only that pack is installed); reading questions have no `tests`.
- **One story per text.** Keep a list of the situations and stories of every text and notice set; no two items tell
  the same story, across all types.

## Notation per type

- `context`, `grammar-form`: a sentence (or a two-line dialogue) with one gap and three choices.
- `text-grammar`: a short text with blanks `[1]` … `[n]`, one question per blank with an empty stem.
- `short-text`: a short message, note or sign with one or two questions; `medium-text`: a longer text with four;
  `long-text`: an article, interview or commentary of about 400 to 480 words with five.
- `match-texts`: a `bank` of up to 7 short notices on one theme and up to 5 situations (questions without
  `choices`), each fitting exactly one notice, no notice twice; the rest fit no situation.

# Exam packs

Practice exams for one level of one language (#659): `ja-exam-n1` holds questions at about JLPT N1. An exam pack
is a collection of questions, each tagged with its section, its question type and, optionally, the dictionary word
or grammar lesson it tests, and the paper the level's exam follows. A practice exam draws its questions from the
collection at random, type by type, as many as the paper asks; a reading text and its questions are one item, so
they are always drawn together and shown on one screen. There is no listening part.

Nothing in a pack is taken from a JLPT paper, a preparation book or other published material
(`plugins/data/ja-exam-n1/AUTHORING.md`).

## Authored files and the build

A pack is written as one JSON file per question type under `authored/`, named `<type>.json`, each a list of items,
plus `paper.json` (below). `node scripts/build-exam-pack.mjs [--pack <dir>]` (default `plugins/data/ja-exam-n1`)
checks them and writes `exam.json`, the file the server imports; it prints, per type, the items and questions there
are and warns when a full exam would draw more items than there are.

- `--validate` checks the authored files and `paper.json` only (the command to run while writing questions);
- `--check` also fails when `exam.json` is not what the build would write (CI).

The checks are the rules below; the build also checks that a `tests.grammar` lesson exists in the grammar pack it
names (`plugins/data/<pack>/lessons.json`) and warns about two questions with the same stem.

## Question types

In exam order. A type's `section` is fixed.

| Type | Section | Item | Stem |
|---|---|---|---|
| `kanji-reading` | `vocab` | one question | the sentence, the asked word underlined once as `__…__` |
| `context` | `vocab` | one question | the sentence with one gap `（　　）` |
| `paraphrase` | `vocab` | one question | the sentence, the word to paraphrase underlined once as `__…__` |
| `usage` | `vocab` | one question | the word whose use is asked; the choices are sentences using it |
| `grammar-form` | `grammar` | one question | the sentence with one gap `（　　）` |
| `sentence-order` | `grammar` | one question | the sentence with four blanks `＿＿＿`, one of them `＿★＿` |
| `text-grammar` | `grammar` | a text with questions | the text marks its blanks `[1]`, `[2]`, …; question stems may be empty |
| `short-text` | `reading` | a text with questions | each question's stem is the question |
| `medium-text` | `reading` | a text with questions | |
| `long-text` | `reading` | a text with questions | |
| `compare-texts` | `reading` | two or more texts with questions | |
| `opinion-text` | `reading` | a text with questions | |
| `info-search` | `reading` | a text with questions | tables as lines `\| a \| b \|` |

A gap is `（` and `）` with only spaces (ASCII or U+3000) between them. An underline is two underscores on each side
of text holding no underscore. A blank is exactly `＿＿＿` (three U+FF3F) or `＿★＿`.

## Items

A single question:

```json
{
  "id": "n1-context-0001",
  "section": "vocab",
  "type": "context",
  "stem": "新しい制度の導入には、まだ多くの（　　）が残っている。",
  "choices": ["課題", "主題", "議題", "宿題"],
  "answer": 0,
  "explanation": {"en": "課題: a problem still to be solved."},
  "tests": {"word": {"form": "課題", "reading": "かだい"}}
}
```

A text item (`label` only when the passage holds several texts, each with its own label):

```json
{
  "id": "n1-short-text-0001",
  "section": "reading",
  "type": "short-text",
  "passage": {"texts": [{"text": "…"}]},
  "questions": [
    {"id": "n1-short-text-0001-1", "stem": "筆者の考えに合うものはどれか。", "choices": ["…", "…", "…", "…"],
     "answer": 2, "explanation": {"en": "…"}}
  ]
}
```

- `id`: `<level>-<type>-` and four to six digits (`n1-context-0001`), unique in the pack and never reused for
  another question, also after one is removed. A text item's questions are its id plus `-1`, `-2`, … in order.
- `choices`: exactly four, distinct and non-empty after trimming. `answer`: the index of the right one, 0 to 3.
- `explanation`: per language, `en` required (other keys are language codes such as `de` or `zh-Hans`); shown in the
  report under a missed question.
- `tests` (optional): `{"word": {"form", "reading"}}` (the dictionary word: written form and, optionally, kana
  reading) or `{"grammar": "<pack>:<lessonId>"}` (`ja-grammar:n1-toareba`), not both. The report offers the word to
  add to a deck and the lesson to repeat.
- `sentence-order` only: `order` lists the four choice indexes in their right order, each once, and `answer` is the
  choice that goes in the `★` blank, `order[i]` where blank `i` is the starred one.
- `text-grammar`: the blanks `[1]` … `[n]` are numbered from 1 in order across the texts, one question per blank,
  in that order.
- A single question has no `passage` or `questions`; a text item has none of the single-question fields (`stem`,
  `choices`, `answer`, `order`, `explanation`, `tests`) at its top. Its questions have the single-question fields
  without `section` and `type`. A text item has 1 to 10 questions and 1 to 4 texts (`compare-texts` at least 2).
- Unknown members are refused.

## paper.json

The exam a level follows:

```json
{
  "level": "n1",
  "minutes": 110,
  "shortMinutes": 30,
  "types": [
    {"type": "kanji-reading", "items": 6, "short": 2, "instruction": {"ja": "下線の言葉の読み方として、…"}}
  ]
}
```

- `level`: 1 to 8 of `a-z` and `0-9`, the prefix of every id.
- `minutes` (1 to 300) is the full exam's time, `shortMinutes` the short exam's, no longer.
- `types`: known types, each once, in exam order; `items` (1 to 100) is how many items a full exam draws of the type,
  `short` (0 to `items`) how many a short exam draws; `instruction` is the line printed above the type, in the
  pack's language (required) and optionally others.

## exam.json

What the build writes and the server imports (type `exam`, format `exam-json`, one language, the usual manifest):

```json
{"version": 1, "language": "ja", "level": "n1", "paper": {"minutes": 110, "shortMinutes": 30, "types": […]},
 "items": […]}
```

`paper` is `paper.json` without `level`; `items` are the authored items, type by type in exam order and in file order
within a type. The server stores the file as imported (registry table `exam_packs`) and refuses it unless every rule
above holds, unknown members included, and nothing follows the object.

## Limits

exam.json at most 16 MiB and UTF-8; at most 20,000 items; a stem at most 2,000 bytes, a choice 1,000, an explanation
4,000 per language, a text 16,000, a label 200, a word's form and reading 200 each, an instruction 1,000.

Fixture: `items.json` (valid and refused items; Go: `server/internal/exampacks/contract_test.go`, Node:
`scripts/build-exam-pack.test.mjs`).

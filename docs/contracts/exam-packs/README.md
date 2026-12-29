# Exam packs

Practice exams for one level of one language (#659): `ja-exam-n1` to `ja-exam-n5` hold questions at about JLPT N1 to N5, `zh-exam-hsk1` to
`zh-exam-hsk6` questions at about HSK 1 to 6 (the new HSK, in force from July 2026), `de-exam-a1` to `de-exam-b2` German questions at
about CEFR A1 to B2 (the kinds of tasks of common German exams, scored `cefr`), `es-exam-a1` to `es-exam-b2`,
`fr-exam-a1` to `fr-exam-b2`, `it-exam-a1` to `it-exam-b2`, `en-exam-a1` to `en-exam-b2` and `ru-exam-a1` to
`ru-exam-b2` Spanish, French, Italian, English and Russian questions at about CEFR A1 to B2 (the same paper, in the
style of the DELE, DELF, CELI, Cambridge English and TORFL exams, scored `cefr`), `ko-exam-topik1` and `ko-exam-topik2` questions in the
style of the reading parts of TOPIK I (levels 1 and 2) and TOPIK II (levels 3 to 6). An exam pack
is a collection of questions, each tagged with its section, its question type and, optionally, the dictionary word
or grammar lesson it tests, and the paper the level's exam follows. A practice exam draws its questions from the
collection at random, type by type, as many as the paper asks; a reading text and its questions are one item, so
they are always drawn together and shown on one screen. There is no listening part.

Nothing in a pack is taken from a JLPT, HSK, TOPIK, DELE, DELF, CELI, Cambridge, TORFL or other exam paper, a preparation book or other published material
(`plugins/data/ja-exam-n1/AUTHORING.md`, `plugins/data/ja-exam-n2/AUTHORING.md`, `plugins/data/ja-exam-n3/AUTHORING.md`, `plugins/data/ja-exam-n4/AUTHORING.md`, `plugins/data/ja-exam-n5/AUTHORING.md`, `plugins/data/zh-exam-hsk1/AUTHORING.md` to `plugins/data/zh-exam-hsk6/AUTHORING.md`, `plugins/data/de-exam-a1/AUTHORING.md`, `plugins/data/de-exam-a2/AUTHORING.md`, `plugins/data/de-exam-b1/AUTHORING.md`, `plugins/data/de-exam-b2/AUTHORING.md`, `plugins/data/es-exam-a1/AUTHORING.md`, `plugins/data/es-exam-a2/AUTHORING.md`, `plugins/data/es-exam-b1/AUTHORING.md`, `plugins/data/es-exam-b2/AUTHORING.md`, `plugins/data/fr-exam-a1/AUTHORING.md`, `plugins/data/fr-exam-a2/AUTHORING.md`, `plugins/data/fr-exam-b1/AUTHORING.md`, `plugins/data/fr-exam-b2/AUTHORING.md`, `plugins/data/it-exam-a1/AUTHORING.md`, `plugins/data/it-exam-a2/AUTHORING.md`, `plugins/data/it-exam-b1/AUTHORING.md`, `plugins/data/it-exam-b2/AUTHORING.md`, `plugins/data/en-exam-a1/AUTHORING.md`, `plugins/data/en-exam-a2/AUTHORING.md`, `plugins/data/en-exam-b1/AUTHORING.md`, `plugins/data/en-exam-b2/AUTHORING.md`, `plugins/data/ru-exam-a1/AUTHORING.md`, `plugins/data/ru-exam-a2/AUTHORING.md`, `plugins/data/ru-exam-b1/AUTHORING.md`, `plugins/data/ru-exam-b2/AUTHORING.md`, `plugins/data/ko-exam-topik1/AUTHORING.md`, `plugins/data/ko-exam-topik2/AUTHORING.md`).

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

A type's `section` is fixed; the paper sets the order. The JLPT types:

| Type | Section | Item | Stem |
|---|---|---|---|
| `kanji-reading` | `vocab` | one question | the sentence, the asked word underlined once as `__…__` |
| `orthography` | `vocab` | one question | the sentence, the asked word underlined once as `__…__` (written for qinqin in kana, with spellings in kanji as the choices; the check enforces only the underline) |
| `word-formation` | `vocab` | one question | the sentence with one gap `（　　）` (written for qinqin for a prefix, suffix or part of a compound) |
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

The HSK types (sections `reading` and `writing`):

| Type | Section | Item | Stem |
|---|---|---|---|
| `match-reply` | `reading` | a bank with questions | each question's stem is a sentence; the bank holds the replies |
| `word-bank` | `reading` | a bank with questions | each stem holds one gap `（　　）`; the bank holds the words |
| `short-text` | `reading` | a text with questions | as above |
| `medium-text` | `reading` | a text with questions | as above |
| `passage-sentences` | `reading` | a text and a bank with questions | none needed: the text numbers its blanks `[1]` … `[n]`; the bank holds the sentences (or parts) that fill them |
| `cloze` | `reading` | a text with questions | as `text-grammar`: the text marks its blanks `[1]`, `[2]`, …, each question offers the words for its blank; stems may be empty |
| `paragraph-order` | `reading` | a bank with questions | none needed: the bank holds the parts of a text out of order; question 1 asks which part comes first, question 2 which comes second, … |
| `write-character` | `writing` | one question | the sentence with one gap holding the pinyin of the character to write, `（yě）` |

A CEFR paper (German) uses the vocabulary, grammar and reading types above (`context`, `grammar-form`, `text-grammar`,
`short-text`, `medium-text`, …) and:

| Type | Section | Item | Stem |
|---|---|---|---|
| `match-texts` | `reading` | a bank with questions | each question's stem is a person's situation; the bank holds short notices or ads, one of which fits it |

The TOPIK types (section `reading`; a TOPIK paper may also use `short-text`, `medium-text`, `long-text`, `info-search`
and `cloze`):

| Type | Section | Item | Stem |
|---|---|---|---|
| `topic` | `reading` | a text with questions | the question (what the text is about) |
| `blank` | `reading` | one question | one or two sentences with one gap `（　　）` |
| `similar-meaning` | `reading` | one question | the sentence, the part to match in meaning underlined once as `__…__` |
| `main-idea` | `reading` | a text with questions | the question (the writer's main idea) |
| `sentence-sequence` | `reading` | a text with questions | the text holds the sentences `(가)` … `(라)` shuffled, one a line; the choices are orders such as `(나)-(가)-(라)-(다)` |
| `insert-sentence` | `reading` | a text with questions | the text marks its places `㉠` … `㉣`; the first question's stem ends in the sentence to place, `<…>` |
| `headline` | `reading` | a text with questions | the text is a newspaper headline; the question asks what it says |
| `cloze-long` | `reading` | a text with questions | as `cloze`, a longer text (TOPIK II has both) |

A gap is `（` and `）` with only spaces (ASCII or U+3000) between them. An underline is two underscores on each side
of text holding no underscore. A blank is exactly `＿＿＿` (three U+FF3F) or `＿★＿`. A pinyin gap is `（` and `）`
around pinyin only: Latin letters, tone-marked vowels, `ü` and spaces. A gap is written so in every language; a client
draws it as printed in a Japanese, Chinese or Korean stem and as a blank line in another (German).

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
- `choices`: exactly as many as the paper's `choices` (4 unless it says 3; `sentence-order` always 4), distinct and
  non-empty after trimming. `answer`: the index of the right one.
- `explanation`: per language, `en` required (other keys are language codes such as `de` or `zh-Hans`); shown in the
  report under a missed question.
- `tests` (optional): `{"word": {"form", "reading"}}` (the dictionary word: written form and, optionally, kana
  reading) or `{"grammar": "<pack>:<lessonId>"}` (`ja-grammar:n1-toareba`), not both. The report offers the word to
  add to a deck and the lesson to repeat.
- `sentence-order` only: `order` lists the four choice indexes in their right order, each once, and `answer` is the
  choice that goes in the `★` blank, `order[i]` where blank `i` is the starred one.
- `text-grammar` and `cloze`: the blanks `[1]` … `[n]` are numbered from 1 in order across the texts, one question
  per blank, in that order.
- A single question has no `passage` or `questions`; a text item has none of the single-question fields (`stem`,
  `choices`, `answer`, `order`, `explanation`, `tests`) at its top. Its questions have the single-question fields
  without `section` and `type`. A text item has 1 to 10 questions and 1 to 4 texts (`compare-texts` at least 2).
- A bank item (`match-reply`, `word-bank`, `paragraph-order`, `match-texts`) has a `bank` of 3 to 7 distinct options and 1 to 10
  questions, no more than the bank's options, and nothing else of a text item (no `passage`). Its questions have no
  `choices`: `answer` is the index of a bank option, and no two questions of the item share one, as on the paper (each
  option used once at most, the rest are distractors).

  ```json
  {"id": "hsk3-word-bank-0001", "section": "reading", "type": "word-bank",
   "bank": ["健康", "突然", "习惯", "满意", "安静", "经过"],
   "questions": [{"id": "hsk3-word-bank-0001-1", "stem": "图书馆里很（　　），大家都在看书。", "answer": 4,
                  "explanation": {"en": "…"}, "tests": {"word": {"form": "安静", "reading": "ānjìng"}}}]}
  ```

- A `passage-sentences` item is a bank item with a `passage` as well: its texts number their blanks `[1]` … `[n]`
  from 1 in order, one question per blank in that order (as `text-grammar`), and a question's `stem` may be empty or
  left out. Each blank takes a different bank option; a bank as long as the blanks has no distractor.

  ```json
  {"id": "hsk4-passage-sentences-0001", "section": "reading", "type": "passage-sentences",
   "passage": {"texts": [{"text": "周末我常常去爬山。山不高，路也不难走，[1]。山上空气新鲜，[2]。"}]},
   "bank": ["一个小时就能到山顶", "站在山顶能看到整个城市", "我们会在山下的小饭馆吃饭"],
   "questions": [{"id": "hsk4-passage-sentences-0001-1", "answer": 0, "explanation": {"en": "…"}},
                 {"id": "hsk4-passage-sentences-0001-2", "answer": 1, "explanation": {"en": "…"}}]}
  ```

- A `paragraph-order` item is a bank item whose bank holds the parts of one text out of order and whose questions,
  one per bank option, take the places 1, 2, … in turn: question `i`'s `answer` is the part that comes `i`th. Every
  part is used once, so there is no distractor; the bank is not already in the right order (some answer differs from
  its question's place); a question's `stem` may be empty or left out.

  ```json
  {"id": "hsk5-paragraph-order-0001", "section": "reading", "type": "paragraph-order",
   "bank": ["第二天一早，他又去了那家书店，可是那本书已经被人买走了。", "上个月，小林在一家旧书店里看到一本很喜欢的书。",
            "从那以后，他遇到喜欢的东西，总是当时就决定。", "当时他觉得有点儿贵，想回家考虑考虑再说。"],
   "questions": [{"id": "hsk5-paragraph-order-0001-1", "answer": 1, "explanation": {"en": "…"}},
                 {"id": "hsk5-paragraph-order-0001-2", "answer": 3, "explanation": {"en": "…"}},
                 {"id": "hsk5-paragraph-order-0001-3", "answer": 0, "explanation": {"en": "…"}},
                 {"id": "hsk5-paragraph-order-0001-4", "answer": 2, "explanation": {"en": "…"}}]}
  ```

- A `write-character` question has no `choices` or `answer` but `accept`: 1 to 4 accepted answers (the character,
  without spaces around it). A typed answer is right when, trimmed, it is one of them.

  ```json
  {"id": "hsk3-write-character-0001", "section": "writing", "type": "write-character",
   "stem": "她们已经出发了，咱们（yě）走吧。", "accept": ["也"], "explanation": {"en": "…"}}
  ```

- A word's `reading` is kana for Japanese and pinyin for Chinese.
- Unknown members are refused.

## Pinyin

On a paper with `pinyin: true`, every word of a stem, a choice, a bank option, a text and a text's label is written
`{word|reading}`: the word is 1 to 16 Han characters, the reading its pinyin with tone marks (letters, `ü`, `'` and
spaces, at most 96 bytes), as the paper prints it over the word (`{不|bú}` with its tone change). No Han character
stands outside a group, and no `{` or `}` outside one; punctuation, gaps, numbered blanks and a write-character
question's pinyin gap `（chá）` stay outside. Explanations, `accept` and `tests` are written plain. A client draws
each group as the word with its reading over it (also in a label, a table cell or an underlined part; a choice may
show its words' pinyin on a line under it instead), converts the
plain words for a learner who reads traditional (一只 → 一隻 across groups), and reads `{不|bú}{去|qù}` as 不去 wherever
it needs the plain words (the tutor's note). A paper without `pinyin` holds no `{…|…}` group.

```json
{"id": "hsk1-short-text-0001", "section": "reading", "type": "short-text",
 "passage": {"texts": [{"text": "{我|wǒ}{今天|jīntiān}{不|bú}{去|qù}{学校|xuéxiào}。"}]},
 "questions": [{"id": "hsk1-short-text-0001-1", "stem": "{他|tā}{今天|jīntiān}：",
                "choices": ["{去|qù}{学校|xuéxiào}", "{不|bú}{去|qù}{学校|xuéxiào}", "{在|zài}{学校|xuéxiào}"],
                "answer": 1, "explanation": {"en": "…"}}]}
```

## paper.json

The exam a level follows:

```json
{
  "level": "n1",
  "scoring": "jlpt",
  "choices": 4,
  "minutes": 110,
  "shortMinutes": 30,
  "types": [
    {"type": "kanji-reading", "items": 6, "short": 2, "instruction": {"ja": "下線の言葉の読み方として、…"}}
  ]
}
```

- `level`: 1 to 8 of `a-z` and `0-9`, the prefix of every id (`n1`, `hsk3`).
- `scoring` (optional): `jlpt` (the default), `hsk`, `cefr` or `topik`, how a report scores the exam ("Scores") and
  how its choices are marked (1–4 on a `jlpt` paper, A–G on an `hsk` one, a–g on a `cefr` one, ①–④ on a `topik`
  one). Only an absent
  `scoring` or `choices` means the default; an empty, zero or null one is refused, and so is a member in another letter
  case.
- `choices` (optional): 3 or 4 (the default), the choices of every choice question but `sentence-order`.
- `pinyin` (optional, `hsk` papers only): `true` when every word carries its pinyin, as on the HSK 1 and 2 papers
  ("Pinyin" below); absent or `false` otherwise.
- `minutes` (1 to 300) is the full exam's time, `shortMinutes` the short exam's, no longer.
- `types`: known types, each once, in exam order (the paper's own order, but each section's types together and the
  sections in the order vocab, grammar, reading, writing); an `hsk` paper has only reading and writing types, a `jlpt`
  or `cefr` paper no writing types, a `topik` paper only reading types; `items` (1 to 100) is how many items a full
  exam draws of the type,
  `short` (0 to `items`) how many a short exam draws; `instruction` is the line printed above the type, in the
  pack's language (required) and optionally others.

## exam.json

What the build writes and the server imports (type `exam`, format `exam-json`, one language, the usual manifest):

```json
{"version": 1, "language": "ja", "level": "n1", "paper": {"minutes": 110, "shortMinutes": 30, "types": […]},
 "items": […]}
```

A pack whose paper is not scored as the JLPT (HSK, CEFR) also writes `scoring` and `choices`:

```json
{"version": 1, "language": "zh", "level": "hsk3",
 "paper": {"scoring": "hsk", "choices": 3, "minutes": 40, "shortMinutes": 15, "types": […]}, "items": […]}
```

`paper` is `paper.json` without `level`; `items` are the authored items, type by type in the paper's order and in file order
within a type. The server stores the file as imported (registry table `exam_packs`) and refuses it unless every rule
above holds, unknown members included (also a null member or one spelled in another letter case), and nothing follows the object.

## Routes

- `GET /api/exam-packs?language=` (public): the installed exam packs of a language, by pack id, each with its credits,
  `hash`, `level`, `minutes`, `shortMinutes`, `scoring` (`jlpt`, `hsk`, `cefr` or `topik`) and `types` (the paper's types in exam order: `type`, `section`, `items`,
  `short`, `instruction`, and `available`, the items the pack holds of the type).
- `GET /api/exam-packs/{id}` (signed in): the same pack and its `items` as exam.json writes them, answers and
  explanations included. 404 for an unknown pack.
- Offline: the service worker keeps both GETs per signed-in session (`apps/web/src/lib/pwa/sw/classify.ts`), and the
  exams screen fetches every listed pack once while online, so an exam can be started without a connection.
- `POST /api/exam-packs/words` `{language, words: [{form, reading?}]}` (signed in, at most 200 words): per word, in
  order, the dictionary entry it resolves to as a deck pack's word does (`decks`, "Resolving"), as a deck entry with one
  gloss, or `null`.
- `POST /api/exams/tutor` `{language, level, facts, explanationLanguage?}` (signed in, an AI key): the tutor's note,
  `{provider, model, text}` (below).

## Exams

The client draws, times and grades an exam; the server only serves the pack. An exam is full (every type, `items`
each), short (`short` each, types with 0 left out) or one section's part (that section's types, `items` each). Per
type, in paper order, it takes the items the learner never drew first, in random order, then the ones drawn longest
ago (by the learner's `exam` events of the same pack). A full exam allows `minutes`, a short one `shortMinutes`, a
part its share of `minutes` by questions, at least 5. When the time ends the exam is handed in as it stands. The running exam is kept on the device; one whose time ran out while the learner was away is handed in, as it
stands, the next time the practice exams open (or before a new exam replaces it). A running exam not opened again
within 30 days after its time ended is dropped without an event. A hand-in keeps its event with the running exam before it sends it, so one cut off (the app
closed, the page reloaded) is sent again with the same event id, and stored once, the next time the practice exams open.

A handed-in exam is one `exam` study event (`events/README.md`), through the outbox, members in this order:

```json
{"pack": "ja-exam-n1", "version": "1", "level": "n1", "mode": "full", "minutes": 110, "seconds": 5980,
 "items": [{"id": "…", "section": "vocab", "type": "context", "questions": [{…}]},
           {"id": "…", "section": "reading", "type": "short-text", "texts": [{"text": "…"}], "questions": [{…}]}],
 "answers": {"n1-context-0001": 2}}
```

An HSK, CEFR or TOPIK exam writes its `"scoring"` (`hsk`, `cefr`, `topik`) after `level` (absent means `jlpt`). `mode` is `full`, `short` or `part`; a
part names its `part` (a section) after `mode`. `items` copies each drawn item
(a single question as one question with no `texts`), so a report reads the same after the pack changes. The copied
questions keep their explanation in English and the interface language only. The payload stays at or under 60 KiB
of JSON (a backup restore refuses an event over 64 KiB): while it is over, the copy keeps English explanations only,
then none, then drops the texts, then cuts stems and choices to 100 characters (written plain, without their pinyin), and last leaves stems and choices
empty; the ids and answers always stay, so the exam still scores. A bank item's copy
keeps its `bank` (before `questions`) and its questions have no `choices`; a `write-character` question keeps its
`accept` and has no `choices` or `answer`. The size steps cut bank options like choices. `answers` maps a question id
to the chosen choice or bank option (its index), or for a `write-character` question to the text typed (a string); an
unanswered question is absent.

A Chinese pack is written in simplified characters. A learner whose workspace reads traditional gets the drawn
questions, their explanations and the paper's instructions converted when the exam starts (the course's converter), so the event keeps what they saw; a typed answer
counts in either script (the copied `accept` holds both forms). A reader drops an item or question
it cannot read, and answers of questions not in `items`.

## Scores

`jlpt` scoring follows the pack's `level`. At N1, N2 and N3, as on the JLPT, vocabulary and grammar together are
*language knowledge*, and reading is the second scored part. Each part is right ÷ questions × 60, rounded. With both
parts the score is out of 120 and passes at the level's real pass mark of 180 scaled to the 120 points taken, rounded
up (N1 100 → 67, N2 90 → 60, N3 95 → 64), with at least 19 in each part; one part alone is out of 60 and is "on track"
at half that pass mark, rounded up (34, 30, 32). At N4 and N5, as on the JLPT, language knowledge and reading are one
scored section: right ÷ questions × 120, rounded, every question alike, passing at N4 90 → 60 and N5 80 → 54 (the real
section minimum, 38 of 120, is below either and so left out); a one-part exam is scored on the same scale and is "on
track" at the same mark. At every level an exam with no questions in one of the two parts counts as one part, whatever
its plan, and stays out of score comparisons. An unknown level is scored as N1. A report says these are estimates.

`hsk` scoring: as on the new HSK, each section taken (reading, writing) is right ÷ questions × 100, rounded, and the
exam passes at 60% of the sections' total (the real HSK 1–4 pass at 60% of the whole paper, listening included;
the new HSK 5 and 6 publish no pass mark, so they use the same 60%). A
part alone is out of 100 and on track at 60. Listening and the free writing tasks are not part of practice exams, so
the score is an estimate.

`cefr` scoring, as on common CEFR exams (Goethe, telc, ÖSD), where each part is out of 100 and passes at 60: each
section taken (vocabulary, grammar, reading) is right ÷ questions × 100, rounded, and the exam passes at 60% of the
sections' total; a part alone is out of 100 and on track at 60. Listening, writing and speaking are not part of
practice exams, so the score is an estimate.

`topik` scoring: as on the TOPIK, whose level comes from the total score of a paper, the exam is read as the level its
score reaches. Practice exams take reading alone, right ÷ questions × 100, rounded, every question alike (the real
paper weights its questions 2 to 4 points). The level marks are the real ones scaled to the reading points, rounded
up: TOPIK I (listening and reading, 200 points) level 1 from 80 → 40, level 2 from 140 → 70; TOPIK II (listening,
writing and reading, 300 points) level 3 from 120 → 40, 4 from 150 → 50, 5 from 190 → 64, 6 from 230 → 77. A pack of
level `topik1` uses the TOPIK I marks, any other level the TOPIK II ones. Under the lowest mark the exam reaches no
level, and every exam counts as whole (its one section taken alone is the full exam again). A TOPIK paper marks its
choices ①–④, as the real one does. The score is an estimate.

## The tutor's note

With an AI key the report can ask for a note on what to work on next. The client sends English facts, at most 60 of
at most 400 characters: first the scores, then one line per missed question (at most 50) with its type, its stem (or
"blank n of a text", for `paragraph-order` "which part of a text comes in place n"), the choice made (or the text written), the right one, and the word or grammar lesson it tests. The server answers
422 `empty` without facts and 413 `too_long` past either cap. The note, at most 2,000 characters in the explanation
language, is kept by the client as an `exam.note` event: `{exam: "<exam event id>", text, words, grammar, provider,
model}` (`words` and `grammar` as the missed questions name them). A report shows the latest note of its exam.

## Reports

A report is read from the `exam` event: the scores, the results by question type, the missed questions with
the choice made, the right one and the explanation, the words the missed vocabulary questions test (resolved through
`POST /api/exam-packs/words` to be added as cards) and the grammar lessons they test, most missed first. Reports are
listed newest first; a printable view opens every missed question. An explanation the event does not hold in the
interface language (a full exam's event has no room for them) comes from the installed pack's question with the same
id, while its stem, choices and answer are still the event's; else the event's English one shows, or none.

## Limits

exam.json at most 16 MiB and UTF-8; at most 20,000 items; a stem at most 2,000 bytes, a choice 1,000, an explanation
4,000 per language, a text 16,000, a label 200, a word's form and reading 200 each, an instruction 1,000.

Fixture: `items.json` (valid and refused items; Go: `server/internal/exampacks/contract_test.go`, Node:
`scripts/build-exam-pack.test.mjs`).

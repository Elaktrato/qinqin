# Writing questions for ja-exam-n2

How to add practice-exam questions at about JLPT N2. The format, every rule the check enforces and the notation of
each question type are in [`docs/contracts/exam-packs/README.md`](../../../docs/contracts/exam-packs/README.md); this
page is the practical side.

## Where questions go

- One file per question type in `authored/`, named `<type>.json`, each a JSON list of items:
  `kanji-reading`, `orthography`, `word-formation`, `context`, `paraphrase`, `usage` (vocabulary); `grammar-form`, `sentence-order`, `text-grammar`
  (grammar); `short-text`, `medium-text`, `compare-texts`, `opinion-text`, `info-search` (reading).
- Only `authored/` is edited by hand. `manifest.json`, `paper.json` (how many items an exam draws per type, the time,
  the instructions), `exam.json` (built) and the build script belong to the app.
- Ids: `n2-<type>-0001` and up, in each file. Take the next free number; never reuse the id of a removed question,
  since past reports name it. A question inside a text item is the item's id plus `-1`, `-2`, … in order.

## Check your work

```sh
node scripts/build-exam-pack.mjs --pack plugins/data/ja-exam-n2 --validate   # checks authored/ and prints items and questions per type
node scripts/build-exam-pack.mjs --pack plugins/data/ja-exam-n2              # also writes exam.json (the app side does this before a release)
```

The first line fails with the file, the item and the rule it breaks. A `note:` line is a warning (two questions
with the same stem), not an error.

## What makes a good question

- **Your own words only.** Never copy a question, a sentence, a text or a list of choices from a JLPT paper, a
  preparation book, a teacher's worksheet, a website or any other published material, and never translate or lightly
  reword one. Reference material may show you what a question type looks like and which words and grammar the level
  needs; the question itself is written from scratch. The pack is released under CC BY-SA 4.0, so everything in it must
  be ours to release.
- **Exactly one right answer.** Each wrong choice must be clearly wrong to someone who knows the point, not merely
  less natural. Read every choice in the sentence before saving.
- **Believable wrong choices.** Same part of speech and length as the answer; similar readings (kanji-reading),
  similar meanings or kanji (context, paraphrase), similar forms (grammar-form). No joke choices.
- **The right answer's position varies.** Spread `answer` over 0 to 3 across a file, in no repeating pattern, and
  never name a choice by its position in an explanation.
- **One word, one question.** A full exam draws from every type, so a word tested in one vocabulary type
  (`tests.word`) is not tested in another, and an `orthography` answer never appears in kanji in another vocabulary
  question.
- **Natural Japanese at N2.** Everyday and written style for reading texts (news, essays, notices, emails, opinion
  pieces), N2 vocabulary and grammar in the asked part, easier language (N3 and below) around it. Never N1-only
  words or grammar in an answer or a wrong choice.
- **An English explanation for every question** (`explanation.en`), one or two sentences: why the answer is right and,
  where it helps, why the tempting wrong choice is not.
- **Tag what it tests when it tests one thing.** `"tests": {"word": {"form": "懸念", "reading": "けねん"}}` for a
  vocabulary question (the word as the dictionary writes it), `"tests": {"grammar": "ja-grammar:<lessonId>"}` for a
  grammar point that has a lesson (ids in `plugins/data/ja-grammar/lessons.json`; the check refuses an unknown one).
  Leave `tests` out for reading questions and when no word or lesson fits.

## Notation per type

- `kanji-reading`, `orthography`, `paraphrase`: underline the asked word once with two underscores: `彼の__発言__が問題になった。`
- `orthography`: the underlined word is written in hiragana (`__しゅちょう__`); the four choices are kanji spellings,
  one right, the others with a similar-looking or same-sounding wrong kanji.
- `word-formation`: one gap `（　　）` for a prefix, a suffix or one part of a compound (`（　　）責任`, `国際（　　）`);
  the choices are single parts such as 無・不・非・未 or 化・性・的・式.
- `context`, `grammar-form`: one gap `（　　）` (full-width brackets, spaces inside).
- `usage`: the stem is only the word; the four choices are sentences using it, one correctly.
- `sentence-order`: four blanks `＿＿＿` in the stem, one of them `＿★＿`; the choices are the four parts in any order;
  `order` lists the choice numbers in their right order; `answer` is the choice in the ★ blank.
- `text-grammar`: the text marks its blanks `[1]`, `[2]`, … in order, with one question per blank in that order; the
  questions may leave `stem` out.
- Reading types: a `passage` with one text (`compare-texts`: two or more, each with a `label` such as `A` and `B`)
  and its questions. Write a table in `info-search` as lines `| 項目 | 内容 |`. Keep all of a text's questions in its
  item: the app shows them together on one screen.

## Review

Every question is solved by two reviewers who do not see `answer` or `explanation` (blind), and read by a third as a
strict native-speaker teacher of Japanese. A question is changed or replaced when a blind solver picks another answer
and the teacher agrees it is defensible, when a wrong choice is also right, when the level is off, or when the
Japanese is unnatural. Changed questions are solved and read again, until a round finds nothing.

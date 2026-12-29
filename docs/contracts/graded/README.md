# Graded readers (#231)

Short stories, dialogues and informational texts written for qinqin at each level of a word level list: five a level,
≈ HSK 1–4 (`hsk-words`), ≈ N5–N3 (`jlpt-words`) and the first three levels (A1–B1) of `de-levels`, `ru-levels`,
`pt-levels`, `ms-levels`, `es-levels`, `lt-levels`, `fr-levels`, `it-levels` and `en-levels`, and the first two (Beginner, Intermediate) of `ko-levels`. Plan: `docs/superpowers/plans/2026-11-28-231-graded-readers.md`.
Owner code: `server/internal/library/sources/graded` (Go). The texts are embedded project data
(`server/internal/library/sources/graded/texts/{de,en,es,fr,it,ja,ko,lt,ms,pt,ru,zh}.json`, CC BY-SA 4.0, `NOTICE`, reviewed by agents acting as
teachers: `REVIEW.md`); no pack type (record 0008; plan Ruling 2). The library source `graded` serves them; a text is
added to a workspace's library as a book through `POST /api/library/sources/graded/import`: a short text as one chapter, a
story in chapters with one chapter per story chapter.

| File | Rule | Decoded by |
| --- | --- | --- |
| `format.json` | the text file format: valid files and every refusal | Go: `server/internal/library/sources/graded/contract_test.go` |
| `level-rule.json` | how a text is counted against a word level list; the computed level | Go: `contract_test.go`; web: `apps/web/src/lib/features/reader/graded/levelRule.contract.test.ts` |
| `catalogue.json` | the answer of `GET /api/library/graded` | Go: `server/internal/api/handlers_graded_test.go`; web: `apps/web/src/lib/features/reader/graded/catalogue.contract.test.ts` |

## Text file (format 1)

One file per language: `version` 1, `language` (2–3 lowercase letters), `scheme` (the pack id of the word level list
the levels belong to), `levels` (the scheme's level names as its pack writes them, in order; 1–12, distinct),
`license` `CC-BY-SA-4.0`, `attribution` (not empty), `humanReviewed` (false until the owner has read them), `texts`
(at least one). Unknown keys are refused. A text:

| Key | Rule |
| --- | --- |
| `id` | `<language>-` then lowercase letters, digits and single hyphens, at most 40; unique in the file; stable (the book's `sourceId`) |
| `level` | index into `levels` |
| `kind` | `story`, `dialogue` or `info` (a text with `chapters` is a `story`) |
| `title` | 1–40 characters |
| `paragraphs` | 1–80, each 1–600 characters, not padded; no control characters. Chinese and Japanese: **no ASCII letters or digits** (numbers are written in Han or kana numerals; a dialogue line is a paragraph in “…” or 「…」 without a speaker label). A **word language** (one written with spaces between words, `segmentation` `spaces` in the language profiles: German, Russian, Portuguese): **no digits** (numbers are written as words) and every letter in the language's script (`FitsScript`: Latin for German and Portuguese, Cyrillic for Russian); a dialogue line is a paragraph in „…“ or after a dash (—) |
| `chapters` | instead of `paragraphs`, `glosses` and `questions`, a **story in chapters**: 2–12 `{title, paragraphs, glosses, questions}`; each `title` 1–40 characters, distinct in the story; each chapter's `paragraphs` and `glosses` follow the rules of a short text's (the text's own `paragraphs`, `glosses` and `questions` are then empty or left out); a word glossed in more than one chapter has the same reading and meaning in each |
| `names` | at most 10 proper names (20 for a story) (people, places, countries), each 1–20 characters and occurring in the paragraphs |
| `glosses` | at most 8 `{word, reading, meaning}`: the words above the text's level, each key 1–20 / 60 / 120 characters, `word` distinct; `reading` pinyin with tone marks or kana; in a word language it may be empty (German, Portuguese: the noun with its article; Russian: the dictionary form with its stress mark); `meaning` short English |
| `questions` | none, or 2–5 multiple-choice questions about the text (a story: in each chapter, beside its `glosses`; never on the story itself), asked after the learner has read or heard it (stories read aloud): `{question, meaning, options, answer}`, `question` 1–150 characters in the text's language and script (the paragraphs' rules), `meaning` its short English translation (1–200; in an English text the question itself), `options` 3–4 `{text, meaning}` (`text` 1–80 characters, the paragraphs' rules, distinct in the question; `meaning` short English, 1–100), `answer` the index of the right option. Written at the text's level from its words; not held to the level rule. The device grades them |

The text the segmenter and the level rule read is the paragraphs joined by a line break (`\n`); a story is read and
held to its level **chapter by chapter**, each chapter on its own with its own glosses and the story's names (a chapter
is read in one sitting, so its new words are glossed where they come). A text's **length** is
the number of letters of its paragraphs (Han, kana; not punctuation or spaces); in a word language the number of its
words (runs of letters, a hyphen or apostrophe between letters joining them: `pequeno-almoço`, `по-русски` are one).

## Level rule

Input: the text, its names, its tokens, the number of levels, the declared level and the glossed words. A token is a
segmenter match (`start`/`end` in code points of the text, `surface`, `lemma`, `function`) with `level`: the lowest
level index at which the scheme lists it directly (by any of its entries, or by its written form in the list), or
null.

1. **Names.** Every occurrence of every name (left to right, not overlapping) is a name span. A token that overlaps a
   name span is not counted.
2. **Counted tokens:** the tokens that are no function word and overlap no name, plus one token for every run of
   letters that no token and no name covers (its `lemma` the run, `level` null).
3. A counted token is **within** level L when its level is not null and ≤ L.
4. **Above** level L: the distinct lemmas of the counted tokens that are not within L, in first-occurrence order.
5. The text **fits** level L when `within × 100 ≥ minCoveragePercent × counted` (95: the "read next" target of #183)
   and at most `maxAbove` (6) lemmas are above L. A text with no counted token fits every level.
6. The **computed level** is the lowest level index at which the text fits, else null.
7. **Unglossed:** the lemmas above the declared level whose lemma and surface are both in no gloss word (a gloss word
   contains the word: 工作人员 glosses 人员, the part a segmenter reads above the level).
8. A text is **at its level** (`ok`) when its computed level is its declared level and nothing is unglossed.

The shipped texts are held to rule 8 by `server/internal/library/sources/graded/level_test.go`, on the shipped
dictionaries and level lists (always) and on a fully seeded database (`QINQIN_GRADED_DB`). That test reads the tokens
with the server's segmenter (#348, #349) and then reads again, with the lowest-level reading over every dictionary
match, each run of adjacent tokens above the declared level: the segmenter can split a text against its words or keep
an expression of known words as one unlisted entry (#223 ruling 13). A word language is read word by word and not
read again; its dictionary and form index packs (`words_test.go`: `enwiktionary-de-en`; `ru-words` and `ru-forms`;
`pt-words` and `pt-forms`; `enwiktionary-ms-en`, `ms-en-ai` and `ms-forms`; `es-words` and `es-forms`; `lt-words`,
`lt-words-ai`, `lt-forms` and `lt-forms-ai`; `fr-words` and `fr-forms`; `it-words` and `it-forms`; `en-words` and `en-forms`; `ko-words`, with the language's lemma rules pack) are cut down to what the texts' words reach. A word
the dictionary has a short form entry for (German `bin`, `dem`, `gegangen`: "first-person singular present of sein")
also counts at the level of the lemma that entry names, as a learner who knows `sein` reads `bin`; a reduplicated
word (Malay `kadang-kadang`) counts at its base word's level; an elided or cut-short word or clitic the dictionary keeps as an entry of its own (French `l'`, `qu'`, `n'est`; Italian `dell'`, `bel`, `signor`; English `'s`, `'ll`, `don't`) counts at the level of the full word it is cut from (`le`, `que`, `ne`; `di`, `bello`, `signore`; `be`, `will`, `do`: `elidedForms`), and the pieces of such a word (`l'` + `école`) are cut with the apostrophe kept, as the dictionary writes them. A client that counts
a text the same way (#183) uses the segmenter's tokens as they are.

## Catalogue (`GET /api/library/graded`)

Signed-in; `?language=` narrows to one language (`de`, `es`, `ja`, `ko`, `lt`, `ms`, `pt`, `ru`, `zh`; another code is an empty list). The answer is
`{"texts": [...]}` in file order (language, then the file's order: level by level, a level's stories after its short texts). Each text: `id`, `language`,
`scheme`, `level` (index), `levelName` (the scheme's name for it), `levels` (the number of levels of the file), `kind`,
`title`, `length` (a story's: all its chapters), `chapters` (1 for a short text, the number of chapters for a story),
`names`, `glosses` (`{word, reading, meaning}`; a story's: every chapter's, each word once), `questions` (a list per chapter,
in chapter order, each the chapter's questions as the file has them, an empty list where it has none), `humanReviewed`. No paragraphs: a text is read as a
book (`POST /api/library/sources/graded/import {sourceId, workspaceId}`, the source's import rules).

The book: `title` the text's title, `author` `qinqin`, `source` `graded`, `sourceId` the text's id, `sourceUrl` empty,
`attribution` `qinqin graded readers, <levelName>: written for qinqin and reviewed by agents acting as teachers, not
yet by a person.`, `licenseNote` `CC BY-SA 4.0, qinqin contributors`, one chapter titled with the title (a story: one chapter
per story chapter, titled with the chapter's title), one paragraph a paragraph (plain runs, no ruby).

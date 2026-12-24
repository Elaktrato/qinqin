# Notice for `scripts/images/review/`

- The batch files (`<lang>-batch-NN.json`, `<lang>-check-NN.json`, `<lang>-expand-NN.json`) and `reviewers.json` are
  written for qinqin (qinqin contributors): the words reviewed, the pictures proposed for them and the answers of the
  teacher and adjudicator agents. Each item also keeps the word's English senses as the reviewers saw them, taken
  from the language's bundled meaning packs: CC-CEDICT (zh), JMdict (ja), OpenRussian (ru), English Wiktionary via
  kaikki.org (de, es, pt, lt, ms) and qinqin's AI meaning packs, all **CC BY-SA 4.0**
  (<https://creativecommons.org/licenses/by-sa/4.0/>). These files are shared under **CC BY-SA 4.0**.
- **Korean** (`ko-expand-NN.json`): the entries of `ko-words` with their `krdict:<id>` keys and the English senses of
  `krdict-en` are adapted from the **Basic Korean Dictionary** (한국어기초사전, National Institute of Korean Language
  (국립국어원), <https://krdict.korean.go.kr>), so these files are shared under its licence, **CC BY-SA 2.0 KR**
  (<https://creativecommons.org/licenses/by-sa/2.0/kr/>; legal code: the same text as
  `server/tools/koreanpacks/templates/CC-BY-SA-2.0-KR.txt`), not CC BY-SA 4.0, as the Korean topic batches
  (`scripts/topics/NOTICE.md`).
- The picture names and groups come from OpenMoji 17.0.0 and Mulberry Symbols 3.6.1 (CC BY-SA 4.0) and the Unicode
  CLDR emoji annotations (Unicode License v3); see `docs/sources.md`, "Pictures".

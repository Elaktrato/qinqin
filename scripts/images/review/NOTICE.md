# Notice for `scripts/images/review/`

- The batch files (`<lang>-batch-NN.json`, `<lang>-check-NN.json`, `<lang>-expand-NN.json`) and `reviewers.json` are
  written for qinqin (qinqin contributors): the words reviewed, the pictures proposed for them and the answers of the
  teacher and adjudicator agents. Each item also keeps the word's English senses as the reviewers saw them, from every
  bundled English meaning pack of the language:
  - Chinese: CC-CEDICT (MDBG, CC BY-SA 4.0) and the **Unihan database** (Copyright Unicode, Inc., **Unicode License
    v3**, `kDefinition`; the licence text and notice are in `scripts/images/openmoji/LICENSE-UNICODE.txt` and the
    `unihan` pack);
  - Japanese: JMdict (EDRDG, CC BY-SA 4.0) and `ja-glosses-openjlpt` (short meanings from Jonathan Waller's JLPT
    Resources, tanos.co.uk,
    <https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/>, CC BY, credited here as the
    site asks, as read from OpenJLPT, <https://github.com/evanclan/OpenJLPT>, OpenJLPT contributors, CC BY-SA 4.0);
  - Russian: OpenRussian (`openrussian-en`, CC BY-SA 4.0) and English Wiktionary;
  - German, Spanish, Portuguese, Lithuanian, Malay and Korean words Basic Korean Dictionary lacks: English Wiktionary
    contributors via kaikki.org (CC BY-SA 4.0);
  - Lithuanian and Malay: also qinqin's AI meaning packs (`lt-en-ai`, `ms-en-ai`, CC BY-SA 4.0).

  These files are shared under **CC BY-SA 4.0** (<https://creativecommons.org/licenses/by-sa/4.0/>), the Unihan text in
  them under the Unicode License v3 as well, the Korean ones as below.
- **Levels**: an item's `level` (and a check item's `sources`) names the word's level in the installed level list.
  The HSK levels of the Chinese items come from `hsk-words` (the official HSK 3.0 syllabus, CLEC / Chinese Testing
  International), which keeps its own terms (`LICENSING.md`, "The HSK lists"): **no licence is granted for them**, and
  they are not under CC BY-SA 4.0 here either. The other languages' levels come from level packs under CC BY-SA 4.0, credited as
  each pack's `attribution` and `ATTRIBUTION.md` say: `jlpt-words` (Jonathan Waller's lists via OpenJLPT; the rest
  estimated from the Jiten frequency ranks, © Jitensoft, JMdict and KANJIDIC2, © EDRDG), `ru-levels` (OpenRussian's
  levels), and the estimated de, es, pt, lt and ms levels (FrequencyWords by Hermit Dave, from OpenSubtitles 2018);
  Korean's come from krdict, as below.
- **Korean** (`ko-expand-NN.json`): the entries of `ko-words` with their `krdict:<id>` keys and the English senses of
  `krdict-en` are adapted from the **Basic Korean Dictionary** (한국어기초사전, National Institute of Korean Language
  (국립국어원), <https://krdict.korean.go.kr>), so these files are shared under its licence, **CC BY-SA 2.0 KR**
  (<https://creativecommons.org/licenses/by-sa/2.0/kr/>; legal code: the same text as
  `server/tools/koreanpacks/templates/CC-BY-SA-2.0-KR.txt`), not CC BY-SA 4.0, as the Korean topic batches
  (`scripts/topics/NOTICE.md`).
- The picture names and groups come from OpenMoji 17.0.0 and Mulberry Symbols 3.6.1 (CC BY-SA 4.0) and the Unicode
  CLDR emoji annotations (Unicode License v3); see `docs/sources.md`, "Pictures".

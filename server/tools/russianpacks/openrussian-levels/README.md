# OpenRussian levels and rank (#718)

`words-levels.csv` is OpenRussian's word levels (A1–C2) and frequency rank, the input of the `ru-levels` pack. They are
**OpenRussian levels (not official ТРКИ levels)**: OpenRussian's own classification, not the TORFL/ТРКИ lexical
minimums.

- **Source:** the table `words` of the TogetherDB database `openrussian_public` (connection `fwoedz5fvtwvq03v`,
  labelled `api.openrussian.org`), https://app.togetherdb.com/db/fwoedz5fvtwvq03v/openrussian_public/words, the
  database openrussian.org's "Dictionary data" page links.
- **Exported:** 2026-12-21, by the owner's local session.
- **Where the CSV is:** not in git (owner, 2026-12-21). It is the asset `words-levels.csv` of the `data-2026-12-21`
  pre-release, https://github.com/Elaktrato/qinqin/releases/download/data-2026-12-21/words-levels.csv. Download it into this folder (it is gitignored) and check it against the pin before building.
- **Pin:** `../levels-pin.json` (URL, size and SHA-256 of the CSV; size and SHA-256 of `LICENSE`, which stays in git).
- **Licence:** CC BY-SA 4.0. `LICENSE` is its legal code. Credit: OpenRussian.org (https://openrussian.org), CC BY-SA.

## Licence statements (read 2026-12-21)

| Where | What it says |
|---|---|
| https://openrussian.org/dictionary-data (and https://de.openrussian.org/dictionary-data) | Links this database and says "Please note that all data is licensed under the CC BY-SA license." No version is given; the "CC BY-SA" link goes to `creativecommons.org/licenses/`. The audio files are "NOT Open" (no audio is exported here). |
| https://github.com/Badestrand/russian-dictionary, `README.md` | "You can use the data quite freely, see the LICENSE file (Creative Commons Attribution Share Alike 4.0)." The README publishes the database through TogetherDB. |
| the same repository, `LICENSE` | The Creative Commons Attribution-ShareAlike 4.0 International legal code. |
| https://openrussian.org/about | "Free, open vocabulary data", with no licence named. There is no terms page (`/terms` answers 404). |
| the TogetherDB database | No licence text; the table and its columns carry no comments. |

The version 4.0 is taken from the publisher's repository; the site's statement names CC BY-SA without a version (owner,
2026-12-21). CC BY-SA 2.0, 2.5 and 3.0 each let an adaptation be shared under a later version with the same licence
elements, so `ru-levels` is CC BY-SA 4.0 whichever version the site means. If OpenRussian names another version, the
`LICENSE` beside this CSV changes with it.

The README's own database link (`russian3`, connection `o9puugtgtauo1ih5`) did not load on 2026-12-21 (TogetherDB gives
its server as `ger1.togetherdb.__com`, which does not resolve).

## Columns

CSV, UTF-8, comma-separated, a header row, `\n` line ends, sorted by `id`. An empty field is a NULL.

| Column | Database column | What it is |
|---|---|---|
| `id` | `words.id` | OpenRussian's word id |
| `bare` | `words.bare` | The word without stress marks |
| `accented` | `words.accented` | The word with stress written as an apostrophe after the stressed vowel (as in the GitHub export) |
| `rank` | `words.rank` | Frequency rank, 1 = most frequent (OpenRussian computes it from film and TV subtitles, Russian Wikipedia and its example sentences, https://openrussian.org/about/word-frequency) |
| `level` | `words.level` | One of `A1`, `A2`, `B1`, `B2`, `C1`, `C2`, or empty |

The names are the database's own. Nothing else is exported: not `position`, `derived_from_word_id`, `disabled`,
`audio`, `usage_en`, `usage_de`, `number_value`, `type` or `created_at`, no other table, and no user data.

## Counts

- **Rows:** 90,586 (the database's `row-count` answered 90,586 before and after the export); ids 1 to 91,809, no
  duplicates.
- **Levels:** A1 83, A2 231, B1 506, B2 1,001, C1 1,502, C2 1,998 (5,321 words); 85,265 words have no level.
- **Rank:** 58,517 words have one (1 to 58,175; 58,128 distinct values: homographs such as за́мок and замо́к share
  one); 32,069 have none, among them pronouns such as я and он.
- **Against the pinned GitHub export** (commit `50e210c`, `pin.json`): the GitHub CSVs have no id column, so words
  are matched by form. 58,441 rows have an `accented` form that is in `nouns.csv`, `verbs.csv`, `adjectives.csv` or
  `others.csv`, 491 more match only by `bare`, and 31,654 match neither (words added since 2020; about 23,400 of them
  end like participles: -вший, -ющий, -нный, -тый, -емый and the like). Of the 5,321 words with a level, 5,279 match by `accented` and 21 more by `bare`.
  490 accented forms of the GitHub export are not in this table.

## Export method

The TogetherDB page reads the table through its public, anonymous read API; the export used the same API (no account,
no sign-in): `GET https://worker.togetherdb.com/connections/fwoedz5fvtwvq03v/databases/openrussian_public/tables/words/rows?count=1000&start=<offset>&orderBy=id`,
pages of 1,000 rows until a page came back empty. Of each row only the five columns above were kept and written with
Python's `csv` module.

## Spot check

Twenty-five common words, level and rank as exported: я A1 (no rank), говорить A1 43, человек A1 26, дом A1 86,
вода A1 141, работа A1 118, понимать A1 124, любить A1 177, спасибо A1 748; время A2 46, день A2 68, хороший A2 102,
город A2 128, стол A2 149, мама A2 295, собака A2 446, красивый A2 562, привет A2 2,150; быть B1 7, книга B1 220;
молоко B2 1,618, за́мок and замо́к B2 1,115; удовлетворение C2 4,048, ёлка C2 4,559; предприниматель and вследствие
no level. Most read as a teacher would place them; быть and книга (B1), молоко (B2) and ёлка (C2) look high for
beginners' words, which the `ru-levels` builder and its teacher review should weigh.

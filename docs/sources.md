# Starter data sources

Licensing of qinqin itself is in [`LICENSING.md`](../LICENSING.md): the code is AGPL-3.0-or-later, content the project
writes (the grammar packs, the lemmatizer rules, the qinqin themes) is CC BY-SA 4.0, and everything below
keeps its own licence.

The app's **Sources page** (`/sources`) is the live source of truth for
credits. It is public: anyone can open it without signing in. It is built at runtime from three places: the installed packs'
manifests (`license`, `attribution` and the optional `notice`, served by
`GET /api/dictionaries`, `/api/frequency-packs`, `/api/schemes`,
`/api/component-packs` and `/api/lemma-packs`), the
`sources` that a core feature declares (`FeatureDef.sources`), and the app's own
credits (`apps/web/src/lib/sources/coreCredits.ts`). This file is the human
overview of the same material: the per-language tables and the notes on
licences, provenance and how each pack is made. It is not generated, so keep
it in step by hand.

`node scripts/check-sources.mjs` (run in CI) checks that the two agree: every
pack under `plugins/data` and `plugins/samples` has a manifest with a
non-empty `license` and `attribution`; every bundled pack's `id` appears in
backticks in this file; every pack id this file names in a table row or a
"- **Name** (`id`" list item exists (or is one of the optional local-only
packs listed in the script); and every manifest `notice` follows the server's
rules. To credit something new, see "Credits and the Sources page" on the wiki
page `docs/wiki/Data-and-licences.md`.

**Remote packs (#421).** The large packs built from upstream data (CC-CEDICT, Unihan, JMdict, KANJIDIC2, the Jiten
frequency list, the Tatoeba and OpenJLPT sentences, the OpenJLPT short meanings, the UniDic and Wiktionary pitch
accents and the KanjiVG parts) are not in git: each is a zip on a `data-*` release of qinqin, pinned by size and
SHA-256 in `plugins/data/remote-packs.tsv`, and carries its `manifest.json`, `LICENSE` and `ATTRIBUTION.md` inside.
`make data` puts them in `plugins/data`, and the image downloads and checks them when it is built, so they ship
exactly as before. Where this file says a pack is committed, it means it is pinned there.

**Yomitan dictionaries (#299) are never bundled.** A Yomitan file an administrator uploads is a local pack, the
server's own copy of the user's file: the Sources page credits it with the attribution of its `index.json` and says
it is a local copy; it is never in a data package or a backup and never shown to visitors who are not signed in
(`docs/contracts/yomitan/README.md`). The only Yomitan file in the repository is the test fixture
`server/internal/yomitan/testdata/fixture/`, written for the tests and dedicated to the public domain (CC0 1.0).

The repository bundles four upstream dictionaries (and a short-meanings dictionary from OpenJLPT), one frequency list and
five level lists from outside sources (HSK 3.0 characters, HSK 3.0 words, JLPT kanji, JLPT words, Kanji Kentei levels) under `plugins/data/` (the large ones as remote packs, fetched by `make data` and by the image build) so that the
Docker image, or a checkout after `make data`, seeds offline (`qinqin seed`):

**Japanese**

| Pack | Provides | License | Upstream |
|---|---|---|---|
| **KANJIDIC2** (`kanjidic2`) | Kanji readings, meanings, stroke counts, radicals | CC BY-SA 4.0 (EDRDG) | https://www.edrdg.org/wiki/index.php/KANJIDIC_Project |
| **JMdict** (`jmdict`) | Japanese–English words and meanings; its priority and usually-kana tags rank homophones in the Reader | CC BY-SA 4.0 (EDRDG) | https://www.edrdg.org/ |
| **Jiten frequency list** (`jiten-frequency`) | Japanese word frequency ranks that order lookup results | CC BY-SA 4.0 (Jitensoft) | https://jiten.moe/frequency-dictionaries |
| **Jōyō kanji by school grade** (`joyo-grades`), derived from KANJIDIC2 | The 2,136 jōyō kanji by school grade (Grade 1–6, Secondary) | CC BY-SA 4.0 (EDRDG) | https://www.edrdg.org/wiki/index.php/KANJIDIC_Project |
| **Kanji Kentei (漢検) levels** (`kanken-kanji`), from the Rust crate "kanji" 2.0.0, ordered by KANJIDIC2 frequency | 5,831 kanji by Kanji Kentei level, 10級 to 1級 (準1級 and 1級 unverified) | CC BY-SA 4.0 (EDRDG, for the order); the level lists MIT (© Colin Woodbury) | https://crates.io/crates/kanji/2.0.0 |
| **JLPT kanji (approximate)** (`jlpt-kanji`), Jonathan Waller's levels via OpenJLPT, gaps filled from KANJIDIC2 | Kanji by approximate JLPT level N5–N1 | CC BY-SA 4.0 (OpenJLPT, EDRDG); Waller's levels CC BY (credit tanos.co.uk) | https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/, https://github.com/evanclan/OpenJLPT |
| **JLPT words (approximate)** (`jlpt-words`), Jonathan Waller's levels via OpenJLPT, a reviewed core list, and qinqin's estimate (Jiten ranks, JMdict, `jlpt-kanji`) for the rest | 9,997 words by approximate JLPT level ≈ N5–≈ N1 (no official list since 2010) | CC BY-SA 4.0 (adapts OpenJLPT, the Jiten ranks and JMdict; Waller's levels CC BY, credit tanos.co.uk; the core list CC BY-SA 4.0, qinqin contributors) | https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/, https://github.com/evanclan/OpenJLPT, `scripts/prepare-jlpt-words.mjs` |
| **Short meanings (JLPT words, Waller via OpenJLPT)** (`ja-glosses-openjlpt`), a short-meanings dictionary | Waller's short English meanings of 7,697 JLPT words (99 corrected by qinqin, #383), shown first on Japanese cards and in the lookup popup (JMdict in full on the entry page) | CC BY-SA 4.0 (OpenJLPT); Waller's glosses CC BY (credit tanos.co.uk), some repaired from JMdict (EDRDG, CC BY-SA 4.0) | https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/, https://github.com/evanclan/OpenJLPT |
| **Word example sentences (OpenJLPT, Tatoeba)** (`ja-sentences-openjlpt`) | 13,714 Tatoeba sentences, up to two per JLPT word, each credited with its Tatoeba id; furigana readings from OpenJLPT where it gives them | CC BY-SA 4.0 (OpenJLPT: the choice and the furigana); the sentences CC BY 2.0 FR (Tatoeba) | https://github.com/evanclan/OpenJLPT, https://tatoeba.org |
| **KanjiVG components** (`kanjivg-components`), derived from KanjiVG r20260714 | The parts each kanji is drawn from (6,312 kanji), for the radical and part lookup | CC BY-SA 3.0 (© Ulrich Apel); the derived index under the same licence | https://kanjivg.tagaini.net |
| **UniDic accent types** (`unidic-pitch`), extracted from UniDic 2.1.2 | Japanese pitch accents (the downstep of 213,356 written forms and readings) for the entry page and cards | BSD 3-clause (© The UniDic Consortium; UniDic is offered under GPL, LGPL or BSD) | https://clrd.ninjal.ac.jp/unidic/, `scripts/fetch-unidic-pitch.sh` |
| **Wiktionary pitch accents** (`wiktionary-pitch`), from the Wikimedia dump of 2026-12-01 | Japanese pitch accents (the Tokyo downstep of 47,515 written forms and readings) for the readings UniDic lacks; see "Pitch accent" below | CC BY-SA 4.0 (Wiktionary contributors); the derived data under the same licence | https://dumps.wikimedia.org/enwiktionary/, `scripts/fetch-wiktionary-pitch.sh` |
| **Wiktionary word families** (`de-families`, `ru-families`, `es-families`, `pt-families`, `fr-families`, `it-families`), from kaikki.org's extracts of English Wiktionary | Which German, Russian, Spanish, Portuguese, French and Italian word is made from which (links from etymologies, derivation meanings and "Derived terms"), for the word family on the entry page | CC BY-SA 4.0 (Wiktionary contributors); the derived data under the same licence | https://kaikki.org/dictionary/, `server/tools/familypacks`, the `family-packs` workflow |
| **Words that go together** (`zh-collocations`, `ja-collocations`, `de-collocations`, `es-collocations`, `pt-collocations`, `fr-collocations`, `it-collocations`, `ru-collocations`, `en-collocations`, `lt-collocations`, `ko-collocations`): Chinese, Spanish, Portuguese, French, Italian, Russian, English and Lithuanian from kaikki.org's extracts of English Wiktionary (their short usage examples; the head words limited by each language's frequency pack but Lithuanian's), Japanese from JMdict (its noun + を/が/に + verb expressions), German from German Wiktionary's "Charakteristische Wortkombinationen" (the Wikimedia dump), Korean from the Basic Korean Dictionary's phrase examples (NIKL, the export `server/tools/koreanpacks/pin.json` pins) | Typical phrases of a word (打电话, 電話を切る, eine Entscheidung treffen, 의견을 밝히다) for the entry page and the collocation drill | CC BY-SA 4.0 (Wiktionary contributors; JMdict © EDRDG, used under its licence); Korean from CC BY-SA 2.0 KR (NIKL), adapted under CC BY-SA 4.0 (a later version with the same elements); the derived data under CC BY-SA 4.0 | https://kaikki.org/dictionary/, https://www.edrdg.org/wiki/index.php/JMdict-EDICT_Dictionary_Project, https://dumps.wikimedia.org/dewiktionary/, https://krdict.korean.go.kr, `server/tools/collocationpacks`, the `collocation-packs` workflow |
| **Wiktionary sayings** (`zh-sayings`, `ja-sayings`, `ko-sayings`, `de-sayings`, `es-sayings`, `pt-sayings`, `ru-sayings`, `lt-sayings`, `ms-sayings`, `en-sayings`, `fr-sayings`, `it-sayings`), from kaikki.org's extracts of English Wiktionary | Chinese chengyu, Japanese yojijukugo, proverbs and idioms with their readings, literal meanings, meanings, examples and origins, for the Sayings page and the sayings on the entry page | CC BY-SA 4.0 (Wiktionary contributors); the derived data under the same licence | https://kaikki.org/dictionary/, `server/tools/sayingpacks`, the `saying-packs` workflow |

Optional, local only (not bundled): **Chinese components** (`zh-components`) for the radical and part lookup; see "Character components".

**Chinese**

| Pack | Provides | License | Upstream |
|---|---|---|---|
| **CC-CEDICT** (`cedict`) | Mandarin–English words and meanings | CC BY-SA 4.0 | https://cc-cedict.org |
| **Unihan** (`unihan`) | Radical-stroke counts, simplified/traditional variant mappings, character definitions | Unicode License v3 | https://www.unicode.org/reports/tr38/ |
| **通用规范汉字表 (2013) levels** (`tgh-chars`), derived from the `kTGH` field of Unihan | The 8,105 characters of the State Council's table in three levels (一级 3,500, 二级 3,000, 三级 1,605) | Unicode License v3 | https://www.unicode.org/reports/tr38/ |
| **HSK 3.0 (characters)** (`hsk-chars`), from the official syllabus (CLEC/CTI), edition 2025-11/2026-07 | Characters by HSK level (the characters to recognise, 认读字), HSK 1–6 and HSK 7–9 | No reuse licence granted; the CTI [Legal Notice](https://www.chinesetest.cn/legal-notice) allows only reasonable, good-faith quoting with the source indicated; included with attribution at the project owner's decision; legal status not verified | https://www.chinesetest.cn |
| **HSK 3.0 (words)** (`hsk-words`), from the official syllabus (CLEC/CTI), edition 2025-11/2026-07 | Words by HSK level, HSK 1–6 and HSK 7–9 | No reuse licence granted; the CTI [Legal Notice](https://www.chinesetest.cn/legal-notice) allows only reasonable, good-faith quoting with the source indicated; included with attribution at the project owner's decision; legal status not verified | https://www.chinesetest.cn |

Each bundled upstream pack directory carries its `manifest.json` (including `license`,
`attribution` and, where the pack needs more than a line, a `notice`), the full license text (`LICENSE`; `jlpt-kanji` also
`LICENSE-KANJIDIC2` for its derived levels), and credits
(`ATTRIBUTION.md`); `joyo-grades` and `tgh-chars` carry copies of the KANJIDIC2 and Unihan licences; `kanken-kanji` carries the KANJIDIC2 licence as `LICENSE` and the standard MIT text with the crate's author as `LICENSE-kanji-crate`; `hsk-words` and `hsk-chars` have no `LICENSE`, as no
reuse licence is granted for them; their `ATTRIBUTION.md` gives the CTI Legal
Notice terms instead. The dictionary files are redistributed **unmodified**;
the download-and-bundle procedure lives in `scripts/fetch-seeds.sh`. The level
lists are converted (see "Level lists").

The dictionary licenses apply only to the dictionary data. The
API exposes each installed pack's `license`, `attribution` and `notice`
(`GET /api/dictionaries`, `/api/frequency-packs`, `/api/schemes`), and the
Sources page renders them.

The longer caveats the Sources page shows for a pack (for example the
approximate JLPT levels, or the HSK terms below) live in that pack's
`notice` in its `manifest.json`, not in the web app: edit the manifest, and
re-run `qinqin seed` so the stored copy follows. The same holds after
upgrading past migration 024, which adds every stored notice empty: until
the next seed the Sources page shows no notes, and `qinqin serve` logs
`pack <id>: stored license/attribution/notice differs from <manifest>; run
"qinqin seed" to refresh` for each pack whose stored licence, attribution or
notice no longer matches its manifest. The notice is plain text
with blank-line paragraphs and `[text](https://…)` links, at most 4,000
bytes (see `plugins/data/README.md`). The sections below keep the full
background; the wording of a licence status (as the publisher states it,
unverified facts marked unverified) must stay the same in both places.

## Grammar lessons

- **Chinese grammar (HSK-aligned)** (`zh-grammar`, type `grammar`; bundled):
  grammar lessons level by level (≈ HSK 1 to 7–9), each syllabus grammar point
  taught with 4–8 example sentences, readings, translations and exercise
  answers, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/zh-grammar`, with `LICENSE` and `ATTRIBUTION.md`). Topic
  coverage follows the grammar outline (语法大纲) of the 《HSK 考试大纲》 /
  Syllabus for the Chinese Proficiency Test (CLEC/CTI, edition 2025-11,
  effective 2026-07;
  https://hsk.cn-bj.ufileos.com/3.0/%E6%96%B0%E7%89%88HSK%E8%80%83%E8%AF%95%E5%A4%A7%E7%BA%B21219.pdf),
  used as a **topic index only**: the lesson grouping and order, explanations,
  examples and exercises are qinqin's own, and no syllabus text is reproduced.
  The syllabus grants no reuse licence. The levels are qinqin's estimates, not
  official HSK levels. It **has not been reviewed by a native speaker**; errors
  are possible.
  Its HSK 1 lessons carry one **grammar diagram** each (#276; `authored/diagrams.json`),
  the sentence's parts and their roles, also CC BY-SA 4.0, reviewed by agents acting as
  Chinese teachers (`DIAGRAMS-REVIEW.md`), not yet by a person.
  **Chinesische Grammatik auf Deutsch** (`zh-grammar-de`), **Kineska gramatika na hrvatskom** (`zh-grammar-hr`) and
  **中国語文法（日本語解説・HSK準拠）** (`zh-grammar-ja`)
  (type `grammar`; bundled; #766): the same lessons, Chinese examples, readings and diagrams explained in German, in
  Croatian and in Japanese for their speakers (`translationOf` `zh-grammar`, `plugins/data/zh-grammar-de`,
  `zh-grammar-hr` and `zh-grammar-ja`, each with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`), the German, Croatian and
  Japanese text **written by an AI model and reviewed in five (German), four (Croatian) and four (Japanese) rounds by
  agents acting as German-, Croatian- or Japanese-speaking teachers of Chinese, not by a person**; CC BY-SA 4.0, same credit, the same use of the HSK grammar outline as a topic index only.
  **중국어 문법(한국어 해설·HSK 기준)** (`zh-grammar-ko`) (type `grammar`; bundled; #766): the same lessons, Chinese
  examples, readings and diagrams explained in Korean for Korean speakers (`translationOf` `zh-grammar`,
  `plugins/data/zh-grammar-ko`, with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`), the Korean text **written by an AI
  model and reviewed in five rounds by agents acting as Korean-speaking teachers of Chinese, not by a person**; CC BY-SA
  4.0, same credit, the same use of the HSK grammar outline as a topic index only.
  **Gramática china explicada en español (HSK 1–9)** (`zh-grammar-es`) (type `grammar`; bundled; #766): the same
  lessons explained in Spanish (Spain) for Spanish speakers (`translationOf` `zh-grammar`, `plugins/data/zh-grammar-es`,
  with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`), the Spanish text **written by an AI model and reviewed in five
  rounds by agents acting as Spanish-speaking teachers of Chinese, not by a person**; CC BY-SA 4.0, same credit, the
  same use of the HSK grammar outline as a topic index only.
  **Грамматика китайского языка по-русски (HSK 1–9)** (`zh-grammar-ru`) (type `grammar`; bundled; #766): the same
  lessons explained in Russian for Russian speakers (`translationOf` `zh-grammar`, `plugins/data/zh-grammar-ru`,
  with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`), the Russian text **written by an AI model and reviewed in five
  rounds by agents acting as Russian-speaking teachers of Chinese, not by a person**; CC BY-SA 4.0, same credit, the
  same use of the HSK grammar outline as a topic index only.
- **Japanese grammar (≈ JLPT levels)** (`ja-grammar`, type `grammar`; bundled):
  grammar lessons in five levels (≈ N5 to N1), each grammar point taught with
  4–8 example sentences, kana readings, translations and exercise answers,
  **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/ja-grammar`, with `LICENSE` and `ATTRIBUTION.md`). The JLPT
  publishes no grammar list; the choice and order of points per level are
  qinqin's own (`docs/superpowers/specs/2026-11-21-ja-grammar-pack-design.md`),
  not taken from JLPT preparation books or other published lists. The levels
  are qinqin's estimates, not official JLPT levels. It **has not been reviewed
  by a native speaker**; errors are possible.
  Its N5 lessons carry one **grammar diagram** each (#276; `authored/diagrams.json`),
  the sentence's parts and their roles, also CC BY-SA 4.0, reviewed by agents acting as
  Japanese teachers (`DIAGRAMS-REVIEW.md`), not yet by a person.
  **Japanische Grammatik auf Deutsch** (`ja-grammar-de`) and **Japanska gramatika na hrvatskom** (`ja-grammar-hr`)
  (type `grammar`; bundled; #766): the same lessons, Japanese examples, readings and diagrams explained in German and in
  Croatian for their speakers (`translationOf` `ja-grammar`, `plugins/data/ja-grammar-de` and `ja-grammar-hr`, each with
  `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`), the German and Croatian text **written by an AI model and reviewed in
  three (German) and five (Croatian) rounds by agents acting as German- or Croatian-speaking teachers of Japanese, not
  by a person**; CC BY-SA 4.0, same credit.
  **日语语法（中文讲解·N5至N1）** (`ja-grammar-zh`) (type `grammar`; bundled; #766): the same lessons explained in
  Chinese (Simplified characters) for Chinese speakers (`translationOf` `ja-grammar`, `plugins/data/ja-grammar-zh`, with
  `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`), the Chinese text **written by an AI model and reviewed in five rounds by
  agents acting as Chinese-speaking teachers of Japanese, not by a person**; CC BY-SA 4.0, same credit.
  **일본어 문법(한국어 해설·N5~N1)** (`ja-grammar-ko`) (type `grammar`; bundled; #766): the same lessons explained in
  Korean for Korean speakers (`translationOf` `ja-grammar`, `plugins/data/ja-grammar-ko`, with `LICENSE`,
  `ATTRIBUTION.md` and `REVIEW.md`), the Korean text **written by an AI model and reviewed in four rounds by agents
  acting as Korean-speaking teachers of Japanese, not by a person**; CC BY-SA 4.0, same credit.
  **Gramática japonesa explicada en español (JLPT N5–N1)** (`ja-grammar-es`) (type `grammar`; bundled; #766): the same
  lessons explained in Spanish (Spain) for Spanish speakers (`translationOf` `ja-grammar`, `plugins/data/ja-grammar-es`,
  with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`), the Spanish text **written by an AI model and reviewed in four
  rounds by agents acting as Spanish-speaking teachers of Japanese, not by a person**; CC BY-SA 4.0, same credit.
  **Грамматика японского языка по-русски (JLPT N5–N1)** (`ja-grammar-ru`) (type `grammar`; bundled; #766): the same
  lessons explained in Russian for Russian speakers (`translationOf` `ja-grammar`, `plugins/data/ja-grammar-ru`,
  with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`), the Russian text **written by an AI model and reviewed in six
  rounds by agents acting as Russian-speaking teachers of Japanese, not by a person**; CC BY-SA 4.0, same credit.
- **Japanese practice exam (≈ JLPT N1)** (`ja-exam-n1`, type `exam`; bundled): practice-exam questions for
  vocabulary, grammar and reading at about JLPT N1 (#659), each tagged with its question type and the word or
  grammar lesson it tests, and the exam's layout (`paper.json`), **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ja-exam-n1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It follows the kinds of questions
  of the JLPT N1 paper; no question, text or instruction is taken from a JLPT paper, a preparation book or other
  published material, and reference material is used only to learn the question types. Not an official JLPT exam:
  scores are estimates. Written by an AI model and checked by AI agents acting as native-speaker teachers and as test
  takers. It **has not been reviewed by a native speaker**.
- **Japanese practice exam (≈ JLPT N2)** (`ja-exam-n2`, type `exam`; bundled): practice-exam questions for
  vocabulary, grammar and reading at about JLPT N2 (#659), each tagged with its question type and the word or
  grammar lesson it tests, and the exam's layout (`paper.json`), **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ja-exam-n2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It follows the kinds of questions
  of the JLPT N2 paper; no question, text or instruction is taken from a JLPT paper, a preparation book or other
  published material, and reference material is used only to learn the question types. Not an official JLPT exam:
  scores are estimates. Written by an AI model and checked by AI agents acting as native-speaker teachers and as test
  takers: two blind solvers matched the key on every question. Version 1.1 holds 1,136 questions of 14 types, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Japanese practice exam (≈ JLPT N3)** (`ja-exam-n3`, type `exam`; bundled): practice-exam questions for
  vocabulary, grammar and reading at about JLPT N3 (#659), each tagged with its question type and the word or
  grammar lesson it tests, and the exam's layout (`paper.json`), **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ja-exam-n3`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It follows the kinds of questions
  of the JLPT N3 paper; no question, text or instruction is taken from a JLPT paper, a preparation book or other
  published material, and reference material is used only to learn the question types. Not an official JLPT exam:
  scores are estimates. Written by an AI model and checked by AI agents acting as native-speaker teachers and as test
  takers: two blind solvers matched the key on every question. Version 1.1 holds 1,168 questions of 12 types, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Japanese practice exam (≈ JLPT N4)** (`ja-exam-n4`, type `exam`; bundled): practice-exam questions for
  vocabulary, grammar and reading at about JLPT N4 (#659), each tagged with its question type and the word or
  grammar lesson it tests, and the exam's layout (`paper.json`), **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ja-exam-n4`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It follows the kinds of questions
  of the JLPT N4 paper; no question, text or instruction is taken from a JLPT paper, a preparation book or other
  published material, and reference material is used only to learn the question types. Not an official JLPT exam:
  scores are estimates. Written by an AI model and checked by AI agents acting as native-speaker teachers and as test
  takers: two blind solvers matched the key on every question. Version 1.1 holds 912 questions of 11 types, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Japanese practice exam (≈ JLPT N5)** (`ja-exam-n5`, type `exam`; bundled): practice-exam questions for
  vocabulary, grammar and reading at about JLPT N5 (#659), each tagged with its question type and the word or
  grammar lesson it tests, and the exam's layout (`paper.json`), **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ja-exam-n5`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It follows the kinds of questions
  of the JLPT N5 paper; no question, text or instruction is taken from a JLPT paper, a preparation book or other
  published material, and reference material is used only to learn the question types. Not an official JLPT exam:
  scores are estimates. Written by an AI model and checked by AI agents acting as native-speaker teachers and as test
  takers: two blind solvers matched the key on every question. Version 1.1 holds 688 questions of 10 types, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Chinese practice exam (≈ HSK 1)** (`zh-exam-hsk1`, type `exam`; bundled): practice-exam questions for reading at
  level 1 of the new HSK (HSK 3.0, #659), with pinyin over every word as on the paper, and the exam's layout
  (`paper.json`), **written for qinqin by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors,
  CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/zh-exam-hsk1`, with `LICENSE`, `ATTRIBUTION.md` and
  `AUTHORING.md`). It follows the parts of the new HSK 1 paper as Chinese Testing International describes them; no
  question, text or instruction is taken from an HSK paper, a preparation book or other published material. The pinyin
  comes from the app's HSK word list (`hsk-words`). Not an official HSK exam: scores are estimates. Written by an AI model and checked by AI agents acting as native-speaker teachers and as test takers: blind solvers matched the key on every question. Version 1.0 holds 240 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Chinese practice exam (≈ HSK 2)** (`zh-exam-hsk2`, type `exam`; bundled): practice-exam questions for reading and for writing characters from pinyin at
  level 2 of the new HSK (HSK 3.0, #659), with pinyin over every word as on the paper, and the exam's layout
  (`paper.json`), **written for qinqin by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors,
  CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/zh-exam-hsk2`, with `LICENSE`, `ATTRIBUTION.md` and
  `AUTHORING.md`). It follows the parts of the new HSK 2 paper as Chinese Testing International describes them; no
  question, text or instruction is taken from an HSK paper, a preparation book or other published material. The pinyin
  comes from the app's HSK word list (`hsk-words`). Not an official HSK exam: scores are estimates. Written by an AI model and checked by AI agents acting as native-speaker teachers and as test takers: blind solvers matched the key on every question. Version 1.0 holds 400 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Chinese practice exam (≈ HSK 3)** (`zh-exam-hsk3`, type `exam`; bundled): practice-exam questions for reading
  and for writing characters from pinyin at about level 3 of the new HSK (HSK 3.0, #659), and the exam's layout
  (`paper.json`), **written for qinqin by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors,
  CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/zh-exam-hsk3`, with `LICENSE`, `ATTRIBUTION.md` and
  `AUTHORING.md`). It follows the parts of the new HSK 3 paper as Chinese Testing International describes them; no
  question, text or instruction is taken from an HSK paper, a preparation book or other published material. Not an
  official HSK exam: scores are estimates. Written by an AI model and checked by AI agents acting as native-speaker teachers and as test takers: blind solvers matched the key on every question. Version 1.0 holds 561 questions, about 16 full exams. It **has not been reviewed by a native
  speaker**.
- **Chinese practice exam (≈ HSK 4)** (`zh-exam-hsk4`, type `exam`; bundled): practice-exam questions for the
  reading part of level 4 of the new HSK (HSK 3.0, #659), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/zh-exam-hsk4`, with `LICENSE`, `ATTRIBUTION.md` and
  `AUTHORING.md`). It follows the parts of the new HSK 4 paper as Chinese Testing International describes them; no
  question, text or instruction is taken from an HSK paper, a preparation book or other published material. Not an
  official HSK exam: scores are estimates. Written by an AI model and checked by AI agents acting as native-speaker teachers and as test takers: blind solvers matched the key on every question. Version 1.0 holds 494 questions, about 16 full exams. It **has not been
  reviewed by a native speaker**.
- **Chinese practice exam (≈ HSK 5)** (`zh-exam-hsk5`, type `exam`; bundled): practice-exam questions for the
  reading part of level 5 of the new HSK (HSK 3.0, #659; cloze texts, parts of a text to put in order and long texts), and the exam's layout (`paper.json`),
  **written for qinqin by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/zh-exam-hsk5`, with `LICENSE`, `ATTRIBUTION.md` and
  `AUTHORING.md`). It follows the parts of the new HSK 5 paper as Chinese Testing International describes them; no
  question, text or instruction is taken from an HSK paper, a preparation book or other published material. Not an
  official HSK exam: scores are estimates. Written by an AI model and checked by AI agents acting as native-speaker
  teachers and as test takers: blind solvers matched the key on every question. Version 1.0 holds 648 questions,
  about 18 full exams. It **has not been reviewed by a native speaker**.
- **Korean practice exam (≈ TOPIK I)** (`ko-exam-topik1`, type `exam`; bundled): practice-exam questions for the
  reading part of TOPIK I (levels 1 and 2, #659) and the exam's layout (`paper.json`), **written for qinqin by the
  project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/ko-exam-topik1`, with `LICENSE`, `ATTRIBUTION.md` and
  `AUTHORING.md`). It follows the kinds of questions of the TOPIK I reading paper; no question, text or instruction is
  taken from a TOPIK paper, a preparation book or other published material. Not an official TOPIK exam: scores are
  estimates. Written by an AI model and checked by AI agents acting as native-speaker teachers and as test takers:
  blind solvers matched the key on every question. Version 1.0 holds 640 questions, about sixteen full exams. It **has
  not been reviewed by a native speaker**.
- **Korean practice exam (≈ TOPIK II)** (`ko-exam-topik2`, type `exam`; bundled): practice-exam questions for the
  reading part of TOPIK II (levels 3 to 6, #659) and the exam's layout (`paper.json`), **written for qinqin by the
  project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/ko-exam-topik2`, with `LICENSE`, `ATTRIBUTION.md` and
  `AUTHORING.md`). It follows the kinds of questions of the TOPIK II reading paper; no question, text or instruction is
  taken from a TOPIK paper, a preparation book or other published material. Not an official TOPIK exam: scores are
  estimates. Written by an AI model and checked by AI agents acting as native-speaker teachers and as test takers:
  blind solvers matched the key on every question. Version 1.0 holds 800 questions, about sixteen full exams. It **has
  not been reviewed by a native speaker**.
- **Chinese practice exam (≈ HSK 6)** (`zh-exam-hsk6`, type `exam`; bundled): practice-exam questions for the
  reading part of level 6 of the new HSK (HSK 3.0, #659; cloze texts, sentences to put into a text and long texts), and the exam's layout (`paper.json`),
  **written for qinqin by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/zh-exam-hsk6`, with `LICENSE`, `ATTRIBUTION.md` and
  `AUTHORING.md`). It follows the parts of the new HSK 6 paper as Chinese Testing International describes them; no
  question, text or instruction is taken from an HSK paper, a preparation book or other published material. Not an
  official HSK exam: scores are estimates. Written by an AI model and checked by AI agents acting as native-speaker
  teachers and as test takers: blind solvers matched the key on every question. Version 1.0 holds 712 questions,
  about 17 full exams. It **has not been reviewed by a native speaker**.
- **German practice exam (≈ A1)** (`de-exam-a1`, type `exam`; bundled): practice-exam questions for German at about
  CEFR level A1 (#659; words and grammar in sentences and a short text, short messages, notices matched to situations
  and a longer text), and the exam's layout (`paper.json`), **written for qinqin by the project and released under
  CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/de-exam-a1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It follows the kinds of tasks of
  common A1 German exams; no question, text or instruction is taken from an exam paper, a model test, a preparation
  book or other published material, and the pack is not connected with the Goethe-Institut, telc, ÖSD or any other
  exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by AI agents acting as
  native-speaker teachers and as test takers. It **has not been reviewed by a native speaker**.
- **German practice exam (≈ A2)** (`de-exam-a2`, type `exam`; bundled): practice-exam questions for German at about
  CEFR level A2 (#659; words and grammar in sentences and a short text, short messages, notices matched to situations
  and a longer text), and the exam's layout (`paper.json`), **written for qinqin by the project and released under
  CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/de-exam-a2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It follows the kinds of tasks of
  common A2 German exams; no question, text or instruction is taken from an exam paper, a model test, a preparation
  book or other published material, and the pack is not connected with the Goethe-Institut, telc, ÖSD or any other
  exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by AI agents acting as
  native-speaker teachers and as test takers. It **has not been reviewed by a native speaker**.
- **German practice exam (≈ B1)** (`de-exam-b1`, type `exam`; bundled): practice-exam questions for German at about
  CEFR level B1 (#659; words and grammar in sentences and a short text, short messages, notices matched to situations,
  a longer text and an article), and the exam's layout (`paper.json`), **written for qinqin by the project and released under
  CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/de-exam-b1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It follows the kinds of tasks of
  common B1 German exams; no question, text or instruction is taken from an exam paper, a model test, a preparation
  book or other published material, and the pack is not connected with the Goethe-Institut, telc, ÖSD or any other
  exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by AI agents acting as
  native-speaker teachers and as test takers. It **has not been reviewed by a native speaker**.
- **German practice exam (≈ B2)** (`de-exam-b2`, type `exam`; bundled): practice-exam questions for German at about
  CEFR level B2 (#659; words and grammar in sentences and a short text, short messages, notices matched to situations,
  a longer text and an article), and the exam's layout (`paper.json`), **written for qinqin by the project and released under
  CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/de-exam-b2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It follows the kinds of tasks of
  common B2 German exams; no question, text or instruction is taken from an exam paper, a model test, a preparation
  book or other published material, and the pack is not connected with the Goethe-Institut, telc, ÖSD or any other
  exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by AI agents acting as
  native-speaker teachers and as test takers. It **has not been reviewed by a native speaker**.
- **Spanish practice exam (≈ A1)** (`es-exam-a1`, type `exam`; bundled): practice-exam questions for Spanish at about
  CEFR level A1 in the Spanish of Spain (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations and a longer text; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/es-exam-a1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the DELE and other common A1 Spanish exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  the Instituto Cervantes (DELE, SIELE) or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  480 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Spanish practice exam (≈ A2)** (`es-exam-a2`, type `exam`; bundled): practice-exam questions for Spanish at about
  CEFR level A2 in the Spanish of Spain (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations and a longer text; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/es-exam-a2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the DELE and other common A2 Spanish exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  the Instituto Cervantes (DELE, SIELE) or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  481 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Spanish practice exam (≈ B1)** (`es-exam-b1`, type `exam`; bundled): practice-exam questions for Spanish at about
  CEFR level B1 in the Spanish of Spain (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations, a longer text and an article; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/es-exam-b1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the DELE and other common B1 Spanish exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  the Instituto Cervantes (DELE, SIELE) or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  560 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Spanish practice exam (≈ B2)** (`es-exam-b2`, type `exam`; bundled): practice-exam questions for Spanish at about
  CEFR level B2 in the Spanish of Spain (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations, a longer text and an article; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/es-exam-b2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the DELE and other common B2 Spanish exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  the Instituto Cervantes (DELE, SIELE) or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  560 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **French practice exam (≈ A1)** (`fr-exam-a1`, type `exam`; bundled): practice-exam questions for French at about
  CEFR level A1 in the French of France (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations and a longer text; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/fr-exam-a1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the DELF and other common A1 French exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  France Éducation international (DELF, DALF, TCF) or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  480 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **French practice exam (≈ A2)** (`fr-exam-a2`, type `exam`; bundled): practice-exam questions for French at about
  CEFR level A2 in the French of France (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations and a longer text; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/fr-exam-a2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the DELF and other common A2 French exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  France Éducation international (DELF, DALF, TCF) or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  480 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **French practice exam (≈ B1)** (`fr-exam-b1`, type `exam`; bundled): practice-exam questions for French at about
  CEFR level B1 in the French of France (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations, a longer text and an article; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/fr-exam-b1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the DELF and other common B1 French exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  France Éducation international (DELF, DALF, TCF) or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  562 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **French practice exam (≈ B2)** (`fr-exam-b2`, type `exam`; bundled): practice-exam questions for French at about
  CEFR level B2 in the French of France (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations, a longer text and an article; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/fr-exam-b2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the DELF and other common B2 French exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  France Éducation international (DELF, DALF, TCF) or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  560 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Italian practice exam (≈ A1)** (`it-exam-a1`, type `exam`; bundled): practice-exam questions for Italian at about
  CEFR level A1 in standard Italian (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations and a longer text; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/it-exam-a1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the CELI and other common A1 Italian exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  the Università per Stranieri di Perugia (CELI), the Università per Stranieri di Siena (CILS), the Società Dante Alighieri (PLIDA) or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  480 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Italian practice exam (≈ A2)** (`it-exam-a2`, type `exam`; bundled): practice-exam questions for Italian at about
  CEFR level A2 in standard Italian (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations and a longer text; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/it-exam-a2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the CELI and other common A2 Italian exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  the Università per Stranieri di Perugia (CELI), the Università per Stranieri di Siena (CILS), the Società Dante Alighieri (PLIDA) or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  480 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Italian practice exam (≈ B1)** (`it-exam-b1`, type `exam`; bundled): practice-exam questions for Italian at about
  CEFR level B1 in standard Italian (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations, a longer text and an article; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/it-exam-b1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the CELI and other common B1 Italian exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  the Università per Stranieri di Perugia (CELI), the Università per Stranieri di Siena (CILS), the Società Dante Alighieri (PLIDA) or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  560 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Italian practice exam (≈ B2)** (`it-exam-b2`, type `exam`; bundled): practice-exam questions for Italian at about
  CEFR level B2 in standard Italian (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations, a longer text and an article; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/it-exam-b2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the CELI and other common B2 Italian exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  the Università per Stranieri di Perugia (CELI), the Università per Stranieri di Siena (CILS), the Società Dante Alighieri (PLIDA) or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  560 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **English practice exam (≈ A1)** (`en-exam-a1`, type `exam`; bundled): practice-exam questions for English at about
  CEFR level A1 in British English (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations and a longer text; explanations in English, German and Croatian), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/en-exam-a1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the Cambridge English exams and other common A1 English exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  Cambridge University Press & Assessment, IELTS, Trinity College London or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  480 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **English practice exam (≈ A2)** (`en-exam-a2`, type `exam`; bundled): practice-exam questions for English at about
  CEFR level A2 in British English (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations and a longer text; explanations in English, German and Croatian), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/en-exam-a2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the Cambridge English exams and other common A2 English exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  Cambridge University Press & Assessment, IELTS, Trinity College London or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  480 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **English practice exam (≈ B1)** (`en-exam-b1`, type `exam`; bundled): practice-exam questions for English at about
  CEFR level B1 in British English (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations, a longer text and an article; explanations in English, German and Croatian), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/en-exam-b1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the Cambridge English exams and other common B1 English exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  Cambridge University Press & Assessment, IELTS, Trinity College London or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  560 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **English practice exam (≈ B2)** (`en-exam-b2`, type `exam`; bundled): practice-exam questions for English at about
  CEFR level B2 in British English (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations, a longer text and an article; explanations in English, German and Croatian), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/en-exam-b2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the Cambridge English exams and other common B2 English exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  Cambridge University Press & Assessment, IELTS, Trinity College London or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  560 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Russian practice exam (≈ A1)** (`ru-exam-a1`, type `exam`; bundled): practice-exam questions for Russian at about
  CEFR level A1 in standard Russian (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations and a longer text; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/ru-exam-a1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the TORFL (ТРКИ) and other common A1 Russian exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  the TORFL (ТРКИ) testing centres or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  480 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Russian practice exam (≈ A2)** (`ru-exam-a2`, type `exam`; bundled): practice-exam questions for Russian at about
  CEFR level A2 in standard Russian (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations and a longer text; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/ru-exam-a2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the TORFL (ТРКИ) and other common A2 Russian exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  the TORFL (ТРКИ) testing centres or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  483 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Russian practice exam (≈ B1)** (`ru-exam-b1`, type `exam`; bundled): practice-exam questions for Russian at about
  CEFR level B1 in standard Russian (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations, a longer text and an article; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/ru-exam-b1`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the TORFL (ТРКИ) and other common B1 Russian exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  the TORFL (ТРКИ) testing centres or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  560 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Russian practice exam (≈ B2)** (`ru-exam-b2`, type `exam`; bundled): practice-exam questions for Russian at about
  CEFR level B2 in standard Russian (#659; words and grammar in sentences and a short text, short messages, notices matched to
  situations, a longer text and an article; explanations in English and German), and the exam's layout (`paper.json`), **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/ru-exam-b2`, with `LICENSE`, `ATTRIBUTION.md` and `AUTHORING.md`). It
  follows the kinds of tasks of the TORFL (ТРКИ) and other common B2 Russian exams; no question, text or instruction is taken from
  an exam paper, a model test, a preparation book or other published material, and the pack is not connected with
  the TORFL (ТРКИ) testing centres or any other exam provider. Not an official exam: scores are estimates. Written by an AI model and checked by
  AI agents acting as native-speaker teachers and as blind test takers, in three review rounds. Version 1.0 holds
  560 questions, about 16 full exams. It **has not been reviewed by a native speaker**.
- **Njemačka gramatika na hrvatskom (≈ A1–B2)** (`de-grammar-hr`, type `grammar`; bundled): German grammar
  lessons explained in Croatian, for Croatian speakers, in four levels (≈ A1 to B2), each grammar point taught with
  4–8 example sentences, Croatian translations and exercise answers, **written for qinqin by an AI model (Claude,
  Anthropic) and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/de-grammar-hr`, with `LICENSE` and `ATTRIBUTION.md`). The CEFR
  publishes no grammar list; the choice and order of points per level are qinqin's own, nothing is taken from a
  textbook or a published list, and the levels are estimates. A second AI pass checked every lesson; it **has not
  been reviewed by a native speaker or a teacher**; errors are possible.
- **German grammar (≈ A1–B2)** (`de-grammar-en`, type `grammar`; bundled): the same 109 German grammar points as
  `de-grammar-hr`, under the same lesson ids and with the same German examples, explained in English for English
  speakers (`translationOf: de-grammar-hr`), **written for qinqin by an AI model (Claude, Anthropic) and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/de-grammar-en`, with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). The choice and order of points are
  qinqin's own and the levels are estimates. Every lesson was **reviewed by agents acting as English-speaking teachers
  of German** in rounds until no blocking point was left; **not yet by a person**; errors are possible.
- **German grammar (≈ A1–B2) in more languages** (`de-grammar-ru`, `de-grammar-es`, `de-grammar-it`, `de-grammar-fr`, `de-grammar-pt`, `de-grammar-zh`, `de-grammar-ja`, `de-grammar-ko`; type `grammar`; bundled): the same 109 German grammar points as `de-grammar-hr`, under the same lesson ids and with the same German examples (`translationOf: de-grammar-hr`), explained in Russian, Spanish, Italian, French, European Portuguese, Chinese (Simplified characters), Japanese, Korean for speakers of those languages, **written for qinqin by an AI model (Claude, Anthropic) and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; each in `plugins/data/<id>`, with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Every lesson was **reviewed by agents acting as teachers of German who speak the explanation language**, in rounds until no blocking point was left; **not yet by a person**; errors are possible.
- **Russian grammar (≈ A1–B1)** (`ru-grammar`, type `grammar`; bundled) and **Russische Grammatik auf Deutsch
  (≈ A1–B1)** (`ru-grammar-de`, type `grammar`; bundled; #714): the same 91 Russian grammar points in three levels
  (≈ A1, A2, B1), explained in English and in German (one explanation language per pack), each taught with 4–8 example
  sentences with stress marks, translations and exercise answers, **written for qinqin by an AI model (Claude,
  Anthropic) and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/ru-grammar` and `plugins/data/ru-grammar-de`, each with
  `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). The CEFR publishes no grammar list and the ТРКИ (TORFL) minimums are
  copyrighted books that were not used: the choice and order of points are qinqin's own and the levels are estimates.
  Every lesson was **reviewed by agents acting as native Russian teachers** (and the German pack also by agents
  acting as native German speakers) in rounds until no blocking point was left; **not yet by a person**; errors are
  possible.
- **European Portuguese grammar (≈ A1–B1)** (`pt-grammar`, type `grammar`; bundled) and **Portugiesische Grammatik
  auf Deutsch (Portugal, ≈ A1–B1)** (`pt-grammar-de`, type `grammar`; bundled; #740, #738): 12 sounds-and-spelling
  lessons (tagged `pronunciation`: the sounds of European Portuguese, how they are written and the IPA symbols the app
  uses) and the same 91 grammar points of the Portuguese of Portugal in three levels (≈ A1, A2, B1), explained in English and in German (one explanation language per
  pack), each taught with 4–8 example sentences, translations and exercise answers, and a broad IPA transcription of
  European Portuguese where the sound teaches something, **written for qinqin by an AI model (Claude, Anthropic) and
  released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/pt-grammar` and `plugins/data/pt-grammar-de`, each with `LICENSE`, `ATTRIBUTION.md` and
  `REVIEW.md`). The Portuguese is European, in the spelling of the 1990 agreement as Portugal applies it; Brazilian
  forms appear only in the explanations, labelled. The CEFR publishes no grammar list and the Camões and QuaREPE lists
  are copyrighted and were not used: the choice and order of points are qinqin's own and the levels are estimates.
  Every lesson was **reviewed by agents acting as native European Portuguese teachers** (and the German pack also by
  agents acting as native German speakers) in rounds until no blocking point was left; **not yet by a person**; errors
  are possible.
- **Korean grammar (beginner–intermediate)** (`ko-grammar`, type `grammar`; bundled) and **Koreanische Grammatik auf
  Deutsch (Anfänger bis Mittelstufe)** (`ko-grammar-de`, type `grammar`; bundled; #209, K14): the same 100 grammar
  points of standard South Korean in four levels of 25, explained in English and in German (one explanation language
  per pack; the German pack is a translation of the English one, `translationOf`), each taught with 4–8 example
  sentences, translations and exercise answers, and the sentence's pronunciation in Hangul where it differs from the
  spelling, **written for qinqin by an AI model (Claude, Anthropic) and released under CC BY-SA 4.0** (credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/ko-grammar` and
  `plugins/data/ko-grammar-de`, each with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). No TOPIK material, textbook or
  published grammar list was used: the choice and order of points are qinqin's own and the levels are estimates. Key
  words name Basic Korean Dictionary headwords by their written form only. **Reviewed in two rounds by agents acting as native Korean
  teachers, not yet by a person**; errors are possible. **Korejska gramatika na hrvatskom** (`ko-grammar-hr`, type
  `grammar`; bundled; #766): the same lessons and Korean examples explained in Croatian for Croatian speakers
  (`translationOf` `ko-grammar`, `plugins/data/ko-grammar-hr` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`), the
  Croatian text **written by an AI model and reviewed in five rounds by agents acting as Croatian-speaking teachers of
  Korean, not by a person**; CC BY-SA 4.0, same credit. **韓国語文法（日本語解説・初級〜中級）** (`ko-grammar-ja`, type
  `grammar`; bundled; #766): the same lessons and Korean examples explained in Japanese for Japanese speakers
  (`translationOf` `ko-grammar`, `plugins/data/ko-grammar-ja` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`), the
  Japanese text **written by an AI model and reviewed in four rounds by agents acting as Japanese-speaking teachers of
  Korean, not by a person**; CC BY-SA 4.0, same credit. **韩语语法（中文讲解·初级至中级）** (`ko-grammar-zh`, type
  `grammar`; bundled; #766): the same lessons and Korean examples explained in Chinese (Simplified characters) for
  Chinese speakers (`translationOf` `ko-grammar`, `plugins/data/ko-grammar-zh` with `LICENSE`, `ATTRIBUTION.md` and
  `REVIEW.md`), the Chinese text **written by an AI model and reviewed in four rounds by agents acting as
  Chinese-speaking teachers of Korean, not by a person**; CC BY-SA 4.0, same credit. **Gramática coreana explicada en
  español (niveles 1–4)** (`ko-grammar-es`, type `grammar`; bundled; #766): the same lessons and Korean examples
  explained in Spanish (Spain) for Spanish speakers (`translationOf` `ko-grammar`, `plugins/data/ko-grammar-es` with
  `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`), the Spanish text **written by an AI model and reviewed in three rounds
  by agents acting as Spanish-speaking teachers of Korean, not by a person**; CC BY-SA 4.0, same credit.
  **Грамматика корейского языка по-русски (уровни 1–4)** (`ko-grammar-ru`, type `grammar`; bundled; #766): the same
  lessons and Korean examples explained in Russian for Russian speakers (`translationOf` `ko-grammar`,
  `plugins/data/ko-grammar-ru` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`), the Russian text **written by an AI
  model and reviewed in four rounds by agents acting as Russian-speaking teachers of Korean, not by a person**; CC BY-SA
  4.0, same credit.
- **Spanish grammar (Spain, ≈ A1–B1)** (`es-grammar`, type `grammar`; bundled) and **Spanische Grammatik auf Deutsch
  (Spanien, ≈ A1–B1)** (`es-grammar-de`, type `grammar`; bundled; #207): 11 sounds-and-spelling lessons (tagged
  `pronunciation`: the sounds of the Spanish of Spain, how they are written and the IPA symbols the app uses) and the
  same 91 grammar points in three levels (≈ A1 33, A2 30, B1 28), explained in English and in German (one explanation
  language per pack), each taught with 4–8 example sentences, translations and exercise answers, and a broad IPA
  transcription of Madrid Spanish where the sound teaches something, **written for qinqin by an AI model (Claude,
  Anthropic) and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/es-grammar` and `plugins/data/es-grammar-de`, each with
  `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). The Spanish is Spain's (Castilian: vosotros, the pretérito perfecto as
  Spain uses it, distinción), in today's RAE spelling; Latin American forms appear only in the explanations, labelled.
  The CEFR publishes no grammar list and the Instituto Cervantes *Plan curricular* is copyrighted and was not used:
  the choice and order of points are qinqin's own and the levels are estimates. Every lesson was **reviewed by agents
  acting as native Spanish teachers from Spain** (and the German pack also by agents acting as native German
  speakers) in rounds until no blocking point was left; **not yet by a person**; errors are possible.
- **Italian grammar (≈ A1–B1)** (`it-grammar`, type `grammar`; bundled) and **Italienische Grammatik auf Deutsch
  (≈ A1–B1)** (`it-grammar-de`, type `grammar`; bundled): 9 sounds-and-spelling lessons (tagged
  `pronunciation`: the sounds of standard Italian, how they are written and the IPA symbols the app uses) and 91
  grammar points in three levels (≈ A1 33, A2 30, B1 28), explained in English and in German (one explanation
  language per pack, lesson for lesson the same), each taught with example sentences,
  translations and exercise answers, and a broad IPA transcription of standard Italian where the sound teaches
  something, **written for qinqin by an AI model (Claude, Anthropic) and released under CC BY-SA 4.0** (credit:
  "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/it-grammar` and
  `plugins/data/it-grammar-de`, each with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). The Italian is standard Italian; regional forms appear only in the explanations,
  labelled. The CEFR publishes no grammar list and no CILS, CELI or PLIDA material was used: the choice and order of
  points are qinqin's own and the levels are estimates. Every lesson was **reviewed by agents acting as native
  teachers of Italian** in three rounds, the last with no findings (and the German pack in three more rounds by
  agents acting as native German speakers); **not yet by a person**; errors are possible.
- **French grammar (≈ A1–B1)** (`fr-grammar`, type `grammar`; bundled) and **Französische Grammatik auf Deutsch
  (≈ A1–B1)** (`fr-grammar-de`, type `grammar`; bundled): 10 sounds-and-spelling lessons (tagged `pronunciation`: the
  sounds of the French of France, how they are written, liaison and elision, and the IPA symbols the app uses) and 91
  grammar points in three levels (≈ A1 33, A2 30, B1 28), explained in English and in German (one explanation
  language per pack, lesson for lesson the same), each taught with example sentences, translations and exercise
  answers, and a broad IPA transcription where the sound teaches something, **written for qinqin by an AI model
  (Claude, Anthropic) and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/fr-grammar` and `plugins/data/fr-grammar-de`, each with
  `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). The French is that of France; regional forms (Belgian and Swiss)
  appear only in the explanations, labelled. The CEFR publishes no grammar list and no DELF, DALF or France Education
  International material was used: the choice and order of points are qinqin's own and the levels are estimates.
  Every lesson was **reviewed by agents acting as native teachers of French** in rounds until one had no findings
  (and the German pack in more rounds by agents acting as native German speakers); **not yet by a person**; errors
  are possible.
- **Croatian twins of the Romance grammar** (`es-grammar-hr`, `pt-grammar-hr`, `fr-grammar-hr`, `it-grammar-hr`,
  type `grammar`; bundled): the lessons of `es-grammar`, `pt-grammar`, `fr-grammar` and `it-grammar` under the same
  ids and with the same study-language examples, explained in Croatian for Croatian speakers (comparing with Croatian
  where it helps, not translated word for word) with Croatian translations, **written for qinqin by an AI model
  (Claude, Anthropic) and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; each pack with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Every part was
  **reviewed by agents acting as Croatian-speaking teachers of the language** in rounds until one had no findings;
  **not yet by a person**; errors are possible.
- **Romance twins of the Romance grammar** (`es-grammar-fr`, `es-grammar-it`, `es-grammar-pt`, `fr-grammar-es`, `fr-grammar-it`, `fr-grammar-pt`, `it-grammar-es`, `it-grammar-fr`, `it-grammar-pt`, `pt-grammar-es`, `pt-grammar-fr`, `pt-grammar-it`, type `grammar`;
  bundled): the lessons of `es-grammar`, `pt-grammar`, `fr-grammar` and `it-grammar` under the same ids and with the
  same study-language examples, explained in each of the other three languages (Spanish, European Portuguese, French,
  Italian) for its speakers, comparing with their language where it helps, with translations into it, **written for
  qinqin by an AI model (Claude, Anthropic) and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA
  4.0", https://github.com/Elaktrato/qinqin; each pack with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Every part
  was **reviewed by agents acting as teachers of the language who speak the reader's language**, in rounds and with
  a sweep for study-language words left unquoted; **not yet by a person**; errors are possible (`REVIEW.md`).
- **Grammar in more languages (2026-12-31)** (`ko-grammar-fr`, `ko-grammar-it`, `ko-grammar-lt`, `ko-grammar-ms`, `ko-grammar-pt`; type `grammar`; bundled): the lessons
  and examples of the first grammar pack of each language, explained in one more language (`translationOf`; each pack in
  `plugins/data/<id>` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). **Written by an AI model and reviewed in rounds by agents
  acting as teachers who speak the explanation language, not yet by a person.** CC BY-SA 4.0, credit "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin.
- **Spanish, European Portuguese, French and Italian grammar in more languages** (`es-grammar-ru`, `pt-grammar-ru`, `fr-grammar-ru`, `it-grammar-ru`, `es-grammar-zh`, `pt-grammar-zh`, `fr-grammar-zh`, `it-grammar-zh`, `es-grammar-ja`, `es-grammar-ko`, `pt-grammar-ja`, `pt-grammar-ko`, `fr-grammar-ja`, `fr-grammar-ko`, `it-grammar-ja`, `it-grammar-ko`, type `grammar`;
  bundled): the lessons of `es-grammar`, `pt-grammar`, `fr-grammar` and `it-grammar` under the same ids and with the
  same study-language examples, explained for speakers of another interface language (the reader's language: Russian, Chinese, Japanese, Korean)
  and comparing with it where it helps, with translations into it, **written for qinqin by an AI model (Claude,
  Anthropic) and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; each pack with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Every part was
  **reviewed by agents acting as teachers of the language who speak the reader's language**, in rounds; **not yet by
  a person**; errors are possible (`REVIEW.md`).
- **Japanese grammar points (OpenJLPT)** (`ja-grammar-openjlpt`, type `grammar`; bundled): the 526 grammar points of
  [OpenJLPT](https://github.com/evanclan/OpenJLPT) (N5 81, N4 98, N3 101, N2 123, N1 123), release 0.3.0, commit
  `0d1d3410bec90bd4098a7c72de820543cb4f707c`, `data/json/grammar/n5.json` … `n1.json` (SHA-256 pinned in
  `scripts/openjlpt-grammar/pin.json`): pattern, meaning, formation, notes and two or three example sentences with
  their reviewed kana readings and English translations each. **CC BY-SA 4.0**, © the OpenJLPT contributors, who
  state the grammar dataset is original writing ("the explanations and all example sentences were written for
  OpenJLPT, not copied from textbooks or sites", `sources/grammar/README.md`). Credit: "Grammar points from OpenJLPT
  (https://github.com/evanclan/OpenJLPT), OpenJLPT contributors, CC BY-SA 4.0". The pack is an adaptation (converted
  by `scripts/build-openjlpt-grammar.mjs --openjlpt <dir>`, which reads the files as data: the pattern becomes the
  lesson title, the formation its pattern lines, the notes its body, a "Reading:" line is added for a pattern with
  kanji, the ruby becomes a kana reading, the pattern is highlighted where it occurs once in a sentence, two
  translations are corrected after qinqin's teacher review (`scripts/openjlpt-grammar/corrections.json`, CC BY-SA
  4.0, listed in `ATTRIBUTION.md`); no exercise answers are added) and is shared under CC BY-SA 4.0 (`plugins/data/ja-grammar-openjlpt`, with `LICENSE`, the legal
  code, and `ATTRIBUTION.md`). The levels are OpenJLPT's ("the consensus of common JLPT preparation materials"), not
  official levels; the JLPT publishes no grammar list. OpenJLPT's other sources are **not** in this pack: Jonathan
  Waller's lists give OpenJLPT its word and kanji levels, Tatoeba its word examples, JMdict and KANJIDIC2 its word and
  kanji data; none of them is used for its grammar. The pack's `sameAs` links (328 points to the `ja-grammar` lesson
  teaching the same point) come from `scripts/openjlpt-grammar/overlaps.tsv`, written for qinqin (CC BY-SA 4.0, ids
  only; curated by agents, not yet reviewed by a person); `ja-grammar` itself contains no OpenJLPT text and stays
  CC BY-SA 4.0. The Grammar page lists both packs as one list per level, qinqin's lessons first. Not reviewed by a native
  speaker for qinqin; a spot sample as the app shows it goes to teacher agents
  (`docs/superpowers/plans/2026-11-30-openjlpt-grammar-sample.md`).
  Since #373 each point also carries OpenJLPT's **topic tags** (`tags`, 1 to 3 per point from OpenJLPT's controlled
  vocabulary of 70, e.g. `permission`, `giving-receiving`; CC BY-SA 4.0 like the rest of the pack): ids only, kept in
  this pack, so `ja-grammar` stays CC BY-SA 4.0. The Grammar page filters by them; a `ja-grammar` lesson is found
  through the points it shares (the server merges the tags at runtime, nothing is written into `ja-grammar`). The
  labels shown for the tags ("Giving and receiving") are qinqin's own words in its catalogues (CC BY-SA 4.0).

## Courses

- **Chinese course (≈ HSK 1–4)** (`zh-course`, type `course`; bundled) and **Japanese course (≈ JLPT N5–N3)**
  (`ja-course`, type `course`; bundled): the course skeletons (sections, units, themes, the placement of the
  grammar lessons, the characters each unit introduces, checkpoints) and the reading texts with their English
  translations, **written for qinqin by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors,
  CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/zh-course` and `plugins/data/ja-course`, each with
  `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). The selection and order are qinqin's own, not taken from a textbook,
  a course or a syllabus. The packs contain **no level-list words**: each server fills the units from its installed
  `hsk-words` or `jlpt-words` list, which keep their own licences (above). The content was **reviewed by agents
  acting as native-speaker teachers, not yet by a person** (`REVIEW.md`); errors are possible.
- **Keigo and business Japanese** (`ja-keigo`, type `course`, `kind: "special"`; bundled): a specialised course beside
  `ja-course`: explanation notes, quick checks, the words chosen for each unit, sentences to build and short
  dialogues, emails and texts with English translations, **written for qinqin by the project and released under CC BY
  4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/ja-keigo` with
  `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are written forms the course chose itself, looked up in the
  installed JMdict; no level list is copied. The content was **reviewed by agents acting as native-speaker teachers,
  not yet by a person** (`REVIEW.md`).
- **Travel Japanese** (`ja-travel`, type `course`, `kind: "special"`; bundled): a specialised travel course beside
  the Japanese course (getting there, out and about, when things go wrong): notes, quick checks, the words chosen for each unit,
  sentences to build and short dialogues with English translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ja-travel` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  JMdict; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Travel Chinese** (`zh-travel`, type `course`, `kind: "special"`; bundled): a specialised travel course beside
  the Chinese course (getting there, out and about, when things go wrong): notes, quick checks, the words chosen for each unit,
  sentences to build and short dialogues with English translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/zh-travel` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  CC-CEDICT; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Travel Spanish (Spain)** (`es-travel`, type `course`, `kind: "special"`; bundled): a specialised travel course beside
  the Spanish course (getting there, out and about, when things go wrong): notes, quick checks, the words chosen for each unit,
  sentences to build and short dialogues with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/es-travel` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Spanish dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **German for travellers** (`de-travel`, type `course`, `kind: "special"`; bundled): a specialised travel course beside
  the German course (getting there, out and about, when things go wrong): notes, quick checks, the words chosen for each unit,
  sentences to build and short dialogues with English and Croatian translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/de-travel` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed German dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Travel Korean** (`ko-travel`, type `course`, `kind: "special"`; bundled): a specialised travel course beside
  the Korean course (getting there, out and about, when things go wrong): notes, quick checks, the words chosen for each unit,
  sentences to build and short dialogues with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ko-travel` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Korean dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Travel Portuguese (Portugal)** (`pt-travel`, type `course`, `kind: "special"`; bundled): a specialised travel course beside
  the Portuguese course (getting there, out and about, when things go wrong): notes, quick checks, the words chosen for each unit,
  sentences to build and short dialogues with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/pt-travel` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Portuguese dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Travel Russian** (`ru-travel`, type `course`, `kind: "special"`; bundled): a specialised travel course beside
  the Russian course (getting there, out and about, when things go wrong): notes, quick checks, the words chosen for each unit,
  sentences to build and short dialogues with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ru-travel` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Russian dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Travel Lithuanian** (`lt-travel`, type `course`, `kind: "special"`; bundled): a specialised travel course beside
  the Lithuanian course (getting there, out and about, when things go wrong): notes, quick checks, the words chosen for each unit,
  sentences to build and short dialogues with English translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/lt-travel` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Lithuanian dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Malay for travellers** (`ms-travel`, type `course`, `kind: "special"`; bundled): a specialised travel course beside
  the Malay course (getting there, out and about, when things go wrong): notes, quick checks, the words chosen for each unit,
  sentences to build and short dialogues with English translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ms-travel` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Malay dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **French for travellers (France)** (`fr-travel`, type `course`, `kind: "special"`; bundled): a specialised travel course beside
  the French course (getting there, out and about, when things go wrong, set in France): notes, quick checks, the words chosen for each unit,
  sentences to build and short dialogues with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/fr-travel` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed French dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Italian for travellers (Italy)** (`it-travel`, type `course`, `kind: "special"`; bundled): a specialised travel course beside
  the Italian course (getting there, out and about, when things go wrong, set in Italy): notes, quick checks, the words chosen for each unit,
  sentences to build and short dialogues with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/it-travel` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Italian dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **English for travellers** (`en-travel`, type `course`, `kind: "special"`; bundled): a specialised travel course beside
  the English course (getting there, out and about, when things go wrong, set in the United Kingdom): notes, quick checks, the words chosen for each unit,
  sentences to build and short dialogues with German and Croatian translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/en-travel` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed English dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Japanese culture** (`ja-culture`, type `course`, `kind: "special"`; bundled): a specialised culture course beside
  the Japanese course (people, everyday life, the country): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts with English translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ja-culture` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  JMdict; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Role language in Japanese fiction** (`ja-yakuwarigo`, type `course`, `kind: "special"`; bundled): a specialised course beside
  the Japanese course (役割語: how old professors, young ladies, samurai, tough guys and dialect characters talk in manga, anime and games, each beside the everyday form): notes, quick checks, the words chosen for each unit,
  sentences to build and short invented reading texts; every character and line is invented and nothing is quoted from a real work (the term is credited to Kinsui Satoshi) with English translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ja-yakuwarigo` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  JMdict; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Number wordplay (goroawase)** (`ja-goroawase`, type `course`, `kind: "special"`; bundled): a specialised course beside
  the Japanese course (語呂合わせ: reading numbers as words, 4649 and friends, days of the year, phone numbers and pager codes, history dates and maths mnemonics): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts; the well-known mnemonics are common knowledge, checked against several web sources (listed in `REVIEW.md`) with English translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ja-goroawase` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  JMdict; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Kansai-ben** (`ja-kansai`, type `course`, `kind: "special"`; bundled): a specialised course beside the Japanese
  course on the speech of Osaka, Kyoto and Kobe (#1041; sounds and pitch accent, や for だ, へん and ひん, はる, the changed
  verb forms, everyday words, shop talk, boke and tsukkomi, Kyoto speech), every Kansai line with its standard form:
  notes, quick checks, the words chosen for each unit with the meanings their cards show, sentences to build and
  short invented reading texts with English translations, **written for qinqin by the project and released under
  CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ja-kansai` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in JMdict by
  entry (`j:<ent_seq>`); no level list is copied. No dialect recordings are bundled: the Crowdsourced Parallel Speech
  Corpus of Japanese Dialects (CPJD, Takamichi et al., CC BY-SA 4.0 by its page, checked 2026-12-29) was looked at for
  Kansai clips and left for later (its files are on a host this project's tooling does not reach). **Reviewed by
  agents acting as native-speaker teachers, not yet by a person**.
- **Japanese theme decks** (`ja-decks`, type `decks`; bundled): two ready-made decks (Kansai-ben everyday words, 109
  entries; Kyoto speech, 14) of JMdict entries by key (`j:<ent_seq>`), each an entry whose first meaning JMdict tags
  with the dialect code `ksb`, `osb` or `kyb` (#1041). The choice, order, titles and notes (English and German) are
  **written for qinqin and released under CC BY-SA 4.0** (`plugins/data/ja-decks` with `LICENSE`, `ATTRIBUTION.md`
  and `REVIEW.md`); the words, readings and meanings a learner sees come from the installed JMdict (EDRDG, CC BY-SA
  4.0). **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Chinese culture** (`zh-culture`, type `course`, `kind: "special"`; bundled): a specialised culture course beside
  the Chinese course (people, everyday life, the country): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts with English translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/zh-culture` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  CC-CEDICT; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Business Chinese** (`zh-business`, type `course`, `kind: "special"`; bundled): a specialised course beside
  the Chinese course: meetings, emails, dinners and deals (meeting people, doing business, relationships): notes, quick checks, the words chosen for each unit,
  sentences to build and reading texts (emails, dialogues, forms) with English translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/zh-business` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  CC-CEDICT; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Spanish culture** (`es-culture`, type `course`, `kind: "special"`; bundled): a specialised culture course beside
  the Spanish course (people, everyday life, the country): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/es-culture` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Spanish dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **German culture** (`de-culture`, type `course`, `kind: "special"`; bundled): a specialised culture course beside
  the German course (people, everyday life, the country): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts with English and Croatian translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/de-culture` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed German dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **German for work and daily life** (`de-work`, type `course`, `kind: "special"`; bundled): a specialised course beside
  the German course: jobs, offices and paperwork for living and working in Germany (finding work, at work, daily life and paperwork): notes, quick checks, the words chosen for each unit,
  sentences to build and reading texts (emails, dialogues, forms) with English and Croatian translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/de-work` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed German dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Korean culture** (`ko-culture`, type `course`, `kind: "special"`; bundled): a specialised culture course beside
  the Korean course (people, everyday life, the country): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ko-culture` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Korean dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Portuguese culture** (`pt-culture`, type `course`, `kind: "special"`; bundled): a specialised culture course beside
  the Portuguese course (people, everyday life, the country): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/pt-culture` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Portuguese dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Portuguese forms of address and paperwork** (`pt-paperwork`, type `course`, `kind: "special"`; bundled): a specialised course beside
  the Portuguese course: tu, você, o senhor, letters and the offices of everyday life in Portugal (addressing people, papers, living): notes, quick checks, the words chosen for each unit,
  sentences to build and reading texts (emails, dialogues, forms) with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/pt-paperwork` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Portuguese dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Russian culture** (`ru-culture`, type `course`, `kind: "special"`; bundled): a specialised culture course beside
  the Russian course (people, everyday life, the country): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ru-culture` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Russian dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Lithuanian culture** (`lt-culture`, type `course`, `kind: "special"`; bundled): a specialised culture course beside
  the Lithuanian course (people, everyday life, the country): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts with English translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/lt-culture` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Lithuanian dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Malaysian culture** (`ms-culture`, type `course`, `kind: "special"`; bundled): a specialised culture course beside
  the Malay course (people, everyday life, the country): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts with English translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ms-culture` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Malay dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **French culture** (`fr-culture`, type `course`, `kind: "special"`; bundled): a specialised culture course beside
  the French course (people, everyday life, the country: France): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/fr-culture` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed French dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Italian culture** (`it-culture`, type `course`, `kind: "special"`; bundled): a specialised culture course beside
  the Italian course (people, everyday life, the country: Italy): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts with English and German translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/it-culture` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed Italian dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **British culture** (`en-culture`, type `course`, `kind: "special"`; bundled): a specialised culture course beside
  the English course (people, everyday life, the country: the United Kingdom): notes, quick checks, the words chosen for each unit,
  sentences to build and short reading texts with German and Croatian translations, **written for qinqin by the project and released
  under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/en-culture` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). Its words are looked up in
  the installed English dictionary; no level list is copied. **Reviewed by agents acting as native-speaker teachers, not yet by a person**.
- **Japanese phrasebook** (`ja-phrasebook`, type `phrasebook`; bundled): useful Japanese phrases for travellers in 14 situations with
  translations into English, notes and local tips, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/ja-phrasebook` with
  `LICENSE` and `ATTRIBUTION.md`); many phrases come from `ja-travel`. **Reviewed by agents acting as native-speaker
  teachers, not yet by a person**.
- **Chinese phrasebook** (`zh-phrasebook`, type `phrasebook`; bundled): useful Chinese phrases for travellers in 14 situations with
  translations into English, notes and local tips, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/zh-phrasebook` with
  `LICENSE` and `ATTRIBUTION.md`); many phrases come from `zh-travel`. **Reviewed by agents acting as native-speaker
  teachers, not yet by a person**.
- **Spanish phrasebook** (`es-phrasebook`, type `phrasebook`; bundled): useful Spanish phrases for travellers in 14 situations with
  translations into English and German, notes and local tips, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/es-phrasebook` with
  `LICENSE` and `ATTRIBUTION.md`); many phrases come from `es-travel`. **Reviewed by agents acting as native-speaker
  teachers, not yet by a person**.
- **German phrasebook** (`de-phrasebook`, type `phrasebook`; bundled): useful German phrases for travellers in 14 situations with
  translations into English and Croatian, notes and local tips, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/de-phrasebook` with
  `LICENSE` and `ATTRIBUTION.md`); many phrases come from `de-travel`. **Reviewed by agents acting as native-speaker
  teachers, not yet by a person**.
- **Korean phrasebook** (`ko-phrasebook`, type `phrasebook`; bundled): useful Korean phrases for travellers in 14 situations with
  translations into English and German, notes and local tips, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/ko-phrasebook` with
  `LICENSE` and `ATTRIBUTION.md`); many phrases come from `ko-travel`. **Reviewed by agents acting as native-speaker
  teachers, not yet by a person**.
- **European Portuguese phrasebook** (`pt-phrasebook`, type `phrasebook`; bundled): useful European Portuguese phrases for travellers in 14 situations with
  translations into English and German, notes and local tips, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/pt-phrasebook` with
  `LICENSE` and `ATTRIBUTION.md`); many phrases come from `pt-travel`. **Reviewed by agents acting as native-speaker
  teachers, not yet by a person**.
- **Russian phrasebook** (`ru-phrasebook`, type `phrasebook`; bundled): useful Russian phrases for travellers in 14 situations with
  translations into English and German, notes and local tips, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/ru-phrasebook` with
  `LICENSE` and `ATTRIBUTION.md`); many phrases come from `ru-travel`. **Reviewed by agents acting as native-speaker
  teachers, not yet by a person**.
- **Lithuanian phrasebook** (`lt-phrasebook`, type `phrasebook`; bundled): useful Lithuanian phrases for travellers in 14 situations with
  translations into English, notes and local tips, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/lt-phrasebook` with
  `LICENSE` and `ATTRIBUTION.md`); many phrases come from `lt-travel`. **Reviewed by agents acting as native-speaker
  teachers, not yet by a person**.
- **Malay phrasebook** (`ms-phrasebook`, type `phrasebook`; bundled): useful Malay phrases for travellers in 14 situations with
  translations into English, notes and local tips, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/ms-phrasebook` with
  `LICENSE` and `ATTRIBUTION.md`); many phrases come from `ms-travel`. **Reviewed by agents acting as native-speaker
  teachers, not yet by a person**.
- **French phrasebook** (`fr-phrasebook`, type `phrasebook`; bundled): useful French phrases for travellers in 14 situations with
  translations into English and German, notes and local tips, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/fr-phrasebook` with
  `LICENSE` and `ATTRIBUTION.md`); many phrases come from `fr-travel`. **Reviewed by agents acting as native-speaker
  teachers, not yet by a person**.
- **Italian phrasebook** (`it-phrasebook`, type `phrasebook`; bundled): useful Italian phrases for travellers in 14 situations with
  translations into English and German, notes and local tips, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/it-phrasebook` with
  `LICENSE` and `ATTRIBUTION.md`); many phrases come from `it-travel`. **Reviewed by agents acting as native-speaker
  teachers, not yet by a person**.
- **English phrasebook** (`en-phrasebook`, type `phrasebook`; bundled): useful English phrases for travellers in 14 situations with
  translations into German and Croatian, notes and local tips, **written for qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/en-phrasebook` with
  `LICENSE` and `ATTRIBUTION.md`); many phrases come from `en-travel`. **Reviewed by agents acting as native-speaker
  teachers, not yet by a person**.
- **Russian course (≈ A1–B1)** (`ru-course`, type `course`; bundled, #725): the course skeleton (a start section on
  reading Cyrillic, stress, reading rules, hard and soft consonants and first phrases; sections ≈ A1–B1, units,
  themes, the placement of the `ru-grammar` lessons, checkpoints), the start section's notes and checks and the
  reading texts of ≈ A1–A2 with their stress marks and their English and German translations, **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/ru-course` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`).
  The selection and order are qinqin's own, not taken from a textbook, a ТРКИ (TORFL) syllabus or a published list.
  The pack contains **no level-list words** for its units: each server fills them from its installed `ru-levels`
  (OpenRussian levels, CC BY-SA 4.0, above), the Russian topic labels and `ru-frequency`. Its `skip` list names a
  few dozen common words, written forms only, that the fill leaves out of ≈ B1 (a frequency band leaning to war,
  politics and literary words; R5b's follow-up); that is the project's choice, not a copy of the list. The grammar
  points name `ru-grammar` and, for a German interface, `ru-grammar-de`. The content was **reviewed by agents acting
  as native-speaker teachers of Russian, and its German by agents acting as native German editors, not yet by a
  person** (`REVIEW.md`); errors are possible.
- **German course (≈ A1–B2)** (`de-course`, type `course`; bundled): the course skeleton for Croatian and English speakers (a start
  section on German sounds, spelling, regional words, greetings, numbers and the clock; sections ≈ A1–B2, units,
  themes, the placement of every `de-grammar-hr` lesson, shown from `de-grammar-en` for English explanations,
  checkpoints), the start section's notes and checks (in Croatian, and in English written for English speakers) and the
  reading texts of ≈ A1–A2 with their English and Croatian translations, **written for qinqin by the project and
  released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/de-course` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). The selection and order are qinqin's
  own, not taken from a textbook, a Goethe or ÖSD syllabus or a published list. The pack contains **no level-list
  words**: each server fills the units from its installed `de-levels` (estimated levels, CC BY-SA 4.0, see "German for
  Croatian speakers"), the German topic labels and `de-frequency`. The content was **reviewed by agents acting as
  Croatian-speaking teachers of German, native German teachers and a Croatian copy editor, not yet by a person**
  (`REVIEW.md`); errors are possible.
- **European Portuguese course (≈ A1–B1)** (`pt-course`, type `course`; bundled, #749): the course skeleton (a start
  section "Sounds and spelling" that opens the `pt-grammar` pronunciation lessons, with first phrases and numbers;
  sections ≈ A1–B1, units, themes, the placement of the `pt-grammar` lessons, checkpoints), the start section's notes
  and checks and the reading texts of ≈ A1–B1 with their English and German translations, **written for qinqin by
  the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/pt-course` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`).
  The selection and order are qinqin's own, not taken from a textbook, a CAPLE syllabus or a published list. The pack
  contains **no level-list words** for its units: each server fills them from its installed `pt-levels` (estimated
  levels, CC BY-SA 4.0, below), the Portuguese topic labels and `pt-frequency`. Its `skip` list names the written
  forms of about 100 words the fill leaves out (inflected and contracted forms, false lemmas, names, Brazilian-only, vulgar and
  genre words of a band that is partly the next most frequent subtitle words); that is the project's choice, not a
  copy of the list. The grammar points name `pt-grammar` and, for a German interface, `pt-grammar-de`. The content
  was **reviewed by agents acting as native-speaker teachers of European Portuguese, and its German by agents acting
  as native German editors, not yet by a person** (`REVIEW.md`); errors are possible.
- **Spanish course (Spain, ≈ A1–B1)** (`es-course`, type `course`; bundled, #207): the course skeleton (a start section
  "Sounds and spelling" that opens the `es-grammar` pronunciation lessons, with first phrases and numbers; sections
  ≈ A1–B1, units, themes, the placement of the `es-grammar` lessons, checkpoints), the start section's notes and checks
  and the reading texts of ≈ A1–B1 with their English and German translations, **written for qinqin by the project and
  released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/es-course` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). The selection and order are qinqin's own,
  not taken from a textbook, the Instituto Cervantes *Plan curricular* or a published list. The pack contains **no
  level-list words** for its units: each server fills them from its installed `es-levels` (estimated levels, CC BY-SA
  4.0, "Spanish (#207)" below), the Spanish topic labels and `es-frequency`. Its `skip` list names the written forms
  of 128 words the fill leaves out (forms of *un*; vulgar, fantasy, war and crime genre words, Latin American words and
  religions of a band that is partly the next most frequent subtitle words); that is the project's choice, not a
  copy of the list. The grammar points name `es-grammar` and, for a German interface, `es-grammar-de`. An AI model
  wrote it; it was **reviewed by two agents acting as native-speaker teachers of the Spanish of Spain and an
  adjudicator, and it is not yet reviewed by a person** (`REVIEW.md`); errors are possible.
- **Malay course (≈ A1–B1)** (`ms-course`, type `course`; bundled, #210): the course skeleton (a start section
  "Sounds and spelling" that opens the `ms-grammar` sounds lessons, with greetings, saying you and numbers to 20;
  sections ≈ A1–B1, units, themes, the placement of the `ms-grammar` lessons, checkpoints), the start section's notes
  and checks and the reading texts of ≈ A1–B1 with their English translations, **written for qinqin by the project
  and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin;
  `plugins/data/ms-course` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`). It teaches the Malay of Malaysia, not
  Indonesian. The pack contains **no level-list words** for its units: each server fills them from its installed
  `ms-levels` (estimated levels, CC BY-SA 4.0), the Malay topic labels and `ms-frequency`. Its `skip` list names 98
  words the fill leaves out (film words, alcohol, gambling and pork, insults, bare clitics, spelling variants,
  Indonesian forms); that is the project's choice, not a copy of the list. The content was **reviewed by agents
  acting as native-speaker teachers of Malaysian Malay, not yet by a person** (`REVIEW.md`); errors are possible.
- **Lithuanian course (≈ A1–B1)** (`lt-course`, type `course`; bundled, #206): the course skeleton (a start section
  "Sounds and spelling" that opens the `lt-grammar` letters and stress lessons, with greetings, please and thank you
  and numbers; sections ≈ A1–B1, units, themes, the placement of the `lt-grammar` lessons, checkpoints), the start
  section's notes and checks and the reading texts of ≈ A1–B1 with their English translations, **written for qinqin
  by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/lt-course` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`).
  The selection and order are qinqin's own, not taken from a textbook or a published list. The pack contains **no
  level-list words** for its units: each server fills them from its installed `lt-levels` (estimated levels, CC BY-SA
  4.0, "Lithuanian (#206)" below), the Lithuanian topic labels and `lt-frequency`. Its `skip` list names 8 words the
  fill leaves out (slang and loan words, a wrong spelling, a word with a misleading dictionary entry); that is the
  project's choice, not a copy of the list. An AI model wrote it; it was **reviewed by agents acting as native-speaker
  teachers of Lithuanian in four rounds, not yet by a person** (`REVIEW.md`); errors are possible.
- **English course (≈ A1–B1)** (`en-course`, type `course`; bundled): the course skeleton (a start section "Sounds and
  spelling" that opens the sounds lessons of `en-grammar-de`, then ≈ A1–B1 units with themes and the grammar lessons),
  the start section's notes and checks in English, German and Croatian and the reading texts of ≈ A1–B1 with their
  German and Croatian translations, **written for qinqin by the project and released under CC BY-SA 4.0** (credit:
  "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/en-course` with `LICENSE`,
  `ATTRIBUTION.md` and `REVIEW.md`). The selection and order are qinqin's own, not taken from a textbook or a
  published list. The pack contains **no level-list words**: each server fills the units from its installed
  `en-levels` (estimated levels, CC BY-SA 4.0), the English topic labels and `en-frequency`. An AI model wrote it; it
  was **reviewed by agents acting as teachers of British English to German- and Croatian-speaking adults, not yet by
  a person** (`REVIEW.md`); errors are possible.
- **Korean course (Hangul to intermediate)** (`ko-course`, type `course`; bundled, #209, K16): the course skeleton (a
  start section "Before the words" whose script lessons open the Hangul trainer: the basic vowels and consonants, the
  aspirated and tense consonants, the compound vowels, syllable blocks, final consonants, the main sound changes and
  first phrases in 해요체; the beginner and intermediate sections, units, themes, the placement of the `ko-grammar`
  lessons, checkpoints), the start section's notes and checks and a reading text in every unit with its English and
  German translations, **written for qinqin by the project and released under CC BY-SA 4.0** (credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/ko-course` with `LICENSE`,
  `ATTRIBUTION.md` and `REVIEW.md`). Korean is written in Hangul only, with no romanization. The pack contains **no
  level-list words** for its units: each server fills them from its installed `ko-levels` (the Basic Korean
  Dictionary's learner levels, CC BY-SA 2.0 KR, "Korean" below; not TOPIK levels), the Korean topic labels and
  `ko-frequency`; it has no `skip` list. The grammar points name `ko-grammar` and, for a German, Croatian, Japanese,
  Chinese, Spanish or Russian interface, `ko-grammar-de`, `ko-grammar-hr`, `ko-grammar-ja`, `ko-grammar-zh`, `ko-grammar-es` or `ko-grammar-ru`. An AI model wrote it; it was **reviewed by agents acting as native-speaker teachers, not yet by a
  person** (`REVIEW.md`); errors are possible.
- **Italian course (standard Italian, ≈ A1–B1)** (`it-course`, type `course`; bundled): the course skeleton (a start
  section "Sounds and spelling" that opens the `it-grammar` pronunciation lessons, with first phrases and numbers;
  sections ≈ A1–B1, units, themes, the placement of the `it-grammar` lessons, checkpoints), the start section's notes
  and checks and the reading texts of ≈ A1–B1 with their English and German translations, **written for qinqin by the
  project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0",
  https://github.com/Elaktrato/qinqin; `plugins/data/it-course` with `LICENSE`, `ATTRIBUTION.md` and `REVIEW.md`).
  The selection and order are qinqin's own, not taken from a textbook, CILS, CELI or PLIDA material or a published
  list. The pack contains **no level-list words** for its units: each server fills them from its installed
  `it-levels` (estimated levels, CC BY-SA 4.0, "Italian" below), the Italian topic labels and `it-frequency`. Its
  `skip` list names the written forms of 27 words the fill leaves out (offensive words, names and subtitle noise of a
  band that is partly the next most frequent subtitle words, verb-and-pronoun forms, and forms whose dictionary entry
  is another word, such as *roma* "a type of rice"); that is the project's choice, not a copy of the list. The grammar
  points name `it-grammar` and, for a German interface, `it-grammar-de`. An AI model wrote it; it was **reviewed by
  two agents acting as native-speaker teachers of Italian and an adjudicator, and it is not yet reviewed by a person**
  (`REVIEW.md`); errors are possible.
- **French course (the French of France, ≈ A1–B1)** (`fr-course`, type `course`; bundled): the course skeleton (a
  start section "Sounds and spelling" that opens the ten `fr-grammar` pronunciation lessons, with first phrases and
  numbers; sections ≈ A1–B1, units, themes, the placement of the `fr-grammar` lessons, checkpoints), the start
  section's notes and checks and a reading text set in France in each unit of ≈ A1–B1 with English and German
  translations, **written for qinqin by the project and released under CC BY-SA 4.0** (credit: "qinqin
  contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin; `plugins/data/fr-course` with `LICENSE`,
  `ATTRIBUTION.md` and `REVIEW.md`). The selection and order are qinqin's own, not taken from a textbook, DELF or DALF
  material or a published list. The pack contains **no level-list words** for its units: each server fills them from
  its installed `fr-levels` (estimated levels, CC BY-SA 4.0, "French" below), the French topic labels and
  `fr-frequency`. Its `skip` list names the written forms of 12 words the fill leaves out (vulgar and offensive
  words, English subtitle noise of ≈ B1 and forms whose entry is another word, such as *sommer* from *nous sommes*);
  that is the project's choice, not a copy of the list. The grammar points name `fr-grammar` and, for a German
  interface, `fr-grammar-de`. An AI model wrote it; it was **reviewed by agents acting as native-speaker teachers of
  French, and it is not yet reviewed by a person** (`REVIEW.md`); errors are possible.

## Writing-system trainer data (kana, Hangul, Cyrillic)

The writing-system trainer (#204, kana study #63) ships three small data files in the web build,
`apps/web/src/lib/features/scripts/data/kana.json`, `hangul.json` and `cyrillic.json`, with their own
`ATTRIBUTION.md` next to them. They are written by the qinqin project and released under **CC BY-SA 4.0** like the
project's other written content (`LICENSING.md`; issue #204 asked for CC0, the owner decided on 2026-11-26 that
there is no exception). Nothing in them is copied from another
source: the charts are tables of facts about writing systems (modified Hepburn, Revised Romanization, a plain
Cyrillic transliteration), the example words are common words with an English gloss, and the keyboard keys are
layout facts (Korean 2-set, Russian ЙЦУКЕН and the phonetic ЯВЕРТЫ layout). The Sources page lists them under the
feature (`FeatureDef.sources`). The Russian part (#711: stressed words with English and German glosses, hard and
soft syllables, reading rules, italic-form notes) is likewise the project's own text, reviewed by agents acting as
native Russian teachers, not yet by a person (`scripts/data/REVIEW.md`). The Korean part (Korean plan K10: the eleven double final
consonants, about 60 words with English and German glosses and Revised Romanization, the standard pronunciations in
Hangul brackets and the five sound-change rules) is the project's own text too, not yet reviewed by a person
(`scripts/data/REVIEW.md`). `hangul-strokes.json`, the stroke order and shape of the Hangul jamo for the Write mode,
was drawn for qinqin (centre lines in a unit square, following the stroke order taught in Korean primary school and
textbooks: top to bottom, left to right) and is CC BY-SA 4.0 too; no stroke data was copied. The italic and handwritten letters are drawn
with the Cyrillic font packs of #713 (PT Serif Italic, Marck Script; see "Cyrillic faces").

Licence checks done at the time of writing (2026-11-26), for sources that were looked at and **not bundled**:

- **KanjiVG** (kana stroke order): CC BY-SA **3.0** (project README and `COPYING`). The owner accepted
  it on 2026-11-26, before CC BY-SA 3.0 was accepted in general (2026-12-20, `LICENSING.md`): the `kanjivg-strokes` pack (see "Stroke-order data")
  gives the kana trainer its write mode, and `kanjivg-components` stays.
- **Lingua Libre / Wikimedia Commons** (sound recordings): the licence is per file (often CC BY-SA 4.0, some
  CC BY-SA 3.0 or CC0). Nothing was downloaded; each file would have to be checked at download time. The trainer
  speaks with the device voice meanwhile.

## Lemmatizer rules

- **Japanese lemmatizer rules** (`ja-lemma`, type `lemma-rules`; bundled): the
  rule table that turns inflected Japanese (食べました, 勉強しています,
  しちゃった) into dictionary forms for the Reader and lookups, **written for
  qinqin by the project and released under CC BY-SA 4.0**
  (credit: "qinqin contributors, CC BY-SA 4.0"; `plugins/data/ja-lemma`, with `LICENSE` and `ATTRIBUTION.md`; issues #165,
  #177, #176). The same table is built into the server
  (`server/internal/lemma/tables/ja.json`) and is the contract fixture
  `docs/contracts/lemma/ja.rules.json`; the pack serves it to clients as the
  data package `lemma-rules.ja-lemma`. Installed lemma-rules packs are credited
  on the Sources page (`GET /api/lemma-packs`).
- **German lemmatizer rules** (`de-lemma`, type `lemma-rules`; bundled): suffix rules that lead regular German forms
  (Kindern, machte, sammelst, kleinsten) back to the dictionary form for lookups and the API's segmentation, **written
  for qinqin by the project and released under CC BY-SA 4.0** (credit: "qinqin contributors, CC BY-SA 4.0";
  `plugins/data/de-lemma`, with `LICENSE` and `ATTRIBUTION.md`). Not built into the server. Irregular forms are entries
  of the German dictionaries instead (see "German for Croatian speakers").

## Starter sets (Starter mode, #214)

`server/internal/starter/sets/starter-zh.json`, `starter-ja.json`, `starter-ru.json`, `starter-pt.json`, `starter-ms.json`, `starter-es.json`, `starter-ko.json`, `starter-lt.json`, `starter-de.json`, `starter-en.json`, `starter-it.json` and `starter-fr.json`
(embedded in the server) are short word lists for Starter mode: a written form, an optional
reading, a one-word English gloss and the picture each word should have in an
images pack. The Russian list (#724) also names each word's `ru-words` entry by its key and carries a German
gloss beside the English one; its 150 words come from the A1–A2 words of `ru-levels`, and the card shows the meaning
of the installed meaning pack (`openrussian-en` or `openrussian-de`), not the list's gloss. The European Portuguese list
(#748) names each word's `pt-words` entry by its key the same way, with an English and a German gloss; its 151 words
are pt-PT words of `pt-levels` (A1–A2 but one), never a Brazilian word, and the card shows the meaning of
`enwiktionary-pt-en` or `dewiktionary-pt-de` and the article the noun's `pt-words` grammar gives. The Malay list (#210) names each word's `enwiktionary-ms-en`
entry by its key (the word itself), with an English gloss only (no Malay pack has German meanings); its 158 words are
everyday Malaysian words, with local ones (masjid, kelapa, nanas, tembikai, orang utan), and
the card shows the meaning of `enwiktionary-ms-en` (four words, matahari, sup, tiket and sofa, of `ms-en-ai`). The Spanish list (#207)
names each word's `es-words` entry by its key the same way as the Portuguese one, with an English and a German gloss; its 151 words are words
of the Spanish of Spain (coche, zumo, móvil, ordenador, patata), never one `es-words` labels Latin American, and it
reuses the pictures of the Portuguese list (hand-made map rows keyed by the `es-words` key); the card shows the meaning of
`enwiktionary-es-en` or `dewiktionary-es-de` and the article the noun's `es-words` grammar gives (el agua for a feminine
noun with a stressed initial a). The Korean list (#209) names each word's `ko-words` entry by its
key (`krdict:<id>`, so 사과 is the apple, not the apology), with an English and a German gloss; its 153 words are
beginner words of the Basic Korean Dictionary but one intermediate word (포크), and the card shows the meaning of `krdict-en`
and the word's standard pronunciation (`pron`) where it differs from the spelling. The Lithuanian list (#206)
names each word's `lt-words` entry by its key (`katė|noun`; six words that Wiktionary lacks, such as `tėtis|noun` and
`suknelė|noun`, name their `lt-words-ai` entry), writes the entry's accented reading (none for the nine words the
dictionary has no accent marks for), and carries an English and a German gloss; its 148 words come from the Russian
list's pictures, with the metro, the tram, the exercise book, pink, the handbag and the husband left out (not everyday in
Lithuania or without an everyday word in the dictionary; the husband because vyras is already the man) and the tree, the moon, the sea and to eat added. The card
shows the meaning of `enwiktionary-lt-en` or `lt-en-ai`, `dewiktionary-lt-de` or `lt-de-ai`; berniukas (boy) has no
English meaning yet and nulis, sūris, dviratis and lietus no German one. The German list names each word by its written
form, which is the key of every German dictionary (`Katze`, `essen`; the noun Essen and the verb essen stay apart), with
an English and a Croatian review gloss (`glossHr`), because German is learnt here with English meanings
(`enwiktionary-de-en`) or Croatian ones (`dewiktionary-hr`, `de-hr-ai`); its 161 words reuse the other lists' pictures
for the same meanings, and every word has a meaning in both languages. A noun's card shows the first article of its
dictionary's article line (der Hund; der/das Tee gives der). The English list teaches British English (trousers,
biscuit, autumn, mobile phone, railway station, fridge; never a word `en-words` marks `US`): it names each word's
`en-words` entry by its key (`cat|noun`), writes the form the key gives and no reading (its front shows the word as
written, never IPA), and carries an English review gloss with a German (`glossDe`) and a Croatian (`glossHr`) one,
because English is learnt here with German meanings (`dewiktionary-en-de`) or Croatian ones (`enwiktionary-en-hr`,
`en-hr-ai`), or English definitions (`enwiktionary-en-en`); its 163 words come from the German list's meanings and
pictures, with the cup and the lorry added. The Italian list teaches standard Italian (never a word `it-words` marks
`regional` or `old`): it names each word's `it-words` entry by its key (`gatto|noun`, `riso|noun|2` for the rice),
writes no reading (its front shows the noun with its article by its first sound, il gatto, lo zaino, l'acqua, never
IPA) and carries an English and a German review gloss; its 150 words come from the Spanish list's pictures. The French list teaches the French of France (never a word
`fr-words` marks `regional` or `old`): it names each word's `fr-words` entry by its key (`chat|noun`), writes no
reading (its front shows the noun with its definite article, and after an elided one its gender: le chat, la maison,
l'eau (f.), l'arbre (m.); never IPA) and carries an English and a German review gloss; its 150 words come from the
Italian list's concepts and pictures. The
**project wrote them**: the choice and order of words, the
glosses and the picture pairing. They copy no third-party text; the dictionary
entries and the pictures they point at stay under their own licences (see
"Pictures"), and each file's `license` is **CC BY-SA 4.0** (credit "qinqin contributors, CC BY-SA 4.0";
the owner decided on 2026-11-26 against a CC0 exception, `LICENSING.md`). They hold 146 (Chinese), 145 (Japanese), 150 (Russian, #724), 151 (European Portuguese, #748), 158 (Malay, #210), 151 (Spanish, #207), 153 (Korean, #209), 148 (Lithuanian, #206), 161 (German), 163 (English), 150 (Italian) and 150 (French) words (#275; the owner's
target was about 150), each with the picture the server serves for it. They were
**reviewed by agents acting as native-speaker teachers, not yet by a person**: two
teacher agents per language and an adjudicator (for Malay and Lithuanian one teacher agent) read every word, its dictionary entry
and its picture (for Russian also the stress and both glosses, for Portuguese the article, IPA and both glosses, for Malay a teacher agent of Malaysian Malay, for Korean the homograph each key names and both glosses, and two German
reviewer agents the German glosses; for Lithuanian one teacher agent of Standard Lithuanian read words, accents,
pictures and both glosses in two rounds; for Korean the first two rounds were played by the agent that built the set and
the third by two independent agents, a Korean and a German teacher, without an adjudicator; for German two teacher
agents, one for English-speaking and one for Croatian-speaking learners, and an adjudicator; for English two teacher agents
of British English, one for German-speaking and one for Croatian-speaking learners, and the builder as adjudicator; for
Italian one agent acting as two teachers of Italian, for English-speaking and for German-speaking learners; for French
likewise, the agent that built the set acting as two teachers of French in two passes, then two reviews by fresh agents in
the same role) (notes: `server/internal/starter/sets/REVIEW.md`); `humanReviewed` stays
`false` until the owner has read them, and each file's `attribution` says so. The Spanish list was chosen by one agent
acting as a native-speaker teacher of the Spanish of Spain, then reviewed the same way (two teacher agents, one of them
German-speaking, and an adjudicator); its `attribution` says so.
Licence confirmed by the owner on 2026-11-26.

## Counters and measure words (Practice, #179)

`server/internal/counters/table/counters-ja.json` (embedded in the server) is the Japanese counters table of the
counter drills: 32 counters, what each counts, the numbers asked, the readings of number + counter with their sound
changes (the rule in `docs/contracts/counters/`, the irregular readings in the table) and 161 example nouns.
`measures-zh.json` corrects the Chinese measure words the measure-word drill reads from the installed CC-CEDICT's
`CL:` notes (nouns left out, lists reordered or extended, question glosses). The **project wrote both** (CC BY-SA 4.0,
credit "qinqin contributors, CC BY-SA 4.0"; JMdict lists no counter per noun, so nothing is taken from it, and no
commercial list was copied). The Chinese measure words are CC-CEDICT's (CC BY-SA 4.0), derived when a drill asks and
never bundled separately. Both files were **reviewed by agents acting as teachers, not yet by a person** (two Japanese
teachers and an adjudicator for the table and its readings, two Chinese teachers for a sample of 161 derived nouns;
notes: `server/internal/counters/table/REVIEW.md`); `humanReviewed` stays `false`. Credited on the Sources page under
Practice.

## Look-alike character sets (Practice, #228)

`apps/web/src/lib/features/practice/lookAlikes/data/look-alikes-zh.json` and `look-alikes-ja.json` (bundled in the web
app, loaded when the drill needs them) are the sets of the look-alike drill: 53 Chinese sets (simplified, traditional
and both) and 56 Japanese sets (kana, kana/kanji and kanji), each character with its readings, a short meaning, an
example word, and per set a note and the strokes that make the difference. The **project wrote them** (CC BY-SA 4.0,
credit "qinqin contributors, CC BY-SA 4.0"); no third-party list was copied, and nothing is derived from the KanjiVG
component index (CC BY-SA 3.0), Unihan or a dictionary. The bopomofo is the server's own conversion of the pinyin; the
stroke counts and marks were checked against the Hanzi Writer stroke data (Arphic Public License; read in a test, not
copied). The answer draws the highlights on the installed strokes packs at run time. **Reviewed by agents acting as
teachers, not yet by a person** (two Chinese and two Japanese teachers and an adjudicator; notes:
`lookAlikes/data/REVIEW.md`); `humanReviewed` stays `false`. Credited on the Sources page under Practice.

## Practice: the Russian grammar drills (#722)

`apps/web/src/lib/features/practice/grammarData/ru.json` (bundled in the web app, loaded when a drill needs it) is the
data of the Russian grammar drills: 100 aspect pairs of the aspect-pair drill (the list of the "100 common aspect pairs"
deck of `ru-decks`, #726, as its teacher review left it) and the verbs kept out of its wrong choices, one sentence frame
per case of the case-ending drill (Э́то для ___.), the other form of the preposition before the gap (о → об, с → со) and
the words and cases the gender and case drills leave out (numerals and other words the dictionary tags as nouns, and
sentences that would be odd for a noun). The **project chose and wrote it** (CC BY-SA 4.0, credit "qinqin contributors, CC
BY 4.0"); it holds no meaning, stress, gender or table of any dictionary: the drills read those at run time from the
installed `ru-words` and meaning packs (OpenRussian, CC BY-SA 4.0), which keep their own licence. **Reviewed by agents
acting as native Russian teachers, not yet by a person** (two teachers and an adjudicator; notes:
`grammarData/REVIEW.md`); `humanReviewed` stays `false`. Credited on the Sources page under Practice.

## Practice: the Portuguese grammar drills (#746)

`apps/web/src/lib/features/practice/grammarData/pt.json` (bundled in the web app, loaded when a drill needs it) is the
data of the European Portuguese grammar drills: the definite articles of the gender and plural drills (o, os; a, as),
the tenses and person cues of the verb drill (eu ___, tu ___ …) and the words the drills leave out (plural-only nouns,
dictionary entries with a wrong or Brazilian article, verbs said of no person or only with a pronoun). The **project
chose and wrote it** (CC BY-SA 4.0, credit "qinqin contributors, CC BY-SA 4.0"); it holds no meaning, gender, plural or table
of any dictionary: the drills read those at run time from the installed `pt-words` and meaning packs (Wiktionary via
kaikki.org, CC BY-SA 4.0), which keep their own licence. **Reviewed by agents acting as native European Portuguese
teachers, not yet by a person** (two teachers and an adjudicator; notes: `grammarData/REVIEW-pt.md`); `humanReviewed`
stays `false`. Credited on the Sources page under Practice.

## Practice: the Spanish grammar drills (#207)

`apps/web/src/lib/features/practice/grammarData/es.json` (bundled in the web app, loaded when a drill needs it) is the
data of the Spanish grammar drills (the Spanish of Spain): the definite articles of the gender and plural drills (el,
los; la, las), the tenses and person cues of the verb drill (yo ___, tú ___ … vosotros ___) and the words the drills
leave out (plural forms and nominalised infinitives the dictionary lists as nouns, letters, numerals, function words,
feminine nouns that take el, loanword plurals, verbs said of no person, verbs like gustar and verbs used only with a
pronoun). The **project chose and wrote it** (CC BY-SA 4.0, credit "qinqin contributors, CC BY-SA 4.0"); it holds no meaning,
gender, plural or table of any dictionary: the drills read those at run time from the installed `es-words` and meaning
packs (Wiktionary via kaikki.org, CC BY-SA 4.0), which keep their own licence. **Awaiting review by agents acting as
native teachers of the Spanish of Spain, and not yet reviewed by a person** (notes: `grammarData/REVIEW-es.md`);
`humanReviewed` stays `false`. Credited on the Sources page under Practice.


## Practice: the French grammar drills

`apps/web/src/lib/features/practice/grammarData/fr.json` (bundled in the web app, loaded when a drill needs it) is the
data of the French grammar drills (the French of France): the tenses and person cues of the verb drill (je ___, tu ___
… ils/elles ___) and the words the drills leave out (person nouns used for both sexes, nouns used only in the plural,
plurals that would mislead, verbs used almost only with se); `frenchArticles.ts` and `plurals/frenchPlurals.ts` beside
it hold the articles, the list of words with an aspirated h and the plural rules. The **project chose and wrote them**
(CC BY-SA 4.0, credit "qinqin contributors, CC BY-SA 4.0"); they hold no meaning, gender, plural or table of any
dictionary: the drills read those at run time from the installed `fr-words` and meaning packs (Wiktionary via
kaikki.org, CC BY-SA 4.0), which keep their own licence. **Reviewed by agents acting as native teachers of French, not
yet by a person** (notes: `grammarData/REVIEW-fr.md`); `humanReviewed` stays `false`. Credited on the Sources page
under Practice.

## Practice: the Italian grammar drills

`apps/web/src/lib/features/practice/grammarData/it.json` (bundled in the web app, loaded when a drill needs it) is the
data of the Italian grammar drills (standard Italian): the tenses and person cues of the verb drill (io ___, tu ___ …
loro ___) and the words the drills leave out; `italianArticles.ts` beside it holds the articles of the gender and plural
drills, which follow the noun's first sound (il, lo, l'; i, gli; la, l', le; in the gender drill un, un' where
both would be l'). The **project chose and wrote them** (CC
BY-SA 4.0, credit "qinqin contributors, CC BY-SA 4.0"); they hold no meaning, gender, plural or table of any dictionary:
the drills read those at run time from the installed `it-words` and meaning packs (Wiktionary via kaikki.org, CC BY-SA
4.0), which keep their own licence. **Reviewed by agents acting as native teachers of Italian, not yet by a person**
(notes: `grammarData/REVIEW-it.md`); `humanReviewed` stays `false`. Credited on the Sources page under Practice.

## Practice: the Malay grammar drills

`apps/web/src/lib/features/practice/grammarData/ms.json` (bundled in the web app, loaded when a drill needs it) is the
data of the two Malay drills: per verb root, short sentences with a gap, the prefixed form that fills it (meN-, di-,
ber-) and three forms that do not, with an English translation; the counting words (penjodoh bilangan) with what each
counts; and everyday nouns with every counting word accepted for them. The **project wrote it** (CC BY-SA 4.0, credit
"qinqin contributors, CC BY-SA 4.0"); it takes nothing from a dictionary: the drills match it against the words of the
learner's cards. **Reviewed by agents acting as teachers of Malaysian Malay, not yet by a person** (notes:
`grammarData/REVIEW-ms.md`); `humanReviewed` stays `false`. Credited on the Sources page under Practice.

## Practice: the Korean drills (#209)

`apps/web/src/lib/features/practice/grammarData/ko.json` (bundled in the web app, loaded when a drill needs it) is the
data of the Korean drills: the particle drill's short sentence frames with the function each blank asks and the nouns
asked in it, the polite-form drill's common verbs and adjectives with their class and their polite present and past,
and the number drill's counters with the system they take (native or Sino-Korean) and the numbers asked. The
**project chose and wrote it** (CC BY-SA 4.0, credit "qinqin contributors, CC BY-SA 4.0"); it copies no dictionary or
textbook: the frames, word lists and forms are written from the rules of Korean grammar. **Reviewed by agents acting as native-speaker teachers, not yet by a person** (two rounds by the authoring agent acting as a Seoul teacher, then an independent teacher agent and an independent code review) (notes: `grammarData/REVIEW-ko.md`); `humanReviewed` stays `false`. Credited on the Sources
page under Practice.

## Practice: the German drills

`apps/web/src/lib/features/practice/grammarData/de.json` (bundled in the web app, loaded when a drill needs it) is the
data of the German drills: the case drill's sentence frames and the nouns it leaves out or never asks in the plural,
the adjective-ending drill's frames and phrases, the separable-verb drill's verbs with the parts of their sentences and
their English and Croatian meanings, and the word-order drill's sentences in blocks with English and Croatian
translations. The **project chose and wrote it** (CC BY-SA 4.0, credit "qinqin contributors, CC BY-SA 4.0"); it
copies no dictionary or textbook. The case and plural drills read each noun's article line and table at run time from
the installed dictionary, which keeps its own licence. **Reviewed by agents acting as native German teachers (one
teaching English speakers, one Croatian speakers), not yet by a person** (notes: `grammarData/REVIEW-de.md`);
`humanReviewed` stays `false`. Credited on the Sources page under Practice.

## Practice: the sound pairs

`apps/web/src/lib/features/practice/soundPairs/{ko,de,ru,es,pt,ja}.json` (bundled in the web app, loaded when the
drill needs it) is the data of the sound-pair drill: per study language the contrasts a learner has to hear (Korean
plain, tense and aspirated consonants, German long and short vowels, Russian ы and и, Spanish r and rr, European
Portuguese l and lh, Japanese long vowels and small っ …) with sets of two or three real words that differ only in that
sound. The **project chose and wrote it** (CC BY-SA 4.0, credit "qinqin contributors, CC BY-SA 4.0"); it copies no
dictionary or textbook. **Reviewed by agents acting as native-speaker teachers, not yet by a person** (notes:
`soundPairs/REVIEW.md`); `humanReviewed` stays `false`. The words are played by the app's usual voices (the AI
voice, the server's natural voice, the device voice); nothing is recorded for the drill. Credited on the Sources
page under Practice.

## Practice: the similar words

`apps/web/src/lib/features/practice/similarWords/{zh,ja,de,es,pt,ru,ko,en,lt,ms}.json` (bundled in the web app, loaded
when the drill or an entry page needs it) is the data of the similar-words drill and the entry page's Similar words
section: per study language groups of two to four words with a similar meaning that learners mix up (知道 · 认识,
wissen · kennen, ser · estar …), each word's gloss, a note on when to use which and example sentences with a gap that
one word fills, with their translations (German also explained in Croatian). The **project chose and wrote it** (CC
BY-SA 4.0, credit "qinqin contributors, CC BY-SA 4.0"); it copies no dictionary or textbook. The traditional Chinese
forms were converted with OpenCC (Apache-2.0, a tool used once, nothing of it is shipped). **Reviewed by agents acting
as native-speaker teachers, not yet by a person** (notes: `similarWords/REVIEW.md`); `humanReviewed` stays `false`.
Credited on the Sources page under Practice.

## Topic labels (courses, #220)

`server/internal/topics/labels/zh.json`, `ja.json`, `ru.json`, `de.json`, `pt.json`, `es.json`, `ms.json`, `ko.json`, `lt.json`, `en.json`, `it.json` and `fr.json` (embedded in the server) give words their **topics** (49
themes such as food, family, travel, `docs/contracts/topics/topics.json`), so a course can fill its units by theme.
The **project wrote them**, and they are shared under **CC BY-SA 4.0** (like the rest of the project's content; the Korean
ones under CC BY-SA 2.0 KR, below): they
are adapted in part from OpenMoji's emoji groups and keyed to CC-CEDICT, JMdict, OpenRussian, German Wiktionary and
English Wiktionary words, all CC BY-SA 4.0. Credit: "qinqin contributors, CC BY-SA 4.0", with CC-CEDICT (MDBG and the
CC-CEDICT community), JMdict (EDRDG), OpenRussian (OpenRussian.org and its contributors), German Wiktionary or English
Wiktionary (Wiktionary contributors) and OpenMoji, as each file's `attribution` gives it:

- Words of HSK 1–4 (the bundled `hsk-words` list, used only to choose which words to label; no levels are copied)
  and ≈ N5–N3 (the estimated JLPT word list of #219) were labelled by an agent from their CC-CEDICT or JMdict senses
  and reviewed by two agents acting as native-speaker teachers of the language; a third decided where they disagreed.
  Each label keeps its confidence, review state, reviewers and their notes. **Reviewed by agents, not yet by a person**
  (`humanReviewed: false`).
- Other words with an OpenMoji picture (#216) get the topic of the picture's emoji group and subgroup, through the
  project's table `scripts/topics/openmoji-topics.tsv` (basis `picture`, not teacher-reviewed). The concept → group
  table `scripts/topics/openmoji-groups.tsv` comes from OpenMoji 17.0.0 `openmoji.json` (CC BY-SA 4.0); the labels
  files hold no emoji ids and no dictionary glosses.
- **Russian** (#723, read 2026-12-21): the words of A1–B1 of `ru-levels` (OpenRussian's levels with the reviewed
  placements, #718; used only to choose the words) and the other `ru-levels` words that have an OpenMoji picture, 1,244
  words, each keyed to its `ru-words` entry (`<stressed form>|<part of speech>`, the OpenRussian export at commit
  `50e210c`, CC BY-SA 4.0) and labelled as a whole word (no sense rows: a Russian word's senses come from its meaning
  pack, so a sense number would differ between an English and a German workspace). The agents read OpenRussian's English
  and German meanings (`openrussian-en`, `openrussian-de`); the batches keep only the words and the answers. Russian had
  no picture mapping then (`scripts/images/*/map.tsv` had no `ru` rows), so the words with a picture were found by
  running the picture matcher (`scripts/picture-match.mjs`) on the levelled words with their English meanings and
  CLDR 49's Russian emoji names (`cldr-annotations-full/annotations/ru`, Unicode License v3, pinned in
  `scripts/images/pins.json`, read only for this and by `scripts/picture-expand.mjs`); the matched picture's OpenMoji group was shown to the agents as a
  hint and every one of these words is teacher-reviewed (none has basis `picture`). Reviewers: `ru-labeller`, two
  native-Russian teacher agents and an adjudicator (`scripts/topics/reviewers.json`; `scripts/topics/ru/REVIEW.md`).
  `ru-words`, the meaning packs and `ru-levels` are not in git; `topic-agents.mjs` and `topic-coverage.mjs` read a
  local `russianpacks` build (`--ru <dir>`).
- **German** (2026-12-22): the 5,017 words of ≈ A1–B2 of `de-levels` (used only to choose the words), keyed to the German dictionary packs' headwords (`dewiktionary-hr`, adapted from
  German Wiktionary, CC BY-SA 4.0; `de-hr-ai`) and labelled as whole words (the two packs number their senses
  differently). The agents read the packs' Croatian meanings (for ≈ B2 also the English ones of
  `enwiktionary-de-en`); the batches keep only the words and the answers.
  Reviewers: `de-labeller`, two teacher agents (a Croatian teacher of German, a native German teacher in Croatia) and
  an adjudicator (`scripts/topics/reviewers.json`; `scripts/topics/de/REVIEW.md`).
- **European Portuguese** (#747, read 2026-12-22): the words of ≈ A1–≈ B1 of `pt-levels` (the teachers' placements and
  FrequencyWords' `pt_full.txt` at commit `525f9b5`, CC BY-SA 4.0, #743; used only to choose the words) and the other
  `pt-levels` words that have an OpenMoji picture, 2,659 words, each keyed to the `pt-words` entry its form resolves to
  (`<headword>|<part of speech>`, `|<n>` for a numbered homograph; English Wiktionary via kaikki.org, CC BY-SA 4.0) and
  labelled as a whole word (no sense rows, no reading). The agents read the word and its part of speech only; the
  batches keep only the words and the answers. Portuguese had no picture mapping then, so the words with a picture were found
  as for Russian, from `enwiktionary-pt-en`'s English meanings and CLDR 49's emoji names of `pt` with those of `pt-PT`
  over them (autocarro, not ônibus; `cldr-annotations-full/annotations/pt` and `pt-PT`, Unicode License v3, pinned in
  `scripts/images/pins.json`, read only for this and by `scripts/picture-expand.mjs`); the picture's group is a hint and every word is teacher-reviewed.
  Reviewers: `pt-labeller`, two teacher agents of European Portuguese (Lisbon; Porto and Germany) and an adjudicator
  (`scripts/topics/reviewers.json`; `scripts/topics/pt/REVIEW.md`). `pt-words`, `enwiktionary-pt-en` and `pt-levels`
  are not in git; `topic-agents.mjs` and `topic-coverage.mjs` read a local `portuguesepacks` build (`--pt <dir>`), and
  `topic-agents.mjs rekey pt` moves the batches to the keys of a later build.
- **Spanish** (#207, read 2026-12-23): the 2,662 words of ≈ A1–≈ B1 of `es-levels` (the teachers' placements,
  `server/tools/ptfrequency/es/levels-placements.tsv`, and FrequencyWords' `es_full.txt` at commit `525f9b5`, CC BY-SA
  4.0; used only to choose the words), each keyed to the `es-words` entry its form resolves to (`<headword>|<part of
  speech>`, `|<n>` for a numbered homograph; English Wiktionary via kaikki.org, CC BY-SA 4.0) and labelled as a whole
  word for the Spanish of Spain (no sense rows, no reading, no picture hint). Suggested by `es-labeller`, an agent acting
  as a native-speaker teacher of the Spanish of Spain, then reviewed by two teacher agents and an adjudicator
  (`scripts/topics/reviewers.json`; `scripts/topics/es/REVIEW.md`), not yet by a person. `es-words`, `enwiktionary-es-en` and `es-levels` are not in git;
  `topic-agents.mjs` and `topic-coverage.mjs` read a local build or the release packs (`--es <dir>`).
- **Malay** (#210, read 2026-12-23): the 3,454 words of A1–B1 of the `ms-levels` placements
  (`server/tools/malaypacks/levels-placements.tsv`, from FrequencyWords' `ms_full.txt`, CC BY-SA 4.0; used only to
  choose the words), each keyed by its written form, the key of the Malay dictionaries (`enwiktionary-ms-en`, English
  Wiktionary via kaikki.org, CC BY-SA 4.0; `ms-en-ai`), and labelled as whole words (the two packs number their senses
  differently). The agents read the packs' English meanings; the batches keep only the words and the answers. No
  picture hints. Reviewers: `ms-labeller`, two Malaysian teacher agents and an adjudicator
  (`scripts/topics/reviewers.json`; `scripts/topics/ms/REVIEW.md`).
- **Lithuanian** (#206, read 2026-12-23): the 2,918 words of A1–B1 of the `lt-levels` placements
  (`server/tools/lithuanianpacks/levels-placements.tsv`, from FrequencyWords' Lithuanian list, CC BY-SA 4.0; used only
  to choose the words), each keyed by its `lt-words` entry key (`<word>|<part of speech>`, `|2` for a homograph; English
  Wiktionary via kaikki.org, CC BY-SA 4.0), and labelled as whole words. The agents read the English meanings of
  `enwiktionary-lt-en` (or `lt-en-ai`, marked AI); the batches keep only the words and the answers. No picture hints.
  Reviewers: `lt-labeller`, two Lithuanian teacher agents and an adjudicator (`scripts/topics/reviewers.json`;
  `scripts/topics/lt/REVIEW.md`).
- **English** (read 2026-12-25): the 3,514 words of A1–B1 of the `en-levels` placements
  (`server/tools/englishpacks/levels-placements.tsv`, from FrequencyWords' English list, CC BY-SA 4.0; used only to
  choose the words), each keyed by the `en-words` entry its form resolves to (`<word>|<part of speech>`; English
  Wiktionary via kaikki.org, CC BY-SA 4.0), and labelled as whole words for a course of British English. The agents
  read the English definitions of `enwiktionary-en-en`; the batches keep only the words and the answers. No picture
  hints. Reviewers: `en-labeller`, two British teacher agents and an adjudicator (`scripts/topics/reviewers.json`;
  `scripts/topics/en/REVIEW.md`).
- **Italian** (read 2026-12-25): the 2,662 words of ≈ A1–≈ B1 of `it-levels` (the `it-levels` placements,
  `server/tools/ptfrequency/it/levels-placements.tsv`, and FrequencyWords' Italian list, CC BY-SA 4.0; used only to
  choose the words), each keyed by the `it-words` entry the level row resolves to (its own key, else the first entry of its form; `<word>|<part of speech>`; English
  Wiktionary via kaikki.org, CC BY-SA 4.0), and labelled as whole words for a course of standard Italian. The agents
  read the word and its part of speech; the batches keep only the words and the answers. No picture hints. Reviewers:
  `it-labeller`, two Italian teacher agents and an adjudicator (`scripts/topics/reviewers.json`;
  `scripts/topics/it/REVIEW.md`).
- **French** (read 2026-12-26): the 2,847 words of ≈ A1–≈ B1 of `fr-levels` (595, 952 and 1,300; the `fr-levels`
  placements, `server/tools/ptfrequency/fr/levels-placements.tsv`, and FrequencyWords' French list, CC BY-SA 4.0; used
  only to choose the words), each keyed by the `fr-words` entry its form resolves to (`<word>|<part of speech>`, the
  row's own key where it names one; English Wiktionary via kaikki.org, CC BY-SA 4.0), and labelled as whole words for
  a course of the standard French of France. The agents read the word and its part of speech; the batches keep only
  the words and the answers. No picture hints. Reviewers: `fr-labeller`, two French teacher agents and an adjudicator
  (`scripts/topics/reviewers.json`; `scripts/topics/fr/REVIEW.md`).
- **Korean** (#209, read 2026-12-23): the 11,613 beginner and intermediate entries of `ko-words` (the Basic Korean
  Dictionary's own learner levels, 한국어기초사전, NIKL, export of 2026-06-19, CC BY-SA 2.0 KR), each keyed by its
  entry key (`krdict:<id>`, `krdict:<id>/<written>` for a phrase, `krdict:<id>/<n>` past the 100-character key limit; homographs apart: 사과 the apple and the apology) and
  labelled as a whole word. Most topics come from krdict's own semantic category of the entry (on 10,634 of them)
  through the project's table `scripts/topics/ko-categories.tsv` (category, optionally part of speech or a list of
  words → topics; a category too mixed for one answer gives none), and for a word without one from its krdict topic
  through `scripts/topics/ko-krdict-topics.tsv`; an agent (`ko-labeller`, reading the `krdict-en` meanings) labelled
  the 1,992 words the tables leave bare (affixes, auxiliaries, phrases and the mixed categories such as 사회 활동) and
  overrode the tables on 1,300 words (krdict gives one category per entry, so a word with many senses can take that of
  a minor one: 듣다 "hear" has the weather's). Two sample reviews by independent agents acting as Korean teachers
  (rounds 1 and 2, 2026-12-23; 9.0 % of round 2's 300 labels off) led to these table rows and corrections. The
  batches keep the words, krdict's category and topic of each, and the labeller's answers. **Suggested labels, checked in samples
  by agents acting as Korean teachers, not yet by a person**: every label has review state `suggested`
  (`scripts/topics/ko/REVIEW.md`). Because
  they are adapted from krdict, the Korean labels, their batches and the two tables are under **CC BY-SA 2.0 KR**, the
  dictionary's licence, not CC BY-SA 4.0 (LICENSING.md, "Korean data"). `ko-words` and `krdict-en` are not in git;
  `topic-agents.mjs` and `topic-coverage.mjs` read them from `--ko <dir>`.

They are built by `scripts/build-topic-labels.mjs` from the committed batches (`scripts/topics/`); the agent step is
`scripts/topic-agents.mjs`, the coverage report `scripts/topic-coverage.mjs`. The Sources page credits them under
"Built into the app" (the Korean ones apart, as "qinqin Korean topic labels", with their own licence).

## Example sentences (Tatoeba)

The example sentences on entry pages and in "Fill the gap" and "Build the
sentence" cards come from **Tatoeba** (<https://tatoeba.org>), a collection of
sentences and translations written by its contributors. Two packs are bundled
in `plugins/data/` (issue #133): the repository holds the tool that makes
them, `server/tools/tatoeba`, and the packs generated from the pinned export of
**2026-11-21** (licence re-read 2026-11-25, see the spec
`docs/superpowers/specs/2026-11-26-v080-data-sources.md`).
Sizes: Mandarin 32,810 sentences under 20,226 words, 12.8 MB raw (3.4 MB
gzip); Japanese 55,871 sentences under 28,100 words, about 21 MB raw. A full
`qinqin seed` of `plugins/data` took 3 min 20 s on the development machine.
`scripts/check-sources.mjs` ties both packs to the pin through its
`GENERATED_PACKS` list.

| Pack | Provides | License | Upstream |
|---|---|---|---|
| **Tatoeba example sentences (Mandarin)** (`zh-sentences-tatoeba`) | Mandarin sentences with an English translation and generated pinyin, filed under the CC-CEDICT words they contain | Sentence text CC BY 2.0 FR; some sentences CC0 1.0 (as stated by Tatoeba; re-checked at every pin); generated readings CC BY-SA 4.0 (CC-CEDICT) | https://tatoeba.org/en/downloads |
| **Tatoeba example sentences for single characters (Mandarin)** (`zh-sentences-tatoeba-chars`) | Sentences of `zh-sentences-tatoeba` filed under the Chinese words written with one character (是, 我), which CC-CEDICT lists as character entries; committed, built by `go run ./tools/tatoeba chars` from `server/` | Same as `zh-sentences-tatoeba` | https://tatoeba.org/en/downloads |
| **Tatoeba example sentences (Japanese)** (`ja-sentences-tatoeba`) | Japanese sentences (including the Tanaka corpus) with an English translation and, where certain, generated kana readings, filed under JMdict words | Sentence text CC BY 2.0 FR; some sentences CC0 1.0 (as stated by Tatoeba; re-checked at every pin); generated readings CC BY-SA 4.0 (JMdict, EDRDG) | https://tatoeba.org/en/downloads |

- **Licence.** Tatoeba states that sentence text is CC BY 2.0 FR and that the
  sentences in its `sentences_CC0` export are CC0 1.0; both fit the project's
  rule. The tool keeps a sentence only when it is in the export's sentence file,
  and marks it CC0 only when the CC0 file lists the same id, language and text;
  its English translation must pass the same test. The export's column layout is
  checked strictly: a new column (which could carry licence information) stops
  the build. **Audio is not used** (see "Audio": Tatoeba's recordings have
  varying licences).
- **Attribution.** Tatoeba asks that reused sentences credit Tatoeba with a link
  and, for CC BY, the sentence's author (wording to re-read at each pin; not
  verified from this environment). Each pack carries `credits.tsv`: for every
  sentence its Tatoeba id, page (`https://tatoeba.org/en/sentences/show/<id>`),
  licence and owner (the Tatoeba username listed for it, which is not always the
  original author), and the same for its translation (columns `sentence`, `url`,
  `licence`, `owner`, `translation`, `translation_url`, `translation_licence`,
  `translation_owner`). The same credits travel with the pack data and the app
  shows them: every sentence in `sentences.json` carries its own credit: its Tatoeba `id`,
  its owner `by`, the translation's id `tid` and the translation's owner `tby`
  (no separate credits list; a sentence under several words repeats them). The
  importer stores them with the sentence (migration 054), the entry API serves them as `credit` (`source`,
  `id`, `owner`, `url`, `translationId`, `translationOwner`, `translationUrl`),
  and the app shows, under every Tatoeba sentence (entry page examples and the
  answer side of sentence cards), a small "Tatoeba · <owner>" linked to
  `https://tatoeba.org/sentences/show/<id>` and "translation <owner>" linked to
  the translation's page; the Share text carries the same credit and links. The
  per-sentence credit is therefore available offline and one click from the
  sentence itself. The manifest `attribution` and the Sources page `notice` still
  link the published copy of `credits.tsv`
  (`https://github.com/Elaktrato/qinqin/blob/main/plugins/data/<pack id>/credits.tsv`),
  the aggregate list. The offline data package of a sentence pack carries the
  same credit on every sentence row (`credit_id`, `credit_owner`, `credit_tr_id`,
  `credit_tr_owner`, package format 2; owner decision of 2026-11-26: no
  compatibility with the old shape), and a link is the source's page of the id.
  `ATTRIBUTION.md` gives the export date, archive hashes, licence check and what
  was changed; `LICENSE` gives the CC BY 2.0 FR URI (which that licence allows
  instead of a copy) and the CC0 1.0 legal code.
- **Readings.** The `pinyin` field and the filing of sentences under words are
  generated from **CC-CEDICT** (MDBG, <https://cc-cedict.org>) or **JMdict**
  (EDRDG, <https://www.edrdg.org/>), both **CC BY-SA 4.0**
  (<https://creativecommons.org/licenses/by-sa/4.0/>); the manifest `license`,
  `LICENSE`, `ATTRIBUTION.md` and the notice say so. Pinyin is left out where a
  word has several readings; kana is given only where every word has one certain
  reading. The notice says the selection and readings were made by a program and
  may contain errors.
- **Filtering** (all thresholds in `server/tools/tatoeba/rules.json`): an English
  translation is required; orphaned sentences, sentences tagged as unreliable or
  unsuitable, negatively reviewed ones, too short or long ones, deny-listed ones,
  near-duplicates and sentences with too little dictionary coverage or no word
  that links are dropped; sentences by self-declared native speakers rank first;
  each word keeps at most `maxPerWord` sentences. Chinese single-character words
  are character entries, which this pack leaves out; `zh-sentences-tatoeba-chars`
  files its simplified sentences of 5 to 20 characters under them (sentences with
  pinyin first, then the lowest HSK character level, up to 5 per character, only where the segmenter reads
  the character as a word of its own; a group with `"kind": "character"`).
- **How to produce the packs** (from `server/`, with access to
  downloads.tatoeba.org):
  1. Re-read <https://tatoeba.org/en/downloads> and
     <https://tatoeba.org/en/terms_of_use>; replace the placeholder
     `licence.statement` of `server/tools/tatoeba/pin.json` with what they state,
     confirming that every row of `sentences_detailed` is CC BY 2.0 FR (`pin` and
     `build` refuse the placeholder).
  2. `go run ./tools/tatoeba pin --licence-checked <YYYY-MM-DD>` downloads the
     export into the git-ignored `plugins/upstream/tatoeba/` and records the
     archives' SHA-256 and the export date in `pin.json`. Keep those archives:
     Tatoeba overwrites its export weekly, and the packs can be re-created byte
     for byte only from the pinned files.
  3. `go run ./tools/tatoeba build` verifies the archives and writes
     `plugins/data/zh-sentences-tatoeba` and `plugins/data/ja-sentences-tatoeba`,
     plus `report-*.txt` (counts, match rate, readings share, pack sizes),
     `review-*.tsv` (words whose reading was left out) and `sample-*.tsv` in the
     export folder. `--max-per-word N` overrides the cap; `--lang zh` builds one. A pack file above 24 MiB stops the build (lower the cap, or pass `--allow-size`, which `ATTRIBUTION.md` records).
  4. Review the samples, tune `rules.json` and rebuild; then run
     `node scripts/check-sources.mjs` and commit `pin.json`, `rules.json` and
     both pack folders together: once `pin.json` is pinned, `check-sources` requires
     both packs at the pinned export date. A build without a pin is refused.
  5. After a new `zh-sentences-tatoeba`, `go run ./tools/tatoeba chars` (from
     `server/`, no download) rewrites `plugins/data/zh-sentences-tatoeba-chars`
     from it; commit both.

## OpenJLPT word sentences and short meanings (#373)

Two packs read OpenJLPT's vocabulary files (`data/json/vocab/n5.json` … `n1.json` at release 0.3.0, commit
`0d1d3410bec90bd4098a7c72de820543cb4f707c`, SHA-256 pinned in `scripts/prepare-level-packs.mjs`, `OPENJLPT_SHA256`,
the same files `jlpt-words` reads). `node scripts/build-openjlpt-words.mjs --openjlpt <dir>` builds both from a clone
kept outside the repository (the clone commands are in `scripts/prepare-level-packs.mjs`); a re-run on the same input
gives the same bytes and `--check` compares. OpenJLPT lists 7,811 words (N5 674, N4 630, N3 1,659, N2 1,778, N1
3,070; `data/json/meta.json`), 7,245 of them with examples. Romaji is never read.

OpenJLPT's own corrections of Waller's cards (`sources/corrections/vocab.json` at the pinned commit: 47 entries, 43 fixes of
a reading, a headword, the meanings or the level, and 4 cards dropped) were checked against qinqin's packs on
2026-12-14 (#374): OpenJLPT applies them in the vocabulary files qinqin reads, so all 47 already reach
`jlpt-words`, `ja-glosses-openjlpt` and `ja-sentences-openjlpt` (the greetings at ≈ N5, 賛成 さんせい, 一筋 ひとすじ,
the meanings of コンセント and 焦げ茶, none of the dropped cards). None is a JMdict error: JMdict has the right reading
and meanings for every corrected word, so nothing goes to qinqin's correction layer (#333) or upstream to the EDRDG.
The check found two words OpenJLPT lists under a second reading (汚す けがす, 未だ いまだ) filed under JMdict's first
reading of the same entry; the short meanings now keep one line per word and reading (below, #383).

- **Word example sentences (OpenJLPT, Tatoeba)** (`ja-sentences-openjlpt`, type `sentences`; bundled): 13,714 of the
  13,718 example sentences OpenJLPT gives the words (up to two each), found by OpenJLPT through Tatoeba's Japanese word index
  (the Tanaka Corpus "B lines"). **Sentences and translations: Tatoeba, CC BY 2.0 FR**, written by Tatoeba's
  contributors; OpenJLPT gives each sentence's Tatoeba id (`tatoeba_id`) but no owner and no translation id, so qinqin
  credits each sentence as "Tatoeba #<id>" linked to `https://tatoeba.org/sentences/show/<id>`, the page that names
  its contributor (as OpenJLPT's NOTICE does; the issue's licence ruling). **The choice of sentences and the furigana:
  OpenJLPT, CC BY-SA 4.0**, so the pack is CC BY-SA 4.0 (`LICENSE`, OpenJLPT's legal code; `LICENSE-TATOEBA` gives the
  CC BY 2.0 FR URI as its section 4a allows). The kana reading is OpenJLPT's furigana (`{漢字|かな}`) with the notation
  removed, only where OpenJLPT gives it (present "only when every kanji could be read with confidence") and its base
  text is the sentence: 10,514 sentences; the others have no reading and qinqin's own furigana applies. Each word group
  names the JMdict word OpenJLPT means — by its `jmdict_id` (7,797 words), else its form and reading (1) — written as
  `jlpt-words` writes it, so the import (form and reading) finds it: OpenJLPT's kana あびる is filed under 浴びる. The
  bundled JMdict (`plugins/data/jmdict`, its SHA-256 in `ATTRIBUTION.md`) is the build's third input. On a full seed,
  7 groups find no word (OpenJLPT's する verbs and set phrases such as おまちください). 2,820 of the
  sentences are also in `ja-sentences-tatoeba`; an entry lists such a sentence once (the copy with an owner). The
  sentences feed the entry page and the sentence, cloze and Read the sentence cards like every sentences pack. Four
  sentences two teacher agents found wrong or unsuitable in a 30-word sample are left out by id
  (`scripts/openjlpt-words/skip.tsv`, CC BY-SA 4.0, ids and reasons only, `scripts/openjlpt-words/NOTICE`); no text is
  changed.
- **Short meanings (JLPT words, Waller via OpenJLPT)** (`ja-glosses-openjlpt`, type `dictionary`, format
  `glosses-json`; bundled): OpenJLPT's `meanings` of its 7,811 words, one line per word and reading (7,697) — **Jonathan Waller's English glosses (CC BY,
  credit tanos.co.uk**, his statement is quoted under "Level lists"), most important first, which OpenJLPT cleaned up
  and in part repaired from JMdict (EDRDG, CC BY-SA 4.0) — read from OpenJLPT (CC BY-SA 4.0), so the pack is **CC BY-SA
  4.0** (`LICENSE`, OpenJLPT's legal code). Credit: "Short English meanings of JLPT words from Jonathan Waller's JLPT
  Resources (tanos.co.uk), CC BY, as read from OpenJLPT (https://github.com/evanclan/OpenJLPT), OpenJLPT contributors,
  CC BY-SA 4.0". Each line is filed under the JMdict word OpenJLPT means, like the sentences, and becomes one sense
  tagged `short` on it (never a new entry; the 13 words JMdict lacks find none); the sense display rule shows it first on cards and in the lookup popup with JMdict behind "more", and
  the entry page keeps every dictionary in full (`docs/contracts/senses/`). Hiding the dictionary in a workspace's
  settings brings the full popup back. Seeding imports it after the other dictionaries.

  The short meanings are tidied for a card (#383): where two OpenJLPT words are filed under one JMdict word and
  reading (未だ いまだ under 未だ まだ), the easier level's line is kept; Waller's notation ("(abbreviation)", the idiom
  mark "id", "(neg)") is rewritten; a meaning given twice is kept once; at most five are kept. A review of every line
  whose meanings share no word with JMdict's senses or whose first meaning is not in JMdict's first sense (1,147
  lines) and of a random sample of 158 others found about 120 wrong or misleading (another word's or reading's
  meaning, a false friend, the wrong voice, junk first); 99 carry qinqin's own meanings, following JMdict, and 2 are
  left out (`scripts/openjlpt-words/glosses.tsv`, CC BY-SA 4.0 with the pack). In the random sample 2 of 158 were
  weak, so the short meanings stay folded in front of JMdict on cards.

Not reviewed by a native speaker for qinqin.

## Character origins (Wiktionary)

How a Han character's shape came about (its kind, components and a short explanation, #230) comes from the
**"Glyph origin" sections of English Wiktionary** (<https://en.wiktionary.org>), by way of the per-language extracts
**kaikki.org** (<https://kaikki.org/dictionary/>) publishes, made with **wiktextract**
(<https://github.com/tatuylonen/wiktextract>). The repository holds the tool, `server/tools/wiktionary` (#202), and
its pin, `server/tools/wiktionary/pin.json`; the pack is **generated, not yet committed**: it needs the owner to pin
the extract on a machine that can reach kaikki.org (the plan `docs/superpowers/plans/2026-12-01-202-wiktionary.md`,
"Local follow-up"). `scripts/check-sources.mjs` ties it to the pin through `GENERATED_PACKS`: absent while the
Chinese extract is unpinned, present at the extract date once it is pinned.

| Pack | Provides | License | Upstream |
|---|---|---|---|
| **Wiktionary character origins** (`han-origins-wiktionary`) | For each Han character with a "Glyph origin" in its Chinese entry: the kind (pictogram, phono-semantic compound, …), the components with their roles and glosses, and the explanation paragraph (`docs/contracts/origins/`) | CC BY-SA 4.0 (Wiktionary's text; the derived data under the same licence) | https://kaikki.org/dictionary/Chinese/ |

- **Licence.** Wiktionary's text is dual-licensed CC BY-SA 4.0 (since June 2023; older text CC BY-SA 3.0, whose section 4(b) allows an adaptation under a later version, so the derived data can be 4.0) and GFDL
  (<https://en.wiktionary.org/wiki/Wiktionary:Copyrights>); the pack uses CC BY-SA 4.0, ships its legal code as
  `LICENSE` and is shared under the same licence. wiktextract's code is MIT (its `LICENSE`, read at commit
  `71325e5` on 2026-12-01; files under its `tests/` are CC BY-SA or GFDL); the tool reuses none of its code.
  **kaikki.org's own statement about the extracted data was not read** when the tool was written (no network to
  kaikki.org from the build container): `pin.json` ships a placeholder `licence.statement` that every command
  refuses until the owner records what kaikki.org's pages and Wiktionary's licensing page state.
- **Attribution.** Wikimedia's terms of use accept a link to the page, whose history lists its authors. Every origin
  is shown (entry page and course card, #230) with "Wiktionary" linked to
  `https://en.wiktionary.org/wiki/<character>#Chinese` and its licence (contract rule); the
  Sources page shows the manifest notice (Wiktionary, kaikki.org, wiktextract, the extract date, CC BY-SA 4.0, "may
  contain errors"); `ATTRIBUTION.md` records the extract, its SHA-256, the licence check and the changes. wiktextract's
  README asks that kaikki.org be linked and the LREC 2022 paper cited in academic work: the notice links both
  kaikki.org and wiktextract.
- **Changes.** Only the paragraph holding the glyph origin is kept (wiktextract merges the word's etymology into the
  same text), cut after its last full sentence within 1,000 bytes; kind and components are read from the templates and
  the text by a program. The ancient-script drawings are a pack of their own (next section, #312).
- **Other languages.** The same tool converts any kaikki.org extract into a dictionary pack (format `json`) under the
  git-ignored `plugins/upstream/wiktionary/packs/`, for local use; v0.10.0 bundles none (full dictionaries for new
  languages are #201, which decides caps per language).

## Historical character forms (Wikimedia Commons, #312)

The oracle bone, bronze, seal and clerical script drawings shown under a character's origin come from the
**Ancient Chinese characters project** on Wikimedia Commons
(<https://commons.wikimedia.org/wiki/Commons:Ancient_Chinese_characters_project>), files named
`<character>-oracle.svg`, `-bronze.svg`, `-seal.svg` and `-clerical.svg`. The project traced them from printed
collections: oracle bone forms from 續甲骨文編 (Jin Xiangheng), bronze forms from 金文編 (Rong Geng), small seal forms
from 說文解字 (the Xu Xuan edition) and clerical forms from 隸辨 and Han manuscripts.

| Pack | Provides | License | Upstream |
|---|---|---|---|
| **Historical character forms** (`glyph-forms`, remote pack) | For the characters of the HSK, JLPT and Jōyō lists (and, where Commons draws them under another form, their traditional, old Japanese or Z variant): up to one drawing per script, with its author, licence, Commons file page and revision time (`docs/contracts/glyph-forms/`) | Per file: public domain, CC0, CC BY or CC BY-SA 2.0-4.0 | https://commons.wikimedia.org/wiki/Commons:Ancient_Chinese_characters_project |

- **Licence, checked per file.** The licence of a Commons file is its own: `server/tools/glyphforms` reads every
  file's `LicenseShortName` from its own Commons page (the API's extmetadata) when the snapshot is taken and keeps a
  file only under public domain, CC0, CC BY 2.0-4.0 or CC BY-SA 2.0-4.0 (national ports of 2.0-3.0 included); NC, ND, GFDL-only
  and anything unrecognised is left out and counted in the pack's `ATTRIBUTION.md`. The project's own template
  ({{ACClicense}}) releases its drawings into the public domain ("Attribution is not required but appreciated"); the
  check does not rely on it. A CC BY-SA drawing stays under its own licence, with its own notice, and is never
  relicensed.
- **Attribution.** Each drawing is shown with its author (the attribution the file page asks for, its `Attribution`
  field, as CC BY asks for credit in the manner the licensor specifies; else its Artist field, unless that is Commons'
  "see the File history" placeholder; for a public-domain file without either, "Ancient Chinese characters project contributors"), its licence (linked to the licence text, except public
  domain) and a link to its
  Commons file page, whose history lists everyone who edited it. A CC BY or CC BY-SA file without an author is left
  out. The Sources page shows the pack's notice; `forms.tsv` records the credit of every drawing.
- **Changes.** Editor metadata (Inkscape, Sodipodi, RDF), comments and text are removed, a fixed width and height give
  way to the viewBox, and a drawing in black alone is recoloured to `currentColor` so it takes the theme's text colour.
  Every drawing passes the picture gate of the images packs (no script, no external reference).
- **Snapshot.** A remote pack (#421), versioned by its snapshot date: `go run ./tools/glyphforms` (or the `glyph-forms`
  workflow, which uploads the pack as an artifact) takes a new one; [Data and licences](wiki/Data-and-licences.md)
  says how to ship it.

## Dictionaries in other meaning languages (gloss packs)

Dictionary packs whose meanings are in German or Spanish rather than English (the manifest's `glossLanguage`).
`server/tools/glosspacks` builds them and the `gloss-packs` workflow runs it (upstream is not reachable from every
sandbox), uploading the packs and their release zips as artifacts. They are remote packs (#421): a maintainer uploads
the zips and pins them in `plugins/data/remote-packs.tsv`. **Pinned version: data-2026-12-17 (JMdict of 2026-12-16,
HanDeDict export of 2026-12-17).**

| Pack | Provides | License | Upstream |
|---|---|---|---|
| **JMdict (Spanish meanings)** (`jmdict-es`), adapted from the multilingual JMdict | Japanese words with their Spanish meanings; the entries without one are left out | CC BY-SA 4.0 (EDRDG; the adaptation under the same licence) | http://ftp.edrdg.org/pub/Nihongo/JMdict.gz, https://www.edrdg.org/edrdg/licence.html |
| **JMdict (German meanings)** (`jmdict-de`), adapted from the multilingual JMdict | Japanese words with their German meanings; the entries without one are left out | CC BY-SA 4.0 (EDRDG; the adaptation under the same licence) | http://ftp.edrdg.org/pub/Nihongo/JMdict.gz, https://www.edrdg.org/edrdg/licence.html |
| **HanDeDict** (`handedict`) | Chinese–German words and meanings (CC-CEDICT format) | CC BY-SA 3.0 (as the file header of the 2026-12-17 export states; read again at every build, which fails on anything but CC BY-SA) | https://handedict.zydeo.net/ |

- **JMdict.** The EDRDG's `JMdict.gz` carries the English glosses and, in the same entries, those in German, Spanish
  and other languages, all under the EDRDG licence (CC BY-SA 4.0). The tool keeps each entry that has a gloss in the
  language, with only that language's glosses and the senses that keep one; forms, readings, priorities, tags,
  cross-references and the DTD with its entities are copied as they are, so the jmdict importer reads the file
  unchanged. The importer reads three things of a non-English pack from senses the tool removes (the entry's parts of
  speech, for a kept sense with none stated before it; the word's `uk`; the first sense's `uk`, which the first kept
  sense takes), so the tool writes them back: such a kept sense gets the entry's parts of speech written out, and an
  entry whose `uk` stood only on removed senses keeps it on a gloss-less sense holding that tag alone (first when it
  stood on the first sense, else last). The import then gives exactly the entries the full file gives. The pack is versioned by the JMdict creation date, ships the CC BY-SA 4.0 legal code as
  `LICENSE`, and its `ATTRIBUTION.md` and manifest notice say it is an adaptation keeping only the Spanish or German
  meanings.
- **HanDeDict.** A Chinese–German dictionary in the CC-CEDICT line format: `handedict.u8.gz`, the site's daily export
  (`https://handedict.zydeo.net/api/export/download`, the link on its download page, whose text the workflow shows
  in its summary). The tool reads the licence from the file's header and refuses
  anything but a Creative Commons BY-SA licence; it normalises white space and line ends to what the cedict importer
  reads and leaves out, and counts, the lines that importer would reject. The version is the date in the file header,
  else the download date. `LICENSE` names the licence and links its text; `ATTRIBUTION.md` credits HanDeDict. Glosses
  that leave a vulgar word unmarked get HanDeDict's own label "(vulg)" from `server/tools/glosspacks/handedict-labels.tsv`
  (#799, six glosses; a line that finds no gloss is listed in `REPORT.md`). Since 2026-12-22 the pack is rebuilt from
  the 2026-12-17 export with those labels.

## German for Croatian speakers

German as a study language with Croatian meanings. `server/tools/germanpacks` builds the upstream packs in the
`german-packs` workflow (kaikki.org, Tatoeba and the FrequencyWords list are not reachable from every sandbox); they
become remote packs once a maintainer uploads the zips and pins them in `plugins/data/remote-packs.tsv`.

| Pack | Provides | License | Upstream |
|---|---|---|---|
| **Wiktionary German–Croatian** (`dewiktionary-hr`) | German words with the Croatian translations German Wiktionary lists, the article and plural of nouns, IPA, short Croatian entries for irregular forms (ging, gegangen, Häuser, besser), and the inflection tables (declension, conjugation, comparison) of German Wiktionary; for A1–B1 words qinqin's corrections (`server/tools/germanpacks/croatian-fixes.tsv`: the everyday meaning first or added, standard Croatian spelling), reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 (German Wiktionary contributors) | https://kaikki.org/dewiktionary/Deutsch/ (wiktextract extract of https://de.wiktionary.org) |
| **Wiktionary German–English** (`enwiktionary-de-en`) | German words with their English meanings from English Wiktionary (qualifiers such as "(colloquial)" or "(vulgar)" kept in front, rude meanings never first), the article and plural of nouns, IPA, each verb's conjugation table (English Wiktionary's conjugation rows), and English entries for irregular forms (ging, wurde, Häuser) the rule table does not lead back to; the first meaning of 150 frequent words (ja "yes", bitte "please", Messer "knife", weiß "white") moved to the front by `server/tools/germanpacks/english-first.tsv`, reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 (English Wiktionary contributors; Wiktionary's text is also under the GFDL, qinqin uses CC BY-SA 4.0 as for `enwiktionary-pt-en`) | https://kaikki.org/dictionary/German/ (wiktextract extract of https://en.wiktionary.org, `kaikki.org-dictionary-German.jsonl.gz`) |
| **German word frequency (subtitles)** (`de-frequency`) | Frequency ranks of German dictionary forms: each listed form's count added to every word it is a form of | CC BY-SA 4.0 (FrequencyWords content, Hermit Dave; OpenSubtitles 2018) | https://github.com/hermitdave/FrequencyWords (`content/2018/de/de_full.txt`; README: "CC-by-sa-4.0 for content") |
| **German word forms** (`de-forms`) | The form index that leads an inflected German form to its dictionary form, part of speech and grammemes (*war*: *sein*, *Pläne*: *Plan*, *besser*: *gut*), from the conjugation, declension and comparison tables and the pages of inflected forms; old, dialect and multi-word forms left out; no meanings | CC BY-SA 4.0 (Wiktionary contributors; the grammemes qinqin's own) | https://kaikki.org/dictionary/German/ (English Wiktionary via wiktextract); `server/tools/germanpacks forms` |
| **Tatoeba German sentences with Croatian translations** (`de-sentences-tatoeba-hr`) | German sentences that have a Croatian translation on Tatoeba, filed under dictionary forms (at most five per word, shortest first), each with its owners | CC BY 2.0 FR (Tatoeba); the filing CC BY-SA 4.0 (Wiktionary) | https://downloads.tatoeba.org/exports/per_language/ (`deu`, `hrv`, `deu-hrv_links`) |
| **Tatoeba German sentences with English translations** (`de-sentences-tatoeba-en`) | German sentences that have an English translation on Tatoeba, filed the same way; comes with English meanings (`glossLanguage: en`), as the Croatian pack comes with Croatian ones | CC BY 2.0 FR (Tatoeba); the filing CC BY-SA 4.0 (Wiktionary) | https://downloads.tatoeba.org/exports/per_language/ (`deu`, `eng`, `deu-eng_links`) |
| **German levels, estimated** (`de-levels`, bundled) | Estimated A1–B2 word levels for German, labelled "not the official Goethe-Institut levels": 5,017 dictionary words placed by hand in four levels, each level in `de-frequency` order; gives the ≈ A1 to ≈ B2 level decks | CC BY-SA 4.0 (the order from `de-frequency`; the placements qinqin's own, CC BY-SA 4.0, compatible) | the placements `server/tools/germanpacks/levels-placements.tsv`, `de-frequency` |
| **AI German–Croatian meanings** (`de-hr-ai`) | Croatian meanings for frequent German words that Wiktionary gives no Croatian translation for, written by an AI model (Claude, Anthropic) from Wiktionary's German definitions; not checked one by one (the first meaning of A1–B1 words corrected by `croatian-fixes.tsv`, as in `dewiktionary-hr`). The words' article, IPA and inflection tables come from German Wiktionary, as in `dewiktionary-hr` | CC BY-SA 4.0 (made from Wiktionary's text, so under its licence) | the AI's answers, committed as `server/tools/germanpacks/ai-glosses.jsonl.gz`, for the words of the build's `gaps.tsv` |

- **Wiktionary.** The German edition's extract of German entries (JSONL), as kaikki.org publishes it; the workflow
  finds the file on the page `https://kaikki.org/dewiktionary/Deutsch/` and records its URL, size and SHA-256 in its
  summary. A word is kept when one of its senses lists a Croatian (`hr`) translation; translations are grouped by the
  sense index they name. Serbo-Croatian, Bosnian and Serbian translations are counted in the report but not used.
  Forms come from the inflection tables (`forms`) and the pages of inflected forms (`form_of`). A form gets its own
  entry when the German rule table (`de-lemma`) does not lead from it back to the word; its gloss is a fixed Croatian
  phrase ("preterit glagola „gehen“ – ići") written by the tool. The same tables give each word its inflection
  tables (declension, conjugation, comparison; `docs/contracts/inflection/`), kept as entry attrs, also for the
  words of the AI pack.
- **FrequencyWords.** Lower-case word forms with their count in the OpenSubtitles 2018 corpus. A form that is a
  headword or listed form of several words counts for each; forms that match no word are left out.
- **Tatoeba.** The per-language exports of German and Croatian sentences and the links between them (else the full
  links file). Each German sentence with a Croatian translation is filed under the words its tokens are forms of;
  sentences over 200 characters are left out. Tatoeba's licence statement is the one recorded for the other Tatoeba
  packs ("Example sentences (Tatoeba)").
- **AI meanings.** The build lists in `gaps.tsv` the 20,000 most frequent words (by `de-frequency`) that have no
  Croatian translation, with their German definitions; an AI model (Claude, 2026-12-18) wrote Croatian meanings for
  them, sense by sense. Its answers are committed as `server/tools/germanpacks/ai-glosses.jsonl.gz` (one
  `{"word", "senses"}` per line, sorted by word), and the workflow's `germanpacks aipack` step turns the answers for
  that build's gaps into the pack. Being made from Wiktionary's definitions, the pack carries
  Wiktionary's licence and credits it; its notice says the meanings are AI-written and unchecked.
- **Levels (`de-levels`).** No openly licensed German CEFR word list was found (read 2026-12-22): the Goethe-Institut's
  word lists are copyrighted PDFs; DAFlex (CEFRLex, UCLouvain) and GerVLPro (LREC 2026, github.com/noahmanu/gervlpro)
  name no licence. So, as `pt-levels` does for Portuguese, the levels are qinqin's own estimate, made without those
  lists: agents acting as native-speaker teachers of German placed the 8,000 most frequent `de-frequency` words that the
  German dictionary packs have (A1, A2, B1, B2, above B2, or not a card: forms, names, noise, vulgar words), then three
  review rounds evened out each level and added basic words the subtitle list misses (numbers, transport, forms).
  `server/tools/germanpacks/REVIEW-levels.md` records the rounds. `go run ./tools/germanpacks levels` checks every placed
  word against `dewiktionary-hr` and `de-hr-ai` and orders each level by `de-frequency`; nothing is filled by
  frequency alone. The pack is bundled (188 KB): its words are the placements, its order a ranking of a CC BY-SA list,
  hence CC BY-SA 4.0. Some basic words have no entry in the German dictionaries yet and so no level (Abendessen,
  T-Shirt, Klasse as a noun, Fest, Recht as a noun).

## Malay (#210)

Malay as a study language: Standard Malay of Malaysia (`ms`, Tatoeba's `zsm`) in Latin (Rumi) script, with English
meanings. Indonesian is a separate language and is kept out: Tatoeba's `ind` is never read, Wordnet Bahasa is read only
for its Malay (`zsm`) lemmas, and Wiktionary's Indonesian-only meanings keep their "(Indonesia)" label. Jawi spellings
are left out. `server/tools/malaypacks` and `go run ./tools/tatoeba malay` build the packs in the `malay-packs`
workflow; they become remote packs once a maintainer uploads the zips and pins them in `plugins/data/remote-packs.tsv`.
Licences read on 2026-12-23 from each source's own pages and files.

| Pack | Provides | License | Upstream |
|---|---|---|---|
| **Wiktionary Malay–English** (`enwiktionary-ms-en`) | About 10,000 Malay words with their English meanings (labels such as "(colloquial)" or "(Indonesia)" and the heading of a grouped meaning kept in front; Indonesian-only and rare meanings after the others; obsolete, archaic and dated ones left out of a word with an everyday meaning), their IPA (phonemic, else phonetic; a stress mark added by Malay's rule where Wiktionary has none), and short entries for form and spelling pages ("passive of makan – to eat"); for 372 frequent words a reviewed list (`server/tools/malaypacks/sense-first.tsv`) moves the everyday meaning to the front | CC BY-SA 4.0 (English Wiktionary contributors) | https://kaikki.org/dictionary/Malay/ (wiktextract extract of https://en.wiktionary.org); licence read from https://en.wiktionary.org/wiki/Wiktionary:Copyrights at build time |
| **Malay word forms** (`ms-forms`) | A form index (`forms-tsv`) that leads an affixed or doubled word to the word it is built on (mengatakan, dimakan, rumahnya, buku-buku): Wiktionary's forms and form-of pages, and qinqin's affix rules (`server/tools/malaypacks/affix.go`) run over the frequency list's and the sentences' words | CC BY-SA 4.0 (from Wiktionary; the rules qinqin's own) | the extract above |
| **Malay word frequency (subtitles)** (`ms-frequency`) | Frequency ranks of Malay dictionary words: each listed word's count added to the word it is, else to the root `ms-forms` gives it; Indonesian-only words, names and words no dictionary has take no count | CC BY-SA 4.0 (FrequencyWords content, Hermit Dave; OpenSubtitles 2018) | https://github.com/hermitdave/FrequencyWords (`content/2018/ms/ms_full.txt` at the commit `server/tools/malaypacks/pin.json` names; README: "CC-by-sa-4.0 for content") |
| **Tatoeba Malay sentences with English translations** (`ms-sentences-tatoeba-en`) | Tatoeba's Standard Malay sentences with an English translation, filed under the words through `ms-forms` (at most five a word, shortest first), each with its owners | CC BY 2.0 FR (Tatoeba; some CC0 1.0); the filing CC BY-SA 4.0 | https://downloads.tatoeba.org/exports/per_language/ (`zsm`, `eng`, `zsm-eng_links`) |
| **AI Malay–English meanings** (`ms-en-ai`) | English meanings for frequent Malay words Wiktionary has no entry for (mostly affixed words with a meaning of their own), written by an AI model (Claude, Anthropic) and reviewed by agents acting as Malay teachers, not yet by a person | CC BY-SA 4.0 (made with Wiktionary's text as a hint, so under its licence) | the AI's answers, committed as `server/tools/malaypacks/ai-glosses.jsonl.gz`, for the words of the build's `gaps.tsv` |
| **Malay levels, estimated** (`ms-levels`, committed in `plugins/data/ms-levels`) | Estimated A1–B2 word levels for Malay, labelled "not an official list" (no official Malay CEFR word list exists): about 5,800 dictionary words placed by agents acting as teachers of Malay in four levels, each level in `ms-frequency` order; gives the ≈ A1 to ≈ B2 level decks | CC BY-SA 4.0 (the order from `ms-frequency`; the placements qinqin's own) | the placements `server/tools/malaypacks/levels-placements.tsv` (`server/tools/malaypacks/REVIEW-levels.md`), `ms-frequency` |
| **Malay theme decks** (`ms-decks`, committed in `plugins/data/ms-decks`) | Seven ready-made decks of dictionary words by key (the word itself): survival words and phrases, numbers, days and time, family and forms of address, food and drink at the stall, Malaysian words that differ from Indonesian, words from English, counting words; titles and notes in English and Malay; pronunciation and meanings come from the installed `enwiktionary-ms-en` and `ms-en-ai`. Reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `go run ./tools/malaypacks decks` checks every word against the dictionary packs |
| **Malay grammar** (`ms-grammar`, committed in `plugins/data/ms-grammar`) | 82 grammar lessons explained in English: six sounds-and-spelling lessons with IPA, then ≈ A1–B1 (levels are estimates, qinqin's own selection; no Dewan Bahasa dan Pustaka text reproduced). Written by an AI model, reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Malay grammar in German** (`ms-grammar-de`, committed in `plugins/data/ms-grammar-de`) | The same 82 lessons and Malay examples explained in German (`translationOf` `ms-grammar`). Written by an AI model, reviewed by German-speaking teachers of Malay, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Malay grammar in Croatian** (`ms-grammar-hr`, committed in `plugins/data/ms-grammar-hr`) | The same 82 lessons and Malay examples explained in Croatian (`translationOf` `ms-grammar`). Written by an AI model, reviewed by Croatian-speaking teachers of Malay, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Malay grammar in Chinese** (`ms-grammar-zh`, committed in `plugins/data/ms-grammar-zh`) | The same 82 lessons and Malay examples explained in Chinese (Simplified characters) (`translationOf` `ms-grammar`). Written by an AI model, reviewed by Chinese-speaking teachers of Malay, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Malay grammar in Spanish** (`ms-grammar-es`, committed in `plugins/data/ms-grammar-es`) | The same 82 lessons and Malay examples explained in Spanish (`translationOf` `ms-grammar`). Written by an AI model, reviewed by Spanish-speaking teachers of Malay, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Malay grammar in French** (`ms-grammar-fr`, committed in `plugins/data/ms-grammar-fr`) | The same 82 lessons and Malay examples explained in French (`translationOf` `ms-grammar`). Written by an AI model, reviewed by French-speaking teachers of Malay, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Malay grammar in Italian** (`ms-grammar-it`, committed in `plugins/data/ms-grammar-it`) | The same 82 lessons and Malay examples explained in Italian (`translationOf` `ms-grammar`). Written by an AI model, reviewed by Italian-speaking teachers of Malay, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Malay grammar in European Portuguese** (`ms-grammar-pt`, committed in `plugins/data/ms-grammar-pt`) | The same 82 lessons and Malay examples explained in European Portuguese (`translationOf` `ms-grammar`). Written by an AI model, reviewed by European Portuguese-speaking teachers of Malay, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Malay course** (`ms-course`) | project | The course ≈ A1–B1 with its sounds-and-spelling start; titles, notes and text translations in English; no level-list words (the server fills units from `ms-levels`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`) | #210 (bundled) |
| **Malay for travellers** (`ms-travel`, committed in `plugins/data/ms-travel`) | project | A specialised travel course beside `ms-course`: 12 units from the airport to complaints, with local tips for Malaysia, its own words looked up in the installed Malay dictionary, sentences to build and dialogues with English translations; written by an AI model, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | specialised course (bundled) |
| **Malaysian culture** (`ms-culture`, committed in `plugins/data/ms-culture`) | project | A specialised culture course beside `ms-course`: 12 units on people, everyday life and the country of Malaysia, its own words looked up in the installed Malay dictionary, sentences to build and reading texts with English translations; written by an AI model, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | specialised course (bundled) |
| **Malay phrasebook** (`ms-phrasebook`, committed in `plugins/data/ms-phrasebook`) | project | About 300 travel phrases in 14 situations for the Phrasebook page, each with its English translation, from the travel course's phrases and new ones; written by an AI model, reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | phrasebook (bundled) |
| **Malay sayings** (`ms-sayings`) | Peribahasa and idioms with their meanings (language-only), for the Sayings page and the entry page | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org's extract of English Wiktionary (`server/tools/sayingpacks`, the `saying-packs` workflow; pinned, `data-2026-12-25`) |

- **Wordnet Bahasa** (https://wn-msa.sourceforge.net/, MIT licence, via the Open Multilingual Wordnet's
  `wns/msa/wn-data-zsm.tab`) and **Princeton WordNet 3.0** (WordNet licence, via NLTK's data) are read only to give the
  AI the English words a gap word is linked to. Their links are largely automatic and loose (melepaskan sits in 52
  synsets), so they are never shown as meanings and no pack carries their data.
- **Checked and left out:** Kamus Dewan and PRPM's online dictionaries (Dewan Bahasa dan Pustaka; no open licence),
  KBBI (Indonesian, not Malay), the Leipzig Corpora word lists (non-commercial licence).

## Russian (#705)

Russian as a study language with English and German meanings: the plan is
`docs/superpowers/plans/2026-12-20-russian-plan.md` (its §3 is the survey this section records, §4 the rules). **Nothing
Russian is bundled yet**: the packs below are planned, and each row is filled in (version, counts, pins) by the item
that builds it. Every licence is read again from the source's own page or file when it is pinned, and the pin, the
pack's `LICENSE`, `ATTRIBUTION.md` and manifest notice say what it read; a build stops if a licence reads differently
from this section. Unclear-licence data is never bundled (owner, 2026-12-20). CC BY-SA 3.0 and 4.0 are both accepted
(#706, `LICENSING.md`).

Two rules shape the packs (owner, 2026-12-20; `plugins/data/README.md`, "Russian packs"):

- **One language pair per dictionary pack.** A meaning pack holds the meanings of exactly one pair, ru→en or ru→de,
  and nothing else; sentence packs likewise carry the translations of one language each.
- **Shared data in language-only packs.** The stressed headword, part of speech, gender, animacy, aspect and partner,
  the inflection tables, the form index, frequency and levels are in `ru-*` packs that carry no meanings; no meaning
  pack repeats them. The meaning packs attach to their words by the `ru-words` entry key (`<stressed form>|<part of
  speech>`), so homographs (за́мок, замо́к) and a noun and a verb of one stress (стать) each get their own meanings.

`node scripts/check-sources.mjs` holds the packs to this (rule l, `RUSSIAN_PACKS`): the docs may name them before they
exist; once a pack with `"language": "ru"` is under `plugins/data` or pinned in `remote-packs.tsv`, it must be declared
there with its kind, its manifest has no `glossLanguage` (language-only and English packs) or exactly `de` (German
packs), its pin row says language `ru` and gloss `-` or `de`, its licence keeps the one below, and a local-only pack is
never pinned.

**Planned packs**

| Pack | Kind (pin gloss) | Provides | License | Upstream | Item |
|---|---|---|---|---|---|
| **Russian words** (`ru-words`) | language-only (`-`) | One entry per OpenRussian word: bare and stressed headword (reading type `stress`), part of speech, gender, animacy, aspect and partner, singular/plural-only, indeclinable, declension and conjugation tables with stress | CC BY-SA 4.0 (OpenRussian) | OpenRussian export, `github.com/Badestrand/russian-dictionary` | R2 #710 (built, see below) |
| **OpenRussian, English meanings** (`openrussian-en`) | ru→en (`-`) | The English meanings of the `ru-words` words, and nothing else | CC BY-SA 4.0 (OpenRussian) | same | R2 #710 |
| **OpenRussian, German meanings** (`openrussian-de`) | ru→de (`de`) | The German meanings of the `ru-words` words, and nothing else | CC BY-SA 4.0 (OpenRussian) | same | R2 #710 |
| **Russian word forms** (`ru-forms`) | language-only (`-`) | The form index (form → lemma, part of speech, grammemes) the Russian lemmatiser reads | CC BY-SA 4.0 (OpenRussian; OpenCorpora's CC BY-SA 3.0 data adapted under 4.0, ruling R0.2 below) | OpenRussian tables, then OpenCorpora's dictionary as `pymorphy3-dicts-ru` compiled it (PyPI, revision 417150, #822) | R3 #716 (built, see below) |
| **Russian words from Wiktionary** (`ru-words-wiktionary`) | language-only (`-`) | Stressed head, part of speech, gender, aspect and tables for lemmas `ru-words` lacks | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org extracts of English and German Wiktionary, `kaikki.org/dictionary/Russian/`, `kaikki.org/dewiktionary/Russisch/` | R4 #717 (built, see below) |
| **Wiktionary, English meanings** (`enwiktionary-ru-en`) | ru→en (`-`) | English meanings for words with none in `openrussian-en` | CC BY-SA 4.0 (Wiktionary contributors) | same | R4 #717 (built, see below) |
| **Wiktionary, German meanings** (`dewiktionary-ru-de`) | ru→de (`de`) | German meanings for words with none in `openrussian-de` | CC BY-SA 4.0 (German Wiktionary contributors) | kaikki.org extract of German Wiktionary, `kaikki.org/dewiktionary/Russisch/` | R4 #717 (built, see below) |
| **Russian word frequency (subtitles)** (`ru-frequency`) | language-only (`-`) | Frequency ranks of dictionary forms (each listed form's count added to every word it is a form of); gives the Top 500/1000/2000 decks | CC BY-SA 4.0 (FrequencyWords content, Hermit Dave; OpenSubtitles 2018) | `github.com/hermitdave/FrequencyWords`, `content/2018/ru/ru_full.txt` | R5a #715 (built, see below) |
| **Russian levels** (`ru-levels`) | language-only (`-`) | Words by level: OpenRussian's A1–C2 levels, labelled "OpenRussian levels (not official ТРКИ levels)", with the teacher review's placements; gives the A1–C2 level decks | CC BY-SA 4.0 (OpenRussian) | OpenRussian database (the owner's export, a release asset; below) | R5b #718 (built, see below) |
| **Russian word families** (`ru-families`) | language-only (`-`) | Which Russian word is made from which, for the word family on the entry page (links from Wiktionary's etymologies, derivation meanings and "Derived terms") | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org's extract of English Wiktionary (`server/tools/familypacks`, the `family-packs` workflow; pinned, `data-2026-12-24`) | word families |
| **Russian sayings** (`ru-sayings`) | language-only (`-`) | Proverbs and idioms with their meanings, what they say word for word, examples and origin, for the Sayings page and the entry page | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org's extract of English Wiktionary (`server/tools/sayingpacks`, the `saying-packs` workflow; pinned, `data-2026-12-25`) | sayings |
| **Russian words that go together** (`ru-collocations`) | language-only (`-`) | Words that go together: typical two- to four-word phrases of a word with its partner, for the entry page and the collocation drill | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org's extract of English Wiktionary (`server/tools/collocationpacks`, the `collocation-packs` workflow; pinned, `data-2026-12-29`) | collocations |
| **Tatoeba sentences, English** (`ru-sentences-tatoeba-en`) | sentences, en (`-`) | Russian sentences with an English translation, filed under lemmas through `ru-forms` | CC BY 2.0 FR (Tatoeba; some CC0 1.0); the filing CC BY-SA 4.0 | `downloads.tatoeba.org/exports/per_language/` (`rus`, `eng`, `rus-eng_links`), the export's tags, user languages and reviews | R6 #720 (built, see below) |
| **Tatoeba sentences, German** (`ru-sentences-tatoeba-de`) | sentences, de (`de`) | Russian sentences with a German translation, filed the same way | CC BY 2.0 FR (Tatoeba; some CC0 1.0); the filing CC BY-SA 4.0 | same (`rus`, `deu`, `rus-deu_links`) | R6 #720 (built, see below) |
| **Russian grammar** (`ru-grammar`) | project, English | Grammar lessons ≈ A1–B1 explained in English | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | R14 #714 |
| **Russian grammar in German** (`ru-grammar-de`) | project, German (`de`) | The same lessons explained in German | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | R14 #714 |
| **Russian grammar in Croatian** (`ru-grammar-hr`) | project, Croatian (`hr`) | The same 91 lessons and Russian examples explained in Croatian (`translationOf` `ru-grammar`), reviewed by Croatian-speaking teachers of Russian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | grammar in every interface language |
| **Russian grammar in Chinese** (`ru-grammar-zh`) | project, Chinese (`zh`) | The same 91 lessons and Russian examples explained in Chinese (Simplified characters) (`translationOf` `ru-grammar`), reviewed by Chinese-speaking teachers of Russian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | grammar in every interface language |
| **Russian grammar in Lithuanian** (`ru-grammar-lt`) | project, Lithuanian (`lt`) | The same 91 lessons and Russian examples explained in Lithuanian (`translationOf` `ru-grammar`), reviewed by Lithuanian-speaking teachers of Russian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | grammar in every interface language |
| **Russian grammar in Spanish** (`ru-grammar-es`) | project, Spanish (`es`) | The same 91 lessons and Russian examples explained in Spanish (`translationOf` `ru-grammar`), reviewed by Spanish-speaking teachers of Russian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | grammar in every interface language |
| **Russian grammar in French** (`ru-grammar-fr`) | project, French (`fr`) | The same 91 lessons and Russian examples explained in French (`translationOf` `ru-grammar`), reviewed by French-speaking teachers of Russian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | grammar in every interface language |
| **Russian grammar in Italian** (`ru-grammar-it`) | project, Italian (`it`) | The same 91 lessons and Russian examples explained in Italian (`translationOf` `ru-grammar`), reviewed by Italian-speaking teachers of Russian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | grammar in every interface language |
| **Russian grammar in European Portuguese** (`ru-grammar-pt`) | project, European Portuguese (`pt`) | The same 91 lessons and Russian examples explained in European Portuguese (`translationOf` `ru-grammar`), reviewed by European Portuguese-speaking teachers of Russian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | grammar in every interface language |
| **Russian course** (`ru-course`) | project | The course ≈ A1–B1 with its Cyrillic start section; titles, notes and text translations in English and German | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | R16 #725 |
| **Travel Russian** (`ru-travel`, committed in `plugins/data/ru-travel`) | project | A specialised travel course beside `ru-course`: 12 units from the airport to complaints, with local tips for Russian-speaking cities, its own words looked up in the installed Russian dictionary, sentences to build and dialogues with English and German translations; written by an AI model, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | specialised course (bundled) |
| **Russian culture** (`ru-culture`, committed in `plugins/data/ru-culture`) | project | A specialised culture course beside `ru-course`: 12 units on people, everyday life and the country of Russia, its own words looked up in the installed Russian dictionary, sentences to build and reading texts with English and German translations; written by an AI model, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | specialised course (bundled) |
| **Russian phrasebook** (`ru-phrasebook`, committed in `plugins/data/ru-phrasebook`) | project | About 300 travel phrases in 14 situations for the Phrasebook page, each with its English and German translation, from the travel course's phrases and new ones; written by an AI model, reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | phrasebook (bundled) |
| **Russian theme decks** (`ru-decks`) | project | Eight project-chosen decks of `ru-words` entries by key (survival words, numbers, family, food and drink, verbs of motion, 100 common aspect pairs, false friends for German and for English speakers), a `decks` pack (`plugins/data/ru-decks`, built from `server/tools/russianpacks/theme-decks.json`; not a levels pack, ruling R17.1); their stress and meanings are shown from `ru-words` and the meaning packs, whose glosses for these words the review corrected in `gloss-overrides.tsv` | CC BY-SA 4.0 (qinqin contributors; the selection, titles and notes) | written for qinqin; reviewed by agents acting as native-speaker teachers and native German and English speakers, not yet by a person | R17 #726 |
| **Russian practice exam (≈ A1)** (`ru-exam-a1`, committed in `plugins/data/ru-exam-a1`) | project | Practice-exam questions at about CEFR A1 in the style of the TORFL (ТРКИ), in standard Russian: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text); 480 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | practice exams (#659) |
| **Russian practice exam (≈ A2)** (`ru-exam-a2`, committed in `plugins/data/ru-exam-a2`) | project | Practice-exam questions at about CEFR A2 in the style of the TORFL (ТРКИ), in standard Russian: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text); 483 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | practice exams (#659) |
| **Russian practice exam (≈ B1)** (`ru-exam-b1`, committed in `plugins/data/ru-exam-b1`) | project | Practice-exam questions at about CEFR B1 in the style of the TORFL (ТРКИ), in standard Russian: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text and an article); 560 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | practice exams (#659) |
| **Russian practice exam (≈ B2)** (`ru-exam-b2`, committed in `plugins/data/ru-exam-b2`) | project | Practice-exam questions at about CEFR B2 in the style of the TORFL (ТРКИ), in standard Russian: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text and an article); 560 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | practice exams (#659) |
| **Lingua Libre recordings** (`commons-audio-ru`) | local-only | Word recordings for `ru-words`, each file's licence checked; never in git or a release | per file (as Commons states each) | `lingualibre.org`, `commons.wikimedia.org` | R18 #727 |

The project-written content outside packs (the Cyrillic trainer data and the Russian Starter set) is CC BY-SA 4.0 under
rule i, as "Writing-system trainer data" and "Starter sets" describe. The Cyrillic reading faces are font packs (#713,
"Reading fonts"), under rule j.

**Built: `ru-words`, `openrussian-en`, `openrussian-de` (R2, #710)**

`server/tools/russianpacks` builds the three packs in the `russian-packs` workflow; they become remote packs once a
maintainer uploads the zips and pins them in `plugins/data/remote-packs.tsv` (`docs/wiki/Data-and-licences.md`,
"Russian").

- **Input.** The export's four CSVs (58,825 lines) at commit `50e210c`, with every file's SHA-256 in
  `server/tools/russianpacks/pin.json`; the build refuses a file that differs and a `LICENSE` that does not read
  "Attribution-ShareAlike 4.0 International". The packs keep CC BY-SA 4.0, ship its legal code as `LICENSE` and credit
  OpenRussian.org with the commit in `ATTRIBUTION.md`.
- **What the build does.** It converts the export's stress notation (an apostrophe after the stressed vowel) to
  U+0301 (never on ё or on a word of one vowel; a hyphenated compound is one word and keeps two marks), puts ё back
  where the bare and accented columns disagree only in е/ё, leaves out forms the export marks as rare (`*`) or that
  are not Russian letters (notes such as `_устар._`, Latin look-alike letters) and words whose headword is not Russian
  letters, and splits the meanings into senses on `;` and glosses on `,` outside brackets. Nothing else is changed;
  the counts are in each build's `REPORT.md`.
- **Teacher review.** A sample of 300 headwords and the 314 frequent words the export gives no stress for were checked
  by agents acting as native Russian teachers (not yet a person); their 219 stress, ё and letter-case corrections and
  102 removals (surnames, fragments, inflected forms, organisation names) are read from
  `server/tools/russianpacks/stress-overrides.tsv`, and the 185 words the export files under the wrong part of speech
  from `pos-overrides.tsv` beside it (#842), and the aspect partners of 220 verbs from `aspect-overrides.tsv`
  (#721), the review in `REVIEW.md` there; the export is never edited.
- **Meaning corrections (#778).** `server/tools/russianpacks/gloss-overrides.tsv` lists the removals, corrections,
  register labels, added senses and sense order the teacher review decided for the meanings of the Top 2000 words,
  about 570 lines (`REVIEW.md`, "Meanings of the Top 2000"). The build applies the lines; the export is never edited. A pack the file
  changed says so in its notice and stays CC BY-SA 4.0, with the added glosses as an adaptation.
- **Test data.** `server/tools/russianpacks/testdata/openrussian/` is an excerpt of about forty lines of the same
  export (CC BY-SA 4.0, its LICENSE beside it), the tool's test sample.

**Built: `ru-words-wiktionary`, `enwiktionary-ru-en`, `dewiktionary-ru-de`, and the stress fill-in of `ru-words` (R4, #717)**

The same tool and workflow, given kaikki.org's extracts of English Wiktionary (`kaikki.org/dictionary/Russian/`) and
German Wiktionary (`kaikki.org/dewiktionary/Russisch/`), which the `russian-packs` workflow downloads.

- **Licence at download time.** The workflow reads English Wiktionary's `Wiktionary:Copyrights` and German Wiktionary's
  `Wiktionary:Lizenzbestimmungen` pages when it downloads the extracts and stops unless they name CC BY-SA; it writes
  the lines that name the licence, kaikki.org's page text, each extract's URL, size, SHA-256 and the date into the job
  summary and the report artifact (`licence-*.txt`). The packs are CC BY-SA 4.0 (Wiktionary's text is CC BY-SA 4.0 and
  GFDL; qinqin uses CC BY-SA 4.0, as for `wiktionary-pitch` and `dewiktionary-hr`), ship its legal code as `LICENSE`
  and name the extracts with their SHA-256 in `ATTRIBUTION.md`.
- **Stress for the export's unmarked words.** An export word of several vowels without a stress mark or ё (about
  2,900) takes the stress Wiktionary's lemma entries of its spelling and part of speech give, when every Wiktionary
  that has such lemmas gives the same one; when they disagree or one gives several, the word stays unmarked. It takes
  the lemma's ё and capital (кишинев → Кишинёв); a place name only when no Wiktionary has a common word of that
  spelling, surnames never. Inflected-form and "alternative form" pages are never used, and the teacher review's
  corrections are never replaced. `ru-words` then credits Wiktionary in its manifest and `ATTRIBUTION.md`; every word
  filled in is listed in the build's `stress-filled.tsv` with the kind of fill and the meanings, and a teacher reads it
  before the packs are pinned (`server/tools/russianpacks/REVIEW.md`, round 4).
- **Meanings for words without one in the pair.** `enwiktionary-ru-en` gives English Wiktionary's senses to the
  `ru-words` words `openrussian-en` has no meaning for, and to the `ru-words-wiktionary` words; `dewiktionary-ru-de`
  the same from German Wiktionary for `openrussian-de`. A meaning the export already gives a word in that language is
  never repeated, a word whose stress is known takes only the lemma of the same stress (за́мок and замо́к apart), a
  word Wiktionary gives several stresses for gets none, and each sense is Wiktionary's gloss as written (German
  Wiktionary's labels quoted in front of it). Vulgar, obscene, offensive and derogatory senses are kept, after the
  others, and slang senses in Wiktionary's order (common slang is a normal meaning), each with a label in front:
  Wiktionary's own, or the word of its tag where its label does not name it ("(vulgar)", German "(vulgär)",
  "(obszön)", "(abwertend)", "(beleidigend)", "(diskriminierend)" for a slur (#799), "(Slang)"; owner, 2026-12-21, #783). Left
  out: German senses that describe rather than translate (more than four words), and "diminutive of …" senses of a
  lemma that has others.
- **`ru-words-wiktionary`.** The lemmas whose spelling no `ru-words` word has, and the homographs the export lacks
  (атла́с next to а́тлас), with their stress, part of speech, gender, animacy, aspect and partner, declension,
  conjugation and comparison in the `ru-words` shapes; no names, no inflected forms, no spelling the teacher review
  removed, no lemma whose every sense is labelled obsolete, archaic or dialectal (swear words, slurs and slang stay,
  #783), no participles. The build stops if one would repeat an export word.
- **`gaps.tsv`**: the words among the first 2,000 of each export file (the export lists each part of speech most
  frequent first) still without a meaning in a pair, with their meanings in the other language, and the lines the
  next review reads (surnames, mismatches, other parts of speech, homographs, alternative forms, German descriptions,
  diminutive-only words, added homographs).
- **Test data.** `server/tools/russianpacks/testdata/kaikki/` holds hand-made lines in the two extracts' formats
  (written for the tests, not copied from Wiktionary).
- **Teacher review.** The rules and their output on the test data were reviewed by agents acting as native Russian
  teachers (`server/tools/russianpacks/REVIEW.md`, round 4).
**Built: `ru-frequency` (R5a, #715)**

`go run ./tools/russianpacks frequency` builds it in the same `russian-packs` workflow, from the `ru-words` pack that
run builds (and `ru-words-wiktionary`, whose words count too) and FrequencyWords' `content/2018/ru/ru_full.txt` at commit `525f9b5` (its size and SHA-256 in
`server/tools/russianpacks/frequency-pin.json`; the build refuses another file). The pack keeps the list's CC BY-SA
4.0, ships its legal code as `LICENSE` and credits Hermit Dave's FrequencyWords (OpenSubtitles 2018) and OpenRussian.

- **What the build does.** Each listed form's count goes to the `ru-words` words it is a form of (headwords and every
  table form, without stress marks, ё kept). A form of several words counts for those with at least half the best
  one's evidence (the counts of the forms that are theirs alone) and for words with no other form (adverbs,
  particles), so уже is the adverb and not у́же of у́зкий. A form written with е that is no known form counts for its
  ё spelling when exactly one is known (еще → ещё); a known е form never moves (все stays apart from всё). Lower-case
  words win over capitalised ones (вера is the noun). Rows are the written and stressed form with the summed count, so
  the starter decks resolve them to `ru-words` entries; the counts are in each build's `REPORT-frequency.md`.
- **Teacher review.** Agents acting as native Russian teachers reviewed the Top 500 and the Top 2000 (not yet a
  person): `server/tools/russianpacks/frequency-stoplist.tsv` keeps names, dubbing forms of address, мат and slurs, and
  words that only borrowed another word's count out of the ranks, and makes some е-spelled forms count for nothing
  (чем, черт); `homograph-order.tsv` makes `ru-words` list the word a learner means first among words of one written
  form, which is the one a deck row or a level row resolves to (the verb стать, the adverb тут). Review in
  `server/tools/russianpacks/REVIEW.md`, "ru-frequency".
- **Test data.** `server/tools/russianpacks/testdata/frequency/ru_list.txt` is a hand-made twenty-line list in the
  same format (no upstream text).

**Built: `ru-levels` (R5b, #718)**

`go run ./tools/russianpacks levels` builds it in the same `russian-packs` workflow, from the `ru-words` pack that run
builds (and `ru-words-wiktionary`) and OpenRussian's levels and rank export (`words-levels.csv`, the asset of the
`data-2026-12-21` pre-release; its URL, size and SHA-256 and its `LICENSE`'s in
`server/tools/russianpacks/levels-pin.json`; the build refuses another file). Its name says what it is: **OpenRussian
levels (not official ТРКИ levels)**. The pack keeps OpenRussian's CC BY-SA 4.0, ships its legal code as `LICENSE` and
credits OpenRussian; its notice says the levels are not the official ТРКИ (TORFL) levels.

- **What the build does.** Each export row with a level names a `ru-words` word by its stressed form, converted as the
  words build converts it, or else by its written form when `ru-words` has one stressed form of it; a word named by
  several rows takes the lowest level. Rows that name no word (25: мем, вай-фай, names such as Ко́стя) are left out
  and listed in `REPORT-levels.md`. A level entry is the word's written and stressed form, so the server's level import
  (unchanged) resolves it like a deck row: to the first word of the written form (`homograph-order.tsv`), at the lowest
  level of its homographs.
- **Teacher review.** OpenRussian's A1 has 83 words, and basic words sit high (быть and кни́га at B1, молоко́ at B2,
  ёлка at C2). Agents acting as native Russian teachers (not yet a person) reviewed every A1–B1 word and the basic
  words of B2–C2 and of no level; `server/tools/russianpacks/levels-overrides.tsv` (370 lines) moves, places or takes
  out words (months, numbers, colours, family, home, food and city words to A1/A2; rare and military words up; four
  non-lemmas out). The export is never edited. Review in `server/tools/russianpacks/REVIEW.md`, "ru-levels".
- **Test data.** `server/tools/russianpacks/testdata/levels/` is a hand-made twenty-row export in the same format (no
  upstream rows), its pin and a stand-in `LICENSE`.

**Built: `ru-forms` (R3, #716)**

`server/tools/russianpacks forms` builds the form index in the same workflow, after `ru-words` and `ru-words-wiktionary`.

- **Input.** The `ru-words` and `ru-words-wiktionary` packs the build just wrote (every table cell: a form, its stress and its place in the
  table, written as OpenCorpora's grammemes, and the word itself where no cell gives it), and OpenCorpora's
  dictionary. opencorpora.org stopped serving `dict.opcorpora.xml` in 2026 (the site answers with a bare nginx page and
  both export files are 404, checked 2026-12-22, #822), so the workflow downloads the same dictionary as the PyPI package
  `pymorphy3-dicts-ru` 2.4.417150.4580142 compiled it (revision 417150, 391,778 lemmas, compiled 2022-01-08), its source
  archive pinned by URL, size and SHA-256 in `server/tools/russianpacks/opencorpora-pin.json`, with the CC BY-SA 3.0
  legal code (`creativecommons.org/licenses/by-sa/3.0/legalcode.txt`). The package's README reads: "License for Python
  code in this package is MIT. The data is licensed under Creative Commons Attribution-Share Alike
  <http://creativecommons.org/licenses/by-sa/3.0/>"; only the data is used. The build reads the compiled dictionary
  directly (`pymorphy.go`: its DAWG, paradigms and tags), and still reads `dict.opcorpora.xml` should the site serve it
  again. The revision, size and SHA-256 go into the summary, `REPORT-forms.md` and the pack's `ATTRIBUTION.md`; the
  release zip is what `remote-packs.tsv` pins.
- **Licence at pin time.** The build quotes the statement (the package README's, or OpenCorpora's downloads page's for
  the XML) in the report and the pack's credits and
  joins OpenCorpora only when it reads CC BY-SA 3.0 (a link to the licence or its name with the version); otherwise
  the pack holds the word packs' forms alone and the report says so (ruling R0.2). With OpenCorpora the pack is CC BY-SA
  4.0, its `LICENSE` holds both legal codes and its credit names OpenCorpora with CC BY-SA 3.0.
- **What the build does.** OpenCorpora's linked lemmas are joined as pymorphy2 joins them (a verb's finite forms,
  participles and gerunds under its infinitive; an adjective's short forms, comparatives and superlatives under its
  full form). pymorphy joined more link types when it compiled the dictionary (masculine and feminine surnames, aspect
  partners, a substantive's genders); every form's tag still carries its own lemma's grammemes, so the build splits a
  compiled paradigm where those change and files a lemma under another only as above (a verb form under the infinitive
  of its aspect). The split gives 391,838 lemmas for the 391,778 the dictionary has, and the hand-made test dictionary
  gives the same rows from its XML and from its compiled form. A root that is a finite verb form without an infinitive, a lemma that is not letters (abbreviations
  with dots) and a form the word packs give already (form, lemma and part of speech) are left out; proper names get
  their capital back; a pronoun-adjective (мой, весь) is filed as `other`, as OpenRussian files it. Nothing else is
  changed; the counts are in `REPORT-forms.md`.
- **Test data.** `server/tools/russianpacks/testdata/opencorpora/` is a hand-made file in OpenCorpora's XML format
  (thirteen lemmas written for the tests, not OpenCorpora's data) with stand-ins for the downloads page and the legal
  code; the real ones are only read by the workflow. `server/tools/russianpacks/testdata/pymorphy/` is that dictionary and
  a second hand-made one with the links pymorphy joins, compiled by pymorphy3's own compiler, in the package's archive
  layout with a stand-in README.

**Built: `ru-sentences-tatoeba-en`, `ru-sentences-tatoeba-de` (R6, #720)**

`server/tools/tatoeba russian` builds both in the same workflow, after `ru-forms`.

- **Input.** Tatoeba's per-language `rus`, `eng` and `deu` sentence files (`sentences_detailed` and, where Tatoeba has
  them, `sentences_CC0`), the `rus-eng` and `rus-deu` links (else the whole links file), and the whole export's tags,
  user languages and reviews (`users_sentences`), downloaded by the workflow on the day it builds, with each file's URL,
  size and SHA-256 in the summary. Tatoeba refreshes the files at fixed addresses, so the release zip is what
  `remote-packs.tsv` pins, as for OpenCorpora.
- **Licence at pin time.** The workflow saves Tatoeba's downloads page and terms of use (`licence-tatoeba-*.txt` in the
  report) and the build stops unless the downloads page states CC BY 2.0 FR; the lines that name a licence are quoted in
  the summary, `report-ru.txt` and each pack's `ATTRIBUTION.md`. Each sentence keeps its owner (`by`, `tby`) and its
  Tatoeba id, and `credits.tsv` lists them with each sentence's licence (CC0 1.0 where Tatoeba's CC0 list has the same
  id, language and text). The packs are CC BY 2.0 FR (some sentences CC0 1.0); the filing under words derives from
  `ru-forms` (CC BY-SA 4.0), as the zh and ja packs' readings derive from their dictionaries.
- **What the build does.** The filter of the Chinese and Japanese packs (`server/tools/tatoeba/rules.json`): no orphans,
  no sentence tagged unreliable or with a deny tag (Tatoeba's own `vulgar`, `offensive` …: an example is not the
  dictionary, whose words and meanings stay), no negatively reviewed one, no near duplicate, 4 to 200 characters, a
  translation of at most 200; then only sentences every word of which the form index knows (a name counts as known).
  Each word is filed under the `ru-words` (or `ru-words-wiktionary`) entry of its lemma by the entry key; a word that
  leads to several lemmas, a lemma with several entries of its part of speech (за́мок, замо́к) and a name are not filed.
  At most five sentences a word, shortest first. `report-ru.txt` counts every step.
- **Teacher review.** The sentences shown for the 1,500 most frequent words (`review-ru.tsv`) are reviewed by agents
  acting as native Russian teachers (`scripts/ru-sentence-review.mjs`, plan §4); the ones left out are in
  `server/tools/tatoeba/skip-ru.tsv` with the reason, never edited in Tatoeba's text. `REVIEW-ru.md` records the rounds;
  the first real round runs on the first workflow build, before the packs are pinned.
- **Test data.** `server/tools/tatoeba/testdata/russian/` holds hand-made files in Tatoeba's export formats and in the
  `ru-words` and `ru-forms` formats (written for the tests, not copied from Tatoeba, OpenRussian or OpenCorpora), and
  a stand-in for the downloads page.

**Sources** (plan §3; "Read" is the date a licence statement was read, from the source's own file where this
environment reaches it; the other hosts answer 403 to the cloud sessions and are read at pin time by the
`russian-packs` workflow or the owner's local session, which record what they read)

| Source | Use | Licence (as read) | URL | Read |
|---|---|---|---|---|
| **OpenRussian export** on GitHub, commit `50e210c4803237779cb562bc1abcea529066031c` (2021-08-09; CSVs of 2020-09-09: `nouns.csv` 8,378,501 bytes, `verbs.csv` 5,650,332, `adjectives.csv` 8,343,334, `others.csv` 344,444) | **Used**: `ru-words`, `openrussian-en`, `openrussian-de`, the first `ru-forms` | **CC BY-SA 4.0**: `LICENSE` is the CC BY-SA 4.0 legal code; README: "You can use the data quite freely, see the LICENSE file (Creative Commons Attribution Share Alike 4.0)". The README credits Wiktionary among its origins and Tatoeba for its sentences | https://github.com/Badestrand/russian-dictionary | 2026-12-20 |
| **OpenRussian levels (not official ТРКИ levels)**: OpenRussian's live database, TogetherDB `openrussian_public`, table `words` (columns `id`, `bare`, `accented`, `rank`, `level`; 90,586 rows, 5,321 with a level; exported 2026-12-21, `words-levels.csv` as an asset of the `data-2026-12-21` pre-release (not in git), 4,921,364 bytes, SHA-256 `5ac61b7673c5a8deef2767dd4671a87aeb8df52d3eb0a700ac4d852dee9412eb`, pinned in `server/tools/russianpacks/levels-pin.json`) | **Used**: rank and A1–C2 levels for `ru-levels` (not in the GitHub export) | **CC BY-SA 4.0**: openrussian.org's "Dictionary data" page links this database and says "Please note that all data is licensed under the CC BY-SA license" (no version); the version is the publisher's repository's (README and `LICENSE` above; owner, 2026-12-21), and CC BY-SA 2.0–3.0 allow adaptations under a later version. The README's own link (`russian3`) no longer loads. Details: the folder's `README.md` | https://app.togetherdb.com/db/fwoedz5fvtwvq03v/openrussian_public/words, https://openrussian.org/dictionary-data | 2026-12-21 |
| **FrequencyWords**, commit `525f9b560de45753a5ea01069454e72e9aa541c6` (2022-02-07), `content/2018/ru/ru_full.txt` (28,999,417 bytes, blob `30ab2d6397e9df9dcf8cf16b9e82355cd9a039bd`) | **Used**: `ru-frequency` (OpenSubtitles 2018) | README: "MIT License for code. CC-by-sa-4.0 for content." (`LICENSE` is the MIT text, for the code) | https://github.com/hermitdave/FrequencyWords | 2026-12-20 |
| **OpenCorpora** dictionary (`dict.opcorpora.xml`) | **Used**: `ru-forms` (≈400k lemmas, ≈5M forms with grammemes) | CC BY-SA 3.0 as the project states it (owner, 2026-12-20, #706); which 3.0 (Unported or a port) to be read on the downloads page at pin time. The engine's GitHub repository is GPL-2.0 (`LICENSE`, read 2026-12-20); that covers its code, not the dictionary | https://opencorpora.org/?page=downloads | to be read at pin time |
| **English Wiktionary** via kaikki.org (wiktextract JSONL) | **Used**: `ru-words-wiktionary`, `enwiktionary-ru-en`, the stress fill-in of `ru-words` | CC BY-SA 4.0 and GFDL (Wiktionary's text, as for `wiktionary-pitch`); wiktextract's code is MIT (its README, read 2026-12-20); kaikki.org's own statement to be read at pin time | https://kaikki.org/dictionary/Russian/ | read by the `russian-packs` workflow at each download (Wiktionary's licence page must name CC BY-SA) |
| **German Wiktionary** via kaikki.org | **Used**: `dewiktionary-ru-de` (German meanings), fill-ins for `ru-words-wiktionary` and the stress of `ru-words` | CC BY-SA 4.0 (German Wiktionary contributors, as recorded for `dewiktionary-hr`) | https://kaikki.org/dewiktionary/Russisch/ | read by the `russian-packs` workflow at each download (the same check) |
| **Wikimedia dumps** (the #558 reader) | Fallback only, if kaikki.org lacks a field; not needed by R4 so far (the plan's ruling R4.8) | CC BY-SA 4.0 / GFDL | https://dumps.wikimedia.org/enwiktionary/ | to be read at pin time |
| **Tatoeba** per-language exports (`rus`, `eng`, `deu` and the links) and the export's tags, user languages and reviews | **Used**: `ru-sentences-tatoeba-en`, `ru-sentences-tatoeba-de` | CC BY 2.0 FR, some sentences CC0 1.0 (as recorded in "Example sentences (Tatoeba)", read 2026-11-25) | https://tatoeba.org/en/downloads | read by the `russian-packs` workflow at each download (the downloads page must state CC BY 2.0 FR) |
| **Lingua Libre / Wikimedia Commons** | **Used, local only**: `commons-audio-ru` | Per file; only files whose licence fits are kept | https://lingualibre.org | per file, at build time |
| **FreeDict** deu-rus / rus-deu | **Not used** (not planned on, owner decision 3) | Not read: freedict.org answers 403 to the cloud, and the hand-maintained source repository (`github.com/freedict/fd-dictionaries`, read at `5bdceeac8d0dba3298c1bebe734f60d54dad30f7`, 2026-07-05) has no deu-rus or rus-deu (only jpn-rus); the plan's Appendix A.4 reads the release's TEI header locally | https://freedict.org/downloads/ | to be read locally |
| **Silero TTS** | **Not used** (non-commercial licence; Russian speaks with the Piper voices instead) | `LICENSE` is CC BY-NC-SA 4.0 (non-commercial: not usable); the README, read at `e382298387332f2bf461fe6eadfde99104611b0c`, says all models are under it "except for the `base` cis-tts models, which are under MIT" (`LICENSE_CIS`). Those `v5_cis_base` models cover Russian and expect stress marks in the text; their training data's licence is not stated. Not needed: Russian speaks with the Piper voices | https://github.com/snakers4/silero-models | 2026-12-20 |
| **Piper** Russian voices | **Used**: `piper-ru-denis`, `piper-ru-natasha` (fetched on demand, see "Speech packs"); `irina` and `ruslan` rejected | denis CC0, natasha CC BY 4.0 (SOVA TTS), each with its base model's licence (MODEL_CARD at commit `6f75de49`, read 2026-12-24); espeak-ng GPL-3.0, fine since the code is AGPL (PR 964) | https://huggingface.co/rhasspy/piper-voices | 2026-12-24 |
| **Zaliznyak's grammatical dictionary** | **Rejected** | Copyright; no open licence | — | — |
| **Multitran, ABBYY Lingvo, dict.cc, PONS** | **Rejected** | Proprietary terms; no data licence | — | — |
| **TORFL/ТРКИ official lexical minimums** | **Rejected** (levels come from OpenRussian or a project estimate) | Published books, copyrighted; nothing is reproduced, and level labels never claim to be ТРКИ's | — | — |
| **RNC frequency dictionary (Lyashevskaya and Sharoff, 2009), Sharoff's frequency lists** | **Rejected** (FrequencyWords instead) | No reuse licence stated (unclear licence: never bundled) | — | — |

**Rulings (R0, 2026-12-20)**

1. **Pin gloss for language-only packs is `-`.** `remote-packs.tsv` has one gloss column, where `-` means English; a
   pack with no meanings is written `-` too, so `datapacks fetch --languages ru` and the seed choice always bring the
   shared packs with the language, whatever meaning languages are chosen. German packs (`openrussian-de`,
   `dewiktionary-ru-de`, `ru-sentences-tatoeba-de`) state `"glossLanguage": "de"` and pin `de`, so they come only with
   German meanings. Reason: the existing column already gives that behaviour; no format change.
2. **`ru-forms` is CC BY-SA 4.0.** It joins OpenRussian (CC BY-SA 4.0) and OpenCorpora (CC BY-SA 3.0). CC BY-SA 3.0
   lets an adaptation be shared under a later version with the same licence elements (its section 4(b)), and 4.0
   does not allow 3.0, so the joined pack is CC BY-SA 4.0; its `ATTRIBUTION.md` and notice credit OpenCorpora under
   CC BY-SA 3.0 with a link, and `LICENSE` carries both legal codes. If OpenCorpora's statement at pin time is not
   CC BY-SA, R3 ships the OpenRussian forms alone and reports it. Reason: one pack per job (the lemmatiser reads one
   index), and `LICENSING.md`'s "keeps its source's version" read for a pack with two sources.
3. **Sentence packs follow the one-pair rule too.** `ru-sentences-tatoeba-de` states `"glossLanguage": "de"` (the
   German translations are its meaning language); `de-sentences-tatoeba-hr` (`hr`) and `de-sentences-tatoeba-en`
   (`en`) state theirs since the German pair was split by translation language.

## Portuguese (European)

European Portuguese (Portugal) as a study language with English and German meanings: the plan is
`docs/superpowers/plans/2026-12-20-portuguese-plan.md` (its §3 is the survey this section records, §4 the rules). The
variety taught is Portugal's, spelled by the 1990 agreement as Portugal applies it; Brazilian words, senses and spellings
are labelled, never taught as the norm (owner, 2026-12-20). Every licence is read again from the source's own page when
it is pinned, and the pin, the pack's `LICENSE`, `ATTRIBUTION.md` and manifest notice say what it read. Unclear-licence
data is never bundled. The two rules of the Russian packs apply (owner decisions 2 and 3): **one language pair per
dictionary pack** (pt→en or pt→de, sentence packs one translation language each) and **shared data in language-only
packs** (`pt-*`: headword, part of speech, gender, IPA, tables, variety labels, forms, frequency, levels), which no
meaning pack repeats. The meaning packs attach to their words by the `pt-words` entry key (`<word>|<part of
speech>`, `|2` for a second homograph: sede "thirst" and sede "seat" are `sede|noun` and `sede|noun|2`), which holds no
IPA.

`node scripts/check-sources.mjs` holds the packs to this (rule m, `PORTUGUESE_PACKS`, rule l's checks for `"language":
"pt"`): the docs may name them before they exist; once a pack with `"language": "pt"` is under `plugins/data` or pinned
in `remote-packs.tsv`, it must be declared there with its kind, its manifest has no `glossLanguage` (language-only and
English packs) or exactly `de` (German packs), its pin row says language `pt` and gloss `-` or `de`, its licence keeps
the one below, and a local-only pack is never pinned.

**Planned packs**

| Pack | Kind (pin gloss) | Provides | License | Upstream | Item |
|---|---|---|---|---|---|
| **Portuguese words** (`pt-words`) | language-only (`-`) | One entry per Portuguese word: the European (AO1990) headword, part of speech, gender, plural and feminine forms, conjugation tables, the IPA of Portugal (reading type `ipa`), the attrs `variety` (PT, BR, pre1990) and `spelling` (another spelling's pt-PT headword) | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org extracts of English Wiktionary (`kaikki.org/dictionary/Portuguese/`) and German Wiktionary (`kaikki.org/dewiktionary/Portugiesisch/`) | P2 #736 (built, see below) |
| **Wiktionary, English meanings** (`enwiktionary-pt-en`) | pt→en (`-`) | The English meanings of the `pt-words` words, Portugal's and common senses first, Brazil-only ones last and labelled; a word with none takes the English words whose translation table lists it (P4) | CC BY-SA 4.0 (English Wiktionary contributors) | kaikki.org, English Wiktionary (`kaikki.org/dictionary/Portuguese/`; the fill-in: `kaikki.org/dictionary/English/`) | P2 #736, P4 #742 |
| **Wiktionary, German meanings** (`dewiktionary-pt-de`) | pt→de (`de`) | The German meanings of the `pt-words` words, the same way; a word with none takes the German words whose translation table lists it (the inverted translation tables of German Wiktionary's German entries, "from the German word's translations", P4) | CC BY-SA 4.0 (German Wiktionary contributors) | kaikki.org, German Wiktionary (`kaikki.org/dewiktionary/Portugiesisch/`; the fill-in: `kaikki.org/dewiktionary/Deutsch/`) | P2 #736, P4 #742 |
| **Portuguese word forms** (`pt-forms`) | language-only (`-`) | The form index (form → lemma, grammemes): the conjugation and declension tables of `pt-words` (both Wiktionaries), English Wiktionary's pages of inflected forms and diminutives, the parts of each contraction; the past participle's feminine and plural written by the builder | CC BY-SA 4.0 (Wiktionary contributors) | same | P3 #741 (built by `portuguesepacks build`, see below) |
| **Portuguese clitic rules** (`pt-lemma`) | project (`-`) | The rules that take *chama-se*, *dar-lhe-ei* back to their verb | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | P3 #741 (bundled: `plugins/data/pt-lemma`; reviewed by agents acting as native European Portuguese teachers, `REVIEW.md`) |
| **Portuguese word frequency (subtitles)** (`pt-frequency`) | language-only (`-`) | Frequency ranks of dictionary forms (the Top 500/1000/2000 decks skip `BR` and `pre1990` entries) | CC BY-SA 4.0 (FrequencyWords content, Hermit Dave; OpenSubtitles 2018) | `github.com/hermitdave/FrequencyWords`, `content/2018/pt/pt_full.txt` | P5a #737 (built, see below) |
| **Portuguese levels (estimated)** (`pt-levels`) | language-only (`-`) | Estimated A1–B2 word lists, labelled "estimated, not the official Camões / CAPLE levels" | CC BY-SA 4.0 (derived from `pt-frequency`) | the frequency list and the teacher placement | P5b #743 (built, see below) |
| **Portuguese word families** (`pt-families`) | language-only (`-`) | Which Portuguese word is made from which, for the word family on the entry page (links from Wiktionary's etymologies, derivation meanings and "Derived terms") | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org's extract of English Wiktionary (`server/tools/familypacks`, the `family-packs` workflow; pinned, `data-2026-12-24`) | word families |
| **Portuguese sayings** (`pt-sayings`) | language-only (`-`) | Proverbs and idioms with their meanings, what they say word for word, examples and origin, for the Sayings page and the entry page | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org's extract of English Wiktionary (`server/tools/sayingpacks`, the `saying-packs` workflow; pinned, `data-2026-12-25`) | sayings |
| **Portuguese words that go together** (`pt-collocations`) | language-only (`-`) | Words that go together: typical two- to four-word phrases of a word with its partner, for the entry page and the collocation drill | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org's extract of English Wiktionary (`server/tools/collocationpacks`, the `collocation-packs` workflow; pinned, `data-2026-12-29`) | collocations |
| **Tatoeba sentences, English** (`pt-sentences-tatoeba-en`) | sentences, en (`-`) | European Portuguese sentences with an English translation (variety-filtered) | CC BY 2.0 FR (Tatoeba; some CC0 1.0); the filing CC BY-SA 4.0 | `downloads.tatoeba.org/exports/per_language/` (`por`, `eng`, `por-eng_links`), the export's tags, user languages and reviews | P6 #744 (built, see below) |
| **Tatoeba sentences, German** (`pt-sentences-tatoeba-de`) | sentences, de (`de`) | The same with a German translation | CC BY 2.0 FR (Tatoeba; some CC0 1.0); the filing CC BY-SA 4.0 | same (`por`, `deu`, `por-deu_links`) | P6 #744 (built, see below) |
| **Portuguese grammar** (`pt-grammar`) | project, English | Grammar lessons ≈ A1–B1 and the sounds-and-spelling lessons, explained in English | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | P14 #740, P10 #738 |
| **Portuguese grammar in German** (`pt-grammar-de`) | project, German (`de`) | The same explained in German | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | P14 #740, P10 #738 |
| **Portuguese grammar in Croatian** (`pt-grammar-hr`) | project, Croatian (`hr`) | The same lessons and Portuguese examples explained in Croatian (`translationOf` `pt-grammar`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | `REVIEW.md` |
| **Portuguese grammar in Spanish** (`pt-grammar-es`) | project, Spanish (`es`) | The same lessons and Portuguese examples explained in Spanish (`translationOf` `pt-grammar`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | `REVIEW.md` |
| **Portuguese grammar in French** (`pt-grammar-fr`) | project, French (`fr`) | The same lessons and Portuguese examples explained in French (`translationOf` `pt-grammar`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | `REVIEW.md` |
| **Portuguese grammar in Italian** (`pt-grammar-it`) | project, Italian (`it`) | The same lessons and Portuguese examples explained in Italian (`translationOf` `pt-grammar`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | `REVIEW.md` |
| **Portuguese grammar in Russian** (`pt-grammar-ru`) | project, Russian (`ru`) | The same lessons and Portuguese examples explained in Russian (`translationOf` `pt-grammar`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | `REVIEW.md` |
| **Portuguese grammar in Chinese** (`pt-grammar-zh`) | project, Chinese (`zh`) | The same lessons and Portuguese examples explained in Chinese (`translationOf` `pt-grammar`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | `REVIEW.md` |
| **Portuguese grammar in Japanese** (`pt-grammar-ja`) | project, Japanese (`ja`) | The same lessons and Portuguese examples explained in Japanese (`translationOf` `pt-grammar`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | `REVIEW.md` |
| **Portuguese grammar in Korean** (`pt-grammar-ko`) | project, Korean (`ko`) | The same lessons and Portuguese examples explained in Korean (`translationOf` `pt-grammar`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | `REVIEW.md` |
| **Portuguese course** (`pt-course`) | project | The course ≈ A1–B1 with its sounds-and-spelling start; titles, notes and text translations in English and German | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; reviewed by agents acting as native-speaker teachers and native German editors, not yet by a person | P16 #749 (bundled) |
| **Travel Portuguese (Portugal)** (`pt-travel`, committed in `plugins/data/pt-travel`) | project | A specialised travel course beside `pt-course`: 12 units from the airport to complaints, with local tips for Portugal, its own words looked up in the installed Portuguese dictionary, sentences to build and dialogues with English and German translations; written by an AI model, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | specialised course (bundled) |
| **Portuguese culture** (`pt-culture`, committed in `plugins/data/pt-culture`) | project | A specialised culture course beside `pt-course`: 12 units on people, everyday life and the country of Portugal, its own words looked up in the installed Portuguese dictionary, sentences to build and reading texts with English and German translations; written by an AI model, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | specialised course (bundled) |
| **Portuguese phrasebook** (`pt-phrasebook`, committed in `plugins/data/pt-phrasebook`) | project | About 300 travel phrases in 14 situations for the Phrasebook page, each with its English and German translation, from the travel course's phrases and new ones; written by an AI model, reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | phrasebook (bundled) |
| **Portuguese forms of address and paperwork** (`pt-paperwork`, committed in `plugins/data/pt-paperwork`) | project | A specialised culture course beside `pt-course`: 12 units on tu, você and o senhor, letters, and the offices, papers and contracts of everyday life in Portugal, its own words looked up in the installed Portuguese dictionary, sentences to build and reading texts with English and German translations; written by an AI model, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | specialised course (bundled) |
| **Portuguese theme decks** (`pt-decks`) | project | Eight decks of `pt-words` entries by key: survival words and phrases, numbers and time, family, food and drink and the café, Portugal and Brazil (61 pairs), forms of address, false friends for English and for German speakers; their pronunciation and meanings come from the installed Wiktionary packs, with these words' meanings corrected in `server/tools/portuguesepacks/gloss-overrides.tsv` | CC BY-SA 4.0 (qinqin contributors; the selection, titles and notes) | written for qinqin | P17 #750 (bundled: `plugins/data/pt-decks`; reviewed by agents acting as native European Portuguese teachers and native German and English speakers, `REVIEW.md`) |
| **Lingua Libre recordings** (`commons-audio-pt`) | local-only | Word recordings by speakers from Portugal, each file's licence checked; never in git or a release | per file (as Commons states each) | `lingualibre.org`, `commons.wikimedia.org` | P18 #751 |

**Built: `pt-words`, `enwiktionary-pt-en`, `dewiktionary-pt-de` (P2, #736)**

`server/tools/portuguesepacks` builds the three packs in the `portuguese-packs` workflow; they become remote packs once
a maintainer uploads the zips and pins them in `plugins/data/remote-packs.tsv` (`docs/wiki/Data-and-licences.md`,
"Portuguese").

- **Input.** kaikki.org's wiktextract extracts of English Wiktionary's and German Wiktionary's Portuguese entries,
  downloaded by the workflow, which writes each file's URL, size and SHA-256 and kaikki.org's own text about the data
  (its licence statement) into the run's summary and stops when that text names no CC BY-SA licence; the build writes
  the URL, size and SHA-256 into every pack's `ATTRIBUTION.md`. The packs keep CC BY-SA 4.0 (Wiktionary's text is CC
  BY-SA 4.0 and GFDL; the CC BY-SA licence is used), ship its legal code as `LICENSE` and credit the Wiktionaries'
  contributors and kaikki.org. wiktextract's code is MIT and is not shipped.
- **What the build does.** English Wiktionary first, German Wiktionary adding the words it lacks and German meanings. It
  keeps the IPA labelled Portugal ({{pt-IPA}}; the phonetic transcription when given, regional ones and Brazil's left
  out), makes the European spelling the headword where English Wiktionary files a word under its Brazilian spelling
  (*económico* for *econômico*, *facto* for *fato* "fact", *ténis*, *contacto*, *bebé*), gives other spellings an entry
  with `variety` BR or pre1990 and `spelling` naming the headword and one line of meaning naming it ("Brazilian
  spelling of económico", "former spelling of ação (before the 1990 spelling reform)", "obsolete spelling of
  farmácia", and their German: the only text qinqin writes in these packs), labels a whole word Portugal-only or
  Brazil-only when all its senses are, puts Brazil-only senses last with their label ("(Brazil) …", "(Brasilien,
  abwertend) …"), and reads the gender, plural, feminine forms and the conjugation tables (ten tenses, both
  imperatives, the gerund, the participle; Portugal's form where the tables give both, *falámos*, *aceite*). Nothing
  else is rewritten; senses over 300 characters are left out, not cut. The counts are in each build's `REPORT.md`.
- **Teacher review.** Fixes of variety labels and spelling links are read from
  `server/tools/portuguesepacks/variety-overrides.tsv` (about a hundred lines: double spellings such as *setor/sector*
  and *caráter/carácter*, Brazilian spellings such as *contato*, *recepção*, *género/gênero*, Brazilian numerals such
  as *dezesseis*, spellings from before 1990 such as *actual*, *pêra*, *fim-de-semana*), of meanings from
  `gloss-overrides.tsv`, of the IPA of Portugal from `ipa-overrides.tsv` (a handful of words whose Wiktionary
  transcription is not Portugal's, such as *camião*) and of a noun's gender, plural and number from `grammar-overrides.tsv`
  (a handful whose Wiktionary head gives Brazil's or a rare one, such as *wok*, or no number for a plural-only noun such as *óculos*), the review in `REVIEW.md` beside them; the extracts are never
  edited. Each build writes `review-sample.tsv` (every word with a variety or a
  spelling link, every homograph, then the words with the most meanings, 300 lines) for the teachers' review of the
  real data.
- **Test data.** `server/tools/portuguesepacks/testdata/` holds hand-written stand-ins for both extracts (about fifty
  English and twenty-five German entries in wiktextract's schemas, written for the tests in Wiktionary's style, not
  copied from it; CC BY-SA 4.0, qinqin contributors).

**Built: `pt-frequency` (P5a, #737)**

- **Input.** FrequencyWords' `pt_full.txt` at the commit below, size and SHA-256 in `server/tools/ptfrequency/pin.json`
  (the build refuses another file), and the `pt-words` pack (P2, #736) for the words and their tables.
- **What the build does.** It adds each listed form's count to every `pt-words` word it is a form of (headword or a form
  of its tables); a spelling from before the 1990 agreement counts for today's word (`lang.CurrentSpellings`: óptimo,
  acção; and `spellings.tsv` for the dropped accents and hyphens: pára, vêem, hei-de); a verb with clitic pronouns counts
  for the verb (deixa-me, fazê-lo, dar-lhe-ei) as the `pt-lemma` clitic rules read it, and with `--forms` every form of
  the `pt-forms` index counts too (P3, #741). Names, subtitle noise and the
  strongest obscenities take no count (`stoplist.tsv`), and Brazilian-only words the dictionary does not yet mark take
  none either (`brazilian.tsv`); words `pt-words` marks Brazilian keep their rank, and the Top decks skip them (contract
  `frequency/starter-variety.json`). The list is never edited; the counts are in each build's `REPORT-frequency.md`.
- **Teacher review.** The stoplist, the spellings and the Brazilian list were reviewed by agents acting as native European
  Portuguese teachers, not yet by a person (`server/tools/ptfrequency/REVIEW.md`).

**Built: `pt-forms` (P3, #741), and the bundled `pt-lemma`**

- **`pt-forms`** is written by the same `portuguesepacks build`, from what pt-words holds and the same extract: every
  form of pt-words' conjugation, grammar and comparison tables with its lemma, part of speech and the project's
  grammemes (`docs/contracts/lemma/README.md`, "Portuguese grammemes"), the feminine and plural of each past participle
  (written by the builder from the masculine singular: *falado* gives *falada*, *falados*, *faladas*), the parts of each
  contraction (*do*: *de* + *o*, from the grammar's `parts`), and English Wiktionary's pages of an inflected form, which
  make no entry of pt-words (*minha*: feminine singular of *meu*; *casinha*: diminutive of *casa*). Left out: the
  tables of an entry that is only an obsolete form of another word (*far*), and a verb's form that is another part of
  speech's word when FrequencyWords' pinned list (the list pt-frequency is built from; read only for this choice) counts the
  verb's own forms under a hundredth of that form (*aquela* of *aquelar*). CC BY-SA 4.0 like its sources; the counts
  are in `REPORT.md` ("pt-forms"). It is a remote pack once pinned.
- **`pt-lemma`** (`plugins/data/pt-lemma`, bundled, CC BY-SA 4.0, "qinqin contributors") is the clitic rule table qinqin
  writes (`server/tools/portuguesepacks/clitics.go`): no third-party text. Reviewed by agents acting as native European
  Portuguese teachers (`plugins/data/pt-lemma/REVIEW.md`), not yet by a person.

**Built: `pt-levels` (P5b, #743)**

- **Input.** The `pt-frequency` pack (its ranks), the `pt-words` pack (its `variety` attrs) and the teachers'
  placements, `server/tools/ptfrequency/levels-placements.tsv`; built by `go run ./tools/ptfrequency levels` in the
  `portuguese-packs` workflow, right after `pt-frequency`.
- **What the build does.** Four levels, named "≈ A1" to "≈ B2", in a pack named "Portuguese levels, estimated (not
  official Camões levels)", whose notice says "not the official Camões / CAPLE levels". A1 and A2 are exactly the
  words the teachers placed (about 500 and 770, theme by theme, from a frequency-ranked candidate list of the pinned
  FrequencyWords list); B1 and B2 take their placed words and then the most frequent remaining taught words of
  `pt-frequency`, up to 1,300 and 2,000 words. A word `pt-words` marks only as Brazilian (`BR`) or as a spelling from
  before 1990 (`pre1990`), or one in `brazilian.tsv`, never gets a level: a placement naming one is refused and
  reported in `REPORT-levels.md`. A `-` line keeps a word out of the level decks only; it stays in the dictionary.
  The Camões, CAPLE, QuaREPE and *Português Fundamental* lists were not consulted or reproduced.
- **Licence.** CC BY-SA 4.0: the frequency ranks are FrequencyWords' content (CC BY-SA 4.0); the placements are
  written for qinqin (CC BY-SA 4.0, compatible).
- **Teacher review.** Placed and reviewed by agents acting as native European Portuguese teachers (two teachers and an
  adjudicator, two rounds), not yet by a person (`server/tools/ptfrequency/REVIEW.md`, "pt-levels").

**Built: `pt-sentences-tatoeba-en`, `pt-sentences-tatoeba-de` (P6, #744)**

`server/tools/tatoeba portuguese` builds both in the `portuguese-packs` workflow, after `pt-forms`, the way
`server/tools/tatoeba russian` builds the Russian ones (above).

- **Input.** Tatoeba's per-language `por`, `eng` and `deu` sentence files (`sentences_detailed` and, where Tatoeba has
  them, `sentences_CC0`), the `por-eng` and `por-deu` links (else the whole links file), and the whole export's tags,
  user languages and reviews, downloaded by the workflow on the day it builds, with each file's URL, size and SHA-256
  in the summary; `pt-words`, `pt-forms` and the clitic rules of `pt-lemma`.
- **Licence at pin time.** As for the Russian packs: the build stops unless Tatoeba's downloads page, read that day,
  states CC BY 2.0 FR; each sentence keeps its owner and Tatoeba id, and `credits.tsv` lists every sentence with its
  licence (CC0 1.0 where Tatoeba's CC0 list has it). The filing under words derives from `pt-forms` (CC BY-SA 4.0).
- **What the build does.** The shared filter of `rules.json`, then only sentences every word of which `pt-forms` (or a
  `pt-words` headword, or a clitic form such as *chama-se*) knows. Each word is filed under its `pt-words` entry; a
  word that leads to several lemmas is not filed, except that a verb form spelled like another word (*como*, *gosto*,
  *casa*) is told by the word before it, agreeing in gender, number or person (*a casa*, *ele casa*), and is otherwise
  not filed. At most five sentences a word: first those without a usage less common in Portugal (*você*, *em um*,
  *colocar*: the teachers' `rankLower` phrases), then the shortest.
- **Variety filter.** Tatoeba has one code (`por`) for both varieties and most of it is Brazilian. A sentence is
  dropped when it is tagged Brazilian Portuguese or shows a marker: a word all of whose `pt-words` entries are
  Brazilian or spelled before 1990 (or on the teachers' lists of Brazilian words and of spellings from before 1990,
  such as *recepção*), or written without its accent (*taxi*), the progressive with a gerund (*estou falando*), an
  object pronoun before the verb at the start of a sentence (*Me diga*, *Eu te amo*, *As coisas se acalmaram*), or one
  of the teachers' phrases (*de fato*, *todo mundo*, *café da manhã*). A name (*Van Buren*, *Oscar Wilde*) is no marker
  by the dictionary's labels. A sentence tagged European Portuguese is kept unless it spells a word the pre-1990 way
  or without its accent. Words with a Brazilian meaning (*fato*, *propina*, *rapariga*) get no
  example until the teachers have read their sentences. The rules are the teachers' (`server/tools/tatoeba/
  REVIEW-pt.md`); `report-pt.txt` counts every step, `variety-pt.tsv` lists every sentence dropped.
- **Teacher review.** The sentences shown for the 1,500 most frequent words (`review-pt.tsv`) are reviewed by agents
  acting as native European Portuguese teachers (`scripts/pt-sentence-review.mjs`); the ones left out are in
  `server/tools/tatoeba/skip-pt.tsv` with the reason, never edited in Tatoeba's text. Before the first release the
  teachers also read `check-pt.tsv` (the words and phrases that drop most, a sample of kept and dropped sentences).
  Reviewed by agents, not yet by a person.

**Sources** (plan §3; kaikki.org, dumps.wikimedia.org, pt.wiktionary.org, tatoeba.org, linguateca.pt and the other
Portuguese hosts answer 403 to the cloud sessions and are read at pin time by the `portuguese-packs` workflow or the
owner's local session, which record what they read)

| Source | Use | Licence (as read) | URL | Read |
|---|---|---|---|---|
| **English Wiktionary** via kaikki.org (wiktextract JSONL) | **Used**: `pt-words`, `enwiktionary-pt-en` (headwords, labels Brazil/Portugal per sense, alternative and pre-reform spellings, {{pt-IPA}} for Portugal, tables) | CC BY-SA 4.0 and GFDL (Wiktionary's text); wiktextract's code MIT; kaikki.org's own statement read at pin time | https://kaikki.org/dictionary/Portuguese/ | at pin time: the licence from `Wiktionary:Copyrights`, kaikki.org's page text beside it (workflow summary and report, #830) |
| **German Wiktionary** via kaikki.org | **Used**: `dewiktionary-pt-de`, words `pt-words` lacks | CC BY-SA 4.0 (German Wiktionary contributors, as for `dewiktionary-hr`) | https://kaikki.org/dewiktionary/Portugiesisch/ | at pin time: the licence from `Wiktionary:Lizenzbestimmungen`, kaikki.org's page text beside it (workflow summary and report, #830) |
| **Portuguese Wiktionary** | Fallback only (Appendix A.2 of the plan) | CC BY-SA 4.0 / GFDL | https://pt.wiktionary.org | to be read at pin time |
| **FrequencyWords**, commit `525f9b560de45753a5ea01069454e72e9aa541c6` (2022-02-07), `content/2018/pt/pt_full.txt` (9,531,379 bytes, SHA-256 `21ac5ba5840001d522f2a7b91cc7cd0b25d24a8dcea3ecf997277662859b8f2f`) | **Used**: `pt-frequency` (OpenSubtitles 2018). European, not Brazilian (comboio 14,127 vs trem 1,824; telemóvel 22,142 vs celular 1,536 on the full list; `pt_br` is the Brazilian list); mixed pre- and post-1990 spelling (óptimo 69,875, ótimo 19,343) | README: "MIT License for code. CC-by-sa-4.0 for content." | https://github.com/hermitdave/FrequencyWords | 2026-12-20 |
| **Tatoeba** (`por`, `eng`, `deu`, links, tags) | **Used**: the two sentence packs, filtered for European Portuguese | CC BY 2.0 FR, some sentences CC0 1.0 | https://tatoeba.org/en/downloads | read by the `portuguese-packs` workflow at each download (the build stops unless it states CC BY 2.0 FR) |
| **Lingua Libre / Wikimedia Commons** | **Used, local only**: `commons-audio-pt`, speakers from Portugal only | Per file | https://lingualibre.org | per file, at build time |
| **OpenWordnet-PT** | Not planned (synset-level, Brazilian-leaning) | CC BY 4.0 (`LICENSE`, read 2026-12-20); built on Princeton WordNet 3.0 | https://github.com/own-pt/openWordnet-PT | 2026-12-20 |
| **MorphoBr** | **Rejected** (the plan's ruling 8.3): Apache 2.0 file, but derived from DELAF-PB (LGPLLR) and FreeLing's dictionary (AGPL); the chain is unclear | — | https://github.com/LR-POR/MorphoBr | 2026-12-20 |
| **DELAF-PB / Unitex-PB**, **LABEL-LEX**, **CETEMPúblico / Linguateca**, **Dicionário Aberto**, **FreeDict** por-eng/por-deu | Not used or not planned; licences to be read locally (the plan's Appendix A.4) | LGPLLR (DELAF-PB); the others not read | — | to be read locally |
| **Piper** pt_PT voice `tugão` | **Used**: `piper-pt-tugao` (fetched on demand, see "Speech packs") | CC0 recordings, `hifi_tts_92` base CC BY 4.0 (MODEL_CARD at commit `6f75de49`, read 2026-12-24) | https://huggingface.co/rhasspy/piper-voices | 2026-12-24 |
| **Camões I.P. / QuaREPE / Português Fundamental** level lists | **Rejected**: copyrighted reference works, nothing reproduced; level labels never claim to be official | — | — | — |
| **Priberam, Infopédia, Michaelis, Aulete, Houaiss, VOP/MorDebe, dict.cc, PONS, Linguee, machine translation** | **Rejected**: proprietary or no data licence | — | — | — |

## Korean

Korean as a study language with English meanings (German meanings written by an AI, Spanish from the same dictionary):
the plan is `docs/superpowers/plans/2026-12-22-korean-plan.md` (#209; its §3 is the survey this section records). The
standard taught is South Korea's (표준어, 한글 맞춤법). **Bundled (committed):** `ko-lemma` (`plugins/data/ko-lemma`, K3), the Hanja packs `ko-hanja-chars` and `ko-hanja` (K9), the grammar packs `ko-grammar`, `ko-grammar-de` (K14, above), `ko-grammar-hr`, `ko-grammar-ja`, `ko-grammar-zh`, `ko-grammar-es` and `ko-grammar-ru`, the theme decks `ko-decks` (`plugins/data/ko-decks`, K17) and the course `ko-course` (`plugins/data/ko-course`, K16, above) and the practice exams `ko-exam-topik1` (`plugins/data/ko-exam-topik1`, "Korean practice exam (≈ TOPIK I)" above) and `ko-exam-topik2` (`plugins/data/ko-exam-topik2`, "Korean practice exam (≈ TOPIK II)" above). **Remote packs** (pinned in `plugins/data/remote-packs.tsv`, data release `data-2026-12-23`): `ko-words`, `krdict-en`, `krdict-es`, `ko-words-wiktionary`, `enwiktionary-ko-en`, `ko-frequency`, `ko-levels`, `ko-sentences-tatoeba-en` and `ko-sentences-tatoeba-de`, and the AI German meanings `ko-de-ai` (data release `data-2026-12-24`, like the refreshed `krdict-en` and `krdict-es`). The rows below are the
packs and their licences as read on 2026-12-22; every licence is read again from the source's own page when it is
pinned, and the pin, the pack's `LICENSE`, `ATTRIBUTION.md` and manifest notice say what it read. The rules of the
Russian and Portuguese packs apply: **one language pair per dictionary pack** (ko→en, ko→es or ko→de; sentence packs one
translation language each) and **shared data in language-only packs** (`ko-*`: headword, part of speech, standard
pronunciation, Hanja origin, learner level, sample forms, frequency), which no meaning pack repeats.

The backbone is the **Basic Korean Dictionary** (한국어기초사전, krdict) of the National Institute of Korean Language
(국립국어원, NIKL), a learners' dictionary with English and ten other languages on every sense, three learner levels,
Hanja origins, the standard pronunciation in Hangul, sample conjugated forms and grammar expressions. Its text is under
**CC BY-SA 2.0 KR** (NIKL's copyright policy for the dictionary's text since 2019-03-11); the owner accepted that licence
for the packs built from it (2026-12-22, plan answer Q1), which stay under CC BY-SA 2.0 KR itself and are kept apart
from CC BY-SA 4.0 packs (one source per pack). krdict's **audio, pictures and video are not open and never ship**, and
nothing links to NIKL's media server. The export is read from the commit-pinned mirror
`github.com/spellcheck-ko/korean-dict-nikl` (`krdict/001.xml`–`011.xml`, export dated 2026-06-19; the commit is pinned
in the builder), cleaned of stray control characters but never edited (fixes go into a committed overrides file).

`server/tools/koreanpacks` builds `ko-words`, `krdict-en` and `krdict-es` from the export (K2; every file checked
against its SHA-256 in `server/tools/koreanpacks/pin.json`); the packs become remote packs once their release zips are
uploaded. Teacher-review corrections of the short meanings go into `server/tools/koreanpacks/overrides.tsv`. The
meaning packs decode the HTML entities the export keeps inside its XML (`&apos;`) before splitting an equivalent into
short meanings, and after the overrides leave out a later sense that is only the headword's romanization and any sense
that is only "(no equivalent expression)" (when another sense of the word is a meaning; a first sense that is only the
romanization stays and counts as one, 씨름 "ssireum") and a sense repeating an earlier one (ko-decks review round 2); nothing else of krdict's text is changed. The test
data `server/tools/koreanpacks/testdata/krdict/` is an excerpt of 31 entries of the same export (CC BY-SA 2.0 KR), its
examples, media links and unused languages removed. The Starter tests' cut `server/internal/starter/testdata/ko/` (the
`ko-words` entries of the 153 Starter forms and their `krdict-en` meanings, 245 entries, built by the same tool) is
under the same licence and credit. The topic labels of the beginner and intermediate words
(`server/internal/topics/labels/ko.json`, K13), made from krdict's semantic categories and so under CC BY-SA 2.0 KR
too, are recorded under "Topic labels (courses, #220)" above. `ko-de-ai`'s German meanings are written by an AI model
(Claude) for qinqin from the input batches `go run ./tools/koreanpacks ai-input` makes of the same export (per sense
krdict's English and Spanish equivalents, its English and Korean definitions); the answers are committed beside the
tool and `aipack` builds the pack in the `korean-packs` workflow, under CC BY-SA 2.0 KR because they derive from
krdict's text. `server/tools/koreanpacks/testdata/ai/` holds a few such answers for the excerpt (same licence).

The same tool builds the fill-ins and the order (K4, K5a, K5b; the `korean-packs` workflow builds them all as release
zips): `ko-words-wiktionary` and `enwiktionary-ko-en` from kaikki.org's extract of English Wiktionary's Korean entries
(`https://kaikki.org/dictionary/Korean/`, the JSONL the page links; English Wiktionary's text is CC BY-SA 4.0, read
2026-12-23 from its copyright page and kaikki.org's page, and read again into the workflow summary at every build;
the words `ko-words` already has are not repeated); `ko-frequency` from FrequencyWords
(`github.com/hermitdave/FrequencyWords` at commit `525f9b560de45753a5ea01069454e72e9aa541c6`, the commit the Russian
and Portuguese lists use; `content/2018/ko/ko_full.txt`, 10,946,004 bytes, SHA-256
`a6495622eb095d1d4cf6e934199a5cb674fbba7d8179525e273e9fcd0d4ac325`, pinned in
`server/tools/koreanpacks/frequency-pin.json`; its README says "MIT License for code. CC-by-sa-4.0 for content", read
2026-12-23), each eojeol's count added to the lemmas the `ko-lemma` rules give it (the rule for an ambiguous form is in
the pack's report); and `ko-levels` from krdict's own `vocabularyLevel` (CC BY-SA 2.0 KR, so a krdict pack; only the
order and the split of the advanced level come from `ko-frequency`, which is not copied into it). Its levels are
labelled as the dictionary's own, not TOPIK (plan ruling 8.6). The fixtures under
`server/tools/koreanpacks/testdata/frequency/` and `testdata/wiktionary/` are written for the tests (a list of 19 lines
and 12 extract lines in the shape of the real files).

The sentence packs `ko-sentences-tatoeba-en` and `ko-sentences-tatoeba-de` (K6) are built by `go run ./tools/tatoeba
korean` in the same `korean-packs` workflow: Tatoeba's Korean (`kor`), English and German per-language files, their
links, tags, user languages and reviews, downloaded on the day (their URLs, sizes and SHA-256 in the run's summary) with
Tatoeba's downloads page as read then, which must state CC BY 2.0 FR (the build stops otherwise; the statement goes into
each pack's `ATTRIBUTION.md`). The shared Tatoeba rules apply (orphans, flagged and negatively reviewed sentences and
deny-listed topics dropped; one pack per translation language). Korean has no form index: each space-separated word,
punctuation stripped, is led to the `ko-words` headwords by the `ko-lemma` rules, and a sentence is filed under the
entries of its words (so the filing derives from krdict, CC BY-SA 2.0 KR) only when every word leads to one; a word read
several ways goes to the entry of the most basic krdict level, then the fewest rules, then a main word before an
auxiliary, then a noun before a verb, and is not filed when that does not decide (`server/tools/tatoeba/korean_link.go`,
the `korean` section of its `rules.json`). The teacher review's leave-outs go into `server/tools/tatoeba/skip-ko.tsv`
(`REVIEW-ko.md`). The test files under `server/tools/tatoeba/testdata/korean/` are written for the tests (six Korean
sentences, a 16-entry dictionary in the shape of `ko-words`).

`node scripts/check-sources.mjs` holds the packs to this (rule o, `KOREAN_PACKS`): the docs may name them before they
exist; once a pack with `"language": "ko"` is under `plugins/data` or pinned in `remote-packs.tsv`, it must be declared
there with its kind, its manifest has no `glossLanguage` (language-only and English packs) or exactly `de` or `es`, its
pin row says language `ko` and gloss `-`, `de` or `es`, its licence keeps the one below, and a local-only pack is never
pinned.

**Planned packs**

| Pack | Kind (pin gloss) | Provides | License | Upstream | Item |
|---|---|---|---|---|---|
| **Korean words** (`ko-words`) | language-only (`-`) | One entry per krdict entry, keyed `krdict:<id>` (homonyms apart): headword, part of speech, standard pronunciation (reading type `pron`), Hanja or loanword origin, learner level, semantic category, sample forms, related words, grammar expressions | CC BY-SA 2.0 KR (NIKL) | krdict | K2 |
| **Basic Korean Dictionary, English** (`krdict-en`) | ko→en (`-`) | krdict's English equivalent of every sense, split into short meanings (later senses that are only a romanization, "no equivalent expression" senses and repeats left out; the translated definitions wait for a long-definition field in `glosses-json`) | CC BY-SA 2.0 KR (NIKL) | krdict | K2 |
| **Basic Korean Dictionary, Spanish** (`krdict-es`) | ko→es (`es`) | krdict's Spanish equivalents (owner answer Q4) | CC BY-SA 2.0 KR (NIKL) | krdict | K2 |
| **AI Korean–German meanings** (`ko-de-ai`) | ko→de (`de`) | German meanings of the ≈ 11,100 beginner and intermediate words (the `ko-levels` words of those levels, by key), sense by sense in `krdict-en`'s order, written by an AI model from krdict's English and Spanish equivalents and its English and Korean definitions, labelled AI, every word reviewed by AI agents acting as teachers of Korean for German speakers, beginner words first (owner answer Q2; `server/tools/koreanpacks/REVIEW-ko-de-ai.md`), no person yet | CC BY-SA 2.0 KR (made from krdict's text, so under its licence) | the AI's answers, `server/tools/koreanpacks/ai-glosses-de.jsonl.gz`, from the batches of `koreanpacks ai-input`; built by `koreanpacks aipack` | after K2 |
| **Korean levels** (`ko-levels`) | language-only (`-`) | krdict's learner levels in a scheme named "Korean levels (Basic Korean Dictionary, not TOPIK)": Beginner, Intermediate, and Advanced split into Advanced 1, its 2,000 words most frequent in subtitles (the frequency pack below), and Advanced 2, the rest | CC BY-SA 2.0 KR (NIKL) | krdict | K5b |
| **Korean words from Wiktionary** (`ko-words-wiktionary`) | language-only (`-`) | Words krdict lacks, with part of speech, pronunciation and Hanja | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org, English Wiktionary (`kaikki.org/dictionary/Korean/`) | K4 |
| **Wiktionary, English meanings** (`enwiktionary-ko-en`) | ko→en (`-`) | The English meanings of `ko-words-wiktionary` | CC BY-SA 4.0 (Wiktionary contributors) | same | K4 |
| **Korean word frequency (subtitles)** (`ko-frequency`) | language-only (`-`) | Frequency ranks of dictionary words, the space-separated words of the list summed onto their lemmas and particles (pinned in `frequency-pin.json`) | CC BY-SA 4.0 (FrequencyWords content, Hermit Dave; OpenSubtitles 2018) | `github.com/hermitdave/FrequencyWords`, `content/2018/ko/ko_full.txt` | K5a |
| **Tatoeba sentences, English** (`ko-sentences-tatoeba-en`) | sentences, en (`-`) | Korean sentences with an English translation, at most five under each `ko-words` entry, shortest first | CC BY 2.0 FR (Tatoeba; some CC0 1.0); the filing CC BY-SA 2.0 KR (from `ko-words`) | `downloads.tatoeba.org/exports/per_language/` (`kor`, `eng`) | K6 |
| **Tatoeba sentences, German** (`ko-sentences-tatoeba-de`) | sentences, de (`de`) | The same with a German translation | CC BY 2.0 FR (Tatoeba; some CC0 1.0); the filing CC BY-SA 2.0 KR (from `ko-words`) | same (`kor`, `deu`) | K6 |
| **Education Hanja** (`ko-hanja`) | language-only (`-`) | The 1,800 Hanja of Korean education (교육용 기초 한자, 2007) as a levels pack of one level, fewest strokes first; a ready-made deck, never the default study path. Unihan gives no middle school 900 / high school 900 split (every `kKoreanEducationHanja` value is `2007`), so the split waits for a source with a clear licence | Unicode License v3 (Unihan `kKoreanEducationHanja`, `kTotalStrokes`) | the pinned `unihan` pack, built by `go run ./tools/koreanpacks hanja`; bundled | K9 |
| **Korean Hanja readings** (`ko-hanja-chars`) | language-only (`-`) | A Korean character entry for each of the 8,525 Hanja Unihan gives a Hangul reading: the readings (음, type `pron`, the education list's first), the English definition, the stroke count, an `education` attr on the 1,800; no Korean meaning (훈: Unihan has none, and Wiktionary's is CC BY-SA 4.0, one source per pack) | Unicode License v3 (Unihan `kHangul`, `kDefinition`, `kTotalStrokes`, `kKoreanEducationHanja`) | same; bundled | K9 |
| **Korean word forms and particles** (`ko-lemma`) | project (`-`) | The rule table that takes particles and endings off a word (갔어요 → 가다); bundled, generated by `go run ./tools/koreanpacks lemma-rules` and checked against krdict's sample forms | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | K3 |
| **Korean grammar** (`ko-grammar`) | project, English | Grammar lessons ≈ beginner to intermediate, explained in English | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | K14 |
| **Korean grammar in German** (`ko-grammar-de`) | project, German (`de`) | The same explained in German | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | K14 |
| **Korean grammar in Croatian** (`ko-grammar-hr`) | project, Croatian (`hr`) | The same explained in Croatian | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | #766 twin |
| **Korean grammar in Japanese** (`ko-grammar-ja`) | project, Japanese (`ja`) | The same explained in Japanese | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | #766 twin |
| **Korean grammar in Chinese** (`ko-grammar-zh`) | project, Chinese (`zh`, Simplified) | The same explained in Chinese | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | #766 twin |
| **Korean grammar in Spanish** (`ko-grammar-es`) | project, Spanish (`es`, Spain) | The same explained in Spanish | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | #766 twin |
| **Korean grammar in Malay** (`ko-grammar-ms`) | project, Malay (`ms`) | The same explained in Malay | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | #766 twin |
| **Korean grammar in Lithuanian** (`ko-grammar-lt`) | project, Lithuanian (`lt`) | The same explained in Lithuanian | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | #766 twin |
| **Korean grammar in European Portuguese** (`ko-grammar-pt`) | project, European Portuguese (`pt`) | The same explained in European Portuguese | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | #766 twin |
| **Korean grammar in Italian** (`ko-grammar-it`) | project, Italian (`it`) | The same explained in Italian | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | #766 twin |
| **Korean grammar in French** (`ko-grammar-fr`) | project, French (`fr`) | The same explained in French | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | #766 twin |
| **Korean grammar in Russian** (`ko-grammar-ru`) | project, Russian (`ru`) | The same explained in Russian | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | #766 twin |
| **Korean course** (`ko-course`, committed in `plugins/data/ko-course`) | project | The course from Hangul to the intermediate level: a start section that opens the Hangul trainer, 20 beginner and 30 intermediate units with the `ko-grammar` lessons and a reading text each, titles, notes and translations in English and German; no level-list words (the server fills the units from `ko-levels`); written by an AI model; reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | K16 |
| **Travel Korean** (`ko-travel`, committed in `plugins/data/ko-travel`) | project | A specialised travel course beside `ko-course`: 12 units from the airport to complaints, with local tips for Korea, its own words looked up in the installed Korean dictionary, sentences to build and dialogues with English and German translations; written by an AI model, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | specialised course (bundled) |
| **Korean culture** (`ko-culture`, committed in `plugins/data/ko-culture`) | project | A specialised culture course beside `ko-course`: 12 units on people, everyday life and the country of South Korea, its own words looked up in the installed Korean dictionary, sentences to build and reading texts with English and German translations; written by an AI model, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | specialised course (bundled) |
| **Korean phrasebook** (`ko-phrasebook`, committed in `plugins/data/ko-phrasebook`) | project | About 300 travel phrases in 14 situations for the Phrasebook page, each with its English and German translation, from the travel course's phrases and new ones; written by an AI model, reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | phrasebook (bundled) |
| **Korean theme decks** (`ko-decks`, committed in `plugins/data/ko-decks`) | project | Eight ready-made decks of `ko-words` entries by key (`krdict:<id>`, so homographs stay apart): survival words and phrases, numbers and counters, family and forms of address, food and the restaurant, 57 irregular verbs, particles, loanwords and Konglish, false friends for English and German speakers (404 words); titles and notes in English and German; pronunciation and meanings come from the installed krdict packs (the deck words whose English equivalent is only a romanization, or misled, get a meaning in `server/tools/koreanpacks/overrides.tsv`). Drafted by an AI model, then **reviewed by agents acting as native-speaker teachers, not yet by a person** (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin from `server/tools/koreanpacks/theme-decks.json`; `go run ./tools/koreanpacks decks --words <build>/ko-words` checks every key | K17 |
| **Korean practice exam (≈ TOPIK I)** (`ko-exam-topik1`, committed in `plugins/data/ko-exam-topik1`) | project | Practice-exam questions in the style of the reading part of TOPIK I (levels 1–2): 640 questions, about sixteen full exams, written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from a TOPIK paper or book (`ATTRIBUTION.md`, `AUTHORING.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | #659 |
| **Korean practice exam (≈ TOPIK II)** (`ko-exam-topik2`, committed in `plugins/data/ko-exam-topik2`) | project | Practice-exam questions in the style of the reading part of TOPIK II (levels 3–6): 800 questions, about sixteen full exams, written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from a TOPIK paper or book (`ATTRIBUTION.md`, `AUTHORING.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin | #659 |
| **Korean recordings** (`commons-audio-ko`) | local-only | Recordings of Korean words | per file | Lingua Libre on Wikimedia Commons; local-only, never in git or a release | — |
| **Korean sayings** (`ko-sayings`) | language-only (`-`) | Proverbs and idioms with their meanings, what they say word for word, examples and origin, for the Sayings page and the entry page | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org's extract of English Wiktionary (`server/tools/sayingpacks`, the `saying-packs` workflow; pinned, `data-2026-12-25`) | sayings |
| **Korean words that go together** (`ko-collocations`) | language-only (`-`) | Words that go together: typical two- to four-word phrases of a word with its partner, for the entry page and the collocation drill | CC BY-SA 4.0, adapted from CC BY-SA 2.0 KR (NIKL) | the Basic Korean Dictionary's phrase examples (NIKL) (`server/tools/collocationpacks`, the `collocation-packs` workflow; pinned, `data-2026-12-29`) | collocations |

**Considered and not used**

| Source | Why not |
|---|---|
| German Wiktionary, Korean | kaikki.org has no Korean extract of German Wiktionary; its few entries are not worth a pack (German meanings come from `ko-de-ai`) |
| mecab-ko-dic (eunjeon), `kagome-dict-ko` | a morphological analyser of hundreds of megabytes built partly from corpus data whose provenance is not documented; a rule table on jamo does the work (plan ruling 8.3) |
| 표준국어대사전, 우리말샘 (NIKL) | monolingual; their text is CC BY-SA 2.0 KR, but their quoted examples from publications are not open |
| TOPIK word lists and past papers | copyright, no open licence |
| NIKL's 2003 learners' vocabulary list | no licence stated |
| Naver and Daum dictionaries | proprietary |
| krdict's audio and pictures | not open, not redistributable |
| Sejong corpus | restricted |
| Kokoro (natural voice) | no Korean voice; the device voice (ko-KR) speaks |
| Noto Sans KR / Noto Serif KR (SIL OFL 1.1) | licence fine, not needed now: every device ships a Korean font (owner answer Q8) |
## Lithuanian (#206)

Lithuanian as a study language with English and German meanings: the plan is
`docs/superpowers/plans/2026-12-23-lithuanian-plan.md` (its survey: which sources are open, which are not). The two
rules of the Russian packs apply: **one language pair per dictionary pack** and **shared data in language-only packs**
(`lt-*`: headword, accent marks, part of speech, gender, tables, forms, frequency), which no meaning pack repeats; the
meaning packs attach by the `lt-words` entry key (`<word>|<part of speech>`, `|2` for a second homograph). Every
licence is read again from the source's own page when it is pinned (the `lithuanian-packs` workflow stops when
Wiktionary's licence page names no CC BY-SA licence). Not used, their licences being unclear or closed: the VDU corpus
and its CEFR word lists, the DLKŽ and LKŽ dictionaries, the Kirčiuoklis accentuator, Apertium's Lithuanian data (GPL).

| Pack | Kind (pin gloss) | Provides | License | Upstream |
|---|---|---|---|---|
| **Lithuanian words** (`lt-words`) | language-only (`-`) | One entry per word: headword, its accent marks as the reading of type `stress` (`docs/contracts/languages/accents.json`), part of speech, gender, the seven-case declension and the conjugation tables | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org extracts of English Wiktionary (`kaikki.org/dictionary/Lithuanian/`) and German Wiktionary (`kaikki.org/dewiktionary/Litauisch/`) |
| **Wiktionary, English meanings** (`enwiktionary-lt-en`) | lt→en (`-`) | The English meanings of the `lt-words` words, rude senses last and labelled; a few fixed by a review (`server/tools/lithuanianpacks/gloss-overrides.tsv`, `REVIEW-meanings.md`), also in the German and AI meaning packs | CC BY-SA 4.0 (English Wiktionary contributors) | kaikki.org, English Wiktionary |
| **Wiktionary, German meanings** (`dewiktionary-lt-de`) | lt→de (`de`) | The German meanings German Wiktionary gives (about 1,200 words) | CC BY-SA 4.0 (German Wiktionary contributors) | kaikki.org, German Wiktionary |
| **Lithuanian word forms** (`lt-forms`) | language-only (`-`) | The form index (form → lemma, grammemes, accented form) of the `lt-words` tables (participles declined) and the pages of inflected forms, and the verb forms qinqin derives from the tables: the verb forms with ne- (nežinau, nėra, nesijaučiu; a reflexive verb's participles get none) and its finite forms and infinitive with nebe- (nebegaliu), not the te- forms (tegul) nor a form that is an entry or a row of another word, the conjugation of prefixed and reflexive verbs with no table of their own (nuėjo: nueiti; tikiuosi: tikėtis), without accent marks | CC BY-SA 4.0 (Wiktionary contributors) | same |
| **Lithuanian word frequency (subtitles)** (`lt-frequency`) | language-only (`-`) | Frequency ranks of dictionary forms (the Top 500/1000/2000 decks) | CC BY-SA 4.0 (FrequencyWords content, Hermit Dave; OpenSubtitles 2018) | `github.com/hermitdave/FrequencyWords`, `content/2018/lt/lt_full.txt` at the commit `server/tools/lithuanianpacks/frequency-pin.json` names (README: "CC-by-sa-4.0 for content", read 2026-12-23) |
| **Lithuanian sayings** (`lt-sayings`) | language-only (`-`) | Proverbs and idioms with their meanings, what they say word for word, examples and origin, for the Sayings page and the entry page | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org's extract of English Wiktionary (`server/tools/sayingpacks`, the `saying-packs` workflow; pinned, `data-2026-12-25`) |
| **Lithuanian words that go together** (`lt-collocations`) | language-only (`-`) | Words that go together: typical two- to four-word phrases of a word with its partner, for the entry page and the collocation drill | CC BY-SA 4.0 (Wiktionary contributors) | kaikki.org's extract of English Wiktionary (`server/tools/collocationpacks`, the `collocation-packs` workflow; pinned, `data-2026-12-29`) |

| **Lithuanian words (AI-written)** (`lt-words-ai`) | language-only (`-`) | Frequent words Wiktionary lacks (na, ei, pamiršti) with part of speech and gender, no accents | CC BY-SA 4.0 (qinqin contributors; written by an AI model, Claude) | the AI's answers committed as `server/tools/lithuanianpacks/ai-gaps.jsonl.gz`, for the most frequent FrequencyWords forms no Wiktionary word explained (and a few it gives only to a wrong word: tiek, tarsi) |
| **Lithuanian word forms (AI-written)** (`lt-forms-ai`) | language-only (`-`) | Frequent forms that lead to their word (pamiršau: pamiršti), no grammemes; the derived forms of its prefixed and reflexive verbs (from English Wiktionary's tables of their verbs) and its verbs' negated forms, with grammemes | CC BY-SA 4.0 (same) | same |
| **AI Lithuanian–English meanings** (`lt-en-ai`) | lt→en (`-`) | The English meanings of the `lt-words-ai` words | CC BY-SA 4.0 (same) | same |
| **AI Lithuanian–German meanings** (`lt-de-ai`) | lt→de (`de`) | The German meanings of the `lt-words-ai` words and of the `lt-words` words German Wiktionary gives none, the latter written from English Wiktionary's meanings (hence CC BY-SA) | CC BY-SA 4.0 (same; English Wiktionary contributors) | `ai-gaps.jsonl.gz` and `ai-de.jsonl.gz` beside the tool |
| **Tatoeba sentences, English** (`lt-sentences-tatoeba-en`) | sentences, en (`-`) | Lithuanian sentences with an English translation, filed under the `lt-words` (and `lt-words-ai`) entries | CC BY 2.0 FR (Tatoeba; some CC0 1.0); the filing CC BY-SA 4.0 | `downloads.tatoeba.org/exports/per_language/` (`lit`, `eng`, `lit-eng_links`), the export's tags, user languages and reviews |
| **Tatoeba sentences, German** (`lt-sentences-tatoeba-de`) | sentences, de (`de`) | The same with a German translation | CC BY 2.0 FR (Tatoeba; some CC0 1.0); the filing CC BY-SA 4.0 | same (`lit`, `deu`, `lit-deu_links`) |
| **Lithuanian levels, estimated** (`lt-levels`, bundled) | levels (bundled, not pinned) | Estimated A1–B2 word levels, labelled "not official": 4,728 dictionary words (4,738 entries) placed by hand (with their accent marks where the dictionary gives them) in four levels, each level in `lt-frequency` order; gives the ≈ A1 to ≈ B2 level decks | CC BY-SA 4.0 (the order from `lt-frequency`; the placements qinqin's own, compatible) | the placements `server/tools/lithuanianpacks/levels-placements.tsv`, `lt-frequency` |
| **Lithuanian grammar** (`lt-grammar`, committed in `plugins/data/lt-grammar`) | grammar (committed, not pinned) | 88 grammar lessons explained in English, two sounds-and-spelling lessons (letters, stress) then ≈ A1–B1 (levels are estimates, qinqin's own selection), the examples written without accent marks. Written by an AI model, reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Lithuanian grammar in German** (`lt-grammar-de`, committed in `plugins/data/lt-grammar-de`) | grammar (committed, not pinned) | The same 88 lessons and Lithuanian examples explained in German (`translationOf` `lt-grammar`). Written by an AI model, reviewed by German-speaking teachers of Lithuanian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Lithuanian grammar in Croatian** (`lt-grammar-hr`, committed in `plugins/data/lt-grammar-hr`) | grammar (committed, not pinned) | The same 88 lessons and Lithuanian examples explained in Croatian (`translationOf` `lt-grammar`). Written by an AI model, reviewed by Croatian-speaking teachers of Lithuanian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Lithuanian grammar in Spanish** (`lt-grammar-es`, committed in `plugins/data/lt-grammar-es`) | grammar (committed, not pinned) | The same 88 lessons and Lithuanian examples explained in Spanish (`translationOf` `lt-grammar`). Written by an AI model, reviewed by Spanish-speaking teachers of Lithuanian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Lithuanian grammar in French** (`lt-grammar-fr`, committed in `plugins/data/lt-grammar-fr`) | grammar (committed, not pinned) | The same 88 lessons and Lithuanian examples explained in French (`translationOf` `lt-grammar`). Written by an AI model, reviewed by French-speaking teachers of Lithuanian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Lithuanian grammar in Italian** (`lt-grammar-it`, committed in `plugins/data/lt-grammar-it`) | grammar (committed, not pinned) | The same 88 lessons and Lithuanian examples explained in Italian (`translationOf` `lt-grammar`). Written by an AI model, reviewed by Italian-speaking teachers of Lithuanian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Lithuanian grammar in European Portuguese** (`lt-grammar-pt`, committed in `plugins/data/lt-grammar-pt`) | grammar (committed, not pinned) | The same 88 lessons and Lithuanian examples explained in European Portuguese (`translationOf` `lt-grammar`). Written by an AI model, reviewed by European Portuguese-speaking teachers of Lithuanian, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Lithuanian theme decks** (`lt-decks`, committed in `plugins/data/lt-decks`) | decks (committed, not pinned) | Seven ready-made decks of dictionary words by their `lt-words` or `lt-words-ai` entry key (`<word>\|<part of speech>`), with the accented spelling as the reading: survival words and phrases, numbers and time, family and people, food and drink, home and town, everyday verbs, describing words in pairs; titles and notes in English and German; accents and meanings come from the installed `lt-words` and meaning packs; 13 words are AI-written, so the decks need `lt-words-ai` to show all of them. Reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; source `server/tools/lithuanianpacks/theme-decks.json`, `go run ./tools/lithuanianpacks decks` writes and checks it against the dictionary packs |
| **Lithuanian course** (`lt-course`, committed in `plugins/data/lt-course`) | course (committed, not pinned) | The course ≈ A1–B1 with its sounds-and-spelling start; titles, notes and text translations in English; no level-list words (the server fills units from `lt-levels`). Written by an AI model, reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Travel Lithuanian** (`lt-travel`, committed in `plugins/data/lt-travel`) | project | A specialised travel course beside `lt-course`: 12 units from the airport to complaints, with local tips for Lithuania, its own words looked up in the installed Lithuanian dictionary, sentences to build and dialogues with English translations; written by an AI model, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Lithuanian culture** (`lt-culture`, committed in `plugins/data/lt-culture`) | project | A specialised culture course beside `lt-course`: 12 units on people, everyday life and the country of Lithuania, its own words looked up in the installed Lithuanian dictionary, sentences to build and reading texts with English translations; written by an AI model, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| **Lithuanian phrasebook** (`lt-phrasebook`, committed in `plugins/data/lt-phrasebook`) | project | About 300 travel phrases in 14 situations for the Phrasebook page, each with its English translation, from the travel course's phrases and new ones; written by an AI model, reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |

The AI-written packs are kept apart from Wiktionary's (a choice of 2026-12-23), each labelled AI-written in its name
and notice, so a server can leave them out. Nobody has checked their lines one by one. The first nine are built by
`server/tools/lithuanianpacks` (the `lithuanian-packs` workflow) and pinned in `plugins/data/remote-packs.tsv`
(release `data-2026-12-23`), like the two sentence packs.

The two sentence packs are built by `server/tools/tatoeba lithuanian` in the same workflow, after `lt-forms`, as the
Russian ones are (above): the same licence check of Tatoeba's downloads page on the day of the download, the shared
filter of `rules.json`, only sentences every word of which `lt-forms`, `lt-forms-ai` or a headword knows; each word
filed under its entry, a group carrying the entry's accented form as its reading; a word that leads to several lemmas,
or a lemma with several entries of its part of speech (*antis*), is not filed. `skip-lt.tsv` beside the tool holds the
sentences a teacher review leaves out (round 1 of 2026-12-23: 612 lines, `server/tools/tatoeba/REVIEW-lt.md`). A server that leaves
the AI packs out still imports the sentence packs; the groups filed under AI-written words are usually skipped. Neither sentence pack
is pinned yet.

**Levels (`lt-levels`, #203).** No openly licensed Lithuanian CEFR word list was found (the VDU learner corpus and its
CEFR database name no licence that allows reuse). So, as `de-levels` does for German, the levels are qinqin's own
estimate: agents acting as native-speaker teachers of Lithuanian placed the about 7,200 dictionary words `lt-frequency`
ranks (A1, A2, B1, B2, above B2, or not a card), then two review rounds evened out each level and added set phrases the
subtitle list ranks low. `server/tools/lithuanianpacks/REVIEW-levels.md` records the rounds. `go run
./tools/lithuanianpacks levels` checks every placed entry key, word and accented spelling against `lt-words` and
`lt-words-ai` and orders each level by `lt-frequency`; each entry carries its key, so of two words spelt alike only the
placed one gets the level. The pack is bundled (about 330 KB): its words are the placements, its order a ranking of a
CC BY-SA list, hence CC BY-SA 4.0. Its words reach a server only with `lt-words` and `lt-words-ai` installed.

## Spanish (#207)

Spanish as a study language with English and German meanings: the plan is
`docs/superpowers/plans/2026-12-23-spanish-plan.md` (its §3 is the survey this section records). The variety taught is
**Spain's** (Castilian: *vosotros*, Spain's words, the IPA of Madrid; owner, 2026-12-23); Latin American words and senses
are shown and labelled, never taught as the norm. The Portuguese rules apply: one language pair per dictionary pack
(es→en or es→de), shared data in language-only `es-*` packs, every licence read again from the source's own page when it
is pinned. The eight remote packs below are pinned in `plugins/data/remote-packs.tsv` from the `data-2026-12-23`
release (the `kaikki-2026-12-23` extracts); the hand-written `es-demo` dictionary (CC0 1.0) they replace is retired.

**Sources surveyed (2026-12-23)**

| Source | Use | Licence (as read; read again at pin time) | Notes |
|---|---|---|---|
| English Wiktionary via kaikki.org (`kaikki.org/dictionary/Spanish/`) | `es-words`, `enwiktionary-es-en`, `es-forms` | CC BY-SA 4.0 / GFDL (we use CC BY-SA) | 814,137 lines, 124,625 entries that are no form-of page; senses labelled `Spain` and `Latin-America` (and countries); verb tables with the combined clitic forms (*háblame*); IPA lines carry no accent name in the extract, but `{{es-IPA}}` lists Spain's (distinción, yeísmo) first |
| German Wiktionary via kaikki.org (`kaikki.org/dewiktionary/Spanisch/`) | `dewiktionary-es-de` | CC BY-SA 4.0 / GFDL | 6,961 entries: German meanings are filled from the translation tables of German Wiktionary's German entries, as for Portuguese |
| FrequencyWords (`github.com/hermitdave/FrequencyWords`, `content/2018/es/es_full.txt`) | `es-frequency`, `es-levels` | MIT (code), CC BY-SA 4.0 (content) | OpenSubtitles 2018, Spain and Latin American subtitles mixed |
| Tatoeba (`spa`, `eng`, `deu`, links) | sentence packs | CC BY 2.0 FR (some CC0 1.0) | both varieties: filtered for Spain's |
| Instituto Cervantes, *Plan curricular* / *Niveles de referencia* | not used | copyrighted, no open licence | levels are estimates, labelled "≈ A1" and so on, never official |

**Packs** (`SPANISH_PACKS` in `scripts/check-sources.mjs`, rule p: one meaning language per pack, the source's licence
kept)

| Pack | Kind | Licence | Built by |
|---|---|---|---|
| `es-words` | words, IPA of Spain, grammar, conjugation tables, variety and spelling labels; no meanings | CC BY-SA 4.0 | `server/tools/spanishpacks` (the `spanish-packs` workflow); pinned, `data-2026-12-24` |
| `es-forms` | form index: conjugated forms, forms with pronouns joined, plurals and feminines, contraction parts | CC BY-SA 4.0 | `server/tools/spanishpacks`; pinned, `data-2026-12-24` |
| `enwiktionary-es-en` | English meanings | CC BY-SA 4.0 | `server/tools/spanishpacks`; pinned, `data-2026-12-24` |
| `dewiktionary-es-de` | German meanings (with the translation-table fill) | CC BY-SA 4.0 | `server/tools/spanishpacks`; pinned, `data-2026-12-24` |
| `es-frequency` | frequency ranks (plan S3; `go run ./tools/ptfrequency --language es`) | CC BY-SA 4.0 | `spanish-packs`; pinned, `data-2026-12-24` |
| `es-levels` | estimated A1–B2 levels (plan S3, #203; `levels --language es`, teachers' A1/A2 placements) | CC BY-SA 4.0 | `spanish-packs`; pinned, `data-2026-12-24` |
| `es-families` | word families: which word is made from which, for the entry page (links from English Wiktionary's etymologies, derivation meanings and "Derived terms") | CC BY-SA 4.0 | `server/tools/familypacks` (the `family-packs` workflow); pinned, `data-2026-12-24` |
| `es-sayings` | sayings and idioms: refranes and modismos with their meanings, literal meanings, examples and origin (the Sayings page and the entry page), from English Wiktionary | CC BY-SA 4.0 | `server/tools/sayingpacks` (the `saying-packs` workflow); pinned, `data-2026-12-25` |
| `es-collocations` | words that go together: typical two- to four-word phrases of a word with its partner, for the entry page and the collocation drill, from English Wiktionary's short examples | CC BY-SA 4.0 | `server/tools/collocationpacks` (the `collocation-packs` workflow); pinned, `data-2026-12-29` |
| `es-sentences-tatoeba-en` | example sentences with English (plan S4; `go run ./tools/tatoeba spanish`, Latin American sentences dropped) | CC BY 2.0 FR | `spanish-packs`; pinned, `data-2026-12-24` |
| `es-sentences-tatoeba-de` | example sentences with German (plan S4; the same build) | CC BY 2.0 FR | `spanish-packs`; pinned, `data-2026-12-24` |
| `es-grammar` | grammar lessons ≈ A1–B1 and the sounds-and-spelling lessons, explained in English (plan S5; bundled: `plugins/data/es-grammar`, `REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack es` |
| `es-grammar-de` | the same explained in German (plan S5; bundled: `plugins/data/es-grammar-de`, `REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack es-de` |
| `es-grammar-hr` | grammar: the same lessons and Spanish examples explained in Croatian for Croatian speakers (`translationOf` `es-grammar`; bundled: `plugins/data/es-grammar-hr`, `REVIEW.md`), comparing with Croatian where it helps; reviewed by agents acting as Croatian-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack es-grammar-hr` |
| `es-grammar-fr` | grammar: the same lessons and Spanish examples explained in French for French speakers (`translationOf` `es-grammar`; bundled: `plugins/data/es-grammar-fr`, `REVIEW.md`), comparing with French where it helps; reviewed by agents acting as French-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack es-grammar-fr` |
| `es-grammar-it` | grammar: the same lessons and Spanish examples explained in Italian for Italian speakers (`translationOf` `es-grammar`; bundled: `plugins/data/es-grammar-it`, `REVIEW.md`), comparing with Italian where it helps; reviewed by agents acting as Italian-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack es-grammar-it` |
| `es-grammar-pt` | grammar: the same lessons and Spanish examples explained in European Portuguese for Portuguese speakers (`translationOf` `es-grammar`; bundled: `plugins/data/es-grammar-pt`, `REVIEW.md`), comparing with Portuguese where it helps; reviewed by agents acting as Portuguese-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack es-grammar-pt` |
| `es-grammar-ru` | grammar: the same lessons and Spanish examples explained in Russian for Russian speakers (`translationOf` `es-grammar`; bundled: `plugins/data/es-grammar-ru`, `REVIEW.md`), comparing with Russian where it helps; reviewed by agents acting as Russian-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack es-grammar-ru` |
| `es-grammar-zh` | grammar: the same lessons and Spanish examples explained in Chinese for Chinese speakers (`translationOf` `es-grammar`; bundled: `plugins/data/es-grammar-zh`, `REVIEW.md`), comparing with Chinese where it helps; reviewed by agents acting as Chinese-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack es-grammar-zh` |
| `es-grammar-ja` | grammar: the same lessons and Spanish examples explained in Japanese for Japanese speakers (`translationOf` `es-grammar`; bundled: `plugins/data/es-grammar-ja`, `REVIEW.md`), comparing with Japanese where it helps; reviewed by agents acting as Japanese-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack es-grammar-ja` |
| `es-grammar-ko` | grammar: the same lessons and Spanish examples explained in Korean for Korean speakers (`translationOf` `es-grammar`; bundled: `plugins/data/es-grammar-ko`, `REVIEW.md`), comparing with Korean where it helps; reviewed by agents acting as Korean-speaking teachers of Spanish, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack es-grammar-ko` |
| `es-decks` | eight theme decks of `es-words` entries by key: survival words and phrases, numbers and time, family, food and drink and the bar, Spain and Latin America (55 pairs, the word of Spain first), forms of address, false friends for English and for German speakers; pronunciation and meanings come from the installed Wiktionary packs (bundled: `plugins/data/es-decks`; drafted by an AI model, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person, `REVIEW.md`; the meaning fixes in `server/tools/spanishpacks/gloss-overrides.tsv`) | CC BY-SA 4.0 (qinqin contributors; the selection, titles and notes) | written for qinqin; `go run ./tools/spanishpacks decks` from `server/tools/spanishpacks/theme-decks.json` |
| `es-course` | the course from the first sounds to ≈ B1 (plan S7; bundled: `plugins/data/es-course`, `REVIEW.md`): a sounds-and-spelling start that opens the `es-grammar` sounds lessons, 42 units in ≈ A1–B1 with themes, the `es-grammar` lessons and a reading text set in Spain with English and German translations, and a skip list of 128 forms; no level-list words (each server fills the units from `es-levels`); drafted by an AI model, reviewed by agents acting as native-speaker teachers of the Spanish of Spain and an adjudicator, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `es-travel` | a specialised travel course beside `es-course` (bundled: `plugins/data/es-travel`, `REVIEW.md`): 12 units from the airport to complaints, with local tips for Spain, its own words looked up in the installed Spanish dictionary, sentences to build and dialogues with English and German translations; written for qinqin, reviewed by agents acting as native-speaker teachers of the Spanish of Spain and an adjudicator, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `es-culture` | a specialised culture course beside `es-course` (bundled: `plugins/data/es-culture`, `REVIEW.md`): 12 units on people, everyday life and the country of Spain, its own words looked up in the installed Spanish dictionary, sentences to build and reading texts with English and German translations; written for qinqin, reviewed by agents acting as native-speaker teachers of the Spanish of Spain and an adjudicator, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `es-phrasebook` | about 300 travel phrases in 14 situations for the Phrasebook page (bundled: `plugins/data/es-phrasebook`), each with its English and German translation, from the travel course's phrases and new ones; written for qinqin, reviewed by agents acting as native-speaker teachers of the Spanish of Spain, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `es-exam-a1` | practice-exam questions at about CEFR A1 in the style of the DELE, in the Spanish of Spain: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text); 480 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) (bundled: `plugins/data/es-exam-a1`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/es-exam-a1` |
| `es-exam-a2` | practice-exam questions at about CEFR A2 in the style of the DELE, in the Spanish of Spain: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text); 481 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) (bundled: `plugins/data/es-exam-a2`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/es-exam-a2` |
| `es-exam-b1` | practice-exam questions at about CEFR B1 in the style of the DELE, in the Spanish of Spain: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text and an article); 560 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) (bundled: `plugins/data/es-exam-b1`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/es-exam-b1` |
| `es-exam-b2` | practice-exam questions at about CEFR B2 in the style of the DELE, in the Spanish of Spain: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text and an article); 560 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) (bundled: `plugins/data/es-exam-b2`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/es-exam-b2` |

## French

French as a study language with English and German meanings, the French of **France** taught (standard French, the
IPA of France); the words and senses of Quebec, Canada, Louisiana, Belgium, Switzerland and Africa are shown and
labelled, never taught as the norm. The Spanish rules apply: one language pair per dictionary pack (fr→en or fr→de),
shared data in language-only `fr-*` packs, every licence read again from the source's own page when the packs are built.
The packs are built by `server/tools/romancepacks --language fr`. `fr-words` and `fr-forms` are pinned on the
`data-2026-12-25` release (romance-packs run 51785239145, kaikki extracts of 2026-12-25), the two meaning packs
`enwiktionary-fr-en` and `dewiktionary-fr-de` on `data-2026-12-26` (romance-packs run 51883705499, kaikki extracts of
2026-12-26, with the 344 meaning fixes of `gloss-overrides-fr.tsv` from the Starter, deck and course reviews);
`fr-frequency`, `fr-levels`
and the two Tatoeba packs on the `data-2026-12-25.1` release (romance-packs run 51846181444, Tatoeba exports of
2026-12-25).

**Sources surveyed (2026-12-25)**

| Source | Use | Licence (as read; read again at build time) | Notes |
|---|---|---|---|
| English Wiktionary via kaikki.org (`kaikki.org/dictionary/French/`) | `fr-words`, `enwiktionary-fr-en`, `fr-forms` | CC BY-SA 4.0 / GFDL (we use CC BY-SA) | 593 MB, 404,127 lines, ≈107,000 entries that are no form page; senses labelled `Quebec`, `Canada`, `Louisiana`, `Belgium`, `Switzerland` and other regions; verb tables with the passé simple, both subjunctives and the auxiliary of the compound tenses (avoir + past participle); about 360 pages of the 1990 reform's spellings (ognon) and of the spellings it replaced, which name their headword only in the gloss |
| German Wiktionary via kaikki.org (`kaikki.org/dewiktionary/Französisch/`) | `dewiktionary-fr-de` | CC BY-SA 4.0 / GFDL | 13,453 entries: German meanings are filled from the translation tables of German Wiktionary's German entries, as for Spanish |
| FrequencyWords (`github.com/hermitdave/FrequencyWords`, `content/2018/fr/fr_full.txt`) | `fr-frequency`, `fr-levels` | MIT (code), CC BY-SA 4.0 (content) | OpenSubtitles 2018; pinned in `server/tools/ptfrequency/fr/pin.json` (10,161,151 bytes) |
| Tatoeba (`fra`, `eng`, `deu`, links) | `fr-sentences-tatoeba-en`, `fr-sentences-tatoeba-de` | CC BY 2.0 FR (some CC0 1.0) | downloaded on the day of the build |
| CEFR lists (France Éducation international, *Référentiels*; the FLELex lists) | not used | copyrighted or no open licence for redistribution | levels will be estimates, labelled as such |

**Packs**

| Pack | Kind | Licence | Built by |
|---|---|---|---|
| `fr-words` | words, IPA of France, grammar (gender, plural and feminine forms), conjugation tables with the auxiliary, variety and spelling labels; no meanings | CC BY-SA 4.0 | `server/tools/romancepacks --language fr` (the `romance-packs` workflow) |
| `fr-forms` | form index: conjugated forms, agreeing past participles, plurals and feminines, contraction parts (du: de + le) | CC BY-SA 4.0 | `server/tools/romancepacks` |
| `enwiktionary-fr-en` | English meanings | CC BY-SA 4.0 | `server/tools/romancepacks` |
| `dewiktionary-fr-de` | German meanings (with the translation-table fill) | CC BY-SA 4.0 | `server/tools/romancepacks` |
| `fr-frequency` | how often each word occurs in subtitles, every form counted for its word (a hyphenated form such as *avez-vous* for the words of its pieces) | CC BY-SA 4.0 | `server/tools/ptfrequency --language fr` |
| `fr-collocations` | words that go together: typical two- to four-word phrases of a word with its partner, for the entry page and the collocation drill, from English Wiktionary's short examples | CC BY-SA 4.0 | `server/tools/collocationpacks` (the `collocation-packs` workflow); pinned, `data-2026-12-29` |
| `fr-levels` | estimated A1–B2 word levels (not official DELF levels): about 1,600 words placed by hand by agents acting as teachers, the rest of B1 and B2 by frequency | CC BY-SA 4.0 | `server/tools/ptfrequency levels --language fr` |
| `fr-sentences-tatoeba-en`, `fr-sentences-tatoeba-de` | Tatoeba sentences with English or German translations, filed under the fr-words entries | CC BY 2.0 FR (some CC0 1.0); the filing CC BY-SA 4.0 | `server/tools/tatoeba french` |
| `fr-decks` | eight theme decks of `fr-words` entries by key: survival words and phrases, numbers and time, family, food, the café and the restaurant, tu, vous and politeness, getting around (station, train, métro, directions), false friends for English and for German speakers; pronunciation and meanings come from the installed Wiktionary packs (bundled: `plugins/data/fr-decks`; drafted by an AI model, reviewed by agents acting as native-speaker teachers of French, not yet by a person, `REVIEW.md`; the meaning fixes in `server/tools/romancepacks/gloss-overrides-fr.tsv`, applied in the meaning packs of `data-2026-12-26`) | CC BY-SA 4.0 (qinqin contributors; the selection, titles and notes) | written for qinqin; `go run ./tools/romancepacks decks --language fr` from `server/tools/romancepacks/theme-decks-fr.json` |
| `fr-course` | the course from the first sounds to ≈ B1 (bundled: `plugins/data/fr-course`, `REVIEW.md`): a sounds-and-spelling start that opens the ten `fr-grammar` sounds lessons, with first phrases and numbers, then 40 units in ≈ A1–B1 with themes, the `fr-grammar` lessons and a reading text set in France with English and German translations, and a skip list of 12 forms; no level-list words (each server fills the units from `fr-levels`); drafted by an AI model, reviewed by agents acting as native-speaker teachers of French, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `fr-exam-a1` | practice-exam questions at about CEFR A1 in the style of the DELF, in the French of France: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text); 480 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) (bundled: `plugins/data/fr-exam-a1`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/fr-exam-a1` |
| `fr-exam-a2` | practice-exam questions at about CEFR A2 in the style of the DELF, in the French of France: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text); 480 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) (bundled: `plugins/data/fr-exam-a2`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/fr-exam-a2` |
| `fr-travel` | a specialised travel course beside `fr-course` (bundled: `plugins/data/fr-travel`, `REVIEW.md`): 12 units from the airport to complaints, with local tips for France, its own words looked up in the installed French dictionary, sentences to build and dialogues with English and German translations; written for qinqin, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `fr-culture` | a specialised culture course beside `fr-course` (bundled: `plugins/data/fr-culture`, `REVIEW.md`): 12 units on people, everyday life and the country (France), its own words looked up in the installed French dictionary, sentences to build and reading texts with English and German translations; written for qinqin, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `fr-phrasebook` | about 300 travel phrases in 14 situations for the Phrasebook page (bundled: `plugins/data/fr-phrasebook`), each with its English and German translation, from the travel course's phrases and new ones; written for qinqin, reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `fr-sayings` | proverbs and idioms with their meanings, literal meanings, examples and origins, for the Sayings page and the entry page (language-only) | CC BY-SA 4.0 (Wiktionary contributors) | `server/tools/sayingpacks`, the `saying-packs` workflow; pinned, `data-2026-12-29` |
| `fr-families` | which word is made from which (links from Wiktionary's etymologies, derivation meanings and "Derived terms"), for the word family on the entry page (language-only) | CC BY-SA 4.0 (Wiktionary contributors) | `server/tools/familypacks`, the `family-packs` workflow; pinned, `data-2026-12-29` |
| `fr-exam-b1` | practice-exam questions at about CEFR B1 in the style of the DELF, in the French of France: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text and an article); 562 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) (bundled: `plugins/data/fr-exam-b1`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/fr-exam-b1` |
| `fr-exam-b2` | practice-exam questions at about CEFR B2 in the style of the DELF, in the French of France: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text and an article); 560 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) (bundled: `plugins/data/fr-exam-b2`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/fr-exam-b2` |
| `fr-grammar-hr` | grammar: the same lessons and French examples explained in Croatian for Croatian speakers (`translationOf` `fr-grammar`; bundled: `plugins/data/fr-grammar-hr`, `REVIEW.md`), comparing with Croatian where it helps; reviewed by agents acting as Croatian-speaking teachers of French, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack fr-grammar-hr` |
| `fr-grammar-es` | grammar: the same lessons and French examples explained in Spanish for Spanish speakers (`translationOf` `fr-grammar`; bundled: `plugins/data/fr-grammar-es`, `REVIEW.md`), comparing with Spanish where it helps; reviewed by agents acting as Spanish-speaking teachers of French, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack fr-grammar-es` |
| `fr-grammar-it` | grammar: the same lessons and French examples explained in Italian for Italian speakers (`translationOf` `fr-grammar`; bundled: `plugins/data/fr-grammar-it`, `REVIEW.md`), comparing with Italian where it helps; reviewed by agents acting as Italian-speaking teachers of French, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack fr-grammar-it` |
| `fr-grammar-pt` | grammar: the same lessons and French examples explained in European Portuguese for Portuguese speakers (`translationOf` `fr-grammar`; bundled: `plugins/data/fr-grammar-pt`, `REVIEW.md`), comparing with Portuguese where it helps; reviewed by agents acting as Portuguese-speaking teachers of French, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack fr-grammar-pt` |
| `fr-grammar-ru` | grammar: the same lessons and French examples explained in Russian for Russian speakers (`translationOf` `fr-grammar`; bundled: `plugins/data/fr-grammar-ru`, `REVIEW.md`), comparing with Russian where it helps; reviewed by agents acting as Russian-speaking teachers of French, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack fr-grammar-ru` |
| `fr-grammar-zh` | grammar: the same lessons and French examples explained in Chinese for Chinese speakers (`translationOf` `fr-grammar`; bundled: `plugins/data/fr-grammar-zh`, `REVIEW.md`), comparing with Chinese where it helps; reviewed by agents acting as Chinese-speaking teachers of French, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack fr-grammar-zh` |
| `fr-grammar-ja` | grammar: the same lessons and French examples explained in Japanese for Japanese speakers (`translationOf` `fr-grammar`; bundled: `plugins/data/fr-grammar-ja`, `REVIEW.md`), comparing with Japanese where it helps; reviewed by agents acting as Japanese-speaking teachers of French, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack fr-grammar-ja` |
| `fr-grammar-ko` | grammar: the same lessons and French examples explained in Korean for Korean speakers (`translationOf` `fr-grammar`; bundled: `plugins/data/fr-grammar-ko`, `REVIEW.md`), comparing with Korean where it helps; reviewed by agents acting as Korean-speaking teachers of French, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack fr-grammar-ko` |

## Italian

Italian as a study language with English and German meanings, standard Italian taught (the IPA of Italy); the words
and senses labelled Tuscany, Northern, Southern, Switzerland and other regions are shown and labelled, never taught as
the norm. The Spanish rules apply: one language pair per dictionary pack (it→en or it→de), shared data in language-only
`it-*` packs, every licence read again from the source's own page when the packs are built. The packs are built by
`server/tools/romancepacks --language it` (shared with French), then the frequency, levels and Tatoeba sentence packs in
the same `romance-packs` run. Six packs are pinned on the `data-2026-12-25.2` release (romance-packs run
51871513457, kaikki extracts of 2026-12-26, with every meaning fix of `gloss-overrides-it.tsv`); the two Tatoeba sentence
packs stay on `data-2026-12-25` (run 51819819933, Tatoeba exports of 2026-12-25).

**Sources surveyed (2026-12-25)**

| Source | Use | Licence (as read; read again at build time) | Notes |
|---|---|---|---|
| English Wiktionary via kaikki.org (`kaikki.org/dictionary/Italian/`) | `it-words`, `enwiktionary-it-en`, `it-forms` | CC BY-SA 4.0 / GFDL (we use CC BY-SA) | 743 MB, 624,122 lines, ≈174,000 entries that are no form page; the elided headwords keep their apostrophe (l', dell', c', po'); verb tables mark the stressed vowel of every form (pàrlo, hò), which the build takes off where Italian does not write it, and tag the auxiliary (avere, essere) |
| German Wiktionary via kaikki.org (`kaikki.org/dewiktionary/Italienisch/`) | `dewiktionary-it-de` | CC BY-SA 4.0 / GFDL | 17,872 entries: German meanings are filled from the translation tables of German Wiktionary's German entries, as for Spanish |
| FrequencyWords (`github.com/hermitdave/FrequencyWords`, `content/2018/it/it_full.txt`) | `it-frequency`, `it-levels` | MIT (code), CC BY-SA 4.0 (content) | OpenSubtitles 2018; pinned by commit, size and SHA-256 in `server/tools/ptfrequency/it/pin.json` |
| Tatoeba (`ita`, `eng`, `deu`, links) | `it-sentences-tatoeba-en`, `it-sentences-tatoeba-de` | CC BY 2.0 FR (some CC0 1.0) | the downloads page's licence statement is read at build time; no variety filter (`server/tools/tatoeba/skip-it.tsv` holds the sentences a review drops) |

**Packs**

| Pack | Kind | Licence | Built by |
|---|---|---|---|
| `it-words` | words, IPA of Italy, grammar (gender, plural and feminine forms, contraction parts), conjugation tables with the auxiliary, variety and spelling labels; no meanings | CC BY-SA 4.0 | `server/tools/romancepacks --language it` (the `romance-packs` workflow) |
| `it-forms` | form index: conjugated forms, plurals and feminines (uova of uovo), contraction parts (del: di + il); forms with an apostrophe are headwords instead (dell', da') | CC BY-SA 4.0 | `server/tools/romancepacks` |
| `enwiktionary-it-en` | English meanings | CC BY-SA 4.0 | `server/tools/romancepacks` |
| `dewiktionary-it-de` | German meanings (with the translation-table fill) | CC BY-SA 4.0 | `server/tools/romancepacks` |
| `it-frequency` | frequency ranks (`go run ./tools/ptfrequency --language it`; accents subtitles drop put back) | CC BY-SA 4.0 | `romance-packs` |
| `it-collocations` | words that go together: typical two- to four-word phrases of a word with its partner, for the entry page and the collocation drill, from English Wiktionary's short examples | CC BY-SA 4.0 | `server/tools/collocationpacks` (the `collocation-packs` workflow); pinned, `data-2026-12-29` |
| `it-levels` | estimated A1–B2 levels (`levels --language it`, teachers' A1/A2 placements) | CC BY-SA 4.0 | `romance-packs` |
| `it-sentences-tatoeba-en` | example sentences with English (`go run ./tools/tatoeba italian`; elided words such as l' and dell' kept whole) | CC BY 2.0 FR | `romance-packs` |
| `it-sentences-tatoeba-de` | example sentences with German (the same build) | CC BY 2.0 FR | `romance-packs` |
| `it-decks` | eight theme decks of `it-words` entries by key: survival words and phrases, numbers and time, family, food, drink and the bar, forms of address (tu, Lei, voi), getting around (station, train, bus, tickets), false friends for English and for German speakers; pronunciation and meanings come from the installed Wiktionary packs (bundled: `plugins/data/it-decks`; drafted by an AI model, reviewed by agents acting as native-speaker teachers of Italian, not yet by a person, `REVIEW.md`; the meaning fixes in `server/tools/romancepacks/gloss-overrides-it.tsv`, applied by the Italian packs of release data-2026-12-25.2) | CC BY-SA 4.0 (qinqin contributors; the selection, titles and notes) | written for qinqin; `go run ./tools/romancepacks decks --language it` from `server/tools/romancepacks/theme-decks-it.json` |
| `it-course` | the course from the first sounds to ≈ B1 (bundled: `plugins/data/it-course`, `REVIEW.md`): a sounds-and-spelling start that opens the `it-grammar` sounds lessons, 42 units in ≈ A1–B1 with themes, the `it-grammar` lessons and a reading text set in Italy with English and German translations, and a skip list of 27 forms; no level-list words (each server fills the units from `it-levels`); drafted by an AI model, reviewed by agents acting as native-speaker teachers of Italian and an adjudicator, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `it-exam-a1` | practice-exam questions at about CEFR A1 in the style of the CELI, in standard Italian: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text); 480 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) (bundled: `plugins/data/it-exam-a1`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/it-exam-a1` |
| `it-exam-a2` | practice-exam questions at about CEFR A2 in the style of the CELI, in standard Italian: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text); 480 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) (bundled: `plugins/data/it-exam-a2`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/it-exam-a2` |
| `it-travel` | a specialised travel course beside `it-course` (bundled: `plugins/data/it-travel`, `REVIEW.md`): 12 units from the airport to complaints, with local tips for Italy, its own words looked up in the installed Italian dictionary, sentences to build and dialogues with English and German translations; written for qinqin, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `it-culture` | a specialised culture course beside `it-course` (bundled: `plugins/data/it-culture`, `REVIEW.md`): 12 units on people, everyday life and the country (Italy), its own words looked up in the installed Italian dictionary, sentences to build and reading texts with English and German translations; written for qinqin, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `it-phrasebook` | about 300 travel phrases in 14 situations for the Phrasebook page (bundled: `plugins/data/it-phrasebook`), each with its English and German translation, from the travel course's phrases and new ones; written for qinqin, reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `it-sayings` | proverbs and idioms with their meanings, literal meanings, examples and origins, for the Sayings page and the entry page (language-only) | CC BY-SA 4.0 (Wiktionary contributors) | `server/tools/sayingpacks`, the `saying-packs` workflow; pinned, `data-2026-12-29` |
| `it-families` | which word is made from which (links from Wiktionary's etymologies, derivation meanings and "Derived terms"), for the word family on the entry page (language-only) | CC BY-SA 4.0 (Wiktionary contributors) | `server/tools/familypacks`, the `family-packs` workflow; pinned, `data-2026-12-29` |
| `it-exam-b1` | practice-exam questions at about CEFR B1 in the style of the CELI, in standard Italian: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text and an article); 560 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) (bundled: `plugins/data/it-exam-b1`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/it-exam-b1` |
| `it-exam-b2` | practice-exam questions at about CEFR B2 in the style of the CELI, in standard Italian: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text and an article); 560 questions, about 16 full exams, explanations in English and German. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) (bundled: `plugins/data/it-exam-b2`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/it-exam-b2` |
| `it-grammar-hr` | grammar: the same lessons and Italian examples explained in Croatian for Croatian speakers (`translationOf` `it-grammar`; bundled: `plugins/data/it-grammar-hr`, `REVIEW.md`), comparing with Croatian where it helps; reviewed by agents acting as Croatian-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack it-grammar-hr` |
| `it-grammar-es` | grammar: the same lessons and Italian examples explained in Spanish for Spanish speakers (`translationOf` `it-grammar`; bundled: `plugins/data/it-grammar-es`, `REVIEW.md`), comparing with Spanish where it helps; reviewed by agents acting as Spanish-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack it-grammar-es` |
| `it-grammar-fr` | grammar: the same lessons and Italian examples explained in French for French speakers (`translationOf` `it-grammar`; bundled: `plugins/data/it-grammar-fr`, `REVIEW.md`), comparing with French where it helps; reviewed by agents acting as French-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack it-grammar-fr` |
| `it-grammar-pt` | grammar: the same lessons and Italian examples explained in European Portuguese for Portuguese speakers (`translationOf` `it-grammar`; bundled: `plugins/data/it-grammar-pt`, `REVIEW.md`), comparing with Portuguese where it helps; reviewed by agents acting as Portuguese-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack it-grammar-pt` |
| `it-grammar-ru` | grammar: the same lessons and Italian examples explained in Russian for Russian speakers (`translationOf` `it-grammar`; bundled: `plugins/data/it-grammar-ru`, `REVIEW.md`), comparing with Russian where it helps; reviewed by agents acting as Russian-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack it-grammar-ru` |
| `it-grammar-zh` | grammar: the same lessons and Italian examples explained in Chinese for Chinese speakers (`translationOf` `it-grammar`; bundled: `plugins/data/it-grammar-zh`, `REVIEW.md`), comparing with Chinese where it helps; reviewed by agents acting as Chinese-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack it-grammar-zh` |
| `it-grammar-ja` | grammar: the same lessons and Italian examples explained in Japanese for Japanese speakers (`translationOf` `it-grammar`; bundled: `plugins/data/it-grammar-ja`, `REVIEW.md`), comparing with Japanese where it helps; reviewed by agents acting as Japanese-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack it-grammar-ja` |
| `it-grammar-ko` | grammar: the same lessons and Italian examples explained in Korean for Korean speakers (`translationOf` `it-grammar`; bundled: `plugins/data/it-grammar-ko`, `REVIEW.md`), comparing with Korean where it helps; reviewed by agents acting as Korean-speaking teachers of Italian, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack it-grammar-ko` |

## English

English as a study language, British English taught (owner, 2026-12-24), with German and Croatian meanings and English
definitions: the plan is `docs/superpowers/plans/2026-12-24-english-plan.md` (its §1 is the survey this section records).
American words, spellings and pronunciations are shown and labelled, never taught as the norm. The Portuguese rules
apply: one language pair per dictionary pack (en→en, en→de, en→hr), shared data in language-only `en-*` packs, every
licence read again from the source's own page when the packs are built. The nine remote packs (`en-words`, `en-forms`,
`enwiktionary-en-en`, `dewiktionary-en-de`, `enwiktionary-en-hr`, `en-frequency`, `en-hr-ai`, `en-sentences-tatoeba-de`,
`en-sentences-tatoeba-hr`) are pinned on the `data-2026-12-25` release (english-packs runs 51777364842 and, for the
three meaning packs, 51811891980; kaikki extracts of 2026-12-25); `en-levels` is committed
(`server/tools/englishpacks/REVIEW-levels.md`).

**Sources surveyed (2026-12-24)**

| Source | Use | Licence (as read; read again at build time) | Notes |
|---|---|---|---|
| English Wiktionary via kaikki.org (`kaikki.org/dictionary/English/`) | `en-words`, `enwiktionary-en-en`, `en-forms`, the translation tables of `dewiktionary-en-de` and `enwiktionary-en-hr` | CC BY-SA 4.0 / GFDL (we use CC BY-SA) | 3.4 GB, 1,499,161 entries; IPA labelled by accent (Received Pronunciation, General American); translation tables grouped by sense; only the entries a learner needs are kept (the frequency list's 50,000 most frequent forms, German Wiktionary's words, words with a German or Croatian line) |
| German Wiktionary via kaikki.org (`kaikki.org/dewiktionary/Englisch/`) | `dewiktionary-en-de` | CC BY-SA 4.0 / GFDL | 70,929 entries, ≈11,800 that are no form page |
| FrequencyWords (`github.com/hermitdave/FrequencyWords`, `content/2018/en/en_full.txt`, pinned in `server/tools/englishpacks/pin.json`) | which entries `en-words` keeps; `en-frequency` | MIT (code), CC BY-SA 4.0 (content) | OpenSubtitles 2018 |
| Tatoeba (`downloads.tatoeba.org/exports/per_language/`: `eng`, `deu`, `hrv`, `eng-deu_links`, `eng-hrv_links`) | `en-sentences-tatoeba-de`, `en-sentences-tatoeba-hr` | CC BY 2.0 FR (some sentences CC0 1.0), read from `tatoeba.org/en/downloads` at build time | downloaded by the workflow (the sandbox cannot reach it) |
| Oxford 3000/5000, English Vocabulary Profile, CEFR-J word list | not used | copyrighted or no open licence for redistribution | levels will be estimates, labelled as such |
| kaikki.org's extract of English Wiktionary's English entries (`en-sayings`, `server/tools/sayingpacks`, the `saying-packs` workflow; pinned, `data-2026-12-25`) | English proverbs and idioms with their meanings, examples and origin, for the Sayings page and the entry page (language-only, `-`) | CC BY-SA 4.0 | phrasal verbs and two-word compounds left out |
| kaikki.org's extract of English Wiktionary's English entries (`en-collocations`, `server/tools/collocationpacks`, the `collocation-packs` workflow; pinned, `data-2026-12-29`) | Words that go together: typical two- to four-word phrases of a word with its partner, for the entry page and the collocation drill (language-only, `-`) | CC BY-SA 4.0 | head words limited to `en-frequency`; no meanings |

**Packs** (`ENGLISH_PACKS` in `scripts/check-sources.mjs`, rule s: one meaning language per pack, the source's licence
kept)

| Pack | Kind | Licence | Built by |
|---|---|---|---|
| `en-words` | words, British IPA, American IPA where it differs, US variety and spelling labels; no meanings | CC BY-SA 4.0 | `server/tools/englishpacks` (the `english-packs` workflow) |
| `en-forms` | form index: plurals, verb forms, comparatives, irregular forms (went: go) | CC BY-SA 4.0 | `server/tools/englishpacks` |
| `enwiktionary-en-en` | English definitions | CC BY-SA 4.0 | `server/tools/englishpacks` |
| `dewiktionary-en-de` | German meanings: English Wiktionary's German translation lines, else German Wiktionary's | CC BY-SA 4.0 | `server/tools/englishpacks` |
| `enwiktionary-en-hr` | Croatian meanings from English Wiktionary's Croatian and Serbo-Croatian translation lines (Latin, not marked Serbian, Bosnian or ekavian, tone marks taken off) | CC BY-SA 4.0 | `server/tools/englishpacks` |
| `en-frequency` | word frequency: FrequencyWords' counts added to each form's headword through `en-forms` (went: go), an American spelling's to its British headword (color: colour) | CC BY-SA 4.0 | `server/tools/englishpacks` |
| `en-hr-ai` | **AI English–Croatian meanings**: Croatian meanings for frequent English words whose entries have no Croatian translation line, written by an AI model (Claude, Anthropic) from English Wiktionary's definitions and checked once by agents acting as teachers; not checked one by one | CC BY-SA 4.0 (made from Wiktionary's text, so under its licence) | the AI's answers, committed as `server/tools/englishpacks/ai-glosses.jsonl.gz`, for the entries of the build's `gaps.tsv` |
| `en-levels` (committed in `plugins/data/en-levels`) | estimated A1–B2 word levels, not an official CEFR list: 6,046 words of `en-words` placed by agents acting as teachers of English as a foreign language (British English), each level reviewed once and ordered by `en-frequency` | CC BY-SA 4.0 | `go run ./tools/englishpacks levels` (`levels-placements.tsv`) |
| `en-decks` (committed in `plugins/data/en-decks`) | ten theme decks of `en-words` entries by key: survival, numbers and time, family and people, food and drink, home and town, everyday verbs, describing words in pairs, British and American words, false friends for German and for Croatian speakers; titles and notes in English, German and Croatian; reviewed by agents acting as teachers of British English, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `go run ./tools/englishpacks decks` checks it against `en-words` |
| `en-course` (committed in `plugins/data/en-course`) | the course ≈ A1–B1 with its sounds-and-spelling start; titles and notes in English, German and Croatian, text translations in German and Croatian; no level-list words (the server fills units from `en-levels`). Written by an AI model, reviewed by agents acting as teachers of British English, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `en-travel` | a specialised travel course beside `en-course` (bundled: `plugins/data/en-travel`, `REVIEW.md`): 12 units from the airport to complaints, with local tips for the United Kingdom, its own words looked up in the installed English dictionary, sentences to build and dialogues with German and Croatian translations; written for qinqin, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `en-culture` | a specialised culture course beside `en-course` (bundled: `plugins/data/en-culture`, `REVIEW.md`): 12 units on people, everyday life and the country (the United Kingdom), its own words looked up in the installed English dictionary, sentences to build and reading texts with German and Croatian translations; written for qinqin, reviewed by agents acting as native-speaker teachers and an adjudicator, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `en-phrasebook` | about 300 travel phrases in 14 situations for the Phrasebook page (bundled: `plugins/data/en-phrasebook`), each with its German and Croatian translation, from the travel course's phrases and new ones; written for qinqin, reviewed by agents acting as native-speaker teachers, not yet by a person | CC BY-SA 4.0 (qinqin contributors) | written for qinqin |
| `en-sentences-tatoeba-de` | Tatoeba's English sentences with German translations, filed under `en-words` through `en-forms` | CC BY 2.0 FR (some CC0 1.0); the filing CC BY-SA 4.0 | `go run ./tools/tatoeba english` (the `english-packs` workflow) |
| `en-sentences-tatoeba-hr` | Tatoeba's English sentences with Croatian translations, filed the same way | CC BY 2.0 FR (some CC0 1.0); the filing CC BY-SA 4.0 | `go run ./tools/tatoeba english` |
| `en-grammar-de` (committed in `plugins/data/en-grammar-de`) | grammar: 113 lessons of British English explained in German, 7 sounds lessons with British IPA then ≈ A1–B2 (levels are estimates, qinqin's own selection). Written by an AI model, reviewed by agents acting as British teachers of English and native German speakers, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack en-de` |
| `en-grammar-hr` (committed in `plugins/data/en-grammar-hr`) | grammar: the same lessons and English examples explained in Croatian (`translationOf` `en-grammar-de`), reviewed by agents acting as Croatian teachers of English and native Croatian speakers, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack en-hr` |
| `en-grammar-es` (committed in `plugins/data/en-grammar-es`) | grammar: the same lessons and English examples explained in Spanish (`translationOf` `en-grammar-de`), reviewed by Spanish-speaking teachers of English, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack en-grammar-es` |
| `en-grammar-zh` (committed in `plugins/data/en-grammar-zh`) | grammar: the same lessons and English examples explained in Chinese (Simplified characters) (`translationOf` `en-grammar-de`), reviewed by Chinese-speaking teachers of English, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack en-grammar-zh` |
| `en-grammar-ja` (committed in `plugins/data/en-grammar-ja`) | grammar: the same lessons and English examples explained in Japanese (`translationOf` `en-grammar-de`), reviewed by Japanese-speaking teachers of English, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack en-grammar-ja` |
| `en-grammar-ko` (committed in `plugins/data/en-grammar-ko`) | grammar: the same lessons and English examples explained in Korean (`translationOf` `en-grammar-de`), reviewed by Korean-speaking teachers of English, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack en-grammar-ko` |
| `en-grammar-pt` (committed in `plugins/data/en-grammar-pt`) | grammar: the same lessons and English examples explained in European Portuguese (`translationOf` `en-grammar-de`), reviewed by European Portuguese-speaking teachers of English, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack en-grammar-pt` |
| `en-grammar-ru` (committed in `plugins/data/en-grammar-ru`) | grammar: the same lessons and English examples explained in Russian (`translationOf` `en-grammar-de`), reviewed by Russian-speaking teachers of English, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack en-grammar-ru` |
| `en-grammar-fr` (committed in `plugins/data/en-grammar-fr`) | grammar: the same lessons and English examples explained in French (`translationOf` `en-grammar-de`), reviewed by French-speaking teachers of English, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack en-grammar-fr` |
| `en-grammar-it` (committed in `plugins/data/en-grammar-it`) | grammar: the same lessons and English examples explained in Italian (`translationOf` `en-grammar-de`), reviewed by Italian-speaking teachers of English, not yet by a person (`REVIEW.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-grammar-pack.mjs --pack en-grammar-it` |
| `en-exam-a1` (committed in `plugins/data/en-exam-a1`) | practice-exam questions at about CEFR A1 in the style of the Cambridge English exams, in British English: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text); 480 questions, about 16 full exams, explanations in English, German and Croatian. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/en-exam-a1` |
| `en-exam-a2` (committed in `plugins/data/en-exam-a2`) | practice-exam questions at about CEFR A2 in the style of the Cambridge English exams, in British English: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text); 480 questions, about 16 full exams, explanations in English, German and Croatian. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/en-exam-a2` |
| `en-exam-b1` (committed in `plugins/data/en-exam-b1`) | practice-exam questions at about CEFR B1 in the style of the Cambridge English exams, in British English: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text and an article); 560 questions, about 16 full exams, explanations in English, German and Croatian. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/en-exam-b1` |
| `en-exam-b2` (committed in `plugins/data/en-exam-b2`) | practice-exam questions at about CEFR B2 in the style of the Cambridge English exams, in British English: vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text and an article); 560 questions, about 16 full exams, explanations in English, German and Croatian. Written by an AI model for qinqin and checked by agents acting as native-speaker teachers and blind test takers, not yet by a person; none taken from an exam paper or book, not connected with any exam provider, scores are estimates (`ATTRIBUTION.md`, `AUTHORING.md`) | CC BY-SA 4.0 (qinqin contributors) | written for qinqin; `node scripts/build-exam-pack.mjs --pack plugins/data/en-exam-b2` |

## Pitch accent (#182)

The licence check came first (plan `docs/superpowers/plans/2026-12-04-182-pitch-accent.md`, checked 2026-12-04).
Only CC BY-SA 3.0 or 4.0, or more permissive, data with clear notices is bundled (3.0 accepted in general on
2026-12-20, `LICENSING.md`).

- **UniDic** (NINJAL, © The UniDic Consortium): **bundled** as `unidic-pitch`. Read in the `unidic-lite` 1.0.8 sdist
  on PyPI (SHA-256 `db9d4572d9fdd4d00a97949d4b0741ec480ee05a7e7e2e32f547500dae27b245`, UniDic 2.1.2):
  `unidic_lite/dicdir/COPYING` says "unidic-mecab is copyrighted free software by the UniDic Consortium, and is
  released under any of the GPL (see the file GPL), the LGPL (see the file LGPL), or the BSD License (see the file
  BSD)"; the pack uses the BSD 3-clause text (`dicdir/BSD`, pinned in `plugins/data/UPSTREAM.sha256` as
  `unidic-pitch/LICENSE`). The accent type (`aType`, field 24 of the feature list in `dicrc`) is the consortium's own
  annotation. `scripts/fetch-unidic-pitch.sh` downloads the pinned sdist (SHA-256 checked) and
  `scripts/prepare-unidic-pitch.mjs` extracts the base forms' accents reproducibly (same input, same bytes); a
  refresh is a manual maintainer action with `UNIDIC_LICENCE_CHECKED=<date>`. NINJAL's own download page
  (clrd.ninjal.ac.jp/unidic/, checked by the owner on 2026-12-06 from a copy of the page) lists the
  `unidic-mecab` 2.1.2 releases (`unidic-mecab-2.1.2_bin.zip`, `_src.zip`, `_model.zip`,
  `unidic-mecab_kana-accent-2.1.2_src.zip`, 2013-03-14) and the 2.x/3.x `unidic-cwj` and `unidic-csj` releases
  under "GPL v2.0/LGPL v2.1/New BSD", the same three-way choice as `COPYING`; qinqin keeps the BSD option. The
  page also asks two things that are not licence terms: that anyone who wants to use the dictionaries for profit
  contact NINJAL's Corpus Development Centre first, and that published research which used a dictionary for
  analysis says so and cites the references. qinqin itself is not sold; an operator who runs it for profit should
  read that request (`docs/wiki/Data-and-licences.md` says so). The 1603 "Web Chamame" dictionaries and versions
  before 2.x are not distributed by NINJAL and are not used.
- **Kanjium** (`mifunetoshiro/kanjium`, commit `9ebca4589565c696e7c39e089e2e928ad65f678c`,
  `data/source_files/raw/accents.txt`, SHA-256 `8bd0dd127dab32ceec94cb03ab1ba6b68858ea73421dfa1731af2f373deb4f20`,
  124,137 rows): **not bundled, local only.** Its README says "Everything in this package is licensed under the
  Creative Commons Attribution-ShareAlike 4.0 International license" and asks for the credit "The pitch accent
  notation … were provided by Uros O. through his free database", but neither the README, the licence file nor the
  history of `accents.txt` names where the accents come from. Clear licence, unclear provenance: kept local-only,
  like wordfreq. Its `accents.txt` is already in the `pitch-tsv` layout, so an administrator who accepts it can
  install it as a local pack: put it as `pitch.tsv` in a directory under `plugins/data-local/` with a manifest of
  `"type": "pitch"`, `"format": "pitch-tsv"`, `"language": "ja"`, `"license": "CC BY-SA 4.0"` and its credit line
  as `attribution`, then run `qinqin seed`. The reader takes 124,132 rows from it: two rows are skipped (a reading
  with ・, a downstep past the last mora) and three repeated rows are merged (checked 2026-12-04).
- **Wiktionary** (`wiktionary-pitch`, #451): the Tokyo accent of the `ja-pron` template in English Wiktionary's
  Japanese entries, read from **Wikimedia's dump** of English Wiktionary (<https://dumps.wikimedia.org/enwiktionary/>,
  the `pages-articles` file). #182 left it out because many
  `acc=` values cite the NHK, Daijirin and Shin Meikai dictionaries (`acc_ref`) and no pinned dump could be fetched;
  the owner decided on 2026-12-06 to build it ("We can go and build a wiktionary pitch pack."): the pack takes only
  the accent number, a fact Wiktionary's contributors state and publish under CC BY-SA 4.0, never a dictionary's text
  or layout (plan `docs/superpowers/plans/2026-12-06-451-wiktionary-pitch.md`, Ruling 1). The kaikki.org Japanese
  extract was the first source; it keeps no accent number (checked 2026-12-13), so the pack now reads the templates
  from the dump (the plan's Amendment of 2026-12-13). **Bundled as a remote pack** (#421), generated by `scripts/fetch-wiktionary-pitch.sh`
  from the Wikimedia dump of 2026-12-01, pinned in `scripts/wiktionary-pitch.pin.json` (SHA-256
  `beceef25e518abf8f5df86368da2523cc10d060e545c7fb9efdd7878769b9921`); `scripts/check-sources.mjs` ties the pack to that pin
  through `GENERATED_PACKS`. See the table below.
- **Wadoku**: its licence text could not be read from here (wadoku.de not reachable). Not bundled.
- **NHK 日本語発音アクセント新辞典**: a commercial dictionary, all rights reserved. Not usable.
- **OJAD** (University of Tokyo): no open licence. Not usable.

| Pack | Provides | License | Upstream |
|---|---|---|---|
| **Wiktionary pitch accents** (`wiktionary-pitch`) | Japanese pitch accents: the downstep of the Tokyo accent each Japanese entry's `ja-pron` line states, per written form and kana reading (`docs/contracts/pitch/`) | CC BY-SA 4.0 (Wiktionary's text, CC BY-SA 4.0 and GFDL; the derived data under the same licence) | https://dumps.wikimedia.org/enwiktionary/, `scripts/fetch-wiktionary-pitch.sh` |

- **Licence and attribution.** Wiktionary's text is CC BY-SA 4.0 and GFDL
  (<https://en.wiktionary.org/wiki/Wiktionary:Copyrights>); <https://dumps.wikimedia.org/legal.html> states the
  dumps' terms. The owner records what both pages state in the pin before pinning (the script refuses the
  placeholder). The pack ships the CC BY-SA 4.0 legal code as `LICENSE` (the same file as
  `jmdict/LICENSE`), its manifest credits "Wiktionary contributors" with the dump date and URL, and the notice (shown
  on the Sources page) links Wiktionary, the dump and the licence, says that each word's page history lists its
  authors and that the data is shared under the same licence, and that it may contain errors. `ATTRIBUTION.md`
  records the dump file, its SHA-1 (as Wikimedia publishes it) and SHA-256, the licence check and the changes.
- **What is taken.** From each page's `==Japanese==` section, the `acc=` values of its `ja-pron` templates, read as
  Wiktionary's Module:ja-pron reads them (2026-12-13): accent N belongs to reading N (or the last reading), `h` is 0,
  `a` is 1, `o` is the last mora. Accents of other places (`acc_loc`), compound and phrase accents (`1+0`) and
  malformed values are dropped and counted; `scripts/prepare-wiktionary-pitch.mjs` is reproducible (same dump, same
  bytes). The dump of 2026-12-01 gives 47,515 rows from 54,280 Tokyo accents in 65,427 `ja-pron` templates on 178,702
  Japanese pages; dropped: 723 compound or phrase accents and 132 accents of other places, nothing else.
- **With UniDic.** Per reading the first pack by id that has it wins, whole (contract 128): `unidic-pitch` first,
  `wiktionary-pitch` fills the readings UniDic lacks; when both have a reading and disagree, UniDic's accent is shown
  with UniDic's credit.

## Frequency data

**Jiten** (<https://jiten.moe>, published by Jitensoft) builds word
frequency lists from the Japanese media it analyses (anime and drama
subtitles, novels, visual novels, games, manga and more). The bundled pack is
its **global** list. The publisher states the licence on
<https://jiten.moe/frequency-dictionaries> ("All frequency lists are licensed
under CC BY-SA 4.0.") and in article 6.1 of its terms,
<https://jiten.moe/terms> (version 2026-08-08: frequency lists "licensed under
CC BY-SA 4.0. Within that licence, commercial use is permitted, subject to
attribution and share-alike."); both checked on 2026-11-12.

`scripts/fetch-jiten-frequency.sh` (called by `fetch-seeds.sh`) downloads the
published Yomitan-format file once and writes `plugins/data/jiten-frequency/`:
**unmodified ranks** converted to `freq.csv.gz` (`term,reading,rank`), the
CC BY-SA 4.0 text and the attribution, with exact duplicate rows kept once.
The converted file is shared under the same licence. Refreshing the snapshot
is a one-off **manual** maintainer action, never run in CI or at app runtime:
re-read the two pages above first, then run the script with
`JITEN_LICENCE_CHECKED=<YYYY-MM-DD> JITEN_TERMS_VERSION=<version>` (it refuses
to run without them). Its one request to Jiten is the published file's
download link, the same request the page's "Yomitan" download button makes;
it does not query, iterate or proxy Jiten's API, and the app never contacts
Jiten: lookups use the snapshot only.
In short: a refresh is a single manual download of the published file (see
article 5(b) of the terms), never automated in CI.
`GET /api/frequency-packs` exposes each installed frequency pack's `license`
and `attribution`, and the Sources page lists them.
The new-card order "most frequent first" and the starter decks (Top 500/1000/2000,
#75) use the installed frequency packs only (the first pack of the language by
priority); no additional frequency data is bundled for them, and every starter deck
names its pack and licence. wordfreq was re-checked on 2026-11-16: its data may be
redistributed under CC BY-SA 4.0, but its Chinese list includes jieba's word list of
unknown provenance and SUBTLEX data under an e-mail permission, so it stays
local-only, as do jieba counts, SUBTLEX-CH, the Leiden Weibo corpus, BCCWJ and the
JPDB/Innocent/CC100 lists. An opt-in test seeds the
real bundle and checks lookups against it (about a minute):
`QINQIN_REAL_DATA_TESTS=1 go test ./cmd/qinqin -run RealPacks -v` (from `server/`).

## Character fields used by the map

The importers keep a few per-character attributes for the character map
(`GET /api/characters`):

- **KANJIDIC2**: `<grade>` (school grade, 1–10), `<freq>` (newspaper rank,
  1–2501) and the first stroke count. Every KANJIDIC2 kanji carries
  `src = kd2`, which defines the Japanese universe. Its `<jlpt>` field (the
  pre-2010 scale of four levels) is not imported; JLPT N5–N1 comes from the
  `jlpt-kanji` level list, and a re-seed removes the `jlpt` attr an older import
  stored.
- **Unihan**: `kTotalStrokes` (first count), `kTGHZ2013` (in the standard
  characters list), `kGB0` (GB2312 row: rows 16–55 are level 1, 56–87 level 2) and
  `kGradeLevel` (Hong Kong primary grade). `kGB0` and `kGradeLevel` come from the
  optional `OtherMappings` and `DictionaryLikeData` members of `Unihan.zip`.

Each importer owns exactly these keys (KANJIDIC2 also the retired `jlpt`) and
replaces them on re-seed; CC-CEDICT owns none.

## Character components

The radical and part lookup (`/search/parts`) narrows a character grid by
the Kangxi radical, the parts a learner can see and the total stroke count.
Radicals need no extra data: the Unihan importer keeps each character's
`kRSUnicode` radical number and KANJIDIC2 its classical radical, both as a
`radical` link (`GET /api/characters` serves the number as `k`). Unihan 18.0
has no decomposition field (no `kIDS`), so the parts come from **components
packs** (`type: components`, `format: components-tsv`, `GET /api/components`).

**KanjiVG components** (`kanjivg-components`, Japanese, bundled) is derived
from KanjiVG (<https://kanjivg.tagaini.net>, © Ulrich Apel), tag
`r20260714`, commit `d95a97627fd9fe5b2c8d06ca81e38149609c0c1e`. KanjiVG is
licensed CC BY-SA 3.0, as its README, its `COPYING` and the header of every
SVG state. For each kanji drawing (variant files and non-ideographs skipped)
every nested `kvg:element` group except the kanji itself becomes a part,
deduplicated in document order (語 → 言 口 吾 五 二), at most 32; a part's
stroke count is the stroke count of its own drawing, else the most common
count of its groups. No drawing or stroke data is copied. The derived index
(6,312 kanji, 1,456 parts, about 170 KB) is shared under the same licence,
CC BY-SA 3.0; the pack carries KanjiVG's `COPYING` as `LICENSE` and an
`ATTRIBUTION.md`. `scripts/fetch-kanjivg-components.sh` rebuilds it (a manual
maintainer action that refuses to run without `KANJIVG_LICENCE_CHECKED`).
The elements are graphical, not etymological, so "Show all parts" also lists
some noise parts (二 inside 五).

Decompositions **not bundled**:

- **Chinese components** (`zh-components`, local only): CHISE / cjkvi-ids /
  Make Me a Hanzi decompositions are GPL or LGPL or have unverified chains.
  **CHISE IDS** is GPL-2.0-or-later, **cjkvi-ids** (`ids.txt`) "follows CHISE
  terms" (its other files GPLv2) and **Make Me a Hanzi** `dictionary.txt` is
  LGPL, derived from Unihan and cjklib with an unverified chain, so they stay
  local in `plugins/data-local/` and are never committed or put in the image.
  Prepare one yourself with
  `node scripts/prepare-ids-components.mjs <ids.txt> plugins/data-local/zh-components --id zh-components --license "<as stated>" --attribution "<who, with a link>"`
  and seed `plugins/data-local`; the pack carries the licence its source states.
- **KRADFILE / RADKFILE** (EDRDG, CC BY-SA): the licence family fits, but the
  canonical file and EDRDG's current statement could not be fetched and
  checked when this was built; a later option.

## Level lists

The character map groups by, and entries carry badges from, installed level
schemes (the map reads each scheme's per-level characters from
`GET /api/schemes/{id}/characters`). Seven are bundled: two derived from bundled dictionaries (below), the Kanji Kentei levels from a pinned Rust crate (below), HSK 3.0 characters and
words, generated by `scripts/prepare-hsk-syllabus.mjs` from the official syllabus (see "Chinese:
HSK 3.0" below), and the approximate JLPT kanji and words, generated by `scripts/prepare-level-packs.mjs` and
`scripts/prepare-jlpt-words.mjs` from OpenJLPT pinned by commit (a clone kept outside the repository), the bundled
KANJIDIC2 and, for the words, four more bundled packs and the project's lists (below; the clone commands are in
`scripts/prepare-level-packs.mjs`'s header; each pack's `ATTRIBUTION.md` records the commit and the SHA-256 of the
inputs). Re-running the script on the same files reproduces the packs byte for
byte.

### Japanese

- **Jōyō kanji by school grade** (`joyo-grades`, unit `character`; bundled):
  Grade 1 80, Grade 2 160, Grade 3 200, Grade 4 202, Grade 5 193, Grade 6 191
  and Secondary (KANJIDIC2 grade 8) 1,110, 2,136 kanji in all, generated by
  `scripts/prepare-standard-levels.mjs` from the bundled KANJIDIC2 (CC BY-SA
  4.0, EDRDG; the pack is a derived work under the same licence, its `LICENSE`
  is KANJIDIC2's). Jinmeiyō kanji (grades 9 and 10: 651 and 212) are left out.
  Within a level kanji follow KANJIDIC2's newspaper frequency (none last), then
  code point. A test checks the set against Unihan `kJoyoKanji` (2,136 rows
  with the value `2010`, UAX #38). The map's "Group by" does not offer this
  pack: the built-in "Grade" grouping covers it; badges and search filters use
  it (level sessions do not support character packs yet, issue #57). Evidence (checked 2026-11-15): the
  KANJIDIC2 grade counts above (2020 学年別漢字配当表); the 常用漢字表 and
  学習指導要領 are government notices, outside copyright under Japanese
  Copyright Act art. 13 (2), which supports the derived pack but is not needed
  as a source. Wikipedia's tables (CC BY-SA 4.0) were not used: editor-compiled
  and redundant with KANJIDIC2.
- **Kanji Kentei (漢検) levels** (`kanken-kanji`, unit `character`; bundled): the
  levels of the Japan Kanji Aptitude Test, 10級 80, 9級 160, 8級 200, 7級 202,
  6級 193, 5級 191, 4級 313, 3級 284, 準2級 328, 2級 189, 準1級 1,159, 1級 2,532
  (5,831 kanji). Levels: the `LEVEL_10` … `LEVEL_01` constants of
  `src/exam_lists.rs` in the Rust crate [kanji 2.0.0](https://crates.io/crates/kanji/2.0.0)
  by Colin Woodbury (MIT; source https://github.com/fosskers/rs-kanji, commit
  `1cea075`; the file's SHA-256 is pinned in `scripts/prepare-kanken-levels.mjs`, which refuses any other file),
  which follows the Japan Kanji Aptitude Testing Foundation's 2020 level tables.
  Checked when it was chosen (2026-12-17): 10級 to 5級 equal the KANJIDIC2
  school grades 1 to 6 exactly, 4級 to 2級 together are exactly the 1,110
  secondary jōyō kanji, and the counts of 10級 to 2級 are the Foundation's.
  Provenance of 準1級 and 1級: the crate's doc comment calls its 1級 list "the
  official listing" but names no source, and the Foundation publishes no free
  full list for 準1級 (about 3,000 kanji in all) or 1級 (about 6,000; its lists
  are in the paid 漢検要覧), so those two levels are unverified and may be
  transcribed from the Foundation's book; bundling them under the crate's MIT
  grant is the project owner's decision (2026-12-17); a kanji the crate lists in both stays in 準1級 (396). 2級
  also holds the jōyō table forms 𠮟 剝 塡 頰 beside the crate's 叱 剥 填 頬;
  75 old forms the crate writes as CJK compatibility ideographs (U+FA19 for
  神 …) are the same text as kanji the pack already lists (69 in easier levels, 6
  in 準1級 itself) under Unicode normalisation (NFC), so they are not repeated, and 4 old forms KANJIDIC2
  lacks (悅 敎 淸 靑) are left out, so the seed resolves every entry. Within a level kanji follow
  KANJIDIC2's newspaper frequency, then code point, so the pack is shared under
  CC BY-SA 4.0 (`LICENSE` is KANJIDIC2's; the crate ships no licence file,
  only the SPDX tag `MIT` and its author in `Cargo.toml`, so
  `LICENSE-kanji-crate` is the standard MIT text with that author). Generated by `scripts/prepare-kanken-levels.mjs <kanji-crate-dir>`
  (download commands in its header) and checked against `joyo-grades` by
  `scripts/prepare-kanken-levels.test.mjs`. Not used: the Haskell package
  `kanji` 3.5.0 by the same author (lists from before the 2020 revision, and
  a GPL header in a BSD-3 package). The list is not endorsed by the
  Foundation; "漢検" is its name.
- **Jonathan Waller's JLPT lists** (the levels of `jlpt-kanji` and `jlpt-words`): Jonathan Waller's JLPT
  Resources, the community N5–N1 lists most learning tools use (the site has been offline since December 2026; the
  link is the Wayback snapshot of 2025-11-14, https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/). The site's
  licence statement, quoted by the owner from the Wayback Machine snapshot of 2025-11-14,
  https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/ :

  > Everything on this site (that I'm not selling), is licenced under Creative Commons "BY". Basically this means...
  > use anything here however you like (commercial or non-commercial), but credit my site. (A link would be nice.)

  qinqin reads the lists from **OpenJLPT** (https://github.com/evanclan/OpenJLPT, **CC BY-SA 4.0**), v0.3.0 at
  commit `0d1d3410bec90bd4098a7c72de820543cb4f707c`, which cleans them up, links the words to JMdict and keeps a
  verbatim snapshot of Waller's files (`sources/waller/`); its NOTICE.md credits Waller for the level assignments.
  The clone is kept outside the repository and never committed; the generators read only
  `data/json/kanji/n5.json` … `n1.json`, `data/json/vocab/n5.json` … `n1.json` and `LICENSE`, pinned by SHA-256
  (`scripts/prepare-level-packs.mjs`, `OPENJLPT_SHA256`). Every pack carrying the data credits "Jonathan Waller's
  JLPT Resources (tanos.co.uk), CC BY" with the link and "OpenJLPT (CC BY-SA 4.0)" with its link, and is CC BY-SA
  4.0 (ShareAlike from OpenJLPT). The lists are unofficial approximations: the JLPT publishes none.
- **JLPT kanji (approximate)** (`jlpt-kanji`, unit `character`): Waller's
  kanji levels with qinqin's gap fill. The Japan Foundation and JEES have published
  no kanji list since the 2010 revision of the test, so every N5–N1 list is an
  unofficial reconstruction; this one is labelled approximate in the app.
  Levels N5 (80 kanji), N4 (167), N3 (391), N2 (397), N1 (1,352), easiest
  first, 2,387 in all. **CC BY-SA 4.0** (`LICENSE` is OpenJLPT's, the CC BY-SA 4.0
  legal code; `LICENSE-KANJIDIC2` beside it).
  - Base list: Waller's 2,211 kanji keep their level (N5 79, N4 166, N3 367, N2 367,
    N1 1,232). They are exactly the kanji of kanjiapi.dev's `jlpt.tsv`, the base list
    before 2026-11-30, at the same levels (checked against OpenJLPT 0d1d341), so no
    kanji of Waller's lists moved; kanjiapi.dev's MIT list (of unstated provenance)
    and its notice are gone.
  - Waller's lists leave 172 kanji in no level that OpenJLPT marks `supplementary`
    (jōyō kanji by OpenJLPT's count; 凄 is not jōyō), among them the common 分, 誰
    and 頃. OpenJLPT puts each at the level of the easiest Waller word whose written
    form uses it, otherwise N1. qinqin takes such a word's level only when it is N3
    or harder and the word is not usually written in kana (JMdict `uk`, from the
    bundled JMdict): learners meet 誰, 大丈夫, 貼る, 無くす, 凄い at N5/N4 in kana
    (the teacher review of 2026-11-30). 68 kanji (頃 謎 鍋 畑 … N3; 狙 枕 餅 … N2;
    俺 闇 賭 … N1). The other 104 (分 N5, 無 N3, 坊 N2, 誰 丈 貼 凄 痩 僅 籠 N1,
    岡 阪 埼 茨 栃 阜 N3, 鍵 箸 椅 N1 …) and every other kanji keep qinqin's placement
    from three KANJIDIC2 fields (**CC BY-SA 4.0, EDRDG**): (a) a pre-2010
    four-level JLPT level (`<jlpt>`): 4 → N5, 3 → N4, 1 → N1, 2 → N3 at newspaper
    frequency rank (`<freq>`) 521 or better, else N2 (11 kanji, e.g. 分 N5, 無 N3, 坊 N2, 吾 N1);
    (b) otherwise a jōyō kanji (`<grade>` 1–8) by school grade: grade 1 → N5,
    2 → N4, 3–4 → N3, 5 → N2, 6 and 8 → N1, and N1 with no frequency rank (97
    kanji, e.g. 岡 阪 N3, 誰 鍵 箸 椅 N1); (c) anything else (jinmeiyō name kanji,
    kanji with no grade) stays under "Not in this scheme". Every jōyō kanji has a
    level; Waller's N1 holds 247 jinmeiyō kanji such as 伊, 智, 弘 and 彦. One
    recorded override comes last: 暑 N4 (grade 3, old 4級, 暑い is N5; Waller and
    OpenJLPT have N1; teacher review 2026-11-30).
  - Calibration: the thresholds of (a) and (b) were fitted on the 2,211 reference
    kanji (80%; those whose code point is a multiple of 5 held out), unchanged
    since that set is Waller's. On the held-out kanji the old-level mapping agrees
    with Waller on 83% and the grade rule on 63% of the jōyō kanji; frequency-rank
    thresholds were tried for (b) and did worse (54%). Every reference kanji also
    has an old KANJIDIC2 level, so the grade rule was calibrated on kanji with an
    old level, while it only places kanji without one (91 of its 97 are grade 8,
    all put at N1). A derived level is a rough guide. The numbers are recorded
    next to the constants in the script, and
    `node scripts/prepare-level-packs.mjs --calibrate <openjlpt-dir>` prints them
    again.
  - KANJIDIC2's `<jlpt>` field is still not imported as a scheme of its own.
- **JLPT words (approximate)** (`jlpt-words`, unit `word`; bundled, #219, OpenJLPT
  plan of 2026-11-30): Waller's word levels, a reviewed core list, and qinqin's
  estimate for the words Waller does not list, labelled "≈ N5" … "≈ N1" in the
  app. No official JLPT vocabulary list has been published since 2010. Levels
  ≈ N5 817, ≈ N4 738, ≈ N3 2,331, ≈ N2 2,468, ≈ N1 3,635 words, 9,989 in all:
  43 from reviewed overrides, 629 from the core list (597 of them on Waller's
  lists, 46 at another level), 7,066 at Waller's level, 2,251 estimated.
  - Inputs: OpenJLPT's vocabulary lists (Waller's words, above), the Jiten
    frequency ranks (`jiten-frequency`, CC BY-SA 4.0, Jitensoft), JMdict (`jmdict`,
    CC BY-SA 4.0, EDRDG) for the words, readings and priority tags, the JLPT kanji
    levels (`jlpt-kanji`), the jōyō kanji (`joyo-grades`, KANJIDIC2) and five short
    lists written for qinqin under CC BY-SA 4.0 (`scripts/jlpt-words/`, credit
    "qinqin contributors, CC BY-SA 4.0"): `overrides.tsv` (43 reviewed level
    corrections at any level, each with its reason; teacher review 2026-11-30),
    `core.tsv` (629 N5/N4 textbook words,
    reviewed by agents), `grammar.tsv` (grammar pieces left out), `floor.tsv` (649
    lower bounds: rough speech, violence, fantasy, words too advanced for
    beginners) and `junk.tsv` (143 entries that are no vocabulary), both reviewed
    by agents (#350), and `anchors.tsv` (the regression check). The pack adapts
    OpenJLPT, the Jiten ranks and JMdict, so it is **CC BY-SA 4.0** (`LICENSE` is
    the legal code, the same text as OpenJLPT's); it no longer carries a
    kanjiapi.dev notice.
  - Waller's words (`scripts/prepare-jlpt-words.mjs --openjlpt <dir>`): each
    OpenJLPT word is matched to the JMdict entry its `jmdict_id` names when that
    entry has the word's reading (also without a trailing する, or for an adverb
    without a trailing と or に), else by form and reading; two equal candidates are
    reported, never guessed. 7,798 of 7,811 match (N5 674/674, N4 630/630, N3
    1,658/1,659, N2 1,772/1,778, N1 3,064/3,070; 7,797 by id, 1 by form); the 13
    left (よると, 一段と, おげんきで, しいんと, 煌々と …: set phrases, and an id that
    names another word) are listed in `UNMATCHED.tsv` with the source `waller`. A
    word Waller lists twice keeps the easier level. The reviewed overrides come
    first (counters and suffixes Waller lists at N3/N1: 枚 冊 回 歳 階 ≈ N5; 日本人,
    ない ≈ N5; おばあちゃん ≈ N4; 自信 俺 ≈ N3; 名目 麻薬 急性 ≈ N1), then the core
    list (its teacher review placed basic words such as 週, 円, ジュース at ≈ N5,
    where Waller lists them at N3; 自分, 半分 and 答える left it for Waller's N5),
    then Waller's level, then the estimate. Waller's
    words keep their level even where a rule of the estimate would leave them out
    or hold them back (the floor and junk lists, numbers such as 一人).
  - Estimate, for every other word (rules set by the #219 teacher review of
    2026-11-27): one Jiten rank is matched to the JMdict entry that has most of
    its rows as a written form with that reading (unmatched ranks within the cut
    are listed in `UNMATCHED.tsv` with the source `jiten`, never guessed).
    Grammar pieces and expressions, set phrases, numerals with counters (十人,
    ５分), particles, noise (あああ, っつ) and one-kana fragments are left out.
    Otherwise **frequency is the primary signal**: Jiten rank ≤ 896 ≈ N5,
    ≤ 1,073 ≈ N4, ≤ 2,739 ≈ N3, ≤ 3,881 ≈ N2, ≤ 6,087 ≈ N1. Harder kanji raise a
    word by one level at most, and not at all when JMdict gives it a priority tag;
    kana, usually-kana, ateji and non-jōyō spellings (綺麗) count as kana words. A
    word on JMdict's basic list (ichi1) among its most frequent newspaper words
    goes one or two levels easier, to ≈ N3 at most; such words are in even beyond
    the last cut. Outside the core a word is ≈ N4 or harder, except kana pronouns
    and conjunctions (これ, でも); slang, derogatory and colloquial words and
    interjections not on JMdict's basic lists are ≈ N3 or harder, and words whose
    main sense is archaic or obsolete are left out. The reviewed `floor.tsv` and
    `junk.tsv` (#350) set lower bounds (殺す, 魔法, お前 ≈ N3 or harder) and leave
    out junk. A word whose head form the level import would resolve to another
    entry is named by a form of its own (駆ける is listed as 駈ける).
  - Cuts (`--calibrate --openjlpt <dir>`): R5–R2 are fitted on 80 % of the Waller
    words Jiten ranks to agree exactly with Waller's level (the estimate alone, the
    core switched off; a word it leaves out counts as ≈ N1) and checked on the 20 %
    held out (JMdict sequence number / 10 a multiple of 5): held out 665 of 1,505
    (44.2 %), against 631 (41.9 %) for the cuts shipped before (fitted to the cited
    sizes: R5 1,407, R4 2,432, R3 5,180, R2 7,928, R1 10,466), so the Waller-fitted
    cuts ship. R1 is fitted so the whole list, Waller's words included, holds the
    commonly cited 10,000 words. Per level the agreement is weak below ≈ N1 (≈ N5
    5/140: outside the core nothing but function words is ≈ N5; ≈ N4 41/133,
    ≈ N3 206/356, ≈ N2 57/319, ≈ N1 356/557): a media frequency rank is a weak
    signal for a JLPT level, which is why Waller's levels come first.
  - Why the estimate has these rules: the first estimate (the harder of the kanji
    level and the rank level) put basic words far too hard (嫌い, 暑い, 誕生日 and
    大丈夫 at ≈ N1, 銀行 and 野菜 at ≈ N2), because the JLPT kanji levels put many
    everyday kanji at N1 (暑, 嫌, 僕, 傘: Waller's kanji levels, which follow the
    pre-2010 four-level scale). A kanji *written* is harder than the word *spoken*,
    so the word rules limit the kanji's effect. The core list sets these words
    (嫌い, 暑い, 銀行 ≈ N5), and Waller lists them at N5 too.
  - Evaluation of the estimate alone (no ground truth): 106 of 106 anchor words at
    or under their allowed level (`--calibrate` without OpenJLPT; in the pack, 86
    anchors are placed by the estimate and all hold, 20 keep their Waller level);
    the core words placed by the rules alone (the core switched off) 52.2 % within
    one level (72.9 % with the previous cuts); the #219 and #350 blind spot checks
    by teacher agents were run on the estimate before the Waller levels. A word can
    be a level off; treat a level as a rough guide. The numbers are beside the
    constants in the script and in the #219 plan ("Local follow-up results").
  - The former local-only `jlpt-words` pack ("JLPT (vocabulary)",
    `prepare-level-packs.mjs --jlpt-vocab`) and the CSV base-list option
    (`--base`) are gone.

### Chinese: 通用规范汉字表 levels

- **通用规范汉字表 (2013) levels** (`tgh-chars`, unit `character`; bundled):
  Level 1 (一级) serial 1–3,500, Level 2 (二级) 3,501–6,500, Level 3 (三级)
  6,501–8,105 (3,500 / 3,000 / 1,605), in table order, generated by
  `scripts/prepare-standard-levels.mjs` from the `kTGH` field (`2013:<n>`) of
  `Unihan_OtherMappings.txt` in the bundled Unihan (Unicode License v3; its
  `LICENSE` is Unihan's). The serials run 1–8,105 without a gap. The table is a
  State Council document (国发〔2013〕23号,
  https://www.gov.cn/zwgk/2013-08/19/content_2469793.htm); PRC Copyright Law
  art. 5 (https://www.ncac.gov.cn/xxfb/flfg/flfg_532/202103/t20210309_50530.html) excludes "法律、法规，国家机关的决议、决定、命令和其他具有立法、行政、
  司法性质的文件". On the map a section's count also includes variant forms of listed characters (shown as "incl. N variant forms"). The map keeps its built-in "Common" grouping (GB2312 rows), a
  different split. No 小学/初中/高中 split is offered (see "Level lists considered and not offered").
  Evidence checked 2026-11-15. All 8,105 characters resolve to character
  entries at seed time (the seed line reports 0 unknown forms); that check is the
  opt-in real-pack Go test (`QINQIN_REAL_DATA_TESTS=1`, about 4 minutes), not part
  of the default test run.

### Chinese: HSK 3.0

- **HSK 3.0 (words)** (`hsk-words`, unit `word`; bundled): the word list
  ("HSK 词汇大纲") of the official syllabus 《HSK 考试大纲》 / Syllabus for the
  Chinese Proficiency Test, **edition published 2025-11, effective 2026-07**,
  issued by 中外语言交流合作中心 (Center for Language Education and
  Cooperation, CLEC) and distributed by Chinese Testing International (CTI)
  via https://www.chinesetest.cn (PDF:
  https://hsk.cn-bj.ufileos.com/3.0/%E6%96%B0%E7%89%88HSK%E8%80%83%E8%AF%95%E5%A4%A7%E7%BA%B21219.pdf,
  406 pages).
- **Licence and terms** (both HSK packs): no reuse licence is granted. The
  syllabus is published by 中外语言交流合作中心 (CLEC) and distributed by CTI
  at https://www.chinesetest.cn. The site's
  [Legal Notice](https://www.chinesetest.cn/legal-notice) says that the
  site's content is copyrighted by CTI or the content providers, that whoever
  reproduces it must indicate the source ("Source: www.chinesetest.cn",
  "reproduced from (or quoted from) the Chinese Test Service Website"), and
  that reproducing or quoting it is permitted only as reasonable, good-faith
  quoting for news or informative, free public information. The syllabus PDF
  carries a copy-protection flag (copy: no, change: no). The `hsk-words`
  pack includes only the vocabulary (word) list and the `hsk-chars` pack only
  the list of characters to recognise (认读字), as plain lists of words and
  characters with their levels (and the words' pinyin as lookup readings);
  neither includes the syllabus's descriptions, task and topic lists, the
  lists of characters to write or explanatory text. The Chinese grammar packs
  (`zh-grammar` and its German and Croatian twins), when installed, is listed separately under Grammar lessons
  and uses the syllabus's grammar outline as a topic index, reproducing no
  syllabus text. It includes these lists with
  attribution at the project owner's decision; the legal status of including
  these lists has not been verified (this is not a legal opinion), and no
  licence or public-domain status is claimed. The packs therefore have no `LICENSE` file. Their `manifest.json`
  (`license`: "See CTI Legal Notice; no reuse licence granted"; `attribution`
  starting "Source: www.chinesetest.cn — reproduced from the Chinese Test
  Service Website (CTI); syllabus published by CLEC") and `ATTRIBUTION.md`
  record the publisher, the edition and these terms, and each pack's `notice`
  repeats the terms on the Sources page. The Sources page and the character map
  show that attribution wherever the lists are used.
- **Conversion:** `scripts/prepare-hsk-syllabus.mjs` reads the PDF's
  `pdftotext -tsv` word boxes and keeps each row's level, word and pinyin:
  11,000 rows, serial numbers 1–11,000 with none missing or repeated, HSK 1
  300, HSK 2 200, HSK 3 500, HSK 4 1,000, HSK 5 1,600, HSK 6 1,800, HSK 7–9
  5,600. A level cell such as "1（4）" (apparently the levels of the
  parenthesised parts of speech) keeps its first level; homograph numbers
  (本1, 本2) are removed, and the 41 homographs whose form and pinyin repeat
  an easier row are kept once, leaving 10,959 entries (HSK 1 300, HSK 2 198,
  HSK 3 497, HSK 4 997, HSK 5 1,591, HSK 6 1,792, HSK 7–9 5,584). Each entry
  carries its pinyin as the reading, so the importer prefers the CC-CEDICT
  word with that pinyin (compared toneless). The PDF and any text extracted
  from it are never committed (`.gitignore` lists them); only the pack is.
- **Use:** words carry an "HSK 3.0 (words)" badge with their level; the map's
  "HSK 3.0 (words)" grouping shows the characters the words are written with,
  each at the lowest level of a word using it (3,088 characters: HSK 1 248,
  HSK 2 123, HSK 3 284, HSK 4 441, HSK 5 431, HSK 6 413, HSK 7–9 1,148). These
  derived character levels agree with the syllabus's own character list
  (`hsk-chars`, below) on all but 3 characters. A one-character word (好) links to the character entry, as
  CC-CEDICT gives single characters as characters. Against the bundled
  CC-CEDICT, 2 forms are skipped at seed time ("unknown forms skipped"):
  精彩纷呈 and 口哨儿.

- **HSK 3.0 (characters)** (`hsk-chars`, unit `character`; bundled): the
  character list ("HSK 汉字大纲") of the same syllabus and edition, under the
  same terms (see "Licence and terms" above). The section
  (PDF pages 356–384) has one numbered list of characters to recognise
  (认读字) per level and lists of characters to write (书写字). A
  character's level is the level of the 认读字 list that introduces it:
  HSK 1 246, HSK 2 125, HSK 3 284, HSK 4 441, HSK 5 431, HSK 6 413,
  HSK 7–9 1,148, 3,088 characters, none listed twice. This edition lists
  3,088 characters to recognise, not the "3,000" (300 per level for HSK 1–6,
  1,200 for HSK 7–9) often quoted from the 2021 standard; the count is the
  syllabus's own, not an extraction error. The 书写字 lists
  (HSK 1–2 100, HSK 3 150, HSK 4 150, HSK 5 150, HSK 6 150, HSK 7–9 500,
  1,200 in all) assign no level; each lists only characters recognised at or
  below its level. Each list numbers 1..N with no gap or repeat (the
  converter checks it), and the 汉考国际 watermark is dropped by glyph
  height, not by character, since 汉, 考, 国 and 际 are listed characters.
  Compared with the levels derived from `hsk-words` (each character at the
  lowest level of a word written with it), the two cover the same 3,088
  characters and agree on all but 3: 店 (list HSK 2, word 商店 HSK 1),
  留 (list HSK 2, words HSK 3) and 饺 (list HSK 3, word 饺子 HSK 1). All
  3,088 resolve to character entries at seed time.

The ivankra/hsk30 packs (`hsk30-chars`, `hsk30-words`, an MIT-labelled
community compilation of the 2021 standard) are superseded by the official
word and character lists;
`scripts/prepare-level-packs.mjs --hsk` still generates them into the
gitignored `plugins/data-local/` for local use only.

The JLPT lists are not official releases (the word list is qinqin's estimate); the HSK 3.0 word and character
lists are the official syllabus's. The project is not affiliated with either test.

The hand-written CC0 samples `hsk-mini` and `jlpt-mini` live in `plugins/samples/`,
outside the default seed root (their badges would duplicate the real lists); the
seed tests use them, and the map hides them when they are seeded explicitly.

## Audio

Pronunciation audio is an `audio` pack: an `index.tsv` (word, reading, file,
licence and credit per recording) plus the clip files, imported by
`qinqin seed` into content-addressed files under `<data>/audio/` and shown on
the entry page and after the reveal in study. Every recording is credited on the
Sources page and next to the play button. Without any pack, or without a device
voice, the app shows no play button and works as before.

The licence rule applies unchanged. No audio file, and no index built from a
third party's data, is ever committed: packs live in the gitignored
`plugins/data-audio/` (clear licence, fetched by script, also baked into the
Docker image) or `plugins/data-local/` (unclear or restrictive, never
distributed). Evidence, checked 2026-11-15 (sites that were unreachable that
day are marked unverified):

| Source | Evidence | Verdict |
|---|---|---|
| **Kanji alive** example-word audio (ja; 10,156 clips in the zip, 10,187 claimed by the README; male/female native speakers, 6–12 words per kanji for 1,235 kanji) | https://github.com/kanjialive/kanji-data-media `LICENSE.md` at e1e24d3: "This work by Kanji alive is licensed under a Creative Commons Attribution 4.0 International License"; the README names only two fonts as exceptions. Audio: https://media.kanjialive.com/examples_audio/audio-opus.zip (68,687,036 bytes, Last-Modified 2026-09-04). Word ↔ file mapping in `language-data/ka_data.csv` (`kname`, `examples`). | **BUNDLE-eligible** (licence); not committed to git (size), see Rulings |
| **Wikimedia Commons** pronunciation files (zh, ja) | Licence per file, machine-readable through the API (`prop=imageinfo&iiprop=extmetadata`: `LicenseShortName`, `LicenseUrl`, `Artist`). Samples: `File:Zh-nǐ.ogg` "CC BY 2.0 fr" (Wei Gao, Vion Nicolas); `File:Zh-shi4.ogg` "CC BY-SA 2.0 uk", noted "not a native Mandarin speaker"; `File:Zh-ma1.ogg` missing. Re-checked 2026-11-25 over all expected syllable titles: 301 files exist, 224 CC BY-SA 3.0 us, 51 CC BY-SA 3.0, 17 CC BY-SA 2.0 uk, 9 CC BY 2.0 fr, 50 without an author. | **LOCAL-ONLY** tool with a per-file licence allow-list (see Rulings) |
| **Lingua Libre** (cmn 4,108, jpn 5,616 files on Commons) | Checked 2026-11-25 through the Commons API for cmn: 2,976 files "CC BY-SA 4.0" and 1,132 "CC0", none other, every file with an author (jpn not re-checked). Whole-word coverage of HSK 1-4: 1,100 of 1,992 words. Details: `docs/superpowers/specs/2026-11-26-v080-data-sources.md`. | **BUNDLE-eligible** for cmn (licence), not built yet (needs a maintainer-built pack, see the spec); **LOCAL-ONLY** through the Commons tool until then |
| **hugolpz/audio-cmn** (1,707 syllables, ~8k HSK words) | README: "CC-by-sa. See table upper for authors."; no version; refers to an unreachable Shtooka readme; GitHub shows no licence. | **LOCAL-ONLY** (version unverified) |
| **cjhoward/cedict-tts** | Audio "CC0 1.0 Universal", but "Baidu Speech-generated TTS MP3s"; Baidu's output terms unchecked. | **LOCAL-ONLY** |
| **Tatoeba** audio | https://tatoeba.org/en/downloads: "If the license field is empty, you may not reuse the audio outside the Tatoeba project"; others vary (incl. NC/ND). Sentences, not words. | Out of scope (sentences); LOCAL-ONLY if ever |
| **Forvo** | Proprietary licence since 2019 (https://en.wikipedia.org/wiki/Forvo); API non-profit plan "No commercial use" (https://api.forvo.com/). | **REJECT** |
| **JapanesePod101** (Yomitan's default) | No public licence found. | **REJECT** |
| davinfifield/mp3-chinese-pinyin-sound | Unlicense, but no speaker or source named. | **REJECT** (provenance) |
| Tone Perfect (MSU) | "© Michigan State University", access on request. | **REJECT** |
| **eSpeak NG** (engine GPL-3.0+) | Output not addressed by the project; poor Mandarin/Japanese quality. | **REJECT** for packs (quality) |
| **Piper** voices: zh_CN-huayan (dataset licence "unknown" in MODEL_CARD), ja_JP-hi_fi_captain ("by-nc-sa/4.0") | huggingface.co/rhasspy/piper-voices MODEL_CARDs. | **REJECT** |
| **Coqui XTTS-v2** | "Coqui Public Model License" (non-commercial). | **REJECT** |
| **Kokoro-82M** (v1.0 for ja, v1.1-zh for zh; ONNX by onnx-community) | Both model cards: `license: apache-2.0`; the v1.0 card credits CC BY audio (Koniwa, SIWIS) and names synthetic audio from closed TTS models in its training data. Mandarin voices were graded D and Japanese C here before; the owner accepts them for a model to compare against. | **USE** (owner decisions 2026-12-09, synthesized on the server): the optional speech packs `kokoro-ja` and `kokoro-zh`, fetched by the server when an administrator installs them, never bundled; see "Speech packs (natural voice)" |
| Browser / OS speech (Web Speech API, Android TextToSpeech) | Nothing is distributed: the user's own device voices speak at runtime. | **USE** as fallback |

### Kanji alive (`kanjialive-audio`)

- **Provides:** 10,156 Opus clips of common example words (6-12 per kanji, 1,235
  kanji, male and female native Japanese speakers) with their readings; Japanese
  entries whose written form and reading match one play it.
- **Licence:** Creative Commons Attribution 4.0 International. The repository's
  `LICENSE.md` (pinned commit `e1e24d39fc43e839948a8c7e99743b0994dedad5`) says
  "This work by Kanji alive is licensed under a Creative Commons Attribution 4.0
  International License"; its only exceptions are two fonts, not the audio. The
  pack ships the CC BY 4.0 legal code as `LICENSE` and credits Kanji alive in
  `ATTRIBUTION.md`, its manifest and, per recording, on the entry page.
- **Obtaining it:** `scripts/fetch-audio-kanjialive.sh` downloads the list
  (`language-data/ka_data.csv`), the licence file and `audio-opus.zip`
  (68,687,036 bytes) from the pinned sources, refuses on any SHA-256 mismatch and
  writes `plugins/data-audio/kanjialive-audio`. It needs `curl`, `sha256sum`,
  `unzip` and Node 22 or newer (the Docker stage runs Alpine's Node 22). Nothing it fetches is committed.
- **Docker:** the image builds the pack in its own stage (`--build-arg WITH_AUDIO=1`,
  the default, the same way as `WITH_OCR`). Any build that has to run that stage
  downloads about 69 MB from `media.kanjialive.com` and the data repository, and
  the image grows by about 70 MB; a warm Docker layer cache skips the download until
  the Dockerfile, the scripts or the build args change, but CI without a cache (and
  every fresh release build) fetches each time. The build fails if a pinned checksum
  no longer matches, so a moved or changed upstream file stops it instead of
  shipping something unchecked. To see such a break early, the `audio-stage`
  workflow builds only that stage (`docker build --target audio`, no push) on pull
  requests that touch the Dockerfile, the workflows or the audio scripts, and every
  Monday.
- **When it fails (offline, upstream gone, pin moved):** build with
  `--build-arg WITH_AUDIO=0`. The image then has an empty `/opt/qinqin/audio`,
  `qinqin seed` still works and Japanese entries fall back to the device voice.
  To adopt a new upstream snapshot after reading its licence again, pass the new
  pins as build args (`KANJIALIVE_COMMIT`, `KANJIALIVE_CSV_SHA256`,
  `KANJIALIVE_LICENSE_SHA256`, `KANJIALIVE_ZIP_SHA256`, `KANJIALIVE_ZIP_BYTES`,
  `KANJIALIVE_EXPECTED_CLIPS`, `KANJIALIVE_SNAPSHOT`) and then update the defaults in
  `scripts/fetch-audio-kanjialive.sh`. Idea, not built: a maintainer-run mirror of
  the zip (set `KANJIALIVE_ZIP_URL`; the checksum still has to match) would take
  release builds off `media.kanjialive.com`; it would have to carry the CC BY 4.0
  attribution and licence text with the file.
- **File mapping:** the data repository's `examples-audio/README.md` (pinned by
  SHA-256 in the fetch script) documents it: the files are named by the kanji's
  `kname` prefix plus a suffix `a` to `l` "in alphabetical order" matching the
  readings listed in the `examples` column, and `_06_` is the same in every name.
  The top-level README does not say this. The build also checks it against the data
  it downloads: 10,156 example words and 10,156 files, every kanji has exactly as
  many files as examples, and the file size follows the length of the word's reading
  (correlation 0.78 over all clips, 0.21 when each kanji's files are rotated by one
  position, about 0 for a random pairing). This is evidence from the documentation
  and the data, not from listening.
- **Credit and changes:** the licence text, a link to
  https://creativecommons.org/licenses/by/4.0/ and the names Harumi Hibino Lory and
  Arno Bosse (the Kanji alive credits page lists them as director and assistant of
  the project; the repository's licence file names only "Kanji alive") appear in the
  pack's `ATTRIBUTION.md`, its manifest, on the Sources page and, per recording, as
  a credit line next to the play button. `index.tsv` is marked there as derived from
  `ka_data.csv`; the audio files are unchanged copies.
- **Owner to-do:** nobody has listened to the clips yet. Before relying on the
  mapping, play about ten clips from different kanji and check each against the
  word and reading in `index.tsv` (for example the first rows for `述`, file
  `jutsu-no(beru)_06_a.opus` should say 述語, じゅつご). A mismatch means the
  suffix order differs from the list order; `exampleRows` in
  `scripts/prepare-audio-kanjialive.mjs` is the one place to change.

### Wikimedia Commons and Lingua Libre (`commons-audio-zh`, `commons-audio-ja`, local-only)

Never bundled: the licence is per file, coverage is uneven and the set keeps
changing. `node scripts/fetch-audio-commons.mjs --lang zh --category <Commons
category>` (or `--lang ja`) builds the pack under `plugins/data-local/` from the
public Commons API, at most one request per second with a User-Agent naming the
tool, and `qinqin seed` imports it next to the others. It keeps a file only when
its Commons `LicenseShortName` is CC0, public domain, CC BY or CC BY-SA 2.0 to
4.0 (national ports such as `CC BY 2.0 fr` included); every other licence
(non-commercial, no-derivatives, GFDL, unknown) is skipped and counted. Each kept
clip's licence, credit (the `Artist` field with its HTML removed) and file page
go into the index, and are shown with the play button and under "Per-recording
credits" on the Sources page. `Zh-<pinyin>.ogg` files become syllable clips;
Lingua Libre recordings become word clips without a reading (they match the word
under any reading), and a recording whose title contains digits or Latin letters
is skipped, because it does not say the bare word. Several of these files carry
a note that the speaker is not a native Mandarin speaker; the credit shows the
Commons description, not a quality judgement.

## Speech packs (natural voice)

The natural voice is speech the qinqin server makes itself, so a browser that cannot record the device voice still
gets a model to compare with (Say it), and play buttons can use one voice on every device. The browser only fetches an
ordinary WAV file from its own server; no engine runs in the browser and the Content-Security-Policy is unchanged. Owner
decisions of 2026-12-09: the int8 models for both languages, the engine on the server, the voice on every play button,
and the order clip → AI voice → natural voice → device voice on every platform (Android included). The plan with every
decision is `docs/superpowers/plans/2026-12-09-kokoro-speech-pack.md`; the architecture record is
`docs/architecture/0012-server-speech-engine.md`.

Nothing here is committed or baked into the Docker image. An administrator installs a pack from Server admin → Packs →
Available to install (or `qinqin packs fetch <id>` on a machine with internet, then `qinqin seed --packs`), and the
server downloads exactly the pinned files below, checks each one's size and SHA-256 while it streams, and refuses the
whole install on any mismatch. The pins live in `server/internal/fetchpack/recipes.json` (embedded in the binary);
`scripts/check-sources.mjs` (rule k) checks that this section names each pack, its licence and its pinned commits.

- **Kokoro Japanese voice** (`kokoro-ja`, version `1.0-1939ad2a`, licence as stated: Apache-2.0 AND BSD-3-Clause):
  - Kokoro-82M v1.0 by hexgrad, in the ONNX conversion by onnx-community: `onnx-community/Kokoro-82M-v1.0-ONNX` at
    commit `1939ad2a8e416c0acfeecc08a694d14ef25f2231`: `onnx/model_quantized.onnx` (int8, 92,361,116 bytes), the
    voices `voices/jf_alpha.bin` (female) and `voices/jm_kumo.bin` (male), 522,240 bytes each, and `tokenizer.json`
    (3,497 bytes). Apache-2.0.
  - The Japanese reading dictionary: naist-jdic (Nara Institute of Science and Technology) in jpreprocess's build,
    the release asset `naist-jdic-jpreprocess.tar.gz` of jpreprocess `v0.17.0` (16,484,063 bytes); the server extracts
    only its nine dictionary files (44,450,262 bytes), each pinned. BSD-3-Clause style (the dictionary's copyright
    notice; jpreprocess itself is BSD-3-Clause).
  - Licence files in the installed pack: `LICENSE` (Apache-2.0), `LICENSE-jpreprocess.txt`, `NOTICE-naist-jdic.txt`
    and `ATTRIBUTION.md`, all embedded in the server from `server/internal/fetchpack/licences/`.
  - About 138 MB on the server's disk.
- **Kokoro Chinese voice** (`kokoro-zh`, version `1.1-zh-6cc0f0d2`, licence as stated: Apache-2.0):
  - Kokoro-82M v1.1-zh by hexgrad, in the ONNX conversion by onnx-community: `onnx-community/Kokoro-82M-v1.1-zh-ONNX`
    at commit `6cc0f0d2ebe369a68b0df87c2b65c1af8c0ac3e3`: `onnx/model_quantized.onnx` (int8, 127,356,597 bytes), the
    voices `voices/zf_001.bin` (female) and `voices/zm_010.bin` (male), 522,240 bytes each, and `tokenizer.json`
    (4,944 bytes). Apache-2.0.
  - Licence files in the installed pack: `LICENSE` (Apache-2.0) and `ATTRIBUTION.md`.
  - About 128 MB on the server's disk.

**Piper voices** (German and English, owner decision 2026-12-24, then Spanish, European Portuguese and Russian the
same day; ADR 0012's revision). Each voice is its own pack, so
one voice can be dropped alone if a licence question comes up: deleting its recipe removes it, and nothing of it is in
git, the image or a release. All seven come from
[`rhasspy/piper-voices`](https://huggingface.co/rhasspy/piper-voices) (the repository is tagged MIT; Piper itself,
GPL-3.0-or-later, grants nothing over the voices) at commit `6f75de497640247e030d7607ac2a5fe335b6f8e9`: the `.onnx`
model (63,221,984 bytes each), its `.onnx.json` config and its `MODEL_CARD`, which the pack keeps as
`ATTRIBUTION-MODEL_CARD.md`. Each card's "Training" line was read at that commit to check the whole chain: the voices
retrained in 2026 from a permissively licensed base model (`rdh` or `hifi_tts_92`), as Piper's `COMMERCIAL_USE.md`
lists them.

- **Piper German voice Thorsten (male)** (`piper-de-thorsten`, version `1.5-6f75de49`, licence as stated: CC0-1.0):
  `de/de_DE/thorsten/medium/de_DE-thorsten-medium.onnx`; recordings Thorsten-Voice by Thorsten Müller (CC0), trained
  from the `rdh` base model (CC0). Licence files: `LICENSE-CC0-1.0.txt`, `ATTRIBUTION.md`
  (`PIPER-THORSTEN-ATTRIBUTION.md`) and the model card. About 63 MB.
- **Piper German voice Kerstin (female)** (`piper-de-kerstin`, version `1.5-6f75de49`,
  licence as stated: CC0-1.0 AND CC-BY-4.0): `de/de_DE/kerstin/medium/de_DE-kerstin-medium.onnx`; recordings "kerstin" (CC0), trained from the
  `hifi_tts_92` base model on NVIDIA's Hi-Fi TTS dataset (reader Cori Samuel, CC BY 4.0). Licence files:
  `LICENSE-CC0-1.0.txt`, `LICENSE-CC-BY-4.0.txt`, `ATTRIBUTION.md` (`PIPER-KERSTIN-ATTRIBUTION.md`) and the model card.
  About 63 MB.
- **Piper British English voice Cori (female)** (`piper-en-cori`, version `1.5-6f75de49`, licence as stated:
  CC-BY-4.0): `en/en_GB/cori/medium/en_GB-cori-medium.onnx`; Cori Samuel's LibriVox recordings in NVIDIA's Hi-Fi TTS
  dataset (CC BY 4.0). Licence files: `LICENSE-CC-BY-4.0.txt`, `ATTRIBUTION.md` (`PIPER-CORI-ATTRIBUTION.md`) and the
  model card. About 63 MB.

- **Piper Spanish voice Davefx (male)** (`piper-es-davefx`, version `1.5-6f75de49`, licence as stated: CC0-1.0):
  `es/es_ES/davefx/medium/es_ES-davefx-medium.onnx`; recordings "davefx" of the Open Home Foundation's voice datasets
  (CC0), trained from the `rdh` base model (CC0). Licence files: `LICENSE-CC0-1.0.txt`, `ATTRIBUTION.md`
  (`PIPER-DAVEFX-ATTRIBUTION.md`) and the model card. About 63 MB.
- **Piper European Portuguese voice Tugão (female)** (`piper-pt-tugao`, version `1.5-6f75de49`, licence as stated:
  CC0-1.0 AND CC-BY-4.0): `pt/pt_PT/tugão/medium/pt_PT-tugão-medium.onnx` (stored as `pt_PT-tugao-medium.onnx`,
  as pack file names are ASCII); recordings "tugão" of the Open Home Foundation's voice datasets (CC0), trained from the
  `hifi_tts_92` base model (CC BY 4.0). Licence files: `LICENSE-CC0-1.0.txt`, `LICENSE-CC-BY-4.0.txt`,
  `ATTRIBUTION.md` (`PIPER-TUGAO-ATTRIBUTION.md`) and the model card. About 63 MB.
- **Piper Russian voice Denis (male)** (`piper-ru-denis`, version `1.5-6f75de49`, licence as stated: CC0-1.0):
  `ru/ru_RU/denis/medium/ru_RU-denis-medium.onnx`; recordings "denis" of the Open Home Foundation's voice datasets
  (CC0), trained from the `rdh` base model (CC0). Licence files: `LICENSE-CC0-1.0.txt`, `ATTRIBUTION.md`
  (`PIPER-DENIS-ATTRIBUTION.md`) and the model card. About 63 MB.
- **Piper Russian voice Natasha (female)** (`piper-ru-natasha`, version `1.5-6f75de49`, licence as stated:
  CC-BY-4.0): `ru/ru_RU/natasha/medium/ru_RU-natasha-medium.onnx`; the natasha voice of the SOVA TTS dataset by
  Virtual Assistant, LLC (CC BY 4.0, https://github.com/sovaai/sova-dataset), trained from the `hifi_tts_92` base model
  (CC BY 4.0). Licence files: `LICENSE-CC-BY-4.0.txt`, `ATTRIBUTION.md` (`PIPER-NATASHA-ATTRIBUTION.md`) and the model
  card. About 63 MB.

The model cards state no speaker's sex; female or male was read from each voice's pitch (median 120 to 130 Hz for
Davefx and Denis, 225 to 235 Hz for Tugão and Natasha).

Left out: Russian `irina` (dataset licence "Unknown") and `ruslan` (CC BY-NC-SA 4.0); Spanish `sharvard` (two speakers in
one model, which the speech engine does not serve) and `carlfm` (public domain, but a second male Spanish voice; a
language has at most one voice of each kind); Russian `dmitri` (CC0, a second male Russian voice). No Piper voice with
a clean licence chain exists for Croatian, Lithuanian, Malay or Korean (Lithuanian's is trained from a voice with an
unclear licence, Korean's on non-commercial data), so those languages keep the AI voice or the device voice.

**Licence evidence.** The onnx-community conversions at the pinned commits state only `license: apache-2.0`. The
credits are on hexgrad's own model cards, read on 2026-12-09 at
[`hexgrad/Kokoro-82M` commit `f3ff3571791e39611d31c381e3a41a3af07b4987`](https://huggingface.co/hexgrad/Kokoro-82M/blob/f3ff3571791e39611d31c381e3a41a3af07b4987/README.md)
and
[`hexgrad/Kokoro-82M-v1.1-zh` commit `01e7505bd6a7a2ac4975463114c3a7650a9f7218`](https://huggingface.co/hexgrad/Kokoro-82M-v1.1-zh/blob/01e7505bd6a7a2ac4975463114c3a7650a9f7218/README.md)
(both `license: apache-2.0`). `server/internal/fetchpack/licences/KOKORO-ATTRIBUTION.md`, copied into each pack as
`ATTRIBUTION.md`, quotes them verbatim:

- **CC BY training data (v1.0, `kokoro-ja`).** "The following CC BY audio was part of the dataset used to train
  Kokoro v1.0": [Koniwa](https://github.com/koniwa/koniwa) `tnc` (CC BY 3.0) and
  [SIWIS](https://datashare.ed.ac.uk/handle/10283/2353) (CC BY 4.0). They are credited in the pack's `ATTRIBUTION.md`
  and on the Sources page.
- **The Chinese data (v1.1-zh, `kokoro-zh`).** "The Chinese data was freely and permissively granted to us by
  LongMaoData, a professional dataset company." Credited in the pack's attribution and on the Sources page.
- **Synthetic training audio (caveat).** The v1.0 card lists "Synthetic audio generated by closed TTS models from
  large providers" among its training data, and the v1.1-zh card says "some crowdsourced synthetic English data also
  entered the training mix". This is a note on provenance, not a licence term on users of the model; the owner
  accepted it on 2026-12-09, and it is stated here rather than hidden.

**The code that runs the packs** (in every server binary or in the image's speech engine; see `LICENSING.md`):

- **Speech front ends** (`server/internal/speech/frontend/`, Go): a port of
  [misaki](https://github.com/hexgrad/misaki) (hexgrad, Apache-2.0) at commit
  `d67010ea49951087bd93e86a24f48f877edb2425`: its Japanese path, adapted from cutlet (MIT, Paul O'Leary McCann), and
  its Chinese `ZH_MAP` and initial/final rules, adapted from PaddleSpeech (Apache-2.0). The folder stays Apache-2.0
  (except qinqin's own `sandhi.go`), with `LICENSE-misaki`, `LICENSE-cutlet` and `NOTICE`.
- **The speech engine** (`speech-engine/`, the `qinqin-speech` sidecar, AGPL-3.0-or-later): jpreprocess 0.17.0 (BSD-3-Clause) and
  `ort` 2.0.0-rc.15 (MIT OR Apache-2.0, built without `download-binaries`, so nothing is downloaded at build time),
  with the other crates listed in `speech-engine/THIRD-PARTY.md`.
- **Alpine 3.25 packages in the image** (`WITH_SPEECH=1`, the default): `onnxruntime` 1.30.0 (ONNX Runtime, MIT)
  and its run-time libraries: `abseil-cpp` 20260817.0 (Apache-2.0), `protobuf` 31.1 (BSD-3-Clause; `libprotobuf`
  contains utf8_range, MIT, Yibo Cai and Google) and `re2` 2025.11.05 (BSD-3-Clause); libgcc, libstdc++ and icu are in
  the image already through Tesseract. Alpine's packages install no licence files, so the texts are committed in
  `speech-engine/licences/alpine/` and copied to `/usr/share/licenses/qinqin-speech/` in the image, with
  `protoc --notices` as `alpine/protobuf-NOTICES.txt`. For the Piper voices: `espeak-ng` 1.52.0
  (GPL-3.0-or-later, Jonathan Duddington, Reece H. Dunn and contributors; its phonemes for the Piper languages, loaded
  by the sidecar at run time) with `pcaudiolib` 1.3 (GPL-3.0-or-later) and `alsa-lib` 1.2.16.1 (LGPL-2.1-or-later).
  The phoneme-to-id step (`server/internal/speech/piper/`) is qinqin's own Go, written from Piper's documented format
  and checked against piper-tts 1.9.2's output.

**Left out on purpose:**

- misaki's `ja_words.txt` (word spacing only; its provenance is not stated);
- pypinyin's and phrase-pinyin-data's phrase tables (MIT on the repository, but scraped from zdic.net and taken from
  CC-CEDICT) and sherpa-onnx's `lexicon-zh.txt` (provenance unknown). Chinese readings come from the card's pinyin or
  from the server's installed dictionaries; no new pinyin data is added.

**Considered and not taken:**

- **sherpa-onnx's `kokoro-int8-multi-lang-v1_1` repack**: its tarball carries GPL espeak-ng-data and the unknown
  `lexicon-zh.txt`, and it is a repack; the official onnx-community conversion is fetched instead, with the voices as
  separate files.
- **An engine in the browser** (revision 1 of the plan: onnxruntime-web with a download on each device): it needs
  `'wasm-unsafe-eval'` in the Content-Security-Policy, so the owner chose the server (2026-12-09).
- **Supertonic**: its model licence is OpenRAIL-M, a licence with use restrictions, not an open licence the project
  accepts.
- **A Spanish natural voice** (not taken on 2026-12-09, taken later): every Spanish grapheme-to-phoneme front end
  available is GPL espeak-ng, which the then MIT code did not take. Since the code is AGPL (PR 964), espeak-ng is in
  the image for the Piper voices, and Spanish speaks with `piper-es-davefx` (above).

## Local-only data

Data whose licence is unclear or restrictive is never committed. It can live
in `plugins/data-local/`, which `.gitignore` excludes: `qinqin seed` with no
`--packs` imports `plugins/data` and then `plugins/data-local` when that
directory exists (or name the roots: `--packs plugins/data,plugins/data-local`).
The app works without anything there; frequency packs only reorder lookup
results. A level pack added there appears as a grouping on the character map;
see "Level packs" below.

Under Docker the image holds only its bundled packs (`/opt/qinqin/packs`):
`docker compose exec qinqin qinqin seed` does not see the host's
`plugins/data-local` unless it is mounted. Add a volume such as
`./plugins/data-local:/opt/qinqin/local:ro` to the service and seed with
`docker compose exec qinqin qinqin seed --packs /opt/qinqin/packs,/opt/qinqin/local`.

A frequency pack is a directory with a `manifest.json` and its data:

- a Yomitan frequency dictionary: put the `.zip` as downloaded (or its
  unpacked `index.json` and `term_meta_bank_*.json`) in the directory, with
  `"format": "yomitan-freq"`;
- a CSV: `freq.csv` or `freq.csv.gz` with the header `term,reading,rank`
  (an empty reading applies to any reading), with `"format": "freq-csv"`.

```json
{
  "id": "my-freq",
  "name": "My frequency list",
  "version": "2026-11-12",
  "type": "frequency",
  "language": "ja",
  "license": "as stated by its publisher",
  "attribution": "who made it, with a link",
  "format": "yomitan-freq"
}
```

`license` and `attribution` are required. Then run `qinqin seed`. Packs keep
the order they were first imported in, and the first pack with data for a word
decides its frequency ordering, so with the default roots the bundled Jiten
list comes first.

Researched and **not bundled** (no redistribution; use locally only, if their
terms allow it):

- **BCCWJ** frequency lists (NINJAL): licensed for research and education only.
- **JPDB** frequency lists: built from scraped data; no licence from the source.
- **SUBTLEX-CH**: terms of use unclear.
- **Leiden Weibo corpus** frequencies: non-commercial licence.
- **wordfreq** (zh) and **jieba** word counts: provenance of the underlying
  counts unclear.

### Level lists considered and not offered

TBCL (臺灣華語文能力基準, NAER) and the mainland school curriculum character tables (小学/初中/高中) were considered and dropped (no redistribution licence; not needed); the old TOCFL 華語八千詞 list (withdrawn in 2021, no licence ever stated) and grade splits copied from textbooks (publisher copyright) were rejected.

## Stroke-order data

- **Hanzi Writer stroke data** (`hanzi-writer-strokes`, fetched at build time):
  stroke-order animation data (`hanzi-writer-data`, derived from the Make Me a
  Hanzi dataset), licensed under the **Arphic Public License** and used
  unmodified.

It is a data pack of type `strokes` (see the wiki's Data-pack-format page), not
part of the web bundle or the binary. `scripts/prepare-strokes-pack.mjs` builds it
from the `hanzi-writer-data` version pinned in `apps/web/package-lock.json` (a
devDependency); the Docker image builds it in its web stage and ships it under
`/opt/qinqin/strokes`, and a checkout builds it into the gitignored
`plugins/data-strokes/` (a default seed root when present):

    npm --prefix apps/web ci
    node scripts/prepare-strokes-pack.mjs --out plugins/data-strokes/hanzi-writer-strokes

The pack carries the package's `ARPHICPL.TXT` as `LICENSE` (the script refuses to
build when it differs from `apps/web/static/ARPHICPL.TXT`) and an
`ATTRIBUTION.md`; both are stored at import and travel inside the
`strokes.hanzi-writer-strokes` data package. The server answers
`/hanzi/U<HEX>.json` from the installed pack, and the Sources page credits it in
its stroke data section (from `GET /api/stroke-packs`). The full licence text is
committed at `apps/web/static/ARPHICPL.TXT` (copied verbatim from the
`hanzi-writer-data` package) and is served by the running app at `/ARPHICPL.TXT`.

Attribution: [Make Me a Hanzi](https://github.com/skishore/makemeahanzi),
[hanzi-writer-data](https://www.npmjs.com/package/hanzi-writer-data).

- **KanjiVG stroke data** (`kanjivg-strokes`, Japanese, fetched at build time; #62): the stroke order of kana, the
  Japanese forms of kanji and the iteration marks (6,614 characters) from
  [KanjiVG](https://kanjivg.tagaini.net), © Ulrich Apel, tag `r20260714`, commit
  `d95a97627fd9fe5b2c8d06ca81e38149609c0c1e`, licensed **CC BY-SA 3.0** (README and `COPYING`, checked 2026-11-26). 3.0 is
  below the project's usual CC BY-SA 4.0 floor; the owner accepted it for KanjiVG on 2026-11-26 (`LICENSING.md`).
  KanjiVG stores each stroke as the centre line of the pen. The pack is an **adaptation**: `scripts/prepare-kanjivg-strokes.mjs`
  samples each path into a median (a short polyline) and widens it by 2.75 KanjiVG units on each side, with round caps,
  into the outline the stroke-data format needs (Hanzi Writer's: strokes and medians in a 1024 box, y up, baseline 900),
  so the writing pad and the stroke player read it like any other strokes pack. Stroke order and direction are
  KanjiVG's own; variant drawings (`-Kaisho` and so on), Latin and symbols are not included. The pack says it was
  changed (manifest `notice`, `ATTRIBUTION.md`) and stays under CC BY-SA 3.0.

It is a data pack of type `strokes` with `languages: ["ja"]`, built by `scripts/fetch-kanjivg-strokes.sh` (a pinned
clone: the tag's commit, the SHA-256 of `COPYING` from `plugins/data/UPSTREAM.sha256` and the README's licence line are
checked, and any difference stops the build) into the gitignored `plugins/data-strokes/kanjivg-strokes`; the Docker
image builds it in its own `kanjivg` stage and ships it under `/opt/qinqin/kanjivg` (`--build-arg WITH_KANJIVG=0`
skips it). The share-alike position of the project: like every BY-SA pack it stays its own data pack, served by the
running server (`GET /hanzi/U<HEX>.json?lang=ja`, `docs/contracts/strokes/`), and is **never** compiled into the Go
binary (`go:embed`), put in the web build or bundled in the Android app. For a character both packs carry, the
language decides which serves it: a Japanese reader gets KanjiVG's shapes, a Chinese one the Make Me a Hanzi shapes.

## Themes

Colour themes are packs of type `theme` (format `themes-json`, see
`docs/contracts/themes/`). These packs are **built into the server binary**
(`server/internal/themes/builtin/<id>/`: `manifest.json`, `themes.json` and the
upstream `LICENSE`, copied verbatim) and are always present; the Sources page
credits them from `GET /api/themes`. Only colour values are taken from each
project (no code, fonts or images); every third-party palette is under the MIT
licence, checked against the upstream LICENSE file on 2026-11-17, and the qinqin
packs are the project's own work under CC BY-SA 4.0 (the full legal code as their
`LICENSE`; credit "qinqin contributors, CC BY-SA 4.0", https://github.com/Elaktrato/qinqin). Each pack's LICENSE
ships inside the server binary and reaches users verbatim: `GET /api/themes`
serves it as the pack's `licenseText`, and the Sources page shows it under the
Themes table. The eight themes of
the approved design use the mockup's values, cross-checked against the
upstream palettes; two mockup values that belonged to another variant are
corrected (Rosé Pine's `pine` accent is `#31748f`, not Moon's `#3e8fb0`; Rosé
Pine Dawn's text is the current palette's `#464261`, not the former `#575279`).

- **qinqin** (`qinqin`, built in): Day, Night, Deep. CC BY-SA 4.0, qinqin contributors. The
  owner's own palette (`#ffffff #0ce6f2 #0098db #1e579c #203562 #252446
  #201533`); the palette has no red, orange or green, so the state and grade
  colours were added beside the blues. Day and Night are the default light and
  dark themes and are also compiled into the web app as the first-paint and
  offline fallback (`apps/web/src/lib/theme/fallback.ts`, pinned to the pack's
  `themes.json` by a test); the web app serves the same CC BY-SA 4.0 text at
  `apps/web/static/QINQIN-LICENSE.TXT` (the pack's `LICENSE`, byte for byte)
  and credits it under "Built into the app".
- **qinqin extras** (`qinqin-extras`, built in): Neon Day and Night, Pigments
  Celadon and Indigo, Pop Bubblegum and Grape. CC BY-SA 4.0, qinqin contributors. Three further
  directions: Neon's ink-grey surfaces with neon accents; Pigments' painter's
  accents 胭脂 rouge, 朱 vermilion, 藤黄 gamboge, 石绿 malachite, 群青
  ultramarine and 紫 violet; Pop's tinted surfaces and clashing
  complementaries.
- **Catppuccin** (`catppuccin`, built in): Latte, Frappé, Macchiato, Mocha.
  MIT, © 2021 Catppuccin. [catppuccin/palette](https://github.com/catppuccin/palette)
  (`palette.json` 1.8.0, commit `07d02aa110ef`). The light flavour uses mantle
  for raised surfaces and surface0 for lines, as in the design.
- **Rosé Pine** (`rose-pine`, built in): Rosé Pine, Moon, Dawn. MIT, © mvllow.
  [rose-pine/palette](https://github.com/rose-pine/palette) (commit `92af52b465ab`).
- **Nord** (`nord`, built in): MIT, © 2016-present Sven Greb.
  [nordtheme/nord](https://github.com/nordtheme/nord) (commit `1cef71605416`).
  The frame (`#242933`) and the secondary text (`#a3adc2`) are shades between
  Nord's colours, as in the design.
- **Gruvbox** (`gruvbox`, built in): the dark theme with the bright accents.
  MIT, © 2018 Pavel Pertsev. Colours from
  [morhetz/gruvbox](https://github.com/morhetz/gruvbox) (`colors/gruvbox.vim`,
  commit `ef8864bb42bf`), whose README and `package.json` state MIT but which
  ships no licence file; the `LICENSE` is the MIT text of the maintained fork
  [gruvbox-community/gruvbox](https://github.com/gruvbox-community/gruvbox)
  (`LICENSE.md`, commit `180ad8597134`), naming the same author.
- **Dracula** (`dracula`, built in): MIT, © 2020 Dracula Theme.
  [dracula/spec](https://github.com/dracula/spec) (`dracula-spec.md`, commit
  `ccf5974d14ec`). Its secondary text colour (Comment) is below 4.5:1 on the
  background, as upstream.
- **Tokyo Night** (`tokyo-night`, built in): the Night variant. MIT,
  © 2018-present Enkia. [tokyo-night/tokyo-night-vscode-theme](https://github.com/tokyo-night/tokyo-night-vscode-theme)
  (commit `7c0f11eaef32`; the original theme, not the Apache-2.0 Neovim port).
- **Everforest** (`everforest`, built in): Everforest Dark, medium contrast.
  MIT, © 2019 sainnhe. [sainnhe/everforest](https://github.com/sainnhe/everforest)
  (`palette.md`, commit `85a86eb62409`).
- **Kanagawa** (`kanagawa`, built in): Kanagawa Wave. MIT, © 2021 Tommaso
  Laurenzi. [rebelot/kanagawa.nvim](https://github.com/rebelot/kanagawa.nvim)
  (`lua/kanagawa/colors.lua`, commit `bb85e4bfc8d8`).

Measured contrast (`docs/contracts/themes/README.md`, "Contrast") is reported,
never a reason to leave a theme out; every built-in theme reaches 4.5:1 for
text on its panel and for button text on its default accent. An administrator can add more themes by uploading a theme
pack (Settings → Data), whose review shows the measured contrast.

## Graded readers (Reader, #231)

`server/internal/library/sources/graded/texts/zh.json`, `ja.json`, `de.json`, `ru.json`, `pt.json`, `ms.json`, `es.json`, `lt.json`, `fr.json`, `it.json`, `en.json` and `ko.json` (embedded in the
server) are the Reader's graded readers: 20 Chinese texts (≈ HSK 1–4), 15 Japanese texts (≈ N5–N3) and 15 each in
German, Russian, European Portuguese, Malay, Spanish, Lithuanian, French, Italian and English (A1–B1 of `de-levels`, `ru-levels`, `pt-levels`, `ms-levels`, `es-levels`,
`lt-levels`, `fr-levels`, `it-levels`, `en-levels`) and 10 Korean texts (Beginner and Intermediate of `ko-levels`), five a level, stories, dialogues and
informational texts, and longer stories in chapters (three each in Chinese, Japanese, German, Russian, European Portuguese, Spanish, Lithuanian, Malay, French, Italian and English and two in Korean, each chapter checked on its own), each with its proper names and the glossed words above its level (a reading and a short English
meaning). The **project wrote them** (CC BY-SA 4.0, credit "qinqin contributors, CC BY-SA 4.0"; `NOTICE`); no third-party
text was copied. They are checked against the word level lists (`hsk-words`, `jlpt-words`, `de-levels`, `ru-levels`,
`pt-levels`, `ms-levels`, `es-levels`, `lt-levels`, `fr-levels`, `it-levels`, `en-levels`, `ko-levels`) with the shipped dictionaries (CC-CEDICT, JMdict, English Wiktionary's German, OpenRussian with ru-forms,
pt-words with pt-forms, English Wiktionary's Malay and ms-en-ai with ms-forms, es-words with es-forms,
lt-words and lt-words-ai with lt-forms and lt-forms-ai, fr-words with fr-forms, it-words with it-forms, en-words with en-forms, ko-words with the ko-lemma rules), which are not part of the files. They were **reviewed by agents acting as teachers,
not yet by a person** (two teachers and an adjudicator per language, a third teacher for the German, Russian,
Portuguese, Malay, Spanish, Lithuanian and Korean texts after the fixes; for French, Italian and English two teachers, then a fresh teacher in each of three more rounds, the builder deciding; notes: `texts/REVIEW.md`); `humanReviewed` stays
`false`. A text added to a library keeps the credit as the book's attribution and licence note; the Sources page credits
them under "Built into the app" (`apps/web/src/lib/sources/coreCredits.ts`). Format: `docs/contracts/graded/README.md`. No pack type (record 0008; plan Ruling 2).

## Suggested news feeds (Reader)

`server/internal/library/feeds/suggested.json` lists the addresses of a few Chinese, Japanese, German, Russian,
Portuguese, Malay, Lithuanian, British English and French news and reading feeds, with a rough level. **Only the addresses are shipped**, no text: a learner's server
fetches a feed when the learner opens it, and an article becomes a book of that learner's library when they read it,
as a web page import does (the book keeps the article's link and the feed's name). The articles belong to their
publishers. Check the list with `QINQIN_FEED_CHECK=1 go test ./internal/library/feeds -run SuggestedLive` (from
`server/`).

## Reader text sources

The Reader (see `docs/wiki/Reader.md`) imports public-domain works on user request. Nothing
from these sources is bundled; each imported book stores its source link,
attribution, and a licence note, which the Reader shows. The app
credits both sources, and `opencc-js` below, on the Sources page among its own
credits (`apps/web/src/lib/sources/coreCredits.ts`).

- **Aozora Bunko** (<https://www.aozora.gr.jp/>) — only works in the public domain
  are listed or importable: the catalog's work copyright flag **and** person
  copyright flag must both say no copyright, and a row that does not is skipped
  (fail closed). The catalog is used under CC BY 4.0, as stated on aozora.gr.jp,
  and each book keeps its 底本 (source edition) credit.
- **Project Gutenberg** (<https://www.gutenberg.org/>) — text ebooks from the
  catalog. The catalog CSV has no rights column, so each imported
  book carries the note "Distributed by Project Gutenberg as public domain in the
  USA; copyright status elsewhere may differ." A book is fetched only when a user
  imports it, one book per request, with requests rate limited and cached.
- **Wikisource** was considered and left out of v1 pending a licence check.
- **LibriVox audiobooks** (<https://librivox.org/>, recordings on <https://archive.org/>) — the Audiobooks
  shelf (`server/internal/library/sources/librivox/books/`, `docs/contracts/audiobooks/README.md`). LibriVox dedicates
  its recordings to the public domain; they are not bundled, the server fetches a chapter's MP3 from archive.org when a
  user first plays it. Each shelf book ships its text, cut from the library page named in the book: a Project
  Gutenberg ebook (licence header and footer removed), an Aozora Bunko file (<https://www.aozora.gr.jp/>, works out of
  copyright only, free to use as its guidelines say; ruby readings and editorial notes removed) or a Wikisource page
  (<https://wikisource.org/>, public-domain works only; site menus and notes removed), and the timings of its words on the
  recording, which `scripts/audiobooks/` makes in CI (`.github/workflows/audiobooks.yml`) with the speech models
  `jonatasgrosman/wav2vec2-large-xlsr-53-{german,english,french,spanish,italian,portuguese,russian,japanese,
  chinese-zh-cn}` (Apache-2.0) and, for Chinese and Japanese, pypinyin (MIT) and pykakasi (GPL-3.0); all of these are
  build tools only, nothing of them ships. Only books whose authors, translators and editors died more than 70 years
  ago go on the shelf, so the texts are public domain in the EU as well as the US.

## Conversion library

Traditional/simplified conversion in the Reader runs in the browser with
[`opencc-js`](https://github.com/nk2028/opencc-js), whose package metadata gives
the licence as `MIT AND Apache-2.0`: the library code is MIT, and its conversion
dictionaries are generated from [`opencc-data`](https://github.com/nk2028/opencc-data)
under the Apache License, Version 2.0. It is bundled in the web build and loaded
only when a script conversion is selected. The Sources page credits it (an entry of
`apps/web/src/lib/sources/coreCredits.ts`), and both
licence texts are committed at `apps/web/static/OPENCC-JS-LICENSE.TXT` and
`apps/web/static/OPENCC-APACHE-2.0.TXT` (copied verbatim from the `opencc-js`
package; a web test keeps them identical) and served by the running app at
`/OPENCC-JS-LICENSE.TXT` and `/OPENCC-APACHE-2.0.TXT`.

## PDF reading (pdf.js)

The Reader reads the PDFs a person adds on their device (#469) with
[pdf.js](https://github.com/mozilla/pdf.js) (`pdfjs-dist` 6.5.438, pinned in `apps/web/package.json`). It is not in
the app's own chunks: `apps/web/scripts/pdfjs.mjs` copies the files below from the package into one folder of the build,
`_app/immutable/pdfjs-6-5-438/` (about 3.4 MB, left out of the service worker's precache), and the Reader loads them
only on the PDF path. The Sources page credits it (an entry of `apps/web/src/lib/sources/coreCredits.ts`), and each
licence text is committed in `apps/web/static/`, copied verbatim from the package (a web test keeps them identical) and
served by the running app.

| What | From the package | Licence | Licence text |
| --- | --- | --- | --- |
| The library and its worker | `build/pdf.min.mjs`, `build/pdf.worker.min.mjs` | Apache-2.0 (Mozilla Foundation) | `apps/web/static/PDFJS-LICENSE.TXT` |
| The CMaps (the text of CJK PDFs that use a predefined CMap; 168 files, each fetched by name only when a PDF needs it) | `cmaps/*.bcmap` | BSD-3-Clause (Adobe Systems Incorporated) | `apps/web/static/PDFJS-CMAPS-LICENSE.TXT` |
| The JavaScript build of the JBIG2 and CCITT decoder (scanned pages) | `wasm/jbig2_nowasm_fallback.js` | BSD-3-Clause (The PDFium Authors); pdf.js's wrapper Apache-2.0 | `apps/web/static/PDFIUM-JBIG2-LICENSE.TXT` |
| The JavaScript build of the JPEG 2000 decoder | `wasm/openjpeg_nowasm_fallback.js` | BSD-2-Clause (OpenJPEG: UCL and others); pdf.js's wrapper BSD-2-Clause (Mozilla Foundation) | `apps/web/static/OPENJPEG-LICENSE.TXT`, `apps/web/static/PDFJS-OPENJPEG-LICENSE.TXT` |

**Not shipped**, though the package has them: the WebAssembly builds (`*.wasm`: the app's content security policy
allows no WebAssembly, so pdf.js runs with `useWasm: false` and imports the JavaScript decoders above), the standard
fonts (`standard_fonts/`: FoxitSans and friends under Foxit's licence, Liberation under the SIL OFL; the app fetches no
font, so glyphs come from the PDF itself), the ICC profile (`iccs/`, CC0), QuickJS (`quickjs-eval.*`, MIT: pdf.js's
sandbox for PDF scripts, which the app never runs), the scripting sandbox and the viewer (`web/`). The optional
`@napi-rs/canvas` the package names (MIT) is a Node.js canvas for pdf.js outside a browser; it is installed for the
web tests only and never bundled.

The e2e fixtures `apps/web/e2e/fixtures/pdf/*.pdf` are made by `render.py` beside them: the texts are the project's
own; `zh-text.pdf` embeds a subset of Noto Sans SC and `zh-scanned.pdf` is pictures drawn with it (SIL Open Font
License 1.1, which puts no terms on documents made with the font; the files `scripts/prepare-font-pack.mjs` pins);
`ja-vertical.pdf` names the Adobe-Japan1 font HeiseiMin-W3 without embedding it (no font data in the file).

## Offline OCR models (journal photos)

The Docker image's offline photo reading is [Tesseract](https://github.com/tesseract-ocr/tesseract) 5
(Apache-2.0; it links Leptonica, BSD-2-Clause) with models from
[tesseract-ocr/tessdata](https://github.com/tesseract-ocr/tessdata) tag 4.1.0, Apache-2.0. None of it is
committed or compiled into the binary; `--build-arg WITH_OCR=0` leaves all of it out.

- **Alpine packages** `tesseract-ocr` and `tesseract-ocr-data-{eng,chi_sim,chi_tra,jpn}` (Alpine 3.22's APKBUILD
  builds the models from tessdata 4.1.0; unpinned, like every apk in the image).
- **`jpn_vert`** (vertical Japanese, #152): Alpine packages no `_vert` model, so `scripts/fetch-tessdata-vert.sh`
  (the Dockerfile's `tessdata` stage) downloads `jpn_vert.traineddata` (3,039,939 bytes, SHA-256
  `36879c1aa07634302c9dcb2c1ed4f8fb347c705ad7522dd693ee2e9d68028a79`) and `LICENSE` (SHA-256
  `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`, Apache-2.0) from tessdata commit
  `4767ea922bcc460e70b87b1d303ebdfed0897da8` (tag 4.1.0) and refuses on any mismatch. The licence is byte-identical to
  `apps/web/static/TESSERACT-APACHE-2.0.TXT`; the image also keeps it in `/usr/share/licenses/tessdata-jpn_vert/`.
  Under the owner's 20 MB line for a build argument of its own, so it follows `WITH_OCR`.

The Sources page credits Tesseract (with the models it ships) and Leptonica through the journal feature. The vertical
test photo `server/internal/journal/testdata/vertical-ja.jpg` is the project's own text (CC BY-SA 4.0) set in Noto Sans
JP (SIL OFL 1.1, which puts no terms on documents made with the font). The photo lookup's sign photos (#467,
`apps/web/e2e/fixtures/photo-lookup/`: `zh-sign.jpg`, `ja-sign.jpg`, `ja-vertical-sign.jpg`) are test fixtures made the
same way: the project's own text (CC BY-SA 4.0) rendered by `render.py` beside them with Noto Sans SC and Noto Sans JP, the
font files `scripts/prepare-font-pack.mjs` pins (SIL OFL 1.1); no photograph of a real sign is used. The video page's fixtures (#470,
`apps/web/e2e/fixtures/video/`) are the project's own too: `ep.webm` is one flat colour and a 440 Hz tone drawn by
ffmpeg's built-in test sources (`make-video.sh` beside it; VP8 and Opus, royalty-free codecs), and the subtitle files
`ep.zh.srt`, `ep.ja.ass` and the second subtitle `ep.en.srt` (#554) are text written for the tests (CC BY-SA 4.0); no
film, episode or published subtitle is used.

## Interface font

The interface is set in [Figtree](https://github.com/erikdkennedy/figtree) 2.001
("Copyright 2022 The Figtree Project Authors"), licensed under the **SIL Open Font
License, Version 1.1** with no Reserved Font Name. The app ships the upstream variable
WOFF2 (`fonts/webfonts/Figtree[wght].woff2` at commit
`032dfa7fe219ef3a02890d6d3add84eacc9aebfe`, weights 300–900, 27,676 bytes) **unmodified**
as `Figtree-Variable.woff2` under `apps/web/src/lib/assets/fonts/`; the build emits it as
a hashed asset of the web app, and the service worker precaches it with the rest of the
app. It is never loaded from a third-party host. The licence text is the upstream
`OFL.txt` at the same commit, committed byte for byte at `apps/web/static/FIGTREE-OFL.TXT`
and served by the running app at `/FIGTREE-OFL.TXT`; a web test pins both files' SHA-256.
The Sources page credits it under "Built into the app".

Hanzi and kanji faces are not bundled: they are installable font packs (next section).
Until one is installed, Chinese and Japanese text uses the device's own fonts.


## Icons

The interface's line icons are [Lucide](https://lucide.dev) icons from the npm package
`lucide-static` 1.66.0 (ISC License, "Copyright (c) 2026 Lucide Icons and Contributors"; the icons
Lucide derived from [Feather](https://github.com/feathericons/feather) are under the MIT License,
"Copyright (c) 2013-present Cole Bemis"). Only the shapes of the icons the app uses are copied, by
`apps/web/scripts/vendor-icons.mjs`, into `lucide.ts` under `apps/web/src/lib/ui/icons/`; the app
draws them at a stroke width of 1.5 instead of Lucide's 2 (a modification both licences allow). No
icon package is installed and nothing is loaded from a third-party host. The package's `LICENSE`
(both licence texts and the list of Feather-derived icons) is committed byte for byte at
`apps/web/static/LUCIDE-LICENSE.TXT` and served by the running app at `/LUCIDE-LICENSE.TXT`; a web
test pins its SHA-256. The Sources page credits it under "Built into the app".

## Hanzi and kanji font packs

Sans, Serif and Kai faces for simplified Chinese, traditional Chinese and Japanese come as
packs of type `font` (format `font-slices`, see `docs/contracts/fonts/`): each face cut into
WOFF2 slices by Unicode range, so a page downloads only the slices of the characters it
shows. The packs are **never committed** and no Docker image bakes one (whether the image
should carry a default `noto-sans-sc` is an open owner decision); an administrator builds one
and installs it (Settings → Data upload, or `qinqin seed` with the gitignored
`plugins/data-fonts/` as a pack root):

    npm --prefix scripts/fonts ci      # the subsetter, a build-time tool of the script only
    node scripts/prepare-font-pack.mjs --source klee-one --out plugins/data-fonts/klee-one

Every source is pinned in `scripts/prepare-font-pack.mjs` (URL at a commit or release, the
SHA-256 of each font file and of its `OFL.txt`); the script refuses to build when a download
differs. Each licence text was compared with the canonical SIL OFL 1.1 text on 2026-11-17.

| Pack | Face | Original | Licence |
|---|---|---|---|
| **qinqin Sans SC** (`noto-sans-sc`) | Sans, simplified Chinese | Noto Sans SC, [google/fonts](https://github.com/google/fonts) `ofl/notosanssc` at `7af0d90b4d53` (upstream [notofonts/noto-cjk](https://github.com/notofonts/noto-cjk)) | SIL OFL 1.1; "Copyright 2014-2021 Adobe, with Reserved Font Name 'Source'" |
| **qinqin Sans TC** (`noto-sans-tc`) | Sans, traditional Chinese | Noto Sans TC, same commit | SIL OFL 1.1 (as above) |
| **qinqin Sans JP** (`noto-sans-jp`) | Sans, Japanese | Noto Sans JP, same commit | SIL OFL 1.1 (as above) |
| **qinqin Serif SC** (`noto-serif-sc`) | Serif, simplified Chinese | Noto Serif SC, same commit | SIL OFL 1.1; "Copyright 2012 Google Inc." |
| **qinqin Serif TC** (`noto-serif-tc`) | Serif, traditional Chinese | Noto Serif TC, same commit | SIL OFL 1.1 (as above) |
| **qinqin Serif JP** (`noto-serif-jp`) | Serif, Japanese | Noto Serif JP, same commit | SIL OFL 1.1 (as above) |
| **qinqin Kai SC** (`lxgw-wenkai`) | Kai, simplified Chinese | LXGW WenKai Regular, [lxgw/LxgwWenKai](https://github.com/lxgw/LxgwWenKai) release v1.530 | SIL OFL 1.1 with Reserved Font Names '霞鹜', '霞鶩', '落霞孤鹜', '落霞孤鶩', 'LXGW' and an additional permission for unrenamed web subsets (not relied on: the slices are renamed) |
| **qinqin Kai JP** (`klee-one`) | Kai (textbook style), Japanese | Klee One Regular and SemiBold, google/fonts `ofl/kleeone` at `7af0d90b4d53` (upstream [fontworks-fonts/Klee](https://github.com/fontworks-fonts/Klee)) | SIL OFL 1.1; "Copyright 2020 The Klee Project Authors" |

Every slice is a **Modified Version** under the OFL (subset and converted), so the script
renames it: family, full, PostScript and unique names become `qinqin <Face> <SC|TC|JP>`,
the copyright and licence entries are kept unchanged, and the trademark, vendor, designer
and description entries are dropped; a test checks that no slice name keeps "Noto",
"Source", "LXGW", "Klee" or LXGW's Chinese Reserved Font Names. The pack carries the
original's `OFL.txt` byte for byte as `LICENSE` and an `ATTRIBUTION.md` naming the original,
its authors and the modification; the Sources page credits each installed pack from
`GET /api/fonts`. The original names appear only in these credits, as the OFL allows.
The slice table (`scripts/testdata/font-slices.json`) is generated from the bundled level
lists `tgh-chars`, `joyo-grades` and `jlpt-kanji` (traditional forms through `opencc-js`);
it contains character lists only. LXGW WenKai TC (a separate repository) is not packed:
its licence has not been verified yet.

The script's build-time tools (`scripts/fonts/package.json`, never part of the app or the
image): [subset-font](https://github.com/papandreou/subset-font) (BSD-3-Clause) with
[harfbuzzjs](https://github.com/harfbuzz/harfbuzzjs) (MIT; HarfBuzz is under the Old MIT
licence), [fontverter](https://github.com/papandreou/fontverter) (BSD-3-Clause) with
[wawoff2](https://github.com/fontello/wawoff2) (MIT; Google's WOFF2 encoder).

## Reading fonts (Latin)

Two faces for reading Latin text (the interface, glosses, translations and romanisations;
Settings → Appearance → Reading, #234) come as **committed** font packs of type `font`
under `plugins/data`, so a fresh server seeds them and `qinqin serve` installs one whose id
has no row yet (an administrator's uninstall stays). Unlike the hanzi packs they are **not
modified**: each pack carries its authors' own WOFF2 files **byte for byte**, one file per
slice (the slice's `unicodeRange` is the font's cmap), with no subsetting and no renaming, so
it distributes the Original Version (OFL-FAQ 2.2) under its own name. Built by
`node scripts/prepare-font-pack.mjs --source <id> --out plugins/data/<id>` from the pins in
that script (URL at a commit, SHA-256 and size of each file and of its `OFL.txt`); a test
checks that the committed slices and `LICENSE` are exactly the pinned files. Each `OFL.txt`
was read on 2026-12-01: the SIL Open Font License 1.1 text, with the copyright notice quoted
below (`node scripts/check-sources.mjs`, rule j, checks that it appears here and in the pack's
attribution).

| Pack | Face | Original | Licence and copyright notice |
|---|---|---|---|
| **Atkinson Hyperlegible** (`atkinson-hyperlegible`) | Legible, Latin: Regular, Italic, Bold, Bold Italic (version 1.006, 97,040 bytes) | [googlefonts/atkinson-hyperlegible](https://github.com/googlefonts/atkinson-hyperlegible) `fonts/webfonts/*.woff2` at `1cb311624b2d` (the commit google/fonts `ofl/atkinsonhyperlegible` was built from) | SIL OFL 1.1, no Reserved Font Name; "Copyright 2020 Braille Institute of America, Inc." |
| **OpenDyslexic** (`opendyslexic`) | Dyslexic, Latin: Regular, Italic, Bold, Bold Italic (versions 0.950–0.990, 437,216 bytes) | [antijingoist/opendyslexic](https://github.com/antijingoist/opendyslexic) `compiled/OpenDyslexic-{Regular,Italic,Bold,BoldItalic}.woff2` at `1824da5c0e41` (main, 2025-08-11; the newest tag, v0.91.12, is from 2019) | SIL OFL 1.1 with the Reserved Font Name "OpenDyslexic" (kept: the files are unmodified); "Copyright (c) 2019-07-29, Abbie Gonzalez (https://abbiecod.es\|support@abbiecod.es), with Reserved Font Name OpenDyslexic. Copyright (c) 12/2012 - 2019" |

The fonts' own name tables say "Copyright 2020 Braille Institute of America, Inc." and
"Copyright © 2019 by Abbie Gonzalez. All rights reserved." (the latter beside the OFL
licence entry); the packs keep them unchanged. Without an installed pack the setting falls
back to a copy of the face on the device, then Verdana (Legible) or Comic Sans MS (Dyslexic),
then Figtree.

## Cyrillic fonts

Three faces for Cyrillic text (#713) come as **committed** font packs of type `font` under
`plugins/data`, installed like the Latin reading fonts (a fresh server seeds them; `qinqin
serve` installs one whose id has no row yet). Russian study text is set in PT Sans; the reader's
own Serif and Kai choices use PT Serif; the script trainer shows italic letters in PT Serif's
and PT Sans's true italics and handwritten letters in Marck Script. The interface stays in Figtree.
Their authors publish TTF files only (google/fonts holds them at the pinned commit), so each pack
carries the TTF files **compressed to WOFF2**, losslessly and with nothing else changed (no
subsetting, no renaming), which OFL-FAQ 2.2 lets keep the font's name; the script pins the
SHA-256 and size of each TTF, of each WOFF2 it writes and of each `OFL.txt` (`node
scripts/prepare-font-pack.mjs --source <id> --out plugins/data/<id>`). Each `OFL.txt` was read on
2026-12-20: the SIL Open Font License 1.1 text, with the copyright notice quoted below (rule j).

| Pack | Face | Original | Licence and copyright notice |
|---|---|---|---|
| **PT Sans** (`pt-sans`) | Sans, Cyrillic: Regular, Italic, Bold, Bold Italic (version 2.003, 499,404 bytes of WOFF2) | [google/fonts](https://github.com/google/fonts) `ofl/ptsans/PT_Sans-Web-*.ttf` at `7af0d90b4d53` (built from [googlefonts/ptsans](https://github.com/googlefonts/ptsans) `bcb93f7b9b2c`) | SIL OFL 1.1 with the Reserved Font Names "PT Sans" and "ParaType" (kept: the files are not modified versions); "Copyright (c) 2010, ParaType Ltd. (http://www.paratype.com/public), with Reserved Font Names "PT Sans" and "ParaType"." |
| **PT Serif** (`pt-serif`) | Serif, Cyrillic: Regular, Italic (version 1.000, 212,212 bytes of WOFF2) | [google/fonts](https://github.com/google/fonts) `ofl/ptserif/PT_Serif-Web-{Regular,Italic}.ttf` at `7af0d90b4d53` (built from [googlefonts/ptserif](https://github.com/googlefonts/ptserif) `54cfef3107a5`) | SIL OFL 1.1 with the Reserved Font Names "PT Sans", "PT Serif" and "ParaType" (kept, as above); "Copyright (c) 2010, ParaType Ltd. (http://www.paratype.com/public), with Reserved Font Names "PT Sans", "PT Serif" and "ParaType"." |
| **Marck Script** (`marck-script`) | Handwriting, Cyrillic: Regular (version 1.002, 27,280 bytes of WOFF2) | [google/fonts](https://github.com/google/fonts) `ofl/marckscript/MarckScript-Regular.ttf` at `7af0d90b4d53` (built from [googlefonts/marckscript](https://github.com/googlefonts/marckscript) `f4e66d73d1cc`; designed by Denis Masharov) | SIL OFL 1.1 with the Reserved Font Name "Marck Script" (kept, as above); "Copyright (c) 2011, Denis Masharov <denis.masharov@gmail.com> & Marck Fogel, with Reserved Font Name "Marck Script"." |

Checked with HarfBuzz (`scripts/fonts/cyrillic.test.mjs`): all three cover the Russian alphabet;
PT Sans and PT Serif, in every style, draw the stress mark U+0301 over each vowel, capitals
included. OpenDyslexic (whose Latin pack has Cyrillic letters) puts it beside or into some
letters, so Russian study text is never set in OpenDyslexic; Marck Script has no U+0301, so the
trainer shows it without stress marks. Marck Script was chosen as the handwriting face because
it draws the Russian school cursive (т like *m*, д like *g*, и like *u*, capital Т like a cursive
*M*). Not bundled, and why: Atkinson Hyperlegible and Atkinson Hyperlegible Next 2.001 have no
Cyrillic; Golos Text puts the mark between the two parts of ы; Bad Script draws т in print form
and puts the mark beside the letter; Caveat misplaces it on capitals.

## IPA font

One face for IPA readings (the pronunciations of German, European Portuguese and every other
language whose dictionary gives IPA; #739) comes as a **committed** font pack of type `font`
under `plugins/data`, installed like the reading fonts (a fresh server seeds it; `qinqin serve`
installs it when its id has no row yet). The interface font (Figtree) and Atkinson Hyperlegible
have no IPA letters, and OpenDyslexic lacks some of them and the non-syllabic mark U+032F, so
IPA readings are set in this face whatever the reading font. Unlike the reading fonts it is a
**modified version**: the variable Noto Sans is subset to the code points of IPA transcriptions
(`IPA_RANGES` in `scripts/prepare-font-pack.mjs`: Basic Latin, Latin-1, Latin Extended-A to -E,
IPA Extensions, Spacing Modifier Letters, the combining diacritics and their supplement, the
Phonetic Extensions, β θ χ, superscripts and the tone letters), its width axis fixed at normal
(the weight axis kept, 100–900), and renamed `qinqin IPA`, as the OFL asks of a modified version
(the plan's Ruling 3 for the hanzi packs; the original's copyright and licence entries kept).
The script pins the SHA-256 and size of the TTF, of the WOFF2 it writes and of the `OFL.txt`
(`node scripts/prepare-font-pack.mjs --source noto-sans-ipa --out plugins/data/noto-sans-ipa`);
a test checks that the committed slice and `LICENSE` are the pinned files. The `OFL.txt` was read
on 2026-12-21: the SIL Open Font License 1.1 text, with the copyright notice quoted below (rule j).

| Pack | Face | Original | Licence and copyright notice |
|---|---|---|---|
| **qinqin IPA** (`noto-sans-ipa`) | IPA, Latin: one variable slice, weights 100–900 (Noto Sans version 2.015, 1,543 code points, 233,128 bytes of WOFF2) | [google/fonts](https://github.com/google/fonts) `ofl/notosans/NotoSans[wdth,wght].ttf` at `7af0d90b4d53` (built from [notofonts/latin-greek-cyrillic](https://github.com/notofonts/latin-greek-cyrillic) `c4a321e123e4`) | SIL OFL 1.1, no Reserved Font Name (renamed all the same: the pack is a modified version, and "Noto" is a Google trademark); "Copyright 2022 The Noto Project Authors (https://github.com/notofonts/latin-greek-cyrillic)" |

Checked with HarfBuzz (`scripts/fonts/ipa.test.mjs`, from the committed WOFF2, regular and
bold): every code point of IPA Extensions, Spacing Modifier Letters and Combining Diacritical
Marks; ˈ high and ˌ low; the tilde over ɐ ɨ w j ʎ ə, the marks under ɐ̯ ɪ̯ n̩ l̩, two marks
stacked above (ɐ̃́, ɛ̃̀) and one below with one above (ɐ̰̃, ʊ̯̃), each over its letter
without touching it. Charis SIL 6.101 and Gentium Plus 6.101 (google/fonts at the same commit,
SIL OFL 1.1 with the Reserved Font Names "Charis"/"Gentium" and "SIL") pass the same measure
but are serif faces beside a sans interface and lack a few combining marks (Charis SIL
U+0321–0322 and U+0340–0345, Gentium Plus U+0321–0322 and U+0340–0341); Noto Sans has them
all and was chosen. Without the pack, a copy of Noto Sans, Charis SIL, Gentium
Plus or Doulos SIL on the device is used, then the system sans font.

## Level packs

A levels pack is a directory with a `manifest.json` (`"type": "levels"`, `language`,
`"format": "json"`, plus `id`, `name`, `version`, `license`, `attribution`) and a
`levels.json`: `{"unit": "word" | "character", "levels": [{"name": "1", "entries": [...]}]}`.
An entry is a written form (`"風"`) or an object with an optional reading
(`{"form": "風", "reading": "かぜ"}`): for a word unit the reading picks, among
the words written with the form, the one read so (kana as written or
folded to hiragana; pinyin toneless, so "hángrén" matches CC-CEDICT's
"háng rén"); without a match the form alone decides. Packs with plain strings keep working unchanged.
Entries must already exist in an imported dictionary; unknown ones are skipped and
reported. Put one under `plugins/data-local/` and run `qinqin seed`. The map
offers every installed scheme except the samples (`hsk-mini`, `jlpt-mini`, in
`plugins/samples/`).

## Pictures

Visual aids (issue #212) add no data: pictures are shown from the packs below, tone colours are drawn from the pinyin readings already in the dictionaries, and character anatomy reads the installed components packs (see "Character components") and the dictionary glosses.

Bundled pictures for words (issue #216): two **images packs**, each its own pack with its licence, notice and
credit. They are data packs of type `images` (see the wiki's Data-pack-format page and
`docs/contracts/images/README.md`), fetched at image build time, never committed, never compiled into the binary and
never bundled in the web build or the APK's web assets: the web app and the APK get pictures from the server
(`GET /api/images/entries/{id}`, and for offline use the server-built data package `images.<packId>`, #274, which
the device keeps under the pack's licence and notice). Licence evidence checked 2026-11-25 against the upstream files.

| Pack | Upstream | Licence | Pictures | Word mappings |
|---|---|---|---|---|
| `images-openmoji` | [OpenMoji](https://openmoji.org) 17.0.0, black-outline SVGs (`openmoji-svg-black.zip`, 3,702,558 bytes) | CC BY-SA 4.0 (README and `LICENSE.txt`) | 1,185 (2.1 MB of SVG) | 6,993 (zh 1,949, ja 1,318, ko 911, ms 533, de 496, lt 464, pt 405, es 394, ru 207, en 109, fr 105, it 102) |
| `images-mulberry` | [Mulberry Symbols](https://mulberrysymbols.org) v3.6.1 by Steve Lee (`mulberry-symbols.zip`, 52,347,398 bytes; 3,435 symbols) | CC BY-SA 4.0 (website and `LICENSE.txt`: "Copyright 2018-2026 Steve Lee ... Creative Commons Attribution-Share Alike License", link to `by-sa/4.0`), not 2.0 UK as an older note said | 782 (5.2 MB of SVG, in colour) | 3,584 (ja 1,159, ko 669, zh 370, lt 258, ms 216, de 215, es 198, pt 193, ru 159, en 54, it 48, fr 45) |

- **Credit** (shown on the Sources page and in each pack's `ATTRIBUTION.md`): OpenMoji's own wording, "All emojis
  designed by OpenMoji – the open-source emoji and icon project. License: CC BY-SA 4.0"; Mulberry's, "Mulberry Symbols
  by Steve Lee are licenced under the Creative Commons Attribution-ShareAlike 4.0 License". Every picture is also
  credited in the pack's `pictures.tsv` (OpenMoji's designer per emoji) and next to the picture where the app draws it.
- **Pins:** `scripts/images/pins.json` (upstream URLs, SHA-256 and sizes of every file used: the two zips,
  `data/openmoji.json`, `symbol-info.csv`, the OpenMoji `LICENSE.txt` that carries the CC BY-SA 4.0 legal code, the
  Mulberry `LICENSE.txt` inside the zip, and the CLDR files below). A mismatch stops the build.
- **ShareAlike.** Both sets are CC BY-SA 4.0 and so is anything adapted from them: the pack says so, and the
  recoloured copy the web app draws (the black outline takes the text colour; the file itself is never modified) is
  covered by the same licence. The position this project takes (owner-unconfirmed, flagged in the #216 plan): the
  pictures are a collection next to the AGPL code, as the dictionaries are; to keep that true each set stays in its
  own pack directory with its licence text, is never `go:embed`ded (a Dockerfile test checks this), and is not part of
  the web build. Whether pictures inside an Android APK's assets would be more than a collection is unsettled (see
  the v0.8.0 data-sources audit); the APK's web assets carry none, it asks the server.
- **The mapping** (`scripts/images/<pack>/map.tsv`, committed, 395 kB and 193 kB) is derived data: the Unicode CLDR
  emoji annotations of the study languages (CLDR 49.0.0, Copyright Unicode, Inc., [Unicode License v3](https://www.unicode.org/license.txt);
  the annotations' names and keywords), the English glosses of the bundled dictionaries, OpenMoji's English annotations
  and tags, and Mulberry's English symbol names; it is distributed with the packs under CC BY-SA 4.0 and carries the
  Unicode notice. `scripts/build-picture-map.mjs` makes it (rules in `scripts/picture-match.mjs`, tested); `manual.tsv`
  holds the hand-checked and reviewed rows (4,304 OpenMoji and 2,143 Mulberry, most from the review below). Before the 2026-12-24 review below, only words an unambiguous match covers had a
  picture. The doubtful automatic rows of the Starter words, HSK 1-2 and ≈ N5-N4 (532) were reviewed by teacher
  agents (#274, `scripts/images/review/`, not yet by a person): 262 removed (`scripts/images/<pack>/removed.tsv`), 14
  changed to another OpenMoji picture (manual rows), 256 kept. For Chinese, Mulberry covers only words of the HSK 3.0 word list (a
  selection gate at build time; no list data is copied); for Japanese, only JMdict words with a priority marking (both gates hold for the automatic rows; reviewed `manual.tsv` rows pass).
  Before that review, **Russian** (#724) had only hand-made rows: the 150 Starter words, each mapped by its `ru-words` key
  (`ко́шка|noun`) in `manual.tsv` (88 OpenMoji, 62 Mulberry), every picture looked at and reviewed with the set by
  teacher agents; the matcher does not run for Russian (`ru-words` is a remote pack, not repository data). **European Portuguese**
  (#748) likewise: the 151 Starter words by their `pt-words` key (`gato|noun`), 100 OpenMoji and 51 Mulberry rows. **Malay** (#210) likewise: the 158 Starter words by their
  `enwiktionary-ms-en` key (`kucing`), 111 OpenMoji and 47 Mulberry rows. **Korean** (#209)
  likewise: the 153 Starter words by their `ko-words` key (`krdict:18779`), 105 OpenMoji and 48 Mulberry rows.
  **Lithuanian** (#206) likewise: the 148 Starter words by their `lt-words` (or `lt-words-ai`) key (`katė|noun`), 88 OpenMoji and 60
  Mulberry rows.
  **German** likewise: the 161 Starter words by their written form (`Katze`, the key of every German dictionary), 107
  OpenMoji and 54 Mulberry rows (Messer's is the picture review's row).
  **English** likewise: the 163 Starter words by their `en-words` key (`cat|noun`), 109 OpenMoji and 54 Mulberry rows.
  **Italian** likewise: the 150 Starter words by their `it-words` key (`gatto|noun`), 102 OpenMoji and 48 Mulberry rows.
  **French** likewise: the 150 Starter words by their `fr-words` key (`chat|noun`), 105 OpenMoji and 45 Mulberry rows.
  **The 2026-12-24 review and expansion** (`scripts/images/review/<lang>-check-NN.json` and `<lang>-expand-NN.json`,
  agents acting as two teachers and an adjudicator per language, `reviewers.json`; not yet by a person): every
  automatic Chinese and Japanese row no earlier batch had reviewed (4,961, Starter words aside) was checked, 1,134
  removed and 105 changed to a better picture (2 more changes named a picture no pack offers, so those words only lost the wrong one); then the level words of every study language without a picture (HSK
  1-4, ≈ N5-N3, Korean Beginner and Intermediate, A1-B1 of the others) got candidates among all OpenMoji and Mulberry
  pictures by their CLDR names in the word's language and their English names (`scripts/picture-expand.mjs`, rules
  in `picture-expand-lib.mjs`; CLDR files pinned for every study language), and the teachers picked one or none for
  each of 9,053 words: 4,704 got a picture, as whole-word `manual.tsv` rows (note `pictures review: ...`; 2 of them, Polizist and Schal, gave way to the German Starter set's rows). The expand batches keep each word with up to
  five of its English senses from every bundled English meaning pack of its language, as the reviewers saw them
  (CC-CEDICT and Unihan for Chinese, JMdict and the OpenJLPT short meanings for Japanese, `krdict-en` for Korean,
  OpenRussian, English Wiktionary and the AI meaning packs; each source with its licence and credit in
  `scripts/images/review/NOTICE.md`; the Korean batches are under CC BY-SA 2.0 KR). Taken out
  of the batches after planning, so their item numbers have gaps: 160 Chinese characters that HSK lists only inside longer words (萄 of 葡萄; 54 picks dropped), 537 Japanese kanji-character entries (the plan now
  reads Japanese words only; a Chinese single-character word is a character entry and stays) and 8 German words of the German Starter set (#977, planned with `--skip` now); likewise the
  157 Starter-word rows (72 Chinese, 85 Japanese) taken out of the first check batch of each language (the plan skips
  Starter words now).
- **Mulberry** pictures with a `<style>` or another element outside the drawing vocabulary (346 of 3,435) are left out: the server accepts drawings only.
- **Quality.** About 90% of a 60-word sample of the automatic OpenMoji rows was right at a glance; wrong ones are
  mostly a homonym or a near meaning (a "dress" for clothing). The base sets for the Starter mode (#214) are
  described under "Starter sets" (146, 145 and 150 words, reviewed by agents, not yet by a person; every Starter word's
  picture was looked at, and the doubtful rows it found are listed in `server/internal/starter/sets/REVIEW.md`).
- **Not bundled:** ARASAAC (CC BY-NC-SA, non-commercial); Wikimedia Commons pictures via Wikidata (per-file
  licences, later); OpenMoji's colour set (a later per-user choice).

Build a pack into the gitignored `plugins/data-images/` (a default seed root when present) with

    node scripts/prepare-images-pack.mjs --pack openmoji --out plugins/data-images/images-openmoji
    node scripts/prepare-images-pack.mjs --pack mulberry --out plugins/data-images/images-mulberry

(needs Node 22 or newer and `unzip`; the Docker image does it in its `images` stage, `--build-arg WITH_IMAGES=0`
skips it, and ships the packs under `/opt/qinqin/images`). `node scripts/build-picture-map.mjs --cache <dir>
[--report <dir>]` rebuilds the mappings after a new pin or a changed dictionary.

## Common-password list (password policy, #316): optional, not bundled, pending licence confirmation

qinqin ships **no** common-password list. The reviewed candidate is SecLists'
`Passwords/Common-Credentials/xato-net-10-million-passwords-1000000.txt` at commit
`9da935688c0f18a57964f436962aab9e106b1855` ([SecLists](https://github.com/danielmiessler/SecLists), **MIT**, Copyright
(c) 2018 Daniel Miessler), the top million of Mark Burnett's 2015 "ten million passwords" release, whose own terms are
not confirmed yet; until they are, it is not bundled (unclear-licence data never is). An administrator who accepts
them builds it with `node scripts/passwords/build-common.mjs --out <file>` (pin and SHA-256 in
`scripts/passwords/pin.json`; it keeps the lower-cased ASCII entries of at least 10 characters with a letter and a
digit, 71,816 entries, and writes the licence text beside the file) and sets `QINQIN_COMMON_PASSWORDS_FILE`. The list
is never shown to anyone: the server only checks a new password against it.

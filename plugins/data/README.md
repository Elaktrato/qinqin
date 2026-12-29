# Seed packs

`qinqin seed --data <dir> --packs plugins/data` imports every pack under this
directory. A pack is a directory with a `manifest.json` (id, name, version,
`type` dictionary|levels|sentences|frequency, `language`, `license`, `attribution`,
`format`, and an optional `notice`) plus the data file its format reads.

Manifest fields:

| Field | Required | Meaning |
|---|---|---|
| `id`, `name`, `version` | yes | identity of the pack |
| `type` | yes | `dictionary`, `levels`, `sentences`, `frequency`, `grammar`, `audio`, `components` or `lemma-rules` (also `strokes`, `theme`, `font`, `images`, `course`, `decks`, `exam`, `phrasebook`) |
| `language` | yes | language tag (`ja`, `zh`, `es`, ...) |
| `format` | yes | how the data file is read |
| `license` | yes | the licence as the publisher states it |
| `attribution` | yes | who made it, with a link where there is one |
| `notice` | no | longer caveats shown on the Sources page, for dictionary, frequency, levels and sentences packs: plain text, paragraphs separated by a blank line, links only as `[text](https://…)` (https only), no bidi embedding, override or isolate characters, at most 4,000 bytes. The server rejects a pack whose notice breaks these rules, and `node scripts/check-sources.mjs` checks the committed manifests. A sentences pack's notice is validated the same way, stored with the pack's registry row (migration 027) and shown in the Sources page's Sentences section |

**Remote packs (#421).** The large packs built from upstream data are not in git: each is a zip on a `data-*` release,
pinned in `remote-packs.tsv` by size and SHA-256. Run `make data` (from the repository root) before seeding or
testing: it downloads and checks them into this directory, where they are gitignored (`server/tools/datapacks`;
[Data and licences](../../docs/wiki/Data-and-licences.md#remote-packs-release-assets)). A pack's tool still writes
its pack here; publishing a rebuilt one is described there. `seed` warns when a pinned pack is missing.

`license` and `attribution` are checked for every pack here and in
`plugins/samples/`, and every pack in this directory must be named in
`docs/sources.md` (`node scripts/check-sources.mjs`, run in CI). Changing a
`notice` needs a re-seed (`qinqin seed`) to reach an existing database;
`qinqin serve` logs a warning for each installed pack whose stored licence,
attribution or notice differs from its manifest.

## Installing from the web app

An admin can add and remove packs of every type in **Settings → Data**
without the seed CLI: choose a pack zip and upload it, check the review
card (the manifest exactly as the server parsed it, including the licence
and attribution the pack states, and what it replaces), tick the licence
confirmation and install. The licence is always shown "as stated by the
pack"; qinqin does not check it, and a caution line only flags licence
words that suggest restricted use. Uninstalling removes a pack's data from
lookups; the files under `<data>/packs/` stay.

The zip holds `manifest.json` and the pack's data files at its top, or in
one folder (what "Compress folder" produces). Limits: 128 MiB per upload,
2,000 files and 512 MiB unpacked, three unfinished uploads (uploading, awaiting
confirmation or importing) at a time, each staged pack discarded after 30
minutes; larger packs install with `qinqin seed` from a
directory. A reverse proxy in front of qinqin may cap request bodies lower
(nginx defaults to 1 MiB: raise `client_max_body_size`) and time out a long
import; the import itself keeps running on the server, and the list shows
the pack once it is done.

Committed (hand-written; the grammar, lemma and course packs are project-written content under CC BY-SA 4.0, credited "qinqin contributors, CC BY-SA 4.0"; `ja-sentences-openjlpt` and `ja-glosses-openjlpt` in this table are generated remote packs, not in git):

| Pack | Type | Language | Shows |
|------|------|----------|-------|
| `zh-grammar` | grammar | zh | HSK-aligned grammar lessons (≈ HSK 1 to 7–9), 4–8 examples per syllabus point, written for qinqin, CC BY-SA 4.0; topic coverage follows the HSK 3.0 grammar outline (CLEC/CTI, 2025-11/2026-07) as a topic index only, no syllabus text reproduced, no reuse licence granted; not reviewed by a native speaker |
| `ja-grammar` | grammar | ja | Japanese grammar lessons (≈ JLPT N5 to N1), 4–8 examples per grammar point with kana readings, written for qinqin, CC BY-SA 4.0; qinqin's own selection and order of points (the JLPT publishes no grammar list); not reviewed by a native speaker |
| `ru-grammar` | grammar | ru | Russian grammar lessons explained in English (12 sounds-and-spelling lessons tagged `pronunciation`, every example with IPA, #738; then ≈ A1 to B1, 91 points), 4–8 examples per point with stress marks (the `reading` is the text with U+0301) and English translations, written for qinqin by an AI model, CC BY-SA 4.0; built from `authored/` by `scripts/build-grammar-pack.mjs --pack ru`; qinqin's own selection and order of points; reviewed by agents acting as native Russian teachers, not yet by a person (`REVIEW.md`) |
| `ru-grammar-de` | grammar | ru | The same Russian grammar points explained in German, with German translations, lesson for lesson the same as `ru-grammar` (no `sameAs`, so the Grammar page lists both); built by `--pack ru-de` after `ru-grammar`; reviewed by agents acting as native Russian teachers and native German speakers, not yet by a person (`REVIEW.md`) |
| `ru-decks` | decks | ru | Eight Russian theme decks shown under Flashcards → Ready-made decks (#726): survival words, numbers, family, food and drink, verbs of motion, 100 common aspect pairs, false friends for German and for English speakers; each word named by its `ru-words` entry key (`decks.json`, format `decks-json`, `docs/contracts/deck-packs/`), its stress and meanings shown from the installed packs. The choice is written for qinqin, CC BY-SA 4.0, built from `server/tools/russianpacks/theme-decks.json` by `go run ./tools/russianpacks decks`; reviewed by agents acting as native Russian teachers and, for the false friends, native German and English speakers, not yet by a person (`REVIEW.md`) |
| `pt-grammar` | grammar | pt | European Portuguese grammar lessons explained in English (≈ A1 to B1, 91 points), 4–8 examples per point with English translations and, where the sound teaches something, a broad pt-PT IPA `reading` between slashes; every example states `noOrder`; written for qinqin by an AI model, CC BY-SA 4.0; built from `authored/` by `scripts/build-grammar-pack.mjs --pack pt`; the Portuguese of Portugal, 1990 spelling as Portugal applies it, Brazilian forms only labelled in the explanations; qinqin's own selection and order of points; reviewed by agents acting as native European Portuguese teachers, not yet by a person (`REVIEW.md`) |
| `pt-grammar-de` | grammar | pt | The same European Portuguese grammar points explained in German, with German translations, lesson for lesson the same as `pt-grammar` (no `sameAs`, so the Grammar page lists both); built by `--pack pt-de` after `pt-grammar`; reviewed by agents acting as native European Portuguese teachers and native German speakers, not yet by a person (`REVIEW.md`) |
| `es-grammar` | grammar | es | Spanish grammar lessons explained in English (11 sounds-and-spelling lessons tagged `pronunciation`, every example with IPA; then ≈ A1 to B1, 91 points), 4–8 examples per point with English translations and, where the sound teaches something, a broad Madrid IPA `reading` between slashes; every example states `noOrder`; written for qinqin by an AI model, CC BY-SA 4.0; built from `authored/` by `scripts/build-grammar-pack.mjs --pack es`; the Spanish of Spain, Latin American forms only labelled in the explanations; qinqin's own selection and order of points; reviewed by agents acting as native Spanish teachers from Spain, not yet by a person (`REVIEW.md`) |
| `es-grammar-de` | grammar | es | The same Spanish grammar points explained in German, with German translations, lesson for lesson the same as `es-grammar` (no `sameAs`, so the Grammar page lists both); built by `--pack es-de` after `es-grammar`; reviewed by agents acting as native Spanish teachers and native German speakers, not yet by a person (`REVIEW.md`) |
| `pt-decks` | decks | pt | Eight European Portuguese theme decks shown under Flashcards → Ready-made decks (#750): survival words and phrases, numbers and time, family, food and drink and the café, Portugal and Brazil (61 pairs, the word of Portugal first), forms of address, false friends for English and for German speakers; each word named by its `pt-words` entry key (`decks.json`, `decks-json`), its pronunciation and meanings shown from the installed Wiktionary packs; written for qinqin, CC BY-SA 4.0; reviewed by agents acting as native European Portuguese teachers and native German and English speakers, not yet by a person (`REVIEW.md`) |
| `es-decks` | decks | es | Eight theme decks for the Spanish of Spain shown under Flashcards → Ready-made decks (#207): survival words and phrases, numbers and time, family, food and drink and the bar, Spain and Latin America (55 pairs, the word of Spain first, the Latin American word to recognise), forms of address, false friends for English and for German speakers; each word named by its `es-words` entry key (`decks.json`, `decks-json`), its pronunciation and meanings shown from the installed Wiktionary packs; written for qinqin, CC BY-SA 4.0, built from `server/tools/spanishpacks/theme-decks.json` by `go run ./tools/spanishpacks decks`; drafted by an AI model, reviewed by agents acting as native teachers of the Spanish of Spain (one German-speaking) and an adjudicator, not yet by a person (`REVIEW.md`) |
| `ko-grammar` | grammar | ko | Korean grammar lessons explained in English (beginner to intermediate, 100 points in four levels), 4–8 examples per point with English translations and, where the sound differs from the spelling, the sentence's pronunciation in Hangul as its `reading`; every example states `noOrder`: true; written for qinqin by an AI model, CC BY-SA 4.0; built from `authored/` by `scripts/build-grammar-pack.mjs --pack ko`; standard South Korean, examples in the 해요체; qinqin's own selection and order of points; not yet reviewed by a person, teacher review pending (`REVIEW.md`) |
| `ko-grammar-de` | grammar | ko | The same Korean grammar points explained in German, with German translations, lesson for lesson the same as `ko-grammar` (`translationOf`, no `sameAs`); built by `--pack ko-de` after `ko-grammar`; not yet reviewed by a person, teacher review pending (`REVIEW.md`) |
| `ko-course` | course | ko | the Korean course (Hangul to intermediate, #209, K16): a start section "Before the words" (Hangul in groups opening the Hangul trainer, syllable blocks, final consonants, sound changes, first phrases in 해요체) and two level sections, 20 beginner and 30 intermediate units with themes, the `ko-grammar` lessons (`ko-grammar-de` in a German interface) and a reading text in every unit with English and German translations; Hangul only, no romanization; titles and notes in English and German; filled from `ko-levels`; written for qinqin by an AI model, CC BY-SA 4.0, reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`) |
| `ko-decks` | decks | ko | Eight Korean theme decks shown under Flashcards → Ready-made decks (#209, K17): survival words and phrases, numbers and counters, family and forms of address, food and the restaurant, irregular verbs, particles, loanwords and Konglish, false friends for English and German speakers; each word named by its `ko-words` entry key (`krdict:<id>`, so homographs such as 사과 apple and apology stay apart; `decks.json`, `decks-json`), its pronunciation and meanings shown from the installed Basic Korean Dictionary packs; written for qinqin, CC BY-SA 4.0, built from `server/tools/koreanpacks/theme-decks.json` by `go run ./tools/koreanpacks decks`; drafted by an AI model, then reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`) |
| `de-grammar-hr` | grammar | de | German grammar lessons explained in Croatian (≈ A1 to B2, 109 points), 4–8 examples per point with Croatian translations, written for qinqin by an AI model and checked by AI reviewers, CC BY-SA 4.0; built from `authored/` by `scripts/build-grammar-pack.mjs --pack de`; qinqin's own selection and order of points; not reviewed by a native speaker |
| `de-grammar-en` | grammar | de | The same German grammar points explained in English, for English speakers, with English translations, lesson for lesson the same as `de-grammar-hr` (`translationOf`, the same German examples); written for qinqin by an AI model, CC BY-SA 4.0; built after `de-grammar-hr` by `scripts/build-grammar-pack.mjs --pack de-en`; reviewed by agents acting as English-speaking teachers of German, not yet by a person (`REVIEW.md`) |
| `ja-grammar-openjlpt` | grammar | ja | OpenJLPT's 526 grammar points (N5 81, N4 98, N3 101, N2 123, N1 123; https://github.com/evanclan/OpenJLPT, release 0.3.0, commit `0d1d341`): pattern, meaning, formation, notes, 2–3 examples with kana readings and translations; **CC BY-SA 4.0** (OpenJLPT contributors; `LICENSE` is the legal code), not CC BY; generated by `scripts/build-openjlpt-grammar.mjs --openjlpt <dir>` (`--check` for staleness), never edited by hand; 328 points carry `sameAs` links to the `ja-grammar` lesson teaching the same point (`scripts/openjlpt-grammar/overlaps.tsv`); no fill-the-gap answers, so practice is word order; levels are OpenJLPT's, not official |
| `ja-sentences-openjlpt` | sentences | ja | 13,714 Tatoeba example sentences (CC BY 2.0 FR), up to two per JLPT word as OpenJLPT 0.3.0 (commit `0d1d341`) picked them, each credited "Tatoeba #<id>", with OpenJLPT's furigana as the kana reading where it gives one (10,514); 4 left out after a teacher review (`scripts/openjlpt-words/skip.tsv`); filed under the word by form and reading; **CC BY-SA 4.0** (OpenJLPT); generated by `scripts/build-openjlpt-words.mjs --openjlpt <dir>` (`--check` for staleness), never edited by hand (#373) |
| `ja-glosses-openjlpt` | dictionary (`glosses-json`) | ja | Waller's short English meanings of 7,697 JLPT words (tidied, 99 corrected after review, #383) (CC BY, credit tanos.co.uk) via OpenJLPT 0.3.0, one `short` sense per word on the JMdict word with the same form and reading; cards and the lookup popup show it first, JMdict behind "more"; **CC BY-SA 4.0**; generated by the same script (#373) |
| `ja-lemma` | lemma-rules | ja | the Japanese lemmatizer rule table (`rules.json`, format `rules-json`, `docs/contracts/lemma/`), byte-identical to the table built into the server; written for qinqin, CC BY-SA 4.0; a fresh server installs it and `qinqin serve` refreshes it from an upgraded image |
| `ms-grammar` | grammar | ms | Malay grammar lessons explained in English (six sounds-and-spelling lessons with IPA, then ≈ A1 to B1, 82 lessons), written for qinqin by an AI model and reviewed by agents acting as native-speaker teachers, not yet by a person, CC BY-SA 4.0 (#210) |
| `lt-grammar` | grammar | lt | Lithuanian grammar lessons explained in English (two sounds-and-spelling lessons, then ≈ A1 to B1, 88 lessons, 6–8 examples each, written without accent marks), written for qinqin by an AI model and reviewed by agents acting as native-speaker teachers, not yet by a person, CC BY-SA 4.0 (#206) |
| `en-grammar-de` | grammar | en | British English grammar lessons explained in German (seven sounds lessons with British IPA, then ≈ A1 to B2, 113 lessons, 4–8 examples each), written for qinqin by an AI model and reviewed by agents acting as British teachers of English and native German speakers, not yet by a person, CC BY-SA 4.0 |
| `en-grammar-hr` | grammar | en | The same English grammar lessons and examples explained in Croatian, lesson for lesson the same as `en-grammar-de` (`translationOf`), reviewed by agents acting as Croatian teachers of English and native Croatian speakers, not yet by a person, CC BY-SA 4.0 |
| `it-grammar` | grammar | it | Italian grammar lessons explained in English (nine sounds-and-spelling lessons tagged `pronunciation`, each example with IPA, and IPA in some grammar examples; then ≈ A1 to B1, 91 points), written for qinqin by an AI model and reviewed by agents acting as native-speaker teachers, not yet by a person, CC BY-SA 4.0; built by `node scripts/build-grammar-pack.mjs --pack it` |
| `it-grammar-de` | grammar | it | The same Italian grammar points explained in German, with German translations, lesson for lesson the same as `it-grammar` (`translationOf`), reviewed by agents acting as native German speakers, not yet by a person, CC BY-SA 4.0; built by `node scripts/build-grammar-pack.mjs --pack it-de` after `it-grammar` |
| `it-decks` | decks | it | Eight theme decks for standard Italian shown under Flashcards → Ready-made decks: survival words and phrases, numbers and time, family, food, drink and the bar, forms of address (tu, Lei, voi), getting around (station, train, bus, tickets), false friends for English and for German speakers; each word named by its `it-words` entry key (`decks.json`, `decks-json`), its pronunciation and meanings shown from the installed Wiktionary packs; written for qinqin, CC BY-SA 4.0, built from `server/tools/romancepacks/theme-decks-it.json` by `go run ./tools/romancepacks decks --language it`; drafted by an AI model, reviewed by agents acting as native teachers of Italian (one from Milan who teaches German and English speakers), not yet by a person (`REVIEW.md`) |
| `fr-decks` | decks | fr | Eight theme decks for the French of France shown under Flashcards → Ready-made decks: survival words and phrases, numbers and time, family, food, the café and the restaurant, tu, vous and politeness, getting around, false friends for English and for German speakers; each word named by its `fr-words` entry key (`decks.json`, `decks-json`), its pronunciation and meanings shown from the installed Wiktionary packs; written for qinqin, CC BY-SA 4.0, built from `server/tools/romancepacks/theme-decks-fr.json` by `go run ./tools/romancepacks decks --language fr`; 544 deck words; drafted by an AI model, reviewed by agents acting as native teachers of French, not yet by a person (`REVIEW.md`) |
| `fr-grammar` | grammar | fr | French grammar lessons explained in English (ten sounds-and-spelling lessons tagged `pronunciation`, each example with IPA; then ≈ A1 to B1, 91 points), written for qinqin by an AI model and reviewed by agents acting as native-speaker teachers, not yet by a person, CC BY-SA 4.0; built by `node scripts/build-grammar-pack.mjs --pack fr` |
| `fr-grammar-de` | grammar | fr | The same French grammar points explained in German, with German translations, lesson for lesson the same as `fr-grammar` (`translationOf`), reviewed by agents acting as native German speakers, not yet by a person, CC BY-SA 4.0; built by `node scripts/build-grammar-pack.mjs --pack fr-de` after `fr-grammar` |
| `en-course` | course | en | the English course (≈ A1–B1) for German and Croatian speakers: a start section "Sounds and spelling" (the 7 `en-grammar-de` sounds lessons, greetings, please and thank you, numbers and the clock) and three level sections, 39 units with themes, every ≈ A1–B1 `en-grammar-de` lesson (`en-grammar-hr` for a Croatian interface) and a reading text translated into German and Croatian; no level-list words (the server fills the units from `en-levels`); CC BY-SA 4.0, reviewed by agents acting as teachers of British English, not yet by a person |
| `en-decks` | decks | en | Ten English theme decks shown under Flashcards → Ready-made decks: survival words and phrases, numbers and time, family and people, food and drink, home and town, everyday verbs, describing words in pairs, British and American words, false friends for German and for Croatian speakers; 603 words by `en-words` entry key, titles and notes in English, German and Croatian, checked by `go run ./tools/englishpacks decks`; CC BY-SA 4.0, reviewed by agents acting as teachers of British English, not yet by a person |
| `lt-decks` | decks | lt | Seven Lithuanian theme decks shown under Flashcards → Ready-made decks (#206): survival words and phrases, numbers and time, family and people, food and drink, home and town, everyday verbs, describing words in pairs; 399 words (401 entries) by `lt-words` or `lt-words-ai` entry key with their accented spelling, titles and notes in English and German, written from `server/tools/lithuanianpacks/theme-decks.json` by `go run ./tools/lithuanianpacks decks`; CC BY-SA 4.0, reviewed by agents acting as native-speaker teachers, not yet by a person |
| `lt-levels` | levels | lt | Lithuanian levels, estimated (not official): 4,728 words in 4,738 entries, ≈ A1 659, ≈ A2 860, ≈ B1 1,399, ≈ B2 1,820, unit `word`, each entry with its accented spelling (where the dictionary gives one) as its reading and its `lt-words` entry key, each level in `lt-frequency` order; placed by agents acting as native-speaker teachers of Lithuanian (`server/tools/lithuanianpacks/REVIEW-levels.md`); built by `go run ./tools/lithuanianpacks levels` from `server/tools/lithuanianpacks/levels-placements.tsv`, see `docs/sources.md` | CC BY-SA 4.0 |
| `en-levels` | levels | en | English levels, estimated (not an official CEFR list): 6,046 words, ≈ A1 574, ≈ A2 1,054, ≈ B1 1,886, ≈ B2 2,532, unit `word`, each level in `en-frequency` order; placed by agents acting as teachers of British English (`server/tools/englishpacks/REVIEW-levels.md`); built by `go run ./tools/englishpacks levels` from `server/tools/englishpacks/levels-placements.tsv`, see `docs/sources.md` | CC BY-SA 4.0 |
| `de-levels` | levels | de | German levels, estimated (not official Goethe levels): 4,959 words, ≈ A1 697, ≈ A2 845, ≈ B1 1,402, ≈ B2 2,015, unit `word`, each level in `de-frequency` order; placed by agents acting as native-speaker teachers of German (`server/tools/germanpacks/REVIEW-levels.md`); built by `go run ./tools/germanpacks levels` from `server/tools/germanpacks/levels-placements.tsv`, see `docs/sources.md` | CC BY-SA 4.0 |
| `de-lemma` | lemma-rules | de | German lemmatizer rules: suffix rules that lead regular forms (Kindern, machte, kleinsten) back to the dictionary form; irregular forms are entries of the German dictionaries (`server/tools/germanpacks`); written for qinqin, CC BY-SA 4.0; not built into the server |
| `pt-lemma` | lemma-rules | pt | European Portuguese clitic rules (#741): 672 suffix rules, each with a hyphen, that take the object pronouns off a verb (chama-se, fazê-lo, dão-no, amamo-nos, dar-lhe-ei, amá-lo-ia, dir-se-lhe-ia) and lead hei-de to hei; the form index `pt-forms` then leads the verb form to its infinitive; generated by `go run ./tools/portuguesepacks clitic-rules` (`server/tools/portuguesepacks/clitics.go`, a test keeps them equal); written for qinqin, CC BY-SA 4.0; reviewed by agents acting as native European Portuguese teachers, not yet by a person (`REVIEW.md`); not built into the server |
| `zh-course` | course | zh | the Chinese course (≈ HSK 1–4): a start section and four level sections, 65 units with themes, grammar lessons, the hanzi each introduces and, in ≈ HSK 1–2, a reading text with a translation (`course.json`, format `course-json`, `docs/contracts/courses/`); no words: the server fills the units from `hsk-words`; written for qinqin, CC BY-SA 4.0, reviewed by agents (`REVIEW.md`) |
| `ja-course` | course | ja | the Japanese course (≈ JLPT N5–N3): a start section (sounds, hiragana, katakana) and three level sections, 73 units, the kanji each introduces and, in ≈ N5–N4, a reading text with a translation; filled from `jlpt-words`; written for qinqin, CC BY-SA 4.0, reviewed by agents (`REVIEW.md`) |
| `ja-keigo` | course | ja | Keigo and business Japanese, a specialised course (`kind: "special"`) beside `ja-course`: four sections, 18 units on 丁寧語, 尊敬語, 謙譲語 and the office (phone, email, meetings, refusing, serving customers, internal email and chat, 報連相 and seating order), each with notes, its own words (looked up in JMdict), sentences to build and a dialogue, email or text with a translation; reuses seven `ja-grammar` lessons; written for qinqin, CC BY-SA 4.0, reviewed by agents (`REVIEW.md`) |
| `ja-travel` | course | ja | Travel Japanese, a specialised travel course (`kind: "special"`) beside `ja-course`: three sections, 12 units (airport, tickets, directions, hotel, café, shopping, sights, small talk, health, lost things, phone, problems), each with notes, its own words (looked up in JMdict), sentences to build and a dialogue with English translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `zh-travel` | course | zh | Travel Chinese, a specialised travel course (`kind: "special"`) beside `zh-course`: three sections, 12 units (airport, tickets, directions, hotel, café, shopping, sights, small talk, health, lost things, phone, problems), each with notes, its own words (looked up in CC-CEDICT), sentences to build and a dialogue with English translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `es-travel` | course | es | Travel Spanish (Spain), a specialised travel course (`kind: "special"`) beside `es-course`: three sections, 12 units (airport, tickets, directions, hotel, café, shopping, sights, small talk, health, lost things, phone, problems), each with notes, its own words (looked up in the installed Spanish dictionary), sentences to build and a dialogue with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `de-travel` | course | de | German for travellers, a specialised travel course (`kind: "special"`) beside `de-course`: three sections, 12 units (airport, tickets, directions, hotel, café, shopping, sights, small talk, health, lost things, phone, problems), each with notes, its own words (looked up in the installed German dictionary), sentences to build and a dialogue with English and Croatian translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `ko-travel` | course | ko | Travel Korean, a specialised travel course (`kind: "special"`) beside `ko-course`: three sections, 12 units (airport, tickets, directions, hotel, café, shopping, sights, small talk, health, lost things, phone, problems), each with notes, its own words (looked up in the installed Korean dictionary), sentences to build and a dialogue with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `pt-travel` | course | pt | Travel Portuguese (Portugal), a specialised travel course (`kind: "special"`) beside `pt-course`: three sections, 12 units (airport, tickets, directions, hotel, café, shopping, sights, small talk, health, lost things, phone, problems), each with notes, its own words (looked up in the installed Portuguese dictionary), sentences to build and a dialogue with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `ru-travel` | course | ru | Travel Russian, a specialised travel course (`kind: "special"`) beside `ru-course`: three sections, 12 units (airport, tickets, directions, hotel, café, shopping, sights, small talk, health, lost things, phone, problems), each with notes, its own words (looked up in the installed Russian dictionary), sentences to build and a dialogue with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `lt-travel` | course | lt | Travel Lithuanian, a specialised travel course (`kind: "special"`) beside `lt-course`: three sections, 12 units (airport, tickets, directions, hotel, café, shopping, sights, small talk, health, lost things, phone, problems), each with notes, its own words (looked up in the installed Lithuanian dictionary), sentences to build and a dialogue with English translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `ms-travel` | course | ms | Malay for travellers, a specialised travel course (`kind: "special"`) beside `ms-course`: three sections, 12 units (airport, tickets, directions, hotel, café, shopping, sights, small talk, health, lost things, phone, problems), each with notes, its own words (looked up in the installed Malay dictionary), sentences to build and a dialogue with English translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `fr-travel` | course | fr | French for travellers (France), a specialised travel course (`kind: "special"`) beside `fr-course`: three sections, 12 units (airport, tickets, directions, hotel, café, shopping, sights, small talk, health, lost things, phone, problems), each with notes, its own words (looked up in the installed French dictionary), sentences to build and a dialogue with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `it-travel` | course | it | Italian for travellers (Italy), a specialised travel course (`kind: "special"`) beside `it-course`: three sections, 12 units (airport, tickets, directions, hotel, café, shopping, sights, small talk, health, lost things, phone, problems), each with notes, its own words (looked up in the installed Italian dictionary), sentences to build and a dialogue with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `en-travel` | course | en | English for travellers, a specialised travel course (`kind: "special"`) beside `en-course`: three sections, 12 units (airport, tickets, directions, hotel, café, shopping, sights, small talk, health, lost things, phone, problems), each with notes, its own words (looked up in the installed English dictionary), sentences to build and a dialogue with German and Croatian translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `ja-culture` | course | ja | Japanese culture, a specialised culture course (`kind: "special"`) beside `ja-course`: three sections, 12 units (greetings, politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the year, regions, icons, life today), each with notes, its own words (looked up in JMdict), sentences to build and a reading text with English translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `ja-yakuwarigo` | course | ja | Role language in Japanese fiction (役割語), a specialised course (`kind: "special"`) beside `ja-course`: three sections, 8 units (what role language is, pronouns, the old professor, the young lady and the butler, samurai and ninja, tough guys, dialect as a role, cute endings), each with notes, its own words (looked up in JMdict), sentences to build and an invented reading text with English translations; reuses 8 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `ja-goroawase` | course | ja | Number wordplay (語呂合わせ), a specialised course (`kind: "special"`) beside `ja-course`: three sections, 8 units (the readings numbers lend, the famous ones, days of the year, phone numbers and prices, pager messages, history dates, maths and science, make your own), each with notes, its own words (looked up in JMdict), sentences to build and a reading text with English translations; reuses 8 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `zh-culture` | course | zh | Chinese culture, a specialised culture course (`kind: "special"`) beside `zh-course`: three sections, 12 units (greetings, politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the year, regions, icons, life today), each with notes, its own words (looked up in CC-CEDICT), sentences to build and a reading text with English translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `zh-business` | course | zh | Business Chinese, a specialised course (`kind: "special"`) beside `zh-course`: three sections, 12 units (introductions and titles, WeChat and the phone, formal email, the office, meetings, figures, negotiating, presenting, business dinners, gifts, trade fairs, CV and interview), each with notes, its own words (looked up in CC-CEDICT), sentences to build and a reading text with English translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `es-culture` | course | es | Spanish culture, a specialised culture course (`kind: "special"`) beside `es-course`: three sections, 12 units (greetings, politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the year, regions, icons, life today), each with notes, its own words (looked up in the installed Spanish dictionary), sentences to build and a reading text with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `de-culture` | course | de | German culture, a specialised culture course (`kind: "special"`) beside `de-course`: three sections, 12 units (greetings, politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the year, regions, icons, life today), each with notes, its own words (looked up in the installed German dictionary), sentences to build and a reading text with English and Croatian translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `de-work` | course | de | German for work and daily life, a specialised course (`kind: "special"`) beside `de-course`: three sections, 12 units (the application, the interview, the work contract, the first day, meetings, emails and the phone, being ill, time and rights, registering, renting, money and taxes, family), each with notes, its own words (looked up in the installed German dictionary), sentences to build and a reading text with English and Croatian translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `ko-culture` | course | ko | Korean culture, a specialised culture course (`kind: "special"`) beside `ko-course`: three sections, 12 units (greetings, politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the year, regions, icons, life today), each with notes, its own words (looked up in the installed Korean dictionary), sentences to build and a reading text with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `pt-culture` | course | pt | Portuguese culture, a specialised culture course (`kind: "special"`) beside `pt-course`: three sections, 12 units (greetings, politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the year, regions, icons, life today), each with notes, its own words (looked up in the installed Portuguese dictionary), sentences to build and a reading text with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `pt-paperwork` | course | pt | Portuguese forms of address and paperwork, a specialised course (`kind: "special"`) beside `pt-course`: three sections, 12 units (tu, você and o senhor, titles, letters and emails, the phone and the counter, the NIF, the SNS, residence papers, forms, renting, the bank, bills, working), each with notes, its own words (looked up in the installed Portuguese dictionary), sentences to build and a reading text with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `ru-culture` | course | ru | Russian culture, a specialised culture course (`kind: "special"`) beside `ru-course`: three sections, 12 units (greetings, politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the year, regions, icons, life today), each with notes, its own words (looked up in the installed Russian dictionary), sentences to build and a reading text with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `lt-culture` | course | lt | Lithuanian culture, a specialised culture course (`kind: "special"`) beside `lt-course`: three sections, 12 units (greetings, politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the year, regions, icons, life today), each with notes, its own words (looked up in the installed Lithuanian dictionary), sentences to build and a reading text with English translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `ms-culture` | course | ms | Malaysian culture, a specialised culture course (`kind: "special"`) beside `ms-course`: three sections, 12 units (greetings, politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the year, regions, icons, life today), each with notes, its own words (looked up in the installed Malay dictionary), sentences to build and a reading text with English translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `fr-culture` | course | fr | French culture, a specialised culture course (`kind: "special"`) beside `fr-course`: three sections, 12 units (greetings, politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the year, regions, icons, life today), each with notes, its own words (looked up in the installed French dictionary), sentences to build and a reading text with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `it-culture` | course | it | Italian culture, a specialised culture course (`kind: "special"`) beside `it-course`: three sections, 12 units (greetings, politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the year, regions, icons, life today), each with notes, its own words (looked up in the installed Italian dictionary), sentences to build and a reading text with English and German translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `en-culture` | course | en | British culture, a specialised culture course (`kind: "special"`) beside `en-course`: three sections, 12 units (greetings, politeness, visiting a home, the table, family, school and work, gestures and superstitions, free time, the year, regions, icons, life today), each with notes, its own words (looked up in the installed English dictionary), sentences to build and a reading text with German and Croatian translations; reuses 12 lessons of the language's grammar pack; reviewed by agents acting as native-speaker teachers (`REVIEW.md`) |
| `ja-phrasebook` | phrasebook | ja | Japanese phrasebook: about 300 phrases in 14 situations (essentials to problems), with readings where needed, translations into English, notes, local tips and phrases you are likely to hear (`phrasebook.json`, format `phrasebook-json`, `docs/contracts/phrasebooks/`); written for qinqin, CC BY-SA 4.0, many phrases from `ja-travel`; reviewed by agents acting as native-speaker teachers, not yet by a person |
| `zh-phrasebook` | phrasebook | zh | Chinese phrasebook: about 300 phrases in 14 situations (essentials to problems), with readings where needed, translations into English, notes, local tips and phrases you are likely to hear (`phrasebook.json`, format `phrasebook-json`, `docs/contracts/phrasebooks/`); written for qinqin, CC BY-SA 4.0, many phrases from `zh-travel`; reviewed by agents acting as native-speaker teachers, not yet by a person |
| `es-phrasebook` | phrasebook | es | Spanish phrasebook: about 300 phrases in 14 situations (essentials to problems), with readings where needed, translations into English and German, notes, local tips and phrases you are likely to hear (`phrasebook.json`, format `phrasebook-json`, `docs/contracts/phrasebooks/`); written for qinqin, CC BY-SA 4.0, many phrases from `es-travel`; reviewed by agents acting as native-speaker teachers, not yet by a person |
| `de-phrasebook` | phrasebook | de | German phrasebook: about 300 phrases in 14 situations (essentials to problems), with readings where needed, translations into English and Croatian, notes, local tips and phrases you are likely to hear (`phrasebook.json`, format `phrasebook-json`, `docs/contracts/phrasebooks/`); written for qinqin, CC BY-SA 4.0, many phrases from `de-travel`; reviewed by agents acting as native-speaker teachers, not yet by a person |
| `ko-phrasebook` | phrasebook | ko | Korean phrasebook: about 300 phrases in 14 situations (essentials to problems), with readings where needed, translations into English and German, notes, local tips and phrases you are likely to hear (`phrasebook.json`, format `phrasebook-json`, `docs/contracts/phrasebooks/`); written for qinqin, CC BY-SA 4.0, many phrases from `ko-travel`; reviewed by agents acting as native-speaker teachers, not yet by a person |
| `pt-phrasebook` | phrasebook | pt | European Portuguese phrasebook: about 300 phrases in 14 situations (essentials to problems), with readings where needed, translations into English and German, notes, local tips and phrases you are likely to hear (`phrasebook.json`, format `phrasebook-json`, `docs/contracts/phrasebooks/`); written for qinqin, CC BY-SA 4.0, many phrases from `pt-travel`; reviewed by agents acting as native-speaker teachers, not yet by a person |
| `ru-phrasebook` | phrasebook | ru | Russian phrasebook: about 300 phrases in 14 situations (essentials to problems), with readings where needed, translations into English and German, notes, local tips and phrases you are likely to hear (`phrasebook.json`, format `phrasebook-json`, `docs/contracts/phrasebooks/`); written for qinqin, CC BY-SA 4.0, many phrases from `ru-travel`; reviewed by agents acting as native-speaker teachers, not yet by a person |
| `lt-phrasebook` | phrasebook | lt | Lithuanian phrasebook: about 300 phrases in 14 situations (essentials to problems), with readings where needed, translations into English, notes, local tips and phrases you are likely to hear (`phrasebook.json`, format `phrasebook-json`, `docs/contracts/phrasebooks/`); written for qinqin, CC BY-SA 4.0, many phrases from `lt-travel`; reviewed by agents acting as native-speaker teachers, not yet by a person |
| `ms-phrasebook` | phrasebook | ms | Malay phrasebook: about 300 phrases in 14 situations (essentials to problems), with readings where needed, translations into English, notes, local tips and phrases you are likely to hear (`phrasebook.json`, format `phrasebook-json`, `docs/contracts/phrasebooks/`); written for qinqin, CC BY-SA 4.0, many phrases from `ms-travel`; reviewed by agents acting as native-speaker teachers, not yet by a person |
| `fr-phrasebook` | phrasebook | fr | French phrasebook: about 300 phrases in 14 situations (essentials to problems), with readings where needed, translations into English and German, notes, local tips and phrases you are likely to hear (`phrasebook.json`, format `phrasebook-json`, `docs/contracts/phrasebooks/`); written for qinqin, CC BY-SA 4.0, many phrases from `fr-travel`; reviewed by agents acting as native-speaker teachers, not yet by a person |
| `it-phrasebook` | phrasebook | it | Italian phrasebook: about 300 phrases in 14 situations (essentials to problems), with readings where needed, translations into English and German, notes, local tips and phrases you are likely to hear (`phrasebook.json`, format `phrasebook-json`, `docs/contracts/phrasebooks/`); written for qinqin, CC BY-SA 4.0, many phrases from `it-travel`; reviewed by agents acting as native-speaker teachers, not yet by a person |
| `en-phrasebook` | phrasebook | en | English phrasebook: about 300 phrases in 14 situations (essentials to problems), translations into German and Croatian, notes, local tips and phrases you are likely to hear (`phrasebook.json`, format `phrasebook-json`, `docs/contracts/phrasebooks/`); written for qinqin, CC BY-SA 4.0, many phrases from `en-travel`; reviewed by agents acting as native-speaker teachers, not yet by a person |
| `ja-exam-n1` | exam | ja | Japanese practice-exam questions at about JLPT N1 (#659): vocabulary, grammar and reading, one file per question type under `authored/`, built into `exam.json` with the exam layout from `paper.json` by `node scripts/build-exam-pack.mjs` (`--validate` checks the authored files, `--check` also the built file; format in `docs/contracts/exam-packs/README.md`, writing rules in `AUTHORING.md`); written for qinqin, CC BY-SA 4.0; not taken from any JLPT paper or book; version 1.0 holds 1,057 questions of 13 types; not reviewed by a native speaker |
| `ja-exam-n2` | exam | ja | Japanese practice-exam questions at about JLPT N2 (#659): vocabulary (with spelling in kanji and word formation), grammar and reading, one file per question type under `authored/`, built into `exam.json` by `node scripts/build-exam-pack.mjs --pack plugins/data/ja-exam-n2`; written for qinqin, CC BY-SA 4.0; not taken from any JLPT paper or book; version 1.1 holds 1,136 questions of 14 types, about 16 full exams; not reviewed by a native speaker |
| `ja-exam-n3` | exam | ja | Japanese practice-exam questions at about JLPT N3 (#659): vocabulary (with spelling in kanji), grammar and reading, one file per question type under `authored/`, built into `exam.json` by `node scripts/build-exam-pack.mjs --pack plugins/data/ja-exam-n3`; written for qinqin, CC BY-SA 4.0; not taken from any JLPT paper or book; version 1.1 holds 1,168 questions of 12 types, about 16 full exams; not reviewed by a native speaker |
| `ja-exam-n4` | exam | ja | Japanese practice-exam questions at about JLPT N4 (#659): vocabulary (with spelling in kanji), grammar and reading, one file per question type under `authored/`, built into `exam.json` by `node scripts/build-exam-pack.mjs --pack plugins/data/ja-exam-n4`; written for qinqin, CC BY-SA 4.0; not taken from any JLPT paper or book; version 1.1 holds 912 questions of 11 types, about 16 full exams; not reviewed by a native speaker |
| `ja-exam-n5` | exam | ja | Japanese practice-exam questions at about JLPT N5 (#659): vocabulary (with spelling in kanji or katakana), grammar and reading, one file per question type under `authored/`, built into `exam.json` by `node scripts/build-exam-pack.mjs --pack plugins/data/ja-exam-n5`; written for qinqin, CC BY-SA 4.0; not taken from any JLPT paper or book; version 1.1 holds 688 questions of 10 types, about 16 full exams; not reviewed by a native speaker |
| `zh-exam-hsk1` | exam | zh | Chinese practice-exam questions at about HSK 1 of the new HSK (#659), with pinyin over every word: reading (matching replies, words for the gaps, short texts with three choices), one file per question type under `authored/`, built into `exam.json` by `node scripts/build-exam-pack.mjs --pack plugins/data/zh-exam-hsk1`; written for qinqin, CC BY-SA 4.0; not taken from any HSK paper or book; version 0.1 holds 75 questions, about five full exams; not reviewed by a native speaker |
| `zh-exam-hsk2` | exam | zh | Chinese practice-exam questions at about HSK 2 of the new HSK (#659), with pinyin over every word: reading (words for the gaps, matching replies, short texts with three choices) and characters written from pinyin, built like `zh-exam-hsk1`; written for qinqin, CC BY-SA 4.0; not taken from any HSK paper or book; version 0.1 holds 100 questions, about four full exams; not reviewed by a native speaker |
| `zh-exam-hsk3` | exam | zh | Chinese practice-exam questions at about HSK 3 of the new HSK (#659): reading (matching replies, words for the gaps, short and mid-length texts with three choices) and characters written from pinyin, one file per question type under `authored/`, built into `exam.json` by `node scripts/build-exam-pack.mjs --pack plugins/data/zh-exam-hsk3`; written in simplified characters for qinqin, CC BY-SA 4.0; not taken from any HSK paper or book; version 0.2 holds 181 questions, about five full exams; not reviewed by a native speaker |
| `zh-exam-hsk4` | exam | zh | Chinese practice-exam questions at about HSK 4 of the new HSK (#659): reading only (words for the gaps, short and mid-length texts with four choices, sentences to put into a text), one file per question type under `authored/`, built into `exam.json` by `node scripts/build-exam-pack.mjs --pack plugins/data/zh-exam-hsk4`; written in simplified characters for qinqin, CC BY-SA 4.0; not taken from any HSK paper or book; version 0.1 holds 155 questions, about five full exams; not reviewed by a native speaker |
| `zh-exam-hsk5` | exam | zh | Chinese practice-exam questions at about HSK 5 of the new HSK (#659): reading only (cloze texts, parts of a text to put in order, long texts with four choices), one file per question type under `authored/`, built into `exam.json` by `node scripts/build-exam-pack.mjs --pack plugins/data/zh-exam-hsk5`; written in simplified characters for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as test takers, CC BY-SA 4.0; not taken from any HSK paper or book; version 1.0 holds 648 questions, about 18 full exams; not reviewed by a native speaker |
| `zh-exam-hsk6` | exam | zh | Chinese practice-exam questions at about HSK 6 of the new HSK (#659): reading only (cloze texts, sentences to put into a text, long texts with four choices), built like `zh-exam-hsk5`; written in simplified characters for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as test takers, CC BY-SA 4.0; not taken from any HSK paper or book; version 1.0 holds 712 questions, about 17 full exams; not reviewed by a native speaker |
| `de-exam-a1` | exam | de | German practice-exam questions at about CEFR A1 (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text), three choices marked a, b, c; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with the Goethe-Institut, telc or ÖSD; not reviewed by a native speaker |
| `de-exam-a2` | exam | de | German practice-exam questions at about CEFR A2 (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text), three choices marked a, b, c; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with the Goethe-Institut, telc or ÖSD; not reviewed by a native speaker |
| `de-exam-b1` | exam | de | German practice-exam questions at about CEFR B1 (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text and an article), three choices marked a, b, c; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with the Goethe-Institut, telc or ÖSD; not reviewed by a native speaker |
| `de-exam-b2` | exam | de | German practice-exam questions at about CEFR B2 (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text and an article), three choices marked a, b, c; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with the Goethe-Institut, telc or ÖSD; not reviewed by a native speaker |
| `es-exam-a1` | exam | es | Spanish practice-exam questions at about CEFR A1 in the style of the DELE exams, in the Spanish of Spain (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text), three choices marked a, b, c, explanations in English and German; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as blind test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with the Instituto Cervantes; version 1.0 holds 480 questions, about 16 full exams; not reviewed by a native speaker |
| `es-exam-a2` | exam | es | Spanish practice-exam questions at about CEFR A2 in the style of the DELE exams, in the Spanish of Spain (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text), three choices marked a, b, c, explanations in English and German; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as blind test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with the Instituto Cervantes; version 1.0 holds 481 questions, about 16 full exams; not reviewed by a native speaker |
| `fr-exam-a1` | exam | fr | French practice-exam questions at about CEFR A1 in the style of the DELF exams, in the French of France (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text), three choices marked a, b, c, explanations in English and German; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as blind test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with France Éducation international; version 1.0 holds 480 questions, about 16 full exams; not reviewed by a native speaker |
| `fr-exam-a2` | exam | fr | French practice-exam questions at about CEFR A2 in the style of the DELF exams, in the French of France (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text), three choices marked a, b, c, explanations in English and German; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as blind test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with France Éducation international; version 1.0 holds 480 questions, about 16 full exams; not reviewed by a native speaker |
| `it-exam-a1` | exam | it | Italian practice-exam questions at about CEFR A1 in the style of the CELI exams, in standard Italian (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text), three choices marked a, b, c, explanations in English and German; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as blind test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with the Università per Stranieri di Perugia, Siena or the Società Dante Alighieri; version 1.0 holds 480 questions, about 16 full exams; not reviewed by a native speaker |
| `it-exam-a2` | exam | it | Italian practice-exam questions at about CEFR A2 in the style of the CELI exams, in standard Italian (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text), three choices marked a, b, c, explanations in English and German; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as blind test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with the Università per Stranieri di Perugia, Siena or the Società Dante Alighieri; version 1.0 holds 480 questions, about 16 full exams; not reviewed by a native speaker |
| `en-exam-a1` | exam | en | English practice-exam questions at about CEFR A1 in the style of the Cambridge English exams, in British English (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text), three choices marked a, b, c, explanations in English, German and Croatian; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as blind test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with Cambridge University Press & Assessment, IELTS or Trinity; version 1.0 holds 480 questions, about 16 full exams; not reviewed by a native speaker |
| `en-exam-a2` | exam | en | English practice-exam questions at about CEFR A2 in the style of the Cambridge English exams, in British English (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text), three choices marked a, b, c, explanations in English, German and Croatian; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as blind test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with Cambridge University Press & Assessment, IELTS or Trinity; version 1.0 holds 480 questions, about 16 full exams; not reviewed by a native speaker |
| `ru-exam-a1` | exam | ru | Russian practice-exam questions at about CEFR A1 in the style of the TORFL (ТРКИ) exams, in standard Russian (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text), three choices marked a, b, c, explanations in English and German; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as blind test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with the TORFL (ТРКИ) testing centres; version 1.0 holds 480 questions, about 16 full exams; not reviewed by a native speaker |
| `ru-exam-a2` | exam | ru | Russian practice-exam questions at about CEFR A2 in the style of the TORFL (ТРКИ) exams, in standard Russian (#659): vocabulary and grammar in sentences and a short text, and reading (short messages, notices matched to situations, a longer text), three choices marked a, b, c, explanations in English and German; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as blind test takers, CC BY-SA 4.0; not taken from any exam paper or book; not connected with the TORFL (ТРКИ) testing centres; version 1.0 holds 483 questions, about 16 full exams; not reviewed by a native speaker |
| `ko-exam-topik1` | exam | ko | Korean practice-exam questions in the style of the reading part of TOPIK I (levels 1–2, #659): what a text is about, words and forms for a gap, notices, matching content, main ideas, sentence order, placing a sentence and texts with two questions, four choices marked ①–④, one file per question type under `authored/`, built into `exam.json` by `node scripts/build-exam-pack.mjs --pack plugins/data/ko-exam-topik1`; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as test takers, CC BY-SA 4.0; not taken from any TOPIK paper or book; version 1.0 holds 640 questions, about sixteen full exams; not reviewed by a native speaker |
| `ko-exam-topik2` | exam | ko | Korean practice-exam questions in the style of the reading part of TOPIK II (levels 3–6, #659): grammar gaps and similar expressions, ads and notices, graphs and news items, sentence order, short and long cloze texts, headlines, mid-length texts, main ideas, placing a sentence and long texts, four choices marked ①–④, one file per question type under `authored/`, built into `exam.json` by `node scripts/build-exam-pack.mjs --pack plugins/data/ko-exam-topik2`; written for qinqin by an AI model and checked by AI agents acting as native-speaker teachers and as test takers, CC BY-SA 4.0; not taken from any TOPIK paper or book; version 0.1 holds 250 questions, about five full exams; not reviewed by a native speaker |
| `de-course` | course | de | the German course for Croatian and English speakers (≈ A1–B2): a start section (the alphabet and spelling, long and short vowels, ä ö ü, ei ie eu, consonants, stress, regional words, du and Sie, numbers and the clock) and four level sections, 52 units with themes, every `de-grammar-hr` lesson and, in ≈ A1–A2, a reading text with English and Croatian translations; titles and notes in English (written for English speakers) and Croatian; the grammar shown from `de-grammar-en` for English explanations (`grammarLanguages`); filled from `de-levels`; written for qinqin, CC BY-SA 4.0, reviewed by agents (`REVIEW.md`) |
| `ru-course` | course | ru | the Russian course (≈ A1–B1): a start section (the letters in five groups opening the Cyrillic trainer, stress and unstressed vowels, reading rules, hard and soft consonants, first phrases) and three level sections, 50 units with themes, the `ru-grammar` lessons (`ru-grammar-de` in a German interface) and, in ≈ A1–A2, a reading text with stress marks and English and German translations; titles and notes in English and German; filled from `ru-levels`, a few ≈ B1 words left out (`skip`); written for qinqin, CC BY-SA 4.0, reviewed by agents (`REVIEW.md`) |
| `pt-course` | course | pt | the European Portuguese course (≈ A1–B1): a start section "Sounds and spelling" (the 12 `pt-grammar` pronunciation lessons, first phrases with tu and o senhor / a senhora, numbers 0–20) and three level sections, 42 units with themes, the `pt-grammar` lessons (`pt-grammar-de` in a German interface) and, in ≈ A1–A2, a reading text set in Portugal with English and German translations; titles and notes in English and German; filled from `pt-levels`, about 100 words left out (`skip`); written for qinqin, CC BY-SA 4.0, reviewed by agents (`REVIEW.md`) |
| `es-course` | course | es | the Spanish course (Spain, ≈ A1–B1): a start section "Sounds and spelling" (the 11 `es-grammar` pronunciation lessons, first phrases with tú, vosotros and usted, numbers 0–20) and three level sections, 42 units with themes, the `es-grammar` lessons (`es-grammar-de` in a German interface) and, in ≈ A1–B1, a reading text set in Spain with English and German translations; titles and notes in English and German; filled from `es-levels`, 128 words left out (`skip`); written for qinqin by an AI model, CC BY-SA 4.0, reviewed by agents, not yet by a person (`REVIEW.md`) |
| `it-course` | course | it | the Italian course (standard Italian, ≈ A1–B1): a start section "Sounds and spelling" (the 9 `it-grammar` pronunciation lessons, first phrases with tu, Lei and voi, numbers 0–20) and three level sections, 42 units with themes, the `it-grammar` lessons (`it-grammar-de` in a German interface) and, in ≈ A1–B1, a reading text set in Italy with English and German translations; titles and notes in English and German; filled from `it-levels`, 27 words left out (`skip`); written for qinqin by an AI model, CC BY-SA 4.0, reviewed by agents, not yet by a person (`REVIEW.md`) |
| `fr-course` | course | fr | the French course (the French of France, ≈ A1–B1): a start section "Sounds and spelling" (the 10 `fr-grammar` pronunciation lessons, first phrases with tu and vous, numbers 0–20) and three level sections, 40 units with themes, the `fr-grammar` lessons (`fr-grammar-de` in a German interface) and, in ≈ A1–B1, a reading text set in France with English and German translations; titles and notes in English and German; filled from `fr-levels`, 12 words left out (`skip`); written for qinqin by an AI model, CC BY-SA 4.0, reviewed by agents, not yet by a person (`REVIEW.md`) |
| `lt-course` | course | lt | the Lithuanian course (≈ A1–B1): a start section "Sounds and spelling" (the 2 `lt-grammar` sounds lessons, greetings, please and thank you, numbers) and three level sections, 37 units with themes, the `lt-grammar` lessons and, in ≈ A1–B1, a reading text set in Lithuania with an English translation; the server fills the units from `lt-levels` and leaves out 8 words; written for qinqin by an AI model and reviewed by agents acting as native-speaker teachers, not yet by a person, CC BY-SA 4.0 (#206) |

Components pack format (`format: components-tsv`): `components.tsv` holds one
character per line, the character, a tab and its parts separated by spaces
(`語<TAB>言 口 吾 五 二`); the character is one Han code point, each part one
code point, duplicates are kept once, the character itself is dropped, and at
most 32 parts remain. The optional `parts.tsv` gives a part's stroke count
(`言<TAB>7`, 1–64). `#` starts a comment line; a malformed line fails the pack
with its line number; a line is at most 4 KiB and each file at most 8 MiB. The
pack's `language` is stored as its primary subtag (`zh-tw` becomes `zh`).

Sentences pack format (`format: json`): `sentences.json` is `{"entries": [{"word",
"reading", "sentences": [{"hanzi", "pinyin", "translation", "id", "by", "tid", "tby"}]}]}`. Each group's `word` is linked
to the best word entry with that written form (or kana reading); with the optional `reading` (#373), the word with
both the form and the reading comes first. Unknown words are
skipped and reported. `hanzi` (the sentence) and `translation` are required; the
reading `pinyin` (pinyin, or kana for Japanese) is optional and left out rather
than guessed. `id` is the sentence's Tatoeba id (its credit); `by`, `tid` and `tby` (its owner, and its
translation's id and owner) are optional, but a `tby` needs its `tid`. A sentence with an `id` and no owner is
credited "Tatoeba #<id>". A Tatoeba sentence two packs give one entry is listed once (the copy with an owner).

Short-meanings dictionary format (`type: dictionary`, `format: glosses-json`, #373): `glosses.json` is
`{"entries": [{"word", "reading", "glosses": [...]}]}`, 1 to 20 glosses of at most 300 characters per line, most
important first. Each line becomes one sense tagged `short` (and `reading:<reading>`) on the existing word entry with
that form and reading (`BestWordReading`); it never makes an entry, and unknown words are skipped and counted. The
sense display rule shows a short sense first and folds the rest behind it on cards and in the lookup popup
(`docs/contracts/senses/`). `qinqin seed` imports such a dictionary after the other dictionaries; installed from
Settings → Data, it needs JMdict (or the dictionary it attaches to) installed first. A re-import rewrites only the
words whose line changed.

A line may give `senses` instead of `glosses` (#710): 1 to 32 lists of 1 to 20 glosses, each list one sense (not
tagged `short`), in order; and a `key`, the entry key of the word it attaches to (the line then needs no matching
form and reading). The manifest's `glossLanguage` names the language of the meanings. This is how a **meaning pack of
one language pair** (`openrussian-en`, `openrussian-de`) adds meanings to the words of a **language-only** dictionary
(`ru-words`: a `json` dictionary whose lines give `key`, `pos`, readings and `attrs` and no `glosses`, so each word
holds one sense without meanings and stays found when no meaning pack is installed). The rules for
the Russian packs are under "Russian packs" below.

Grammar pack format (`format: json`): `lessons.json` is `{"levels": [{"id",
"name", "schemeLevels": [{"scheme": "<levels pack id>", "level": "<level name>"}]}],
"lessons": [{"id", "level", "title", "summary", "pattern": [...], "body": [...],
"examples": [{"id", "text", "reading", "translation", "focus", "distractors": [...],
"noOrder"}], "sameAs": [...], "tags": [...], "words": [...]}]}`.
Lesson text is plain text. A pack holds 1 to 1,000 lessons. The optional
`sameAs` (at most 5) names lessons of other packs that teach the same grammar
point, as `"<packId>:<lessonId>"`; the Grammar page then shows the two
together and each lesson links the other. A target that is not installed is
ignored; a pack may not name itself. The optional `tags` (#373; at most 10 lowercase ids such as `permission` or
`giving-receiving`, none twice) are the lesson's topics: the Grammar page filters by them, and a lesson sharing a
point (`sameAs`) is found by its partner's tags too. The optional `words` (at most 12, each at most 20
characters, none twice) are the lesson's key words as a dictionary writes them: the lesson links their entries,
the word's page shows the lesson, and once the learner has learned the point those words get no word salad or
cloze card ([docs/contracts/grammar/README.md](../../docs/contracts/grammar/README.md#key-words)). `focus` (a part of `text`) and at least two
`distractors` that are wrong in that sentence give a fill-the-gap exercise.
The optional `noOrder: true` on an example skips its word-order exercise for a
sentence whose tokens have a second legal order (time-adverb fronting, `A和B`
symmetry, `都` object fronting); its fill-the-gap exercise still runs. Absent
means false. The full limits are enforced by
`server/internal/grammar/schema.go`.

The other hand-written samples live in `plugins/samples/`, outside the default
seed root. The DICTIONARIES `zh-mini` (pinyin → bopomofo, traditional
variants), `ja-mini` (kana readings, romaji search) and `es-mini` (four
Spanish words; the former demo pack `es-demo`, retired once the Spanish
packs were pinned, #207) are keyed by written form, so next to CC-CEDICT,
JMdict and `es-words` they would add a second,
part-of-speech-less card for the same words, ranked first. The LEVEL packs
`hsk-mini` (word levels with derived character levels) and `jlpt-mini` (an N5
sample) would add a second, duplicate badge next to the bundled HSK 3.0 and
JLPT kanji and word lists; the map hides them even when seeded. Seed them explicitly
(for a small demo database, or alongside the full bundle) with
`qinqin seed --packs plugins/samples` (or `--packs plugins/data,plugins/samples`).
The seed tests use them as small fixtures.

Remote packs (the starter bundle: compressed upstream files as shipped, and
the converted Jiten list, with `LICENSE` and `ATTRIBUTION.md` in each
directory; `kanjivg-components`, `unidic-pitch`, and the sentence, glosses and
Wiktionary pitch packs are remote packs too):

| Pack | Type | Language | Contents |
|------|------|----------|----------|
| `cedict` | dictionary | zh | CC-CEDICT words (`dictionary.txt.gz`) |
| `unihan` | dictionary | zh | radical-stroke counts, variants, definitions (`Unihan.zip`) |
| `jmdict` | dictionary | ja | JMdict words (`jmdict.xml.gz`) |
| `kanjidic2` | dictionary | ja | KANJIDIC2 kanji (`kanjidic2.xml.gz`) |
| `ko-hanja-chars` | dictionary | ko | Korean character entries for the 8,525 Hanja Unihan gives a Hangul reading: readings (음, type `pron`), English definition, strokes, `education` on the 1,800 education Hanja; no Korean meaning (훈); bundled, built by `go run ./tools/koreanpacks hanja` from the `unihan` pack, Unicode License v3 |
| `jiten-frequency` | frequency | ja | Jiten global word frequency ranks, converted to `freq.csv.gz` (`term,reading,rank`, ranks unmodified) |
| `kanjivg-strokes` (not committed: `scripts/fetch-kanjivg-strokes.sh` builds it into `plugins/data-strokes`, the image builds it) | strokes | ja | the stroke order of kana and Japanese kanji forms from KanjiVG `r20260714` (CC BY-SA 3.0, © Ulrich Apel), pen centre lines widened into outlines (an adaptation, same licence) |
| `kanjivg-components` | components | ja | the parts each kanji is drawn from, derived from KanjiVG `r20260714` (CC BY-SA 3.0, © Ulrich Apel), for the radical and part lookup: `components.tsv` (`語<TAB>言 口 吾 五 二`, 6,312 kanji) and `parts.tsv` (part stroke counts); `LICENSE` is KanjiVG's `COPYING`; rebuilt by `scripts/fetch-kanjivg-components.sh` |
| `unidic-pitch` | pitch | ja | Japanese pitch accents: the accent types (aType) of UniDic 2.1.2's dictionary forms (BSD 3-clause, © The UniDic Consortium), built by `scripts/fetch-unidic-pitch.sh` from the pinned unidic-lite 1.0.8 sdist: `pitch.tsv.gz` (`橋<TAB>はし<TAB>2`, 213,356 rows, `docs/contracts/pitch/`); `LICENSE` is UniDic's BSD text (pinned in `UPSTREAM.sha256`) |
| `glyph-forms` | glyph-forms | none | historical forms of Chinese characters (oracle bone, bronze, seal, clerical) from the Wikimedia Commons Ancient Chinese characters project, built by `server/tools/glyphforms` in CI (`.github/workflows/glyph-forms.yml`): `forms.tsv` (character, script, drawing, author, licence, file page) and the cleaned drawings under `forms/`; each drawing keeps its own licence (public domain, CC0, CC BY or CC BY-SA) and is credited in `forms.tsv` and in the app; `ATTRIBUTION.md` counts the drawings by licence and lists what was left out; coverage in `REPORT.md` |

Committed level lists (converted; each with an `ATTRIBUTION.md`, and the
upstream `LICENSE` where upstream has one; `jlpt-kanji` also carries the
KANJIDIC2 licence as `LICENSE-KANJIDIC2`, and both JLPT packs carry OpenJLPT's
CC BY-SA 4.0 legal code as `LICENSE`):

| Pack | Type | Language | Scheme | Contents | Licence |
|------|------|----------|--------|----------|---------|
| `hsk-chars` | levels | zh | HSK 3.0 (characters) | the official HSK character list, unit `character`: the characters to recognise (认读字) per level, HSK 1 246, HSK 2 125, HSK 3 284, HSK 4 441, HSK 5 431, HSK 6 413, HSK 7–9 1,148 (3,088, none repeated; the 1,200 characters to write, 书写字, assign no level) | no reuse licence granted (CTI Legal Notice: source must be indicated, reasonable good-faith quoting only); included with attribution at the project owner's decision; legal status not verified (no `LICENSE` file) |
| `hsk-words` | levels | zh | HSK 3.0 (words) | the official HSK word list, unit `word`, each entry with its pinyin as reading: HSK 1 300, HSK 2 198, HSK 3 497, HSK 4 997, HSK 5 1,591, HSK 6 1,792, HSK 7–9 5,584 (from the syllabus's 11,000 rows: 300/200/500/1,000/1,600/1,800/5,600; 41 homographs repeating an easier row's form and pinyin, 本1/本2 běn, are kept once) | no reuse licence granted (CTI Legal Notice: source must be indicated, reasonable good-faith quoting only); included with attribution at the project owner's decision; legal status not verified (no `LICENSE` file) |
| `joyo-grades` | levels | ja | Jōyō kanji by school grade | the 2,136 jōyō kanji by KANJIDIC2 grade, unit `character`: Grade 1 80, Grade 2 160, Grade 3 200, Grade 4 202, Grade 5 193, Grade 6 191, Secondary 1,110; jinmeiyō excluded; derived by `scripts/prepare-standard-levels.mjs` (the map's Group-by hides it, the built-in Grade covers it) | CC BY-SA 4.0, EDRDG (derived) |
| `kanken-kanji` | levels | ja | Kanji Kentei (漢検) levels | kanji by Kanji Kentei level, unit `character`: 10級 80, 9級 160, 8級 200, 7級 202, 6級 193, 5級 191, 4級 313, 3級 284, 準2級 328, 2級 189 (with the jōyō forms 𠮟 剝 塡 頰), 準1級 1,159, 1級 2,532 (準1級 and 1級 unverified, see `docs/sources.md`); levels from the Rust crate `kanji` 2.0.0 (MIT, Colin Woodbury), order from KANJIDIC2; built by `scripts/prepare-kanken-levels.mjs <kanji-crate-dir>`, see `docs/sources.md` | CC BY-SA 4.0 (order from KANJIDIC2); the level lists MIT (`LICENSE-kanji-crate`) |
| `tgh-chars` | levels | zh | 通用规范汉字表 (2013) levels | the 8,105 characters of the State Council table by `kTGH` serial, unit `character`: Level 1 3,500, Level 2 3,000, Level 3 1,605; derived by `scripts/prepare-standard-levels.mjs` | Unicode License v3 (derived from Unihan) |
| `jlpt-words` | levels | ja | JLPT words (approximate) | approximate JLPT vocabulary levels (no official list since 2010), unit `word`, levels ≈ N5 817, ≈ N4 738, ≈ N3 2,331, ≈ N2 2,468, ≈ N1 3,635 (9,989 JMdict words as `{"form", "reading"}`, kana-only words as their kana). Jonathan Waller's word levels (tanos.co.uk, CC BY, via OpenJLPT 0d1d341, CC BY-SA 4.0) for the 7,066 words on his lists; reviewed overrides (`scripts/jlpt-words/overrides.tsv`, 43 rows, CC BY-SA 4.0) and a reviewed core of 629 N5/N4 textbook words (`scripts/jlpt-words/core.tsv`, CC BY-SA 4.0) set their own levels first; the other 2,251 words are qinqin's estimate: the Jiten rank (cuts fitted on Waller's levels), JMdict's priority tags, harder kanji (one level at most), reviewed lower bounds (`floor.tsv`) and junk entries (`junk.tsv`); grammar pieces, counted amounts, particles and noise are left out. Waller words and Jiten ranks no JMdict entry matches are listed in `UNMATCHED.tsv`. Built by `scripts/prepare-jlpt-words.mjs --openjlpt <dir>` from OpenJLPT, `jiten-frequency`, `jmdict`, `jlpt-kanji`, `joyo-grades` and `scripts/jlpt-words`; see `docs/sources.md` | CC BY-SA 4.0 (adapts OpenJLPT, the Jiten ranks and JMdict; Waller's levels CC BY, credit tanos.co.uk; the core list CC BY-SA 4.0) |
| `jlpt-kanji` | levels | ja | JLPT kanji (approximate) | kanji by approximate JLPT level, unit `character`: N5 80, N4 167, N3 391, N2 397, N1 1,352. Base: Jonathan Waller's kanji lists (tanos.co.uk, CC BY) via OpenJLPT 0d1d341 (2,211 kanji, levels kept; unofficial, as every N5–N1 list is; his N1 holds 247 jinmeiyō name kanji). The kanji he omits: 68 at the level of his easiest word written with them when that is N3 or harder and the word is not usually written in kana (頃 謎 N3), the other 104 placed from KANJIDIC2's old JLPT level or school grade like the 4 other kanji added (108 in all); 暑 N4 as a reviewed override, see `docs/sources.md` | CC BY-SA 4.0 (OpenJLPT; derived levels EDRDG); Waller's levels CC BY, credit tanos.co.uk |
| `ko-hanja` | levels | ko | Korean education Hanja (1,800) | the 1,800 basic Hanja for education (교육용 기초 한자, 2007), unit `character`, one level "Education Hanja (1,800)", fewest strokes first; a ready-made deck, not the default study path; Unihan `kKoreanEducationHanja` gives no middle/high school split; the characters come from `ko-hanja-chars`; built by `go run ./tools/koreanpacks hanja` | Unicode License v3 |

Level pack format: `levels.json` is `{"unit": "word" | "character", "levels":
[{"name": "N5", "entries": [...]}]}`, levels easiest first. An entry is a
written form (`"外"`) or `{"form": "風", "reading": "かぜ"}`; the optional
reading makes a word-unit import prefer the word that has both the form and
the reading (風 かぜ rather than the usually-kana 振り ふり, also written 風)
and falls back to the form alone when no word has both. Plain-string packs
are unchanged. The `jlpt-words` pack gives a reading with every kanji word.
An entry may also carry a `key`, the dictionary's entry key, tried first as a
deck pack's is (`{"form": "matyti", "reading": "matýti", "key": "matyti|verb"}`:
Lithuanian words spelt alike fold to one plain reading); without a live word
of that key the form and reading resolve as above. `lt-levels` gives keys.

`node scripts/prepare-jlpt-words.mjs --openjlpt <dir>` rebuilds `jlpt-words`
from a clone of OpenJLPT at the pinned commit (kept outside the repository;
the clone commands are in `scripts/prepare-level-packs.mjs`), the bundled
`jiten-frequency`, `jmdict`, `jlpt-kanji` and `joyo-grades` and the project
lists in `scripts/jlpt-words/` (byte for byte the same on a re-run;
`--calibrate --openjlpt <dir>` prints the threshold fits, their agreement
with Waller's levels, the anchors and the other checks; the committed-pack
test runs when `QINQIN_OPENJLPT` names the clone). The former local-only JLPT vocabulary pack
(`prepare-level-packs.mjs --jlpt-vocab`, the same id `jlpt-words`) is gone:
delete `plugins/data-local/jlpt-words` if you generated it: both have the id
`jlpt-words`, and a seed keeps whichever it imports last (path order).

HSK 3.0 words (`hsk-words`) and characters (`hsk-chars`) come from the official syllabus 《HSK 考试大纲》 /
Syllabus for the Chinese Proficiency Test, published 2025-11 and effective
2026-07, issued by 中外语言交流合作中心 (CLEC) and distributed by CTI at
https://www.chinesetest.cn. No reuse licence is granted: the site's Legal
Notice (https://www.chinesetest.cn/legal-notice) says its content is
copyrighted by CTI or the content providers, requires the source to be
indicated, and permits reproduction only as reasonable, good-faith quoting for
informative public use; the PDF carries a copy-protection flag. The packs
hold only the vocabulary (word) list and the list of characters to recognise
(认读字), as plain lists with levels (and the words' pinyin as lookup
readings), and none of the syllabus's descriptions, task and topic lists,
lists of characters to write or explanatory text. The `zh-grammar` pack uses
the syllabus's grammar outline as a topic index only (no syllabus text
reproduced). They are
included with attribution at the project owner's decision; the legal status
of including these lists has not been verified (see each pack's
`ATTRIBUTION.md`). Its part "HSK 词汇大纲" is a table: serial number, level
(1–6, 7-9), word, pinyin, part of speech; its part "HSK 汉字大纲" numbers
the characters to recognise (认读字) per level and the characters to write
(书写字). One command rebuilds both packs; keep the
inputs OUTSIDE the repository (they are gitignored as well, and must never be
committed):

```bash
mkdir /tmp/hsk-syllabus && cd /tmp/hsk-syllabus
curl -fsSLo syllabus.pdf 'https://hsk.cn-bj.ufileos.com/3.0/%E6%96%B0%E7%89%88HSK%E8%80%83%E8%AF%95%E5%A4%A7%E7%BA%B21219.pdf'
pdftotext -tsv syllabus.pdf syllabus.tsv     # poppler-utils
cd -
node scripts/prepare-hsk-syllabus.mjs /tmp/hsk-syllabus/syllabus.tsv --pdf /tmp/hsk-syllabus/syllabus.pdf
```

The converter reads the word boxes of `pdftotext -tsv` (the `-layout` text
misplaces cells of this table), drops the 汉考国际 watermark and the page
numbers, checks that the serial numbers run 1–11,000 with no gap or
duplicate, and fails naming the rows otherwise. A level cell such as
"1（4）" keeps its first level; a homograph number (本1, 本2) is removed; the
pinyin becomes the entry's reading (the first of "shéi/shuí"), which the
importer compares toneless with CC-CEDICT's pinyin. With `--pdf` the PDF's
SHA-256 goes into `ATTRIBUTION.md`, and a re-run reproduces the pack byte for
byte. For `hsk-chars` it reads the numbered columns ("1. 爱"), checks that
each list numbers 1..N, drops the watermark by glyph height (汉, 考, 国 and
际 are also listed characters), gives each character the level of the 认读字
list that introduces it, and checks that every 书写字 character is recognised
at or below its level. This edition lists 3,088 characters to recognise,
not the "3,000" (300 per level, 1,200 for HSK 7–9) often quoted from the 2021
standard. The 3,088 characters all resolve at seed time, and
they agree with the levels derived from the words on all but 3 (店, 留, 饺).
On the map, the word scheme shows the characters its words are written
with, each at the lowest level of a word that uses it; a one-character word
(好) links to the character entry, since CC-CEDICT gives single characters as
characters. Against the bundled CC-CEDICT, 2 of the 10,959 listed forms (each unknown form is reported once) do not
resolve and are skipped at seed time ("unknown forms skipped"): 精彩纷呈 and
口哨儿 (HSK 7–9); the words' 3,088 distinct characters all resolve (HSK 1 248,
HSK 2 123, HSK 3 284, HSK 4 441, HSK 5 431, HSK 6 413, HSK 7–9 1,148, each at
its lowest level).

The older ivankra/hsk30 packs (`hsk30-chars`, `hsk30-words`), which
`scripts/prepare-level-packs.mjs --hsk` can still generate into the
gitignored `plugins/data-local/`, are superseded by the official word and
character lists.

`scripts/prepare-standard-levels.mjs` rebuilds `joyo-grades` and `tgh-chars` byte for byte
from the bundled `kanjidic2` and `unihan` packs alone (no network).

`scripts/prepare-kanken-levels.mjs <kanji-crate-dir>` rebuilds `kanken-kanji` from the `kanji` 2.0.0 crate
(download commands in its header) and the bundled `kanjidic2`.

`scripts/prepare-level-packs.mjs <openjlpt-dir>` rebuilds the `jlpt-kanji`
directory byte for byte from a clone of OpenJLPT at the pinned commit (the
clone commands are in its header; only its JSON lists and `LICENSE` are read)
and the bundled `kanjidic2/kanjidic2.xml.gz`; `--calibrate <openjlpt-dir>`
prints the evaluation of its gap-fill thresholds.

The importers read the compressed files directly, so the Docker image (and a
checkout after `make data`) seeds with no network and no decompression step. Run
`scripts/fetch-seeds.sh` to refresh the bundle; it rewrites these pack
directories in the bundled layout and removes any legacy decompressed
payloads (`dictionary.txt`, `jmdict.xml`, `kanjidic2.xml`). The Jiten pack
alone is refreshed by `scripts/fetch-jiten-frequency.sh`, a manual
maintainer step: re-check Jiten's licence first and pass
`JITEN_LICENCE_CHECKED=<YYYY-MM-DD> JITEN_TERMS_VERSION=<version>` (both
scripts require them). That conversion needs `python3`; building, running
and testing the app do not.

The `kanjidic2` and `unihan` importers also store grade, frequency, stroke,
GB2312 and standard-list attributes for the character map (see
`docs/sources.md`); a database seeded earlier needs a re-seed to fill them. The
KANJIDIC2 `<jlpt>` field (the pre-2010 four-level scale) is not imported: a
re-seed drops it from entries an older import wrote, and JLPT levels come from
`jlpt-kanji` (whose generator uses the field only to place kanji Waller's
lists omit).

A slow test seeds this whole directory and checks lookups against the real
data; it is opt-in: `QINQIN_REAL_DATA_TESTS=1 go test ./cmd/qinqin -run RealPacks -v`
(from `server/`).

Data with an unclear or restrictive licence is never committed here: it goes
in the gitignored `plugins/data-local/`, which `qinqin seed` also imports
when it exists (see `docs/sources.md`, "Local-only data").

Seeding is idempotent: re-running replaces each pack's own rows and touches
nothing else. Dictionaries (including the character data) import before level
packs — the seed command orders them — because levels only link to entries
that already exist; unknown forms are skipped and reported.

CC-CEDICT import policy: malformed lines are skipped, logged (first ten) and
counted; a file where more than 5% of entry lines are malformed is rejected as
the wrong file. Pinyin that cannot be converted is kept as written and counted
(no bopomofo is derived for it). Homograph lines for one written form
(行 xíng / háng) merge into one entry with all their readings and senses.
Comment lines may be indented. Only a Han character is a `character` entry:
CC-CEDICT's single Latin letters and symbols (A, B, P, Q, T, w, □, ○ ...) import
as words, so a database seeded before this rule keeps them as characters until
they are removed (uninstall the dictionary, or delete the nine entries by hand);
a re-import writes the words next to them.
The pinyin plain form now also folds the syllabic nasals and ê (ń, ǹg, ế), so
the stored search keys of such readings change: re-seed to refresh them.

## Russian packs: one pair per pack, shared data language-only (#705)

Russian (planned; `docs/superpowers/plans/2026-12-20-russian-plan.md`, `docs/sources.md`, "Russian") is the first
language whose packs follow two rules from the start (owner, 2026-12-20):

- **One language pair per dictionary pack.** A meaning pack holds the meanings of exactly one pair, ru→en
  (`openrussian-en`, `enwiktionary-ru-en`) or ru→de (`openrussian-de`, `dewiktionary-ru-de`), and nothing else: no
  stress, forms or grammar tags, no second meaning language. A sentence pack carries the translations of one
  language (`ru-sentences-tatoeba-en`, `ru-sentences-tatoeba-de`), and a grammar pack explains in one language
  (`ru-grammar` in English, `ru-grammar-de` in German).
- **Shared data in language-only packs.** What every meaning language uses (the bare and stressed headword, part of
  speech, gender, animacy, aspect and partner, the inflection tables, the form index, frequency, levels) is in `ru-*`
  packs that carry no meanings: `ru-words`, `ru-words-wiktionary`, `ru-forms`, `ru-frequency`, `ru-levels`. No
  meaning pack repeats it; the meaning packs attach to these words by form and stressed reading, and the sentence
  packs file their sentences under them by the `ru-words` entry key.

Manifests: every Russian pack states `"language": "ru"`. A language-only pack has no `glossLanguage`, and neither has
an English one (English is the default); a German one states `"glossLanguage": "de"`. The licence keeps the source's:
CC BY-SA 4.0 for the OpenRussian, Wiktionary, OpenCorpora and FrequencyWords packs, Tatoeba's CC BY 2.0 FR for the
sentences, CC BY-SA 4.0 for what qinqin writes.

`remote-packs.tsv`: `go run ./tools/datapacks pack` writes the row from the manifest (never by hand), so a Russian
row has language `ru` and gloss `-` (language-only or English; the column has no separate "no meanings") or `de`
(German). The seed choice and `datapacks fetch --languages ru [--meanings de]` therefore bring the language-only and
English packs with Russian, and the German packs only when German meanings are chosen.

`node scripts/check-sources.mjs` checks this (rule l): each Russian pack is declared in `RUSSIAN_PACKS` with its kind,
meaning language and licence; a pack under `plugins/data` or a pin row that breaks its kind, or a `ru` pack that is
not declared, is a problem. A new Russian pack is added to `RUSSIAN_PACKS` and to `docs/sources.md`, "Russian", in
the same change.

Portuguese and Spanish follow the same rules. The Spanish packs (#207: `es-words`, `es-forms`, `es-frequency`,
`es-levels`, `enwiktionary-es-en`, `dewiktionary-es-de`, `es-sentences-tatoeba-en`, `es-sentences-tatoeba-de`) are
pinned from the `data-2026-12-23` release, rows with language `es` and gloss `-` or `de`; they are declared in
`SPANISH_PACKS` and in `docs/sources.md`, "Spanish (#207)". They replace the retired demo dictionary `es-demo`.

# Licensing

qinqin has three kinds of material, and each keeps its own licence.

Licences apply to the copies they accompany. A copy of qinqin published before this file and the licence texts
were added keeps the terms it was published with; nothing here relicenses it.

## The code: AGPL-3.0-or-later

The source code of qinqin (the Go server, the web app, the Android shell, the browser add-on, the speech sidecar, the
scripts and the build files) is under the [GNU Affero General Public License, version 3 or (at your option) any later
version](LICENSE) (SPDX `AGPL-3.0-or-later`), Copyright (c) 2026 qinqin contributors. That includes the web app's
interface strings (`apps/web/src/lib/i18n`, they are part of the code) and the test fixtures and contracts under
`docs/contracts/`. The same terms reach every part that ships on its own: the server binary and its Docker image, the
web app, the Android app and the browser add-on.

The AGPL is a copyleft licence: whoever passes on a copy, changed or not, must pass it on under the same licence with
its source, and whoever runs a changed copy as a service for others must offer those users the source of that copy
(section 13). A contribution is accepted under the same terms.

The code was under the MIT licence until 2026-12-24. A copy published before then keeps the MIT terms it was
published with; the AGPL applies to the code from that change on.

**Not everything inside the Go server is under the AGPL.** Two kinds of content are embedded in the server binary and are
CC BY-SA 4.0, see below: the Japanese lemmatizer rule table `server/internal/lemma/tables/` and the project's own colour
themes `server/internal/themes/builtin/qinqin` and `server/internal/themes/builtin/qinqin-extras`. The other themes in
`server/internal/themes/builtin/` (Catppuccin, Dracula, Everforest, Gruvbox, Kanagawa, Nord, Rosé Pine, Tokyo
Night) are third-party palettes under their own licences, each with a `LICENSE` file in its folder.
The speech front ends `server/internal/speech/frontend/` (except `sandhi.go`) are a port of misaki (hexgrad, Apache-2.0; its Chinese part adapted from PaddleSpeech, Apache-2.0, its Japanese part from cutlet, MIT, Paul O'Leary McCann) and stay under Apache-2.0, with `LICENSE-misaki`, cutlet's MIT text `LICENSE-cutlet` and `NOTICE` in the folder.

### Dependencies

What qinqin is built from must fit its code's licence; the rule keeps it to permissive licences (MIT, MIT-0, ISC, 0BSD, BSD-2-Clause,
BSD-3-Clause, Apache-2.0, BlueOak-1.0.0, CC0-1.0, Unlicense, Zlib, CC-BY-4.0, Unicode-3.0); MPL-2.0 and Python-2.0
only for development tools that are never shipped; and, by name, `hanzi-writer-data` (Arphic Public License), which
becomes its own data pack with its licence text (`docs/sources.md`, "Stroke-order data"). `scripts/check-licences.mjs`
checks every Go module and every npm package against this list in the `security` workflow (#327), and every Rust crate
of the speech sidecar in the `speech-engine` workflow; a new dependency with another licence, or none, fails there.

Tools that only check the code run beside it and are not dependencies: golangci-lint (GPL-3.0, `make lint-go`) is
fetched at a pinned version with `go run`, never vendored, linked, shipped or listed in `server/go.mod`. The npm lint
and format tools (Prettier, ESLint and their plugins) are development dependencies in the lockfiles, checked like the
rest (all MIT). Mozilla's web-ext (MPL-2.0, with addons-linter), which has the Firefox add-on signed when a release is
published (`.github/workflows/addon-sign.yml`, #754), is a development dependency of its own lockfile
(`scripts/addon-sign/`); it runs only in that job and nothing of it goes into the add-on. Its Windows-only `winreg`
is pinned to 1.2.5 there, whose licence is declared (BSD-2-Clause); 0.0.12 said only "BSD".

The speech sidecar (`speech-engine/`, the natural voice) is AGPL-3.0-or-later like the rest of the code; its crates are listed with their licences and licence
texts in `speech-engine/THIRD-PARTY.md`, generated from `Cargo.lock` by `scripts/speech-third-party.mjs` (the workflow
fails when it is stale). Most are MIT and/or Apache-2.0; jpreprocess and its dictionary code are BSD-3-Clause; `ort`
(the ONNX Runtime binding, built without `download-binaries`) is MIT OR Apache-2.0. Two licences the tree needs on
their own:

- **Unicode-3.0** (added to the list for the sidecar): 18 ICU4X crates (`icu_*`, `zerovec`, `zerotrie`, `yoke`,
  `tinystr`, `litemap` and their helpers) carry only the Unicode License v3. jpreprocess's segmenter (lindera) pulls
  them in through `url` → `idna` (Unicode normalisation of host names). The licence is permissive and asks only for its
  notice, which `THIRD-PARTY.md` carries.
- **ISC** (already on the list): `libloading`, which `ort` and the sidecar itself use to load the system's ONNX
  Runtime at run time. ISC is equivalent to MIT.

ONNX Runtime itself is not a crate: it is Alpine's `onnxruntime` package (MIT), loaded at run time.

The Docker image installs it for the speech engine (`--build-arg WITH_SPEECH=1`, the default; `WITH_SPEECH=0` leaves
the engine and these packages out), from Alpine 3.25, with its run-time libraries:

- `onnxruntime` 1.30.0: MIT (Microsoft Corporation);
- `abseil-cpp` 20260817.0 (its `abseil-cpp-*` libraries): Apache-2.0;
- `protobuf` 31.1 (`libprotobuf-lite`, and through Alpine's `protobuf` package `libprotobuf`, `libprotoc` and
  `protoc`): BSD-3-Clause; `libprotobuf` contains utf8_range (Yibo Cai and Google), MIT;
- `re2` 2025.11.05: BSD-3-Clause;
- libgcc, libstdc++ (GPL-2.0-or-later AND LGPL-2.1-or-later with the GCC Runtime Library Exception) and icu (ICU
  licence), which the image already has through Tesseract;
- `espeak-ng` 1.52.0 (the Piper voices' phonemes, loaded by the sidecar at run time): GPL-3.0-or-later, with
  `pcaudiolib` 1.3 (GPL-3.0-or-later) and `alsa-lib` 1.2.16.1 (LGPL-2.1-or-later). GPL-3.0-or-later goes with the
  code's AGPL-3.0-or-later (ADR 0012's revision of 2026-12-24).

Alpine's packages install no licence files, so the texts are committed in `speech-engine/licences/alpine/` (each
project's `LICENSE` at the packaged version, verbatim, pinned by SHA-256 in `scripts/speech-third-party.test.mjs`) and
the image carries them in `/usr/share/licenses/qinqin-speech/`, with the sidecar's `LICENSE`, `THIRD-PARTY.md` and the
notices `protoc --notices` prints (`alpine/protobuf-NOTICES.txt`).

The Docker image carries the licence texts of the Go modules compiled into the server: `/usr/share/licenses/qinqin-go/`
holds each module's `LICENSE`, `NOTICE` and `COPYING` files under its module path (for example
`/usr/share/licenses/qinqin-go/modernc.org/sqlite/LICENSE`) and the Go standard library's licence under `std/LICENSE`.
The image's build stage collects them with `go-licenses save` (the version the `security` workflow uses) and fails
when a module's licence cannot be found. The web app's npm packages are bundled into the SPA; their licence notices
are kept in the built files.

## Content the project writes: CC BY-SA 4.0

Content written by the qinqin project is under
[Creative Commons Attribution-ShareAlike 4.0 International (CC BY-SA 4.0)](https://creativecommons.org/licenses/by-sa/4.0/).
That covers the German course (`de-course`), the Spanish course (`es-course`), the Malay course (`ms-course`), the Lithuanian course (`lt-course`), the Korean course (`ko-course`), the Italian course (`it-course`), the French course (`fr-course`), the grammar packs (`zh-grammar`, `zh-grammar-de`, `zh-grammar-hr`, `zh-grammar-ja`, `zh-grammar-ko`, `zh-grammar-es`, `zh-grammar-ru`, `ja-grammar`, `ja-grammar-de`, `ja-grammar-hr`, `ja-grammar-zh`, `ja-grammar-ko`, `ja-grammar-es`, `ja-grammar-ru`, `de-grammar-hr`, `de-grammar-en`, `ru-grammar`, `ru-grammar-de`, `pt-grammar`, `pt-grammar-de`, `es-grammar`, `es-grammar-de`, `ko-grammar`, `ko-grammar-de`, `ko-grammar-hr`, `ko-grammar-ja`, `ko-grammar-zh`, `ko-grammar-es`, `ko-grammar-ms`, `ko-grammar-lt`, `ko-grammar-pt`, `ko-grammar-it`, `ko-grammar-fr`, `ko-grammar-ru`, `ms-grammar`, `lt-grammar`, `en-grammar-de`, `en-grammar-hr`, `ru-grammar-hr`, `lt-grammar-de`, `lt-grammar-hr`, `lt-grammar-es`, `lt-grammar-fr`, `lt-grammar-it`, `lt-grammar-pt`, `ms-grammar-de`, `ms-grammar-hr`, `de-grammar-ru`, `de-grammar-es`, `de-grammar-it`, `en-grammar-es`, `en-grammar-zh`, `en-grammar-ja`, `ru-grammar-zh`, `ru-grammar-lt`, `ru-grammar-es`, `ru-grammar-fr`, `ru-grammar-it`, `ru-grammar-pt`, `ms-grammar-zh`, `ms-grammar-es`, `ms-grammar-fr`, `ms-grammar-it`, `ms-grammar-pt`, `en-grammar-ko`, `de-grammar-fr`, `en-grammar-pt`, `de-grammar-pt`, `de-grammar-zh`, `en-grammar-ru`, `en-grammar-fr`, `en-grammar-it`, `de-grammar-ja`, `de-grammar-ko`, `it-grammar`, `it-grammar-de`, `fr-grammar`, `fr-grammar-de`, `es-grammar-hr`, `pt-grammar-hr`, `fr-grammar-hr`, `it-grammar-hr`, `es-grammar-fr`, `es-grammar-it`, `es-grammar-pt`, `fr-grammar-es`, `fr-grammar-it`, `fr-grammar-pt`, `it-grammar-es`, `it-grammar-fr`, `it-grammar-pt`, `pt-grammar-es`, `pt-grammar-fr`, `pt-grammar-it`, `es-grammar-ru`, `pt-grammar-ru`, `fr-grammar-ru`, `it-grammar-ru`, `es-grammar-zh`, `pt-grammar-zh`, `fr-grammar-zh`, `it-grammar-zh`, `es-grammar-ja`, `es-grammar-ko`, `pt-grammar-ja`, `pt-grammar-ko`, `fr-grammar-ja`, `fr-grammar-ko`, `it-grammar-ja`, `it-grammar-ko`), the Russian theme decks (`ru-decks`: the choice of words, their order and the deck titles and notes; the words are named by their OpenRussian entry keys, and their stress and meanings are shown from the CC BY-SA dictionary packs), the Portuguese theme decks (`pt-decks`: the same; the words are named by their `pt-words` entry keys, and their pronunciation and meanings are shown from the CC BY-SA Wiktionary packs), the Spanish theme decks (`es-decks`: the same; the words are named by their `es-words` entry keys, and their pronunciation and meanings are shown from the CC BY-SA Wiktionary packs), the Italian theme decks (`it-decks`: the same; the words are named by their `it-words` entry keys, and their pronunciation and meanings are shown from the CC BY-SA Wiktionary packs), the French theme decks (`fr-decks`: the same, with `fr-words` keys), the Korean theme decks (`ko-decks`: the same; the words are named by their `ko-words` entry keys, `krdict:<id>`, and their pronunciation and meanings are shown from the CC BY-SA 2.0 KR Basic Korean Dictionary packs), the Lithuanian theme decks (`lt-decks`: the same; the words are named by their `lt-words` or `lt-words-ai` entry keys, and their accents and meanings are shown from the dictionary packs), the Japanese theme decks (`ja-decks`: the same; the words are named by their JMdict entry keys, `j:<ent_seq>`, and their readings and meanings are shown from the CC BY-SA 4.0 JMdict pack), the Japanese lemmatizer rule table (`ja-lemma`)
and the qinqin colour themes (`qinqin`, `qinqin-extras`), in the packs under `plugins/data/` and in the copies
embedded in the server (`server/internal/lemma/tables/ja.json`, `server/internal/themes/builtin/qinqin*`). Each pack carries the full legal code in its `LICENSE` file; the lemma table
has a `NOTICE` next to it.

The project's **documentation** (the wiki sources in `docs/wiki/`, the records in `docs/architecture/`, the plans and
specs under `docs/superpowers/`, and this repository's README) is under CC BY-SA 4.0 too, with the credit line below.

This content was under CC BY 4.0 until 2026-12-24. A copy published before then keeps the CC BY 4.0 terms it was
published with; the change applies from then on.

If you reuse this content, credit it as:

> qinqin contributors, CC BY-SA 4.0 — https://github.com/Elaktrato/qinqin

and say if you changed it. The same credit line is used on the Sources page.

### The script charts and the Starter word lists: CC BY-SA 4.0

The data of the writing-system trainer (kana, Hangul and Cyrillic charts, their example words and keyboard key hints:
`apps/web/src/lib/features/scripts/data/`) and the Starter word lists (`server/internal/starter/sets/starter-zh.json`,
`starter-ja.json`, `starter-ru.json`, `starter-pt.json`, `starter-ms.json`, `starter-es.json`, `starter-ko.json`, `starter-lt.json`, `starter-de.json`, `starter-en.json`, `starter-it.json` and `starter-fr.json`, #214, #724, #748, #210, #207, #209, #206) are written by the project and are under CC BY-SA 4.0 like the rest of its written content.
Issue #204 asked for CC0 for the charts and an earlier version of this file made them an exception; the owner decided on
2026-11-26 that there is **no exception**: credit "qinqin contributors, CC BY-SA 4.0". The files carry
`"license": "CC-BY-SA-4.0"`; a `NOTICE` next to each (the copies in the web build and in the server binary) names the
licence and points at the legal code in `plugins/data/ja-lemma/LICENSE`, as the lemma table does.
The Starter lists copy no third-party text; the dictionary entries and pictures they point at keep their own
licences. They were reviewed by agents acting as native-speaker teachers (#275, #724, #748, #210, #207, #209, #206 and the German, English, Italian and French sets, `server/internal/starter/sets/REVIEW.md`),
not yet by a person. `scripts/check-sources.mjs` (rule i) checks the licence field, the credit and the notices.

### The counters table and the measure-word corrections: CC BY-SA 4.0

The Japanese counters table of the counter drills (`server/internal/counters/table/counters-ja.json`, #179: counters,
what they count, the readings of number + counter, example nouns) and the corrections to the Chinese measure words
(`measures-zh.json`: nouns left out, lists reordered or extended, question glosses) are written by the project and are
under CC BY-SA 4.0, with a `NOTICE` beside them and the credit in each file (rule i). They copy no third-party list. The
Chinese measure words themselves are read at run time from the installed CC-CEDICT's `CL:` notes and keep CC-CEDICT's
licence (CC BY-SA 4.0); nothing derived from CC-CEDICT is bundled. Reviewed by agents acting as teachers, not yet by a
person (`server/internal/counters/table/REVIEW.md`).

### The look-alike character sets: CC BY-SA 4.0

The sets of the look-alike drill (`apps/web/src/lib/features/practice/lookAlikes/data/look-alikes-zh.json` and
`look-alikes-ja.json`, #228: the sets, the readings, meanings, example words and notes of their characters, and the
strokes the answer highlights) are written by the project and are under CC BY-SA 4.0, with a `NOTICE` beside them and the
credit in each file (rule i). They copy no third-party list and are not derived from KanjiVG (whose component index is
CC BY-SA 3.0 and stays its own pack), Unihan or a dictionary. The stroke data the answer draws them with is served from
the installed strokes packs and keeps its own licence. Reviewed by agents acting as teachers, not yet by a person
(`REVIEW.md` beside them).

### The Russian grammar drills' data: CC BY-SA 4.0

The data of the Russian grammar drills (`apps/web/src/lib/features/practice/grammarData/ru.json`, #722: the aspect
pairs, the sentence frames of the case drill, the other form of the preposition before the gap and the words the drills
leave out) is chosen and written by the project and is under CC BY-SA 4.0, with a `NOTICE` beside it and the credit in the
file (rule i). It copies no meaning, stress, gender or table of OpenRussian or any other dictionary: the drills read
those at run time from the installed packs, which keep their own licence (CC BY-SA 4.0). Reviewed by agents acting as
native Russian teachers, not yet by a person (`REVIEW.md` beside it).

### The Portuguese grammar drills' data: CC BY-SA 4.0

The data of the European Portuguese grammar drills (`apps/web/src/lib/features/practice/grammarData/pt.json`, #746: the
articles, the tenses and person cues of the verb drill and the words the drills leave out) is chosen and written by the
project and is under CC BY-SA 4.0, with the `NOTICE` beside it and the credit in the file (rule i). It copies no meaning,
gender, plural or table of Wiktionary or any other dictionary: the drills read those at run time from the installed
packs, which keep their own licence (CC BY-SA 4.0). Reviewed by agents acting as native European Portuguese teachers,
not yet by a person (`REVIEW-pt.md` beside it).

### The Spanish grammar drills' data: CC BY-SA 4.0

The data of the Spanish grammar drills (`apps/web/src/lib/features/practice/grammarData/es.json`, #207: the articles,
the tenses and person cues of the verb drill and the words the drills leave out) is chosen and written by the project
and is under CC BY-SA 4.0, with the `NOTICE` beside it and the credit in the file (rule i). It copies no meaning, gender,
plural or table of Wiktionary or any other dictionary: the drills read those at run time from the installed packs,
which keep their own licence (CC BY-SA 4.0). Not yet reviewed by a person (`REVIEW-es.md` beside it).


### The French grammar drills' data: CC BY-SA 4.0

The data of the French grammar drills (`apps/web/src/lib/features/practice/grammarData/fr.json`, with the articles, the
aspirated-h list and the plural rules in `frenchArticles.ts` and `plurals/frenchPlurals.ts`: the tenses and person cues
of the verb drill and the words the drills leave out) is chosen and written by the project and is under CC BY-SA 4.0,
with the `NOTICE` beside it (rule i). It copies no meaning, gender, plural or table of Wiktionary or any other
dictionary: the drills read those at run time from the installed packs, which keep their own licence (CC BY-SA 4.0).
Not yet reviewed by a person (`REVIEW-fr.md` beside it).

### The Italian grammar drills' data: CC BY-SA 4.0

The data of the Italian grammar drills (`apps/web/src/lib/features/practice/grammarData/it.json`: the tenses and person cues of the verb
drill and the words the drills leave out; and the article rules in `italianArticles.ts`) is chosen and
written by the project and is under CC BY-SA 4.0, with the `NOTICE` beside it (rule i). It copies no meaning, gender,
plural or table of Wiktionary or any other dictionary: the drills read those at run time from the installed packs,
which keep their own licence (CC BY-SA 4.0). Reviewed by agents acting as native teachers of Italian, not yet by a
person (`REVIEW-it.md` beside it).

### The Korean drills' data: CC BY-SA 4.0

The data of the Korean drills (`apps/web/src/lib/features/practice/grammarData/ko.json`, #209: the particle frames and
their nouns, the verbs and adjectives with their class and polite forms, and the counters with the numbers asked) is
chosen and written by the project and is under CC BY-SA 4.0, with the `NOTICE` beside it and the credit in the file (rule
i). It copies no dictionary or textbook. Reviewed by agents acting as native-speaker teachers, not yet by a person
(`REVIEW-ko.md` beside it).

### The German drills' data: CC BY-SA 4.0

The data of the German drills (`apps/web/src/lib/features/practice/grammarData/de.json`: the case frames, the adjective
phrases, the separable and inseparable verbs with the parts of their sentences, and the word-order sentences with
their English and Croatian translations) is chosen and written by the project and is under CC BY-SA 4.0, with the
`NOTICE` beside it and the credit in the file (rule i). It copies no dictionary or textbook. Reviewed by agents acting
as native German teachers, not yet by a person (`REVIEW-de.md` beside it).

### The sound-pair drill's data: CC BY-SA 4.0

The data of the sound-pair drill (`apps/web/src/lib/features/practice/soundPairs/*.json`: per language the contrasts
a learner has to hear and sets of two or three real words that differ only in that sound) is chosen and written by the
project and is under CC BY-SA 4.0, with the `NOTICE` beside it and the credit in each file (rule i). It copies no
dictionary or textbook. Reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md` beside
it).

### The similar-words data: CC BY-SA 4.0

The data of the similar-words drill (`apps/web/src/lib/features/practice/similarWords/*.json`: per language groups of
words with a similar meaning, their glosses, a note on when to use which and example sentences) is chosen and written
by the project and is under CC BY-SA 4.0, with the `NOTICE` beside it and the credit in each file (rule i). It copies
no dictionary or textbook. Reviewed by agents acting as native-speaker teachers, not yet by a person (`REVIEW.md`
beside it).

### The topic labels: CC BY-SA 4.0

The topic labels of words (`server/internal/topics/labels/zh.json`, `ja.json` (#220), `ru.json` (#723), `de.json`, `pt.json` (#747), `es.json` (#207), `ms.json` (#210), `ko.json` (#209) and `lt.json` (#206)) are written for the project
(the topics were suggested by an agent and reviewed by agents acting as native-language teachers, or taken from the
group of the word's OpenMoji picture through the project's own group → topic table) and are shared under
**CC BY-SA 4.0**, like the rest of the project's content (orchestrator ruling, 2026-11-28, under the owner's "licensing
first" rule, before the project's own content moved from CC BY 4.0 to CC BY-SA 4.0): they are adapted in part from OpenMoji's emoji groups and are keyed to CC-CEDICT, JMdict, OpenRussian, German
Wiktionary and English Wiktionary words, all CC BY-SA 4.0 (the Portuguese words were chosen with FrequencyWords' list,
CC BY-SA 4.0). Each file's `attribution` credits qinqin contributors, CC-CEDICT, JMdict, OpenRussian, German Wiktionary
or English Wiktionary (with FrequencyWords), and OpenMoji; the group table `scripts/topics/openmoji-groups.tsv`, the group → topic table and the review batches in
`scripts/topics/` are under the same licence (`scripts/topics/NOTICE.md`). The topic
list itself (`docs/contracts/topics/topics.json`, ids and scopes) is the project's and stays CC BY-SA 4.0.

The **Korean** topic labels (`ko.json`, #209) are the exception: they are made from the Basic Korean Dictionary's own
semantic categories (through the project's tables `scripts/topics/ko-categories.tsv` and `ko-krdict-topics.tsv`) and
keyed to its entries, so they are an adaptation of krdict, and, as for the Korean packs ("Korean data" below, where
whether 2.0 KR reaches 4.0 is left open), they stay under **CC BY-SA 2.0 KR**: the file's `license` is
`CC-BY-SA-2.0-KR`, its `attribution` credits NIKL's Basic Korean Dictionary, and the Korean batches
(`scripts/topics/ko/`) and the two tables are under the same licence (`scripts/topics/NOTICE.md`), as are the
Korean picture-review batches, which keep `krdict-en`'s senses (`scripts/images/review/ko-expand-NN.json`,
`scripts/images/review/NOTICE.md`). Like the other
labels files (CC BY-SA 4.0) it is embedded in the server, whereas the BY-SA packs are only served by it; the owner
confirmed on 2026-12-23 that the CC BY-SA 2.0 KR labels file is embedded the same way. They are suggested
labels, checked in samples by agents acting as Korean teachers, **not yet by a person** (`scripts/topics/ko/REVIEW.md`). Credited apart on the Sources page
("qinqin Korean topic labels").

## Third-party data keeps its own licence

The AGPL licence of the code does **not** cover the bundled data. Dictionaries, frequency lists, stroke data,
fonts, audio and the other third-party sources (CC-CEDICT, JMdict, KANJIDIC2, KanjiVG, Unihan, Jiten,
Kanji alive, OpenMoji, OpenJLPT and more) stay under their own licences, which differ from pack to pack (several are
CC BY-SA, which asks for share-alike). They are listed, with links and pinned versions, in
[`docs/sources.md`](docs/sources.md) and on the app's Sources page, and each pack carries its licence text
and an `ATTRIBUTION.md` in `plugins/data/<pack>/`.

CC BY-SA 3.0 and 4.0 are both accepted for bundled data (owner, 2026-12-20); a 3.0 source needs no separate
decision. CC BY-SA 2.0 KR is accepted for the Korean packs built from the Basic Korean Dictionary (owner, 2026-12-22;
"Korean data" below). A pack keeps its source's version and says which in `LICENSE`, `ATTRIBUTION.md` and its manifest notice.

The large packs built from upstream data (CC-CEDICT, Unihan, JMdict and its German and Spanish adaptations,
KANJIDIC2, HanDeDict, the Jiten frequency list, the Tatoeba and OpenJLPT sentences, OpenJLPT's short meanings, the
pitch accents, the KanjiVG components and the historical character forms, #421) are not in git: each is a zip on a
`data-*` release of qinqin, pinned by size and SHA-256 in `plugins/data/remote-packs.tsv`, and carries its
`manifest.json`, `LICENSE` and `ATTRIBUTION.md` inside the zip, as the packs in git do. `make data` and the image build download them; their licences are the ones
below and in `docs/sources.md`, unchanged by where they are stored.

### The bundled font packs: SIL OFL 1.1

The reading fonts in `plugins/data` (Atkinson Hyperlegible and OpenDyslexic for Latin text, #234; PT Sans, PT Serif
and Marck Script for Cyrillic text, #713) are under the SIL Open Font License 1.1, whose text each pack carries as
`LICENSE` (the upstream `OFL.txt` byte for byte). They are not modified versions: the Latin packs hold their authors'
WOFF2 files byte for byte, the Cyrillic packs their authors' TTF files compressed to WOFF2 with nothing else changed
(OFL-FAQ 2.2), so they keep their names, Reserved Font Names included. The copyright notices and pinned commits are in
`docs/sources.md` ("Reading fonts (Latin)", "Cyrillic fonts").

The IPA font pack `noto-sans-ipa` (#739) is the one modified version among them: Noto Sans (SIL OFL 1.1, "Copyright
2022 The Noto Project Authors", no Reserved Font Name) subset to the code points of IPA transcriptions, its width axis
fixed, and renamed `qinqin IPA`, as the OFL asks of a modified version; the pack carries the upstream `OFL.txt` byte
for byte as `LICENSE` and says what was changed in `ATTRIBUTION.md` and its notice (`docs/sources.md`, "IPA font").

### The JLPT level packs (`jlpt-kanji`, `jlpt-words`): CC BY-SA 4.0, crediting Waller and OpenJLPT

Both JLPT level packs take their levels from Jonathan Waller's JLPT Resources (tanos.co.uk; the site has been
offline since December 2026, so the link is the Wayback snapshot of 2025-11-14,
https://web.archive.org/web/20251114165345/https://www.tanos.co.uk/jlpt/sharing/), which the site licenses under
Creative Commons "BY" ("use anything here however you like (commercial or non-commercial), but credit my site. (A
link would be nice.)", Wayback snapshot of 2025-11-14, quoted in `docs/sources.md`), as read from OpenJLPT (https://github.com/evanclan/OpenJLPT, CC BY-SA 4.0, pinned
commit 0d1d341; the clone stays outside the repository). Each pack credits "Jonathan Waller's JLPT Resources
(tanos.co.uk), CC BY" with the link and "OpenJLPT (CC BY-SA 4.0)" with its link in its manifest, notice and
`ATTRIBUTION.md`, and is shared under **CC BY-SA 4.0** (ShareAlike from OpenJLPT), with those credits beside the project's own.
Neither carries kanjiapi.dev's list or its MIT notice any more.

- `plugins/data/jlpt-kanji` (`scripts/prepare-level-packs.mjs`): Waller's kanji levels, the jōyō kanji he omits at
  the level of his easiest word using them, and the rest placed from KANJIDIC2 (CC BY-SA 4.0, EDRDG;
  `LICENSE-KANJIDIC2`).
- `plugins/data/jlpt-words` (`scripts/prepare-jlpt-words.mjs`): Waller's word levels, then for the other words an
  estimate computed from four bundled packs: the Jiten frequency ranks (CC BY-SA 4.0), JMdict (CC BY-SA 4.0, EDRDG),
  the JLPT kanji levels (`jlpt-kanji`) and the jōyō kanji (`joyo-grades`, KANJIDIC2), and from five short lists the
  project writes, `scripts/jlpt-words/core.tsv`, `grammar.tsv`, `floor.tsv`, `junk.tsv` and `anchors.tsv` (CC BY-SA 4.0,
  credit "qinqin contributors, CC BY-SA 4.0"; `scripts/jlpt-words/NOTICE`).

They are levels packs served on their own, so no CC BY pack embeds them (a course pack refers to them by pack id).
See `docs/sources.md`, "Jonathan Waller's JLPT lists" and the two packs.

### The Kanji Kentei levels (`kanken-kanji`): CC BY-SA 4.0, crediting the `kanji` crate

`plugins/data/kanken-kanji` (`scripts/prepare-kanken-levels.mjs`) takes its levels from the Rust crate kanji 2.0.0
(https://crates.io/crates/kanji/2.0.0, © Colin Woodbury, MIT; the crate ships only the SPDX tag, so `LICENSE-kanji-crate`
is the standard MIT text with the author from its `Cargo.toml`) and orders each
level by KANJIDIC2 frequency (CC BY-SA 4.0, EDRDG; `LICENSE`), so the pack is shared under **CC BY-SA 4.0**. The
level lists alone stay available under MIT from the crate. The crate names no source for its 準1級 and 1級 lists,
which the Foundation publishes only in its paid 漢検要覧; bundling them is the project owner's decision. The Japan Kanji Aptitude Testing Foundation does not
endorse the list; see `docs/sources.md`.

### OpenJLPT's grammar points (`ja-grammar-openjlpt`): CC BY-SA 4.0

`plugins/data/ja-grammar-openjlpt` holds the 526 grammar points of [OpenJLPT](https://github.com/evanclan/OpenJLPT)
(the OpenJLPT contributors' original writing, CC BY-SA 4.0), converted by `scripts/build-openjlpt-grammar.mjs`. It is an
adaptation and stays under **CC BY-SA 4.0**, with OpenJLPT's licence text and credit. It is a pack of its own on
purpose: OpenJLPT text is never merged into `ja-grammar`, so each keeps its own credit. The pack only points at `ja-grammar` lessons by id (`sameAs`, from `scripts/openjlpt-grammar/overlaps.tsv`,
CC BY-SA 4.0, `scripts/openjlpt-grammar/NOTICE`); the Grammar page shows the two packs side by side, each with its own
credit, as it shows any two packs. Like the other BY-SA packs it is served by the running server, never compiled into
the binary or the web build. See `docs/sources.md`, "Japanese grammar points (OpenJLPT)".

Its points also carry OpenJLPT's topic tags (#373, ids only, CC BY-SA 4.0 like the pack). They stay in this pack: the
server gives a `ja-grammar` lesson the tags of the points it shares only in its answers, at runtime, so `ja-grammar`
never contains them and stays CC BY-SA 4.0. The labels the app shows for the tags are the project's own words (CC BY-SA 4.0).

### OpenJLPT's word sentences and short meanings (`ja-sentences-openjlpt`, `ja-glosses-openjlpt`): CC BY-SA 4.0

Both are built from OpenJLPT's vocabulary files (the pin `jlpt-words` uses) by `scripts/build-openjlpt-words.mjs` and
are shared under **CC BY-SA 4.0** (ShareAlike from OpenJLPT, its legal code as `LICENSE`):

- `plugins/data/ja-sentences-openjlpt`: the sentences and their translations are **Tatoeba's, CC BY 2.0 FR**, each
  credited with its Tatoeba id and page ("Tatoeba #<id>"; `LICENSE-TATOEBA`); OpenJLPT's choice of sentences and its
  furigana readings are CC BY-SA 4.0. CC BY material may be part of a CC BY-SA 4.0 work; the sentences themselves keep
  CC BY 2.0 FR.
- `plugins/data/ja-glosses-openjlpt`: **Jonathan Waller's English glosses (CC BY, credit tanos.co.uk)**, as OpenJLPT
  gives them (some repaired from JMdict, EDRDG, CC BY-SA 4.0). It is a dictionary of its own; it adds senses to JMdict's
  words at import time, in the database, never in another pack's files.

See `docs/sources.md`, "OpenJLPT word sentences and short meanings".

### Dictionaries with German or Spanish meanings (`jmdict-de`, `jmdict-es`, `handedict`)

The gloss packs give a dictionary's meanings in a language other than English (`server/tools/glosspacks`, built by the
`gloss-packs` workflow, remote packs):

- `jmdict-de` and `jmdict-es` are adaptations of the EDRDG's multilingual JMdict that keep only the German or Spanish
  meanings. They stay under JMdict's **CC BY-SA 4.0** (EDRDG), with its legal code as `LICENSE` and an
  `ATTRIBUTION.md` that says what was left out.
- `handedict` is HanDeDict, a Chinese–German dictionary in the CC-CEDICT format (https://handedict.zydeo.net/), under
  **CC BY-SA 3.0**, as the header of the pinned export states. The tool reads the licence from that header at every
  build and refuses anything but a Creative Commons BY-SA licence; it only normalises white space and leaves out
  lines the importer would reject. The pack stays under CC BY-SA 3.0, with `LICENSE` naming and linking the licence
  and `ATTRIBUTION.md` crediting HanDeDict. The owner accepted it for HanDeDict on 2026-12-18,
  before CC BY-SA 3.0 was accepted in general (2026-12-20, above).

Like every BY-SA pack they are served by the running server and never compiled into the binary, the web build or the
APK. See `docs/sources.md`, "Dictionaries in other meaning languages (gloss packs)".

### Russian data (planned, #705): CC BY-SA 4.0, Tatoeba's CC BY 2.0 FR, and CC BY-SA 4.0 for what qinqin writes

Nothing Russian is bundled yet; the packs are planned in `docs/superpowers/plans/2026-12-20-russian-plan.md` and
recorded, with every source, in `docs/sources.md`, "Russian". Their licences, as read on 2026-12-20 where the source is
reachable and to be read again at every pin:

| Packs | Licence | From |
|---|---|---|
| `ru-words`, `openrussian-en`, `openrussian-de` | CC BY-SA 4.0 | OpenRussian's dictionary data (`LICENSE` of `github.com/Badestrand/russian-dictionary`) |
| `ru-forms` | CC BY-SA 4.0 | OpenRussian, and OpenCorpora's dictionary as `pymorphy3-dicts-ru` compiled it (CC BY-SA 3.0, adapted under 4.0 as its section 4(b) allows; credited with its own licence) |
| `ru-words-wiktionary`, `enwiktionary-ru-en`, `dewiktionary-ru-de` | CC BY-SA 4.0 | English and German Wiktionary, via kaikki.org |
| `ru-frequency`, `ru-levels` | CC BY-SA 4.0 | FrequencyWords' content (OpenSubtitles 2018); OpenRussian's levels (not official ТРКИ levels), with the placements of a teacher review (agents, not yet a person) |
| OpenRussian levels (not official ТРКИ levels): `words-levels.csv`, a release asset of `data-2026-12-21` (pinned in `server/tools/russianpacks/levels-pin.json`; licence and README in `server/tools/russianpacks/openrussian-levels/`) | CC BY-SA 4.0 | OpenRussian's database (`openrussian_public`, table `words`: id, forms, rank, level), exported 2026-12-21; openrussian.org states CC BY-SA, the version is from `github.com/Badestrand/russian-dictionary` (its `README.md` and the folder's `README.md`); the input of `ru-levels` |
| `ru-sentences-tatoeba-en`, `ru-sentences-tatoeba-de` | CC BY 2.0 FR (some sentences CC0 1.0); the filing CC BY-SA 4.0 | Tatoeba |
| `ru-grammar`, `ru-grammar-de`, `ru-course`, `ru-decks` | CC BY-SA 4.0, "qinqin contributors, CC BY-SA 4.0" | written for qinqin (reviewed by agents acting as native-speaker teachers, not yet by a person; `ru-decks` is a choice of `ru-words` entries by key, its false friends also reviewed by agents acting as native German and English speakers) |
| `commons-audio-ru` | per file | Lingua Libre on Wikimedia Commons; local-only, never in git or a release |

Every dictionary pack holds one language pair (ru→en or ru→de); the shared data (stress, grammar tags, tables, forms,
frequency, levels) is in language-only packs with no meanings (`plugins/data/README.md`, "Russian packs"). The BY-SA
packs, like every other, are served by the running server and never compiled into the binary, the web build or the
APK.

The first three are built (#710) by `server/tools/russianpacks` in the `russian-packs` workflow from the export pinned
at commit 50e210c (every file's SHA-256 checked); each ships the CC BY-SA 4.0 legal code as `LICENSE` and an
`ATTRIBUTION.md` crediting OpenRussian.org and naming the commit. They are remote packs once their zips are pinned.

The two sentence packs (#720) are built by `server/tools/tatoeba russian` in the same workflow from Tatoeba's files of
the day, and only when Tatoeba's downloads page, read then, states CC BY 2.0 FR. They keep Tatoeba's licence: each
sentence carries its owner and Tatoeba id, `credits.tsv` lists every sentence with its licence (CC0 1.0 where Tatoeba
says so), `LICENSE` gives the CC BY 2.0 FR URI (as its section 4a allows) and the CC0 1.0 legal code, and the filing
under words is credited to `ru-forms` (CC BY-SA 4.0). One pack per translation language (`ru-sentences-tatoeba-de` states
`"glossLanguage": "de"`).

### Portuguese data (#732): CC BY-SA 4.0, Tatoeba's CC BY 2.0 FR, and CC BY-SA 4.0 for what qinqin writes

European Portuguese packs are planned in `docs/superpowers/plans/2026-12-20-portuguese-plan.md` and recorded, with every
source, in `docs/sources.md`, "Portuguese (European)". Their licences, as read on 2026-12-20 where the source is
reachable and to be read again at every pin:

| Packs | Licence | From |
|---|---|---|
| `pt-words`, `enwiktionary-pt-en`, `dewiktionary-pt-de`, `pt-forms` | CC BY-SA 4.0 | English and German Wiktionary, via kaikki.org |
| `pt-frequency`, `pt-levels` | CC BY-SA 4.0 | FrequencyWords' content (OpenSubtitles 2018; README: "CC-by-sa-4.0 for content", read 2026-12-20), grouped by `pt-words`; the levels are a project estimate from the frequency list |
| `pt-sentences-tatoeba-en`, `pt-sentences-tatoeba-de` | CC BY 2.0 FR (some sentences CC0 1.0); the filing CC BY-SA 4.0 | Tatoeba |
| `pt-lemma`, `pt-grammar`, `pt-grammar-de`, `pt-grammar-hr`, `pt-grammar-es`, `pt-grammar-fr`, `pt-grammar-it`, `pt-grammar-ru`, `pt-grammar-zh`, `pt-grammar-ja`, `pt-grammar-ko`, `pt-course`, `pt-decks` | CC BY-SA 4.0, "qinqin contributors, CC BY-SA 4.0" | written for qinqin (reviewed by agents acting as native-speaker teachers, not yet by a person) |
| `commons-audio-pt` | per file | Lingua Libre on Wikimedia Commons; local-only, never in git or a release |

Every dictionary pack holds one language pair (pt→en or pt→de); the shared data (headword, gender, IPA, tables, variety
labels, forms, frequency, levels) is in language-only packs with no meanings. The first three are built (#736) by
`server/tools/portuguesepacks` in the `portuguese-packs` workflow from kaikki.org's extracts (each file's URL, size and
SHA-256 in the packs' `ATTRIBUTION.md`); each ships the CC BY-SA 4.0 legal code as `LICENSE` and credits the
Wiktionaries' contributors and kaikki.org. Like every BY-SA pack they are served by the running server and never
compiled into the binary, the web build or the APK. They are remote packs once their zips are pinned. `pt-frequency` (#737)
and `pt-levels` (#743, estimated levels from `pt-frequency` and the teachers' placements) are built by
`server/tools/ptfrequency` and become remote packs once the maintainer pins them.

The two sentence packs (#744) are built by `server/tools/tatoeba portuguese` in the same workflow, as the Russian ones:
from Tatoeba's files of the day, only when Tatoeba's downloads page, read then, states CC BY 2.0 FR, with each sentence's
owner, Tatoeba id and licence (`credits.tsv`), the CC BY 2.0 FR URI and the CC0 1.0 legal code in `LICENSE`, and the
filing under words credited to `pt-forms` (CC BY-SA 4.0). A variety filter keeps European and neutral Portuguese only;
it chooses sentences and never edits them.

### Spanish data (#207): CC BY-SA 4.0, Tatoeba's CC BY 2.0 FR, and CC BY-SA 4.0 for what qinqin writes

The packs for the Spanish of Spain are recorded, with every source, in `docs/sources.md`, "Spanish (#207)", and follow
the Portuguese rules above: one language pair per dictionary pack (es→en or es→de), the shared data in language-only
packs with no meanings.

| Packs | Licence | From |
|---|---|---|
| `es-words`, `enwiktionary-es-en`, `dewiktionary-es-de`, `es-forms` | CC BY-SA 4.0 | English and German Wiktionary, via kaikki.org |
| `es-frequency`, `es-levels` | CC BY-SA 4.0 | FrequencyWords' content (OpenSubtitles 2018), grouped by `es-words`; the levels are a project estimate from the frequency list and the teachers' placements |
| `es-sentences-tatoeba-en`, `es-sentences-tatoeba-de` | CC BY 2.0 FR (some sentences CC0 1.0); the filing CC BY-SA 4.0 | Tatoeba |
| `es-grammar`, `es-grammar-de`, `es-grammar-hr`, `es-grammar-fr`, `es-grammar-it`, `es-grammar-pt`, `es-grammar-ru`, `es-grammar-zh`, `es-grammar-ja`, `es-grammar-ko`, `es-course`, `es-decks` | CC BY-SA 4.0, "qinqin contributors, CC BY-SA 4.0" | written for qinqin (reviewed by agents acting as native-speaker teachers, not yet by a person) |

The eight upstream packs are built by the `spanish-packs` workflow (`server/tools/spanishpacks`, `server/tools/ptfrequency
--language es`, `server/tools/tatoeba spanish`), each with its licence as `LICENSE` and its credits and inputs (URL, size,
SHA-256) in `ATTRIBUTION.md`, and are remote packs pinned from the `data-2026-12-23` release. Like every BY-SA pack they
are served by the running server and never compiled into the binary, the web build or the APK. They replace the
hand-written CC0 demo dictionary `es-demo`, which is retired.

### French data: CC BY-SA 4.0

The packs for the French of France are recorded, with every source, in `docs/sources.md`, "French", and follow the
Spanish rules above: one language pair per dictionary pack (fr→en or fr→de), the shared data in language-only packs
with no meanings.

| Packs | Licence | From |
|---|---|---|
| `fr-words`, `enwiktionary-fr-en`, `dewiktionary-fr-de`, `fr-forms` | CC BY-SA 4.0 | English and German Wiktionary, via kaikki.org |

The four packs are built by the `romance-packs` workflow (`server/tools/romancepacks --language fr`), each with its
licence as `LICENSE` and its credits and inputs (URL, size, SHA-256) in `ATTRIBUTION.md`, and are remote packs pinned
from the `data-2026-12-25` release. Like every BY-SA pack they are served by the running server and never compiled into
the binary, the web build or the APK.

### Malay data (#210): CC BY-SA 4.0, Tatoeba's CC BY 2.0 FR, and CC BY-SA 4.0 for what qinqin writes

The Malay packs teach the Malay of Malaysia and are recorded, with every source, in `docs/sources.md`, "Malay". The
dictionary, form, frequency and level packs are built by `server/tools/malaypacks` in the `malay-packs` workflow and
ship as remote packs; what qinqin writes is committed. Licences as read on 2026-12-23, to be read again at every pin:

| Packs | Licence | From |
|---|---|---|
| `enwiktionary-ms-en`, `ms-forms` | CC BY-SA 4.0 | English Wiktionary, via kaikki.org (the forms with qinqin's affix analysis) |
| `ms-en-ai` | CC BY-SA 4.0 | English meanings an AI model writes for qinqin, with Wiktionary's text as a hint, so under its licence |
| `ms-frequency`, `ms-levels` | CC BY-SA 4.0 | FrequencyWords' content (OpenSubtitles 2018); the levels are a project estimate from the frequency list |
| `ms-sentences-tatoeba-en` | CC BY 2.0 FR (some sentences CC0 1.0); the filing CC BY-SA 4.0 | Tatoeba |
| `ms-grammar`, `ms-course`, `ms-decks` | CC BY-SA 4.0, "qinqin contributors, CC BY-SA 4.0" | written for qinqin (reviewed by agents acting as native-speaker teachers, not yet by a person) |

Like every BY-SA pack they are served by the running server and never compiled into the binary, the web build or the
APK.

### Korean data (planned, #209): CC BY-SA 2.0 KR, accepted; CC BY-SA 4.0, Tatoeba's CC BY 2.0 FR, and CC BY-SA 4.0 for what qinqin writes

Nothing Korean is bundled yet; the packs are planned in `docs/superpowers/plans/2026-12-22-korean-plan.md` and
recorded, with every source, in `docs/sources.md`, "Korean". **CC BY-SA 2.0 KR is accepted** for the packs built from
the Basic Korean Dictionary (krdict) of the National Institute of Korean Language (owner, 2026-12-22, plan answer Q1): the
same share-alike, attribution-only family as the 3.0 and 4.0 licences accepted above. Section 4(b) of 2.0 KR allows
adaptations under the same licence or another jurisdiction's BY-SA 2.0; whether that reaches 4.0 is not clear from its
wording, so those packs stay **under CC BY-SA 2.0 KR itself**, ship its legal code as `LICENSE`, and are kept apart from
CC BY-SA 4.0 packs (one source per pack). krdict's audio, pictures and video are not open and never ship. The picture
packs' Korean rows (`scripts/images/*/manual.tsv`, the Starter words and the 2026-12-24 picture review) name a word by
its `krdict:<id>` entry number only and copy no krdict text (a Korean row's note names the picture, not the word), as
the Starter lists do; the review batches that show krdict's words and senses are CC BY-SA 2.0 KR
(`scripts/images/review/NOTICE.md`). Licences as
read on 2026-12-22, to be read again at every pin:

| Packs | Licence | From |
|---|---|---|
| `ko-words`, `krdict-en`, `krdict-es`, `ko-levels` | CC BY-SA 2.0 KR | the Basic Korean Dictionary (한국어기초사전, NIKL), its text since 2019-03-11 |
| `ko-de-ai` | CC BY-SA 2.0 KR | German meanings an AI model writes for qinqin from krdict's text, so under its licence |
| `ko-words-wiktionary`, `enwiktionary-ko-en` | CC BY-SA 4.0 | English Wiktionary, via kaikki.org |
| `ko-frequency` | CC BY-SA 4.0 | FrequencyWords' content (OpenSubtitles 2018) |
| `ko-hanja`, `ko-hanja-chars` | Unicode License v3 | Unihan (the pinned `unihan` pack) |
| `ko-sentences-tatoeba-en`, `ko-sentences-tatoeba-de` | CC BY 2.0 FR (some sentences CC0 1.0); the filing CC BY-SA 4.0 | Tatoeba |
| `ko-lemma`, `ko-grammar`, `ko-grammar-de`, `ko-grammar-hr`, `ko-grammar-ja`, `ko-grammar-zh`, `ko-grammar-es`, `ko-grammar-ms`, `ko-grammar-lt`, `ko-grammar-pt`, `ko-grammar-it`, `ko-grammar-fr`, `ko-grammar-ru`, `ko-course`, `ko-decks` | CC BY-SA 4.0, "qinqin contributors, CC BY-SA 4.0" | written for qinqin (reviewed by agents acting as native-speaker teachers, not yet by a person; `REVIEW.md` in each pack) |
| `commons-audio-ko` | per file | Lingua Libre on Wikimedia Commons; local-only, never in git or a release |

Like every BY-SA pack they are served by the running server and never compiled into the binary, the web build or the
APK. The Korean topic labels (`server/internal/topics/labels/ko.json`, CC BY-SA 2.0 KR) are not a pack and are
embedded in the server, as the owner confirmed on 2026-12-23 (see the topic labels above).
### Lithuanian data (#206): CC BY-SA 4.0, Tatoeba's CC BY 2.0 FR, and CC BY-SA 4.0 for what qinqin writes

Lithuanian packs are recorded, with every source, in `docs/sources.md`, "Lithuanian (#206)". Their licences, as read on
2026-12-23 and, for the pinned packs, to be read again at every pin:

| Packs | Licence | From |
|---|---|---|
| `lt-words`, `enwiktionary-lt-en`, `dewiktionary-lt-de`, `lt-forms` | CC BY-SA 4.0 | English and German Wiktionary, via kaikki.org |
| `lt-frequency` | CC BY-SA 4.0 | FrequencyWords' content (OpenSubtitles 2018; README: "CC-by-sa-4.0 for content", read 2026-12-23), grouped by `lt-words` |
| `lt-words-ai`, `lt-forms-ai`, `lt-en-ai`, `lt-de-ai` | CC BY-SA 4.0 | written for qinqin by an AI model (Claude), kept apart and labelled AI-written; `lt-de-ai`'s German for Wiktionary words is written from English Wiktionary's meanings |
| `lt-sentences-tatoeba-en`, `lt-sentences-tatoeba-de` | CC BY 2.0 FR (some sentences CC0 1.0); the filing CC BY-SA 4.0 | Tatoeba |
| `lt-grammar`, `lt-decks`, `lt-course` (committed) | CC BY-SA 4.0, "qinqin contributors, CC BY-SA 4.0" | written for qinqin (reviewed by agents acting as native-speaker teachers, not yet by a person) |

All but `lt-grammar`, `lt-decks` and `lt-course` are built by the `lithuanian-packs` workflow (`server/tools/lithuanianpacks`, `server/tools/tatoeba lithuanian`)
and, like every BY-SA pack, served by the running server and never compiled into the binary, the web build or the APK.
They become remote packs once their zips are pinned. The sentence packs are made as the Russian ones: only when
Tatoeba's downloads page, read that day, states CC BY 2.0 FR, with each sentence's owner, Tatoeba id and licence
(`credits.tsv`), the CC BY 2.0 FR URI and the CC0 1.0 legal code in `LICENSE`, and the filing under words credited to
`lt-forms`, `lt-words` and their AI-written companions (CC BY-SA 4.0).

### Historical character forms (`glyph-forms`): per drawing, from Wikimedia Commons

The oracle bone, bronze, seal and clerical script drawings (#312) come from the Ancient Chinese characters project on
Wikimedia Commons. Every drawing keeps **its own licence**, read from its own Commons file page when the snapshot is
taken (`server/tools/glyphforms`): only public domain, CC0, CC BY 2.0–4.0 and CC BY-SA 2.0–4.0 are kept, NC, ND,
GFDL-only and unknown licences are left out. A drawing is never relicensed; each is shown with its author, its licence
and a link to its file page, and `forms.tsv` in the pack records the credit of every drawing. The drawings were
cleaned (editor metadata removed, a black drawing recoloured to the theme's text colour), which the pack's
`ATTRIBUTION.md` states. The pack is a remote pack served by the running server, never compiled into the binary or
the web build. See `docs/sources.md`, "Historical character forms".

### Pictures (OpenMoji and Mulberry Symbols)

The bundled word pictures are [OpenMoji](https://openmoji.org) 17.0.0 (CC BY-SA 4.0) and
[Mulberry Symbols](https://mulberrysymbols.org) 3.6.1 by Steve Lee (CC BY-SA 4.0). Each is its own data pack
(`images-openmoji`, `images-mulberry`) with its licence text, credit and notice, and the word mapping shipped with it
is distributed under the same licence. ShareAlike reaches the pictures and any adaptation of them, including the
recoloured copy the web app draws (the file itself is never modified); the pack says so. The position this
project takes is that a program which reads a separate data file and shows it, shipped next to it, does not adapt
the data (a collection, as with the dictionaries above), so the code keeps its own licence. To keep that true the pictures are
never compiled into the binary and never bundled in the web build: the server serves them from the installed packs.
This position is the project owner's to confirm; it is not legal advice. See `docs/sources.md`, "Pictures".

### Speech packs (Piper voices): CC0-1.0, CC BY 4.0

The Piper voices `piper-de-thorsten` (CC0-1.0), `piper-de-kerstin` (CC0-1.0 AND CC-BY-4.0), `piper-en-cori`
(CC-BY-4.0), `piper-es-davefx` (CC0-1.0), `piper-pt-tugao` (CC0-1.0 AND CC-BY-4.0), `piper-ru-denis` (CC0-1.0) and
`piper-ru-natasha` (CC-BY-4.0) are one pack per voice, fetched like the Kokoro packs below and never committed, in the image or in a
release. Each installed pack carries its licence texts (`LICENSE-CC0-1.0.txt`, `LICENSE-CC-BY-4.0.txt`), an
`ATTRIBUTION.md` naming the recordings and the base model, and the voice's own model card from the pinned revision.
CC BY 4.0 asks for credit, which the attribution, the Sources page and the pack's licence files give. See
`docs/sources.md`, "Speech packs (natural voice)".

### Speech packs (Kokoro): Apache-2.0

The natural voice's packs `kokoro-ja` and `kokoro-zh` hold hexgrad's Kokoro-82M models (v1.0 for Japanese, v1.1-zh for
Chinese, in onnx-community's ONNX conversions), their voices and tokenizers, under the **Apache License 2.0**; the
Japanese pack also holds jpreprocess's build of the naist-jdic dictionary (NAIST, BSD-3-Clause style), so its licence
reads "Apache-2.0 AND BSD-3-Clause". They are never committed, never in the Docker image and never compiled into the
binary: the server downloads the pinned upstream files (`server/internal/fetchpack/recipes.json`) only when an
administrator installs a pack, and each installed pack carries `LICENSE` (Apache-2.0), `ATTRIBUTION.md` (the model
cards' credits, quoted: the CC BY training audio Koniwa, CC BY 3.0, and SIWIS, CC BY 4.0; LongMaoData's Chinese data;
the synthetic training audio as a provenance note) and, for Japanese, `LICENSE-jpreprocess.txt` and
`NOTICE-naist-jdic.txt`. The texts are embedded in the server from `server/internal/fetchpack/licences/`. Speech the
server makes from them is cached on that server only, holds no text and no account, and is left out of backups. The
code that runs them is credited above (the speech front ends, the sidecar's crates, Alpine's ONNX Runtime). See
`docs/sources.md`, "Speech packs (natural voice)".

### Pitch accents (UniDic: BSD 3-clause; Wiktionary: CC BY-SA 4.0)

The Japanese pitch-accent pack (`unidic-pitch`, #182) is extracted from UniDic 2.1.2 (© The UniDic Consortium), which
is offered under the GPL, the LGPL or the BSD licence; the pack uses the BSD 3-clause licence and carries its text and
copyright notice. Like the other data it stays a data pack served by the running server. Kanjium's CC BY-SA 4.0 accent
list names no source for its accents and is not bundled (local-only). The second pitch pack (`wiktionary-pitch`)
holds the accents of the readings UniDic lacks, taken from English Wiktionary's pronunciation sections (Wiktionary
contributors, CC BY-SA 4.0); the pack is derived from them and stays under CC BY-SA 4.0, with its licence text and an
`ATTRIBUTION.md`. See `docs/sources.md`, "Pitch accent".

### Stroke-order data (KanjiVG): CC BY-SA 3.0, accepted

The Japanese stroke-order data (`kanjivg-strokes`, #62) and the component index (`kanjivg-components`) are derived from
[KanjiVG](https://kanjivg.tagaini.net) (© Ulrich Apel, CC BY-SA **3.0**). The owner accepted it for KanjiVG on
2026-11-26 (KanjiVG offers no other licence and the data has no substitute with a clear licence), before CC BY-SA 3.0
was accepted in general (2026-12-20, above).
Both packs are adaptations of KanjiVG and stay under CC BY-SA 3.0 (the stroke pack says it changed the drawings: the
centre lines were widened into outlines in the stroke-data format). Like every BY-SA pack (OpenMoji, Mulberry,
KanjiVG) each stays its own data pack, served by the running server: never compiled into the Go binary
(`go:embed`), never in the web build and never in the Android APK. See `docs/sources.md`, "Stroke-order data".
Two small test fixtures are KanjiVG data under the same CC BY-SA 3.0, each with a README: six SVG files in
`scripts/testdata/kanjivg/` and the stroke medians of 18 characters in `apps/web/src/lib/writing/fixtures/joins.json`
(an adaptation, made by `apps/web/scripts/make-join-fixtures.mjs`, #292). Tests read them; no app code imports them.

### The HSK lists

The official HSK word and character lists (`hsk-words`, `hsk-chars`) are from the syllabus published by CLEC and
distributed by Chinese Testing International (CTI). No reuse licence is granted for them. CTI's
[Legal Notice](https://www.chinesetest.cn/legal-notice) allows only reasonable, good-faith quoting for free public
information, with the source indicated. The lists are included with attribution at the project owner's decision; the
legal status of including them has not been verified (this is not a legal opinion), and no licence or public-domain
status is claimed. They are not covered by the AGPL or CC BY-SA 4.0 and qinqin grants no right to reuse them. See
`docs/sources.md` for the details.

---

Nothing here is legal advice.

# Data packs on the server

Everything qinqin knows about words and characters comes from **packs**: dictionaries, frequency lists, level lists, sentences, grammar lessons, audio, character components, stroke-order data, colour themes, hanzi/kanji fonts and the natural voice's speech models. A pack is a folder (or a zip of one) with a `manifest.json` and its data file ([Data pack format](Data-pack-format)). Installing one writes its rows into the database; the server then turns the installed data into **data packages** that clients download. This page is the administrator's side; what each bundled pack is and how it is licensed is in [Data and licences](Data-and-licences).

## Bundled, built into the image, and local-only

| Where it comes from | What | How it gets installed |
|---|---|---|
| **Bundled** (`plugins/data/` in the repository, the large ones as [remote packs](Data-and-licences#remote-packs-release-assets) that `make data` downloads; `/opt/qinqin/packs` in the image) | CC-CEDICT, Unihan, JMdict (with its German and Spanish meanings, `jmdict-de`, `jmdict-es`), KANJIDIC2, HanDeDict (Chinese–German), the Jiten frequency list, the pitch accents (`unidic-pitch`, `wiktionary-pitch`), HSK 3.0 characters and words, jōyō grades, Kanji Kentei (漢検) levels, 通用规范汉字表, JLPT kanji, the estimated JLPT words and their short meanings (`ja-glosses-openjlpt`), KanjiVG components, the historical character forms (`glyph-forms`), a Spanish demo dictionary, the Chinese (HSK-aligned) and Japanese (≈ JLPT, and OpenJLPT's points) grammar packs, German grammar explained in Croatian (`de-grammar-hr`), German for Croatian speakers (`dewiktionary-hr`, `de-hr-ai`, `de-frequency`, `de-levels`, `de-sentences-tatoeba-hr`, the course `de-course`), the Russian dictionary with its English and German meanings, form index, frequency, levels and sentences (`ru-words`, `ru-words-wiktionary`, `openrussian-en`, `openrussian-de`, `enwiktionary-ru-en`, `dewiktionary-ru-de`, `ru-forms`, `ru-frequency`, `ru-levels`, `ru-sentences-tatoeba-en`, `ru-sentences-tatoeba-de`), Russian grammar explained in English (`ru-grammar`) and in German (`ru-grammar-de`), the Russian course and theme decks (`ru-course`, `ru-decks`), the Portuguese dictionary with the same parts (`pt-words`, `enwiktionary-pt-en`, `dewiktionary-pt-de`, `pt-forms`, `pt-frequency`, `pt-levels`, `pt-sentences-tatoeba-en`, `pt-sentences-tatoeba-de`), European Portuguese grammar explained in English (`pt-grammar`) and in German (`pt-grammar-de`) its course and theme decks (`pt-course`, `pt-decks`), the Lithuanian dictionary with its English and German meanings, form index, frequency, levels and sentences (`lt-words`, `enwiktionary-lt-en`, `dewiktionary-lt-de`, `lt-forms`, `lt-frequency`, `lt-levels`, `lt-sentences-tatoeba-en`, `lt-sentences-tatoeba-de`) and its AI-written words, forms and meanings (`lt-words-ai`, `lt-forms-ai`, `lt-en-ai`, `lt-de-ai`), Spanish grammar explained in English (`es-grammar`) and in German (`es-grammar-de`), the Spanish course and theme decks (`es-course`, `es-decks`), the Korean theme decks and course (`ko-decks`, `ko-course`), the Malay theme decks (`ms-decks`), Malay grammar explained in English (`ms-grammar`) and the Malay course (`ms-course`), Lithuanian grammar explained in English (`lt-grammar`), the Lithuanian theme decks (`lt-decks`) and course (`lt-course`), British English grammar explained in German (`en-grammar-de`) and in Croatian (`en-grammar-hr`), British English levels, estimated (`en-levels`) theme decks (`en-decks`) and course (`en-course`), Spanish, Portuguese, French and Italian grammar explained in Croatian (`es-grammar-hr`, `pt-grammar-hr`, `fr-grammar-hr`, `it-grammar-hr`) and each also in the other three of these languages (`es-grammar-fr`, `es-grammar-it`, `es-grammar-pt`, `fr-grammar-es`, `fr-grammar-it`, `fr-grammar-pt`, `it-grammar-es`, `it-grammar-fr`, `it-grammar-pt`, `pt-grammar-es`, `pt-grammar-fr`, `pt-grammar-it`), Italian grammar explained in English (`it-grammar`) and in German (`it-grammar-de`), the Italian course and theme decks (`it-course`, `it-decks`), French grammar explained in English (`fr-grammar`) and in German (`fr-grammar-de`), the French course and theme decks (`fr-course`, `fr-decks`), the Chinese and Japanese courses (`zh-course`, `ja-course`) and the specialised courses Keigo and business Japanese (`ja-keigo`) and the travel courses (`ja-travel`, `zh-travel`, `es-travel`, `de-travel`, `ko-travel`, `pt-travel`, `ru-travel`, `lt-travel`, `ms-travel`, `fr-travel`, `it-travel`, `en-travel`) and the culture courses (`ja-culture`, `zh-culture`, `es-culture`, `de-culture`, `ko-culture`, `pt-culture`, `ru-culture`, `lt-culture`, `ms-culture`, `fr-culture`, `it-culture`, `en-culture`, `zh-business`, `de-work`, `pt-paperwork`) and the Japanese courses on role language and number wordplay and Kansai-ben (`ja-yakuwarigo`, `ja-goroawase`, `ja-kansai`), the reading fonts (Atkinson Hyperlegible, OpenDyslexic, Noto Sans IPA, PT Sans, PT Serif, Marck Script), the lemmatizer rules (`ja-lemma`, `de-lemma`, `pt-lemma`, see below); the example sentences (`zh-sentences-tatoeba`, `zh-sentences-tatoeba-chars`, `ja-sentences-tatoeba`, `ja-sentences-openjlpt`) once a maintainer has generated them ([Data and licences](Data-and-licences#example-sentences-tatoeba)) | The first start of a fresh instance ([auto-seed](Admin-deploying#the-auto-seed-on-the-first-start); not the two demos), or `qinqin seed` (the server's languages, demos included; `--languages all` for everything) |
| **Built into the image** (not committed) | The stroke-order data `hanzi-writer-strokes` (`/opt/qinqin/strokes`) and the Kanji alive audio (`/opt/qinqin/audio`, when the image was built with it) | The first start ([auto-seed](Admin-deploying#the-auto-seed-on-the-first-start)), or `qinqin seed`; the stroke data also installs itself at start when no strokes pack is installed |
| **Built into the image** (not committed), Japanese stroke order | The CC BY-SA 3.0 pack `kanjivg-strokes` (`/opt/qinqin/kanjivg`; built from pinned KanjiVG, `--build-arg WITH_KANJIVG=0` skips it) | The first start (auto-seed), or `qinqin seed` |
| **Built into the image** (not committed), pictures | The two CC BY-SA 4.0 picture packs `images-openmoji` and `images-mulberry` (`/opt/qinqin/images`; built from pinned upstream releases, only the pictures a word mapping uses; `--build-arg WITH_IMAGES=0` leaves them out) | The first start, or `qinqin seed` |
| **Built by you** (never committed or bundled) | Font packs, made with `scripts/prepare-font-pack.mjs` from a pinned upstream face ([Data and licences](Data-and-licences#hanzi-and-kanji-font-packs)) | Upload in Server admin → Packs, or `qinqin seed --packs <folder>` |
| **Fetched by the server** (never committed, bundled or in the image) | The natural voice's speech packs `kokoro-ja` and `kokoro-zh` (Kokoro voice models, Apache-2.0) and the Piper voices `piper-de-kerstin`, `piper-de-thorsten`, `piper-en-cori`, `piper-es-davefx`, `piper-pt-tugao`, `piper-ru-denis` and `piper-ru-natasha` (CC0 and CC BY 4.0); see [the natural voice](#the-natural-voice-speech-packs) | Server admin → Packs → **Available to install**: the server downloads the pinned files when you ask. Without internet: `qinqin packs fetch <id>` on another machine, then `qinqin seed --packs <folder>` |
| **Local-only** (the gitignored `plugins/data-local/`) | Data with an unclear or restrictive licence: a Chinese frequency list, a Chinese components pack, a level list of your own | `qinqin seed` with the folder mounted and named in `--packs` |

The bundled set is chosen so a fresh server can seed itself offline on its first start and every pack's licence allows redistribution (see `docs/sources.md`). Local-only data stays on your server: it is never part of the repository or the image, and you are responsible for its terms.

**Under Docker** `qinqin seed` sees only the image's pack roots (`/opt/qinqin/packs`, `/opt/qinqin/audio`, `/opt/qinqin/strokes`, `/opt/qinqin/images`, `/opt/qinqin/kanjivg`). To add a host folder, mount it, for example `./plugins/data-local:/opt/qinqin/local:ro`, and name every root:

```sh
docker compose exec qinqin qinqin seed --packs /opt/qinqin/packs,/opt/qinqin/audio,/opt/qinqin/strokes,/opt/qinqin/images,/opt/qinqin/kanjivg,/opt/qinqin/local
```

**A level list of your own**: put a folder `plugins/data-local/<id>/` with a `manifest.json` (`"type": "levels"`, `"format": "json"`, a `license` and an `attribution`) and a `levels.json` ([Data pack format](Data-pack-format)), then run `qinqin seed --packs plugins/data,plugins/data-local` (in a checkout) or the Docker form above. Font packs built into `plugins/data-fonts/` are not a default root either: name the folder in `--packs`, or upload the pack. The hand-written samples in `plugins/samples/` (`zh-mini`, `ja-mini`, `es-mini`, `hsk-mini`, `jlpt-mini`, `zh-course-mini`, `ja-course-mini`) are never seeded unless you name them (`qinqin seed --packs plugins/samples`).

**Remote packs.** The large bundled packs (the dictionaries, the sentences, the frequency list, the pitch accents, the short meanings, the KanjiVG parts and `glyph-forms`) are not in git but zips on `data-*` releases, pinned by size and SHA-256 in `plugins/data/remote-packs.tsv` (#421). The image downloads and checks them when it is built, so a server that pulls it seeds offline as before. In a checkout, run `make data` once before `qinqin seed` (`seed` warns when a pinned pack is missing). A server without internet can take one such zip as it is through **Upload a pack** in Server admin → Packs (a zip with one pack folder inside is accepted). Details: [Data and licences](Data-and-licences#remote-packs-release-assets).

**Re-seed after upgrades that add pack data.** A database seeded before the character-map level fields existed shows a "Level data missing" banner on the character map until `qinqin seed` runs. A re-seed also drops the pre-2010 four-level JLPT field that older KANJIDIC2 imports wrote; JLPT levels come only from the `jlpt-kanji` pack.

**Short meanings.** `ja-glosses-openjlpt` (#373) adds a short meaning to JMdict's words, so it needs JMdict installed first; `seed` imports it after the other dictionaries. Installed from Server admin → Packs before JMdict, it skips every word: install it again afterwards.

**Example sentences.** The Tatoeba sentence packs link each sentence to the dictionary words it contains, so they need CC-CEDICT and JMdict installed first; `seed` and the auto-seed take care of the order. A sentence's reading may be missing (it is left out when a word has several readings). Uninstalling a sentence pack removes its sentences from entry pages and from new "Fill the gap" and "Build the sentence" cards; sentences people added stay.

`seed` imports dictionaries first, then frequency lists, levels, sentences and the rest, each group in path order; the order of frequency packs is their priority (the first one with data for an entry decides the "most frequent first" order). Re-running replaces each pack's own rows and touches nothing else.

## Server admin → Packs and Languages (administrators)

Packs and study languages have their own places in Server admin (#367): **Packs** lists the installed packs under tabs by type, with **Upload a pack** below, and **Languages** lists the study languages. Uninstalling a pack or removing a language asks for your own password again in the confirm sheet. Installing a pack (uploaded, staged or fetched from the catalogue), uninstalling one, and adding or removing a language are all in the activity log (#583).

### Languages on this server

The top of **Packs** lists each study language the image bundles, with how much of it is installed and its size on disk ("Installed · 210.4 MiB", "2 of 9 packs installed", "Not installed"), and how many workspaces of all users study it with how many cards (numbers only, never whose). Under it, a switch per meaning language besides English that its bundled dictionaries offer ("Meanings also in German").

- **Install** brings the language's bundled packs that are not installed yet (and the dictionaries of the meaning languages switched on), in the background, one language at a time; the row shows "Pack 3 of 9". Packs of several languages (the stroke data) come along. A pack already installed in its bundled version is skipped, so **Install** on a partly installed language completes it.
- **Remove** uninstalls every installed bundled pack of that language alone, its dictionaries in other meaning languages included; a pack that also serves another language (the stroke data) stays, and so do the lemmatizer rules, which every start installs whatever the languages. The confirm sheet says first how many workspaces and cards use the language, and asks for your password. **Nothing of the learners' goes**: workspaces, cards, notes and progress stay; while the language is removed its words show no meanings, sentences or levels, and installing it again brings them back.
- The server's language choice follows what is installed, so a later plain `qinqin seed` keeps to it (unless `QINQIN_SEED_LANGUAGES` is set, which decides instead). A server that installs every pack (`qinqin seed` without a choice, or `--languages all`) keeps doing so after an install; a removal narrows it to the languages still installed (while a first seed from Setup that stopped partway waits to be finished at the next start, its other languages stay in the choice). The choice has one list of meaning languages for all its languages, so a meaning language is kept when every chosen language that offers it has it installed, or when it was chosen before. Each removed pack is in the activity log as an uninstall, an install as "packs installed" with the language.
- Only bundled languages are listed: a language whose packs are not in the image (an image built with `DATA_LANGUAGES`) does not show up, and an uploaded pack is uninstalled from the list below (unless it has the same id as a bundled pack of that language, which **Remove** also takes off). The section is empty when the image bundles no dictionaries.

The API behind it: `GET /api/admin/language-packs`, `POST /api/admin/language-packs/{code}` with `{"meanings": [...]}` (202; `409 seed_running` while an install runs) and `DELETE /api/admin/language-packs/{code}` with the re-authentication ([API reference](API-Reference#administration)).

### Installing a pack from the web

1. Under **Pack zip** choose the zip and press **Upload**. A progress bar shows the upload, then "Uploaded, checking the pack…". The server extracts and validates it into a stage; nothing is installed yet.
2. **Review before installing** shows what the server read: Name, Pack id, Version, Type, Language (or Languages), the **Licence (as stated by the pack)**, Attribution and Notice. When the pack replaces an installed one, the lines say so: "Replaces the installed version 1.0 with 1.1", whether the licence stays or changes, and an attribution change. A licence containing words such as "non-commercial", "research" or "all rights reserved" gets the line "This licence may restrict use or redistribution — check it before installing". A theme pack also shows a **Contrast** table for each of its themes (pair, measured ratio, minimum, "Passes" or "Below"); a theme below a minimum can still be installed.
3. Tick **I have read the licence and attribution above and this server may use the data under these terms**, then **Install**. "Importing… large dictionaries can take a minute" shows while the import runs in the background; the result line says "Installed <name>: …". **Discard** throws the stage away ("Discarded. Nothing was installed.").

Rules behind it:

- Uploads go up to **128 MiB** (a zip of at most 2,000 files and 512 MiB unpacked); larger packs are installed with `qinqin seed`. Your reverse proxy must allow bodies of 130 MB.
- A stage lives 30 minutes, belongs to the administrator who uploaded it, and at most 3 stages exist at a time on the server ("finish or discard a staged pack first"). Abandoned stages are swept every 5 minutes.
- The install sends the licence string back to the server, which compares it with the one it parsed: this proves the licence you were shown is the one being installed. **The server never checks that a stated licence is true**; it shows it "as stated by the pack".
- **Audio packs cannot be uploaded** (thousands of clips exceed the upload limits): install them with the fetch script and `qinqin seed`. **Speech packs cannot be uploaded either**: install them from **Available to install** (below) or with `qinqin packs fetch` and `qinqin seed`. Every other type can.
- Installed packs are stored under `/data/packs/<type>/<id>/<version>/`.

The API behind this: `POST /api/admin/packs` (multipart field `pack`), `GET` and `DELETE /api/admin/packs/staged/{token}`, `POST /api/admin/packs/staged/{token}` with `{"license": "..."}` (409 on a mismatch, 202 when the import starts) ([API reference](API-Reference#administration)).

### The installed list

Packs are grouped by type, with a tab for **All** and one for each type that has a pack installed (Dictionaries, Frequency lists, Level lists, Sentences, Grammar lessons, Audio, Character components, Stroke data, Lemmatizer rules, Themes, Fonts, Pictures, Courses, Character origins, Pitch accent, Natural voice, Historical character forms). Each shows its licence and attribution as stored ("Licence not recorded — reinstall the pack to record it" when the server holds no licence for a pack), and one **Package** line per data package built from it, for example "lexicon.zh: revision 3, 15.2 MB, ready", "being built", "build failed" (with the error, which only administrators see) or "removed". "Packages are being built" appears above the list while the server builds. **See all credits on the Sources page** links to `/sources`.

### Uninstalling

**Uninstall** opens a dialog that says what goes and what stays, per type:

- a dictionary: its glosses disappear from lookups and entries; entries, flashcards and edits stay;
- frequency, levels, sentences, grammar, components: their ranks, levels, pack sentences, lessons or parts disappear; study data and sentences people added stay;
- strokes: characters it alone carried show no strokes, and the server will **not** reinstall the bundled stroke data at start any more (run `qinqin seed` to bring it back);
- lemmatizer rules: inflected words of its language are recognised by the table built into the server again (Japanese has one), or not at all; the Reader and lookups follow at once. The server does **not** reinstall an uninstalled bundled `ja-lemma` at start (run `qinqin seed` to bring it back);
- audio: its recordings are deleted from `/data/audio` and play buttons fall back to the device voice;
- a speech pack: its model files are deleted from `/data/packs/speech` and the natural voice no longer speaks its language (play buttons fall back to the device voice); install it again from Available to install;
- a font pack: its faces disappear and Chinese and Japanese text falls back to the device's own fonts;
- a theme pack: its themes disappear from the pickers; anyone who chose one sees their slot's default theme, and their choice comes back if the pack is installed again.

A later `qinqin seed` reinstalls bundled packs. The pack's files under `/data/packs` stay; its data package becomes a tombstone ("removed") so clients delete their copy.

### Languages

The **Languages** table lists every language the server knows: Code, Language, Kind ("built-in" for Chinese and Japanese, which have code support such as pinyin and kana folding; "data only" for the rest), the Packs installed for it and the number of Workspaces using it. **Add a language** with a code of two or three letters, optionally with a region or script (`es`, `pt-br`): it appears in the workspace list and has no dictionary until you install a pack for it. A data-only language can be removed only while nothing uses it; the refusal names what still does ("still used by: 2 workspaces, installed dictionary data"). Built-in languages cannot be removed.

## Data packages: what clients download

Since v0.4.0 dictionary and other shared data no longer travels in the sync pull. The server builds a versioned, checksummed **package** per language lexicon and per installed pack, and clients download those (contract: `docs/contracts/packages/`).

| Package id | Built from |
|---|---|
| `lexicon.<lang>` | Every live entry of the language with the senses of all its live dictionaries (exists while the language has at least one dictionary) |
| `levels.<pack>`, `sentences.<pack>`, `frequency.<pack>`, `components.<pack>`, `grammar.<pack>`, `strokes.<pack>`, `lemma-rules.<pack>` | One installed pack each |
| `images.<pack>`, `pitch.<pack>` | One installed picture or pitch-accent pack each |
| `audio.<pack>` | One audio pack, its clips included; marked optional, so clients ask before downloading |

Theme and font packs build no package: clients read them from `GET /api/themes`, `GET /api/fonts` and the font slices. Course, character origin and historical form packs build none either: the server answers their routes itself. Speech packs build none either: clients never download them; the server speaks with them.

- **The catalogue** is `GET /api/packages` (signed-in users, read tokens allowed): the packages of the caller's workspace languages, or `?languages=zh,ja` or `?languages=all`, each with its revision, content hash, file SHA-256, size, state (`ready`, `building`, `failed`, `deleted`), licences and source packs. `GET /api/packages/{id}/{revision}` is the file, resumable with `Range`. At most 2 downloads per user run at once.
- **What a package holds**: a zip (`<id>-r<revision>.qqpkg`) with `manifest.json`, a `NOTICE.md` (per source pack: name, version, licence, attribution, notice), the pack's own licence files verbatim under `LICENSES/<pack id>/`, and `data.sqlite`, a read-only database. A package contains exactly what the server has installed. Clients verify a file before use and replace it on a new revision; they never merge package rows into their own data.
- **When they are built**: after every pack install or uninstall, and at start (the server builds what is missing, stale or of an old format; about a minute for everything on a fully seeded server, in the background, while the app works). `qinqin seed` builds the packages of the packs it seeded before it returns, and fails with a `package <id>: build failed` line when one fails. One builder runs at a time; `seed` and a running server take turns through the lock file `packages/.lock`.
- **Revisions**: a package gets a new revision only when its content (or its language list or requirements) changes; an unchanged rebuild writes nothing. A replaced revision's file is kept 7 days so clients can finish downloading it (later 410 `package_revision_gone`). A failed build keeps the previous revision downloadable.
- **Disk space**: roughly the size of the installed data compressed: CC-CEDICT's `lexicon.zh` about 15 MB, the stroke data about 13 MB, an audio pack its clips, plus 7 days of replaced revisions.
- **Backups**: `/data/packages` is never backed up. A restored server rebuilds it to the same revisions and content hashes, so clients keep their files.

### Licence texts in packages

At import the server keeps each pack's licence files: the files at the pack root named `LICENSE*`, `LICENCE*`, `ATTRIBUTION*`, `NOTICE*` or `COPYING*` (case-insensitive, at most 8 files of 256 KiB, valid UTF-8; others are skipped with a log line). Packs installed by a release before v0.4.0 have none stored: their packages carry only the licence name and attribution (the catalogue says `licenseTexts: false`) and the log says `pack <id>: no licence texts stored; run "qinqin seed"`. **Re-seed once** after upgrading: `qinqin seed` re-imports the bundled packs with their texts and the packages get a new revision. A pack you uploaded from the web needs to be uploaded again (or seeded from its folder).

## The natural voice (speech packs)

The **natural voice** is speech the server makes itself with the Kokoro voice models (Japanese, Chinese) and Piper voices (German, English, Spanish, European Portuguese, Russian), so learners hear a voice where a word has no recording: the same voice on every device, also in browsers whose own voice cannot be recorded for Say it. Where the server offers it, it reads every play button that would otherwise use the device voice (never instead of a recording or the AI voice); the order on every platform, Android included, is recording → AI voice → natural voice → device voice. In Say it its clip is also the model's sound wave, labelled "Model · natural voice", and Play the model plays that same clip. It needs the speech engine (in the published image; [Deploying](Admin-deploying#the-natural-voice)) and one pack per language:

| Pack | Language | Voices | Download | On disk |
|---|---|---|---|---|
| `kokoro-ja` (Kokoro Japanese voice) | Japanese | female `jf_alpha`, male `jm_kumo` | about 110 MB (the int8 model, the voices, the tokenizer and jpreprocess's naist-jdic dictionary archive) | about 138 MB |
| `kokoro-zh` (Kokoro Chinese voice) | Chinese | female `zf_001`, male `zm_010` | about 128 MB | about 128 MB |
| `piper-de-kerstin` (Piper German voice Kerstin) | German | female | about 63 MB | about 63 MB |
| `piper-de-thorsten` (Piper German voice Thorsten) | German | male | about 63 MB | about 63 MB |
| `piper-en-cori` (Piper British English voice Cori) | English (British) | female | about 63 MB | about 63 MB |
| `piper-es-davefx` (Piper Spanish voice Davefx) | Spanish | male | about 63 MB | about 63 MB |
| `piper-pt-tugao` (Piper European Portuguese voice Tugão) | Portuguese (Portugal) | female | about 63 MB | about 63 MB |
| `piper-ru-denis` (Piper Russian voice Denis) | Russian | male | about 63 MB | about 63 MB |
| `piper-ru-natasha` (Piper Russian voice Natasha) | Russian | female | about 63 MB | about 63 MB |

A Piper pack holds one voice, so install one or both German or Russian voices; with only one installed, learners who chose the other voice hear that one. The Piper voices also need espeak-ng in the speech engine (in the published image). Croatian, Lithuanian, Malay and Korean have no natural voice: they use the AI voice or the device voice. No Piper voice with a clean licence exists for them.

### Available to install

Server admin → Packs → **Available to install** lists the packs the server can fetch, with name, language, download size, licence and attribution as stated.

1. Press **Install** on a pack. The licence check opens, with the same switch and wording as an upload's review; tick it to agree.
2. The server downloads the pinned files from Hugging Face (onnx-community's Kokoro conversions or `rhasspy/piper-voices`, each at a fixed commit) and, for Japanese, jpreprocess's dictionary release; it shows "Downloading… 40 MB of 110 MB (36 %)", then "Checking the files…", then "Installing…". **Cancel** stops it: "Download cancelled. Nothing was installed."
3. "Kokoro Japanese voice is installed." The pack appears in the installed list under **Natural voice**.

Rules behind it:

- **Nothing is fetched on its own.** The server downloads only when an administrator presses Install (or runs `qinqin packs fetch`). One download runs at a time.
- **Pinned and checked.** Every file's address, size and SHA-256 are built into the server (`server/internal/fetchpack/recipes.json`). The download goes over HTTPS only, through the server's network guard (public addresses only, at most 5 redirects, no proxy), stops at the pinned size and checks the hash while it streams; any mismatch stops the install and leaves nothing behind. The Japanese archive gives up only its nine pinned dictionary files; anything else in it is refused.
- **`QINQIN_PACK_FETCH=off`** hides Available to install ("This server does not fetch packs…") for a server that must never connect out ([Environment variables](Admin-environment-variables)).
- **Licence texts.** Each Kokoro pack carries `LICENSE` (Apache-2.0), `ATTRIBUTION.md` (the model cards' credits) and, for Japanese, jpreprocess's and naist-jdic's notices; each Piper pack carries its licence texts (CC0, CC BY 4.0), an `ATTRIBUTION.md` and the voice's own model card; the Sources page credits them ([Data and licences](Data-and-licences#the-natural-voice-kokoro-speech-packs)).
- Installed speech packs are stored under `/data/packs/speech/<id>/<version>/`. They are **not in server backups**: after a restore the pack shows "Files missing: reinstall" and **Reinstall** fetches it again ([Backup and recovery](Admin-backup-and-recovery)).

**Without internet on the server:** on a machine that has it, run `qinqin packs fetch kokoro-ja` (it writes a checked pack folder to `plugins/data-speech/kokoro-ja`, or `--out <dir>`; `--print-hashes` lists every file's size and SHA-256), copy the folder over and install it with `qinqin seed --packs plugins/data-speech` ([the command line](Admin-backup-and-recovery#the-command-line)).

### Server admin → Natural voice

**Offer the natural voice** switches it on or off for everyone (on by default once a pack and the engine are there). The page shows each language (installed or not, engine present or missing, running or idle), the engine found (its protocol, ONNX Runtime, jpreprocess and espeak-ng versions; without espeak-ng the Piper voices (German, English, Spanish, Portuguese, Russian) show "engine unusable") or why there is none, whether `QINQIN_SECRET` is usable (the clip cache's keys come from it; without it the voice is off), and the clip cache's size with **Empty cache**.

- **Memory:** each Kokoro language uses about 400 MB while it is loaded, each Piper voice about 160 MB (two German or two Russian voices run side by side); it unloads after 10 minutes without use (`QINQIN_SPEECH_IDLE`).
- **CPU:** a new word takes about a second of CPU; after that it comes from the cache. One word is made at a time per language, each learner has one request in flight, at most 16 wait (15 seconds each), and each learner may make 120 new clips and 1,200 requests an hour.
- **Clip cache:** shared by everyone, up to 500 MB by default (`QINQIN_SPEECH_CACHE_MB`), least recently played first out. It holds no text and no account, and is not backed up.
- Learners choose the voice (Female, Male, Device voice only) in Settings → Sound and speaking ([Settings tour](Settings-tour#sound-and-speaking)). The natural voice needs the connection to the server: offline the device voice speaks.

## The stroke-order data pack

Stroke animations come from the pack `hanzi-writer-strokes` (data from the `hanzi-writer-data` npm package, derived from Make Me a Hanzi; Arphic Public License). It is built into the image at `/opt/qinqin/strokes` (about 13 MB), not committed and not part of the web app.

- At start the server installs it when no strokes pack is installed, unless an administrator uninstalled one (log: `strokes: installed the bundled stroke data ...`). `qinqin seed` installs it too.
- The server answers `GET /hanzi/U<HEX>.json` (the code point in uppercase hex) from the installed strokes packs, the URL the static files had in v0.3. When several strokes packs carry a character, the one made for the reader's language serves it (`?lang=ja` asks for the Japanese shapes; `docs/contracts/strokes/`), otherwise the one installed first. `GET /api/stroke-packs` lists their credits for the Sources page.
- In a repository checkout, build it with `npm --prefix apps/web ci` and then `node scripts/prepare-strokes-pack.mjs --out plugins/data-strokes/hanzi-writer-strokes`; `qinqin seed` picks up `plugins/data-strokes` when it exists.

### Japanese stroke order (KanjiVG)

The pack `kanjivg-strokes` (KanjiVG, © Ulrich Apel, **CC BY-SA 3.0**) carries the stroke order of kana, the Japanese forms of kanji and the iteration marks (6,614 characters, about 7 MB). The writing pad and the stroke player use it for Japanese entries, and the kana trainer's **Write** mode needs it. KanjiVG draws each stroke as the centre line of the pen; the pack widens the lines into outlines in the stroke-data format and says so in its notice (the pack is an adaptation and stays under CC BY-SA 3.0). It is built into the image at `/opt/qinqin/kanjivg` (`--build-arg WITH_KANJIVG=0` skips it) and is a separate data pack, never inside the server binary, the web app or the Android app. In a checkout: `scripts/fetch-kanjivg-strokes.sh` (needs `git` and Node; it checks the pinned commit and licence text) writes `plugins/data-strokes/kanjivg-strokes`, and `qinqin seed` installs it. Uninstalling it hides the Write mode and returns Japanese entries to the shared shapes.

## Lemmatizer rule tables

The lemmatizer turns inflected words into dictionary forms (勉強しています → 勉強する) from a per-language rule table. Japanese has one built into the server; a `lemma-rules` pack ([format](Data-pack-format#types-formats-and-data-files)) adds a table for another language or replaces the built-in one, at once and without a restart.

- **Bundled:** `ja-lemma` is the built-in Japanese table as a pack, so clients can download the exact table the server runs (`lemma-rules.ja-lemma`). A fresh instance installs it with the other bundled packs; at every start the server also installs it when it was never installed and no other Japanese table is, and **updates it from the image** when the image's copy differs (log: `lemma-rules: updated the bundled rule table ja-lemma ...`). An uninstalled `ja-lemma` stays uninstalled.
- **Your own table:** give it its own pack id (for example `ja-lemma-custom`), uninstall `ja-lemma` first (one live table per language), then upload it in Server admin → Packs. A table uploaded under the id `ja-lemma` is replaced by the image's copy at the next start.
- **Seeding while the server runs:** a table installed or removed by `qinqin seed` in a separate process applies within about 30 seconds; uploads and uninstalls in Server admin → Packs apply at once.
- **Checks:** the review refuses a table that does not parse, breaks the contract's limits, names another language than the manifest, or is for a language that already has a live table. Only administrators can upload.
- **Backup:** installed tables are server data. They are not in a user's backup export; a server backup carries them with the database.

## Related

[Data pack format](Data-pack-format), [Data and licences](Data-and-licences), [Upgrading](Admin-upgrading), [Backup, recovery and the command line](Admin-backup-and-recovery).

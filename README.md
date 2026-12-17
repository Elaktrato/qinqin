# qinqin

[![build](https://github.com/Elaktrato/qinqin/actions/workflows/build.yml/badge.svg?branch=develop)](https://github.com/Elaktrato/qinqin/actions/workflows/build.yml?query=branch%3Adevelop)
[![CodeQL](https://github.com/Elaktrato/qinqin/actions/workflows/codeql.yml/badge.svg?branch=develop)](https://github.com/Elaktrato/qinqin/actions/workflows/codeql.yml?query=branch%3Adevelop)
[![release](https://img.shields.io/github/v/release/Elaktrato/qinqin?sort=semver)](https://github.com/Elaktrato/qinqin/releases/latest)
[![licence: MIT](https://img.shields.io/badge/licence-MIT-blue)](LICENSE)

qinqin (勤勤, pronounced qínqín) is a self-hosted platform for studying Chinese and Japanese. It brings
dictionary lookup, character readings and stroke order, FSRS flashcards, a reader for books, a journal with
optional AI review and your study statistics together in one small Docker stack: a Go server with a SQLite
database and the SvelteKit web app embedded in the binary.

## Features

- **Dictionaries with their sources**: CC-CEDICT, JMdict, KANJIDIC2 and Unihan bundled; every meaning keeps
  its dictionary's name and licence. Search by written form, reading or meaning, plus radical and part
  lookup, lookup history, personal notes, your own corrections and, with your own AI key, example sentences
  written at your level (marked as AI-written).
- **Flashcards with FSRS**: decks, starter decks from a frequency list, HSK and JLPT level decks, vocab,
  Word Salad, writing, tone, reverse and cloze cards, daily limits, vacation mode and an optimizer.
- **Reader**: import epubs or public-domain works from Aozora Bunko and Project Gutenberg, a Yomitan-style
  lookup popup, pinyin or furigana over words, coverage of what you know, "read next" suggestions at your level,
  bookmarks, highlights and notes.
- **Grammar lessons** with spaced review of the points you learned, and a **Journal** with an optional AI review, using your own key for the provider you
  choose (Anthropic, OpenAI, Gemini, DeepSeek, Mistral, xAI, Groq, OpenRouter or a custom endpoint), and
  photo import read offline (Tesseract) or by AI.
- **Statistics**: an activity heatmap, daily goals, an exam target with a study plan, a weekly summary, milestones and a character mastery map.
- **Workspaces**: keep Chinese and Japanese apart, or split one language into several named workspaces.
- **Themes**: a light and a dark colour theme of your choice, accent, corners, spacing and the hanzi font.
- **Interface language**: every interface text comes from one catalogue (English today); the language is a
  per-user setting, and each workspace may choose its own.
- **Accounts**: registration modes and invites, two-step sign-in, password reset by mail, personal backup
  and restore, and a server backup for administrators.
- **Installable app**: the web app installs as a PWA and keeps studying offline; dictionaries kept on the device
  answer search, word pages and the Reader's lookup offline, and cards added offline sync with the reviews when you
  are back online. Installing and offline use need https.
- **Browser add-on**: the reader's lookup popup on any web page in Chrome, Edge and Firefox (hold Shift and point),
  with Add to deck and the page sentence; it talks only to your own server with a revocable access token and sends
  only the sentence you point at. Installed by hand from the release zip.

## Screenshots

Demo data only (a made-up account), in the house theme qinqin Night.

![Home in qinqin Night with the garden heatmap, activity chips and the daily goal](docs/assets/screenshots/home-1440-qinqin-night.png)

*Home: the garden heatmap, activity by type, the daily goal and the week's numbers.*

![A flashcard after the answer, with the four grade buttons and their intervals](docs/assets/screenshots/session-1440-qinqin-night.png)

*A flashcard after the answer: readings and meanings, then Again / Hard / Good / Easy with their intervals.*

![The reader with a word's lookup popup open](docs/assets/screenshots/reader-1440-qinqin-night.png)

*The reader with a word's lookup popup: readings, level, meanings and Add to deck.*

<details>
<summary>More screenshots</summary>

![The reader's lookup as a phone bottom sheet](docs/assets/screenshots/reader-sheet-360-qinqin-night.png)

![A journal entry's review with corrections in the right margin](docs/assets/screenshots/journal-1440-qinqin-night.png)

![Search with the selected entry beside the results](docs/assets/screenshots/search-entry-1440-qinqin-night.png)

![Stats overview with four numbers and the activity widgets](docs/assets/screenshots/stats-overview-1440-qinqin-night.png)

![The character mastery map with the level filter](docs/assets/screenshots/stats-characters-1024-qinqin-night.png)

![The week with four numbers and paired daily bars](docs/assets/screenshots/stats-week-360-qinqin-night.png)

![The phone side menu open, with the workspaces and the places](docs/assets/screenshots/drawer-360-qinqin-night.png)

![The decks view with the overall numbers and the deck list](docs/assets/screenshots/decks-1024-qinqin-night.png)

![Settings → Appearance on a phone, with the qinqin themes first](docs/assets/screenshots/settings-appearance-360-qinqin-night.png)

![The sign-in page on a phone](docs/assets/screenshots/sign-in-360-qinqin-night.png)

</details>

Dictionary data in the screenshots: CC-CEDICT, CC BY-SA 4.0, and the Unicode Unihan database; text: Lu Xun, public
domain; theme credits: [`docs/sources.md`](docs/sources.md).

## Quick start

You need Docker with the Compose plugin. The repository has one compose file,
[`docker-compose.yml`](docker-compose.yml), for plain Docker Compose and for Portainer (web editor, or
Repository with compose path `docker-compose.yml`). In a folder holding that file:

```sh
docker compose up -d
docker compose logs qinqin | grep 'bootstrap:'
```

The first start installs the bundled dictionaries, frequency and level lists, stroke data and audio by itself
before it listens (about 2 minutes, once; `QINQIN_AUTO_SEED=0` turns that off). Then open
<http://localhost:8080> and sign in as `admin` with the password from the log.

- **The first start creates the administrator `admin`** before it opens the port and prints a one-time
  password in the container log (`docker compose logs qinqin | grep bootstrap:`); it must be changed at the
  first sign-in. `QINQIN_BOOTSTRAP_ADMIN` picks another name, `QINQIN_BOOTSTRAP_PASSWORD` the password, and
  `QINQIN_BOOTSTRAP_ADMIN=off` leaves it to `qinqin adduser --admin`. Nobody becomes administrator by registering.
- **`QINQIN_SECRET` is optional.** Without it the AI features, authenticator apps and a
  stored mail password are unavailable; everything else works. With it
  (`head -c 32 /dev/urandom | base64`) users' AI keys, the mail password and authenticator secrets are stored
  encrypted. Back it up separately from the data volume; it is never written there. Until it is set, Server
  admin → Health shows a warning for it.
- For HTTPS (needed to install the app and study offline) put a proxy in front: Caddy, Traefik and nginx
  examples are in the wiki. **Behind a proxy, set `QINQIN_TRUSTED_PROXIES=private`** (or the proxy's address) and
  keep the port off the public interfaces (`QINQIN_PORT=127.0.0.1:8080`); the compose file trusts no forwarded
  header by default.
- Data lives in the named volume `qinqin-data` (`QINQIN_DATA_VOLUME=./data` bind-mounts a folder instead);
  `QINQIN_PORT` changes the port, `QINQIN_IMAGE` pins the image. Set variables in a `.env` file next to
  `docker-compose.yml` or in the Portainer stack.

Portainer step by step, the data directory and the checklist after deploying:
[Deploying](https://github.com/Elaktrato/qinqin/wiki/Admin-deploying). Every variable:
[Environment variables](https://github.com/Elaktrato/qinqin/wiki/Admin-environment-variables).

## Release images and versions

CI publishes `ghcr.io/elaktrato/qinqin` on pushes to `main` and on `v*` tags (pushes to `develop` only run
the tests). Tags: `latest` (the newest `main` build), `v<version>` for a release (for example `v0.6.0`) and
`sha-<commit>`. For production pin a `v*` tag in `QINQIN_IMAGE`, so a redeploy never changes the version by
surprise. The package is public; an image your own fork publishes starts as a private package (see
[Deploying](https://github.com/Elaktrato/qinqin/wiki/Admin-deploying#release-images-and-versions)).

Every `v*` tag also gets a GitHub Release, created automatically after the image is pushed, with the notes of
`docs/releases/<tag>.md` or GitHub's generated notes. Back up before you upgrade: migrations run at start and
there is no downgrade ([Upgrading](https://github.com/Elaktrato/qinqin/wiki/Admin-upgrading)).

## Documentation

The full documentation is the [qinqin wiki](https://github.com/Elaktrato/qinqin/wiki), generated from
[`docs/wiki/`](docs/wiki/) in this repository.

- **Using qinqin**: [Getting started](https://github.com/Elaktrato/qinqin/wiki/Getting-started),
  [Finding your way](https://github.com/Elaktrato/qinqin/wiki/Finding-your-way),
  [Flashcards](https://github.com/Elaktrato/qinqin/wiki/Flashcards-study-sessions),
  [Reader](https://github.com/Elaktrato/qinqin/wiki/Reader),
  [Journal and AI](https://github.com/Elaktrato/qinqin/wiki/Journal-and-AI),
  [Settings tour](https://github.com/Elaktrato/qinqin/wiki/Settings-tour),
  [Your data](https://github.com/Elaktrato/qinqin/wiki/Your-data),
  [Install and offline](https://github.com/Elaktrato/qinqin/wiki/Install-and-offline),
  [Browser add-on](https://github.com/Elaktrato/qinqin/wiki/Browser-Add-on).
- **Running a server**: [Deploying](https://github.com/Elaktrato/qinqin/wiki/Admin-deploying),
  [Upgrading](https://github.com/Elaktrato/qinqin/wiki/Admin-upgrading),
  [Accounts and registration](https://github.com/Elaktrato/qinqin/wiki/Admin-users-and-registration),
  [Email and security](https://github.com/Elaktrato/qinqin/wiki/Admin-email-and-security),
  [Proxy and rate limiting](https://github.com/Elaktrato/qinqin/wiki/Admin-proxy-and-rate-limiting),
  [Backup and recovery](https://github.com/Elaktrato/qinqin/wiki/Admin-backup-and-recovery),
  [Data packs](https://github.com/Elaktrato/qinqin/wiki/Admin-data-packs),
  [AI and OCR](https://github.com/Elaktrato/qinqin/wiki/Admin-AI-and-OCR),
  [Troubleshooting](https://github.com/Elaktrato/qinqin/wiki/Troubleshooting).
- **Building a client**: [API overview](https://github.com/Elaktrato/qinqin/wiki/API-Overview),
  [API reference](https://github.com/Elaktrato/qinqin/wiki/API-Reference),
  [API access tokens](https://github.com/Elaktrato/qinqin/wiki/API-Access-tokens),
  [Core data API](https://github.com/Elaktrato/qinqin/wiki/Core-data-api),
  [Data pack format](https://github.com/Elaktrato/qinqin/wiki/Data-pack-format), and the shared rules with
  JSON fixtures in [`docs/contracts/`](docs/contracts/overview.md).
- **Reference**: [Data and licences](https://github.com/Elaktrato/qinqin/wiki/Data-and-licences),
  [Dictionary data model](https://github.com/Elaktrato/qinqin/wiki/Dictionary-data-model),
  [FAQ](https://github.com/Elaktrato/qinqin/wiki/FAQ).

## Development

Go 1.27.5+ and Node.js 24+. Run `make data` once: the dictionaries and other large packs are not in git but
pinned release zips it downloads and checks. Run the server from `server/` with `go run ./cmd/qinqin` (seed it with
`go run ./cmd/qinqin seed --packs ../plugins/data`), and the web app's dev server with
`npm --prefix apps/web install && npm --prefix apps/web run dev` (it proxies `/api` to `127.0.0.1:8080`).

```sh
npm --prefix apps/web run check
npm --prefix apps/web test
npm --prefix apps/web run build
cd server && go vet ./... && go test ./...
```

Branches follow git-flow ([`docs/git-flow.md`](docs/git-flow.md)). The code-structure rules (layers, folders,
errors, tests) are the architecture records in [`docs/architecture/`](docs/architecture/README.md). More,
including the doc checks and the repository layout: [Development](https://github.com/Elaktrato/qinqin/wiki/Development),
[Project layout](https://github.com/Elaktrato/qinqin/wiki/Project-layout),
[Translating qinqin](https://github.com/Elaktrato/qinqin/wiki/Translating-qinqin).

## Licence and credits

The MIT licence covers the code only. The bundled data keeps its own licences: CC-CEDICT, JMdict and KANJIDIC2 (CC BY-SA 4.0), Unihan (Unicode
License v3), the Jiten frequency list (CC BY-SA 4.0), KanjiVG components and stroke order (CC BY-SA 3.0), the stroke-order
data (Arphic Public License), the HSK 3.0 lists (no reuse licence granted; included with attribution) and
more. [`docs/sources.md`](docs/sources.md) is the licence and attribution reference for every pack, theme,
font and library, and the app's public **Sources** page (`/sources`) shows the credits of what is installed.

qinqin's own code is under the [MIT licence](LICENSE). Content the project writes (the grammar packs, the
lemmatizer rule table and the qinqin themes) is under CC BY 4.0, credited as "qinqin contributors, CC BY 4.0".
[`LICENSING.md`](LICENSING.md) explains the split.

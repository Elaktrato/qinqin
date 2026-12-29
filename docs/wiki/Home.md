# qinqin wiki

qinqin (勤勤, pronounced qínqín) is a self-hosted platform for studying languages, Chinese and Japanese in the most depth, and Korean, German, Russian, European Portuguese, Spanish, Italian, French, Lithuanian, Malay and British English ([what each language has](Workspaces-and-languages#what-each-language-has)): dictionary lookup, character readings and stroke order, flashcards scheduled with FSRS, a Reader for books, short grammar lessons, courses and a phrasebook, drills and practice exams, a Journal with optional AI review, statistics, friends and groups on the same server, and themes of your choice. The interface speaks English, German, Spanish, French, Italian, European Portuguese, Russian, Croatian, Japanese, Korean, Lithuanian, Malay, Simplified Chinese and Traditional Chinese. It is one small Docker stack: a Go server with a SQLite database and an embedded web app.

This wiki has five parts. Pick the one that matches why you are here.

## Using qinqin

- [Getting started](Getting-started): your account, the first sign-in, a first ten minutes.
- [Finding your way](Finding-your-way): the top bar, the phone menu, the workspace and account menus, the home page.
- [Workspaces and languages](Workspaces-and-languages)
- [Searching and entries](Searching-and-entries): search, radical and part lookup, entries, notes, lookup history.
- [Flashcards: study sessions](Flashcards-study-sessions), [Decks, limits and vacation](Flashcards-decks-limits-vacation), [Daily goals](Daily-goals), [Study plan](Study-plan), [Reminders](Reminders), [Scheduling and the FSRS optimizer](Scheduling-and-FSRS)
- [Reader](Reader), [Video with subtitles](Video), [Grammar lessons](Grammar-lessons) and [Scripts: kana, Hangul, Cyrillic](Scripts-trainer)
- [Courses](Courses): guided units with lessons, unit tests and section exams, the specialised courses and the phrasebook.
- [Practice and drills](Practice-and-drills), with the practice exams, and the [mistake notebook](Mistake-notebook)
- [Journal and AI providers](Journal-and-AI)
- [Stats and the activity heatmap](Stats-and-heatmap), [Weekly summary](Weekly-summary), [Milestones](Milestones)
- Together with others on your server (the Community place): [Friends and profiles](Friends), [Notifications](Notifications), [Groups](Groups), [Group challenges](Group-challenges), [Journal sharing](Journal-sharing), [Shared library](Shared-library), [Classes and assignments](Classes), [Group activity feed](Group-activity-feed), [Shared mnemonics](Shared-mnemonics) and [Dictionary corrections](Dictionary-corrections).
- [Settings tour](Settings-tour) and [Appearance and themes](Appearance-and-themes): colour themes, accent, corners, spacing and the hanzi font.
- [Accessibility](Accessibility): high contrast, easier reading, the keyboard, screen readers and typed writing cards.
- [Accounts and sign-in](Accounts-and-sign-in)
- [Your data: export and restore](Your-data)
- [Import formats](Import-formats): everything you can bring in (texts, books, dictionaries, decks, backups, themes), with limits and where each lives.
- [Install as an app and study offline](Install-and-offline)
- [The Android app](Android): the web app of your own server in a native shell.
- [Browser add-on](Browser-Add-on): the reader's lookup popup on any web page, in Chrome, Edge and Firefox.

## Running a server

- [Deploying with Docker or Portainer](Admin-deploying)
- [Upgrading](Admin-upgrading): the routine, log lines after an upgrade, notes per release.
- [Storage overview](Admin-storage): where the disk space goes, per category, person and pack; sizes and counts only.
- [Health checks](Admin-health): `qinqin doctor` and Server admin → Health check: what is wrong with the server and how to fix it.
- [Problem reports](Problem-reports): people report problems from the app without a GitHub account; the inbox, the Markdown export and reader keys that let an AI file the issues.
- [Metrics (Prometheus)](Admin-metrics): opt-in request, sync, database and runtime metrics on a separate listener; no personal data.
- [Updates and the release check](Admin-updates): installed against latest version, release notes, the offline state, what is sent to GitHub and how to switch it off.
- [Maintenance mode](Admin-maintenance): read-only with a message before an update or a restore; Server admin → Announcements → Maintenance, `qinqin maintenance` and `QINQIN_MAINTENANCE`.
- [Environment variables](Admin-environment-variables)
- [Accounts, registration and invites](Admin-users-and-registration)
- [Email, two-step sign-in and security](Admin-email-and-security)
- [Reverse proxy, rate limiting and trusted proxies](Admin-proxy-and-rate-limiting)
- [Hardening a server](Admin-hardening): HTTPS, the session cookie, backups off the host, the image and its user.
- [Backup, recovery and the command line](Admin-backup-and-recovery)
- [Secrets at rest, rotation and backups](Admin-secrets): where every secret lives, `qinqin secret rotate`, what backups hold.
- [Cryptography](Cryptography): every algorithm qinqin uses, what is quantum-safe and what is not, and the proxy's post-quantum key exchange.
- [Data packs on the server](Admin-data-packs): installing and removing packs, data packages, languages.
- [Upload limits](Admin-upload-limits): the largest file of each upload, what content is accepted, the time allowed, the zip rules.
- [AI providers and offline OCR](Admin-AI-and-OCR): `QINQIN_SECRET`, allowed providers, custom endpoints, Tesseract.

## Building a client

- [API overview](API-Overview): sessions, restrictions, conventions.
- [API reference](API-Reference): every route with its rules, by area.
- [API routes](API-Routes) and [API errors](API-Errors): both generated from the code.
- [API access tokens](API-Access-tokens) for scripts and other clients.
- [Core data API](Core-data-api) and [Data pack format](Data-pack-format).

## Reference

- [Data and licences](Data-and-licences)
- [Dictionary data model](Dictionary-data-model): entries, forms, readings, senses, frequency and components.
- [Troubleshooting](Troubleshooting)
- [FAQ](FAQ)

## Developing

- [Development](Development): running from a checkout, the gates, how the build fits together.
- [Architecture overview](Architecture-overview): how the server, the web app, sync, packs, the Android shell and the add-on fit together, with links to the records and contracts.
- [Project layout](Project-layout): what lives where in the repository.
- [Database schema](Database-schema): every table, column, key, index and trigger after all migrations; generated from the code.
- [Translating qinqin](Translating-qinqin): the interface catalogue and how a language is added.

## About this documentation

The wiki is generated from the folder `docs/wiki/` of the repository and is published from there (see `docs/wiki/README.md`). Edit the files in the repository, not on the wiki. When a page and the program disagree, the program is right: please open an issue. Features that the developers have not been able to check on real devices or with real accounts are marked as such on their pages.

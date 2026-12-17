# Contributing to qinqin

Thank you for helping. This page is the short version; [Development](docs/wiki/Development.md) on the wiki has the
detail (running from a checkout, the checks, CI, the end-to-end tests).

Everyone taking part follows the [Code of Conduct](CODE_OF_CONDUCT.md). Bugs, feature ideas and dictionary or data
problems each have an issue form; security problems go to private reporting, never a public issue
([SECURITY.md](SECURITY.md)).

## Setting up

Node 26 (`.nvmrc`; the `engines` field of each `package.json` says the same) and the Go of `server/go.mod`. Then:

```sh
make install      # npm ci in apps/web, apps/android and scripts/fonts
make help         # the other targets
```

While iterating, `make quick` runs only the tests of what you changed against `origin/develop`; it is not a
replacement for the checks below.

## Before you open a pull request

```sh
make format       # Prettier on the web app, the add-on and the Android shell
make test         # script tests, web, Android and font pack tests, go test
make test-race    # go test with the race detector (CI runs it nightly)
make lint         # seed archives, lint-web (type checks, ESLint, Prettier check) and lint-go (go vet, gofmt, golangci-lint)
make docs-check   # sources, generated API pages, the schema page, the repository guard tests
make build        # the web app and the browser add-on
make e2e          # the browser end-to-end suite (needs Chromium: see Development)
```

Each target runs the commands CI runs ([Development](docs/wiki/Development.md#the-makefile)); CI runs them all on
your pull request anyway.

## Translations

You do not need git to translate or review the interface: qinqin's project on
[Weblate](https://hosted.weblate.org/projects/qinqin/) (being set up; until it is open, a pull request works too)
works in the browser and sends its changes as pull requests.
[Translating qinqin](docs/wiki/Translating-qinqin.md) explains the message format, the glossaries in `docs/i18n/` and
how a checked string is recorded.

## Branches

qinqin follows git-flow ([`docs/git-flow.md`](docs/git-flow.md),
[Branches and releases](docs/wiki/Development.md#branches-and-releases)):

- Branch from `develop` (`feature/<name>`) and open the pull request into `develop`. Pull requests are merged with
  merge commits only, never squashed or rebased.
- Releases are cut from `main` through a `release/<version>` branch and tagged `vX.Y.Z`; the
  [release checklist](docs/release-checklist.md) is walked through before every tag.
- Release notes go into [`docs/releases/NEXT.md`](docs/releases/NEXT.md) as you go; they move into
  `docs/releases/vX.Y.Z.md` when the release is cut ([`CHANGELOG.md`](CHANGELOG.md)).

## Contracts

The rules every client must implement alike live in [`docs/contracts/`](docs/contracts/README.md) with their JSON
fixtures. A change a client must follow bumps `ContractVersion` (`server/internal/api/version.go`) and gets an
entry in [`docs/contracts/CHANGELOG.md`](docs/contracts/CHANGELOG.md), newest first. A fixture is changed only after
re-deriving its value from its source of truth, never to match an implementation.

## Data and licences

Code is MIT, project content CC BY 4.0 ([`LICENSING.md`](LICENSING.md)). New data needs a clear licence and an entry
in [`docs/sources.md`](docs/sources.md); data with an unclear or restrictive licence stays local and is never
committed.

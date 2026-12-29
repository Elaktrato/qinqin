# AGENTS.md

How to work in this repository as a coding agent. It is a map, not the rules themselves: every line points at the
file that holds the rule. When this file and the file it points at disagree, the other file wins; fix this one.

## What qinqin is

A self-hosted language learning app (Chinese, Japanese, ...): a Go server (`server/`, SQLite, one static binary that
embeds the web app), a SvelteKit SPA (`apps/web/`), a Capacitor Android shell (`apps/android/`), a browser add-on
(`apps/extension/`), data tooling (`scripts/`, `server/tools/`) and data packs (`plugins/`).
Start with [Architecture overview](docs/wiki/Architecture-overview.md) and [Project layout](docs/wiki/Project-layout.md).

## Commands

Node 26 (`.nvmrc`) and the Go of `server/go.mod`. All targets run what CI runs ([Makefile](Makefile)):

```sh
make install      # make data, then npm ci in apps/web, apps/android, scripts/fonts (once)
make data         # download and check the remote packs (dictionaries, sentences...; not in git, #421)
make test         # script tests, web, Android, font pack, go test
make test-race    # go test -race (CI runs it nightly, race.yml; slow)
make lint         # seed archives, lint-web and lint-go
make lint-web     # type checks (svelte-check, tsc), ESLint, Prettier check (web, add-on, Android)
make lint-go      # go mod verify, go vet, gofmt -l, golangci-lint (server/.golangci.yml)
make format       # Prettier writes the web app, the add-on and the Android shell
make docs-check   # sources, generated API pages, schema page, repository guard tests
make build        # web app + browser add-on
make e2e          # Playwright suite; E2E_ARGS=study runs one spec (needs Chromium)
```

Faster loops while iterating:

```sh
make quick                                             # only the tests of what changed against origin/develop
cd apps/web && npx vitest run src/lib/<folder>        # one web folder
cd apps/web && npx vitest related src/lib/<file>.ts    # tests touching a file
cd server && go test ./internal/<pkg>/...              # one Go package
node --test scripts/<name>.test.mjs                    # one script test
```

Run `make lint` and `make test` before you call a change done. Never run two web builds in one worktree at once
(they clobber `.svelte-kit`). Test-only switches and the slow opt-in tests: [Development › Gates](docs/wiki/Development.md#gates).

## Rules that bite

- **Architecture records** in [`docs/architecture/`](docs/architecture/README.md) are binding; read the one that
  covers what you change. Most are enforced by guard tests, so breaking one fails `make test`:
  - [0003](docs/architecture/0003-domain-packages-own-their-sql.md): SQL lives in domain packages, not in `internal/api`.
  - [0004](docs/architecture/0004-web-folder-rules.md): where web code goes (`lib/ui`, feature folders, logic-only folders); `apps/web/tests/repo/folderRules.test.ts`.
  - [0005](docs/architecture/0005-test-conventions.md): Go tests use `dbtest.Open(t)`; web tests use `lib/testing/context.ts`; no wall-clock assertions.
  - [0007](docs/architecture/0007-browser-end-to-end-tests.md): e2e has no fixed sleeps and no retries.
  - [0009](docs/architecture/0009-web-state-model.md): no `svelte/store`, no module-level state; `useApp()` / `useSession()`.
- **Formatting and lint** (#410): run `make format` before committing; `make lint` fails on Prettier, ESLint
  (`apps/web/eslint.config.js`), `gofmt` and golangci-lint (`server/.golangci.yml`) findings. Fix the finding; never
  add a disable or `nolint` comment to get to green.
- **File size**: a non-test source file stays at or under 800 lines (`apps/web/tests/repo/fileSize.test.ts`). The
  files over it are in `fileSize.allow.json` beside it; they may not grow, and a split lowers their ceiling.
- **Contracts**: [`docs/contracts/`](docs/contracts/README.md) holds the JSON fixtures Go and web must both pass. A
  fixture is changed only after re-deriving the value from its source of truth, never to match an implementation. A
  client-visible change bumps `ContractVersion` (`server/internal/api/version.go`) and adds an entry to
  `docs/contracts/CHANGELOG.md`.
- **Adding a route, a feature or a language**: follow the checklists in
  [Development › When you add a route](docs/wiki/Development.md#when-you-add-a-route) (route table, regenerated
  fixtures, service-worker cache decision, API docs) and
  [› When you add a feature or a language](docs/wiki/Development.md#when-you-add-a-feature-or-a-language).
- **API types and docs** (#458): after changing a route, a handler's doc comment, answer or body, run `go run ./tools/apitypes`
  from `server/` (it also writes `docs/api/openapi.json` and fails on a handler without a doc comment saying what the
  route does), then `node scripts/gen-api-docs.mjs` (the wiki's API pages); a
  web `api()` call names its route (`api<T, 'GET /api/x'>`) so the type check holds `T` to the Go answer
  ([Development › When you add a route](docs/wiki/Development.md#when-you-add-a-route)).
- **Migrations**: after adding one under `server/internal/db/migrations`, run `go run ./tools/schemadoc` from
  `server/` (CI checks the schema page).
- **i18n**: no hardcoded UI strings (`apps/web/src/lib/i18n/hardcoded.test.ts`). A new key `<area>.x.y` goes into
  `en/<area>.json`, `de/<area>.json`, `ja/<area>.json`, `zh-Hans/<area>.json`, `es/<area>.json`, `hr/<area>.json`, `ko/<area>.json`, `lt/<area>.json`, `ms/<area>.json`, `zh-Hant/<area>.json`, `fr/<area>.json`, `it/<area>.json`, `pt/<area>.json` and `ru/<area>.json` under `apps/web/src/lib/i18n/messages/` (one file per key
  area, keys written in full; a note into `notes/<area>.json`); the catalogue and lint tests there say what else.
  Node tools read a whole language with `apps/web/scripts/catalogue.mjs`.
- **Data and licences**: new data needs a clear licence and an entry in `docs/sources.md`. Data with an unclear or
  restrictive licence is fetched locally, gitignored and never committed ([LICENSING.md](LICENSING.md)).
- **CI supply chain** (`scripts/workflows.test.mjs`): actions pinned to a full SHA with a `# vX` comment, `permissions:`
  and `timeout-minutes:` on every job, no `${{ }}` inside `run:` (pass values through `env:`), `npm ci` only.
- **Docs move with code**: the wiki (`docs/wiki/`) is checked by repository tests (sidebar, links, generated API
  pages). When you change behaviour a wiki page describes, update the page in the same change.

## Branches, commits, releases

git-flow ([docs/git-flow.md](docs/git-flow.md), [CONTRIBUTING.md](CONTRIBUTING.md)): branch `feature/<name>` from
`develop`, open the PR into `develop`, merge commits only (no squash, no rebase). `main` is releases only. User-facing
changes get a line in [`docs/releases/NEXT.md`](docs/releases/NEXT.md). Commit messages follow the existing style:
`type(scope): what changed` (`fix(theme): ...`, `test(screenshots): ...`).

## What to ignore

- `docs/superpowers/` holds the plans, specs and handoffs of past work. It is history, not current truth: do not
  follow a plan found there unless an issue points you to it, and check any claim against the code. The root `.ignore`
  keeps it out of ripgrep-based search ([its README](docs/superpowers/README.md)).
- `plugins/data-*` and `plugins/upstream/` (gitignored) are local data; they may be missing. The remote packs in
  `plugins/data` (the ones `plugins/data/remote-packs.tsv` pins) are gitignored too: `make data` fetches them, and
  new large upstream data becomes a remote pack, never a git file (`scripts/remote-packs.test.mjs`).
- Generated files say so in a header or in the contracts README; regenerate them, never edit them by hand.

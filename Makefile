# The checks and builds of docs/wiki/Development.md in one place. Each target runs the commands CI runs
# (.github/workflows/build.yml); nothing here adds a check of its own. Run `make install` once (it is `npm ci` in
# each npm directory, as CI does). Node 26 (.nvmrc) and the Go of server/go.mod.

.PHONY: help install data test test-race quick lint lint-web lint-go format format-check docs-check e2e build speech-engine

help:
	@echo "make install     make data, then npm ci in apps/web, apps/android and scripts/fonts"
	@echo "make data        download and check the remote packs plugins/data/remote-packs.tsv pins (test and lint run it)"
	@echo "make test        the script tests, the web, Android and font pack tests, go test"
	@echo "make test-race   go test with the race detector (CI runs it nightly, race.yml)"
	@echo "make quick       only the tests of what changed against origin/develop (not a CI gate)"
	@echo "make lint        the seed archives, lint-web and lint-go"
	@echo "make lint-web    type checks, ESLint and the Prettier check of the web app, the add-on and the Android shell"
	@echo "make lint-go     go mod verify, go vet, the gofmt check and golangci-lint"
	@echo "make format      Prettier writes the web app, the add-on and the Android shell (format-check only checks)"
	@echo "make docs-check  sources, the generated API pages, the schema page and the repository guard tests"
	@echo "make e2e         the browser end-to-end suite (Playwright, Chromium; installs nothing)"
	@echo "make build       the web app and the browser add-on (dist/addon)"
	@echo "make speech-engine  the natural voice's speech engine (speech-engine/target/release/qinqin-speech)"

install: data
	cd apps/web && npm ci
	cd apps/android && npm ci
	npm --prefix scripts/fonts ci

# The large bundled packs (dictionaries, sentences, frequency, pitch, components) are not in git but zips on `data-*`
# releases, pinned in plugins/data/remote-packs.tsv (#421): this downloads the missing or outdated ones into
# plugins/data and checks each by size and SHA-256. A pack already in place is kept, so a second run costs a second
# and no network. The tests, the seed and the archive check read them.
data:
	cd server && go run ./tools/datapacks fetch

test: data
	node --test scripts/*.test.mjs
	cd apps/web && npm test
	cd apps/android && npm test
	node --test scripts/prepare-font-pack.test.mjs scripts/fonts/cyrillic.test.mjs scripts/fonts/ipa.test.mjs
	cd server && go test ./...

# The fast local loop (#477), not a CI gate: vitest related for the changed web files, go vet and go test for the
# packages with a changed .go file, node --test for the changed script tests (scripts/quick.sh says what it skips).
quick: data
	scripts/quick.sh

# The race detector (#410): every Go test with -race. CI runs it nightly (race.yml), not on every pull request. Under -race
# the SQLite engine (modernc.org/sqlite, pure Go) is instrumented too, so the test binaries that import whole
# dictionaries take far longer than go test's default 10 minutes: internal/offlinedict's size test of the real
# CC-CEDICT, JMdict and KANJIDIC2 about 36 minutes on CI's 4 cores, internal/api about 28. The race run has a budget of
# its own, which only stops a hung binary; plain `go test` (make test) keeps the default.
test-race: data
	cd server && go test -race -timeout 60m ./...

lint: data lint-web lint-go
	scripts/check-archives.sh

# Type checks (apps/web's `npm run check` covers the web app, its service worker and e2e suite, and the add-on through
# apps/extension/tsconfig.json; apps/android's its own), ESLint (apps/web/eslint.config.js; the add-on through
# apps/extension/eslint.config.mjs; the Android shell's own apps/android/eslint.config.mjs) with no warnings allowed,
# and the Prettier check (#410).
lint-web: format-check
	cd apps/web && npm run check
	cd apps/android && npm run check
	apps/web/node_modules/.bin/eslint --max-warnings 0 apps/web apps/extension
	cd apps/android && node_modules/.bin/eslint --max-warnings 0 .

# The Go checks (#410): go vet, gofmt (the toolchain's own, from go.mod) and golangci-lint at the pinned version with
# server/.golangci.yml (errcheck, ineffassign, staticcheck, unused). golangci-lint is built with go.mod's toolchain,
# which it must be to read this module; `go run` fetches it through the module proxy, checked against the checksum
# database, and never adds it to go.mod.
GOLANGCI_LINT_VERSION := v2.15.0
lint-go:
	cd server && go mod verify
	cd server && go vet ./...
	cd server && unformatted=$$("$$(go env GOROOT)/bin/gofmt" -l .) && \
		if [ -n "$$unformatted" ]; then echo "gofmt would change:"; echo "$$unformatted"; exit 1; fi
	cd server && GOTOOLCHAIN=$$(go env GOVERSION) \
		go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION) run ./...

# Prettier (#410) with /.prettierrc.json and /.prettierignore, from the repository root: apps/web's install formats
# the web app and the add-on (with prettier-plugin-svelte, apps/web/prettier.config.js), apps/android's the Android
# shell. Run `make format` before committing; `make format-check` is what `make lint` and CI run.
format:
	apps/web/node_modules/.bin/prettier --write --log-level warn apps/web apps/extension
	apps/android/node_modules/.bin/prettier --write --log-level warn apps/android

format-check:
	apps/web/node_modules/.bin/prettier --check --log-level warn apps/web apps/extension
	apps/android/node_modules/.bin/prettier --check --log-level warn apps/android

docs-check: data
	node scripts/check-sources.mjs
	node scripts/gen-api-docs.mjs --check
	cd server && go run ./tools/schemadoc --check
	cd server && go run ./tools/apitypes --check
	cd apps/web && npx vitest run tests/repo/

# As CI's e2e job runs it: the web build, then the suite reusing that build. Chromium must be installed
# (`cd apps/web && npx playwright install chromium`). E2E_ARGS goes to Playwright: CI runs one shard per runner
# (`make e2e E2E_ARGS=--shard=1/3`); `make e2e E2E_ARGS=study` runs one spec file.
E2E_ARGS ?=
e2e:
	cd apps/web && npm run build
	cd apps/web && QINQIN_E2E_REUSE_BUILD=1 npm run e2e -- $(E2E_ARGS)

build:
	cd apps/web && npm run build
	node scripts/build-extension.mjs --out dist/addon

# The speech engine for the natural voice, outside Docker (the image builds it in its `speech` stage). It needs Rust
# 1.100.1 (speech-engine/rust-toolchain.toml; with rustup it is installed on first use) and, to run, a system ONNX
# Runtime 1.30 (Alpine: `apk add onnxruntime`; elsewhere set ORT_DYLIB_PATH to the library). Point
# QINQIN_SPEECH_ENGINE at the binary. As CI's speech-engine workflow builds it.
speech-engine:
	cd speech-engine && cargo build --locked --release

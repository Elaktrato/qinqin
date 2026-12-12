# The checks and builds of docs/wiki/Development.md in one place. Each target runs the commands CI runs
# (.github/workflows/build.yml); nothing here adds a check of its own. Run `make install` once (it is `npm ci` in
# each npm directory, as CI does). Node 26 (.nvmrc) and the Go of server/go.mod.

.PHONY: help install test quick lint docs-check e2e build speech-engine

help:
	@echo "make install     npm ci in apps/web, apps/android and scripts/fonts"
	@echo "make test        the script tests, the web, Android and font pack tests, go test"
	@echo "make quick       only the tests of what changed against origin/develop (not a CI gate)"
	@echo "make lint        the seed archives, the web and Android type checks, go mod verify and go vet"
	@echo "make docs-check  sources, the generated API pages, the schema page and the repository guard tests"
	@echo "make e2e         the browser end-to-end suite (Playwright, Chromium; installs nothing)"
	@echo "make build       the web app and the browser add-on (dist/addon)"
	@echo "make speech-engine  the natural voice's speech engine (speech-engine/target/release/qinqin-speech)"

install:
	cd apps/web && npm ci
	cd apps/android && npm ci
	npm --prefix scripts/fonts ci

test:
	node --test scripts/*.test.mjs
	cd apps/web && npm test
	cd apps/android && npm test
	node --test scripts/prepare-font-pack.test.mjs
	cd server && go test ./...

# The fast local loop (#477), not a CI gate: vitest related for the changed web files, go vet and go test for the
# packages with a changed .go file, node --test for the changed script tests (scripts/quick.sh says what it skips).
quick:
	scripts/quick.sh

lint:
	scripts/check-archives.sh
	cd apps/web && npm run check
	cd apps/android && npm run check
	cd server && go mod verify
	cd server && go vet ./...

docs-check:
	node scripts/check-sources.mjs
	node scripts/gen-api-docs.mjs --check
	cd server && go run ./tools/schemadoc --check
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

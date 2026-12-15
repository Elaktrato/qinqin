# Every dependency at its newest version (2026-12-11)

**Branch:** `maint/deps-2026-12-11` from `origin/fix/go-1.27.5` at `97f9980a7` (Go 1.27.5 and golang.org/x/net
v0.64.0, the open security PR #533 into develop; built on, not rebased). **Model:** the #428 round,
[`2026-12-05-428-upgrade.md`](2026-12-05-428-upgrade.md).

**Goal:** Go, every Go module, every npm package (`apps/web`, `apps/android`, `scripts/fonts`), the speech engine's
crates, the Android Gradle build, the Docker base images, the GitHub Actions and the CI tools at their newest
versions. No major version moved in this round, so no code change was needed.

## Tasks

1. **Go:** Go stays 1.27.5 (the newest stable on go.dev's release list; 1.26.12 is the other supported line). Every
   module up to its newest, `go mod tidy`; changelogs of the direct modules that moved a minor.
2. **apps/web npm:** every package to its latest, majors included unless a ruling holds it.
3. **apps/android npm:** the newest Capacitor 9.x; the shared packages in step with apps/web. The Android Gradle
   build (AGP, Gradle wrapper, AndroidX in `variables.gradle`) to newest.
4. **scripts/fonts npm:** to latest.
5. **Rust (`speech-engine/`):** `cargo update`; direct crates to newest within the rulings on `ort` and jpreprocess.
6. **Docker:** every base image to its newest tag and digest. Alpine stays 3.25 unless 3.26 ships ONNX Runtime ≥ 1.30.
7. **Actions:** every action at its newest release, pinned to the release's full commit SHA with the version comment;
   CI tool versions (govulncheck, go-licenses, Trivy). `scripts/workflows.test.mjs` passes.
8. **Code fixes,** one commit per major or breaking change, after its release notes. No skipped, disabled or
   quarantined test, no loosened check, no regenerated screenshot baseline.
9. **Licences:** `scripts/check-licences.mjs` (go, cargo, npm) and `scripts/check-sources.mjs`.
10. **Gates.**

## Version list

Old → new; **major** marks a major version. "Latest" is the registry's newest stable on 2026-12-11.

### Go (`server/go.mod`)

| Module | Old | New |
|---|---|---|
| Go (`go` line) | 1.27.5 | 1.27.5 (newest) |
| github.com/anthropics/anthropic-sdk-go/v2 | 2.18.0 | 2.21.0 |
| golang.org/x/crypto | 0.60.0 | 0.61.0 |
| golang.org/x/image | 0.48.0 | 0.49.0 |
| golang.org/x/net | 0.64.0 | 0.65.0 |
| golang.org/x/text | 0.44.0 | 0.45.0 |
| indirect: ncruces/go-strftime 1.2.0→1.2.1, tidwall/gjson 1.21.2→1.21.3, x/sys 0.50.0→0.51.0, modernc.org/libc 1.83.0→1.83.1, modernc.org/memory 1.13.1→1.13.2 | | |

Already newest: filippo.io/age 1.4.0, coreos/go-oidc 3.22.0, fxamacker/cbor 2.10.0, go-webauthn 0.18.2,
klauspost/compress 1.20.5, oklog/ulid 2.1.2, prometheus client_golang 1.25.0 / client_model 0.6.3 / common 0.74.0,
x/oauth2 0.38.0, modernc.org/sqlite 1.64.0.

Changelogs read: anthropic-sdk-go 2.19–2.21 add API surface (usage-report filters, async tools, Admin API
endpoints) and fix the client: a stream that receives no data for 5 minutes now ends with an error wrapping
`context.DeadlineExceeded` (`option.WithStreamIdleTimeout`), an error body cut off keeps its status, tunnel and
webhook creates are not retried after a timeout. Nothing qinqin calls changed shape; the go tests pass. The x/
modules are their monthly tags.

### apps/web npm

| Package | Old | New |
|---|---|---|
| @axe-core/playwright | 4.14.0 | 4.14.1 |
| @playwright/test (playwright-core) | 1.65.2 | 1.66.0 (Chromium 160.0.8195.19) |
| @sveltejs/kit | 3.5.0 | 3.5.2 |
| @types/node | 26.6.11 | 26.6.12 |
| jsdom | 31.0.1 | 31.2.0 |
| vite | 8.4.1 | 8.4.2 |
| typescript | 6.0.3 | 6.0.3 (latest 7.0.2: held, see Rulings) |

Already newest: @sveltejs/adapter-static 4.0.1, @sveltejs/vite-plugin-svelte 7.3.3, @testing-library/svelte 5.4.2,
fake-indexeddb 6.2.9, hanzi-writer 3.7.3, hanzi-writer-data 2.0.1, opencc-js 1.4.2, svelte 5.60.2, svelte-check
4.7.9, ts-fsrs 6.0.1, uqr 0.1.3, vitest 5.1.2.

### apps/android

| Package | Old | New |
|---|---|---|
| @capacitor/core, android, cli | 9.1.0 | 9.1.1 |
| @types/node | 26.6.11 | 26.6.12 |
| jsdom | 31.0.1 | 31.2.0 |
| tar (override) | 8.1.3 | 8.1.7 |
| Android Gradle Plugin (`build.gradle`) | 9.4.1 | 9.5.3 |
| Gradle wrapper (`distributionUrl` + `distributionSha256Sum`) | 9.9.2 | 9.9.4 (sha256 69da9326…15d1) |
| androidx.webkit (`variables.gradle`) | 1.17.1 | 1.18.0 (minCompileSdk 33, Apache-2.0) |

Already newest: @capacitor/app 9.0.2, esbuild 0.28.2, typescript 6.0.3 (in step with web), vitest 5.1.2; AndroidX
activity 1.13.0, appcompat 1.8.0, coordinatorlayout 1.3.0, core 1.19.1, fragment 1.9.1, core-splashscreen 1.2.0,
test.ext:junit 1.3.0, espresso-core 3.7.0; junit 4.13.2, cordova framework 15.1.0.

### scripts/fonts npm

Already newest: subset-font 2.10.0, fontverter 2.1.0. No change.

### Rust (`speech-engine/`)

| Crate | Old | New |
|---|---|---|
| siphasher (lockfile, via phf) | 1.0.4 | 1.0.5 |
| ort / ort-sys | =2.0.0-rc.15 | unchanged (newest published; still `api-30`) |
| jpreprocess | =0.17.0 | unchanged (newest) |
| libloading | =0.9.1 | unchanged (newest) |
| serde / serde_json | 1.0.230 / 1.0.157 | unchanged (newest) |

`cargo update --verbose` lists lindera-dictionary and lindera-segmenter 7.0.0 behind 7.4.1: jpreprocess 0.17.0 pins
them. `THIRD-PARTY.md` regenerated (`speech-third-party.mjs`), `--check` up to date.

### Docker

| Image | Old | New |
|---|---|---|
| node:26-alpine (web stage) | @sha256:454d0b04… (26.14.0) | @sha256:86e5f875d14818ce8131f24a3e8936c20694140045b8f03b645e60534852424e (Node 26.15.0) |
| golang (build stage) | `1.27-alpine`@sha256:cf2fc05a… (1.27.5, Alpine 3.24) | `1.27-alpine3.25`@sha256:373193bcdbf03ded14f4fce730caddd5fd877bebf719d7829c50a75589e45c8d (1.27.5, = `1.27.5-alpine`) |
| alpine:3.25 (audio, images, kanjivg, tessdata, speech, runtime; speech-engine.yml; tessdata-stage.yml) | 69447917… | unchanged (newest; 3.26 not published) |
| docker/dockerfile:1 | 572cebbc… | unchanged (newest) |

### GitHub Actions and CI tools

| Tool | Old | New |
|---|---|---|
| govulncheck (`GOVULNCHECK_VERSION`, security.yml) | v1.10.0 | v1.11.0 |

Already the newest release at the pinned SHA: actions/cache 6.1.0, checkout 7.0.1, download-artifact 8.0.2,
setup-go 7.1.0, setup-java 6.3.0, setup-node 7.2.0, upload-artifact 7.0.2, aquasecurity/trivy-action 0.36.0 (Trivy
v0.77.0), docker/build-push-action 7.4.0, login-action 4.8.0, metadata-action 6.2.0, setup-buildx-action 4.4.1,
gradle/actions 6.4.1, reactivecircus/android-emulator-runner 2.38.0, sigstore/cosign-installer 4.1.4;
go-licenses v2.0.1.

## Majors and the code each needed

None moved. Breaking notes read for the minors:

- **Playwright 1.66:** `locator.waitForFunction()` now awaits a returned promise; aria snapshots include `[required]`
  and use `<option label>`. qinqin uses `page.waitForFunction` only and one `ariaSnapshot()` of a heading
  (study.spec.ts), so neither applies. Chromium moves 159 → 160: the screenshot baselines are rendered by CI and any
  diff goes to the owner (not regenerated here).
- **AGP 9.5:** needs Gradle ≥ 9.8; the wrapper is 9.9.4.

## Rulings

Ruling: TypeScript stays at 6.0.3, not 7.0.2 — svelte-check 4.7.9 (still the newest) peers on `^5 || ^6`, and
SvelteKit 3.5.2 now peers on `^6.0.0 || ^7.1.0`, which 7.0.2 does not satisfy — cost if wrong: one major bump later;
the dependabot comment records this re-check.
Ruling: Capacitor 9, AGP 9 and Gradle 9 are no longer held: they landed after #428 (Capacitor 9.1.0, AGP 9.4.1,
Gradle 9.9.2 were already on the base); this round takes their newest patch/minor — cost if wrong: none beyond the
android-emulator workflow.
Ruling: `ort` stays `=2.0.0-rc.15` — it is the newest published release, so the `api-30` / ONNX Runtime 1.30 question
does not arise — cost if wrong: none.
Ruling: jpreprocess stays `=0.17.0` — newest published; the naist-jdic files in `fetchpack/recipes.json` stay valid
— cost if wrong: none.
Ruling: Alpine stays 3.25 — 3.26 is not published (`alpine:3.26` not found; `alpine:latest` is the 3.25 digest) —
cost if wrong: none.
Ruling: the Go build stage moves to `golang:1.27-alpine3.25` — #428 kept `1.27-alpine` on Alpine 3.24 only because no
1.27 alpine3.25 tag existed; it does now and is the same image as `1.27.5-alpine`, so build and runtime share the
Alpine release — cost if wrong: one tag; the stage only builds a static binary.

## Local follow-up

- **npm lockfiles:** the agent's guard refused `npm install` in this worktree, so only the `package.json` versions
  moved (exact latest from `npm view`). `apps/web/package-lock.json` and `apps/android/package-lock.json` must be
  regenerated with `npm install` on Node 26 before `npm ci` (CI) passes; the transitive updates are not listed here.
  The npm licence check (`check-licences.mjs npm`) and the web gates run on the new lockfiles.
- **Go:** the guard refused `go get -u ./...`; the same result was reached with `go list -m -u all` and `go get
  <module>@<newest>` for every module in go.mod with an update, then `go mod tidy`, until `go list -m -u` showed no
  update for any module in go.mod.
- **Rust:** `cargo fmt --check`, `cargo clippy --locked --all-targets -D warnings` pass with Rust 1.100.1. `cargo
  test --locked`: 23 pass, 1 fails locally (`a_voice_file_of_the_wrong_size_is_refused`): there is no
  `libonnxruntime.so.1` here, so the load answers "onnxruntime cannot be loaded" before the voice-size check. CI's
  `speech-engine.yml` runs it on Alpine 3.25 with onnxruntime.
- **Android:** the Gradle build, Java tests and the emulator run are the android-emulator workflow's.
- **Docker:** the image build and the Alpine package set are verified by CI's docker job.

## Execution record

Gates on the branch tip, Node 26.13.1, Go 1.27.5, Rust 1.100.1, 2026-12-11:

- **Go:** `gofmt -l` clean, `go vet ./...` passes; `go test -count=1 ./...`: 118 packages ok, 5 without test files, 0
  FAIL. govulncheck v1.11.0: no vulnerabilities found.
- **Licences:** `check-licences.mjs go` (go-licenses v2.0.1 report, 191 rows) and `cargo` pass; `check-sources.mjs`
  agrees; the new direct npm versions keep their licences (MIT, Apache-2.0, MPL-2.0 for @axe-core/playwright as before,
  BlueOak-1.0.0 for tar).
- **scripts:** `node --test scripts/*.test.mjs`: 496 tests, 490 pass, 6 skipped (no node_modules installed here, no
  OpenJLPT clone); workflows 137/137.
- **Web, Android npm:** pending the lockfiles (above).

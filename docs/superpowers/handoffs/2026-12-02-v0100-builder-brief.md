# Builder brief: qinqin v0.10.0 (read completely)

Project: qinqin (Go server `server/`, SvelteKit web `apps/web/`, Android shell `apps/android/`, contracts
`docs/contracts/`, wiki `docs/wiki/`). Integration branch `feature/v0.10.0` (PR #371 → develop).

## Read first
1. `docs/superpowers/handoffs/2026-11-30-v0100-progress.md`, especially **Lessons** (binding).
2. `docs/superpowers/plans/2026-11-27-v0.10.0-plan.md` (your issue's row in §3, the §5 local follow-up list).
3. `docs/superpowers/handoffs/2026-11-29-v090.md` §8 (the builder rules).
4. Your issue and ALL its comments: `gh api repos/Elaktrato/qinqin/issues/N` and `.../issues/N/comments`. The
   "Owner decisions" comments override the issue body.
5. Recent plans in `docs/superpowers/plans/2026-11-30-*.md` for the current patterns (routes, contracts, i18n review).

## Your branch
You get a worktree and a branch from `feature/v0.10.0`. Work only there. Never push, merge, tag, touch main/develop
or the integration branch, and never write to GitHub. Never run the `qinqin` binary from a repository root; use a
scratch directory. Write logs and scripts only to the scratchpad, under names that start with your issue number
(e.g. `308-gates.sh`). **Never touch `orchestrator-*` files.** Never use `git stash`: it is shared by every worktree.

## Per issue
- **Plan first** in `docs/superpowers/plans/<today>-<issue>-<slug>.md`: what, tasks, Rulings
  (`Ruling: <what> — <why> — <cost if wrong>`), the Local follow-up and an Execution record. Commit it first.
- **Test-first** for logic: see the test fail, then pass. Record honestly where you didn't.
- **Commits:** one per task, conventional. Every commit message ends with a blank line and exactly:
  `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`
  `Claude-Session: https://claude.ai/code/session_017FfpWXxtrdERUJ2oTiG7Fa`
  No model names anywhere else.
- **Shared rules** go in `docs/contracts/<area>/`, with a README, fixtures decoded by Go and web tests, a ContractVersion
  bump (`server/internal/api/version.go`, `docs/contracts/version/version.json`) and a CHANGELOG entry at the top. Use
  the contract number and migration number your prompt gives you; the orchestrator reconciles them on merge.
- **New routes:** a `route{}` row, access, a token rule (`noTok` by default), an owner (#323's sixth field `own…`;
  object and workspace routes also need a probe in `authzProbes`, `authz_matrix_test.go`; regenerate
  `docs/contracts/auth/permissions.json` with `UPDATE_PERMISSIONS_FIXTURE=1`), 401 and two-user isolation tests,
  `UPDATE_ROUTES_FIXTURE=1`, the service-worker caching decision, and `node scripts/gen-api-docs.mjs`.
- **Stored data:** every new table gets a storage group in `server/internal/storage/tables.go` (#310's
  `TestEveryTableIsClassified`); a delete rule, account delete, the deletion preview and backup coverage. Migrations are frozen
  once on develop.
- **Web:** state per record 0009 and errors per record 0001; components stay thin.
  - Phone first: 360 px with no sideways scroll; add new paths to `apps/web/e2e/tests/phone-width.spec.ts`.
  - Hidden romanisation through `useRomanisation()`.
  - It must work in the Android WebView shell.
- **Every new UI string** goes into `en.json`, `de.json` (natural German, du) and `ja.json` (natural Japanese, です/ます,
  no あなた, no spaces around placeholders), with notes in `notes.json` (`apps/web/src/lib/i18n/messages/`). Follow
  the glossaries `docs/i18n/{de,ja}/GLOSSARY.md`.
  - **No teacher reviews from 2026-12-02 (owner decision, budget).** Don't run `claude -p` reviewers. Check your
    strings against the glossaries yourself, and list every new or changed key in your plan under "i18n: not reviewed"
    for #376.
- **Content** (texts, prompts, data) is reviewed the same way, and licensing comes first: CC BY-SA 4.0 or more
  permissive with notices. What the project writes is CC BY 4.0. Unclear-licence data is never bundled.
- **CI/Docker** (#327): any workflow, action or base image you add follows `scripts/workflows.test.mjs` (actions pinned by SHA,
  `permissions:` and `timeout-minutes:` per job, `persist-credentials: false`, no `${{ }}` inside `run:`, images by digest).
- Keep `docs/wiki/` accurate and add a line to `docs/releases/NEXT.md`.

## Environment (cloud container)
- **Go:** `cd <wt>/server && flock /tmp/qinqin-go.lock env -u HTTPS_PROXY -u HTTP_PROXY -u https_proxy -u http_proxy -u NO_PROXY -u no_proxy GOTOOLCHAIN=auto GOFLAGS=-buildvcs=false sh -c 'gofmt -l . ; go vet ./... && go test -count=1 -p 2 ./...'`
  - Known environment-only failure: `internal/ai` `TestHostnameResolvingToEmbeddedFormIsRefused` (no IPv6).
    Anything else failing is real.
- **Node 26:** `export PATH=/home/user/qq-tools/node-v26.13.1-linux-x64/bin:$PATH`, then `npm --prefix apps/web ci`
  once per worktree.
- **Web gates:** `npm run check` (0 errors), `npm run build`, `npx vitest run`, `npm run e2e -- --trace off`.
  - Run the full vitest and e2e under `flock /tmp/qinqin-web.lock`, sequentially, never both at once.
  - Use the pre-installed Playwright Chromium. Never run `playwright install`.
- **Repo-root gates:** `node --test scripts/*.test.mjs`, `node scripts/gen-api-docs.mjs --check`,
  `node scripts/check-sources.mjs`, and `git grep -n '^<<<<<<< '` must be empty.
- **Not available here:** Android SDK, emulator, Docker daemon, real AI keys, phone, open network (package registries
  and GitHub only). Never fake a step: what needs the owner goes in your plan's Local follow-up. Test against fakes
  and local test servers.
- **Disk:** if it fills, run `go clean -cache` under the Go lock.

## Report back
Commits (oldest first), what you built, Rulings, gates with real numbers, the i18n review summary, the Local
follow-up, and honestly what was not verified or not test-first. Keep it compact.

## Re-merges (from 2026-12-02, faster merging)
When the orchestrator asks you to merge the integration branch into your branch, resolve conflicts and then run only:
Go (`gofmt -l`, `go vet`, `go test` for the packages you touched plus `internal/api`), `npm run check`, `npm run build`,
vitest for your own folders, and e2e for your own specs only (`npx playwright test <your specs>`, under the web lock).
Do NOT run the full vitest or full e2e after a re-merge: the orchestrator runs one full gate per merged batch.

## Orchestrator gate script used in the 2026-12 cloud run (for reference; paths are that container's)

```sh
#!/usr/bin/env bash
# Orchestrator gates for feature/v0.10.0 (main checkout only). Builders never touch this file.
# Usage: orchestrator-gates-v0100.sh [push]   — runs every gate sequentially; pushes only if all pass and "push" given.
set -u
R=/home/user/qinqin
cd "$R" || exit 2
[ "$(git rev-parse --abbrev-ref HEAD)" = "feature/v0.10.0" ] || { echo "WRONG BRANCH"; exit 2; }
export PATH=/home/user/qq-tools/node-v26.13.1-linux-x64/bin:$PATH
fail=0
echo "== head $(git rev-parse --short HEAD)"
[ -z "$(git grep -n '^<<<<<<< ' HEAD)" ] || { echo "CONFLICT MARKERS"; fail=1; }
cl=$(grep -m1 -oE '\(contract [0-9]+\)' docs/contracts/CHANGELOG.md | grep -oE '[0-9]+'); vg=$(grep -oE 'ContractVersion = [0-9]+' server/internal/api/version.go | grep -oE '[0-9]+'); vj=$(grep -m1 -oE '"contract": [0-9]+' docs/contracts/version/version.json | grep -oE '[0-9]+')
echo "== contract changelog=$cl version.go=$vg version.json=$vj"; [ "$cl" = "$vg" ] && [ "$vg" = "$vj" ] || { echo "CONTRACT MISMATCH"; fail=1; }
( cd server && flock /tmp/qinqin-go.lock env -u HTTPS_PROXY -u HTTP_PROXY -u https_proxy -u http_proxy -u NO_PROXY -u no_proxy GOTOOLCHAIN=auto GOFLAGS=-buildvcs=false sh -c 'gofmt -l . ; go vet ./... && go test -count=1 -p 2 ./... 2>&1' ) > /tmp/orch-go.log 2>&1
gobad=$(grep -E "^--- FAIL" /tmp/orch-go.log | grep -v TestHostnameResolvingToEmbeddedFormIsRefused | wc -l); gofmtbad=$(grep -E "\.go$" /tmp/orch-go.log | grep -v "^\s" | head -3)
echo "== go: unexpected failures=$gobad ok_pkgs=$(grep -c '^ok' /tmp/orch-go.log) vet_build_err=$(grep -cE '^# |cannot|undefined:' /tmp/orch-go.log) gofmt=[$gofmtbad]"
grep -E "^--- FAIL|^FAIL|panic" /tmp/orch-go.log | grep -v TestHostnameResolvingToEmbeddedFormIsRefused | head -5
[ "$gobad" = 0 ] && [ -z "$gofmtbad" ] && [ "$(grep -cE '^# |undefined:' /tmp/orch-go.log)" = 0 ] || fail=1
node --test scripts/*.test.mjs > /tmp/orch-scripts.log 2>&1; echo "== scripts: $(grep -E '^ℹ (pass|fail)' /tmp/orch-scripts.log | tr '\n' ' ')"; grep -qE "^ℹ fail 0" /tmp/orch-scripts.log || fail=1
node scripts/gen-api-docs.mjs --check >/dev/null 2>&1 && echo "== api docs ok" || { echo "== API DOCS STALE"; fail=1; }
node scripts/check-sources.mjs >/tmp/orch-sources.log 2>&1 && echo "== check-sources ok" || { echo "== CHECK-SOURCES FAIL"; tail -3 /tmp/orch-sources.log; fail=1; }
cd apps/web
npm ci --silent >/tmp/orch-npm.log 2>&1 || { echo "== NPM CI FAIL"; fail=1; }
npm run check > /tmp/orch-check.log 2>&1; echo "== check: $(grep -E 'COMPLETED' /tmp/orch-check.log | tail -1 | cut -c15-80) $(grep -c 'error TS' /tmp/orch-check.log) TS errors"
grep -q " 0 ERRORS" /tmp/orch-check.log && ! grep -q "error TS" /tmp/orch-check.log || fail=1
npm run build > /tmp/orch-build.log 2>&1 && echo "== build ok" || { echo "== BUILD FAIL"; fail=1; }
[ $fail = 0 ] || { echo "STOP before vitest: fail=$fail"; exit 1; }
flock /tmp/qinqin-web.lock npx vitest run > /tmp/orch-vitest.log 2>&1; echo "== vitest: $(grep -E 'Test Files|Tests ' /tmp/orch-vitest.log | tr -s ' ' | tr '\n' ' ')"; grep -E "FAIL " /tmp/orch-vitest.log | head -5
sed "s/\x1b\[[0-9;]*m//g" /tmp/orch-vitest.log | grep -qE "Tests .* failed|Test Files .* failed|^ +Errors +[0-9]+ error" && { echo "STOP: vitest failed or had unhandled errors"; exit 1; }
flock /tmp/qinqin-web.lock npm run e2e -- --trace off > /tmp/orch-e2e.log 2>&1; echo "== e2e: $(grep -E '^\s+[0-9]+ (passed|failed|flaky)' /tmp/orch-e2e.log | tr -s ' ' | tr '\n' ' ')"; grep "✘" /tmp/orch-e2e.log | head -5
grep -qE "^\s+[0-9]+ failed" /tmp/orch-e2e.log && { echo "STOP: e2e failed"; exit 1; }
grep -qE "^\s+[0-9]+ passed" /tmp/orch-e2e.log || { echo "STOP: e2e did not run"; exit 1; }
cd "$R"
echo "== ALL GATES GREEN at $(git rev-parse --short HEAD)"
if [ "${1:-}" = push ]; then for i in 1 2 3 4; do git push origin feature/v0.10.0 2>&1 | tail -1 && break; sleep $((2**i)); done; fi
```

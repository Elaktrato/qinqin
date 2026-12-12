#!/usr/bin/env bash
# make quick (#477): the tests of what changed against origin/develop (committed and uncommitted, new files
# included), for a fast loop while iterating. Not a CI gate: `make test` runs everything.
#   - apps/web: `npx vitest related --run <changed files>` (the tests that import them, and changed tests);
#   - server: `go vet` and `go test` for the packages holding a changed .go file;
#   - scripts: `node --test` for the changed scripts/*.test.mjs and the test beside each changed scripts/*.mjs.
# It says what it skipped. QUICK_BASE=<ref> compares with another ref. Run from anywhere: scripts/quick.sh
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"
base="${QUICK_BASE:-origin/develop}"
if ! git rev-parse --verify --quiet "$base^{commit}" >/dev/null; then
  echo "make quick: $base not found; fetch it first (git fetch origin develop) or set QUICK_BASE" >&2
  exit 2
fi
fork="$(git merge-base HEAD "$base")"

# Changed against the fork point (the working tree, so staged and unstaged edits count) plus untracked files;
# deleted files have nothing to test.
changed=()
while IFS= read -r f; do
  [ -e "$f" ] && changed+=("$f")
done < <({ git diff --name-only "$fork"; git ls-files --others --exclude-standard; } | sort -u)

if [ "${#changed[@]}" -eq 0 ]; then
  echo "make quick: nothing changed against $base; nothing to run."
  exit 0
fi

web=() go_dirs=() script_tests=() other=()
for f in "${changed[@]}"; do
  case "$f" in
    apps/web/*) web+=("${f#apps/web/}") ;;
    server/*.go) go_dirs+=("./$(dirname "${f#server/}")") ;;
    scripts/*/*) other+=("$f") ;;
    scripts/*.test.mjs) script_tests+=("$f") ;;
    scripts/*.mjs)
      t="${f%.mjs}.test.mjs"
      if [ -e "$t" ]; then script_tests+=("$t"); else other+=("$f (no ${t#scripts/})"); fi
      ;;
    *) other+=("$f") ;;
  esac
done

status=0
if [ "${#web[@]}" -gt 0 ]; then
  echo "== web: vitest related on ${#web[@]} changed file(s)"
  (cd apps/web && npx vitest related --run "${web[@]}") || status=1
else
  echo "== web: no changed file under apps/web, skipped"
fi

if [ "${#go_dirs[@]}" -gt 0 ]; then
  mapfile -t pkgs < <(printf '%s\n' "${go_dirs[@]}" | sort -u)
  echo "== go: vet and test ${pkgs[*]}"
  (cd server && go vet "${pkgs[@]}" && go test "${pkgs[@]}") || status=1
else
  echo "== go: no changed .go file, skipped"
fi

if [ "${#script_tests[@]}" -gt 0 ]; then
  mapfile -t tests < <(printf '%s\n' "${script_tests[@]}" | sort -u)
  echo "== scripts: node --test ${tests[*]}"
  node --test "${tests[@]}" || status=1
else
  echo "== scripts: no changed script with a test, skipped"
fi

if [ "${#other[@]}" -gt 0 ]; then
  echo "== not covered by make quick (make test runs everything):"
  printf '   %s\n' "${other[@]}"
fi
exit "$status"

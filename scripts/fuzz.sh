#!/bin/sh
# Runs every Go fuzz target of the server for a bounded time (#324,
# docs/contracts/uploads/README.md). Targets are discovered, so a new
# FuzzXxx runs without editing this script. A failing input is written to
# the package's testdata/fuzz/<target>/ by go test; commit it with the fix.
#
#   scripts/fuzz.sh [seconds per target]   (default 60)
set -eu
secs=${1:-60}
cd "$(dirname "$0")/../server"
failed=0
for pkg in $(go list ./...); do
	targets=$(go test -list '^Fuzz' "$pkg" 2>/dev/null | grep '^Fuzz' || true)
	for t in $targets; do
		echo "== $pkg $t (${secs}s)"
		if ! go test "$pkg" -run '^$' -fuzz "^${t}\$" -fuzztime "${secs}s"; then
			failed=1
		fi
	done
done
exit $failed

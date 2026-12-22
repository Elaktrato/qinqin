#!/usr/bin/env bash
# Sequential merge queue: update-branch, wait for CI, merge pinned to head if all green and behind 0.
R=repos/Elaktrato/qinqin
for pr in "$@"; do
  for attempt in 1 2 3; do
    H=$(gh api $R/pulls/$pr --jq .head.sha)
    B=$(gh api $R/compare/develop...$H --jq .behind_by)
    if [ "$B" != 0 ]; then
      gh api -X PUT $R/pulls/$pr/update-branch -f expected_head_sha=$H >/dev/null 2>&1 || { echo "PR $pr: update-branch failed (conflict?)"; continue 2; }
      sleep 20; H=$(gh api $R/pulls/$pr --jq .head.sha)
    fi
    until n=$(gh api "$R/commits/$H/check-runs?per_page=100" --jq '[.total_count, ([.check_runs[]|select(.status!="completed")]|length)]|@tsv'); set -- $n; [ "$1" -gt 3 ] && [ "$2" -eq 0 ]; do sleep 120; done
    bad=$(gh api "$R/commits/$H/check-runs?per_page=100" --jq '[.check_runs[]|select(.conclusion!="success" and .conclusion!="skipped" and .conclusion!="neutral")|.name+"="+.conclusion]|join(",")')
    if [ -n "$bad" ]; then echo "PR $pr $H: FAILED $bad"; continue 2; fi
    B=$(gh api $R/compare/develop...$H --jq .behind_by)
    if [ "$B" = 0 ]; then
      M=$(gh api -X PUT $R/pulls/$pr/merge -f merge_method=merge -f sha=$H --jq .sha 2>&1); echo "PR $pr merged $M (head $H)"; continue 2
    fi
    echo "PR $pr: behind again ($B), retrying"
  done
done

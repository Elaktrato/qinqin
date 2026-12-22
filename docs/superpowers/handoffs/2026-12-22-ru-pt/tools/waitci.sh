#!/usr/bin/env bash
# waitci.sh SHA : waits until all check runs on SHA complete, prints failures
R=repos/Elaktrato/qinqin; H=$1
while :; do
  n=$(gh api "$R/commits/$H/check-runs?per_page=100" --jq '[.total_count, ([.check_runs[]|select(.status!="completed")]|length)]|@tsv' 2>/dev/null) || { sleep 60; continue; }
  set -- $n; [ "${1:-0}" -gt 3 ] && [ "$2" -eq 0 ] && break; sleep 90
done
gh api "$R/commits/$H/check-runs?per_page=100" --jq '"total \(.total_count)", (.check_runs[]|select(.conclusion!="success" and .conclusion!="skipped" and .conclusion!="neutral")|"BAD \(.name)=\(.conclusion) \(.html_url)")'

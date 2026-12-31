#!/bin/bash
# Saves the work every 4 minutes: commit and push the packs and logs, copy the text files to the project folder.
cd /home/user/qinqin || exit 1
P=/mnt/project-files/grammar-packs-2026-12-31
once(){
  mkdir -p $P; cp -r /home/user/gw/out $P/ 2>/dev/null
  git add docs/superpowers/reviews/2026-12-31-grammar-more-languages plugins/data/*-grammar-*/authored
  if ! git diff --cached --quiet; then
    git commit -qm "wip(grammar): save written and reviewed parts of the new explanation packs [skip ci]"
  fi
  for i in 1 2 3 4; do git push -q origin claude/project-thread-5bxl5c >/dev/null 2>&1 && break; sleep $((2**i)); done
  echo "$(date -u +%T) $(git rev-parse --short HEAD) unpushed=$(git rev-list --count @{u}..HEAD) parts=$(ls plugins/data/*-grammar-{fr,it,pt,lt,ms,ru,ja,ko,zh}/authored/*.json | wc -l)"
}
if [ "$1" = once ]; then once; exit; fi
for n in $(seq 1 28); do once; sleep 240; done
